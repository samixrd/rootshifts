package invariants

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/config"
)

func mustAppT(t *testing.T, raw string) *AppStateExport {
	t.Helper()
	v, err := DecodeJSONStrict([]byte(raw))
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return &AppStateExport{Parsed: v, RawJSON: json.RawMessage(raw)}
}

func phases(t *testing.T, src, dst string) (PhaseState, PhaseState) {
	t.Helper()
	return PhaseState{App: mustAppT(t, src)}, PhaseState{App: mustAppT(t, dst)}
}

func evalOne(t *testing.T, decl config.Invariant, before, after PhaseState) Result {
	t.Helper()
	rep, err := EvaluateAll(context.Background(), []config.Invariant{decl}, before, after)
	if err != nil {
		t.Fatalf("EvaluateAll: %v", err)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("want 1 result, got %d", len(rep.Results))
	}
	return rep.Results[0]
}

const srcJSON = `{"schema_version":1,"accounts":[{"id":"alice","balance":100000},{"id":"bob","balance":250000},{"id":"carol","balance":75000}],"pending":[{"id":"w-001","account":"alice","amount":5000},{"id":"w-002","account":"bob","amount":12000}],"treasury":"g1treasury","fee_bps":250,"counter":5}`
const dstJSON = `{"schema_version":2,"participants":[{"id":"alice","balance":100000},{"id":"bob","balance":250000},{"id":"carol","balance":75000}],"withdrawals":[{"id":"w-001","account":"alice","amount":5000},{"id":"w-002","account":"bob","amount":12000}],"reserve":"g1treasury","fee_bps":250,"sequence":5}`

func TestEqualityPassFailUnverified(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	r := evalOne(t, config.Invariant{ID: "eq", Kind: "equality", Severity: "block", SourcePath: "$.treasury", TargetPath: "$.reserve"}, before, after)
	if r.Status != StatusPass {
		t.Fatalf("treasury equality: got %s (%s)", r.Status, r.Explanation)
	}
	// expected-value form
	r2 := evalOne(t, config.Invariant{ID: "eq2", Kind: "equality", Severity: "block", TargetPath: "$.schema_version", Expected: float64(2)}, before, after)
	// Expected from YAML is json.Number-like; float64(2) marshals to "2" and must equal.
	if r2.Status != StatusPass {
		t.Fatalf("schema expected equality: got %s (%s)", r2.Status, r2.Explanation)
	}
	// missing target -> UNVERIFIED, never PASS/FAIL
	r3 := evalOne(t, config.Invariant{ID: "eq3", Kind: "equality", Severity: "block", SourcePath: "$.treasury", TargetPath: "$.missing"}, before, after)
	if r3.Status != StatusUnverified {
		t.Fatalf("missing target selector: got %s want UNVERIFIED", r3.Status)
	}
	// missing app export -> UNVERIFIED
	r4 := evalOne(t, config.Invariant{ID: "eq4", Kind: "equality", Severity: "block", SourcePath: "$.treasury", TargetPath: "$.reserve"}, PhaseState{}, after)
	if r4.Status != StatusUnverified {
		t.Fatalf("missing source export: got %s", r4.Status)
	}
}

func TestConservationExactBigIntAndCorruption(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	r := evalOne(t, config.Invariant{ID: "c", Kind: "conservation", Severity: "block", SourcePath: "$.accounts[*].balance", TargetPath: "$.participants[*].balance"}, before, after)
	if r.Status != StatusPass || r.Expected != "425000" {
		t.Fatalf("conservation pass: %s expected=%s actual=%s", r.Status, r.Expected, r.Actual)
	}
	// corruption: change one balance
	corrupt := `{"participants":[{"id":"alice","balance":100777},{"id":"bob","balance":250000},{"id":"carol","balance":75000}]}`
	_, afterBad := phases(t, srcJSON, corrupt)
	r2 := evalOne(t, config.Invariant{ID: "c2", Kind: "conservation", Severity: "block", SourcePath: "$.accounts[*].balance", TargetPath: "$.participants[*].balance"}, before, afterBad)
	if r2.Status != StatusFail {
		t.Fatalf("corrupted conservation: got %s want FAIL", r2.Status)
	}
	// exact arithmetic beyond int64: 9223372036854775807 + 1 must not overflow/float-round
	bigSrc := `{"vals":[{"v":9223372036854775807},{"v":1}]}`
	bigDst := `{"vals":[{"v":9223372036854775808}]}`
	b2, a2 := phases(t, bigSrc, bigDst)
	r3 := evalOne(t, config.Invariant{ID: "c3", Kind: "conservation", Severity: "block", SourcePath: "$.vals[*].v", TargetPath: "$.vals[*].v"}, b2, a2)
	if r3.Status != StatusPass || r3.Expected != "9223372036854775808" {
		t.Fatalf("big-int conservation: %s expected=%s actual=%s expl=%s", r3.Status, r3.Expected, r3.Actual, r3.Explanation)
	}
	// float rejection: 1.5 must be UNVERIFIED (not coerced)
	fSrc := `{"vals":[1.5]}`
	fb, fa := phases(t, fSrc, fSrc)
	r4 := evalOne(t, config.Invariant{ID: "c4", Kind: "conservation", Severity: "block", SourcePath: "$.vals", TargetPath: "$.vals"}, fb, fa)
	if r4.Status != StatusUnverified {
		t.Fatalf("float conservation: got %s want UNVERIFIED", r4.Status)
	}
}

func TestCountLostRecord(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	r := evalOne(t, config.Invariant{ID: "n", Kind: "count", Severity: "block", SourcePath: "$.pending", TargetPath: "$.withdrawals"}, before, after)
	if r.Status != StatusPass {
		t.Fatalf("count pass: %s", r.Status)
	}
	lost := `{"withdrawals":[{"id":"w-001","account":"alice","amount":5000}]}`
	_, afterLost := phases(t, srcJSON, lost)
	r2 := evalOne(t, config.Invariant{ID: "n2", Kind: "count", Severity: "block", SourcePath: "$.pending", TargetPath: "$.withdrawals"}, before, afterLost)
	if r2.Status != StatusFail || r2.Expected != "2" || r2.Actual != "1" {
		t.Fatalf("lost record count: %s exp=%s act=%s", r2.Status, r2.Expected, r2.Actual)
	}
}

func TestUniqueKeyDuplicate(t *testing.T) {
	_, after := phases(t, srcJSON, dstJSON)
	r := evalOne(t, config.Invariant{ID: "u", Kind: "unique_key", Severity: "block", TargetPath: "$.participants", KeyField: "id"}, PhaseState{}, after)
	if r.Status != StatusPass {
		t.Fatalf("unique pass: %s (%s)", r.Status, r.Explanation)
	}
	dup := `{"participants":[{"id":"alice","balance":1},{"id":"alice","balance":2}]}`
	_, afterDup := phases(t, srcJSON, dup)
	r2 := evalOne(t, config.Invariant{ID: "u2", Kind: "unique_key", Severity: "block", TargetPath: "$.participants", KeyField: "id"}, PhaseState{}, afterDup)
	if r2.Status != StatusFail {
		t.Fatalf("duplicate: got %s want FAIL", r2.Status)
	}
}

func TestReferenceIntegrity(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	decl := config.Invariant{ID: "ref", Kind: "reference_integrity", Severity: "block", TargetPath: "$.withdrawals", KeyField: "account", RefTargetPath: "$.participants", EntityKeyField: "id"}
	r := evalOne(t, decl, before, after)
	if r.Status != StatusPass {
		t.Fatalf("refs pass: %s (%s)", r.Status, r.Explanation)
	}
	dangling := `{"participants":[{"id":"alice","balance":1}],"withdrawals":[{"id":"w-1","account":"mallory","amount":1}]}`
	_, afterDangling := phases(t, srcJSON, dangling)
	r2 := evalOne(t, decl, before, afterDangling)
	if r2.Status != StatusFail {
		t.Fatalf("dangling ref: got %s want FAIL (%s)", r2.Status, r2.Explanation)
	}
}

func TestOrderedSequenceReorder(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	decl := config.Invariant{ID: "ord", Kind: "ordered_sequence", Severity: "block", SourcePath: "$.pending", TargetPath: "$.withdrawals", KeyField: "id"}
	if r := evalOne(t, decl, before, after); r.Status != StatusPass {
		t.Fatalf("order pass: %s (%s)", r.Status, r.Explanation)
	}
	reordered := `{"withdrawals":[{"id":"w-002","account":"bob","amount":12000},{"id":"w-001","account":"alice","amount":5000}]}`
	_, afterR := phases(t, srcJSON, reordered)
	if r := evalOne(t, decl, before, afterR); r.Status != StatusFail {
		t.Fatalf("reorder: got %s want FAIL", r.Status)
	}
}

func TestNumericBounds(t *testing.T) {
	_, after := phases(t, srcJSON, dstJSON)
	decl := config.Invariant{ID: "b", Kind: "numeric_bounds", Severity: "block", TargetPath: "$.participants[*].balance", Min: "0", Max: "1000000"}
	if r := evalOne(t, decl, PhaseState{}, after); r.Status != StatusPass {
		t.Fatalf("bounds pass: %s (%s)", r.Status, r.Explanation)
	}
	neg := `{"participants":[{"id":"x","balance":-5}]}`
	_, afterNeg := phases(t, srcJSON, neg)
	if r := evalOne(t, decl, PhaseState{}, afterNeg); r.Status != StatusFail {
		t.Fatalf("bounds fail: got %s want FAIL", r.Status)
	}
}

func storageObs(bytes, deposit int64) *analyzer.StorageObservation {
	return &analyzer.StorageObservation{
		ParseStatus: analyzer.StorageParsed,
		Metrics:     &analyzer.StorageMetrics{StorageBytes: bytes, DepositUgnot: deposit, DepositUnit: "ugnot"},
	}
}

func TestStorageDeltaBudgetAndMissing(t *testing.T) {
	limit := int64(20000)
	depLimit := int64(5000000)
	decl := config.Invariant{ID: "s", Kind: "storage_delta", Severity: "block", MaxStorageDeltaBytes: &limit, MaxDepositDeltaUgnot: &depLimit}
	before := PhaseState{Storage: storageObs(1000, 100000)}
	okAfter := PhaseState{Storage: storageObs(2500, 300000)}
	r := evalOne(t, decl, before, okAfter)
	if r.Status != StatusPass {
		t.Fatalf("storage within budget: %s (%s)", r.Status, r.Explanation)
	}
	spikeAfter := PhaseState{Storage: storageObs(1000+60000, 100000)}
	r2 := evalOne(t, decl, before, spikeAfter)
	if r2.Status != StatusFail {
		t.Fatalf("storage spike: got %s want FAIL", r2.Status)
	}
	// missing observation must be UNVERIFIED, never zero/pass
	r3 := evalOne(t, decl, before, PhaseState{})
	if r3.Status != StatusUnverified {
		t.Fatalf("missing storage: got %s want UNVERIFIED", r3.Status)
	}
	// refund expectation
	refund := true
	declR := config.Invariant{ID: "sr", Kind: "storage_delta", Severity: "block", ExpectRefund: &refund}
	r4 := evalOne(t, declR, before, okAfter) // deposit increased -> refund expectation fails
	if r4.Status != StatusFail {
		t.Fatalf("expected refund violated: got %s", r4.Status)
	}
	r5 := evalOne(t, declR, before, PhaseState{Storage: storageObs(500, 50000)})
	if r5.Status != StatusPass {
		t.Fatalf("refund satisfied: %s (%s)", r5.Status, r5.Explanation)
	}
	// boundary deltas: two non-negative int64 observations always have a
	// representable delta; verify extremes classify correctly without overflow.
	diff := MeasureStorageDelta(storageObs(math.MaxInt64, 0), storageObs(0, math.MaxInt64))
	if !diff.Available || *diff.StorageDeltaBytes != -math.MaxInt64 || *diff.DepositDeltaUgnot != math.MaxInt64 {
		t.Fatalf("boundary delta wrong: %+v", diff)
	}
	// negative-source overflow guard (defensive; qstorage is non-negative by
	// parser contract, but checkedSub must still refuse overflow).
	if _, ok := checkedSubInt64(math.MinInt64, math.MaxInt64); ok {
		t.Fatalf("checkedSubInt64 must detect overflow")
	}
}

func TestSnapshotComparisonAndDeterminism(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	decls := []config.Invariant{
		{ID: "snap-a", Kind: "snapshot_comparison", Severity: "block", SourcePath: "$.accounts", TargetPath: "$.participants"},
		{ID: "snap-p", Kind: "snapshot_comparison", Severity: "block", SourcePath: "$.pending", TargetPath: "$.withdrawals"},
		{ID: "eq-t", Kind: "equality", Severity: "block", SourcePath: "$.treasury", TargetPath: "$.reserve"},
	}
	rep1, err := EvaluateAll(context.Background(), decls, before, after)
	if err != nil {
		t.Fatal(err)
	}
	rep2, err := EvaluateAll(context.Background(), decls, before, after)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := json.Marshal(rep1)
	b2, _ := json.Marshal(rep2)
	if string(b1) != string(b2) {
		t.Fatalf("non-deterministic evaluation:\n%s\nvs\n%s", b1, b2)
	}
	for _, r := range rep1.Results {
		if r.Status != StatusPass {
			t.Fatalf("%s: got %s (%s)", r.ID, r.Status, r.Explanation)
		}
		if r.ID == "" || r.Kind == "" || r.Severity == "" || r.Explanation == "" {
			t.Fatalf("result contract incomplete: %+v", r)
		}
	}
	// sorted by ID deterministically
	if rep1.Results[0].ID != "eq-t" || rep1.Results[1].ID != "snap-a" || rep1.Results[2].ID != "snap-p" {
		t.Fatalf("results not sorted by ID: %+v", rep1.Results)
	}
}

func TestUnknownKindUnverifiedAndUnsupportedValues(t *testing.T) {
	before, after := phases(t, srcJSON, dstJSON)
	r := evalOne(t, config.Invariant{ID: "unk", Kind: "magic", Severity: "block"}, before, after)
	if r.Status != StatusUnverified {
		t.Fatalf("unknown kind: got %s want UNVERIFIED", r.Status)
	}
	// selector rejects trailing data / bad paths deterministically
	if _, err := DecodeJSONStrict([]byte(`{} {}`)); err == nil {
		t.Fatalf("trailing JSON must be rejected")
	}
	if _, err := Select(after.App.Parsed, "participants"); err == nil {
		t.Fatalf("selector without $ must fail")
	}
	if _, err := ParseExactInt(1.5); err == nil {
		t.Fatalf("float must be rejected by ParseExactInt")
	}
	// ToAnalyzerFindings: failed critical invariant maps to CRITICAL FAIL (BLOCK path)
	rep, _ := EvaluateAll(context.Background(), []config.Invariant{{ID: "x", Kind: "count", Severity: "block", SourcePath: "$.pending", TargetPath: "$.missing"}}, before, after)
	findings := ToAnalyzerFindings(rep, analyzer.EvidenceLocalReplayVerified, "test")
	if len(findings) != 1 || findings[0].RuleID != "INV-x" || findings[0].Status != analyzer.StatusUnverified {
		t.Fatalf("finding mapping wrong: %+v", findings)
	}
}
