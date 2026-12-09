package analyzer

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

type mockClient struct {
	status chain.Status
	abci   chain.ABCIResponse
	err    error
}

func (m *mockClient) Status(ctx context.Context) (chain.Status, error) {
	return m.status, nil
}

func (m *mockClient) ABCIQuery(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error) {
	return m.abci, m.err
}

type mockProofVerifier struct {
	verified bool
	detail   string
	err      error
}

func (m mockProofVerifier) VerifyProof(resp chain.ABCIResponse) (bool, string, error) {
	return m.verified, m.detail, m.err
}

func boolPtr(b bool) *bool    { return &b }
func int64Ptr(v int64) *int64 { return &v }

func baseValidConfig() config.Config {
	h := "1567660"
	return config.Config{
		SchemaVersion: config.CurrentSchemaVersion,
		Network: config.NetworkConfig{
			ChainID:    "onyx-1",
			RPC:        "https://rpc.onyx.testnets.gno.land:443",
			GnoVersion: "v1.8.0-rc.1",
		},
		Realm: config.RealmConfig{
			PackagePath: "gno.land/r/gnoland/wugnot",
			Height:      &h,
			UpgradeMode: "new_path_migrate",
		},
		Snapshot: config.SnapshotConfig{
			MaxNodes:        1000,
			MaxEdges:        2000,
			MaxDepth:        32,
			MaxBytes:        1024 * 1024,
			TimeoutSeconds:  60,
			Concurrency:     2,
			RequireComplete: boolPtr(true),
		},
	}
}

func baseCompleteSnapshot() snapshot.Snapshot {
	return snapshot.Snapshot{
		SchemaVersion:         snapshot.SchemaVersion,
		PackagePath:           "gno.land/r/gnoland/wugnot",
		ChainID:               "onyx-1",
		RuntimeVersion:        "v1.8.0-rc.1",
		RequestedHeight:       1567660,
		ObservedLatestHeight:  1567660,
		RootResponseHeight:    1567660,
		RootHasResponseHeight: true,
		RootHeightBinding:     chain.HeightBindingMatched,
		RootProofAvailable:    true,
		Completeness:          snapshot.CompletenessComplete,
		CanonicalHash:         "sha256:deadbeef",
		EvidenceClassifications: []chain.EvidenceClass{
			chain.EvidenceRPCObserved,
		},
	}
}

func baseVerifiedObservations() Observations {
	return Observations{
		Storage: &StorageObservation{
			PackagePath:       "gno.land/r/gnoland/wugnot",
			RequestedHeight:   1567660,
			ResponseHeight:    1567660,
			HasResponseHeight: true,
			HeightBinding:     chain.HeightBindingMatched,
			ProofAvailable:    true,
			EvidenceClass:     EvidenceRPCObserved,
			RuntimeVersion:    "v1.8.0-rc.1",
			ParseStatus:       StorageParsed,
			Metrics: &StorageMetrics{
				StorageBytes: 100010,
				DepositUgnot: 10001000,
				DepositUnit:  "ugnot_implicit",
			},
		},
		ProofVerifier: mockProofVerifier{verified: true, detail: "app_hash_ok"},
	}
}

func TestParseQStorageFromCapturedOnyxFixture(t *testing.T) {
	path := filepath.Join("..", "..", "validation", "evidence", "phase1-finalization", "onyx-readonly-20261202T074936898Z.json")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("captured Onyx fixture absent (public export excludes validation/evidence): %v", err)
	}
	if err != nil {
		t.Fatalf("read Onyx fixture: %v", err)
	}
	var evidence struct {
		Queries []struct {
			Name        string `json:"name"`
			DecodedData string `json:"decoded_data"`
		} `json:"queries"`
	}
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	var qstoragePayload string
	for _, q := range evidence.Queries {
		if q.Name == "qstorage" {
			qstoragePayload = q.DecodedData
			break
		}
	}
	if qstoragePayload == "" {
		t.Fatal("missing qstorage payload in fixture")
	}

	m, err := ParseQStoragePayload([]byte(qstoragePayload))
	if err != nil {
		t.Fatalf("ParseQStoragePayload: %v", err)
	}
	if m.StorageBytes != 100010 || m.DepositUgnot != 10001000 {
		t.Fatalf("unexpected metrics: %+v", m)
	}
}

func TestParseQStorageRejectsMalformedAndOverflow(t *testing.T) {
	bad := []string{
		"",
		"   ",
		"storage: 10",
		"storage: -1, deposit: 100",
		"storage: 10, deposit: 99999999999999999999999",
		"storage: 10, storage: 20",
		"storage: 10, deposit: 100gnot",
		"foo: 10, bar: 20",
		"\xff\xfe",
	}
	for _, s := range bad {
		if _, err := ParseQStoragePayload([]byte(s)); err == nil {
			t.Fatalf("expected error for %q, got nil", s)
		}
	}
}

func FuzzParseQStoragePayload(f *testing.F) {
	f.Add([]byte("storage: 100010, deposit: 10001000"))
	f.Add([]byte("storage: 0, deposit: 0ugnot"))
	f.Add([]byte("storage: -5, deposit: 1"))
	f.Fuzz(func(t *testing.T, data []byte) {
		m, err := ParseQStoragePayload(data)
		if err == nil {
			if m.StorageBytes < 0 || m.DepositUgnot < 0 {
				t.Fatalf("negative parsed values: %+v", m)
			}
		}
	})
}

func TestAnalyzeAllRulesAllowAndDeterminism(t *testing.T) {
	in := AnalysisInput{
		Config:       baseValidConfig(),
		Snapshot:     baseCompleteSnapshot(),
		Observations: baseVerifiedObservations(),
	}
	r1, err := Analyze(context.Background(), in)
	if err != nil {
		t.Fatalf("Analyze 1: %v", err)
	}
	r2, err := Analyze(context.Background(), in)
	if err != nil {
		t.Fatalf("Analyze 2: %v", err)
	}

	if r1.Policy.Decision != DecisionAllow {
		t.Fatalf("Decision = %s, want ALLOW (reasons=%v)", r1.Policy.Decision, r1.Policy.Reasons)
	}
	if len(r1.Findings) != 7 {
		t.Fatalf("expected 7 findings, got %d", len(r1.Findings))
	}
	if !reflect.DeepEqual(r1.Findings, r2.Findings) || !reflect.DeepEqual(r1.Policy, r2.Policy) {
		t.Fatal("Analyze output is not deterministic across identical runs")
	}
}

func TestRuleOutcomesPassFailUnverifiedAndPolicies(t *testing.T) {
	t.Run("partial snapshot yields INCOMPLETE under require_complete", func(t *testing.T) {
		in := AnalysisInput{
			Config:       baseValidConfig(),
			Snapshot:     baseCompleteSnapshot(),
			Observations: baseVerifiedObservations(),
		}
		in.Snapshot.Completeness = snapshot.CompletenessPartial
		res, err := Analyze(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if res.Policy.Decision != DecisionBlock {
			t.Fatalf("Decision = %s, want BLOCK when require_complete=true and snapshot PARTIAL", res.Policy.Decision)
		}
	})

	t.Run("failed snapshot yields BLOCK", func(t *testing.T) {
		in := AnalysisInput{
			Config:       baseValidConfig(),
			Snapshot:     baseCompleteSnapshot(),
			Observations: baseVerifiedObservations(),
		}
		in.Snapshot.Completeness = snapshot.CompletenessFailed
		res, _ := Analyze(context.Background(), in)
		if res.Policy.Decision != DecisionBlock {
			t.Fatalf("Decision = %s, want BLOCK", res.Policy.Decision)
		}
	})

	t.Run("proof present without verifier stays UNVERIFIED and triggers INCOMPLETE when required", func(t *testing.T) {
		cfg := baseValidConfig()
		cfg.Policy = &config.PolicyConfig{
			RequireProofForSelectedChecks: []string{"RS-PROOF-001"},
		}
		obs := baseVerifiedObservations()
		obs.ProofVerifier = nil

		res, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     baseCompleteSnapshot(),
			Observations: obs,
		})
		if res.Policy.Decision != DecisionIncomplete {
			t.Fatalf("Decision = %s, want INCOMPLETE", res.Policy.Decision)
		}
		for _, f := range res.Findings {
			if f.RuleID == "RS-PROOF-001" && f.Status != StatusUnverified {
				t.Fatalf("RS-PROOF-001 status = %s, want UNVERIFIED", f.Status)
			}
		}
	})

	t.Run("invalid proof fails CRITICAL", func(t *testing.T) {
		obs := baseVerifiedObservations()
		obs.ProofVerifier = mockProofVerifier{verified: false, err: errors.New("bad merkle root")}
		res, _ := Analyze(context.Background(), AnalysisInput{
			Config:       baseValidConfig(),
			Snapshot:     baseCompleteSnapshot(),
			Observations: obs,
		})
		if res.Policy.Decision != DecisionBlock {
			t.Fatalf("Decision = %s, want BLOCK", res.Policy.Decision)
		}
	})

	t.Run("response height zero stays UNVERIFIED and triggers INCOMPLETE under require_height_binding", func(t *testing.T) {
		cfg := baseValidConfig()
		cfg.Policy = &config.PolicyConfig{RequireHeightBinding: boolPtr(true)}
		snap := baseCompleteSnapshot()
		snap.RootResponseHeight = 0
		snap.RootHeightBinding = chain.HeightBindingResponseHeightZero

		res, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     snap,
			Observations: baseVerifiedObservations(),
		})
		if res.Policy.Decision != DecisionIncomplete {
			t.Fatalf("Decision = %s, want INCOMPLETE", res.Policy.Decision)
		}
	})

	t.Run("runtime mismatch fails and ambiguity is UNVERIFIED", func(t *testing.T) {
		snap := baseCompleteSnapshot()
		snap.RuntimeVersion = "v1.9.0"
		res, _ := Analyze(context.Background(), AnalysisInput{
			Config:       baseValidConfig(),
			Snapshot:     snap,
			Observations: baseVerifiedObservations(),
		})
		if res.Policy.Decision != DecisionBlock {
			t.Fatalf("Decision = %s, want BLOCK on runtime mismatch", res.Policy.Decision)
		}

		cfg := baseValidConfig()
		cfg.Policy = &config.PolicyConfig{RequireRuntimeMatch: boolPtr(true)}
		snap.RuntimeVersion = ""
		res2, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     snap,
			Observations: baseVerifiedObservations(),
		})
		if res2.Policy.Decision != DecisionIncomplete {
			t.Fatalf("Decision = %s, want INCOMPLETE on missing runtime version with require_runtime_match", res2.Policy.Decision)
		}
	})

	t.Run("redeploy privacy uncertainty vs confirmed private redeploy vs explicit override", func(t *testing.T) {
		cfg := baseValidConfig()
		cfg.Realm.UpgradeMode = "same_path_redeploy"

		// Missing privacy info -> UNVERIFIED (WARN), not BLOCK
		resUncertain, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     baseCompleteSnapshot(),
			Observations: baseVerifiedObservations(),
		})
		if resUncertain.Policy.Decision != DecisionWarn {
			t.Fatalf("Decision = %s, want WARN when redeploy privacy is unverified", resUncertain.Policy.Decision)
		}

		// Confirmed existing private realm -> BLOCK
		obs := baseVerifiedObservations()
		obs.TargetPathExists = boolPtr(true)
		obs.RealmIsPrivate = boolPtr(true)
		resConfirmed, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     baseCompleteSnapshot(),
			Observations: obs,
		})
		if resConfirmed.Policy.Decision != DecisionBlock {
			t.Fatalf("Decision = %s, want BLOCK on confirmed private same-path redeploy", resConfirmed.Policy.Decision)
		}

		// Explicit override with justification -> WARN, original FAIL finding preserved!
		cfg.Policy = &config.PolicyConfig{
			AllowExplicitRedeployOverride: boolPtr(true),
			RedeployOverrideJustification: "throwaway staging realm; state reset accepted",
		}
		resOverride, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     baseCompleteSnapshot(),
			Observations: obs,
		})
		if resOverride.Policy.Decision != DecisionWarn || !resOverride.Policy.OverrideApplied {
			t.Fatalf("expected WARN with OverrideApplied, got %+v", resOverride.Policy)
		}
		foundRedeployFail := false
		for _, f := range resOverride.Findings {
			if f.RuleID == "RS-REDEPLOY-001" && f.Status == StatusFail {
				foundRedeployFail = true
			}
		}
		if !foundRedeployFail {
			t.Fatal("original RS-REDEPLOY-001 FAIL finding was not preserved under override")
		}
	})

	t.Run("storage budget exceeded fails and height-unbound qstorage is UNVERIFIED", func(t *testing.T) {
		cfg := baseValidConfig()
		cfg.Policy = &config.PolicyConfig{
			StorageBudgetBytes: int64Ptr(50000),
		}
		resOver, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     baseCompleteSnapshot(),
			Observations: baseVerifiedObservations(),
		})
		if resOver.Policy.Decision != DecisionBlock {
			t.Fatalf("Decision = %s, want BLOCK when storage_bytes > budget", resOver.Policy.Decision)
		}

		cfg.Policy.StorageBudgetBytes = int64Ptr(200000)
		obs := baseVerifiedObservations()
		obs.Storage.ResponseHeight = 0
		obs.Storage.HeightBinding = chain.HeightBindingResponseHeightZero
		resUnbound, _ := Analyze(context.Background(), AnalysisInput{
			Config:       cfg,
			Snapshot:     baseCompleteSnapshot(),
			Observations: obs,
		})
		if resUnbound.Policy.Decision != DecisionWarn {
			t.Fatalf("Decision = %s, want WARN for height-unbound qstorage", resUnbound.Policy.Decision)
		}
	})
}

func TestAnalyzeContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Analyze(ctx, AnalysisInput{Config: baseValidConfig()}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestObserveStorageWithMockClient(t *testing.T) {
	c := &mockClient{
		abci: chain.ABCIResponse{
			RequestedHeight:   1567660,
			ResponseHeight:    0,
			HasResponseHeight: true,
			Data:              []byte("storage: 100010, deposit: 10001000"),
		},
	}
	obs := ObserveStorage(context.Background(), c, "gno.land/r/gnoland/wugnot", 1567660, true, "v1.8.0-rc.1")
	if obs.ParseStatus != StorageParsed || obs.Metrics == nil || obs.Metrics.StorageBytes != 100010 {
		t.Fatalf("unexpected observation: %+v", obs)
	}
}
