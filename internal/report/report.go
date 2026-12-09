package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
)

// BuildOptions configures non-canonical metadata and artifact references for Build.
type BuildOptions struct {
	ToolVersion    string
	GeneratedAtUTC string
	Artifacts      []ArtifactRef
}

// Build constructs a canonical Report from an analyzer.Result and computes its
// deterministic SHA-256 CanonicalHash (excluding volatile metadata).
func Build(res analyzer.Result, opts BuildOptions) (Report, error) {
	if strings.TrimSpace(res.Config.Realm.PackagePath) == "" {
		return Report{}, errors.New("cannot build report without target package_path")
	}
	if res.Policy.Decision == "" {
		return Report{}, errors.New("cannot build report without policy decision")
	}

	toolVer := strings.TrimSpace(opts.ToolVersion)
	if toolVer == "" {
		toolVer = DefaultToolVersion
	}
	genAt := strings.TrimSpace(opts.GeneratedAtUTC)
	if genAt == "" {
		genAt = time.Now().UTC().Format(time.RFC3339Nano)
	}

	findings := make([]analyzer.Finding, len(res.Findings))
	copy(findings, res.Findings)
	sort.Slice(findings, func(i, j int) bool {
		return findings[i].RuleID < findings[j].RuleID
	})

	limSet := make(map[string]struct{})
	for _, f := range findings {
		for _, l := range f.Limitations {
			if strings.TrimSpace(l) != "" {
				limSet[l] = struct{}{}
			}
		}
	}
	for _, om := range res.Snapshot.Omissions {
		limSet[fmt.Sprintf("snapshot omission (%s): %s [%s]", om.Kind, om.Target, om.Reason)] = struct{}{}
	}
	if res.Snapshot.CoverageNote != "" {
		limSet[res.Snapshot.CoverageNote] = struct{}{}
	}
	limitations := make([]string, 0, len(limSet))
	for l := range limSet {
		limitations = append(limitations, l)
	}
	sort.Strings(limitations)

	artifacts := make([]ArtifactRef, len(opts.Artifacts))
	copy(artifacts, opts.Artifacts)
	sort.Slice(artifacts, func(i, j int) bool {
		return artifacts[i].Name < artifacts[j].Name
	})

	r := Report{
		SchemaVersion:  SchemaVersion,
		ToolVersion:    toolVer,
		ConfigSHA256:   res.ConfigHash,
		TargetPackage:  res.Config.Realm.PackagePath,
		ChainID:        res.Snapshot.ChainID,
		RuntimeVersion: res.Snapshot.RuntimeVersion,
		SnapshotHash:   res.Snapshot.CanonicalHash,
		SnapshotCoverage: SnapshotCoverageSummary{
			Completeness:       res.Snapshot.Completeness,
			NodesTraversed:     len(res.Snapshot.Nodes),
			EdgesRecorded:      len(res.Snapshot.Edges),
			TypesResolved:      len(res.Snapshot.Types),
			Omissions:          len(res.Snapshot.Omissions),
			Unresolved:         len(res.Snapshot.Unresolved),
			UnsupportedTypes:   len(res.Snapshot.UnsupportedTypes),
			QueryFailures:      len(res.Snapshot.QueryFailures),
			RequestedHeight:    res.Snapshot.RequestedHeight,
			RootResponseHeight: res.Snapshot.RootResponseHeight,
			RootHeightBinding:  res.Snapshot.RootHeightBinding,
			RootProofAvailable: res.Snapshot.RootProofAvailable,
		},
		Observations:            res.Observations,
		Findings:                findings,
		Policy:                  res.Policy,
		EvidenceClassifications: append([]chain.EvidenceClass(nil), res.EvidenceClassifications...),
		OmissionsAndLimitations: limitations,
		Artifacts:               artifacts,
		GeneratedAtUTC:          genAt,
	}

	hash, err := r.ComputeCanonicalHash()
	if err != nil {
		return Report{}, err
	}
	r.CanonicalHash = hash
	return r, nil
}

// MarshalCanonicalJSON returns the deterministic canonical JSON bytes used for
// CanonicalHash (excluding volatile fields such as GeneratedAtUTC and CanonicalHash).
func (r Report) MarshalCanonicalJSON() ([]byte, error) {
	c := canonicalReport{
		SchemaVersion:           r.SchemaVersion,
		ToolVersion:             r.ToolVersion,
		ConfigSHA256:            r.ConfigSHA256,
		TargetPackage:           r.TargetPackage,
		ChainID:                 r.ChainID,
		RuntimeVersion:          r.RuntimeVersion,
		SnapshotHash:            r.SnapshotHash,
		SnapshotCoverage:        r.SnapshotCoverage,
		Observations:            r.Observations,
		Findings:                r.Findings,
		Policy:                  r.Policy,
		EvidenceClassifications: r.EvidenceClassifications,
		OmissionsAndLimitations: r.OmissionsAndLimitations,
		Artifacts:               r.Artifacts,
	}
	return json.Marshal(c)
}

// ComputeCanonicalHash computes "sha256:<hex>" of MarshalCanonicalJSON().
func (r Report) ComputeCanonicalHash() (string, error) {
	b, err := r.MarshalCanonicalJSON()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// MarshalJSONIndented renders the full Report as deterministic indented JSON.
func (r Report) MarshalJSONIndented() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// Validate verifies required report fields and checks CanonicalHash integrity.
func Validate(r Report) error {
	if r.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported report schema_version %q", r.SchemaVersion)
	}
	if strings.TrimSpace(r.TargetPackage) == "" {
		return errors.New("report missing target_package")
	}
	switch r.Policy.Decision {
	case analyzer.DecisionAllow, analyzer.DecisionWarn, analyzer.DecisionBlock, analyzer.DecisionIncomplete:
	default:
		return fmt.Errorf("invalid policy decision %q", r.Policy.Decision)
	}
	expected, err := r.ComputeCanonicalHash()
	if err != nil {
		return fmt.Errorf("compute canonical hash: %w", err)
	}
	if r.CanonicalHash != expected {
		return fmt.Errorf("canonical_hash mismatch: got %q, want %q", r.CanonicalHash, expected)
	}
	return nil
}
