// Package config implements versioned rootshift.yaml parsing, JSON Schema
// constraint checking, semantic validation, deterministic defaults, and
// canonical configuration hashing.
package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// CurrentSchemaVersion is the supported configuration schema version.
	CurrentSchemaVersion = "1.0"

	DefaultMaxNodes        = 50000
	DefaultMaxEdges        = 150000
	DefaultMaxDepth        = 32
	DefaultMaxBytes        = 33554432
	DefaultTimeoutSeconds  = 120
	DefaultConcurrency     = 4
	DefaultRequireComplete = true
)

var (
	packagePathRegex = regexp.MustCompile(`^gno\.land/r/[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*$`)
	heightRegex      = regexp.MustCompile(`^[0-9]+$`)

	forbiddenSecretKeys = map[string]struct{}{
		"mnemonic":    {},
		"private_key": {},
		"priv_key":    {},
		"seed_phrase": {},
		"secret_key":  {},
	}
)

// ValidationError describes a single schema or semantic configuration error.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationErrors aggregates one or more configuration validation failures.
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return ""
	}
	parts := make([]string, len(e))
	for i, item := range e {
		parts[i] = item.Error()
	}
	return fmt.Sprintf("invalid configuration (%d error(s)): %s", len(e), strings.Join(parts, "; "))
}

// Config is the validated, normalized ROOTSHIFT configuration.
type Config struct {
	SchemaVersion string           `yaml:"schema_version" json:"schema_version"`
	Network       NetworkConfig    `yaml:"network" json:"network"`
	Realm         RealmConfig      `yaml:"realm" json:"realm"`
	Snapshot      SnapshotConfig   `yaml:"snapshot" json:"snapshot"`
	Migration     *MigrationConfig `yaml:"migration,omitempty" json:"migration,omitempty"`
	Invariants    []Invariant      `yaml:"invariants,omitempty" json:"invariants,omitempty"`
	Policy        *PolicyConfig    `yaml:"policy,omitempty" json:"policy,omitempty"`
	Rehearsal     *RehearsalConfig `yaml:"rehearsal,omitempty" json:"rehearsal,omitempty"`
}

// NetworkConfig identifies the target Gno chain and read-only RPC endpoint.
type NetworkConfig struct {
	ChainID    string `yaml:"chain_id" json:"chain_id"`
	RPC        string `yaml:"rpc" json:"rpc"`
	GnoVersion string `yaml:"gno_version,omitempty" json:"gno_version,omitempty"`
}

// RealmConfig identifies the realm package and optional height/upgrade target.
type RealmConfig struct {
	PackagePath string  `yaml:"package_path" json:"package_path"`
	Height      *string `yaml:"height,omitempty" json:"height,omitempty"`
	TargetDir   string  `yaml:"target_dir,omitempty" json:"target_dir,omitempty"`
	UpgradeMode string  `yaml:"upgrade_mode,omitempty" json:"upgrade_mode,omitempty"`
}

// SnapshotConfig bounds RPC object-graph traversal.
type SnapshotConfig struct {
	MaxNodes        int   `yaml:"max_nodes" json:"max_nodes"`
	MaxEdges        int   `yaml:"max_edges" json:"max_edges"`
	MaxDepth        int   `yaml:"max_depth" json:"max_depth"`
	MaxBytes        int   `yaml:"max_bytes" json:"max_bytes"`
	TimeoutSeconds  int   `yaml:"timeout_seconds" json:"timeout_seconds"`
	Concurrency     int   `yaml:"concurrency" json:"concurrency"`
	RequireComplete *bool `yaml:"require_complete,omitempty" json:"require_complete,omitempty"`
}

// EffectiveRequireComplete returns whether snapshot completeness is required.
func (s SnapshotConfig) EffectiveRequireComplete() bool {
	if s.RequireComplete == nil {
		return DefaultRequireComplete
	}
	return *s.RequireComplete
}

// MigrationConfig declares future migration adapter metadata (not executed in Stage 1).
type MigrationConfig struct {
	Adapter    string         `yaml:"adapter,omitempty" json:"adapter,omitempty"`
	Parameters map[string]any `yaml:"parameters,omitempty" json:"parameters,omitempty"`
}

// Invariant declares a single migration or state invariant (evaluated in Stage 3).
type Invariant struct {
	ID                   string `yaml:"id" json:"id"`
	Kind                 string `yaml:"kind" json:"kind"`
	Severity             string `yaml:"severity,omitempty" json:"severity,omitempty"`
	SourcePath           string `yaml:"source_path,omitempty" json:"source_path,omitempty"`
	TargetPath           string `yaml:"target_path,omitempty" json:"target_path,omitempty"`
	KeyField             string `yaml:"key_field,omitempty" json:"key_field,omitempty"`
	RefSourcePath        string `yaml:"ref_source_path,omitempty" json:"ref_source_path,omitempty"`
	RefTargetPath        string `yaml:"ref_target_path,omitempty" json:"ref_target_path,omitempty"`
	EntityKeyField       string `yaml:"entity_key_field,omitempty" json:"entity_key_field,omitempty"`
	Min                  string `yaml:"min,omitempty" json:"min,omitempty"`
	Max                  string `yaml:"max,omitempty" json:"max,omitempty"`
	MaxStorageDeltaBytes *int64 `yaml:"max_storage_delta_bytes,omitempty" json:"max_storage_delta_bytes,omitempty"`
	MaxDepositDeltaUgnot *int64 `yaml:"max_deposit_delta_ugnot,omitempty" json:"max_deposit_delta_ugnot,omitempty"`
	ExpectRefund         *bool  `yaml:"expect_refund,omitempty" json:"expect_refund,omitempty"`
	Expected             any    `yaml:"expected,omitempty" json:"expected,omitempty"`
}

// RehearsalConfig declares controlled local Gno migration rehearsal settings (Stage 3).
type RehearsalConfig struct {
	UpgradeMode   string                  `yaml:"upgrade_mode" json:"upgrade_mode"`
	Source        RehearsalSourceConfig   `yaml:"source" json:"source"`
	Target        RehearsalTargetConfig   `yaml:"target" json:"target"`
	Migration     MigrationCallConfig     `yaml:"migration" json:"migration"`
	Runtime       *RehearsalRuntimeConfig `yaml:"runtime,omitempty" json:"runtime,omitempty"`
	StorageBudget *StorageBudgetConfig    `yaml:"storage_budget,omitempty" json:"storage_budget,omitempty"`
}

// RehearsalSourceConfig describes the source realm and optional seed transactions.
type RehearsalSourceConfig struct {
	PackagePath string       `yaml:"package_path" json:"package_path"`
	SourceDir   string       `yaml:"source_dir" json:"source_dir"`
	QueryFunc   string       `yaml:"query_func" json:"query_func"`
	SeedCalls   []SeedTxCall `yaml:"seed_calls,omitempty" json:"seed_calls,omitempty"`
}

// SeedTxCall describes a Gno-native MsgCall executed during baseline seeding.
type SeedTxCall struct {
	Func string   `yaml:"func" json:"func"`
	Args []string `yaml:"args,omitempty" json:"args,omitempty"`
	Send string   `yaml:"send,omitempty" json:"send,omitempty"`
}

// RehearsalTargetConfig describes the target realm/package and verification query.
type RehearsalTargetConfig struct {
	PackagePath string `yaml:"package_path" json:"package_path"`
	SourceDir   string `yaml:"source_dir" json:"source_dir"`
	QueryFunc   string `yaml:"query_func" json:"query_func"`
}

// MigrationCallConfig describes the Gno-native migration entrypoint and arguments.
type MigrationCallConfig struct {
	Entrypoint string   `yaml:"entrypoint" json:"entrypoint"`
	Args       []string `yaml:"args,omitempty" json:"args,omitempty"`
	Send       string   `yaml:"send,omitempty" json:"send,omitempty"`
	Adapter    string   `yaml:"adapter,omitempty" json:"adapter,omitempty"`
}

// RehearsalRuntimeConfig bounds the isolated local Gno execution environment.
type RehearsalRuntimeConfig struct {
	GnodevBin       string `yaml:"gnodev_bin,omitempty" json:"gnodev_bin,omitempty"`
	GnokeyBin       string `yaml:"gnokey_bin,omitempty" json:"gnokey_bin,omitempty"`
	GnoRoot         string `yaml:"gno_root,omitempty" json:"gno_root,omitempty"`
	RPCHost         string `yaml:"rpc_host,omitempty" json:"rpc_host,omitempty"`
	TimeoutSeconds  int    `yaml:"timeout_seconds,omitempty" json:"timeout_seconds,omitempty"`
	MaxWorkDirBytes int64  `yaml:"max_workdir_bytes,omitempty" json:"max_workdir_bytes,omitempty"`
	CleanupOnExit   *bool  `yaml:"cleanup_on_exit,omitempty" json:"cleanup_on_exit,omitempty"`
}

// StorageBudgetConfig declares rehearsal storage/deposit delta limits.
type StorageBudgetConfig struct {
	MaxStorageDeltaBytes *int64 `yaml:"max_storage_delta_bytes,omitempty" json:"max_storage_delta_bytes,omitempty"`
	MaxDepositDeltaUgnot *int64 `yaml:"max_deposit_delta_ugnot,omitempty" json:"max_deposit_delta_ugnot,omitempty"`
	ExpectedRefundUgnot  *int64 `yaml:"expected_refund_ugnot,omitempty" json:"expected_refund_ugnot,omitempty"`
}

// PolicyConfig defines CI gating policy rules (enforced in Stage 2/4).
type PolicyConfig struct {
	FailOnPartialSnapshot         *bool    `yaml:"fail_on_partial_snapshot,omitempty" json:"fail_on_partial_snapshot,omitempty"`
	FailOnPrivateRedeployRisk     *bool    `yaml:"fail_on_private_redeploy_risk,omitempty" json:"fail_on_private_redeploy_risk,omitempty"`
	FailOnSeverity                []string `yaml:"fail_on_severity,omitempty" json:"fail_on_severity,omitempty"`
	RequireHeightBinding          *bool    `yaml:"require_height_binding,omitempty" json:"require_height_binding,omitempty"`
	RequireProofForSelectedChecks []string `yaml:"require_proof_for_selected_checks,omitempty" json:"require_proof_for_selected_checks,omitempty"`
	RequireRuntimeMatch           *bool    `yaml:"require_runtime_match,omitempty" json:"require_runtime_match,omitempty"`
	StorageBudgetBytes            *int64   `yaml:"storage_budget_bytes,omitempty" json:"storage_budget_bytes,omitempty"`
	DepositBudgetUgnot            *int64   `yaml:"deposit_budget_ugnot,omitempty" json:"deposit_budget_ugnot,omitempty"`
	AllowExplicitRedeployOverride *bool    `yaml:"allow_explicit_redeploy_override,omitempty" json:"allow_explicit_redeploy_override,omitempty"`
	RedeployOverrideJustification string   `yaml:"redeploy_override_justification,omitempty" json:"redeploy_override_justification,omitempty"`
}

// LoadFile reads, parses, validates, and normalizes a YAML configuration file.
func LoadFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	return Parse(data)
}

// Parse parses YAML bytes, validates against the embedded JSON Schema and
// semantic rules, applies deterministic defaults, and returns the normalized Config.
func Parse(data []byte) (Config, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return Config{}, ValidationErrors{{Field: "", Message: "configuration is empty"}}
	}

	// First decode into a generic YAML tree to reject duplicate keys and validate
	// against rootshift.schema.json before typed decoding.
	var raw any
	rawDec := yaml.NewDecoder(bytes.NewReader(data))
	if err := rawDec.Decode(&raw); err != nil {
		return Config{}, fmt.Errorf("parse YAML: %w", err)
	}
	var extra any
	if err := rawDec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("parse YAML: multiple YAML documents are not supported")
	}

	normRaw, err := normalizeYAMLValue(raw)
	if err != nil {
		return Config{}, fmt.Errorf("normalize YAML: %w", err)
	}
	if err := validateAgainstSchema(normRaw); err != nil {
		return Config{}, err
	}

	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}

	applyDefaults(&cfg)
	if err := validateSemantics(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.SchemaVersion == "" {
		cfg.SchemaVersion = CurrentSchemaVersion
	}
	if cfg.Snapshot.MaxNodes == 0 {
		cfg.Snapshot.MaxNodes = DefaultMaxNodes
	}
	if cfg.Snapshot.MaxEdges == 0 {
		cfg.Snapshot.MaxEdges = DefaultMaxEdges
	}
	if cfg.Snapshot.MaxDepth == 0 {
		cfg.Snapshot.MaxDepth = DefaultMaxDepth
	}
	if cfg.Snapshot.MaxBytes == 0 {
		cfg.Snapshot.MaxBytes = DefaultMaxBytes
	}
	if cfg.Snapshot.TimeoutSeconds == 0 {
		cfg.Snapshot.TimeoutSeconds = DefaultTimeoutSeconds
	}
	if cfg.Snapshot.Concurrency == 0 {
		cfg.Snapshot.Concurrency = DefaultConcurrency
	}
	if cfg.Snapshot.RequireComplete == nil {
		v := DefaultRequireComplete
		cfg.Snapshot.RequireComplete = &v
	}
	for i := range cfg.Invariants {
		if cfg.Invariants[i].Severity == "" {
			cfg.Invariants[i].Severity = "block"
		}
	}
}

func validateSemantics(cfg *Config) error {
	var errs ValidationErrors

	if cfg.SchemaVersion != CurrentSchemaVersion {
		errs = append(errs, ValidationError{
			Field:   "schema_version",
			Message: fmt.Sprintf("unsupported schema_version %q (supported: %q)", cfg.SchemaVersion, CurrentSchemaVersion),
		})
	}

	if strings.TrimSpace(cfg.Network.ChainID) == "" {
		errs = append(errs, ValidationError{Field: "network.chain_id", Message: "must not be blank"})
	}
	u, err := url.Parse(cfg.Network.RPC)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, ValidationError{
			Field:   "network.rpc",
			Message: fmt.Sprintf("must be a valid http/https URL with host, got %q", cfg.Network.RPC),
		})
	}

	if !packagePathRegex.MatchString(cfg.Realm.PackagePath) {
		errs = append(errs, ValidationError{
			Field:   "realm.package_path",
			Message: fmt.Sprintf("must match gno.land/r/<namespace>/<pkg>, got %q", cfg.Realm.PackagePath),
		})
	}
	if cfg.Realm.Height != nil {
		if !heightRegex.MatchString(*cfg.Realm.Height) {
			errs = append(errs, ValidationError{
				Field:   "realm.height",
				Message: fmt.Sprintf("must be a non-negative integer string, got %q", *cfg.Realm.Height),
			})
		} else if h, perr := strconv.ParseInt(*cfg.Realm.Height, 10, 64); perr != nil || h < 0 {
			errs = append(errs, ValidationError{
				Field:   "realm.height",
				Message: fmt.Sprintf("invalid int64 height %q", *cfg.Realm.Height),
			})
		}
	}

	if cfg.Realm.TargetDir != "" && strings.TrimSpace(cfg.Realm.TargetDir) == "" {
		errs = append(errs, ValidationError{Field: "realm.target_dir", Message: "must not be blank when set"})
	}

	if cfg.Snapshot.MaxNodes < 1 || cfg.Snapshot.MaxNodes > 1000000 {
		errs = append(errs, ValidationError{Field: "snapshot.max_nodes", Message: "must be in [1, 1000000]"})
	}
	if cfg.Snapshot.MaxEdges < 1 || cfg.Snapshot.MaxEdges > 1000000 {
		errs = append(errs, ValidationError{Field: "snapshot.max_edges", Message: "must be in [1, 1000000]"})
	}
	if cfg.Snapshot.MaxDepth < 1 || cfg.Snapshot.MaxDepth > 256 {
		errs = append(errs, ValidationError{Field: "snapshot.max_depth", Message: "must be in [1, 256]"})
	}
	if cfg.Snapshot.MaxBytes < 1024 || cfg.Snapshot.MaxBytes > 268435456 {
		errs = append(errs, ValidationError{Field: "snapshot.max_bytes", Message: "must be in [1024, 268435456]"})
	}
	if cfg.Snapshot.TimeoutSeconds < 1 || cfg.Snapshot.TimeoutSeconds > 3600 {
		errs = append(errs, ValidationError{Field: "snapshot.timeout_seconds", Message: "must be in [1, 3600]"})
	}
	if cfg.Snapshot.Concurrency < 1 || cfg.Snapshot.Concurrency > 32 {
		errs = append(errs, ValidationError{Field: "snapshot.concurrency", Message: "must be in [1, 32]"})
	}

	if cfg.Migration != nil && cfg.Migration.Parameters != nil {
		checkForbiddenKeys(cfg.Migration.Parameters, "migration.parameters", &errs)
	}

	seenIDs := make(map[string]struct{}, len(cfg.Invariants))
	for i, inv := range cfg.Invariants {
		prefix := fmt.Sprintf("invariants[%d]", i)
		if strings.TrimSpace(inv.ID) == "" {
			errs = append(errs, ValidationError{Field: prefix + ".id", Message: "must not be blank"})
		} else if _, exists := seenIDs[inv.ID]; exists {
			errs = append(errs, ValidationError{Field: prefix + ".id", Message: fmt.Sprintf("duplicate invariant id %q", inv.ID)})
		} else {
			seenIDs[inv.ID] = struct{}{}
		}
		if inv.Kind == "equality" && inv.Expected == nil && inv.SourcePath == "" {
			errs = append(errs, ValidationError{
				Field:   prefix,
				Message: "equality invariant requires source_path or expected",
			})
		}
		if inv.Kind == "numeric_bounds" {
			if inv.Min == "" && inv.Max == "" {
				errs = append(errs, ValidationError{
					Field:   prefix,
					Message: "numeric_bounds invariant requires min or max",
				})
			} else {
				var minVal, maxVal *big.Int
				if inv.Min != "" {
					v, ok := new(big.Int).SetString(strings.TrimSpace(inv.Min), 10)
					if !ok {
						errs = append(errs, ValidationError{Field: prefix + ".min", Message: "must be a valid base-10 integer"})
					} else {
						minVal = v
					}
				}
				if inv.Max != "" {
					v, ok := new(big.Int).SetString(strings.TrimSpace(inv.Max), 10)
					if !ok {
						errs = append(errs, ValidationError{Field: prefix + ".max", Message: "must be a valid base-10 integer"})
					} else {
						maxVal = v
					}
				}
				if minVal != nil && maxVal != nil && minVal.Cmp(maxVal) > 0 {
					errs = append(errs, ValidationError{Field: prefix, Message: "min must be <= max"})
				}
			}
		}
	}

	if cfg.Rehearsal != nil {
		validateRehearsalSemantics(cfg, &errs)
	}

	if cfg.Policy != nil {
		if cfg.Policy.FailOnPartialSnapshot != nil &&
			cfg.Snapshot.EffectiveRequireComplete() &&
			!*cfg.Policy.FailOnPartialSnapshot {
			errs = append(errs, ValidationError{
				Field:   "policy.fail_on_partial_snapshot",
				Message: "cannot be false when snapshot.require_complete is true",
			})
		}
		seenSev := make(map[string]struct{}, len(cfg.Policy.FailOnSeverity))
		for i, sev := range cfg.Policy.FailOnSeverity {
			if _, dup := seenSev[sev]; dup {
				errs = append(errs, ValidationError{
					Field:   fmt.Sprintf("policy.fail_on_severity[%d]", i),
					Message: fmt.Sprintf("duplicate severity %q", sev),
				})
			}
			seenSev[sev] = struct{}{}
		}
		if cfg.Policy.RequireRuntimeMatch != nil && *cfg.Policy.RequireRuntimeMatch && strings.TrimSpace(cfg.Network.GnoVersion) == "" {
			errs = append(errs, ValidationError{
				Field:   "policy.require_runtime_match",
				Message: "cannot be true when network.gno_version is not configured",
			})
		}
		if cfg.Policy.AllowExplicitRedeployOverride != nil && *cfg.Policy.AllowExplicitRedeployOverride &&
			strings.TrimSpace(cfg.Policy.RedeployOverrideJustification) == "" {
			errs = append(errs, ValidationError{
				Field:   "policy.redeploy_override_justification",
				Message: "must be provided when policy.allow_explicit_redeploy_override is true",
			})
		}
		if cfg.Policy.StorageBudgetBytes != nil && *cfg.Policy.StorageBudgetBytes < 0 {
			errs = append(errs, ValidationError{
				Field:   "policy.storage_budget_bytes",
				Message: "must be >= 0",
			})
		}
		if cfg.Policy.DepositBudgetUgnot != nil && *cfg.Policy.DepositBudgetUgnot < 0 {
			errs = append(errs, ValidationError{
				Field:   "policy.deposit_budget_ugnot",
				Message: "must be >= 0",
			})
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// allowedRehearsalAdapters is the exhaustive allowlist of migration adapters.
// Arbitrary shell-command migration adapters are never permitted.
var allowedRehearsalAdapters = map[string]struct{}{
	"":                {},
	"gnodev-staging":  {},
	"gnokey":          {},
	"gno-native-call": {},
}

var gnoIdentRegex = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// forbiddenRehearsalPathFragments rejects production wallet/key directories.
var forbiddenRehearsalPathFragments = []string{".gnokey", ".gnolang", "wallet", "\\.config\\gno"}

// validateRehearsalSemantics enforces Stage 3 rehearsal security and semantic rules.
func validateRehearsalSemantics(cfg *Config, errs *ValidationErrors) {
	r := cfg.Rehearsal
	if r.UpgradeMode != "new_path_migrate" && r.UpgradeMode != "same_path_redeploy" {
		*errs = append(*errs, ValidationError{
			Field:   "rehearsal.upgrade_mode",
			Message: fmt.Sprintf("must be new_path_migrate or same_path_redeploy, got %q", r.UpgradeMode),
		})
	}
	if r.UpgradeMode == "new_path_migrate" && r.Source.PackagePath == r.Target.PackagePath {
		*errs = append(*errs, ValidationError{
			Field:   "rehearsal.target.package_path",
			Message: "must differ from rehearsal.source.package_path under new_path_migrate",
		})
	}
	if r.UpgradeMode == "same_path_redeploy" && r.Source.PackagePath != r.Target.PackagePath {
		*errs = append(*errs, ValidationError{
			Field:   "rehearsal.target.package_path",
			Message: "must match rehearsal.source.package_path under same_path_redeploy",
		})
	}
	for _, tc := range []struct{ field, val string }{
		{"rehearsal.source.package_path", r.Source.PackagePath},
		{"rehearsal.target.package_path", r.Target.PackagePath},
	} {
		if !packagePathRegex.MatchString(tc.val) {
			*errs = append(*errs, ValidationError{Field: tc.field, Message: fmt.Sprintf("must match gno.land/r/<namespace>/<pkg>, got %q", tc.val)})
		}
	}
	for _, tc := range []struct{ field, val string }{
		{"rehearsal.source.query_func", r.Source.QueryFunc},
		{"rehearsal.target.query_func", r.Target.QueryFunc},
		{"rehearsal.migration.entrypoint", r.Migration.Entrypoint},
	} {
		if !gnoIdentRegex.MatchString(tc.val) {
			*errs = append(*errs, ValidationError{Field: tc.field, Message: fmt.Sprintf("must be a valid Gno identifier, got %q", tc.val)})
		}
	}
	for i, seed := range r.Source.SeedCalls {
		if !gnoIdentRegex.MatchString(seed.Func) {
			*errs = append(*errs, ValidationError{Field: fmt.Sprintf("rehearsal.source.seed_calls[%d].func", i), Message: fmt.Sprintf("must be a valid Gno identifier, got %q", seed.Func)})
		}
		if len(seed.Args) > 64 {
			*errs = append(*errs, ValidationError{Field: fmt.Sprintf("rehearsal.source.seed_calls[%d].args", i), Message: "at most 64 arguments per call"})
		}
		for j, a := range seed.Args {
			if len(a) > 262144 {
				*errs = append(*errs, ValidationError{Field: fmt.Sprintf("rehearsal.source.seed_calls[%d].args[%d]", i, j), Message: "argument exceeds 256KiB bound"})
			}
		}
	}
	if len(r.Migration.Args) > 64 {
		*errs = append(*errs, ValidationError{Field: "rehearsal.migration.args", Message: "at most 64 arguments per call"})
	}
	for j, a := range r.Migration.Args {
		if len(a) > 262144 {
			*errs = append(*errs, ValidationError{Field: fmt.Sprintf("rehearsal.migration.args[%d]", j), Message: "argument exceeds 256KiB bound"})
		}
	}
	if _, ok := allowedRehearsalAdapters[strings.ToLower(strings.TrimSpace(r.Migration.Adapter))]; !ok {
		*errs = append(*errs, ValidationError{
			Field:   "rehearsal.migration.adapter",
			Message: fmt.Sprintf("unsupported migration adapter %q: arbitrary shell/command adapters are forbidden; allowed: gnodev-staging, gnokey, gno-native-call", r.Migration.Adapter),
		})
	}
	if r.Runtime != nil {
		rt := r.Runtime
		if rt.RPCHost != "" && rt.RPCHost != "127.0.0.1" && rt.RPCHost != "localhost" {
			*errs = append(*errs, ValidationError{
				Field:   "rehearsal.runtime.rpc_host",
				Message: fmt.Sprintf("rehearsal RPC host must be loopback (127.0.0.1 or localhost), got %q", rt.RPCHost),
			})
		}
		if rt.TimeoutSeconds < 0 || rt.TimeoutSeconds > 600 {
			*errs = append(*errs, ValidationError{
				Field:   "rehearsal.runtime.timeout_seconds",
				Message: "must be in [0, 600] (0 means default)",
			})
		}
		for _, tc := range []struct{ field, val string }{
			{"rehearsal.runtime.gnodev_bin", rt.GnodevBin},
			{"rehearsal.runtime.gnokey_bin", rt.GnokeyBin},
			{"rehearsal.runtime.gno_root", rt.GnoRoot},
		} {
			lower := strings.ToLower(tc.val)
			for _, frag := range forbiddenRehearsalPathFragments {
				if frag != "" && strings.Contains(lower, frag) {
					*errs = append(*errs, ValidationError{
						Field:   tc.field,
						Message: fmt.Sprintf("path %q references a production wallet/key directory; rehearsal uses isolated throwaway homes only", tc.val),
					})
					break
				}
			}
		}
		if rt.MaxWorkDirBytes < 0 {
			*errs = append(*errs, ValidationError{Field: "rehearsal.runtime.max_workdir_bytes", Message: "must be >= 0"})
		}
	}
	if r.StorageBudget != nil {
		sb := r.StorageBudget
		if sb.MaxStorageDeltaBytes != nil && *sb.MaxStorageDeltaBytes < 0 {
			*errs = append(*errs, ValidationError{Field: "rehearsal.storage_budget.max_storage_delta_bytes", Message: "must be >= 0"})
		}
		if sb.MaxDepositDeltaUgnot != nil && *sb.MaxDepositDeltaUgnot < 0 {
			*errs = append(*errs, ValidationError{Field: "rehearsal.storage_budget.max_deposit_delta_ugnot", Message: "must be >= 0"})
		}
	}
}

func checkForbiddenKeys(m map[string]any, prefix string, errs *ValidationErrors) {
	for k, v := range m {
		lower := strings.ToLower(k)
		if _, bad := forbiddenSecretKeys[lower]; bad {
			*errs = append(*errs, ValidationError{
				Field:   prefix + "." + k,
				Message: "secret/key material is forbidden in configuration",
			})
		}
		if sub, ok := v.(map[string]any); ok {
			checkForbiddenKeys(sub, prefix+"."+k, errs)
		}
	}
}

// Validate checks schema-compatible semantic constraints on an in-memory Config.
func (c Config) Validate() error {
	return validateSemantics(&c)
}

// CanonicalJSON returns the deterministic canonical JSON representation of the
// normalized configuration (Go encoding/json sorts struct fields in declaration
// order and map keys lexicographically).
func (c Config) CanonicalJSON() ([]byte, error) {
	return json.Marshal(c)
}

// Hash returns the SHA-256 digest of CanonicalJSON formatted as "sha256:<hex>".
func (c Config) Hash() (string, error) {
	b, err := c.CanonicalJSON()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}
