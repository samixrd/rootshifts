package rehearsal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/invariants"
	"github.com/samixrd/rootshifts/internal/report"
	"github.com/samixrd/rootshifts/internal/snapshot"
)

// RunOptions overrides real backend construction (used by deterministic tests).
type RunOptions struct {
	Backend       RuntimeBackend
	GnodevBin     string
	GnokeyBin     string
	GnoRoot       string
	ToolVersion   string // report producer version; empty uses report.DefaultToolVersion
	ClientFactory func(rpcAddress string) (chain.ChainClient, error)
}

// stepRecorder builds the execution timeline.
type stepRecorder struct {
	events []TimelineEvent
}

func (r *stepRecorder) step(name string, fn func() error) error {
	start := time.Now()
	err := fn()
	ev := TimelineEvent{
		Step:       name,
		Status:     "ok",
		StartedAt:  start.UTC().Format(time.RFC3339Nano),
		DurationMs: time.Since(start).Milliseconds(),
	}
	if err != nil {
		ev.Status = "failed"
		ev.Detail = err.Error()
	}
	r.events = append(r.events, ev)
	return err
}

func (r *stepRecorder) skip(name, detail string) {
	r.events = append(r.events, TimelineEvent{Step: name, Status: "skipped", StartedAt: time.Now().UTC().Format(time.RFC3339Nano), Detail: detail})
}

// Run executes a complete controlled local Gno migration rehearsal and returns
// full evidence. Execution errors never produce ALLOW: they are recorded and
// force a BLOCK/INCOMPLETE canonical decision.
func Run(ctx context.Context, cfg config.Config, opts RunOptions) ExecutionResult {
	res := ExecutionResult{Config: cfg}
	rec := &stepRecorder{}
	var execErr error
	var ws *Workspace
	var handles []NodeHandle
	cleanupEnabled := true
	if cfg.Rehearsal != nil && cfg.Rehearsal.Runtime != nil && cfg.Rehearsal.Runtime.CleanupOnExit != nil {
		cleanupEnabled = *cfg.Rehearsal.Runtime.CleanupOnExit
	}

	finish := func() ExecutionResult {
		res.Timeline = rec.events
		if ctx.Err() != nil || errors.Is(execErr, context.Canceled) || errors.Is(execErr, context.DeadlineExceeded) {
			res.Interrupted = true
		}
		if execErr != nil {
			res.Error = execErr.Error()
		}
		// Stop any still-running node handles.
		cleanupErr := stopAllHandles(handles)
		if ws != nil && cleanupEnabled {
			if cerr := ws.Cleanup(); cerr != nil {
				cleanupErr = firstErr(cleanupErr, cerr)
			}
		}
		if cleanupErr != nil {
			res.CleanupError = cleanupErr.Error()
			res.CleanupOK = false
			// Cleanup failure must not leave a false ALLOW.
			if res.Report.Policy.Decision == analyzer.DecisionAllow {
				res.Report.Policy.Decision = analyzer.DecisionBlock
				res.Report.Policy.Reasons = append(res.Report.Policy.Reasons, "REH-CLEANUP: "+cleanupErr.Error())
			}
		} else {
			res.CleanupOK = true
		}
		return res
	}

	toolVer := opts.ToolVersion
	if toolVer == "" {
		toolVer = report.DefaultToolVersion
	}

	if cfg.Rehearsal == nil {
		execErr = fmt.Errorf("rehearsal configuration is required")
		res.Report = blockedReport(cfg, toolVer, execErr.Error())
		return finish()
	}
	r := cfg.Rehearsal
	res.UpgradeMode = r.UpgradeMode

	timeout := DefaultTimeout
	if r.Runtime != nil && r.Runtime.TimeoutSeconds > 0 {
		timeout = time.Duration(r.Runtime.TimeoutSeconds) * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	gnodevBin := firstNonEmpty(opts.GnodevBin, binFromRuntime(r, "gnodev"), os.Getenv("GNODEV_BIN"), "gnodev")
	gnokeyBin := firstNonEmpty(opts.GnokeyBin, binFromRuntime(r, "gnokey"), os.Getenv("GNOKEY_BIN"), "gnokey")
	gnoRoot := firstNonEmpty(opts.GnoRoot, runtimeGnoRoot(r), os.Getenv("GNOROOT"), os.Getenv("GNO_ROOT"))
	adapter := ResolveAdapter(r.Migration.Adapter)
	backend := opts.Backend
	if backend == nil {
		if adapter == AdapterGnokey {
			backend = &GnokeyBackend{GnokeyBin: gnokeyBin}
		} else {
			backend = &StagingBackend{}
		}
	}
	rpcHost := "127.0.0.1"
	if r.Runtime != nil && r.Runtime.RPCHost == "localhost" {
		rpcHost = "127.0.0.1"
	}
	clientFactory := opts.ClientFactory
	if clientFactory == nil {
		clientFactory = func(addr string) (chain.ChainClient, error) {
			return chain.NewHTTPClient("http://"+addr, chain.WithTimeout(10*time.Second), chain.WithRetries(1, 100*time.Millisecond))
		}
	}

	// --- provision isolated workspace ---
	err := rec.step("provision_workspace", func() error {
		var perr error
		ws, perr = ProvisionWorkspace(r.Source.PackagePath, r.Source.SourceDir, r.Target.PackagePath, r.Target.SourceDir)
		if perr != nil {
			return perr
		}
		if r.Runtime != nil && r.Runtime.MaxWorkDirBytes > 0 {
			size, serr := DirSizeBytes(ws.RootDir)
			if serr != nil {
				return serr
			}
			if size > r.Runtime.MaxWorkDirBytes {
				return fmt.Errorf("workspace size %d exceeds max_workdir_bytes %d", size, r.Runtime.MaxWorkDirBytes)
			}
		}
		return nil
	})
	if err != nil {
		execErr = err
		res.Report = blockedReport(cfg, toolVer, err.Error())
		return finish()
	}

	var before, after invariants.PhaseState
	var afterStatus *chain.Status
	var lastRPC string

	startNode := func(pkgDirArg, txsFile, caller, workDir string) (NodeHandle, chain.ChainClient, *chain.Status, error) {
		rpcAddr, aerr := AllocateLoopbackPort(rpcHost)
		if aerr != nil {
			return nil, nil, nil, aerr
		}
		if workDir == "" {
			workDir = ws.WorkDir
		}
		h, serr := backend.StartNode(runCtx, NodeStartOptions{
			GnodevBin: gnodevBin, GnoRoot: gnoRoot,
			HomeDir: ws.HomeDir, WorkDir: workDir, EmptyHome: true,
			CallerAddress: caller, RPCAddress: rpcAddr,
			ReadinessWait: DefaultReadinessTimeout,
			TxsFile:       txsFile, PkgDirArg: pkgDirArg,
		})
		if serr != nil {
			return nil, nil, nil, serr
		}
		handles = append(handles, h)
		lastRPC = h.RPCAddress()
		client, cerr := clientFactory(h.RPCAddress())
		if cerr != nil {
			return h, nil, nil, cerr
		}
		var st *chain.Status
		if s, serr := client.Status(runCtx); serr == nil {
			st = &s
		}
		return h, client, st, nil
	}

	stopHandle := func(h NodeHandle) error {
		if h == nil {
			return nil
		}
		serr := h.Stop(runCtx)
		// Verify the listener is gone.
		if conn, derr := net.DialTimeout("tcp", h.RPCAddress(), 300*time.Millisecond); derr == nil {
			_ = conn.Close()
			return fmt.Errorf("listener still accepting connections at %s after node stop", h.RPCAddress())
		}
		return serr
	}

	if adapter == AdapterGnokey {
		execErr = runGnokeyFlow(runCtx, rec, backend, gnokeyBin, ws, cfg, startNode, stopHandle,
			&before, &after, &afterStatus, &lastRPC)
	} else {
		execErr = runStagingFlow(runCtx, rec, backend, ws, cfg, startNode, stopHandle,
			&before, &after, &afterStatus, &lastRPC)
	}
	if ctx.Err() != nil {
		res.Interrupted = true
	}
	res.RPCAddress = lastRPC
	res.Before = before
	res.After = after

	// --- evaluate invariants + Stage 2 analyzer + canonical report ---
	// Evaluation is pure and runs even after execution failure so captured
	// evidence is honestly classified (UNVERIFIED/FAIL), never dropped.
	evalCtx := context.Background()
	decls := append([]config.Invariant(nil), cfg.Invariants...)
	if r.StorageBudget != nil && (r.StorageBudget.MaxStorageDeltaBytes != nil || r.StorageBudget.MaxDepositDeltaUgnot != nil || r.StorageBudget.ExpectedRefundUgnot != nil) {
		hasStorageInv := false
		for _, d := range decls {
			if d.Kind == "storage_delta" || d.Kind == "storage_delta_max" {
				hasStorageInv = true
			}
		}
		if !hasStorageInv {
			synth := config.Invariant{ID: "storage-budget", Kind: "storage_delta", Severity: "block",
				MaxStorageDeltaBytes: r.StorageBudget.MaxStorageDeltaBytes,
				MaxDepositDeltaUgnot: r.StorageBudget.MaxDepositDeltaUgnot}
			if r.StorageBudget.ExpectedRefundUgnot != nil && *r.StorageBudget.ExpectedRefundUgnot > 0 {
				t := true
				synth.ExpectRefund = &t
			}
			decls = append(decls, synth)
		}
	}
	invRep, ierr := invariants.EvaluateAll(evalCtx, decls, before, after)
	if ierr != nil {
		if execErr == nil {
			execErr = ierr
		}
		invRep = invariants.EvaluationReport{Comparison: invariants.CompareStates(before, after)}
	}
	res.Invariants = invRep

	analysis, rep := buildAnalysisAndReport(cfg, toolVer, before, after, invRep, afterStatus, execErr, res.Interrupted, lastRPC)
	res.Analysis = analysis
	res.Report = rep
	if execErr != nil {
		res.Error = execErr.Error()
	}
	return finish()
}

func runGnokeyFlow(
	ctx context.Context,
	rec *stepRecorder,
	backend RuntimeBackend,
	gnokeyBin string,
	ws *Workspace,
	cfg config.Config,
	startNode func(pkgDirArg, txsFile, caller, workDir string) (NodeHandle, chain.ChainClient, *chain.Status, error),
	stopHandle func(h NodeHandle) error,
	before, after *invariants.PhaseState,
	afterStatus **chain.Status,
	lastRPC *string,
) error {
	r := cfg.Rehearsal
	gnokeyHome := filepath.Join(ws.RootDir, "gnokey-home")
	var caller string
	if err := rec.step("prepare_key", func() error {
		var perr error
		caller, perr = backend.PrepareKey(ctx, gnokeyHome)
		return perr
	}); err != nil {
		return err
	}
	// The gnokey backend deploys packages itself, so the node must start from
	// an EMPTY workspace; otherwise gnodev staging eager-loads the copied
	// packages from the gnowork tree and addpkg collides with them.
	emptyWS := filepath.Join(ws.RootDir, "empty-workspace")
	if err := os.MkdirAll(emptyWS, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(emptyWS, "gnowork.toml"), []byte("[gnowork]\n"), 0o644); err != nil {
		return err
	}
	var handle NodeHandle
	var client chain.ChainClient
	var status *chain.Status
	if err := rec.step("start_source_node", func() error {
		var serr error
		handle, client, status, serr = startNode("", "", caller, emptyWS)
		if serr != nil {
			return serr
		}
		*lastRPC = handle.RPCAddress()
		return nil
	}); err != nil {
		return err
	}
	defer func() { _ = rec.step("stop_node", func() error { return stopHandle(handle) }) }()

	if err := rec.step("deploy_source", func() error {
		return backend.DeployPackage(ctx, DeployOptions{GnokeyBin: gnokeyBin, HomeDir: gnokeyHome, RPCAddress: handle.RPCAddress(), PackagePath: r.Source.PackagePath, PackageDir: ws.SourceDir})
	}); err != nil {
		return err
	}
	for i, seed := range r.Source.SeedCalls {
		seed := seed
		if err := rec.step(fmt.Sprintf("seed_call_%d", i), func() error {
			return backend.CallFunc(ctx, CallOptions{GnokeyBin: gnokeyBin, HomeDir: gnokeyHome, RPCAddress: handle.RPCAddress(), PackagePath: r.Source.PackagePath, Func: seed.Func, Args: seed.Args, Send: seed.Send})
		}); err != nil {
			return err
		}
	}
	if len(r.Source.SeedCalls) == 0 {
		rec.skip("seed_calls", "no seed calls declared; realm init state is the baseline")
	}
	runtimeVer := ""
	if status != nil {
		runtimeVer = status.BuildVersion
	}
	if err := rec.step("capture_before", func() error {
		*before = capturePhase(ctx, client, r.Source.PackagePath, r.Source.QueryFunc, cfg, runtimeVer)
		return nil
	}); err != nil {
		return err
	}
	if err := rec.step("deploy_target", func() error {
		return backend.DeployPackage(ctx, DeployOptions{GnokeyBin: gnokeyBin, HomeDir: gnokeyHome, RPCAddress: handle.RPCAddress(), PackagePath: r.Target.PackagePath, PackageDir: ws.TargetDir})
	}); err != nil {
		return err
	}
	if err := rec.step("execute_migration", func() error {
		return backend.CallFunc(ctx, CallOptions{GnokeyBin: gnokeyBin, HomeDir: gnokeyHome, RPCAddress: handle.RPCAddress(), PackagePath: r.Target.PackagePath, Func: r.Migration.Entrypoint, Args: r.Migration.Args, Send: r.Migration.Send})
	}); err != nil {
		return err
	}
	if err := rec.step("capture_after", func() error {
		*after = capturePhase(ctx, client, r.Target.PackagePath, r.Target.QueryFunc, cfg, runtimeVer)
		if s, serr := client.Status(ctx); serr == nil {
			statusCopy := s
			*afterStatus = &statusCopy
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func runStagingFlow(
	ctx context.Context,
	rec *stepRecorder,
	backend RuntimeBackend,
	ws *Workspace,
	cfg config.Config,
	startNode func(pkgDirArg, txsFile, caller, workDir string) (NodeHandle, chain.ChainClient, *chain.Status, error),
	stopHandle func(h NodeHandle) error,
	before, after *invariants.PhaseState,
	afterStatus **chain.Status,
	lastRPC *string,
) error {
	r := cfg.Rehearsal
	caller, err := backend.PrepareKey(ctx, ws.HomeDir)
	if err != nil {
		return err
	}
	_ = rec.step("prepare_key", func() error { return nil })

	// Node A: source realm (+ seed genesis txs).
	var seedTxs string
	if len(r.Source.SeedCalls) > 0 {
		seedTxs = filepath.Join(ws.RootDir, "seed-txs.jsonl")
		calls := make([]GenesisCall, 0, len(r.Source.SeedCalls))
		for _, s := range r.Source.SeedCalls {
			calls = append(calls, GenesisCall{PackagePath: r.Source.PackagePath, Func: s.Func, Args: s.Args, Send: s.Send})
		}
		if err := rec.step("build_seed_txs", func() error {
			return BuildGenesisTxsFile(seedTxs, caller, StagingCallerPubKey, calls)
		}); err != nil {
			return err
		}
	}
	var handleA NodeHandle
	var clientA chain.ChainClient
	var statusA *chain.Status
	if err := rec.step("start_source_node", func() error {
		var serr error
		handleA, clientA, statusA, serr = startNode(ws.SourceDir, seedTxs, caller, ws.WorkDir)
		if serr != nil {
			return serr
		}
		*lastRPC = handleA.RPCAddress()
		return nil
	}); err != nil {
		return err
	}
	for i := range r.Source.SeedCalls {
		rec.events = append(rec.events, TimelineEvent{Step: fmt.Sprintf("seed_call_%d", i), Status: "ok", StartedAt: time.Now().UTC().Format(time.RFC3339Nano), Detail: "executed as genesis MsgCall in staging txs-file"})
	}
	runtimeVer := ""
	if statusA != nil {
		runtimeVer = statusA.BuildVersion
	}
	if err := rec.step("capture_before", func() error {
		*before = capturePhase(ctx, clientA, r.Source.PackagePath, r.Source.QueryFunc, cfg, runtimeVer)
		return nil
	}); err != nil {
		_ = stopHandle(handleA)
		return err
	}
	if err := rec.step("stop_source_node", func() error { return stopHandle(handleA) }); err != nil {
		return err
	}

	// Node B: target realm + migration genesis tx.
	migTxs := filepath.Join(ws.RootDir, "migration-txs.jsonl")
	targetPkgDir := ws.TargetWorkDir
	if err := rec.step("build_migration_txs", func() error {
		if r.UpgradeMode == "same_path_redeploy" {
			if oerr := ws.OverlayTargetOntoSource(); oerr != nil {
				return oerr
			}
			targetPkgDir = ws.SourceDir
		}
		return BuildGenesisTxsFile(migTxs, caller, StagingCallerPubKey, []GenesisCall{{
			PackagePath: r.Target.PackagePath,
			Func:        r.Migration.Entrypoint,
			Args:        r.Migration.Args,
			Send:        r.Migration.Send,
		}})
	}); err != nil {
		return err
	}
	var handleB NodeHandle
	var clientB chain.ChainClient
	if err := rec.step("start_target_and_migrate", func() error {
		var serr error
		handleB, clientB, _, serr = startNode(targetPkgDir, migTxs, caller, ws.WorkDir)
		if serr != nil {
			return serr
		}
		*lastRPC = handleB.RPCAddress()
		rec.events = append(rec.events, TimelineEvent{Step: "execute_migration", Status: "ok", StartedAt: time.Now().UTC().Format(time.RFC3339Nano), Detail: "executed as genesis MsgCall by local gnodev staging"})
		rec.events = append(rec.events, TimelineEvent{Step: "deploy_target", Status: "ok", StartedAt: time.Now().UTC().Format(time.RFC3339Nano), Detail: "target package eager-loaded by local gnodev staging"})
		return nil
	}); err != nil {
		return err
	}
	defer func() { _ = rec.step("stop_node", func() error { return stopHandle(handleB) }) }()
	if err := rec.step("capture_after", func() error {
		*after = capturePhase(ctx, clientB, r.Target.PackagePath, r.Target.QueryFunc, cfg, runtimeVer)
		if s, serr := clientB.Status(ctx); serr == nil {
			sc := s
			*afterStatus = &sc
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// capturePhase independently captures graph, semantic app state, and qstorage.
func capturePhase(ctx context.Context, client chain.ChainClient, pkgPath, queryFunc string, cfg config.Config, runtimeVer string) invariants.PhaseState {
	phase := invariants.PhaseState{}
	if client == nil {
		phase.App = &invariants.AppStateExport{PackagePath: pkgPath, QueryFunc: queryFunc, Error: "nil ChainClient", EvidenceClass: analyzer.EvidenceUnverified}
		return phase
	}
	phase.App = QueryAppState(ctx, client, pkgPath, queryFunc)

	obs := analyzer.ObserveStorage(ctx, client, pkgPath, 0, false, runtimeVer)
	if obs.ParseStatus == analyzer.StorageParsed {
		obs.EvidenceClass = analyzer.EvidenceLocalReplayVerified
	}
	phase.Storage = &obs

	if eng, err := snapshot.NewEngine(client); err == nil {
		snap, cerr := eng.Capture(ctx, snapshot.CaptureRequest{
			PackagePath: pkgPath,
			Height:      0,
			Prove:       false,
			Budget: snapshot.Budget{
				MaxNodes:    cfg.Snapshot.MaxNodes,
				MaxEdges:    cfg.Snapshot.MaxEdges,
				MaxDepth:    cfg.Snapshot.MaxDepth,
				MaxBytes:    cfg.Snapshot.MaxBytes,
				Timeout:     time.Duration(cfg.Snapshot.TimeoutSeconds) * time.Second,
				Concurrency: cfg.Snapshot.Concurrency,
			},
		})
		_ = cerr // partial/failed snapshot is preserved as evidence when present
		if snap.PackagePath != "" {
			phase.Graph = &snap
		}
	}
	return phase
}

func buildAnalysisAndReport(
	cfg config.Config, toolVer string,
	before, after invariants.PhaseState,
	invRep invariants.EvaluationReport,
	afterStatus *chain.Status,
	execErr error,
	interrupted bool,
	rpcAddr string,
) (analyzer.Result, report.Report) {
	r := cfg.Rehearsal
	targetPath := cfg.Realm.PackagePath
	mode := cfg.Realm.UpgradeMode
	if r != nil {
		targetPath = r.Target.PackagePath
		mode = r.UpgradeMode
	}
	analysisCfg := cfg
	analysisCfg.Realm.PackagePath = targetPath
	analysisCfg.Realm.UpgradeMode = mode
	analysisCfg.Network.RPC = "http://" + rpcAddr
	cfgHash, _ := analysisCfg.Hash()

	var snapUsed snapshot.Snapshot
	if after.Graph != nil {
		snapUsed = *after.Graph
	} else if before.Graph != nil {
		snapUsed = *before.Graph
	} else {
		snapUsed = snapshot.Snapshot{
			SchemaVersion: snapshot.SchemaVersion,
			PackagePath:   targetPath,
			Completeness:  snapshot.CompletenessFailed,
			PackageRoots:  []snapshot.PackageRoot{},
			Nodes:         []snapshot.ObjectNode{},
			Edges:         []snapshot.ObjectEdge{},
			Types:         []snapshot.TypeDefinition{},
			Omissions:     []snapshot.Omission{{Target: targetPath, Kind: "package", Reason: snapshot.OmissionQueryFailed, Detail: "no graph snapshot captured during rehearsal"}},
			Unresolved:    []string{},
		}
	}

	targetExists := true
	obs := analyzer.Observations{
		Status:           afterStatus,
		Storage:          after.Storage,
		TargetPathExists: &targetExists,
	}

	pre, perr := analyzer.Analyze(context.Background(), analyzer.AnalysisInput{
		Config: analysisCfg, ConfigHash: cfgHash, Snapshot: snapUsed, Observations: obs,
	})
	findings := []analyzer.Finding{}
	if perr == nil {
		findings = append(findings, pre.Findings...)
	}

	provenance := "rehearsal:" + rpcAddr + ":local-loopback"
	findings = append(findings, invariants.ToAnalyzerFindings(invRep, analyzer.EvidenceLocalReplayVerified, provenance)...)

	if execErr != nil {
		findings = append(findings, analyzer.Finding{
			RuleID: "REH-EXEC-001", RuleVersion: "1.0",
			Title:         "Rehearsal Execution Failure",
			Severity:      analyzer.SeverityCritical,
			Status:        analyzer.StatusFail,
			Explanation:   fmt.Sprintf("rehearsal execution failed before complete evidence capture: %v", execErr),
			EvidenceClass: analyzer.EvidenceUnverified,
			Source:        "internal/rehearsal",
			Provenance:    provenance,
			Observed:      execErr.Error(),
			Remediation:   "Fix the failing rehearsal step (see timeline) and re-run; never deploy on incomplete rehearsal evidence.",
		})
	} else if interrupted {
		findings = append(findings, analyzer.Finding{
			RuleID: "REH-EXEC-001", RuleVersion: "1.0",
			Title:         "Rehearsal Interrupted",
			Severity:      analyzer.SeverityError,
			Status:        analyzer.StatusUnverified,
			Explanation:   "rehearsal was interrupted/cancelled before completion; evidence is incomplete",
			EvidenceClass: analyzer.EvidenceUnverified,
			Source:        "internal/rehearsal",
			Provenance:    provenance,
		})
	}

	sort.Slice(findings, func(i, j int) bool { return findings[i].RuleID < findings[j].RuleID })
	policy := analyzer.EvaluatePolicy(analysisCfg, findings)

	// Guardrails: incomplete evidence can never yield ALLOW.
	if interrupted && (policy.Decision == analyzer.DecisionAllow || policy.Decision == analyzer.DecisionWarn) {
		policy.Decision = analyzer.DecisionIncomplete
		policy.Reasons = append(policy.Reasons, "REH-EXEC-001: interrupted rehearsal cannot produce ALLOW/WARN-as-pass; downgraded to INCOMPLETE")
	}
	if invRep.Unverified > 0 && policy.Decision == analyzer.DecisionAllow {
		policy.Decision = analyzer.DecisionIncomplete
		policy.Reasons = append(policy.Reasons, "INVARIANT-EVIDENCE: unverified invariant(s) present; ALLOW is forbidden")
	}

	classSet := map[chain.EvidenceClass]struct{}{analyzer.EvidenceLocalReplayVerified: {}}
	for _, c := range snapUsed.EvidenceClassifications {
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
	sort.Slice(classes, func(i, j int) bool { return classes[i] < classes[j] })

	result := analyzer.Result{
		Config: analysisCfg, ConfigHash: cfgHash, Snapshot: snapUsed,
		Observations: obs, Findings: findings, Policy: policy,
		EvidenceClassifications: classes,
	}
	rep, rerr := report.Build(result, report.BuildOptions{ToolVersion: toolVer})
	if rerr != nil {
		// Fallback minimal blocked report (Build requires package path + decision).
		return result, blockedReport(cfg, toolVer, rerr.Error())
	}
	return result, rep
}

func blockedReport(cfg config.Config, toolVer string, reason string) report.Report {
	analysisCfg := cfg
	if cfg.Rehearsal != nil {
		analysisCfg.Realm.PackagePath = cfg.Rehearsal.Target.PackagePath
		analysisCfg.Realm.UpgradeMode = cfg.Rehearsal.UpgradeMode
	}
	if analysisCfg.Realm.PackagePath == "" {
		analysisCfg.Realm.PackagePath = "gno.land/r/rootshift/unknown"
	}
	cfgHash, _ := analysisCfg.Hash()
	finding := analyzer.Finding{
		RuleID: "REH-EXEC-001", RuleVersion: "1.0", Title: "Rehearsal Execution Failure",
		Severity: analyzer.SeverityCritical, Status: analyzer.StatusFail,
		Explanation: reason, EvidenceClass: analyzer.EvidenceUnverified,
		Source: "internal/rehearsal", Provenance: "rehearsal:pre-execution",
	}
	policy := analyzer.EvaluatePolicy(analysisCfg, []analyzer.Finding{finding})
	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion, PackagePath: analysisCfg.Realm.PackagePath,
		Completeness: snapshot.CompletenessFailed,
		PackageRoots: []snapshot.PackageRoot{}, Nodes: []snapshot.ObjectNode{},
		Edges: []snapshot.ObjectEdge{}, Types: []snapshot.TypeDefinition{},
		Omissions:  []snapshot.Omission{{Target: analysisCfg.Realm.PackagePath, Kind: "package", Reason: snapshot.OmissionQueryFailed, Detail: reason}},
		Unresolved: []string{},
	}
	result := analyzer.Result{
		Config: analysisCfg, ConfigHash: cfgHash, Snapshot: snap,
		Findings: []analyzer.Finding{finding}, Policy: policy,
		EvidenceClassifications: []chain.EvidenceClass{analyzer.EvidenceUnverified, analyzer.EvidenceLocalReplayVerified},
	}
	rep, err := report.Build(result, report.BuildOptions{ToolVersion: toolVer})
	if err != nil {
		return report.Report{SchemaVersion: report.SchemaVersion, ToolVersion: toolVer,
			TargetPackage: analysisCfg.Realm.PackagePath, Policy: policy, Findings: []analyzer.Finding{finding}}
	}
	return rep
}

func stopAllHandles(handles []NodeHandle) error {
	var first error
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for _, h := range handles {
		if err := h.Stop(ctx); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func firstErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func binFromRuntime(r *config.RehearsalConfig, kind string) string {
	if r == nil || r.Runtime == nil {
		return ""
	}
	if kind == "gnodev" {
		return r.Runtime.GnodevBin
	}
	return r.Runtime.GnokeyBin
}

func runtimeGnoRoot(r *config.RehearsalConfig) string {
	if r == nil || r.Runtime == nil {
		return ""
	}
	return r.Runtime.GnoRoot
}

// WriteEvidenceBundle writes report.json/report.md/manifest.json plus
// before/after app-state JSON, invariants JSON, and timeline JSON into dir.
func WriteEvidenceBundle(dir string, res ExecutionResult) (report.Manifest, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return report.Manifest{}, err
	}
	reportJSON, err := res.Report.MarshalJSONIndented()
	if err != nil {
		return report.Manifest{}, err
	}
	md := []byte(report.RenderMarkdown(res.Report))

	inputs := []report.ManifestInput{
		{Name: "report.json", Data: reportJSON},
		{Name: "report.md", Data: md},
	}
	writeExtra := func(name string, v any) error {
		b, merr := json.MarshalIndent(v, "", "  ")
		if merr != nil {
			return merr
		}
		inputs = append(inputs, report.ManifestInput{Name: name, Data: b})
		return nil
	}
	if err := writeExtra("before.json", phaseEvidence(res.Before)); err != nil {
		return report.Manifest{}, err
	}
	if err := writeExtra("after.json", phaseEvidence(res.After)); err != nil {
		return report.Manifest{}, err
	}
	if err := writeExtra("invariants.json", res.Invariants); err != nil {
		return report.Manifest{}, err
	}
	if err := writeExtra("timeline.json", res.Timeline); err != nil {
		return report.Manifest{}, err
	}
	if res.Before.Graph != nil {
		if b, merr := res.Before.Graph.MarshalCanonicalJSON(); merr == nil {
			_ = b
		}
	}

	manifest, err := report.BuildManifest(res.Report, inputs)
	if err != nil {
		return report.Manifest{}, err
	}
	manifestJSON, err := manifest.MarshalJSONIndented()
	if err != nil {
		return report.Manifest{}, err
	}
	for _, in := range inputs {
		if werr := os.WriteFile(filepath.Join(dir, in.Name), in.Data, 0o644); werr != nil {
			return report.Manifest{}, fmt.Errorf("write %s: %w", in.Name, werr)
		}
	}
	if werr := os.WriteFile(filepath.Join(dir, "manifest.json"), manifestJSON, 0o644); werr != nil {
		return report.Manifest{}, werr
	}
	return manifest, nil
}

func phaseEvidence(p invariants.PhaseState) map[string]any {
	out := map[string]any{}
	if p.App != nil {
		out["app"] = map[string]any{
			"package_path": p.App.PackagePath, "query_func": p.App.QueryFunc,
			"height": p.App.Height, "evidence_class": string(p.App.EvidenceClass),
			"error": p.App.Error, "raw_json": string(p.App.RawJSON),
		}
	}
	if p.Storage != nil {
		out["storage"] = p.Storage
	}
	if p.Graph != nil {
		out["graph"] = map[string]any{
			"package_path": p.Graph.PackagePath, "completeness": string(p.Graph.Completeness),
			"nodes": len(p.Graph.Nodes), "edges": len(p.Graph.Edges),
			"omissions": len(p.Graph.Omissions), "canonical_hash": p.Graph.CanonicalHash,
			"query_failures": p.Graph.QueryFailures,
		}
	}
	return out
}
