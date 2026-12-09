package invariants

import (
	"fmt"
	"math"
	"sort"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// CompareStates computes separate deterministic diffs for runtime object graphs,
// application-level semantic state, and storage/deposit observations.
func CompareStates(before, after PhaseState) StateComparison {
	return StateComparison{
		Graph:   compareGraphs(before.Graph, after.Graph),
		App:     compareAppState(before.App, after.App),
		Storage: MeasureStorageDelta(before.Storage, after.Storage),
	}
}

func compareGraphs(src, dst *snapshot.Snapshot) GraphDiff {
	diff := GraphDiff{
		ScopeNote: "Object-graph comparison reflects RPC-visible persisted objects within configured budgets; incomplete snapshots cannot support full-preservation claims.",
	}
	if src == nil || dst == nil {
		diff.ScopeNote = "One or both object-graph snapshots are unavailable."
		return diff
	}

	diff.SourceCompleteness = src.Completeness
	diff.TargetCompleteness = dst.Completeness
	diff.UnsupportedValues = len(src.UnsupportedTypes) + len(dst.UnsupportedTypes)
	diff.OmittedData = len(src.Omissions) + len(dst.Omissions)

	srcMap := make(map[string]snapshot.ObjectNode, len(src.Nodes))
	for _, n := range src.Nodes {
		srcMap[n.ObjectID] = n
	}
	dstMap := make(map[string]snapshot.ObjectNode, len(dst.Nodes))
	for _, n := range dst.Nodes {
		dstMap[n.ObjectID] = n
	}

	unresolved := make(map[string]struct{})
	for _, u := range src.Unresolved {
		unresolved[u] = struct{}{}
	}
	for _, u := range dst.Unresolved {
		unresolved[u] = struct{}{}
	}
	for u := range unresolved {
		diff.UnresolvedObjects = append(diff.UnresolvedObjects, u)
	}
	sort.Strings(diff.UnresolvedObjects)

	for id, sn := range srcMap {
		dn, ok := dstMap[id]
		if !ok {
			diff.RemovedObjects = append(diff.RemovedObjects, id)
			continue
		}
		if sn.Type != dn.Type || sn.Status != dn.Status || !CanonicalEqual(sn.Value, dn.Value) {
			diff.ChangedObjects = append(diff.ChangedObjects, id)
		} else {
			diff.UnchangedObjects = append(diff.UnchangedObjects, id)
		}
	}
	for id := range dstMap {
		if _, ok := srcMap[id]; !ok {
			diff.AddedObjects = append(diff.AddedObjects, id)
		}
	}

	sort.Strings(diff.AddedObjects)
	sort.Strings(diff.RemovedObjects)
	sort.Strings(diff.ChangedObjects)
	sort.Strings(diff.UnchangedObjects)
	return diff
}

func compareAppState(src, dst *AppStateExport) AppStateDiff {
	diff := AppStateDiff{
		SourceAvailable: src != nil && src.Error == "" && src.Parsed != nil,
		TargetAvailable: dst != nil && dst.Error == "" && dst.Parsed != nil,
	}
	if !diff.SourceAvailable || !diff.TargetAvailable {
		return diff
	}

	srcObj, okS := src.Parsed.(map[string]any)
	dstObj, okD := dst.Parsed.(map[string]any)
	if !okS || !okD {
		if !CanonicalEqual(src.Parsed, dst.Parsed) {
			diff.TopLevelChanged = []string{"$"}
		} else {
			diff.TopLevelUnchanged = []string{"$"}
		}
		return diff
	}

	for k, sv := range srcObj {
		dv, ok := dstObj[k]
		if !ok {
			diff.TopLevelRemoved = append(diff.TopLevelRemoved, k)
			continue
		}
		if CanonicalEqual(sv, dv) {
			diff.TopLevelUnchanged = append(diff.TopLevelUnchanged, k)
		} else {
			diff.TopLevelChanged = append(diff.TopLevelChanged, k)
		}
	}
	for k := range dstObj {
		if _, ok := srcObj[k]; !ok {
			diff.TopLevelAdded = append(diff.TopLevelAdded, k)
		}
	}
	sort.Strings(diff.TopLevelAdded)
	sort.Strings(diff.TopLevelRemoved)
	sort.Strings(diff.TopLevelChanged)
	sort.Strings(diff.TopLevelUnchanged)
	return diff
}

// MeasureStorageDelta computes overflow-safe target - source storage and deposit
// deltas from two independent qstorage observations. Missing observations never
// become zero.
func MeasureStorageDelta(src, dst *analyzer.StorageObservation) StorageDiff {
	diff := StorageDiff{
		StorageChangeClass: "unavailable",
		DepositChangeClass: "unavailable",
	}
	if src == nil || dst == nil {
		diff.Error = "missing source or target qstorage observation"
		return diff
	}
	diff.SourceEvidence = src.EvidenceClass
	diff.TargetEvidence = dst.EvidenceClass

	if src.ParseStatus != analyzer.StorageParsed || src.Metrics == nil {
		diff.Error = fmt.Sprintf("source qstorage unavailable (%s: %s)", src.ParseStatus, src.Error)
		return diff
	}
	if dst.ParseStatus != analyzer.StorageParsed || dst.Metrics == nil {
		diff.Error = fmt.Sprintf("target qstorage unavailable (%s: %s)", dst.ParseStatus, dst.Error)
		return diff
	}

	sb := src.Metrics.StorageBytes
	tb := dst.Metrics.StorageBytes
	sd := src.Metrics.DepositUgnot
	td := dst.Metrics.DepositUgnot

	sDelta, okS := checkedSubInt64(tb, sb)
	dDelta, okD := checkedSubInt64(td, sd)
	if !okS || !okD {
		diff.Error = "int64 overflow computing storage or deposit delta"
		return diff
	}

	diff.Available = true
	diff.SourceBytes = &sb
	diff.TargetBytes = &tb
	diff.StorageDeltaBytes = &sDelta
	diff.StorageChangeClass = classifyDelta(sDelta)

	diff.SourceDepositUgnot = &sd
	diff.TargetDepositUgnot = &td
	diff.DepositDeltaUgnot = &dDelta
	diff.DepositChangeClass = classifyDelta(dDelta)
	diff.Unit = dst.Metrics.DepositUnit
	return diff
}

func checkedSubInt64(a, b int64) (int64, bool) {
	if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
		return 0, false
	}
	return a - b, true
}

func classifyDelta(v int64) string {
	switch {
	case v > 0:
		return "positive"
	case v < 0:
		return "negative"
	default:
		return "zero"
	}
}
