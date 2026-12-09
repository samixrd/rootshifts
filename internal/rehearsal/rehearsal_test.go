package rehearsal

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/report"
)

const fakeSrcSnapshot = `{"schema_version":1,"accounts":[{"id":"alice","balance":100000},{"id":"bob","balance":250000}],"pending":[{"id":"w-001","account":"alice","amount":5000}],"treasury":"g1treasury","fee_bps":250,"counter":3}`
const fakeDstSnapshot = `{"schema_version":2,"participants":[{"id":"alice","balance":100000},{"id":"bob","balance":250000}],"withdrawals":[{"id":"w-001","account":"alice","amount":5000}],"reserve":"g1treasury","fee_bps":250,"sequence":3}`

// fakeChainServer implements just enough of the Gno RPC surface for the
// orchestrator: /status, vm/qeval_json, vm/qstorage. Graph queries fail,
// which must surface as incomplete evidence (never a false ALLOW).
func fakeChainServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"node_info":{"network":"dev","version":"v1.8.0-rc.1"},"sync_info":{"latest_block_height":"12","latest_block_time":"2026-01-01T00:00:00Z","catching_up":false},"build_version":"v1.8.0-rc.1"}}`))
	})
	mux.HandleFunc("/abci_query", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		path := strings.Trim(q.Get("path"), "\"")
		dataHex := strings.Trim(q.Get("data"), "\"")
		dataHex = strings.TrimPrefix(dataHex, "0x")
		raw, _ := hex.DecodeString(dataHex)
		var payload []byte
		switch path {
		case "vm/qeval_json":
			snap := fakeSrcSnapshot
			if strings.Contains(string(raw), "vaultv2") {
				snap = fakeDstSnapshot
			}
			inner, _ := json.Marshal(map[string]any{"results": []map[string]any{{"V": map[string]any{"@type": "string", "value": snap}}}})
			payload = inner
		case "vm/qstorage":
			if strings.Contains(string(raw), "vaultv2") {
				payload = []byte("storage: 1400, deposit: 150000ugnot")
			} else {
				payload = []byte("storage: 1000, deposit: 100000ugnot")
			}
		case "vm/qpkg_json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"response":{"ResponseBase":{"Error":{"codespace":"sdk","code":1},"Data":null,"Log":"package not found"},"Key":null,"Value":null,"Proof":null,"Height":"0"}}}`))
			return
		default:
			payload = []byte("{}")
		}
		resp := map[string]any{"result": map[string]any{"response": map[string]any{
			"ResponseBase": map[string]any{"Error": nil, "Data": base64.StdEncoding.EncodeToString(payload), "Log": ""},
			"Key":          nil, "Value": nil, "Proof": nil, "Height": "12",
		}}}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
	return httptest.NewServer(mux)
}

type fakeHandle struct {
	srv     *httptest.Server
	addr    string
	stopped bool
}

func (h *fakeHandle) RPCAddress() string { return h.addr }
func (h *fakeHandle) Logs() string       { return "" }
func (h *fakeHandle) Stop(_ context.Context) error {
	if !h.stopped {
		h.stopped = true
		h.srv.Close()
	}
	return nil
}

type fakeBackend struct {
	failMigration bool
	blockOnDeploy bool
	deploys       []string
	calls         []string
}

func (f *fakeBackend) PrepareKey(ctx context.Context, _ string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "g1fake000000000000000000000000000000000000", nil
}

func (f *fakeBackend) StartNode(_ context.Context, _ NodeStartOptions) (NodeHandle, error) {
	srv := fakeChainServer()
	u, _ := url.Parse(srv.URL)
	return &fakeHandle{srv: srv, addr: u.Host}, nil
}

func (f *fakeBackend) DeployPackage(ctx context.Context, opts DeployOptions) error {
	if f.blockOnDeploy {
		<-ctx.Done()
		return ctx.Err()
	}
	f.deploys = append(f.deploys, opts.PackagePath)
	return nil
}

func (f *fakeBackend) CallFunc(_ context.Context, opts CallOptions) error {
	f.calls = append(f.calls, opts.PackagePath+"."+opts.Func)
	if f.failMigration && opts.Func == "ImportState" {
		return errors.New("simulated migration panic")
	}
	return nil
}

func rehearsalTestConfig(t *testing.T, adapter string) config.Config {
	t.Helper()
	dir := t.TempDir()
	mkPkg := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "state.gno"), []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "gnomod.toml"), []byte("module=\"x\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(p)
	}
	srcDir, dstDir := mkPkg("v1"), mkPkg("v2")
	raw := fmt.Sprintf(`
schema_version: "1.0"
network:
  chain_id: dev
  rpc: http://127.0.0.1:26657
realm:
  package_path: gno.land/r/rootshift/vaultv2
  upgrade_mode: new_path_migrate
snapshot:
  require_complete: false
invariants:
  - id: bal-cons
    kind: conservation
    severity: block
    source_path: "$.accounts[*].balance"
    target_path: "$.participants[*].balance"
  - id: treasury-eq
    kind: equality
    severity: block
    source_path: "$.treasury"
    target_path: "$.reserve"
  - id: storage-ok
    kind: storage_delta
    severity: block
    max_storage_delta_bytes: 20000
rehearsal:
  upgrade_mode: new_path_migrate
  source:
    package_path: gno.land/r/rootshift/vaultv1
    source_dir: %q
    query_func: Snapshot
  target:
    package_path: gno.land/r/rootshift/vaultv2
    source_dir: %q
    query_func: Snapshot
  migration:
    adapter: %q
    entrypoint: ImportState
    args: ["a", "b", "c", "250", "3"]
  runtime:
    rpc_host: "127.0.0.1"
    timeout_seconds: 60
`, srcDir, dstDir, adapter)
	cfg, err := config.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("parse test config: %v", err)
	}
	return cfg
}

func TestRunFakeValidFlowInvariantsAndCleanup(t *testing.T) {
	fb := &fakeBackend{}
	cfg := rehearsalTestConfig(t, "gnokey")
	res := Run(context.Background(), cfg, RunOptions{Backend: fb})
	if res.Error != "" {
		t.Fatalf("unexpected execution error: %s (timeline: %+v)", res.Error, res.Timeline)
	}
	if !res.CleanupOK {
		t.Fatalf("cleanup not ok: %s", res.CleanupError)
	}
	for _, r := range res.Invariants.Results {
		if r.Status != "PASS" {
			t.Fatalf("invariant %s: got %s (%s)", r.ID, r.Status, r.Explanation)
		}
	}
	// Graph capture against the fake fails -> snapshot evidence incomplete ->
	// decision must NOT be ALLOW.
	if res.Report.Policy.Decision == analyzer.DecisionAllow {
		t.Fatalf("incomplete graph evidence produced ALLOW")
	}
	if err := report.Validate(res.Report); err != nil {
		t.Fatalf("canonical report invalid: %v", err)
	}
	steps := map[string]bool{}
	for _, ev := range res.Timeline {
		steps[ev.Step] = true
	}
	for _, want := range []string{"provision_workspace", "prepare_key", "start_source_node", "deploy_source", "capture_before", "deploy_target", "execute_migration", "capture_after"} {
		if !steps[want] {
			t.Fatalf("timeline missing step %q: %v", want, steps)
		}
	}
	if len(fb.deploys) != 2 || len(fb.calls) != 1 {
		t.Fatalf("backend calls: deploys=%v calls=%v", fb.deploys, fb.calls)
	}
	// Evidence bundle + manifest.
	dir := filepath.Join(t.TempDir(), "evidence")
	man, err := WriteEvidenceBundle(dir, res)
	if err != nil {
		t.Fatalf("WriteEvidenceBundle: %v", err)
	}
	names := map[string]bool{}
	for _, a := range man.Artifacts {
		names[a.Name] = true
	}
	for _, want := range []string{"report.json", "report.md", "before.json", "after.json", "invariants.json", "timeline.json"} {
		if !names[want] {
			t.Fatalf("manifest missing %q: %v", want, names)
		}
		if _, serr := os.Stat(filepath.Join(dir, want)); serr != nil {
			t.Fatalf("evidence file %q missing: %v", want, serr)
		}
	}
}

func TestRunFakeMigrationFailureBlocksAndCleansUp(t *testing.T) {
	fb := &fakeBackend{failMigration: true}
	cfg := rehearsalTestConfig(t, "gnokey")
	res := Run(context.Background(), cfg, RunOptions{Backend: fb})
	if res.Error == "" {
		t.Fatalf("expected execution error recorded")
	}
	if res.Report.Policy.Decision != analyzer.DecisionBlock {
		t.Fatalf("migration failure decision: got %s want BLOCK (findings=%+v)", res.Report.Policy.Decision, res.Report.Findings)
	}
	if !res.CleanupOK {
		t.Fatalf("cleanup failed: %s", res.CleanupError)
	}
}

func TestRunFakeCancellationNeverAllows(t *testing.T) {
	fb := &fakeBackend{blockOnDeploy: true}
	cfg := rehearsalTestConfig(t, "gnokey")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	res := Run(ctx, cfg, RunOptions{Backend: fb})
	if !res.Interrupted {
		t.Fatalf("expected Interrupted=true (timeline=%+v err=%q)", res.Timeline, res.Error)
	}
	if res.Report.Policy.Decision == analyzer.DecisionAllow {
		t.Fatalf("interrupted rehearsal produced ALLOW")
	}
	if !res.CleanupOK {
		t.Fatalf("cleanup after cancel failed: %s", res.CleanupError)
	}
}

func TestAllocateLoopbackPortRejectsNonLoopback(t *testing.T) {
	for _, bad := range []string{"0.0.0.0", "192.168.1.10", "::"} {
		if _, err := AllocateLoopbackPort(bad); err == nil {
			t.Fatalf("AllocateLoopbackPort(%q) must be rejected", bad)
		}
	}
	addr, err := AllocateLoopbackPort("127.0.0.1")
	if err != nil || !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatalf("loopback alloc: addr=%q err=%v", addr, err)
	}
}

func TestBuildGenesisTxsFileUnsigned(t *testing.T) {
	p := filepath.Join(t.TempDir(), "txs.jsonl")
	err := BuildGenesisTxsFile(p, StagingCallerAddress, StagingCallerPubKey, []GenesisCall{{PackagePath: "gno.land/r/rootshift/vaultv2", Func: "ImportState", Args: []string{"a=1"}}})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	s := string(data)
	if !strings.Contains(s, `"/vm.m_call"`) && !strings.Contains(s, "/vm.m_call") {
		t.Fatalf("tx must be MsgCall: %s", s)
	}
	if !strings.Contains(s, `"signature":""`) {
		t.Fatalf("tx must be unsigned: %s", s)
	}
	if err := BuildGenesisTxsFile(p, StagingCallerAddress, StagingCallerPubKey, nil); err == nil {
		t.Fatalf("empty calls must error")
	}
}

func TestRunWithoutRehearsalConfigBlocked(t *testing.T) {
	cfg, err := config.Parse([]byte("network:\n  chain_id: dev\n  rpc: http://127.0.0.1:26657\nrealm:\n  package_path: gno.land/r/rootshift/vaultv2\n"))
	if err != nil {
		t.Fatal(err)
	}
	res := Run(context.Background(), cfg, RunOptions{})
	if res.Report.Policy.Decision != analyzer.DecisionBlock {
		t.Fatalf("missing rehearsal config: got %s want BLOCK", res.Report.Policy.Decision)
	}
	if !res.CleanupOK {
		t.Fatalf("cleanup should be ok (nothing provisioned)")
	}
}
