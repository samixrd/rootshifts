package invariants

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// EvaluateAll deterministically evaluates all declared invariants against
// before/after state representations and computes the StateComparison.
func EvaluateAll(ctx context.Context, decls []config.Invariant, before, after PhaseState) (EvaluationReport, error) {
	if err := ctx.Err(); err != nil {
		return EvaluationReport{}, err
	}

	comp := CompareStates(before, after)
	results := make([]Result, 0, len(decls))

	for _, decl := range decls {
		if err := ctx.Err(); err != nil {
			return EvaluationReport{}, err
		}
		res := evaluateOne(decl, before, after, comp)
		results = append(results, res)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].ID < results[j].ID
	})

	rep := EvaluationReport{
		Comparison: comp,
		Results:    results,
	}
	for _, r := range results {
		switch r.Status {
		case StatusPass:
			rep.Passed++
		case StatusFail:
			rep.Failed++
		case StatusUnverified:
			rep.Unverified++
		}
	}
	return rep, nil
}

// ToAnalyzerFindings converts invariant evaluation results into Stage 2
// analyzer.Findings so policy evaluation and canonical reporting include them.
func ToAnalyzerFindings(rep EvaluationReport, evidenceClass chain.EvidenceClass, provenance string) []analyzer.Finding {
	out := make([]analyzer.Finding, 0, len(rep.Results))
	for _, r := range rep.Results {
		f := analyzer.Finding{
			RuleID:        "INV-" + r.ID,
			RuleVersion:   "1.0",
			Title:         fmt.Sprintf("Invariant %s (%s)", r.ID, r.Kind),
			Severity:      mapInvariantSeverity(r.Severity, r.Status),
			Status:        mapInvariantStatus(r.Status),
			Explanation:   r.Explanation,
			Expected:      r.Expected,
			Observed:      r.Actual,
			EvidenceClass: evidenceClass,
			Source:        "internal/invariants",
			Provenance:    provenance,
			Limitations:   r.Limitations,
			Remediation:   r.Remediation,
		}
		if r.Status == StatusUnverified {
			f.EvidenceClass = analyzer.EvidenceUnverified
		}
		out = append(out, f)
	}
	return out
}

func mapInvariantSeverity(sev string, st Status) analyzer.Severity {
	if st == StatusPass || st == StatusNotApplicable {
		return analyzer.SeverityInfo
	}
	if st == StatusUnverified {
		switch strings.ToLower(sev) {
		case "block", "critical", "error":
			return analyzer.SeverityWarn
		}
	}
	switch strings.ToLower(sev) {
	case "critical", "block":
		return analyzer.SeverityCritical
	case "error":
		return analyzer.SeverityError
	case "warn":
		return analyzer.SeverityWarn
	default:
		return analyzer.SeverityInfo
	}
}

func mapInvariantStatus(st Status) analyzer.Status {
	switch st {
	case StatusPass:
		return analyzer.StatusPass
	case StatusFail:
		return analyzer.StatusFail
	case StatusUnverified:
		return analyzer.StatusUnverified
	default:
		return analyzer.StatusNotApplicable
	}
}

func evaluateOne(decl config.Invariant, before, after PhaseState, comp StateComparison) Result {
	sev := decl.Severity
	if sev == "" {
		sev = "block"
	}
	base := Result{
		ID:       decl.ID,
		Kind:     decl.Kind,
		Severity: sev,
	}

	switch decl.Kind {
	case "equality":
		return evalEquality(base, decl, before, after)
	case "conservation":
		return evalConservation(base, decl, before, after)
	case "count":
		return evalCount(base, decl, before, after)
	case "unique_key":
		return evalUniqueKey(base, decl, after)
	case "reference_integrity":
		return evalReferenceIntegrity(base, decl, before, after)
	case "ordered_sequence":
		return evalOrderedSequence(base, decl, before, after)
	case "numeric_bounds":
		return evalNumericBounds(base, decl, after)
	case "storage_delta", "storage_delta_max":
		return evalStorageDelta(base, decl, comp.Storage)
	case "snapshot_comparison", "custom":
		return evalSnapshotComparison(base, decl, before, after, comp)
	default:
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("unsupported invariant kind %q", decl.Kind)
		return base
	}
}

func requireAppParsed(base Result, before, after PhaseState) (any, any, *Result) {
	if before.App == nil || before.App.Error != "" || before.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "source application-state export is unavailable; cannot evaluate invariant"
		return nil, nil, &base
	}
	if after.App == nil || after.App.Error != "" || after.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "target application-state export is unavailable; cannot evaluate invariant"
		return nil, nil, &base
	}
	return before.App.Parsed, after.App.Parsed, nil
}

func evalEquality(base Result, decl config.Invariant, before, after PhaseState) Result {
	if after.App == nil || after.App.Error != "" || after.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "target application-state export is unavailable"
		return base
	}

	var expectedVal any
	if decl.Expected != nil {
		expectedVal = decl.Expected
		base.SourceObservation = "config.expected"
	} else {
		if before.App == nil || before.App.Error != "" || before.App.Parsed == nil {
			base.Status = StatusUnverified
			base.Explanation = "source application-state export is unavailable"
			return base
		}
		v, err := Select(before.App.Parsed, decl.SourcePath)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("source selector %q unavailable: %v", decl.SourcePath, err)
			return base
		}
		expectedVal = v
		base.SourceObservation = decl.SourcePath
	}

	tPath := decl.TargetPath
	if tPath == "" {
		tPath = decl.SourcePath
	}
	actualVal, err := Select(after.App.Parsed, tPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target selector %q unavailable: %v", tPath, err)
		return base
	}
	base.TargetObservation = tPath
	base.Expected = formatJSON(expectedVal)
	base.Actual = formatJSON(actualVal)

	if CanonicalEqual(expectedVal, actualVal) {
		base.Status = StatusPass
		base.Explanation = "target value equals expected source value"
	} else {
		base.Status = StatusFail
		base.Explanation = fmt.Sprintf("equality mismatch: expected %s, got %s", base.Expected, base.Actual)
		base.Remediation = "Verify migration preserves the target field without mutation or loss."
	}
	return base
}

func evalConservation(base Result, decl config.Invariant, before, after PhaseState) Result {
	srcRoot, dstRoot, unverified := requireAppParsed(base, before, after)
	if unverified != nil {
		return *unverified
	}
	sPath := decl.SourcePath
	tPath := decl.TargetPath
	if sPath == "" || tPath == "" {
		base.Status = StatusUnverified
		base.Explanation = "conservation invariant requires both source_path and target_path"
		return base
	}

	srcSum, err := sumExact(srcRoot, sPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("source conservation sum at %q unavailable: %v", sPath, err)
		return base
	}
	dstSum, err := sumExact(dstRoot, tPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target conservation sum at %q unavailable: %v", tPath, err)
		return base
	}

	base.SourceObservation = sPath
	base.TargetObservation = tPath
	base.Expected = srcSum.String()
	base.Actual = dstSum.String()

	if srcSum.Cmp(dstSum) == 0 {
		base.Status = StatusPass
		base.Explanation = fmt.Sprintf("exact total conserved (%s)", srcSum.String())
	} else {
		base.Status = StatusFail
		base.Explanation = fmt.Sprintf("conservation violated: source sum %s != target sum %s", srcSum.String(), dstSum.String())
		base.Remediation = "Inspect balance/amount migration logic for rounding, truncation, or dropped entries."
	}
	return base
}

func sumExact(root any, path string) (*big.Int, error) {
	val, err := Select(root, path)
	if err != nil {
		return nil, err
	}
	total := big.NewInt(0)
	switch items := val.(type) {
	case []any:
		for i, item := range items {
			bi, err := ParseExactInt(item)
			if err != nil {
				return nil, fmt.Errorf("item[%d]: %w", i, err)
			}
			total.Add(total, bi)
		}
		return total, nil
	default:
		return ParseExactInt(val)
	}
}

func evalCount(base Result, decl config.Invariant, before, after PhaseState) Result {
	if after.App == nil || after.App.Error != "" || after.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "target application-state export is unavailable"
		return base
	}
	tPath := decl.TargetPath
	if tPath == "" {
		tPath = decl.SourcePath
	}
	dstCount, err := countAt(after.App.Parsed, tPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target count at %q unavailable: %v", tPath, err)
		return base
	}

	var expCount int
	if decl.Expected != nil {
		bi, err := ParseExactInt(decl.Expected)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("invalid expected count: %v", err)
			return base
		}
		expCount = int(bi.Int64())
		base.SourceObservation = "config.expected"
	} else {
		if before.App == nil || before.App.Error != "" || before.App.Parsed == nil {
			base.Status = StatusUnverified
			base.Explanation = "source application-state export is unavailable"
			return base
		}
		expCount, err = countAt(before.App.Parsed, decl.SourcePath)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("source count at %q unavailable: %v", decl.SourcePath, err)
			return base
		}
		base.SourceObservation = decl.SourcePath
	}

	base.TargetObservation = tPath
	base.Expected = fmt.Sprintf("%d", expCount)
	base.Actual = fmt.Sprintf("%d", dstCount)

	if expCount == dstCount {
		base.Status = StatusPass
		base.Explanation = fmt.Sprintf("record count preserved (%d)", dstCount)
	} else {
		base.Status = StatusFail
		base.Explanation = fmt.Sprintf("count mismatch: expected %d, got %d", expCount, dstCount)
		base.Remediation = "Check migration loop for dropped or duplicated records."
	}
	return base
}

func countAt(root any, path string) (int, error) {
	v, err := Select(root, path)
	if err != nil {
		return 0, err
	}
	switch x := v.(type) {
	case []any:
		return len(x), nil
	case map[string]any:
		return len(x), nil
	default:
		return 0, fmt.Errorf("expected array or object at %q, got %T", path, v)
	}
}

func evalUniqueKey(base Result, decl config.Invariant, after PhaseState) Result {
	if after.App == nil || after.App.Error != "" || after.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "target application-state export is unavailable"
		return base
	}
	tPath := decl.TargetPath
	if tPath == "" {
		tPath = decl.SourcePath
	}
	keys, err := extractKeys(after.App.Parsed, tPath, decl.KeyField)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target keys at %q unavailable: %v", tPath, err)
		return base
	}

	seen := make(map[string]struct{}, len(keys))
	var dups []string
	for _, k := range keys {
		if k == "" {
			base.Status = StatusFail
			base.Explanation = "empty key encountered in unique_key check"
			return base
		}
		if _, exists := seen[k]; exists {
			dups = append(dups, k)
		}
		seen[k] = struct{}{}
	}

	base.TargetObservation = tPath
	base.Expected = "all keys unique"
	if len(dups) > 0 {
		sort.Strings(dups)
		base.Status = StatusFail
		base.Actual = strings.Join(dups, ", ")
		base.Explanation = fmt.Sprintf("duplicate key(s) detected: %s", base.Actual)
		base.Remediation = "Deduplicate or reject colliding identifiers during migration."
	} else {
		base.Status = StatusPass
		base.Actual = fmt.Sprintf("%d unique key(s)", len(keys))
		base.Explanation = fmt.Sprintf("all %d key(s) are unique", len(keys))
	}
	return base
}

func evalReferenceIntegrity(base Result, decl config.Invariant, before, after PhaseState) Result {
	if after.App == nil || after.App.Error != "" || after.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "target application-state export is unavailable"
		return base
	}

	var refKeys []string
	var targetSet map[string]struct{}

	if decl.RefTargetPath != "" {
		var err error
		refKeys, err = extractKeys(after.App.Parsed, decl.TargetPath, decl.KeyField)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("referencing keys at %q unavailable: %v", decl.TargetPath, err)
			return base
		}
		validEntities, err := extractKeys(after.App.Parsed, decl.RefTargetPath, decl.EntityKeyField)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("referenced entities at %q unavailable: %v", decl.RefTargetPath, err)
			return base
		}
		targetSet = make(map[string]struct{}, len(validEntities))
		for _, k := range validEntities {
			targetSet[k] = struct{}{}
		}
	} else {
		if before.App == nil || before.App.Error != "" || before.App.Parsed == nil {
			base.Status = StatusUnverified
			base.Explanation = "source application-state export is unavailable"
			return base
		}
		var err error
		refKeys, err = extractKeys(before.App.Parsed, decl.SourcePath, decl.KeyField)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("source keys at %q unavailable: %v", decl.SourcePath, err)
			return base
		}
		entityField := decl.KeyField
		if decl.EntityKeyField != "" {
			entityField = decl.EntityKeyField
		}
		targetEntities, err := extractKeys(after.App.Parsed, decl.TargetPath, entityField)
		if err != nil {
			base.Status = StatusUnverified
			base.Explanation = fmt.Sprintf("target keys at %q unavailable: %v", decl.TargetPath, err)
			return base
		}
		targetSet = make(map[string]struct{}, len(targetEntities))
		for _, k := range targetEntities {
			targetSet[k] = struct{}{}
		}
	}

	var missing []string
	for _, rk := range refKeys {
		if _, ok := targetSet[rk]; !ok {
			missing = append(missing, rk)
		}
	}
	base.TargetObservation = decl.TargetPath
	base.Expected = "all referenced keys present"
	if len(missing) > 0 {
		sort.Strings(missing)
		base.Status = StatusFail
		base.Actual = strings.Join(missing, ", ")
		base.Explanation = fmt.Sprintf("dangling/missing reference(s): %s", base.Actual)
		base.Remediation = "Ensure all referenced parent/account entities are migrated."
	} else {
		base.Status = StatusPass
		base.Actual = fmt.Sprintf("%d reference(s) intact", len(refKeys))
		base.Explanation = fmt.Sprintf("all %d reference(s) resolve cleanly", len(refKeys))
	}
	return base
}

func evalOrderedSequence(base Result, decl config.Invariant, before, after PhaseState) Result {
	srcRoot, dstRoot, unverified := requireAppParsed(base, before, after)
	if unverified != nil {
		return *unverified
	}
	srcKeys, err := extractKeys(srcRoot, decl.SourcePath, decl.KeyField)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("source sequence at %q unavailable: %v", decl.SourcePath, err)
		return base
	}
	dstKeys, err := extractKeys(dstRoot, decl.TargetPath, decl.KeyField)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target sequence at %q unavailable: %v", decl.TargetPath, err)
		return base
	}

	base.SourceObservation = decl.SourcePath
	base.TargetObservation = decl.TargetPath
	base.Expected = strings.Join(srcKeys, ", ")
	base.Actual = strings.Join(dstKeys, ", ")

	if len(srcKeys) != len(dstKeys) {
		base.Status = StatusFail
		base.Explanation = fmt.Sprintf("ordered sequence length mismatch: expected %d, got %d", len(srcKeys), len(dstKeys))
		return base
	}
	for i := range srcKeys {
		if srcKeys[i] != dstKeys[i] {
			base.Status = StatusFail
			base.Explanation = fmt.Sprintf("sequence order mismatch at index %d: expected %q, got %q", i, srcKeys[i], dstKeys[i])
			base.Remediation = "Preserve deterministic slice/queue iteration order during migration."
			return base
		}
	}
	base.Status = StatusPass
	base.Explanation = fmt.Sprintf("ordered sequence preserved (%d item(s))", len(dstKeys))
	return base
}

func evalNumericBounds(base Result, decl config.Invariant, after PhaseState) Result {
	if after.App == nil || after.App.Error != "" || after.App.Parsed == nil {
		base.Status = StatusUnverified
		base.Explanation = "target application-state export is unavailable"
		return base
	}
	v, err := Select(after.App.Parsed, decl.TargetPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target value at %q unavailable: %v", decl.TargetPath, err)
		return base
	}
	var minVal, maxVal *big.Int
	if decl.Min != "" {
		minVal, _ = new(big.Int).SetString(strings.TrimSpace(decl.Min), 10)
	}
	if decl.Max != "" {
		maxVal, _ = new(big.Int).SetString(strings.TrimSpace(decl.Max), 10)
	}

	checkVal := func(x any) (*big.Int, error) {
		bi, err := ParseExactInt(x)
		if err != nil {
			return nil, err
		}
		if minVal != nil && bi.Cmp(minVal) < 0 {
			return bi, fmt.Errorf("value %s < min %s", bi.String(), minVal.String())
		}
		if maxVal != nil && bi.Cmp(maxVal) > 0 {
			return bi, fmt.Errorf("value %s > max %s", bi.String(), maxVal.String())
		}
		return bi, nil
	}

	base.TargetObservation = decl.TargetPath
	base.Expected = fmt.Sprintf("[%s, %s]", decl.Min, decl.Max)

	if arr, ok := v.([]any); ok {
		for i, item := range arr {
			if bi, err := checkVal(item); err != nil {
				base.Status = StatusFail
				if bi != nil {
					base.Actual = bi.String()
				}
				base.Explanation = fmt.Sprintf("element[%d] out of bounds: %v", i, err)
				return base
			}
		}
		base.Status = StatusPass
		base.Actual = fmt.Sprintf("%d value(s) within bounds", len(arr))
		base.Explanation = "all target numeric values within configured bounds"
		return base
	}

	bi, err := checkVal(v)
	if err != nil {
		base.Status = StatusFail
		if bi != nil {
			base.Actual = bi.String()
		}
		base.Explanation = fmt.Sprintf("numeric bound violated: %v", err)
		return base
	}
	base.Status = StatusPass
	base.Actual = bi.String()
	base.Explanation = fmt.Sprintf("value %s within configured bounds", bi.String())
	return base
}

func evalStorageDelta(base Result, decl config.Invariant, sdiff StorageDiff) Result {
	if !sdiff.Available || sdiff.StorageDeltaBytes == nil || sdiff.DepositDeltaUgnot == nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("storage/deposit delta unavailable: %s", sdiff.Error)
		return base
	}

	sDelta := *sdiff.StorageDeltaBytes
	dDelta := *sdiff.DepositDeltaUgnot
	base.SourceObservation = fmt.Sprintf("bytes=%d, deposit=%d", *sdiff.SourceBytes, *sdiff.SourceDepositUgnot)
	base.TargetObservation = fmt.Sprintf("bytes=%d, deposit=%d", *sdiff.TargetBytes, *sdiff.TargetDepositUgnot)
	base.Actual = fmt.Sprintf("storage_delta=%d (%s), deposit_delta=%d (%s)", sDelta, sdiff.StorageChangeClass, dDelta, sdiff.DepositChangeClass)

	var failures []string
	if decl.MaxStorageDeltaBytes != nil && sDelta > *decl.MaxStorageDeltaBytes {
		failures = append(failures, fmt.Sprintf("storage delta %d > max %d", sDelta, *decl.MaxStorageDeltaBytes))
	}
	if decl.MaxDepositDeltaUgnot != nil && dDelta > *decl.MaxDepositDeltaUgnot {
		failures = append(failures, fmt.Sprintf("deposit delta %d > max %d", dDelta, *decl.MaxDepositDeltaUgnot))
	}
	if decl.ExpectRefund != nil && *decl.ExpectRefund && dDelta >= 0 {
		failures = append(failures, fmt.Sprintf("expected negative deposit delta (refund), observed %d", dDelta))
	}

	if len(failures) > 0 {
		base.Status = StatusFail
		base.Explanation = "storage/deposit delta invariant violated: " + strings.Join(failures, "; ")
		base.Remediation = "Optimize target state persistence or review deposit/refund behavior."
		return base
	}

	base.Status = StatusPass
	base.Explanation = fmt.Sprintf("storage/deposit delta within limits (%s)", base.Actual)
	return base
}

func evalSnapshotComparison(base Result, decl config.Invariant, before, after PhaseState, comp StateComparison) Result {
	srcRoot, dstRoot, unverified := requireAppParsed(base, before, after)
	if unverified != nil {
		return *unverified
	}
	if before.Graph != nil && before.Graph.Completeness != snapshot.CompletenessComplete {
		base.Limitations = append(base.Limitations, fmt.Sprintf("source object graph is %s; semantic comparison relies on developer-supplied export", before.Graph.Completeness))
	}
	if after.Graph != nil && after.Graph.Completeness != snapshot.CompletenessComplete {
		base.Limitations = append(base.Limitations, fmt.Sprintf("target object graph is %s; semantic comparison relies on developer-supplied export", after.Graph.Completeness))
	}

	sPath := decl.SourcePath
	if sPath == "" {
		sPath = "$"
	}
	tPath := decl.TargetPath
	if tPath == "" {
		tPath = sPath
	}

	sv, err := Select(srcRoot, sPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("source export selector %q unavailable: %v", sPath, err)
		return base
	}
	dv, err := Select(dstRoot, tPath)
	if err != nil {
		base.Status = StatusUnverified
		base.Explanation = fmt.Sprintf("target export selector %q unavailable: %v", tPath, err)
		return base
	}

	base.SourceObservation = sPath
	base.TargetObservation = tPath
	if CanonicalEqual(sv, dv) {
		base.Status = StatusPass
		base.Explanation = "developer-supplied application-state snapshots match at declared paths"
	} else {
		base.Status = StatusFail
		base.Expected = formatJSON(sv)
		base.Actual = formatJSON(dv)
		base.Explanation = fmt.Sprintf("application-state snapshot mismatch (changed top-level keys: %v)", comp.App.TopLevelChanged)
	}
	return base
}

func extractKeys(root any, path, keyField string) ([]string, error) {
	v, err := Select(root, path)
	if err != nil {
		return nil, err
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("expected array at %q, got %T", path, v)
	}
	keys := make([]string, len(arr))
	for i, item := range arr {
		if keyField != "" {
			obj, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("element[%d] is %T, expected object for key_field %q", i, item, keyField)
			}
			kv, exists := obj[keyField]
			if !exists {
				return nil, fmt.Errorf("element[%d] missing key_field %q", i, keyField)
			}
			keys[i] = fmt.Sprint(kv)
		} else {
			keys[i] = fmt.Sprint(item)
		}
	}
	return keys, nil
}

func formatJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
