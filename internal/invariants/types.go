// Package invariants implements ROOTSHIFT's deterministic before/after
// migration invariant engine, exact integer/conservation arithmetic, and
// state comparison model.
package invariants

import (
	"encoding/json"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// Status classifies an invariant evaluation outcome.
type Status string

const (
	StatusPass          Status = "PASS"
	StatusFail          Status = "FAIL"
	StatusUnverified    Status = "UNVERIFIED"
	StatusNotApplicable Status = "NOT_APPLICABLE"
)

// AppStateExport holds developer-defined semantic state queried from a realm.
type AppStateExport struct {
	PackagePath   string              `json:"package_path"`
	QueryFunc     string              `json:"query_func"`
	RawJSON       json.RawMessage     `json:"raw_json,omitempty"`
	Parsed        any                 `json:"-"`
	Height        int64               `json:"height"`
	HeightBinding chain.HeightBinding `json:"height_binding"`
	EvidenceClass chain.EvidenceClass `json:"evidence_class"`
	Error         string              `json:"error,omitempty"`
}

// PhaseState bundles the three distinct state representations for one side
// (before or after migration): object graph, semantic app state, and qstorage.
type PhaseState struct {
	Graph   *snapshot.Snapshot           `json:"graph,omitempty"`
	App     *AppStateExport              `json:"app,omitempty"`
	Storage *analyzer.StorageObservation `json:"storage,omitempty"`
}

// Result is the contract output for a single evaluated invariant.
type Result struct {
	ID                string   `json:"id"`
	Kind              string   `json:"kind"`
	Status            Status   `json:"status"`
	Severity          string   `json:"severity"`
	SourceObservation string   `json:"source_observation,omitempty"`
	TargetObservation string   `json:"target_observation,omitempty"`
	Expected          string   `json:"expected,omitempty"`
	Actual            string   `json:"actual,omitempty"`
	EvidenceRefs      []string `json:"evidence_refs,omitempty"`
	Limitations       []string `json:"limitations,omitempty"`
	Explanation       string   `json:"explanation"`
	Remediation       string   `json:"remediation,omitempty"`
}

// GraphDiff records before/after runtime object graph differences.
type GraphDiff struct {
	SourceCompleteness snapshot.CompletenessStatus `json:"source_completeness,omitempty"`
	TargetCompleteness snapshot.CompletenessStatus `json:"target_completeness,omitempty"`
	AddedObjects       []string                    `json:"added_objects,omitempty"`
	RemovedObjects     []string                    `json:"removed_objects,omitempty"`
	ChangedObjects     []string                    `json:"changed_objects,omitempty"`
	UnchangedObjects   []string                    `json:"unchanged_objects,omitempty"`
	UnresolvedObjects  []string                    `json:"unresolved_objects,omitempty"`
	UnsupportedValues  int                         `json:"unsupported_values"`
	OmittedData        int                         `json:"omitted_data"`
	ScopeNote          string                      `json:"scope_note"`
}

// AppStateDiff records before/after semantic application-state differences.
type AppStateDiff struct {
	SourceAvailable   bool     `json:"source_available"`
	TargetAvailable   bool     `json:"target_available"`
	TopLevelAdded     []string `json:"top_level_added,omitempty"`
	TopLevelRemoved   []string `json:"top_level_removed,omitempty"`
	TopLevelChanged   []string `json:"top_level_changed,omitempty"`
	TopLevelUnchanged []string `json:"top_level_unchanged,omitempty"`
	Error             string   `json:"error,omitempty"`
}

// StorageDiff records overflow-safe before/after storage and deposit deltas.
type StorageDiff struct {
	Available          bool                `json:"available"`
	SourceBytes        *int64              `json:"source_bytes,omitempty"`
	TargetBytes        *int64              `json:"target_bytes,omitempty"`
	StorageDeltaBytes  *int64              `json:"storage_delta_bytes,omitempty"`
	StorageChangeClass string              `json:"storage_change_class"`
	SourceDepositUgnot *int64              `json:"source_deposit_ugnot,omitempty"`
	TargetDepositUgnot *int64              `json:"target_deposit_ugnot,omitempty"`
	DepositDeltaUgnot  *int64              `json:"deposit_delta_ugnot,omitempty"`
	DepositChangeClass string              `json:"deposit_change_class"`
	Unit               string              `json:"unit,omitempty"`
	SourceEvidence     chain.EvidenceClass `json:"source_evidence,omitempty"`
	TargetEvidence     chain.EvidenceClass `json:"target_evidence,omitempty"`
	Error              string              `json:"error,omitempty"`
}

// StateComparison holds the separated diffs across graph, app state, and storage.
type StateComparison struct {
	Graph   GraphDiff    `json:"graph"`
	App     AppStateDiff `json:"app"`
	Storage StorageDiff  `json:"storage"`
}

// EvaluationReport aggregates all deterministic invariant results and diffs.
type EvaluationReport struct {
	Comparison StateComparison `json:"comparison"`
	Results    []Result        `json:"results"`
	Passed     int             `json:"passed"`
	Failed     int             `json:"failed"`
	Unverified int             `json:"unverified"`
}
