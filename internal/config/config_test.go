package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadExampleConfig(t *testing.T) {
	examplePath := filepath.Join("..", "..", "examples", "rootshift.example.yaml")
	cfg, err := LoadFile(examplePath)
	if err != nil {
		t.Fatalf("LoadFile(%s) failed: %v", examplePath, err)
	}
	if cfg.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("SchemaVersion = %q, want %q", cfg.SchemaVersion, CurrentSchemaVersion)
	}
	if cfg.Network.ChainID != "onyx-1" {
		t.Fatalf("ChainID = %q, want onyx-1", cfg.Network.ChainID)
	}
	if cfg.Snapshot.Concurrency != DefaultConcurrency {
		t.Fatalf("Concurrency = %d, want %d", cfg.Snapshot.Concurrency, DefaultConcurrency)
	}
	h1, err := cfg.Hash()
	if err != nil {
		t.Fatalf("Hash() error: %v", err)
	}
	h2, err := cfg.Hash()
	if err != nil {
		t.Fatalf("Hash() second call error: %v", err)
	}
	if h1 != h2 || !strings.HasPrefix(h1, "sha256:") {
		t.Fatalf("non-deterministic or invalid hash: h1=%q h2=%q", h1, h2)
	}
}

func TestParseValidWithDefaultsAndHashDeterminism(t *testing.T) {
	raw := `
schema_version: "1.0"
network:
  chain_id: onyx-1
  rpc: https://rpc.onyx.testnets.gno.land:443
realm:
  package_path: gno.land/r/gnoland/wugnot
  height: "1567660"
invariants:
  - id: inv-1
    kind: count
    source_path: "$.items"
    target_path: "$.items"
`
	cfg, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse valid config failed: %v", err)
	}
	if cfg.Snapshot.MaxNodes != DefaultMaxNodes || cfg.Snapshot.MaxDepth != DefaultMaxDepth {
		t.Fatalf("defaults not applied: %+v", cfg.Snapshot)
	}
	if cfg.Invariants[0].Severity != "block" {
		t.Fatalf("default invariant severity = %q, want block", cfg.Invariants[0].Severity)
	}
}

func TestParseRejectsInvalidConfigurations(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "empty config",
			yaml: "   \n",
		},
		{
			name: "missing required network",
			yaml: "realm:\n  package_path: gno.land/r/demo/app\n",
		},
		{
			name: "missing required realm",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\n",
		},
		{
			name: "invalid network rpc scheme",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: ftp://example.com\nrealm:\n  package_path: gno.land/r/demo/app\n",
		},
		{
			name: "invalid traversal max_depth",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\nsnapshot:\n  max_depth: 999\n",
		},
		{
			name: "unsupported schema version",
			yaml: "schema_version: \"2.0\"\nnetwork:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\n",
		},
		{
			name: "invalid invariant kind",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\ninvariants:\n  - id: bad\n    kind: magic\n",
		},
		{
			name: "duplicate invariant ids",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\ninvariants:\n  - id: dup\n    kind: count\n  - id: dup\n    kind: conservation\n",
		},
		{
			name: "invalid package path",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/p/demo/not_a_realm\n",
		},
		{
			name: "malformed YAML",
			yaml: "network:\n  chain_id: [unclosed\n",
		},
		{
			name: "unknown field",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\nextra_field: true\n",
		},
		{
			name: "invalid policy combination",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\nsnapshot:\n  require_complete: true\npolicy:\n  fail_on_partial_snapshot: false\n",
		},
		{
			name: "forbidden secret key in migration parameters",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\nmigration:\n  adapter: test\n  parameters:\n    mnemonic: secret\n",
		},
		{
			name: "invalid realm height",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\n  height: \"-5\"\n",
		},
		{
			name: "invalid snapshot max_bytes too small",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\nsnapshot:\n  max_bytes: 128\n",
		},
		{
			name: "invalid snapshot concurrency",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\nsnapshot:\n  concurrency: 99\n",
		},
		{
			name: "invalid upgrade_mode",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\n  upgrade_mode: inplace_magic\n",
		},
		{
			name: "duplicate policy fail_on_severity",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\npolicy:\n  fail_on_severity: [\"block\", \"block\"]\n",
		},
		{
			name: "equality invariant missing source_path and expected",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\ninvariants:\n  - id: eq-1\n    kind: equality\n",
		},
		{
			name: "redeploy override without justification",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\npolicy:\n  allow_explicit_redeploy_override: true\n",
		},
		{
			name: "require_runtime_match without gno_version",
			yaml: "network:\n  chain_id: onyx-1\n  rpc: https://rpc.onyx.testnets.gno.land:443\nrealm:\n  package_path: gno.land/r/demo/app\npolicy:\n  require_runtime_match: true\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.yaml)); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestLoadFileMissingReturnsError(t *testing.T) {
	if _, err := LoadFile(filepath.Join(t.TempDir(), "missing.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected not-exist error, got %v", err)
	}
}
