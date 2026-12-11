package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/rehearsal"
)

// cmdRehearse: controlled local migration rehearsal via Stage 3 engine.
func cmdRehearse(args []string, stdout, stderr io.Writer) int {
	cf := commonFlags{}
	fs := cf.newFlagSet("rehearse", ".rootshift/rehearsal")
	if handled, code := parseOrHelp(fs, args, stdout, usageRehearse); handled {
		return code
	}
	if err := cf.validateFormat(); err != nil {
		fmt.Fprintln(stderr, "rootshift rehearse:", err)
		return exitError
	}
	cfg, err := loadCfg(cf.configPath)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift rehearse:", err)
		return exitError
	}
	code := runRehearsal(cf, cfg, stdout, stderr)
	return code
}

// preflightRuntime verifies local rehearsal binaries exist BEFORE any run so
// a missing toolchain is a clean runtime error (exit 1), distinct from a
// BLOCK decision produced by an executed rehearsal.
func preflightRuntime(cfg config.Config) error {
	if cfg.Rehearsal == nil {
		return fmt.Errorf("config has no rehearsal section; add one to run a rehearsal (see examples/rehearsal/rootshift.yaml)")
	}
	r := cfg.Rehearsal
	resolvedRoot := firstStr(gnoRootOf(cfg), envOr("GNOROOT", ""), envOr("GNO_ROOT", ""))
	if resolvedRoot == "" {
		return fmt.Errorf("Gno source root not configured: set rehearsal.runtime.gno_root or the GNOROOT environment variable to a Gno v1.8.0-rc.1 checkout (see docs/INSTALLATION.md)")
	}
	if _, err := os.Stat(resolvedRoot); err != nil {
		return fmt.Errorf("Gno source root %q: %w (set rehearsal.runtime.gno_root or GNOROOT to a complete v1.8.0-rc.1 checkout)", resolvedRoot, err)
	}
	if _, err := os.Stat(filepath.Join(resolvedRoot, "gnovm", "stdlibs")); err != nil {
		return fmt.Errorf("Gno source root %q is not a complete Gno checkout (missing gnovm/stdlibs): %w", resolvedRoot, err)
	}
	gnodev := firstStr(envOr("GNODEV_BIN", ""), runtimeBin(r, true), "gnodev")
	if _, err := exec.LookPath(gnodev); err != nil {
		if _, serr := os.Stat(gnodev); serr != nil {
			return fmt.Errorf("gnodev binary %q not found (set rehearsal.runtime.gnodev_bin or GNODEV_BIN; see docs/INSTALLATION.md): %w", gnodev, err)
		}
	}
	if rehearsal.ResolveAdapter(r.Migration.Adapter) == rehearsal.AdapterGnokey {
		gnokey := firstStr(envOr("GNOKEY_BIN", ""), runtimeBin(r, false), "gnokey")
		if _, err := exec.LookPath(gnokey); err != nil {
			if _, serr := os.Stat(gnokey); serr != nil {
				return fmt.Errorf("gnokey binary %q not found (set rehearsal.runtime.gnokey_bin or GNOKEY_BIN): %w", gnokey, err)
			}
		}
	}
	return nil
}

func runtimeBin(r *config.RehearsalConfig, gnodev bool) string {
	if r == nil || r.Runtime == nil {
		return ""
	}
	if gnodev {
		return r.Runtime.GnodevBin
	}
	return r.Runtime.GnokeyBin
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func firstStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// runRehearsal executes Stage 3 rehearsal, writes the evidence bundle, prints
// the decision, and returns the exit code. It is shared by `rehearse` and
// `gate` (gate passes a sub-output dir and suppresses duplicate printing via
// the returned result).
func runRehearsal(cf commonFlags, cfg config.Config, stdout, stderr io.Writer) int {
	if err := preflightRuntime(cfg); err != nil {
		fmt.Fprintln(stderr, "rootshift rehearse:", err)
		return exitError
	}
	ctx, cancel := cf.ctx()
	defer cancel()
	res := rehearsal.Run(ctx, cfg, rehearsal.RunOptions{
		ToolVersion: toolVersion(),
		GnodevBin:   firstStr(envOr("GNODEV_BIN", ""), runtimeBin(cfg.Rehearsal, true), "gnodev"),
		GnokeyBin:   firstStr(envOr("GNOKEY_BIN", ""), runtimeBin(cfg.Rehearsal, false), "gnokey"),
		GnoRoot:     firstStr(envOr("GNOROOT", ""), envOr("GNO_ROOT", ""), gnoRootOf(cfg)),
	})
	if err := writeRehearsalBundle(cf.outputDir, res); err != nil {
		fmt.Fprintln(stderr, "rootshift rehearse:", err)
		return exitError
	}
	printDecision(stdout, cf, "rehearse", res.Report.Policy.Decision, res.Report.Policy.Reasons)
	printLine(stdout, cf, "evidence written to %s (cleanup_ok=%v)", cf.outputDir, res.CleanupOK)
	if res.Error != "" {
		printLine(stderr, cf, "rehearsal execution note: %s", res.Error)
	}
	return exitForDecision(res.Report.Policy.Decision)
}

func gnoRootOf(cfg config.Config) string {
	if cfg.Rehearsal != nil && cfg.Rehearsal.Runtime != nil {
		return cfg.Rehearsal.Runtime.GnoRoot
	}
	return ""
}

// writeRehearsalBundle writes the Stage 3 evidence bundle plus storage and
// observations views, secret-scanned, with SHA256SUMS.txt.
func writeRehearsalBundle(dir string, res rehearsal.ExecutionResult) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Stage 3 writer produces report/before/after/invariants/timeline/manifest.
	if _, err := rehearsal.WriteEvidenceBundle(dir, res); err != nil {
		return err
	}
	files, err := readBundleFiles(dir)
	if err != nil {
		return err
	}
	if res.After.Storage != nil {
		b, _ := json.MarshalIndent(res.After.Storage, "", "  ")
		files["storage.json"] = b
	}
	if b, merr := snapshotJSON(res.Analysis.Snapshot); merr == nil {
		files["snapshot.json"] = b
	}
	obsMap := map[string]any{
		"before_storage": res.Before.Storage,
		"after_storage":  res.After.Storage,
		"observations":   res.Analysis.Observations,
	}
	b, _ := json.MarshalIndent(obsMap, "", "  ")
	files["observations.json"] = b
	delete(files, "SHA256SUMS.txt")
	// manifest.json from WriteEvidenceBundle does not cover the two extra
	// files; regenerate SHA256SUMS.txt over everything present (manifest.json
	// itself is covered by SHA256SUMS like any artifact).
	return writeBundle(dir, files)
}
