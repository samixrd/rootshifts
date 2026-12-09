// Package snapshot implements bounded, deterministic, cycle-aware inspection
// of Gno realm state over read-only RPC (vm/qpkg_json, vm/qobject_json,
// vm/qtype_json).
//
// Coverage semantics:
//   - COMPLETE means every discovered package root and supported reference was
//     traversed within the declared scope and budgets. It does NOT constitute
//     cryptographic proof of full realm state.
//   - PARTIAL means traversal hit a budget limit, encountered unsupported types,
//     or left references unresolved/omitted.
//   - FAILED means required root discovery or critical queries failed.
package snapshot

import (
	"encoding/json"
	"time"

	"github.com/samixrd/rootshifts/internal/amino"
	"github.com/samixrd/rootshifts/internal/chain"
)

const (
	// SchemaVersion is the canonical snapshot contract version.
	SchemaVersion = "1.0"
)

// CompletenessStatus classifies traversal coverage within declared scope/budgets.
type CompletenessStatus string

const (
	CompletenessComplete CompletenessStatus = "COMPLETE"
	CompletenessPartial  CompletenessStatus = "PARTIAL"
	CompletenessFailed   CompletenessStatus = "FAILED"
)

// NodeStatus classifies the traversal outcome for an individual object node.
type NodeStatus string

const (
	NodeTraversed  NodeStatus = "TRAVERSED"
	NodeUnresolved NodeStatus = "UNRESOLVED"
	NodeOmitted    NodeStatus = "OMITTED"
	NodeFailed     NodeStatus = "FAILED"
)

// OmissionReason explains why a node, edge, or value was omitted from traversal.
type OmissionReason string

const (
	OmissionBudgetMaxNodes OmissionReason = "budget_max_nodes"
	OmissionBudgetMaxEdges OmissionReason = "budget_max_edges"
	OmissionBudgetMaxDepth OmissionReason = "budget_max_depth"
	OmissionBudgetMaxBytes OmissionReason = "budget_max_bytes"
	OmissionTimeout        OmissionReason = "timeout"
	OmissionQueryFailed    OmissionReason = "query_failed"
	OmissionDecodeFailed   OmissionReason = "decode_failed"
	OmissionUnsupported    OmissionReason = "unsupported_type"
)

// Budget defines deterministic bounds for object-graph traversal.
type Budget struct {
	MaxNodes    int           `json:"max_nodes"`
	MaxEdges    int           `json:"max_edges"`
	MaxDepth    int           `json:"max_depth"`
	MaxBytes    int           `json:"max_bytes"`
	Timeout     time.Duration `json:"timeout"`
	Concurrency int           `json:"concurrency"`
}

// BudgetUsage records actual resource consumption during traversal.
type BudgetUsage struct {
	NodesTraversed int    `json:"nodes_traversed"`
	EdgesRecorded  int    `json:"edges_recorded"`
	MaxDepthSeen   int    `json:"max_depth_seen"`
	BytesObserved  int    `json:"bytes_observed"`
	Exhausted      bool   `json:"exhausted"`
	ExhaustedBy    string `json:"exhausted_by,omitempty"`
}

// CaptureRequest configures a single bounded snapshot capture.
type CaptureRequest struct {
	PackagePath string `json:"package_path"`
	Height      int64  `json:"height"`
	Prove       bool   `json:"prove"`
	Budget      Budget `json:"budget"`
}

// PackageRoot represents a top-level exported binding from vm/qpkg_json.
type PackageRoot struct {
	Name       string            `json:"name"`
	TypeKind   string            `json:"type_kind,omitempty"`
	ValueKind  string            `json:"value_kind,omitempty"`
	ObjectRefs []amino.ObjectRef `json:"object_refs,omitempty"`
	TypeRefs   []amino.TypeRef   `json:"type_refs,omitempty"`
	Raw        amino.TypedValue  `json:"raw"`
}

// ObjectNode represents a traversed or attempted persisted object in the graph.
type ObjectNode struct {
	ObjectID          string              `json:"object_id"`
	Type              string              `json:"type,omitempty"`
	Depth             int                 `json:"depth"`
	SourceQuery       string              `json:"source_query"`
	RequestedHeight   int64               `json:"requested_height"`
	ResponseHeight    int64               `json:"response_height"`
	HasResponseHeight bool                `json:"has_response_height"`
	HeightBinding     chain.HeightBinding `json:"height_binding"`
	ProofAvailable    bool                `json:"proof_available"`
	EvidenceClass     chain.EvidenceClass `json:"evidence_class"`
	Status            NodeStatus          `json:"status"`
	RawBytes          int                 `json:"raw_bytes"`
	Error             string              `json:"error,omitempty"`
	Value             *amino.ValueNode    `json:"value,omitempty"`
}

// ObjectEdge represents a directed reference between two objects or from a package root.
type ObjectEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Path   string `json:"path"`
	Cyclic bool   `json:"cyclic,omitempty"`
}

// TypeDefinition records a resolved or attempted type definition from vm/qtype_json.
type TypeDefinition struct {
	TypeID            string              `json:"type_id"`
	SourceQuery       string              `json:"source_query"`
	RequestedHeight   int64               `json:"requested_height"`
	ResponseHeight    int64               `json:"response_height"`
	HasResponseHeight bool                `json:"has_response_height"`
	HeightBinding     chain.HeightBinding `json:"height_binding"`
	ProofAvailable    bool                `json:"proof_available"`
	EvidenceClass     chain.EvidenceClass `json:"evidence_class"`
	Status            NodeStatus          `json:"status"`
	Error             string              `json:"error,omitempty"`
	Type              *amino.TypeNode     `json:"type,omitempty"`
}

// Omission records an explicitly accounted omission during traversal.
type Omission struct {
	Target string         `json:"target"`
	Kind   string         `json:"kind"` // "object", "edge", "type", "value"
	Reason OmissionReason `json:"reason"`
	Depth  int            `json:"depth,omitempty"`
	Detail string         `json:"detail,omitempty"`
}

// QueryFailure records an RPC or decode failure for a specific query.
type QueryFailure struct {
	QueryPath string `json:"query_path"`
	Target    string `json:"target"`
	Error     string `json:"error"`
}

// Provenance records non-canonical capture metadata (excluded from CanonicalHash).
type Provenance struct {
	CapturedAtUTC string `json:"captured_at_utc"`
	NodeVersion   string `json:"node_version,omitempty"`
	Tool          string `json:"tool"`
}

// Snapshot is the canonical bounded realm inspection output consumed by Stage 2/3.
type Snapshot struct {
	SchemaVersion           string                  `json:"schema_version"`
	PackagePath             string                  `json:"package_path"`
	ChainID                 string                  `json:"chain_id"`
	RuntimeVersion          string                  `json:"runtime_version"`
	RequestedHeight         int64                   `json:"requested_height"`
	ObservedLatestHeight    int64                   `json:"observed_latest_height"`
	RootResponseHeight      int64                   `json:"root_response_height"`
	RootHasResponseHeight   bool                    `json:"root_has_response_height"`
	RootHeightBinding       chain.HeightBinding     `json:"root_height_binding"`
	RootProofAvailable      bool                    `json:"root_proof_available"`
	PackageRoots            []PackageRoot           `json:"package_roots"`
	Nodes                   []ObjectNode            `json:"nodes"`
	Edges                   []ObjectEdge            `json:"edges"`
	Types                   []TypeDefinition        `json:"types"`
	Omissions               []Omission              `json:"omissions"`
	Unresolved              []string                `json:"unresolved"`
	UnsupportedTypes        []amino.UnsupportedType `json:"unsupported_types"`
	QueryFailures           []QueryFailure          `json:"query_failures"`
	Budget                  Budget                  `json:"budget"`
	BudgetUsage             BudgetUsage             `json:"budget_usage"`
	Completeness            CompletenessStatus      `json:"completeness"`
	EvidenceClassifications []chain.EvidenceClass   `json:"evidence_classifications"`
	CoverageNote            string                  `json:"coverage_note"`
	Provenance              Provenance              `json:"provenance,omitempty"`
	CanonicalHash           string                  `json:"canonical_hash,omitempty"`
}

// canonicalSnapshot is the deterministic subset hashed for CanonicalHash
// (excludes Provenance.CapturedAtUTC and CanonicalHash itself).
type canonicalSnapshot struct {
	SchemaVersion           string                  `json:"schema_version"`
	PackagePath             string                  `json:"package_path"`
	ChainID                 string                  `json:"chain_id"`
	RuntimeVersion          string                  `json:"runtime_version"`
	RequestedHeight         int64                   `json:"requested_height"`
	ObservedLatestHeight    int64                   `json:"observed_latest_height"`
	RootResponseHeight      int64                   `json:"root_response_height"`
	RootHasResponseHeight   bool                    `json:"root_has_response_height"`
	RootHeightBinding       chain.HeightBinding     `json:"root_height_binding"`
	RootProofAvailable      bool                    `json:"root_proof_available"`
	PackageRoots            []PackageRoot           `json:"package_roots"`
	Nodes                   []ObjectNode            `json:"nodes"`
	Edges                   []ObjectEdge            `json:"edges"`
	Types                   []TypeDefinition        `json:"types"`
	Omissions               []Omission              `json:"omissions"`
	Unresolved              []string                `json:"unresolved"`
	UnsupportedTypes        []amino.UnsupportedType `json:"unsupported_types"`
	QueryFailures           []QueryFailure          `json:"query_failures"`
	Budget                  Budget                  `json:"budget"`
	BudgetUsage             BudgetUsage             `json:"budget_usage"`
	Completeness            CompletenessStatus      `json:"completeness"`
	EvidenceClassifications []chain.EvidenceClass   `json:"evidence_classifications"`
	CoverageNote            string                  `json:"coverage_note"`
}

// MarshalJSON marshals the full Snapshot deterministically.
func (s Snapshot) MarshalCanonicalJSON() ([]byte, error) {
	c := canonicalSnapshot{
		SchemaVersion:           s.SchemaVersion,
		PackagePath:             s.PackagePath,
		ChainID:                 s.ChainID,
		RuntimeVersion:          s.RuntimeVersion,
		RequestedHeight:         s.RequestedHeight,
		ObservedLatestHeight:    s.ObservedLatestHeight,
		RootResponseHeight:      s.RootResponseHeight,
		RootHasResponseHeight:   s.RootHasResponseHeight,
		RootHeightBinding:       s.RootHeightBinding,
		RootProofAvailable:      s.RootProofAvailable,
		PackageRoots:            s.PackageRoots,
		Nodes:                   s.Nodes,
		Edges:                   s.Edges,
		Types:                   s.Types,
		Omissions:               s.Omissions,
		Unresolved:              s.Unresolved,
		UnsupportedTypes:        s.UnsupportedTypes,
		QueryFailures:           s.QueryFailures,
		Budget:                  s.Budget,
		BudgetUsage:             s.BudgetUsage,
		Completeness:            s.Completeness,
		EvidenceClassifications: s.EvidenceClassifications,
		CoverageNote:            s.CoverageNote,
	}
	return json.Marshal(c)
}
