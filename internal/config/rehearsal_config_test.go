package config

import (
	"path/filepath"
	"strings"
	"testing"
)

const rehearsalBaseYAML = `
schema_version: "1.0"
network:
  chain_id: dev
  rpc: http://127.0.0.1:26657
realm:
  package_path: gno.land/r/rootshift/vaultv2
invariants:
  - id: bal
    kind: conservation
    severity: block
    source_path: "$.accounts[*].balance"
    target_path: "$.participants[*].balance"
rehearsal:
  upgrade_mode: new_path_migrate
  source:
    package_path: gno.land/r/rootshift/vaultv1
    source_dir: examples/rehearsal/vault-v1
    query_func: Snapshot
  target:
    package_path: gno.land/r/rootshift/vaultv2
    source_dir: examples/rehearsal/vault-v2
    query_func: Snapshot
  migration:
    adapter: "gnodev-staging"
    entrypoint: ImportState
    args: ["a=1"]
  runtime:
    rpc_host: "127.0.0.1"
    timeout_seconds: 120
`

func TestParseValidRehearsalConfig(t *testing.T) {
	cfg, err := Parse([]byte(rehearsalBaseYAML))
	if err != nil {
		t.Fatalf("valid rehearsal config rejected: %v", err)
	}
	if cfg.Rehearsal.Migration.Entrypoint != "ImportState" {
		t.Fatalf("entrypoint=%q", cfg.Rehearsal.Migration.Entrypoint)
	}
	// The shipped realistic example must parse and validate.
	ex, err := LoadFile(filepath.Join("..", "..", "examples", "rehearsal", "rootshift.yaml"))
	if err != nil {
		t.Fatalf("LoadFile examples/rehearsal/rootshift.yaml: %v", err)
	}
	if ex.Rehearsal == nil || len(ex.Invariants) < 10 {
		t.Fatalf("example rehearsal/invariants incomplete: %+v", ex.Rehearsal)
	}
}

func TestParseRejectsUnsafeRehearsalConfigs(t *testing.T) {
	cases := map[string]string{
		"shell adapter":       strings.Replace(rehearsalBaseYAML, `"gnodev-staging"`, `"shell: rm -rf /"`, 1),
		"custom_cmd adapter":  strings.Replace(rehearsalBaseYAML, `"gnodev-staging"`, `"custom_cmd"`, 1),
		"migrate_cmd adapter": strings.Replace(rehearsalBaseYAML, `"gnodev-staging"`, `"migrate_cmd"`, 1),
		"non-loopback rpc":    strings.Replace(rehearsalBaseYAML, `rpc_host: "127.0.0.1"`, `rpc_host: "0.0.0.0"`, 1),
		"external rpc host":   strings.Replace(rehearsalBaseYAML, `rpc_host: "127.0.0.1"`, `rpc_host: "rpc.onyx.testnets.gno.land"`, 1),
		"new_path same paths": strings.Replace(rehearsalBaseYAML, "package_path: gno.land/r/rootshift/vaultv1", "package_path: gno.land/r/rootshift/vaultv2", 1),
		"bad entrypoint":      strings.Replace(rehearsalBaseYAML, "entrypoint: ImportState", "entrypoint: \"Import State; reboot\"", 1),
		"bad query func":      strings.Replace(rehearsalBaseYAML, "query_func: Snapshot", "query_func: \"Snapshot()\"", 1),
		"unbounded timeout":   strings.Replace(rehearsalBaseYAML, "timeout_seconds: 120", "timeout_seconds: 99999", 1),
		"wallet gno_root":     rehearsalBaseYAML + "",
		"secret in migration": strings.Replace(rehearsalBaseYAML, `args: ["a=1"]`, "args: [\"a=1\"]\n    mnemonic: \"abandon abandon\"", 1),
	}
	// wallet path case: inject gno_root under runtime.
	cases["wallet gno_root"] = strings.Replace(rehearsalBaseYAML, `rpc_host: "127.0.0.1"`, "rpc_host: \"127.0.0.1\"\n    gno_root: \"/home/user/.gnokey/gno\"", 1)

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(raw)); err == nil {
				t.Fatalf("expected rejection for %q", name)
			}
		})
	}
}

func TestParseRejectsSamePathMismatch(t *testing.T) {
	raw := strings.Replace(rehearsalBaseYAML, "upgrade_mode: new_path_migrate", "upgrade_mode: same_path_redeploy", 1)
	if _, err := Parse([]byte(raw)); err == nil {
		t.Fatalf("same_path_redeploy with differing paths must be rejected")
	}
	// matching paths under same_path_redeploy is accepted
	raw2 := strings.Replace(raw, "package_path: gno.land/r/rootshift/vaultv1", "package_path: gno.land/r/rootshift/vaultv2", 1)
	if _, err := Parse([]byte(raw2)); err != nil {
		t.Fatalf("same_path_redeploy with matching paths rejected: %v", err)
	}
}
