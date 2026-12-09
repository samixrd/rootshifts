package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/config"
	"github.com/samixrd/rootshifts/internal/report"
)

// cmdCheck: deterministic Stage 2 preflight analysis + canonical report.
func cmdCheck(args []string, stdout, stderr io.Writer) int {
	cf := commonFlags{}
	fs := cf.newFlagSet("check", ".rootshift/check")
	if handled, code := parseOrHelp(fs, args, stdout, usageCheck); handled {
		return code
	}
	if err := cf.validateFormat(); err != nil {
		fmt.Fprintln(stderr, "rootshift check:", err)
		return exitError
	}
	cfg, err := loadCfg(cf.configPath)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift check:", err)
		return exitError
	}
	res, err := runAnalysis(cf, cfg, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift check:", err)
		return exitError
	}
	rep, err := report.Build(*res, report.BuildOptions{ToolVersion: toolVersion()})
	if err != nil {
		fmt.Fprintln(stderr, "rootshift check:", err)
		return exitError
	}
	if err := writeCheckBundle(cf.outputDir, *res, rep); err != nil {
		fmt.Fprintln(stderr, "rootshift check:", err)
		return exitError
	}
	printDecision(stdout, cf, "check", res.Policy.Decision, res.Policy.Reasons)
	printLine(stdout, cf, "report written to %s", cf.outputDir)
	return exitForDecision(res.Policy.Decision)
}

// runAnalysis collects a bounded snapshot and runs the Stage 2 analyzer
// (which itself collects status + qstorage observations). A snapshot root
// failure still yields a FAILED snapshot into the analyzer so the decision
// is BLOCK (not a transport exit-1), preserving evidence.
func runAnalysis(cf commonFlags, cfg config.Config, stderr io.Writer) (*analyzer.Result, error) {
	ctx, cancel := cf.ctx()
	defer cancel()
	client, err := newClient(cfg.Network.RPC)
	if err != nil {
		return nil, err
	}
	snap, cerr := captureSnapshot(ctx, client, cfg, cfg.Realm.PackagePath)
	if cerr != nil {
		fmt.Fprintf(stderr, "rootshift: snapshot capture incomplete: %v (continuing with FAILED/PARTIAL evidence)\n", cerr)
	}
	res, err := analyzer.Run(ctx, client, cfg, snap)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// writeCheckBundle writes report.json/report.md/manifest + snapshot/observations.
func writeCheckBundle(dir string, res analyzer.Result, rep report.Report) error {
	reportJSON, err := rep.MarshalJSONIndented()
	if err != nil {
		return err
	}
	snapBytes, _ := snapshotJSON(res.Snapshot)
	obsBytes, _ := json.MarshalIndent(res.Observations, "", "  ")
	storageBytes, _ := json.MarshalIndent(res.Observations.Storage, "", "  ")
	inputs := []report.ManifestInput{
		{Name: "report.json", Data: reportJSON},
		{Name: "report.md", Data: []byte(report.RenderMarkdown(rep))},
		{Name: "snapshot.json", Data: snapBytes},
		{Name: "observations.json", Data: obsBytes},
		{Name: "storage.json", Data: storageBytes},
	}
	manifest, err := report.BuildManifest(rep, inputs)
	if err != nil {
		return err
	}
	manifestJSON, err := manifest.MarshalJSONIndented()
	if err != nil {
		return err
	}
	files := map[string][]byte{"manifest.json": manifestJSON}
	for _, in := range inputs {
		files[in.Name] = in.Data
	}
	return writeBundle(dir, files)
}
