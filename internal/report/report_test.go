package report

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

func sampleAnalysisResult(t *testing.T, decision analyzer.PolicyDecision) analyzer.Result {
	t.Helper()
	bTrue := true
	cfg := config.Config{
		SchemaVersion: config.CurrentSchemaVersion,
		Network: config.NetworkConfig{
			ChainID:    "onyx-1",
			RPC:        "https://rpc.onyx.testnets.gno.land:443",
			GnoVersion: "v1.8.0-rc.1",
		},
		Realm: config.RealmConfig{
			PackagePath: "gno.land/r/gnoland/wugnot",
			UpgradeMode: "new_path_migrate",
		},
		Snapshot: config.SnapshotConfig{
			MaxNodes:        100,
			MaxEdges:        200,
			MaxDepth:        16,
			MaxBytes:        1024 * 1024,
			TimeoutSeconds:  30,
			Concurrency:     1,
			RequireComplete: &bTrue,
		},
	}
	snap := snapshot.Snapshot{
		SchemaVersion:         snapshot.SchemaVersion,
		PackagePath:           "gno.land/r/gnoland/wugnot",
		ChainID:               "onyx-1",
		RuntimeVersion:        "v1.8.0-rc.1",
		RequestedHeight:       0,
		ObservedLatestHeight:  1567660,
		RootResponseHeight:    1567660,
		RootHasResponseHeight: true,
		RootHeightBinding:     chain.HeightBindingLatest,
		Completeness:          snapshot.CompletenessComplete,
		CanonicalHash:         "sha256:abc123",
		CoverageNote:          "bounded scope only",
		EvidenceClassifications: []chain.EvidenceClass{
			chain.EvidenceRPCObserved,
		},
	}
	if decision == analyzer.DecisionBlock {
		snap.Completeness = snapshot.CompletenessFailed
	}

	res, err := analyzer.Analyze(context.Background(), analyzer.AnalysisInput{
		Config:   cfg,
		Snapshot: snap,
		Observations: analyzer.Observations{
			Storage: &analyzer.StorageObservation{
				PackagePath:   "gno.land/r/gnoland/wugnot",
				HeightBinding: chain.HeightBindingLatest,
				EvidenceClass: analyzer.EvidenceRPCObserved,
				ParseStatus:   analyzer.StorageParsed,
				Metrics: &analyzer.StorageMetrics{
					StorageBytes: 100010,
					DepositUgnot: 10001000,
					DepositUnit:  "ugnot_implicit",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	return res
}

func TestBuildReportDeterminismAndValidation(t *testing.T) {
	res := sampleAnalysisResult(t, analyzer.DecisionWarn)

	r1, err := Build(res, BuildOptions{GeneratedAtUTC: "2026-12-09T00:00:00Z"})
	if err != nil {
		t.Fatalf("Build 1: %v", err)
	}
	r2, err := Build(res, BuildOptions{GeneratedAtUTC: "2026-12-09T01:23:45Z"})
	if err != nil {
		t.Fatalf("Build 2: %v", err)
	}

	if err := Validate(r1); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	b1, _ := r1.MarshalCanonicalJSON()
	b2, _ := r2.MarshalCanonicalJSON()
	if !bytes.Equal(b1, b2) || r1.CanonicalHash != r2.CanonicalHash {
		t.Fatalf("canonical report not deterministic across timestamps: h1=%s h2=%s", r1.CanonicalHash, r2.CanonicalHash)
	}

	tampered := r1
	tampered.TargetPackage = "gno.land/r/other/pkg"
	if err := Validate(tampered); err == nil {
		t.Fatal("expected Validate to reject tampered report")
	}
}

func TestMarkdownAndManifestConsistency(t *testing.T) {
	res := sampleAnalysisResult(t, analyzer.DecisionBlock)
	r, err := Build(res, BuildOptions{GeneratedAtUTC: "2026-12-09T00:00:00Z"})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if r.Policy.Decision != analyzer.DecisionBlock {
		t.Fatalf("expected BLOCK, got %s", r.Policy.Decision)
	}

	md := RenderMarkdown(r)
	for _, want := range []string{
		"Policy Decision:** `BLOCK`",
		"gno.land/r/gnoland/wugnot",
		"RS-SNAPSHOT-001",
		"Unverified Checks",
		"Explicit Limitations",
		"does not predict migration storage delta",
		r.CanonicalHash,
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown missing %q", want)
		}
	}

	dir := t.TempDir()
	m1, err := WriteBundle(dir, r, []byte(`{"snapshot":"ok"}`))
	if err != nil {
		t.Fatalf("WriteBundle: %v", err)
	}
	if len(m1.Artifacts) != 3 {
		t.Fatalf("expected 3 manifest artifacts, got %d", len(m1.Artifacts))
	}
	for _, art := range m1.Artifacts {
		if art.Name == "manifest.json" {
			t.Fatal("manifest must not contain self-referential checksum")
		}
		if _, err := os.Stat(filepath.Join(dir, art.Name)); err != nil {
			t.Fatalf("missing written artifact %s: %v", art.Name, err)
		}
	}
}
