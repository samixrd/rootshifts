package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// cmdInspect: strictly read-only bounded snapshot + qstorage observation.
func cmdInspect(args []string, stdout, stderr io.Writer) int {
	cf := commonFlags{}
	fs := cf.newFlagSet("inspect", ".rootshift/inspect")
	if handled, code := parseOrHelp(fs, args, stdout, usageInspect); handled {
		return code
	}
	if err := cf.validateFormat(); err != nil {
		fmt.Fprintln(stderr, "rootshift inspect:", err)
		return exitError
	}
	cfg, err := loadCfg(cf.configPath)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift inspect:", err)
		return exitError
	}
	ctx, cancel := cf.ctx()
	defer cancel()

	client, err := newClient(cfg.Network.RPC)
	if err != nil {
		fmt.Fprintln(stderr, "rootshift inspect:", err)
		return exitError
	}
	status, serr := client.Status(ctx)
	if serr != nil {
		fmt.Fprintf(stderr, "rootshift inspect: node status failed: %v\n", serr)
		return exitError
	}

	snap, cerr := captureSnapshot(ctx, client, cfg, cfg.Realm.PackagePath)

	snapBytes, _ := snapshotJSON(snap)
	meta := map[string]any{
		"command":          "inspect",
		"package_path":     snap.PackagePath,
		"chain_id":         status.ChainID,
		"runtime_version":  snap.RuntimeVersion,
		"requested_height": snap.RequestedHeight,
		"response_height":  snap.RootResponseHeight,
		"height_binding":   string(snap.RootHeightBinding),
		"proof_available":  snap.RootProofAvailable,
		"completeness":     string(snap.Completeness),
		"nodes":            len(snap.Nodes),
		"edges":            len(snap.Edges),
		"omissions":        len(snap.Omissions),
		"evidence_classes": snap.EvidenceClassifications,
		"note":             "Read-only inspection. VM module queries on v1.8.0-rc.1 return no app-hash proofs; evidence is RPC_OBSERVED at best.",
		"captured_at_utc":  time.Now().UTC().Format(time.RFC3339Nano),
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	if werr := writeBundle(cf.outputDir, map[string][]byte{
		"snapshot.json": snapBytes,
		"metadata.json": metaBytes,
	}); werr != nil {
		fmt.Fprintln(stderr, "rootshift inspect:", werr)
		return exitError
	}
	printLine(stdout, cf, "inspect: %s completeness=%s nodes=%d edges=%d omissions=%d height_binding=%s proof=%v",
		snap.PackagePath, snap.Completeness, len(snap.Nodes), len(snap.Edges), len(snap.Omissions), snap.RootHeightBinding, snap.RootProofAvailable)
	printLine(stdout, cf, "evidence written to %s", cf.outputDir)
	if cerr != nil {
		fmt.Fprintf(stderr, "rootshift inspect: snapshot root query failed (FAILED snapshot preserved): %v\n", cerr)
		return exitError
	}
	return exitOK
}
