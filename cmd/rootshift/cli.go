package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// commonFlags holds flags shared by data commands.
type commonFlags struct {
	configPath string
	outputDir  string
	format     string
	quiet      bool
	timeoutSec int
}

// newFlagSet builds a FlagSet with the common flags bound.
func (c *commonFlags) newFlagSet(name, defaultOutput string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&c.configPath, "config", "rootshift.yaml", "path to rootshift.yaml")
	fs.StringVar(&c.outputDir, "output", defaultOutput, "evidence output directory")
	fs.StringVar(&c.format, "format", "text", "stdout summary format: text or json")
	fs.BoolVar(&c.quiet, "quiet", false, "suppress non-error output")
	fs.IntVar(&c.timeoutSec, "timeout", 0, "overall operation timeout in seconds (0 = config default)")
	return fs
}

func (c *commonFlags) validateFormat() error {
	if c.format != "text" && c.format != "json" {
		return fmt.Errorf("--format must be text or json, got %q", c.format)
	}
	return nil
}

func (c *commonFlags) ctx() (context.Context, context.CancelFunc) {
	secs := c.timeoutSec
	if secs <= 0 {
		secs = 300
	}
	return context.WithTimeout(context.Background(), time.Duration(secs)*time.Second)
}

// loadCfg loads and validates configuration, printing deterministic errors.
func loadCfg(path string) (config.Config, error) {
	cfg, err := config.LoadFile(path)
	if err != nil {
		return config.Config{}, fmt.Errorf("load config %q: %w", path, err)
	}
	return cfg, nil
}

// decisionExit maps a policy decision (+hard execution error) to the stable
// CLI exit-code contract. A hard error with no decision is exit 1; BLOCK is
// 2 even when produced by an execution failure recorded in the report, so CI
// can distinguish "gate said no" (2) from "the tool itself failed" (1).
func decisionExit(decision analyzer.PolicyDecision, hardErr error) int {
	switch {
	case decision == analyzer.DecisionBlock:
		return exitBlock
	case decision == analyzer.DecisionIncomplete:
		return exitIncomplete
	case decision == analyzer.DecisionAllow || decision == analyzer.DecisionWarn:
		if hardErr != nil {
			return exitError
		}
		return exitOK
	default:
		return exitError
	}
}

// exitForDecision is the common mapping used by check/rehearse/gate/verify.
func exitForDecision(decision analyzer.PolicyDecision) int {
	return decisionExit(decision, nil)
}

// printDecision renders the headline result. WARN is always distinguishable
// from ALLOW even though both exit 0.
func printDecision(w io.Writer, cf commonFlags, command string, decision analyzer.PolicyDecision, reasons []string) {
	if cf.format == "json" {
		b, _ := json.Marshal(map[string]any{
			"command": command, "decision": string(decision), "reasons": reasons,
		})
		fmt.Fprintln(w, string(b))
		return
	}
	if cf.quiet {
		return
	}
	fmt.Fprintf(w, "\nROOTSHIFT %s: %s\n", strings.ToUpper(command), decision)
	for _, r := range reasons {
		fmt.Fprintf(w, "  - %s\n", r)
	}
	switch decision {
	case analyzer.DecisionAllow:
		fmt.Fprintln(w, "Result: proceed (ALLOW, exit 0).")
	case analyzer.DecisionWarn:
		fmt.Fprintln(w, "Result: proceed with warnings (WARN, exit 0 — distinct from ALLOW).")
	case analyzer.DecisionBlock:
		fmt.Fprintln(w, "Result: do not release (BLOCK, exit 2).")
	case analyzer.DecisionIncomplete:
		fmt.Fprintln(w, "Result: evidence incomplete (INCOMPLETE, exit 3).")
	}
}

func printLine(w io.Writer, cf commonFlags, format string, args ...any) {
	if cf.quiet {
		return
	}
	if cf.format == "json" {
		return // machine-readable summary is emitted by printDecision
	}
	fmt.Fprintf(w, format+"\n", args...)
}

// parseHeight converts the optional configured height to int64 (0 = latest).
func parseHeight(h *string) (int64, error) {
	if h == nil || strings.TrimSpace(*h) == "" {
		return 0, nil
	}
	return strconv.ParseInt(strings.TrimSpace(*h), 10, 64)
}

// parseOrHelp parses flags; on --help it prints usage and reports handled.
// Returns (handled, exitCode): handled=true means caller must return exitCode.
func parseOrHelp(fs *flag.FlagSet, args []string, stdout io.Writer, usage string) (bool, int) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usage)
			return true, exitOK
		}
		return true, exitError
	}
	return false, exitOK
}

const usageInit = `Usage: rootshift init [--realm gno.land/r/ns/pkg] [--chain-id dev] [--rpc URL] [--output rootshift.yaml] [--dir DIR] [--force] [--quiet]

Initialize a ROOTSHIFT project configuration. Derives the realm from
--realm or gnomod.toml, validates via the config engine, refuses to
overwrite without --force, and never writes secrets.
`

const usageInspect = `Usage: rootshift inspect --config rootshift.yaml --output .rootshift/inspect [--format text|json] [--quiet] [--timeout N]

Read-only bounded snapshot of the configured realm plus chain/runtime
metadata (heights, binding, proof availability, coverage). Exit 1 if the
snapshot root query fails (FAILED snapshot still preserved).
`

const usageCheck = `Usage: rootshift check --config rootshift.yaml --output .rootshift/check [--format text|json] [--quiet] [--timeout N]

Deterministic Stage 2 preflight analysis + canonical evidence report.
Exit: 0 ALLOW/WARN, 1 error, 2 BLOCK, 3 INCOMPLETE.
`

const usageRehearse = `Usage: rootshift rehearse --config rootshift.yaml --output .rootshift/rehearsal [--format text|json] [--quiet] [--timeout N]

Controlled local migration rehearsal in a disposable loopback-only Gno
environment (pinned toolchain required). Never touches live chains.
Exit: 0 ALLOW/WARN, 1 runtime/config error, 2 BLOCK, 3 INCOMPLETE.
`

const usageGate = `Usage: rootshift gate --config rootshift.yaml --output .rootshift/gate [--format text|json] [--quiet] [--timeout N]

Full pipeline: config validation, runtime preflight, live inspect,
rehearsal + invariants (when configured), policy, canonical evidence.
Exit: 0 ALLOW/WARN, 1 error, 2 BLOCK, 3 INCOMPLETE.
`

const usageVerify = `Usage: rootshift verify --config rootshift.yaml [--expected report.json] --output .rootshift/verify [--format text|json] [--quiet] [--timeout N]

Post-deployment READ-ONLY verification against current observations and,
optionally, an expected prior gate/check report. Never signs/broadcasts.
Exit: 0 ALLOW/WARN, 1 error, 2 BLOCK, 3 INCOMPLETE.
`

// newClient builds the read-only chain client for the configured RPC.
func newClient(rpc string) (chain.ChainClient, error) {
	return chain.NewHTTPClient(rpc, chain.WithTimeout(15*time.Second))
}

// captureSnapshot runs bounded traversal for a package path.
func captureSnapshot(ctx context.Context, client chain.ChainClient, cfg config.Config, pkgPath string) (snapshot.Snapshot, error) {
	height, err := parseHeight(cfg.Realm.Height)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	eng, err := snapshot.NewEngine(client)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	return eng.Capture(ctx, snapshot.CaptureRequest{
		PackagePath: pkgPath,
		Height:      height,
		Prove:       false,
		Budget: snapshot.Budget{
			MaxNodes:    cfg.Snapshot.MaxNodes,
			MaxEdges:    cfg.Snapshot.MaxEdges,
			MaxDepth:    cfg.Snapshot.MaxDepth,
			MaxBytes:    cfg.Snapshot.MaxBytes,
			Timeout:     time.Duration(cfg.Snapshot.TimeoutSeconds) * time.Second,
			Concurrency: cfg.Snapshot.Concurrency,
		},
	})
}

// snapshotJSON renders a snapshot artifact (indented canonical-friendly JSON).
func snapshotJSON(snap snapshot.Snapshot) ([]byte, error) {
	return json.MarshalIndent(snap, "", "  ")
}

// writeJSONFile writes indented JSON.
func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
