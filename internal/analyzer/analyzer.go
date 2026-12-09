package analyzer

import (
	"context"
	"sort"

	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// CollectObservations gathers all read-only external observations (node status
// and vm/qstorage baseline) via the Stage 1 ChainClient before pure rule evaluation.
func CollectObservations(ctx context.Context, client chain.ChainClient, cfg config.Config, snap snapshot.Snapshot) (Observations, error) {
	var obs Observations
	if client == nil {
		return obs, nil
	}

	if st, err := client.Status(ctx); err != nil {
		obs.StatusError = err.Error()
	} else {
		obs.Status = &st
	}

	if ctx.Err() != nil {
		return obs, ctx.Err()
	}

	runtimeVer := snap.RuntimeVersion
	if runtimeVer == "" && obs.Status != nil {
		runtimeVer = obs.Status.BuildVersion
	}

	storageObs := ObserveStorage(ctx, client, cfg.Realm.PackagePath, snap.RequestedHeight, true, runtimeVer)
	obs.Storage = &storageObs

	if len(snap.PackageRoots) > 0 {
		exists := true
		obs.TargetPathExists = &exists
	}

	return obs, ctx.Err()
}

// Analyze runs all registered deterministic preflight rules on the provided
// AnalysisInput and computes the policy outcome.
func Analyze(ctx context.Context, in AnalysisInput) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	if in.ConfigHash == "" {
		if h, err := in.Config.Hash(); err == nil {
			in.ConfigHash = h
		}
	}

	findings := make([]Finding, 0, len(defaultRules))
	for _, rule := range defaultRules {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		findings = append(findings, rule.Evaluate(in))
	}

	sort.Slice(findings, func(i, j int) bool {
		return findings[i].RuleID < findings[j].RuleID
	})

	policy := EvaluatePolicy(in.Config, findings)

	classSet := make(map[chain.EvidenceClass]struct{})
	for _, c := range in.Snapshot.EvidenceClassifications {
		classSet[c] = struct{}{}
	}
	for _, f := range findings {
		if f.EvidenceClass != "" {
			classSet[f.EvidenceClass] = struct{}{}
		}
	}
	classes := make([]chain.EvidenceClass, 0, len(classSet))
	for c := range classSet {
		classes = append(classes, c)
	}
	sort.Slice(classes, func(i, j int) bool {
		return classes[i] < classes[j]
	})

	return Result{
		Config:                  in.Config,
		ConfigHash:              in.ConfigHash,
		Snapshot:                in.Snapshot,
		Observations:            in.Observations,
		Findings:                findings,
		Policy:                  policy,
		EvidenceClassifications: classes,
	}, nil
}

// Run collects read-only observations and evaluates all deterministic preflight rules.
func Run(ctx context.Context, client chain.ChainClient, cfg config.Config, snap snapshot.Snapshot) (Result, error) {
	obs, err := CollectObservations(ctx, client, cfg, snap)
	if err != nil {
		return Result{}, err
	}
	cfgHash, _ := cfg.Hash()
	return Analyze(ctx, AnalysisInput{
		Config:       cfg,
		ConfigHash:   cfgHash,
		Snapshot:     snap,
		Observations: obs,
	})
}
