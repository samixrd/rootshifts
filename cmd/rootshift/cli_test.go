package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/report"
)

// fakeRPC serves /status + /abci_query(qstorage ERROR app-level for unknown
// packages is fine; snapshot root fails -> FAILED snapshot path exercised).
func fakeRPC(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"node_info":{"network":"dev","version":"v1.8.0-rc.1"},"sync_info":{"latest_block_height":"7","latest_block_time":"2026-01-01T00:00:00Z","catching_up":false},"build_version":"v1.8.0-rc.1"}}`))
	})
	mux.HandleFunc("/abci_query", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		path := strings.Trim(q.Get("path"), "\"")
		var payload []byte
		if path == "vm/qstorage" {
			payload = []byte("storage: 4242, deposit: 424242ugnot")
		} else {
			payload = []byte("{}")
		}
		resp := map[string]any{"result": map[string]any{"response": map[string]any{
			"ResponseBase": map[string]any{"Error": nil, "Data": base64.StdEncoding.EncodeToString(payload), "Log": ""},
			"Key":          nil, "Value": nil, "Proof": nil, "Height": "7",
		}}}
		_ = json.NewEncoder(w).Encode(resp)
	})
	return httptest.NewServer(mux)
}

func writeConfig(t *testing.T, rpc string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "rootshift.yaml")
	raw := `
schema_version: "1.0"
network:
  chain_id: dev
  rpc: ` + rpc + `
realm:
  package_path: gno.land/r/rootshift/vaultv2
snapshot:
  require_complete: false
`
	if err := os.WriteFile(p, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestVersionAndHelpExitCodes(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"--version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "rootshift version") {
		t.Fatalf("version: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "gate") {
		t.Fatalf("help: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"bogus"}, &out, &errBuf); code != exitError {
		t.Fatalf("unknown command: code=%d want 1", code)
	}
	out.Reset()
	if code := run(nil, &out, &errBuf); code != exitError {
		t.Fatalf("no args: code=%d want 1", code)
	}
	for _, sub := range []string{"gate", "check", "inspect", "rehearse", "verify", "init"} {
		out.Reset()
		errBuf.Reset()
		if code := run([]string{sub, "--help"}, &out, &errBuf); code != 0 {
			t.Fatalf("%s --help: code=%d want 0 (out=%q err=%q)", sub, code, out.String(), errBuf.String())
		}
		if !strings.Contains(out.String(), "Usage: rootshift "+sub) {
			t.Fatalf("%s --help missing usage: %q", sub, out.String())
		}
	}
}

func TestRehearseMissingGnoRootIsCleanExit1(t *testing.T) {
	t.Setenv("GNOROOT", "")
	t.Setenv("GNO_ROOT", "")
	var stdout, stderr bytes.Buffer
	code := cmdRehearse([]string{"--config", filepath.Join("..", "..", "examples", "rehearsal", "rootshift.yaml")}, &stdout, &stderr)
	if code != exitError {
		t.Fatalf("missing GNOROOT: code=%d want 1 (stdout=%s stderr=%s)", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "GNOROOT") {
		t.Fatalf("error must name GNOROOT remedy: %q", stderr.String())
	}
	// Gate path shares the same preflight.
	stdout.Reset()
	stderr.Reset()
	if code := cmdGate([]string{"--config", filepath.Join("..", "..", "examples", "rehearsal", "rootshift.yaml")}, &stdout, &stderr); code != exitError {
		t.Fatalf("gate missing GNOROOT: code=%d want 1", code)
	}
}

func TestDecisionExitMapping(t *testing.T) {
	cases := []struct {
		dec  analyzer.PolicyDecision
		want int
	}{
		{analyzer.DecisionAllow, 0},
		{analyzer.DecisionWarn, 0},
		{analyzer.DecisionBlock, 2},
		{analyzer.DecisionIncomplete, 3},
		{"", 1},
	}
	for _, tc := range cases {
		if got := exitForDecision(tc.dec); got != tc.want {
			t.Errorf("decision %q: got %d want %d", tc.dec, got, tc.want)
		}
	}
}

func TestInitGeneratesValidConfigAndRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "rootshift.yaml")
	var stdout, stderr bytes.Buffer
	if code := cmdInit([]string{"--realm", "gno.land/r/acme/vault", "--output", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("init: code=%d err=%s", code, stderr.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "mnemonic") || strings.Contains(string(data), "private") {
		t.Fatalf("generated config must contain no secrets: %s", data)
	}
	// Second run without --force must refuse (exit 1) and not truncate.
	if code := cmdInit([]string{"--realm", "gno.land/r/acme/vault", "--output", out}, &stdout, &stderr); code != exitError {
		t.Fatalf("overwrite refusal: code=%d want 1", code)
	}
	if code := cmdInit([]string{"--realm", "gno.land/r/acme/vault", "--output", out, "--force"}, &stdout, &stderr); code != 0 {
		t.Fatalf("forced init: code=%d err=%s", code, stderr.String())
	}
	// gnomod derivation
	modDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(modDir, "gnomod.toml"), []byte("module = \"gno.land/r/acme/derived\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out2 := filepath.Join(modDir, "rootshift.yaml")
	if code := cmdInit([]string{"--dir", modDir, "--output", out2}, &stdout, &stderr); code != 0 {
		t.Fatalf("gnomod init: code=%d err=%s", code, stderr.String())
	}
	b2, _ := os.ReadFile(out2)
	if !strings.Contains(string(b2), "gno.land/r/acme/derived") {
		t.Fatalf("derived realm missing: %s", b2)
	}
}

func TestCheckAndInspectAgainstFakeRPC(t *testing.T) {
	srv := fakeRPC(t)
	defer srv.Close()
	cfgPath := writeConfig(t, srv.URL)
	outDir := filepath.Join(t.TempDir(), "check-out")
	var stdout, stderr bytes.Buffer
	code := cmdCheck([]string{"--config", cfgPath, "--output", outDir, "--format", "json"}, &stdout, &stderr)
	// Fake qpkg returns {} -> snapshot FAILED -> analyzer BLOCK (exit 2).
	// The invariant of the contract: never ALLOW on failed evidence.
	if code == 0 {
		t.Fatalf("check on failed-evidence fake RPC returned exit 0; stdout=%s stderr=%s", stdout.String(), stderr.String())
	}
	if code != exitBlock {
		t.Fatalf("check exit: got %d want BLOCK=2 (stdout=%s)", code, stdout.String())
	}
	repData, err := os.ReadFile(filepath.Join(outDir, "report.json"))
	if err != nil {
		t.Fatalf("report.json missing: %v (stderr=%s)", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(repData, &rep); err != nil {
		t.Fatal(err)
	}
	if err := report.Validate(rep); err != nil {
		t.Fatalf("report invalid: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "SHA256SUMS.txt")); err != nil {
		t.Fatalf("SHA256SUMS.txt missing: %v", err)
	}
	// inspect: root query fails -> exit 1 but FAILED snapshot artifact kept.
	outDir2 := filepath.Join(t.TempDir(), "inspect-out")
	stdout.Reset()
	stderr.Reset()
	if code := cmdInspect([]string{"--config", cfgPath, "--output", outDir2}, &stdout, &stderr); code != exitError {
		t.Fatalf("inspect on fake RPC: code=%d want 1", code)
	}
	if _, err := os.Stat(filepath.Join(outDir2, "snapshot.json")); err != nil {
		t.Fatalf("inspect snapshot.json missing: %v", err)
	}
	// bad format rejected deterministically
	if code := cmdCheck([]string{"--config", cfgPath, "--format", "yaml"}, &stdout, &stderr); code != exitError {
		t.Fatalf("bad --format: code=%d want 1", code)
	}
	// missing config -> exit 1
	if code := cmdCheck([]string{"--config", filepath.Join(t.TempDir(), "nope.yaml")}, &stdout, &stderr); code != exitError {
		t.Fatalf("missing config: code=%d want 1", code)
	}
}

func TestGateWithoutRehearsalOrLiveEvidenceIncomplete(t *testing.T) {
	srv := fakeRPC(t)
	defer srv.Close()
	cfgPath := writeConfig(t, srv.URL)
	outDir := filepath.Join(t.TempDir(), "gate-out")
	var stdout, stderr bytes.Buffer
	code := cmdGate([]string{"--config", cfgPath, "--output", outDir}, &stdout, &stderr)
	// Live snapshot root fails and no rehearsal configured -> INCOMPLETE (3).
	if code == exitBlock {
		// Analyzer BLOCK on FAILED snapshot is also an acceptable honest
		// outcome when inspect captured FAILED evidence; never 0.
		t.Logf("gate returned BLOCK (acceptable failed-evidence outcome)")
	} else if code != exitIncomplete {
		t.Fatalf("gate no-evidence: code=%d want 3 (stdout=%s stderr=%s)", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "gate.json")); err != nil {
		t.Fatalf("gate.json missing: %v", err)
	}
}

func TestBundleSecretScanAndSums(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bundle")
	if err := writeBundle(dir, map[string][]byte{"ok.json": []byte(`{"a":1}`)}); err != nil {
		t.Fatal(err)
	}
	sums, _ := os.ReadFile(filepath.Join(dir, "SHA256SUMS.txt"))
	parts := strings.Fields(string(sums))
	if len(parts) < 2 || len(parts[0]) != 64 {
		t.Fatalf("SHA256SUMS malformed: %q", sums)
	}
	if _, err := hex.DecodeString(parts[0]); err != nil {
		t.Fatalf("sum not hex: %v", err)
	}
	bad := filepath.Join(t.TempDir(), "bad")
	if err := writeBundle(bad, map[string][]byte{"x.json": []byte(`{"mnemonic":"abandon abandon"}`)}); err == nil {
		t.Fatalf("secret scan must refuse mnemonic-bearing artifacts")
	}
	if _, err := os.Stat(filepath.Join(bad, "x.json")); !os.IsNotExist(err) {
		t.Fatalf("secret artifact must not be written")
	}
}

// TestReadmeExampleConfigValidates guards the README's published config
// example: the first fenced yaml block in README.md must parse through the
// real config validator (claim-audit C21).
func TestReadmeExampleConfigValidates(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	start := strings.Index(text, "```yaml")
	if start < 0 {
		t.Fatal("README has no yaml example block")
	}
	rest := text[start+len("```yaml"):]
	end := strings.Index(rest, "```")
	if end < 0 {
		t.Fatal("unterminated yaml block in README")
	}
	block := strings.TrimSpace(rest[:end])
	if !strings.Contains(block, "rehearsal:") {
		t.Fatalf("expected rehearsal example in README block, got: %.80q", block)
	}
	// The example uses flow mappings with a truncation marker in prose only;
	// require fully concrete args (no ellipsis placeholders).
	if strings.Contains(block, "…") || strings.Contains(block, "...") {
		t.Fatalf("README example contains placeholder text:\n%s", block)
	}
	if _, err := config.Parse([]byte(block)); err != nil {
		t.Fatalf("README example fails config validation: %v", err)
	}
}

func TestVerifyExpectedComparison(t *testing.T) {
	exp := expectedReport{TargetPackage: "gno.land/r/a/b", RuntimeVersion: "v1", SnapshotHash: "sha256:abc", Policy: struct {
		Decision string `json:"decision"`
	}{Decision: "ALLOW"}}
	rep := report.Report{TargetPackage: "gno.land/r/a/b", RuntimeVersion: "v1", SnapshotHash: "sha256:abc"}
	if blocking, notes := compareExpected(exp, rep); len(blocking) != 0 || len(notes) != 0 {
		t.Fatalf("identical expectations must match: blocking=%v notes=%v", blocking, notes)
	}
	// Hash-only drift (volatile height binding) is a note, never blocking.
	rep.SnapshotHash = "sha256:xyz"
	if blocking, notes := compareExpected(exp, rep); len(blocking) != 0 || len(notes) == 0 {
		t.Fatalf("hash-only drift must be a note: blocking=%v notes=%v", blocking, notes)
	}
	rep2 := rep
	rep2.SnapshotHash = "sha256:abc"
	exp.Policy.Decision = "BLOCK"
	if blocking, _ := compareExpected(exp, rep2); len(blocking) == 0 {
		t.Fatalf("BLOCK expected decision must mismatch")
	}
}

func TestRehearseMissingConfigAndRuntimeErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := cmdRehearse([]string{"--config", filepath.Join(t.TempDir(), "nope.yaml")}, &stdout, &stderr); code != exitError {
		t.Fatalf("rehearse missing config: code=%d want 1", code)
	}
	// Config without rehearsal section -> exit 1 (runtime preflight), not BLOCK.
	cfgPath := writeConfig(t, "http://127.0.0.1:26657")
	if code := cmdRehearse([]string{"--config", cfgPath}, &stdout, &stderr); code != exitError {
		t.Fatalf("rehearse no-section: code=%d want 1 (stderr=%s)", code, stderr.String())
	}
}
