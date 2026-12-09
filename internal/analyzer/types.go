// Package analyzer implements ROOTSHIFT's deterministic preflight risk
// analyzer, read-only observation collectors, and release policy engine.
//
// Rules are pure, deterministic functions of typed configuration, Stage 1
// bounded snapshots, and explicitly collected read-only observations. No rule
// performs hidden network I/O or invokes an LLM.
package analyzer

import (
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// Evidence classifications aligned with Phase 1 and Stage 1.
const (
	EvidenceAppHashVerified     chain.EvidenceClass = "APP_HASH_VERIFIED"
	EvidenceRPCObserved         chain.EvidenceClass = chain.EvidenceRPCObserved
	EvidenceLocalReplayVerified chain.EvidenceClass = "LOCAL_REPLAY_VERIFIED"
	EvidenceUnverified          chain.EvidenceClass = chain.EvidenceUnverified
)

// Severity classifies the impact level of a finding.
type Severity string

const (
	SeverityInfo     Severity = "INFO"
	SeverityWarn     Severity = "WARN"
	SeverityError    Severity = "ERROR"
	SeverityCritical Severity = "CRITICAL"
)

// Status classifies the technical evaluation outcome of a rule.
type Status string

const (
	StatusPass          Status = "PASS"
	StatusFail          Status = "FAIL"
	StatusUnverified    Status = "UNVERIFIED"
	StatusNotApplicable Status = "NOT_APPLICABLE"
)

// PolicyDecision is the deterministic release-gate decision.
type PolicyDecision string

const (
	DecisionAllow      PolicyDecision = "ALLOW"
	DecisionWarn       PolicyDecision = "WARN"
	DecisionBlock      PolicyDecision = "BLOCK"
	DecisionIncomplete PolicyDecision = "INCOMPLETE"
)

// Finding is the strongly-typed output of a single preflight rule.
type Finding struct {
	RuleID            string              `json:"rule_id"`
	RuleVersion       string              `json:"rule_version"`
	Title             string              `json:"title"`
	Severity          Severity            `json:"severity"`
	Status            Status              `json:"status"`
	Explanation       string              `json:"explanation"`
	Expected          string              `json:"expected,omitempty"`
	Observed          string              `json:"observed,omitempty"`
	EvidenceClass     chain.EvidenceClass `json:"evidence_class"`
	Source            string              `json:"source"`
	Provenance        string              `json:"provenance"`
	RequestedHeight   int64               `json:"requested_height"`
	ObservedHeight    int64               `json:"observed_height"`
	HasObservedHeight bool                `json:"has_observed_height"`
	Limitations       []string            `json:"limitations,omitempty"`
	Remediation       string              `json:"remediation,omitempty"`
}

// ProofVerifier is an optional interface for independently verifying an ABCI
// proof against a trusted app-hash root. When nil, non-null proofs cannot be
// promoted to APP_HASH_VERIFIED.
type ProofVerifier interface {
	VerifyProof(resp chain.ABCIResponse) (verified bool, detail string, err error)
}

// Observations holds all read-only external observations collected prior to
// pure rule evaluation.
type Observations struct {
	Status           *chain.Status       `json:"status,omitempty"`
	StatusError      string              `json:"status_error,omitempty"`
	Storage          *StorageObservation `json:"storage,omitempty"`
	TargetPathExists *bool               `json:"target_path_exists,omitempty"`
	RealmIsPrivate   *bool               `json:"realm_is_private,omitempty"`
	ProofVerifier    ProofVerifier       `json:"-"`
}

// PolicyOutcome summarizes the deterministic policy evaluation.
type PolicyOutcome struct {
	Decision              PolicyDecision `json:"decision"`
	Reasons               []string       `json:"reasons,omitempty"`
	BlockingRules         []string       `json:"blocking_rules,omitempty"`
	IncompleteRules       []string       `json:"incomplete_rules,omitempty"`
	WarningRules          []string       `json:"warning_rules,omitempty"`
	OverrideApplied       bool           `json:"override_applied,omitempty"`
	OverrideJustification string         `json:"override_justification,omitempty"`
}

// AnalysisInput bundles all typed inputs for deterministic preflight analysis.
type AnalysisInput struct {
	Config       config.Config
	ConfigHash   string
	Snapshot     snapshot.Snapshot
	Observations Observations
}

// Result is the complete deterministic output of the preflight analyzer.
type Result struct {
	Config                  config.Config         `json:"config"`
	ConfigHash              string                `json:"config_hash"`
	Snapshot                snapshot.Snapshot     `json:"snapshot"`
	Observations            Observations          `json:"observations"`
	Findings                []Finding             `json:"findings"`
	Policy                  PolicyOutcome         `json:"policy"`
	EvidenceClassifications []chain.EvidenceClass `json:"evidence_classifications"`
}
