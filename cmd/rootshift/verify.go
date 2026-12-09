package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/report"
)

// cmdVerify: post-deployment READ-ONLY verification. It collects current
// supported observations, runs the Stage 2 analyzer, and (when --expected
// points at a prior gate/check report.json) compares package, runtime,
// decision and snapshot-hash expectations. It never claims app-hash proof:
// VM module RPC evidence is RPC_OBSERVED at best.
func cmdVerify(args []string, stdout, stderr io.Writer) int {
	cf := commonFlags{}
	fs := cf.newFlagSet("verify", ".rootshift/verify")
	expectedPath := fs.String("expected", "", "prior report.json to compare against (optional)")
	if handled, code := parseOrHelp(fs, args, stdout, usageVerify); handled {
		return code
	}
	if err := cf.validateFormat(); err != nil {
		fmt.Fprintln(stderr, "rootshift verify:", err)
		return exitError
	}
	cfg, err := loadCfg(cf.configPath)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift verify:", err)
		return exitError
	}
	ctx, cancel := cf.ctx()
	defer cancel()

	client, err := newClient(cfg.Network.RPC)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift verify:", err)
		return exitError
	}
	status, serr := client.Status(ctx)
	if serr != nil {
		fmt.Fprintf(stderr, "rootshift verify: transport/status unavailable: %v\n", serr)
		return exitError
	}
	_ = status

	res, aerr := runAnalysis(cf, cfg, stderr)
	if aerr != nil {
		fmt.Fprintln(stderr, "rootshift verify:", aerr)
		return exitError
	}
	rep, berr := report.Build(*res, report.BuildOptions{ToolVersion: toolVersion()})
	if berr != nil {
		fmt.Fprintln(stderr, "rootshift verify:", berr)
		return exitError
	}

	decision := res.Policy.Decision
	var mismatches, notes []string
	if *expectedPath != "" {
		exp, eerr := readExpectedReport(*expectedPath)
		if eerr != nil {
			fmt.Fprintln(stderr, "rootshift verify:", eerr)
			return exitError
		}
		mismatches, notes = compareExpected(exp, rep)
		if len(mismatches) > 0 && decision != analyzer.DecisionBlock {
			decision = analyzer.DecisionBlock
		}
	}

	snapBytes, _ := snapshotJSON(res.Snapshot)
	verifyDoc := map[string]any{
		"command":           "verify",
		"read_only":         true,
		"package_path":      cfg.Realm.PackagePath,
		"chain_id":          res.Snapshot.ChainID,
		"runtime_version":   res.Snapshot.RuntimeVersion,
		"requested_height":  res.Snapshot.RequestedHeight,
		"response_height":   res.Snapshot.RootResponseHeight,
		"height_binding":    string(res.Snapshot.RootHeightBinding),
		"proof_available":   res.Snapshot.RootProofAvailable,
		"snapshot_hash":     res.Snapshot.CanonicalHash,
		"completeness":      string(res.Snapshot.Completeness),
		"analyzer_decision": string(res.Policy.Decision),
		"decision":          string(decision),
		"expected_report":   *expectedPath,
		"mismatches":        mismatches,
		"notes":             notes,
		"evidence_note":     "VM module RPC observations only (RPC_OBSERVED); no app-hash proof is claimed.",
		"verified_at_utc":   time.Now().UTC().Format(time.RFC3339Nano),
	}
	verifyBytes, _ := json.MarshalIndent(verifyDoc, "", "  ")
	storageBytes, _ := json.MarshalIndent(res.Observations.Storage, "", "  ")
	reportJSON, _ := rep.MarshalJSONIndented()
	inputs := []report.ManifestInput{
		{Name: "verify.json", Data: verifyBytes},
		{Name: "report.json", Data: reportJSON},
		{Name: "report.md", Data: []byte(report.RenderMarkdown(rep))},
		{Name: "snapshot.json", Data: snapBytes},
		{Name: "storage.json", Data: storageBytes},
	}
	manifest, merr := report.BuildManifest(rep, inputs)
	if merr != nil {
		fmt.Fprintln(stderr, "rootshift verify:", merr)
		return exitError
	}
	manifestJSON, _ := manifest.MarshalJSONIndented()
	files := map[string][]byte{"manifest.json": manifestJSON}
	for _, in := range inputs {
		files[in.Name] = in.Data
	}
	if werr := writeBundle(cf.outputDir, files); werr != nil {
		fmt.Fprintln(stderr, "rootshift verify:", werr)
		return exitError
	}

	reasons := append([]string{}, res.Policy.Reasons...)
	for _, m := range mismatches {
		reasons = append(reasons, "expected-report mismatch: "+m)
	}
	for _, n := range notes {
		reasons = append(reasons, "note: "+n)
	}
	printDecision(stdout, cf, "verify", decision, reasons)
	printLine(stdout, cf, "verification evidence written to %s (read-only)", cf.outputDir)
	return exitForDecision(decision)
}

type expectedReport struct {
	TargetPackage  string `json:"target_package"`
	RuntimeVersion string `json:"runtime_version"`
	SnapshotHash   string `json:"snapshot_hash"`
	Policy         struct {
		Decision string `json:"decision"`
	} `json:"policy"`
	Observations struct {
		Storage *struct {
			Metrics *struct {
				StorageBytes int64  `json:"storage_bytes"`
				DepositUgnot int64  `json:"deposit_ugnot"`
				DepositUnit  string `json:"deposit_unit"`
			} `json:"metrics"`
		} `json:"storage"`
	} `json:"observations"`
}

func readExpectedReport(path string) (expectedReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return expectedReport{}, fmt.Errorf("read expected report %q: %w", path, err)
	}
	var exp expectedReport
	if err := json.Unmarshal(data, &exp); err != nil {
		return expectedReport{}, fmt.Errorf("decode expected report %q: %w", path, err)
	}
	return exp, nil
}

// compareExpected separates blocking drift (package/runtime/storage changed,
// or the expected gate itself BLOCKed) from non-blocking notes. A snapshot-hash
// difference alone is NOT blocking: the canonical snapshot hash binds volatile
// fields such as observed block height, so identical semantic state captured
// at different heights hashes differently (found in pilot dogfooding).
func compareExpected(exp expectedReport, rep report.Report) (blocking []string, notes []string) {
	if exp.TargetPackage != "" && exp.TargetPackage != rep.TargetPackage {
		blocking = append(blocking, fmt.Sprintf("target_package expected %q got %q", exp.TargetPackage, rep.TargetPackage))
	}
	if exp.RuntimeVersion != "" && rep.RuntimeVersion != "" && exp.RuntimeVersion != rep.RuntimeVersion {
		blocking = append(blocking, fmt.Sprintf("runtime_version expected %q got %q", exp.RuntimeVersion, rep.RuntimeVersion))
	}
	if exp.Observations.Storage != nil && exp.Observations.Storage.Metrics != nil &&
		rep.Observations.Storage != nil && rep.Observations.Storage.Metrics != nil {
		em := exp.Observations.Storage.Metrics
		cm := rep.Observations.Storage.Metrics
		if em.StorageBytes != cm.StorageBytes || em.DepositUgnot != cm.DepositUgnot {
			blocking = append(blocking, fmt.Sprintf("storage/deposit drift since expected report (expected storage=%d deposit=%d, current storage=%d deposit=%d) — deployed state differs from the gated artifact",
				em.StorageBytes, em.DepositUgnot, cm.StorageBytes, cm.DepositUgnot))
		}
	}
	if exp.SnapshotHash != "" && rep.SnapshotHash != "" && exp.SnapshotHash != rep.SnapshotHash {
		notes = append(notes, fmt.Sprintf("snapshot_hash differs from expected report (%s vs %s); this also binds volatile height fields, so it is treated as a note unless storage/package/runtime also drifted", exp.SnapshotHash, rep.SnapshotHash))
	}
	if exp.Policy.Decision == "BLOCK" {
		blocking = append(blocking, "expected report decision was BLOCK; refusing to verify a blocked gate as deployed-good")
	}
	if strings.TrimSpace(exp.Policy.Decision) == "" {
		blocking = append(blocking, "expected report carries no policy decision")
	}
	return blocking, notes
}
