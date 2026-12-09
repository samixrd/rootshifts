package analyzer

import (
	"fmt"
	"strings"

	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

const ruleVersion = "1.0"

// RuleInput is the pure, immutable input passed to every preflight rule.
type RuleInput struct {
	Config       AnalysisInput
	Observations Observations
}

// RuleFunc evaluates a single deterministic preflight rule.
type RuleFunc func(in AnalysisInput) Finding

type registeredRule struct {
	ID       string
	Evaluate RuleFunc
}

var defaultRules = []registeredRule{
	{ID: "RS-CONFIG-001", Evaluate: evalConfigConsistency},
	{ID: "RS-SNAPSHOT-001", Evaluate: evalSnapshotCoverage},
	{ID: "RS-HEIGHT-001", Evaluate: evalHeightBinding},
	{ID: "RS-PROOF-001", Evaluate: evalProofAvailability},
	{ID: "RS-RUNTIME-001", Evaluate: evalRuntimeCompatibility},
	{ID: "RS-REDEPLOY-001", Evaluate: evalRedeployRisk},
	{ID: "RS-STORAGE-001", Evaluate: evalStorageBaseline},
}

func evalConfigConsistency(in AnalysisInput) Finding {
	f := Finding{
		RuleID:          "RS-CONFIG-001",
		RuleVersion:     ruleVersion,
		Title:           "Configuration and Policy Consistency",
		EvidenceClass:   EvidenceRPCObserved,
		Source:          "internal/config",
		Provenance:      "config_sha256:" + in.ConfigHash,
		RequestedHeight: in.Snapshot.RequestedHeight,
	}

	if err := in.Config.Validate(); err != nil {
		f.Severity = SeverityCritical
		f.Status = StatusFail
		f.Explanation = fmt.Sprintf("configuration failed semantic validation: %v", err)
		f.Observed = err.Error()
		f.Remediation = "Fix the reported configuration or policy validation errors before running preflight."
		return f
	}

	var notes []string
	if !in.Config.Snapshot.EffectiveRequireComplete() {
		notes = append(notes, "snapshot.require_complete is false (partial snapshots permitted)")
	}
	if in.Config.Policy != nil && in.Config.Policy.AllowExplicitRedeployOverride != nil && *in.Config.Policy.AllowExplicitRedeployOverride {
		notes = append(notes, fmt.Sprintf("explicit redeploy override enabled with justification: %q", in.Config.Policy.RedeployOverrideJustification))
	}

	if len(notes) > 0 {
		f.Severity = SeverityWarn
		f.Status = StatusPass
		f.Explanation = "configuration is valid with policy warnings: " + strings.Join(notes, "; ")
		f.Observed = strings.Join(notes, "; ")
		return f
	}

	f.Severity = SeverityInfo
	f.Status = StatusPass
	f.Explanation = "configuration and policy settings passed Stage 1 semantic validation"
	f.Observed = "valid"
	return f
}

func evalSnapshotCoverage(in AnalysisInput) Finding {
	snap := in.Snapshot
	f := Finding{
		RuleID:            "RS-SNAPSHOT-001",
		RuleVersion:       ruleVersion,
		Title:             "Snapshot Coverage",
		EvidenceClass:     EvidenceRPCObserved,
		Source:            "internal/snapshot",
		Provenance:        snap.CanonicalHash,
		RequestedHeight:   snap.RequestedHeight,
		ObservedHeight:    snap.RootResponseHeight,
		HasObservedHeight: snap.RootHasResponseHeight,
		Expected:          string(snapshot.CompletenessComplete),
		Observed:          string(snap.Completeness),
		Limitations: []string{
			"COMPLETE only means all discovered supported references were traversed within configured budgets; it does not prove universal realm-state completeness or enumerate unreachable objects.",
		},
	}

	switch snap.Completeness {
	case snapshot.CompletenessComplete:
		if snap.BudgetUsage.Exhausted || len(snap.Omissions) > 0 || len(snap.Unresolved) > 0 || len(snap.UnsupportedTypes) > 0 || len(snap.QueryFailures) > 0 {
			f.Severity = SeverityError
			f.Status = StatusUnverified
			f.EvidenceClass = EvidenceUnverified
			f.Explanation = "snapshot marked COMPLETE has inconsistent omission, failure, or budget-exhaustion metadata"
			f.Remediation = "Re-run snapshot capture and inspect omission/failure ledgers."
			return f
		}
		f.Severity = SeverityInfo
		f.Status = StatusPass
		f.Explanation = fmt.Sprintf("bounded snapshot traversal completed (%d nodes, %d edges, %d types) within configured budgets", len(snap.Nodes), len(snap.Edges), len(snap.Types))
		return f

	case snapshot.CompletenessPartial:
		requireComplete := in.Config.Snapshot.EffectiveRequireComplete()
		if in.Config.Policy != nil && in.Config.Policy.FailOnPartialSnapshot != nil {
			requireComplete = *in.Config.Policy.FailOnPartialSnapshot
		}
		if requireComplete {
			f.Severity = SeverityError
			f.Status = StatusFail
			f.Explanation = fmt.Sprintf("snapshot is PARTIAL (%d omissions, %d unresolved, %d unsupported types, %d query failures) while policy requires COMPLETE traversal",
				len(snap.Omissions), len(snap.Unresolved), len(snap.UnsupportedTypes), len(snap.QueryFailures))
			f.Remediation = "Increase snapshot budgets or resolve failing/unsupported object queries."
		} else {
			f.Severity = SeverityWarn
			f.Status = StatusUnverified
			f.EvidenceClass = EvidenceUnverified
			f.Explanation = fmt.Sprintf("snapshot is PARTIAL (%d omissions, %d unresolved, %d unsupported types, %d query failures); traversal coverage is incomplete",
				len(snap.Omissions), len(snap.Unresolved), len(snap.UnsupportedTypes), len(snap.QueryFailures))
		}
		return f

	case snapshot.CompletenessFailed:
		f.Severity = SeverityCritical
		f.Status = StatusFail
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = "snapshot root discovery or critical query FAILED; realm state could not be inspected"
		f.Remediation = "Verify RPC connectivity, package_path, and node status."
		return f

	default:
		f.Severity = SeverityError
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = fmt.Sprintf("missing or unrecognized snapshot completeness status %q", snap.Completeness)
		return f
	}
}

func evalHeightBinding(in AnalysisInput) Finding {
	snap := in.Snapshot
	requireBinding := in.Config.Policy != nil && in.Config.Policy.RequireHeightBinding != nil && *in.Config.Policy.RequireHeightBinding

	f := Finding{
		RuleID:            "RS-HEIGHT-001",
		RuleVersion:       ruleVersion,
		Title:             "Height Binding",
		Source:            "vm/qpkg_json",
		Provenance:        snap.CanonicalHash,
		RequestedHeight:   snap.RequestedHeight,
		ObservedHeight:    snap.RootResponseHeight,
		HasObservedHeight: snap.RootHasResponseHeight,
		Observed:          string(snap.RootHeightBinding),
	}
	if snap.RequestedHeight > 0 {
		f.Expected = fmt.Sprintf("height=%d", snap.RequestedHeight)
	} else {
		f.Expected = "latest (height=0)"
	}

	switch snap.RootHeightBinding {
	case chain.HeightBindingMatched:
		f.Severity = SeverityInfo
		f.Status = StatusPass
		f.EvidenceClass = EvidenceRPCObserved
		f.Explanation = fmt.Sprintf("response height %d matches requested height %d", snap.RootResponseHeight, snap.RequestedHeight)
		return f

	case chain.HeightBindingResponseHeightZero:
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = fmt.Sprintf("explicit height %d was requested, but RPC returned response height 0; historical state binding is unverified", snap.RequestedHeight)
		f.Limitations = []string{"Gno VM module queries on v1.8.0-rc.1 return ResponseQuery.Height=0 and do not bind historical state."}
		f.Remediation = "Use deterministic local replay or proof-bearing store queries when historical height binding is required."
		return f

	case chain.HeightBindingMismatch:
		f.EvidenceClass = EvidenceUnverified
		if requireBinding {
			f.Severity = SeverityError
			f.Status = StatusFail
			f.Explanation = fmt.Sprintf("requested height %d does not match observed response height %d under strict height-binding policy", snap.RequestedHeight, snap.RootResponseHeight)
		} else {
			f.Severity = SeverityWarn
			f.Status = StatusUnverified
			f.Explanation = fmt.Sprintf("requested height %d does not match observed response height %d", snap.RequestedHeight, snap.RootResponseHeight)
		}
		f.Remediation = "Verify node state retention or re-query at a supported height."
		return f

	case chain.HeightBindingLatest:
		f.EvidenceClass = EvidenceRPCObserved
		f.Limitations = []string{"Latest-state query without explicit historical height binding (RPC_OBSERVED, not historical verification)."}
		if requireBinding {
			f.Severity = SeverityWarn
			f.Status = StatusUnverified
			f.Explanation = "latest-state query used (requested height 0) while policy requires explicit height binding"
			f.Remediation = "Pin an explicit realm.height or disable policy.require_height_binding."
		} else {
			f.Severity = SeverityInfo
			f.Status = StatusPass
			f.Explanation = fmt.Sprintf("latest-state RPC observation at node height %d (no explicit historical height requested)", snap.ObservedLatestHeight)
		}
		return f

	default:
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = "height binding metadata is missing or unrecognized"
		return f
	}
}

func evalProofAvailability(in AnalysisInput) Finding {
	snap := in.Snapshot
	f := Finding{
		RuleID:            "RS-PROOF-001",
		RuleVersion:       ruleVersion,
		Title:             "Proof Availability and Verification",
		Source:            "vm/qpkg_json",
		Provenance:        snap.CanonicalHash,
		RequestedHeight:   snap.RequestedHeight,
		ObservedHeight:    snap.RootResponseHeight,
		HasObservedHeight: snap.RootHasResponseHeight,
	}

	if !snap.RootProofAvailable {
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Expected = "verified app-hash proof"
		f.Observed = "proof absent (null)"
		f.Explanation = "ABCI query returned no cryptographic proof; state is not APP_HASH_VERIFIED"
		f.Limitations = []string{"Gno VM module routes (vm/qpkg_json, vm/qobject_json, vm/qtype_json) return Proof: null on v1.8.0-rc.1."}
		return f
	}

	if in.Observations.ProofVerifier == nil {
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Expected = "verified app-hash proof"
		f.Observed = "proof present, verifier absent"
		f.Explanation = "a non-null proof payload was returned, but no independent app-hash ProofVerifier is available; proof cannot be promoted to APP_HASH_VERIFIED"
		return f
	}

	verified, detail, err := in.Observations.ProofVerifier.VerifyProof(chain.ABCIResponse{
		RequestedHeight:   snap.RequestedHeight,
		ResponseHeight:    snap.RootResponseHeight,
		HasResponseHeight: snap.RootHasResponseHeight,
	})
	if err != nil || !verified {
		f.Severity = SeverityCritical
		f.Status = StatusFail
		f.EvidenceClass = EvidenceUnverified
		f.Expected = "valid app-hash proof"
		f.Observed = fmt.Sprintf("verification failed (%v %s)", err, detail)
		f.Explanation = "cryptographic proof verification failed against app-hash root"
		f.Remediation = "Reject unverified/tampered proof response and inspect RPC node integrity."
		return f
	}

	f.Severity = SeverityInfo
	f.Status = StatusPass
	f.EvidenceClass = EvidenceAppHashVerified
	f.Expected = "valid app-hash proof"
	f.Observed = detail
	f.Explanation = "proof independently verified against app-hash root"
	return f
}

func evalRuntimeCompatibility(in AnalysisInput) Finding {
	target := strings.TrimSpace(in.Config.Network.GnoVersion)
	observed := strings.TrimSpace(in.Snapshot.RuntimeVersion)
	if observed == "" && in.Observations.Status != nil {
		observed = strings.TrimSpace(in.Observations.Status.BuildVersion)
	}

	f := Finding{
		RuleID:          "RS-RUNTIME-001",
		RuleVersion:     ruleVersion,
		Title:           "Runtime Compatibility",
		Source:          "/status.build_version",
		Provenance:      in.Snapshot.ChainID,
		RequestedHeight: in.Snapshot.RequestedHeight,
		Expected:        target,
		Observed:        observed,
	}

	if target == "" {
		f.Severity = SeverityInfo
		f.Status = StatusNotApplicable
		f.EvidenceClass = EvidenceRPCObserved
		f.Explanation = "no network.gno_version configured; runtime compatibility check not applicable"
		if observed != "" {
			f.Limitations = []string{fmt.Sprintf("observed Gno build_version is %q", observed)}
		}
		return f
	}

	if observed == "" {
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = "Gno runtime build_version is missing from node status; TM2 node_info.version is not substituted for Gno runtime version"
		f.Remediation = "Verify node build_version metadata or pin target runtime manually."
		return f
	}

	if observed == target {
		f.Severity = SeverityInfo
		f.Status = StatusPass
		f.EvidenceClass = EvidenceRPCObserved
		f.Explanation = fmt.Sprintf("observed Gno build_version %q matches configured target %q", observed, target)
		return f
	}

	f.Severity = SeverityError
	f.Status = StatusFail
	f.EvidenceClass = EvidenceRPCObserved
	f.Explanation = fmt.Sprintf("observed Gno build_version %q does not match configured target %q", observed, target)
	f.Remediation = "Align network.gno_version with the target chain's pinned Gno release."
	return f
}

func evalRedeployRisk(in AnalysisInput) Finding {
	mode := in.Config.Realm.UpgradeMode
	f := Finding{
		RuleID:          "RS-REDEPLOY-001",
		RuleVersion:     ruleVersion,
		Title:           "Existing-Path Redeployment Risk",
		Source:          "phase1-redeployment-evidence+observations",
		Provenance:      in.Config.Realm.PackagePath,
		RequestedHeight: in.Snapshot.RequestedHeight,
		Observed:        mode,
	}

	switch mode {
	case "new_path_migrate":
		f.Severity = SeverityInfo
		f.Status = StatusPass
		f.EvidenceClass = EvidenceRPCObserved
		f.Expected = "new_path_migrate"
		f.Explanation = "new_path_migrate avoids same-path redeployment state-reset behavior"
		return f

	case "":
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = "realm.upgrade_mode is not configured; redeployment risk cannot be evaluated"
		return f

	case "same_path_redeploy":
		obs := in.Observations
		if obs.TargetPathExists != nil && !*obs.TargetPathExists {
			f.Severity = SeverityInfo
			f.Status = StatusPass
			f.EvidenceClass = EvidenceRPCObserved
			f.Explanation = "target package path does not currently exist; initial deployment does not overwrite existing state"
			return f
		}

		if obs.TargetPathExists == nil || obs.RealmIsPrivate == nil || strings.TrimSpace(in.Snapshot.RuntimeVersion) == "" {
			f.Severity = SeverityWarn
			f.Status = StatusUnverified
			f.EvidenceClass = EvidenceUnverified
			f.Explanation = "same_path_redeploy selected, but path existence, realm privacy, or runtime version evidence is incomplete"
			f.Limitations = []string{
				"Phase 1 local VM evidence (v1.8.0-rc.1) observed state reset and storage/deposit changes in a specific private-realm same-path redeployment; this is not generalized without confirmed privacy/path conditions.",
			}
			return f
		}

		if *obs.TargetPathExists && *obs.RealmIsPrivate {
			f.Severity = SeverityCritical
			f.Status = StatusFail
			f.EvidenceClass = EvidenceLocalReplayVerified
			f.Expected = "new_path_migrate or non-private/non-existent target"
			f.Observed = fmt.Sprintf("same_path_redeploy on existing private realm (%s)", in.Snapshot.RuntimeVersion)
			f.Explanation = "confirmed same-path redeployment on an existing private realm; Phase 1 pinned v1.8.0-rc.1 evidence demonstrated state reset and increased storage/deposit behavior under this scenario"
			f.Remediation = "Switch to upgrade_mode: new_path_migrate or supply an explicit policy.redeploy_override_justification."
			return f
		}

		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = "same_path_redeploy on existing non-private realm; Phase 1 destructive reset evidence was bounded to private realms, so behavior on this realm is unverified"
		return f

	default:
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = fmt.Sprintf("unrecognized upgrade_mode %q", mode)
		return f
	}
}

func evalStorageBaseline(in AnalysisInput) Finding {
	st := in.Observations.Storage
	f := Finding{
		RuleID:          "RS-STORAGE-001",
		RuleVersion:     ruleVersion,
		Title:           "Storage and Deposit Baseline",
		Source:          "vm/qstorage",
		Provenance:      in.Config.Realm.PackagePath,
		RequestedHeight: in.Snapshot.RequestedHeight,
		Limitations: []string{
			"Measures current observed qstorage baseline only; does NOT predict future migration storage delta or establish historical storage state.",
		},
	}

	if st == nil {
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = "no vm/qstorage observation was collected"
		return f
	}

	f.RequestedHeight = st.RequestedHeight
	f.ObservedHeight = st.ResponseHeight
	f.HasObservedHeight = st.HasResponseHeight

	if st.ParseStatus != StorageParsed || st.Metrics == nil {
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Observed = string(st.ParseStatus)
		f.Explanation = fmt.Sprintf("vm/qstorage observation is %s: %s", st.ParseStatus, st.Error)
		return f
	}

	f.Observed = fmt.Sprintf("storage_bytes=%d, deposit_ugnot=%d (%s)", st.Metrics.StorageBytes, st.Metrics.DepositUgnot, st.Metrics.DepositUnit)

	var violations []string
	if in.Config.Policy != nil {
		if in.Config.Policy.StorageBudgetBytes != nil && st.Metrics.StorageBytes > *in.Config.Policy.StorageBudgetBytes {
			violations = append(violations, fmt.Sprintf("observed storage_bytes %d > budget %d", st.Metrics.StorageBytes, *in.Config.Policy.StorageBudgetBytes))
		}
		if in.Config.Policy.DepositBudgetUgnot != nil && st.Metrics.DepositUgnot > *in.Config.Policy.DepositBudgetUgnot {
			violations = append(violations, fmt.Sprintf("observed deposit_ugnot %d > budget %d", st.Metrics.DepositUgnot, *in.Config.Policy.DepositBudgetUgnot))
		}
	}

	if len(violations) > 0 {
		f.Severity = SeverityError
		f.Status = StatusFail
		f.EvidenceClass = st.EvidenceClass
		f.Explanation = "observed qstorage baseline exceeds configured budget: " + strings.Join(violations, "; ")
		f.Remediation = "Review realm storage usage or adjust configured baseline budgets."
		return f
	}

	if st.RequestedHeight > 0 && st.HeightBinding != chain.HeightBindingMatched {
		f.Severity = SeverityWarn
		f.Status = StatusUnverified
		f.EvidenceClass = EvidenceUnverified
		f.Explanation = fmt.Sprintf("vm/qstorage parsed (%s), but response height %d is not bound to requested height %d (%s)",
			f.Observed, st.ResponseHeight, st.RequestedHeight, st.HeightBinding)
		return f
	}

	f.Severity = SeverityInfo
	f.Status = StatusPass
	f.EvidenceClass = st.EvidenceClass
	f.Explanation = fmt.Sprintf("observed qstorage baseline within configured budgets (%s)", f.Observed)
	return f
}
