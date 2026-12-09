package report

import (
	"fmt"
	"strings"

	"github.com/samixrd/rootshifts/internal/analyzer"
)

// RenderMarkdown renders a deterministic, human-readable engineering report.
// It never hides unverified evidence and never presents a green/ALLOW summary
// when a blocking or incomplete condition exists.
func RenderMarkdown(r Report) string {
	var b strings.Builder

	b.WriteString("# ROOTSHIFT Preflight Evidence Report\n\n")
	b.WriteString("## Summary\n\n")
	fmt.Fprintf(&b, "- **Policy Decision:** `%s`\n", r.Policy.Decision)
	fmt.Fprintf(&b, "- **Target Realm:** `%s`\n", r.TargetPackage)
	fmt.Fprintf(&b, "- **Chain ID:** `%s`\n", emptyDash(r.ChainID))
	fmt.Fprintf(&b, "- **Gno Runtime Version:** `%s`\n", emptyDash(r.RuntimeVersion))
	fmt.Fprintf(&b, "- **Snapshot Coverage:** `%s` (nodes=%d, edges=%d, types=%d, omissions=%d, unresolved=%d)\n",
		r.SnapshotCoverage.Completeness,
		r.SnapshotCoverage.NodesTraversed,
		r.SnapshotCoverage.EdgesRecorded,
		r.SnapshotCoverage.TypesResolved,
		r.SnapshotCoverage.Omissions,
		r.SnapshotCoverage.Unresolved,
	)
	fmt.Fprintf(&b, "- **Height Binding:** requested=`%d`, observed=`%d` (`%s`), proof_available=`%t`\n",
		r.SnapshotCoverage.RequestedHeight,
		r.SnapshotCoverage.RootResponseHeight,
		r.SnapshotCoverage.RootHeightBinding,
		r.SnapshotCoverage.RootProofAvailable,
	)
	if r.Policy.OverrideApplied {
		fmt.Fprintf(&b, "- **Redeploy Override Applied:** `true` (justification: %s)\n", r.Policy.OverrideJustification)
	}
	b.WriteString("\n")

	if len(r.Policy.Reasons) > 0 {
		b.WriteString("### Policy Reasons\n\n")
		for _, reason := range r.Policy.Reasons {
			fmt.Fprintf(&b, "- %s\n", reason)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Findings by Severity\n\n")
	severities := []analyzer.Severity{
		analyzer.SeverityCritical,
		analyzer.SeverityError,
		analyzer.SeverityWarn,
		analyzer.SeverityInfo,
	}
	for _, sev := range severities {
		var group []analyzer.Finding
		for _, f := range r.Findings {
			if f.Severity == sev {
				group = append(group, f)
			}
		}
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s (%d)\n\n", sev, len(group))
		for _, f := range group {
			fmt.Fprintf(&b, "- **`%s` — %s** [`%s`, evidence=`%s`]: %s\n",
				f.RuleID, f.Title, f.Status, f.EvidenceClass, f.Explanation)
			if f.Observed != "" {
				fmt.Fprintf(&b, "  - Observed: `%s`\n", f.Observed)
			}
			if f.Expected != "" {
				fmt.Fprintf(&b, "  - Expected: `%s`\n", f.Expected)
			}
			if f.Remediation != "" {
				fmt.Fprintf(&b, "  - Remediation: %s\n", f.Remediation)
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("## Failed Checks\n\n")
	var failed []analyzer.Finding
	for _, f := range r.Findings {
		if f.Status == analyzer.StatusFail {
			failed = append(failed, f)
		}
	}
	if len(failed) == 0 {
		b.WriteString("None.\n\n")
	} else {
		for _, f := range failed {
			fmt.Fprintf(&b, "- `%s` (%s): %s\n", f.RuleID, f.Severity, f.Explanation)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Unverified Checks\n\n")
	var unverified []analyzer.Finding
	for _, f := range r.Findings {
		if f.Status == analyzer.StatusUnverified {
			unverified = append(unverified, f)
		}
	}
	if len(unverified) == 0 {
		b.WriteString("None.\n\n")
	} else {
		for _, f := range unverified {
			fmt.Fprintf(&b, "- `%s` (%s): %s\n", f.RuleID, f.EvidenceClass, f.Explanation)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Storage and Deposit Observations\n\n")
	if r.Observations.Storage == nil {
		b.WriteString("No `vm/qstorage` observation collected.\n\n")
	} else {
		st := r.Observations.Storage
		fmt.Fprintf(&b, "- **Parse Status:** `%s` (evidence=`%s`, height_binding=`%s`)\n",
			st.ParseStatus, st.EvidenceClass, st.HeightBinding)
		if st.Metrics != nil {
			fmt.Fprintf(&b, "- **Observed Storage Bytes:** `%d`\n", st.Metrics.StorageBytes)
			fmt.Fprintf(&b, "- **Observed Deposit:** `%d` (`%s`)\n", st.Metrics.DepositUgnot, st.Metrics.DepositUnit)
		}
		if st.Error != "" {
			fmt.Fprintf(&b, "- **Observation Error:** `%s`\n", st.Error)
		}
		b.WriteString("- *Note:* `vm/qstorage` records current observed baseline only and does not predict migration storage delta.\n\n")
	}

	b.WriteString("## Explicit Limitations\n\n")
	if len(r.OmissionsAndLimitations) == 0 {
		b.WriteString("None recorded.\n\n")
	} else {
		for _, lim := range r.OmissionsAndLimitations {
			fmt.Fprintf(&b, "- %s\n", lim)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Provenance & Checksums\n\n")
	fmt.Fprintf(&b, "- **Report Schema Version:** `%s`\n", r.SchemaVersion)
	fmt.Fprintf(&b, "- **Tool Version:** `%s`\n", r.ToolVersion)
	fmt.Fprintf(&b, "- **Config SHA-256:** `%s`\n", emptyDash(r.ConfigSHA256))
	fmt.Fprintf(&b, "- **Snapshot Canonical Hash:** `%s`\n", emptyDash(r.SnapshotHash))
	fmt.Fprintf(&b, "- **Report Canonical Hash:** `%s`\n", emptyDash(r.CanonicalHash))
	if len(r.Artifacts) > 0 {
		b.WriteString("\n### Referenced Artifacts\n\n")
		for _, art := range r.Artifacts {
			fmt.Fprintf(&b, "- `%s`: `%s` (%d bytes)\n", art.Name, art.SHA256, art.Bytes)
		}
	}
	b.WriteString("\n")

	return b.String()
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
