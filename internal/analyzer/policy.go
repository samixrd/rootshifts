package analyzer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/samixrd/rootshifts/internal/config"
)

// EvaluatePolicy applies configured release policy to a deterministic set of findings.
// It never mutates findings, never turns UNVERIFIED into PASS, and distinguishes
// BLOCK from INCOMPLETE.
func EvaluatePolicy(cfg config.Config, findings []Finding) PolicyOutcome {
	out := PolicyOutcome{
		Decision: DecisionAllow,
	}

	failSeverities := map[Severity]bool{
		SeverityCritical: true,
		SeverityError:    true,
	}
	if cfg.Policy != nil && len(cfg.Policy.FailOnSeverity) > 0 {
		failSeverities = map[Severity]bool{
			SeverityCritical: true, // CRITICAL failures can never be ignored by fail_on_severity
		}
		for _, s := range cfg.Policy.FailOnSeverity {
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "critical":
				failSeverities[SeverityCritical] = true
			case "error", "block":
				failSeverities[SeverityError] = true
			case "warn":
				failSeverities[SeverityWarn] = true
			case "info":
				failSeverities[SeverityInfo] = true
			}
		}
	}

	proofRequired := make(map[string]bool)
	if cfg.Policy != nil {
		for _, id := range cfg.Policy.RequireProofForSelectedChecks {
			proofRequired[strings.TrimSpace(id)] = true
		}
	}

	hasOverride := cfg.Policy != nil &&
		cfg.Policy.AllowExplicitRedeployOverride != nil &&
		*cfg.Policy.AllowExplicitRedeployOverride &&
		strings.TrimSpace(cfg.Policy.RedeployOverrideJustification) != ""

	requireHeight := cfg.Policy != nil && cfg.Policy.RequireHeightBinding != nil && *cfg.Policy.RequireHeightBinding
	requireRuntime := cfg.Policy != nil && cfg.Policy.RequireRuntimeMatch != nil && *cfg.Policy.RequireRuntimeMatch

	for _, f := range findings {
		if f.Status == StatusFail {
			if f.RuleID == "RS-REDEPLOY-001" && hasOverride {
				out.OverrideApplied = true
				out.OverrideJustification = cfg.Policy.RedeployOverrideJustification
				out.WarningRules = append(out.WarningRules, f.RuleID)
				out.Reasons = append(out.Reasons, fmt.Sprintf("%s: redeploy block overridden with justification (%s)", f.RuleID, out.OverrideJustification))
				continue
			}
			if failSeverities[f.Severity] {
				out.BlockingRules = append(out.BlockingRules, f.RuleID)
				out.Reasons = append(out.Reasons, fmt.Sprintf("%s (%s): %s", f.RuleID, f.Severity, f.Explanation))
			} else {
				out.WarningRules = append(out.WarningRules, f.RuleID)
				out.Reasons = append(out.Reasons, fmt.Sprintf("%s (%s): %s", f.RuleID, f.Severity, f.Explanation))
			}
			continue
		}

		if f.Status == StatusUnverified {
			if f.RuleID == "RS-HEIGHT-001" && requireHeight {
				out.IncompleteRules = append(out.IncompleteRules, f.RuleID)
				out.Reasons = append(out.Reasons, fmt.Sprintf("%s: height binding required by policy", f.RuleID))
				continue
			}
			if f.RuleID == "RS-RUNTIME-001" && requireRuntime {
				out.IncompleteRules = append(out.IncompleteRules, f.RuleID)
				out.Reasons = append(out.Reasons, fmt.Sprintf("%s: runtime match required by policy", f.RuleID))
				continue
			}
			if f.RuleID == "RS-SNAPSHOT-001" && cfg.Snapshot.EffectiveRequireComplete() {
				out.IncompleteRules = append(out.IncompleteRules, f.RuleID)
				out.Reasons = append(out.Reasons, fmt.Sprintf("%s: complete snapshot required", f.RuleID))
				continue
			}
			out.WarningRules = append(out.WarningRules, f.RuleID)
			out.Reasons = append(out.Reasons, fmt.Sprintf("%s (UNVERIFIED): %s", f.RuleID, f.Explanation))
			continue
		}

		if f.Severity == SeverityWarn {
			out.WarningRules = append(out.WarningRules, f.RuleID)
			out.Reasons = append(out.Reasons, fmt.Sprintf("%s (WARN): %s", f.RuleID, f.Explanation))
		}
	}

	// Enforce policy.require_proof_for_selected_checks independently of rule status.
	for _, f := range findings {
		if !proofRequired[f.RuleID] || f.Status == StatusNotApplicable {
			continue
		}
		if f.EvidenceClass != EvidenceAppHashVerified {
			alreadyIncomplete := false
			for _, id := range out.IncompleteRules {
				if id == f.RuleID {
					alreadyIncomplete = true
					break
				}
			}
			if !alreadyIncomplete {
				out.IncompleteRules = append(out.IncompleteRules, f.RuleID)
			}
			out.Reasons = append(out.Reasons, fmt.Sprintf("%s: APP_HASH_VERIFIED proof required by policy (got %s)", f.RuleID, f.EvidenceClass))
		}
	}

	sort.Strings(out.BlockingRules)
	sort.Strings(out.IncompleteRules)
	sort.Strings(out.WarningRules)

	switch {
	case len(out.BlockingRules) > 0:
		out.Decision = DecisionBlock
	case len(out.IncompleteRules) > 0:
		out.Decision = DecisionIncomplete
	case len(out.WarningRules) > 0:
		out.Decision = DecisionWarn
	default:
		out.Decision = DecisionAllow
	}

	return out
}
