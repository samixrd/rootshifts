// Package report implements ROOTSHIFT's canonical JSON evidence report,
// human-readable Markdown renderer, provenance manifest, and SHA-256
// artifact checksum verification.
package report

import (
	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

const (
	// SchemaVersion is the canonical Stage 2 report schema version.
	SchemaVersion = "1.0"
	// DefaultToolVersion identifies the Stage 2 report producer when no build commit is injected.
	DefaultToolVersion = "rootshift/phase2-stage2"
)

// SnapshotCoverageSummary summarizes bounded Stage 1 snapshot coverage.
type SnapshotCoverageSummary struct {
	Completeness       snapshot.CompletenessStatus `json:"completeness"`
	NodesTraversed     int                         `json:"nodes_traversed"`
	EdgesRecorded      int                         `json:"edges_recorded"`
	TypesResolved      int                         `json:"types_resolved"`
	Omissions          int                         `json:"omissions"`
	Unresolved         int                         `json:"unresolved"`
	UnsupportedTypes   int                         `json:"unsupported_types"`
	QueryFailures      int                         `json:"query_failures"`
	RequestedHeight    int64                       `json:"requested_height"`
	RootResponseHeight int64                       `json:"root_response_height"`
	RootHeightBinding  chain.HeightBinding         `json:"root_height_binding"`
	RootProofAvailable bool                        `json:"root_proof_available"`
}

// ArtifactRef references an external or sibling artifact covered by a manifest.
type ArtifactRef struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// Report is the canonical machine-readable Stage 2 preflight evidence report.
type Report struct {
	SchemaVersion           string                  `json:"schema_version"`
	ToolVersion             string                  `json:"tool_version"`
	ConfigSHA256            string                  `json:"config_sha256"`
	TargetPackage           string                  `json:"target_package"`
	ChainID                 string                  `json:"chain_id"`
	RuntimeVersion          string                  `json:"runtime_version"`
	SnapshotHash            string                  `json:"snapshot_hash"`
	SnapshotCoverage        SnapshotCoverageSummary `json:"snapshot_coverage"`
	Observations            analyzer.Observations   `json:"observations"`
	Findings                []analyzer.Finding      `json:"findings"`
	Policy                  analyzer.PolicyOutcome  `json:"policy"`
	EvidenceClassifications []chain.EvidenceClass   `json:"evidence_classifications"`
	OmissionsAndLimitations []string                `json:"omissions_and_limitations"`
	Artifacts               []ArtifactRef           `json:"artifacts,omitempty"`
	CanonicalHash           string                  `json:"canonical_hash"`
	GeneratedAtUTC          string                  `json:"generated_at_utc,omitempty"`
}

type canonicalReport struct {
	SchemaVersion           string                  `json:"schema_version"`
	ToolVersion             string                  `json:"tool_version"`
	ConfigSHA256            string                  `json:"config_sha256"`
	TargetPackage           string                  `json:"target_package"`
	ChainID                 string                  `json:"chain_id"`
	RuntimeVersion          string                  `json:"runtime_version"`
	SnapshotHash            string                  `json:"snapshot_hash"`
	SnapshotCoverage        SnapshotCoverageSummary `json:"snapshot_coverage"`
	Observations            analyzer.Observations   `json:"observations"`
	Findings                []analyzer.Finding      `json:"findings"`
	Policy                  analyzer.PolicyOutcome  `json:"policy"`
	EvidenceClassifications []chain.EvidenceClass   `json:"evidence_classifications"`
	OmissionsAndLimitations []string                `json:"omissions_and_limitations"`
	Artifacts               []ArtifactRef           `json:"artifacts,omitempty"`
}

// Manifest lists exact files and SHA-256 checksums without self-referential hashing.
type Manifest struct {
	SchemaVersion string        `json:"schema_version"`
	ToolVersion   string        `json:"tool_version"`
	ReportHash    string        `json:"report_hash"`
	ConfigSHA256  string        `json:"config_sha256"`
	SnapshotHash  string        `json:"snapshot_hash"`
	Artifacts     []ArtifactRef `json:"artifacts"`
}
