// Package rehearsal implements ROOTSHIFT's controlled, loopback-only local
// Gno migration rehearsal engine using pinned gnodev/gnokey binaries.
//
// It provisions isolated temporary workspaces and throwaway ephemeral keys,
// executes Gno-native deployments and migrations, captures independent
// before/after graph, semantic, and qstorage observations, evaluates Stage 3
// invariants, integrates with Stage 2 analyzer/reporting, and guarantees
// deterministic process and workspace teardown.
package rehearsal

import (
	"context"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/invariants"
	"github.com/samixrd/rootshifts/internal/report"
)

const (
	// DefaultTimeout is the bounded maximum duration for a single rehearsal run.
	DefaultTimeout = 120 * time.Second
	// DefaultReadinessTimeout is the maximum wait for gnodev RPC readiness.
	DefaultReadinessTimeout = 30 * time.Second
	// MaxLogBytes caps captured gnodev/gnokey process output.
	MaxLogBytes = 1 << 20 // 1 MiB
)

// TimelineEvent records a single observable step in the rehearsal lifecycle.
type TimelineEvent struct {
	Step       string `json:"step"`
	Status     string `json:"status"` // "ok", "failed", "skipped"
	StartedAt  string `json:"started_at"`
	DurationMs int64  `json:"duration_ms"`
	Detail     string `json:"detail,omitempty"`
}

// ExecutionResult is the complete output of a controlled rehearsal run.
type ExecutionResult struct {
	Config       config.Config               `json:"config"`
	UpgradeMode  string                      `json:"upgrade_mode"`
	RPCAddress   string                      `json:"rpc_address"`
	Before       invariants.PhaseState       `json:"before"`
	After        invariants.PhaseState       `json:"after"`
	Invariants   invariants.EvaluationReport `json:"invariants"`
	Analysis     analyzer.Result             `json:"analysis"`
	Report       report.Report               `json:"report"`
	Timeline     []TimelineEvent             `json:"timeline"`
	CleanupOK    bool                        `json:"cleanup_ok"`
	CleanupError string                      `json:"cleanup_error,omitempty"`
	Interrupted  bool                        `json:"interrupted,omitempty"`
	Error        string                      `json:"error,omitempty"`
}

// NodeHandle represents a running isolated local Gno node.
type NodeHandle interface {
	RPCAddress() string
	Stop(ctx context.Context) error
	Logs() string
}

// RuntimeBackend abstracts local Gno binary execution for deterministic
// integration and failure-injection testing.
type RuntimeBackend interface {
	PrepareKey(ctx context.Context, homeDir string) (address string, err error)
	StartNode(ctx context.Context, opts NodeStartOptions) (NodeHandle, error)
	DeployPackage(ctx context.Context, opts DeployOptions) error
	CallFunc(ctx context.Context, opts CallOptions) error
}

// NodeStartOptions configures an isolated loopback-only gnodev staging process.
type NodeStartOptions struct {
	GnodevBin     string
	GnoRoot       string
	HomeDir       string
	WorkDir       string
	SourcePkgDir  string
	CallerAddress string
	CallerBalance string // coin expression, e.g. "100000000000ugnot"; empty uses default
	RPCAddress    string
	ReadinessWait time.Duration
	TxsFile       string // genesis txs file for staging backend; empty for gnokey backend
	PkgDirArg     string // package dir positional arg for staging; empty starts an empty node
	EmptyHome     bool   // pass -home '' (no on-disk default key/mnemonic in logs)
}

// DefaultDeployAddress is gnodev's built-in default deploy-key account
// (public Phase 1 fixture). Premine-funding it makes gnodev import it
// silently instead of creating/logging a default mnemonic key.
const DefaultDeployAddress = "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5"

// Adapter selects the rehearsal execution backend.
const (
	AdapterStaging     = "gnodev-staging"
	AdapterGnokey      = "gnokey"
	AdapterGnoNative   = "gno-native-call" // alias for gnokey single-node flow
	ThrowawayKeyName   = "rehearsal"
	ThrowawayPassword  = "rootshift-local-rehearsal" // throwaway local-only key password; never a production secret
	DefaultCallerFunds = "100000000000ugnot"
	GasWanted          = "100000000"
	GasFee             = "10000000ugnot"
)

// ResolveAdapter normalizes the configured migration adapter.
func ResolveAdapter(adapter string) string {
	switch adapter {
	case AdapterGnokey, AdapterGnoNative:
		return AdapterGnokey
	default:
		return AdapterStaging
	}
}

// DeployOptions configures a local gnokey maketx addpkg call.
type DeployOptions struct {
	GnokeyBin   string
	HomeDir     string
	RPCAddress  string
	PackagePath string
	PackageDir  string
}

// CallOptions configures a local gnokey maketx call execution.
type CallOptions struct {
	GnokeyBin   string
	HomeDir     string
	RPCAddress  string
	PackagePath string
	Func        string
	Args        []string
	Send        string
}
