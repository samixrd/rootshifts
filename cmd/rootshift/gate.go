package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/rehearsal"
	"github.com/samixrd/rootshifts/internal/report"
)

// cmdGate orchestrates the full pipeline with one coherent decision:
//
//  1. config validation
//  2. runtime/network capability detection (binary/root preflight when a
//     rehearsal is configured; live snapshot attempt recorded as a phase)
//  3. realm inspection (live snapshot, recorded; unavailable live RPC is a
//     recorded limitation, rehearsal below is the mandatory local evidence)
//  4. preflight risk analysis (when a live snapshot was captured)
//  5. controlled rehearsal + invariant evaluation (when configured)
//  6. policy evaluation (inside analyzer/rehearsal engines)
//  7. canonical report + evidence manifest
//
// Missing mandatory evidence yields INCOMPLETE; a failed critical invariant
// yields BLOCK. Nothing is silently skipped: every phase is recorded in
// gate.json.
func cmdGate(args []string, stdout, stderr io.Writer) int {
	cf := commonFlags{}
	fs := cf.newFlagSet("gate", ".rootshift/gate")
	if handled, code := parseOrHelp(fs, args, stdout, usageGate); handled {
		return code
	}
	if err := cf.validateFormat(); err != nil {
		fmt.Fprintln(stderr, "rootshift gate:", err)
		return exitError
	}
	cfg, err := loadCfg(cf.configPath)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift gate:", err)
		return exitError
	}

	type phase struct {
		Name   string `json:"name"`
		Status string `json:"status"` // ok|unavailable|failed|skipped
		Detail string `json:"detail,omitempty"`
	}
	phases := []phase{{Name: "config_validation", Status: "ok"}}
	decision := analyzer.DecisionIncomplete
	exit := exitIncomplete

	ctx, cancel := cf.ctx()
	defer cancel()

	// Phase: runtime preflight (mandatory when rehearsal configured).
	hasRehearsal := cfg.Rehearsal != nil
	if hasRehearsal {
		if perr := preflightRuntime(cfg); perr != nil {
			phases = append(phases, phase{Name: "runtime_preflight", Status: "failed", Detail: perr.Error()})
			writeGateSummary(cf, phases, exitError, nil)
			fmt.Fprintln(stderr, "rootshift gate:", perr)
			return exitError
		}
		phases = append(phases, phase{Name: "runtime_preflight", Status: "ok"})
	} else {
		phases = append(phases, phase{Name: "runtime_preflight", Status: "skipped", Detail: "no rehearsal configured; gate falls back to inspect+check"})
	}

	// Phase: live inspection attempt (recorded, best-effort when rehearsal
	// will provide mandatory local evidence; mandatory otherwise).
	client, cerr := newClient(cfg.Network.RPC)
	var liveSnapOK bool
	if cerr != nil {
		phases = append(phases, phase{Name: "live_inspect", Status: "unavailable", Detail: cerr.Error()})
	} else {
		snap, serr := captureSnapshot(ctx, client, cfg, cfg.Realm.PackagePath)
		if serr != nil {
			phases = append(phases, phase{Name: "live_inspect", Status: "unavailable", Detail: serr.Error()})
		} else {
			liveSnapOK = true
			phases = append(phases, phase{Name: "live_inspect", Status: "ok", Detail: fmt.Sprintf("completeness=%s nodes=%d", snap.Completeness, len(snap.Nodes))})
			// Persist the live snapshot into the bundle.
			if b, merr := snapshotJSON(snap); merr == nil {
				_ = os.MkdirAll(cf.outputDir, 0o755)
				_ = os.WriteFile(filepath.Join(cf.outputDir, "snapshot.json"), b, 0o644)
			}
		}
	}

	if hasRehearsal {
		// Mandatory phase: controlled rehearsal (includes invariants +
		// analyzer integration + canonical report inside Stage 3).
		sub := cf
		sub.outputDir = cf.outputDir
		res := rehearsal.Run(ctx, cfg, rehearsal.RunOptions{
			ToolVersion: toolVersion(),
			GnodevBin:   firstStr(envOr("GNODEV_BIN", ""), runtimeBin(cfg.Rehearsal, true), "gnodev"),
			GnokeyBin:   firstStr(envOr("GNOKEY_BIN", ""), runtimeBin(cfg.Rehearsal, false), "gnokey"),
			GnoRoot:     firstStr(envOr("GNOROOT", ""), envOr("GNO_ROOT", ""), gnoRootOf(cfg)),
		})
		// Preflight check phase is subsumed by rehearsal's analyzer merge;
		// record it honestly.
		if liveSnapOK {
			phases = append(phases, phase{Name: "preflight_check", Status: "ok", Detail: "live snapshot captured; Stage 2 rules evaluated inside rehearsal analyzer merge"})
		} else {
			phases = append(phases, phase{Name: "preflight_check", Status: "skipped", Detail: "live RPC unavailable; rehearsal analyzer merge still applied Stage 2 rules to local graph evidence"})
		}
		if res.Error != "" {
			phases = append(phases, phase{Name: "rehearsal", Status: "failed", Detail: res.Error})
		} else {
			phases = append(phases, phase{Name: "rehearsal", Status: "ok", Detail: fmt.Sprintf("invariants passed=%d failed=%d unverified=%d", res.Invariants.Passed, res.Invariants.Failed, res.Invariants.Unverified)})
		}
		phases = append(phases, phase{Name: "invariants", Status: "ok", Detail: fmt.Sprintf("passed=%d failed=%d unverified=%d", res.Invariants.Passed, res.Invariants.Failed, res.Invariants.Unverified)})
		phases = append(phases, phase{Name: "policy", Status: "ok", Detail: string(res.Report.Policy.Decision)})

		if err := writeRehearsalBundle(cf.outputDir, res); err != nil {
			fmt.Fprintln(stderr, "rootshift gate:", err)
			return exitError
		}
		// writeRehearsalBundle regenerated SHA256SUMS; add gate.json then refresh sums.
		decision = res.Report.Policy.Decision
		exit = exitForDecision(decision)
		writeGateSummary(cf, phases, exit, &decision)
		printDecision(stdout, cf, "gate", decision, res.Report.Policy.Reasons)
		_ = sub
		return exit
	}

	// No rehearsal configured: gate = inspect + check. Live evidence is
	// mandatory here; if inspection unavailable -> INCOMPLETE.
	phases = append(phases, phase{Name: "rehearsal", Status: "skipped", Detail: "not configured"})
	if !liveSnapOK {
		phases = append(phases, phase{Name: "preflight_check", Status: "unavailable", Detail: "live snapshot unavailable and no rehearsal configured"})
		phases = append(phases, phase{Name: "policy", Status: "ok", Detail: "INCOMPLETE"})
		writeGateSummary(cf, phases, exitIncomplete, &decision)
		printDecision(stdout, cf, "gate", analyzer.DecisionIncomplete, []string{"live realm evidence unavailable and no rehearsal configured"})
		return exitIncomplete
	}
	res, aerr := runAnalysis(cf, cfg, stderr)
	if aerr != nil {
		fmt.Fprintln(stderr, "rootshift gate:", aerr)
		return exitError
	}
	rep, berr := report.Build(*res, report.BuildOptions{ToolVersion: toolVersion()})
	if berr != nil {
		fmt.Fprintln(stderr, "rootshift gate:", berr)
		return exitError
	}
	phases = append(phases, phase{Name: "preflight_check", Status: "ok"})
	phases = append(phases, phase{Name: "policy", Status: "ok", Detail: string(res.Policy.Decision)})
	if err := writeCheckBundle(cf.outputDir, *res, rep); err != nil {
		fmt.Fprintln(stderr, "rootshift gate:", err)
		return exitError
	}
	decision = res.Policy.Decision
	exit = exitForDecision(decision)
	writeGateSummary(cf, phases, exit, &decision)
	printDecision(stdout, cf, "gate", decision, res.Policy.Reasons)
	return exit
}

func writeGateSummary(cf commonFlags, phases any, exit int, decision *analyzer.PolicyDecision) {
	_ = os.MkdirAll(cf.outputDir, 0o755)
	summary := map[string]any{"command": "gate", "exit_code": exit, "phases": phases}
	if decision != nil {
		summary["decision"] = string(*decision)
	}
	b, _ := json.MarshalIndent(summary, "", "  ")
	_ = os.WriteFile(filepath.Join(cf.outputDir, "gate.json"), b, 0o644)
	// Refresh SHA256SUMS.txt over the whole bundle (best effort; bundle
	// writers already produced sums for their files, gate.json is added now).
	files, err := readBundleFiles(cf.outputDir)
	if err != nil {
		return
	}
	delete(files, "SHA256SUMS.txt")
	// manifest.json from Stage 2/3 covers report artifacts; SHA256SUMS is the
	// whole-directory checksum list. Secret-scan happens inside writeBundle.
	if werr := writeBundle(cf.outputDir, files); werr != nil {
		fmt.Fprintln(os.Stderr, "rootshift gate: refresh bundle checksums:", werr)
	}
}
