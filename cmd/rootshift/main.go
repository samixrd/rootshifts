// Command rootshift is the ROOTSHIFT release-safety CLI for Gno.land realms.
//
// It is a thin orchestration layer over the existing internal engines
// (config, chain, snapshot, analyzer, report, invariants, rehearsal); it
// implements no second migration or analysis engine of its own.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

// Version metadata, injected at release build time via -ldflags.
var (
	Version = "dev"
	Commit  = "unknown"
	Date    = ""
)

func init() {
	// Source builds without -ldflags: recover the VCS commit from build info
	// so `--version` is still informative for judges/developers.
	if Commit == "unknown" {
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" && s.Value != "" {
					Commit = s.Value
				}
				if s.Key == "vcs.time" && Date == "" {
					Date = s.Value
				}
			}
		}
	}
}

// Stable exit-code contract (Stage 4):
//
//	0 — ALLOW or nonblocking WARN
//	1 — configuration, runtime, transport, or internal execution error
//	2 — BLOCK (policy decision or failed mandatory invariant)
//	3 — INCOMPLETE (required evidence or execution unavailable)
const (
	exitOK          = 0
	exitError       = 1
	exitBlock       = 2
	exitIncomplete  = 3
	toolVersionName = "rootshift/phase2-stage4"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr interface {
	Write([]byte) (int, error)
}) int {
	if len(args) == 0 {
		printRootHelp(stdout)
		return exitError
	}
	switch args[0] {
	case "--help", "-h", "help":
		printRootHelp(stdout)
		return exitOK
	case "--version", "-v", "version":
		fmt.Fprintf(stdout, "rootshift version %s (commit %s", Version, Commit)
		if Date != "" {
			fmt.Fprintf(stdout, ", built %s", Date)
		}
		fmt.Fprintln(stdout, ")")
		fmt.Fprintln(stdout, "supported Gno runtime: v1.8.0-rc.1 (commit fc79041f4cd1a7b3ed4b316dc5ac14162eb78730)")
		return exitOK
	case "init":
		return cmdInit(args[1:], stdout, stderr)
	case "inspect":
		return cmdInspect(args[1:], stdout, stderr)
	case "check":
		return cmdCheck(args[1:], stdout, stderr)
	case "rehearse":
		return cmdRehearse(args[1:], stdout, stderr)
	case "gate":
		return cmdGate(args[1:], stdout, stderr)
	case "verify":
		return cmdVerify(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "rootshift: unknown command %q\n\n", args[0])
		printRootHelp(stderr)
		return exitError
	}
}

func printRootHelp(w interface{ Write([]byte) (int, error) }) {
	fmt.Fprint(w, `ROOTSHIFT — release safety gate for Gno.land realms

Usage:
  rootshift <command> [flags]

Commands:
  init      Initialize a rootshift.yaml project configuration
  inspect   Read-only bounded realm snapshot (writes snapshot evidence)
  check     Deterministic preflight risk analysis (read-only + report)
  rehearse  Controlled local migration rehearsal (disposable local Gno only)
  gate      Full pipeline: config → inspect → check → rehearse → decision
  verify    Post-deployment read-only verification against expectations

Global flags (per command):
  --config <path>     config file (default rootshift.yaml)
  --output <dir>      evidence output directory (default .rootshift/<command>)
  --format json|text  stdout summary format (default text)
  --quiet             suppress non-error output
  --version           print version
  --help              print help

Exit codes: 0 ALLOW/WARN · 1 config/runtime/transport error ·
            2 BLOCK · 3 INCOMPLETE

Read-only commands: inspect, check, verify.
Local-disposable only: rehearse, gate (rehearsal phase).
No command performs production writes, signing, or broadcasting.
`)
}

// toolVersion returns the report tool-version string.
func toolVersion() string {
	if Version != "" && Version != "dev" {
		return "rootshift/" + Version
	}
	return toolVersionName
}
