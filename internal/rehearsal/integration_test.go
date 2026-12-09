package rehearsal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/config"
)

// Pinned-Gno integration tests: skipped unless a local v1.8.0-rc.1 toolchain
// and source checkout are configured (offline unit tests never require them):
//
//	ROOTSHIFT_GNO_ROOT=/path/to/gno@v1.8.0-rc.1 GNODEV_BIN=... GNOKEY_BIN=... \
//	  go test -run Integration ./internal/rehearsal/ -timeout 15m
func gnoIntegrationEnv(t *testing.T) (gnoRoot, gnodev, gnokey string) {
	t.Helper()
	gnoRoot = firstNonEmpty(os.Getenv("ROOTSHIFT_GNO_ROOT"), os.Getenv("GNOROOT"), os.Getenv("GNO_ROOT"))
	gnodev = firstNonEmpty(os.Getenv("GNODEV_BIN"), "gnodev")
	gnokey = firstNonEmpty(os.Getenv("GNOKEY_BIN"), "gnokey")
	if gnoRoot == "" {
		t.Skip("ROOTSHIFT_GNO_ROOT/GNOROOT not set; skipping pinned-Gno integration test")
	}
	if _, err := exec.LookPath(absOrName(gnodev)); err != nil {
		if _, serr := os.Stat(gnodev); serr != nil {
			t.Skipf("gnodev binary %q not available; skipping integration test", gnodev)
		}
	}
	if _, err := os.Stat(filepath.Join(gnoRoot, "gnovm", "stdlibs")); err != nil {
		t.Skipf("GNO_ROOT %q is not a complete Gno source checkout: %v", gnoRoot, err)
	}
	return gnoRoot, gnodev, gnokey
}

func absOrName(p string) string { return p }

func loadVaultConfig(t *testing.T, mutate func(*config.Config)) config.Config {
	t.Helper()
	cfg, err := config.LoadFile(filepath.Join("..", "..", "examples", "rehearsal", "rootshift.yaml"))
	if err != nil {
		t.Fatalf("load example rehearsal config: %v", err)
	}
	if mutate != nil {
		mutate(&cfg)
	}
	// Tests run with cwd = package dir; resolve fixture dirs absolutely.
	// Paths starting with "../" are package-relative; plain repo-relative
	// paths (as in the shipped example) resolve against the repo root.
	absolutize := func(p string) string {
		if filepath.IsAbs(p) {
			return p
		}
		if len(p) >= 3 && p[:3] == "../" {
			if abs, err := filepath.Abs(p); err == nil {
				return abs
			}
			return p
		}
		repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			return p
		}
		return filepath.Join(repoRoot, p)
	}
	cfg.Rehearsal.Source.SourceDir = absolutize(cfg.Rehearsal.Source.SourceDir)
	cfg.Rehearsal.Target.SourceDir = absolutize(cfg.Rehearsal.Target.SourceDir)
	return cfg
}

func runIntegration(t *testing.T, cfg config.Config) ExecutionResult {
	t.Helper()
	gnoRoot, gnodev, gnokey := gnoIntegrationEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	res := Run(ctx, cfg, RunOptions{GnodevBin: gnodev, GnokeyBin: gnokey, GnoRoot: gnoRoot})
	t.Logf("decision=%s error=%q cleanup=%v invariants=%s storage=%+v", res.Report.Policy.Decision, res.Error, res.CleanupOK, invariantStatus(res), res.Invariants.Comparison.Storage)
	for _, ev := range res.Timeline {
		t.Logf("step %s %s (%dms) %s", ev.Step, ev.Status, ev.DurationMs, ev.Detail)
	}
	if res.Before.App != nil {
		t.Logf("before app err=%q parsed=%v", res.Before.App.Error, res.Before.App.Parsed != nil)
	}
	if res.After.App != nil {
		t.Logf("after app err=%q parsed=%v", res.After.App.Error, res.After.App.Parsed != nil)
	}
	if !res.CleanupOK {
		t.Fatalf("cleanup failed: %s (timeline=%+v)", res.CleanupError, res.Timeline)
	}
	return res
}

func invariantStatus(res ExecutionResult) string {
	s := ""
	for _, r := range res.Invariants.Results {
		s += r.ID + "=" + string(r.Status) + " "
	}
	return s
}

func invariantByID(res ExecutionResult, id string) string {
	for _, r := range res.Invariants.Results {
		if r.ID == id {
			return string(r.Status)
		}
	}
	return "MISSING"
}

func assertAllInvariantsPass(t *testing.T, res ExecutionResult) {
	t.Helper()
	if res.Error != "" {
		t.Fatalf("execution error: %s", res.Error)
	}
	for _, r := range res.Invariants.Results {
		if string(r.Status) != "PASS" {
			t.Errorf("invariant %s: got %s (%s)", r.ID, r.Status, r.Explanation)
		}
	}
}

func TestIntegrationStagingValidVaultMigration(t *testing.T) {
	cfg := loadVaultConfig(t, nil)
	res := runIntegration(t, cfg)
	assertAllInvariantsPass(t, res)
	if res.Report.Policy.Decision == analyzer.DecisionBlock {
		t.Fatalf("valid migration blocked: %+v", res.Report.Policy)
	}
	if !res.Invariants.Comparison.Storage.Available {
		t.Fatalf("storage delta unavailable: %+v", res.Invariants.Comparison.Storage)
	}
	t.Logf("storage source=%d target=%d delta=%d deposit delta=%d",
		*res.Invariants.Comparison.Storage.SourceBytes, *res.Invariants.Comparison.Storage.TargetBytes,
		*res.Invariants.Comparison.Storage.StorageDeltaBytes, *res.Invariants.Comparison.Storage.DepositDeltaUgnot)
}

func TestIntegrationGnokeyValidVaultMigration(t *testing.T) {
	cfg := loadVaultConfig(t, func(c *config.Config) {
		c.Rehearsal.Migration.Adapter = "gnokey"
	})
	res := runIntegration(t, cfg)
	assertAllInvariantsPass(t, res)
	if res.Report.Policy.Decision == analyzer.DecisionBlock {
		t.Fatalf("valid gnokey migration blocked: %+v", res.Report.Policy)
	}
}

func TestIntegrationDefectScenariosBlock(t *testing.T) {
	cases := []struct {
		name       string
		targetDir  string
		wantInv    string // invariant expected FAIL ("" = just expect BLOCK/error)
		wantStatus string
	}{
		{"lost-record", "../../testdata/rehearsal/defects/lost", "pending-count", "FAIL"},
		{"balance-corruption", "../../testdata/rehearsal/defects/corrupt", "balance-conservation", "FAIL"},
		{"reordered-queue", "../../testdata/rehearsal/defects/reorder", "pending-order-preserved", "FAIL"},
		{"duplicate-identity", "../../testdata/rehearsal/defects/duplicate", "participant-ids-unique", "FAIL"},
		{"storage-spike", "../../testdata/rehearsal/defects/bloat", "storage-within-budget", "FAIL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadVaultConfig(t, func(c *config.Config) {
				c.Rehearsal.Target.SourceDir = tc.targetDir
			})
			res := runIntegration(t, cfg)
			if got := invariantByID(res, tc.wantInv); got != tc.wantStatus {
				t.Fatalf("invariant %s: got %s want %s (all: %s)", tc.wantInv, got, tc.wantStatus, invariantStatus(res))
			}
			if res.Report.Policy.Decision != analyzer.DecisionBlock {
				t.Fatalf("defect %s decision: got %s want BLOCK", tc.name, res.Report.Policy.Decision)
			}
		})
	}
}

func TestIntegrationMigrationPanicFailsSafely(t *testing.T) {
	cfg := loadVaultConfig(t, func(c *config.Config) {
		c.Rehearsal.Target.SourceDir = "../../testdata/rehearsal/defects/panic"
	})
	res := runIntegration(t, cfg)
	// Acceptable outcomes: the local node rejected the panicking genesis tx
	// (execution error), or it started with the tx failed and the target
	// state is empty/default so invariants FAIL. Either way: never ALLOW,
	// cleanup verified by runIntegration.
	if res.Report.Policy.Decision == analyzer.DecisionAllow {
		t.Fatalf("panicking migration produced ALLOW (invariants=%s err=%q)", invariantStatus(res), res.Error)
	}
	t.Logf("panic outcome decision=%s err=%q invariants=%s", res.Report.Policy.Decision, res.Error, invariantStatus(res))
}

func TestIntegrationSamePathStaging(t *testing.T) {
	cfg := loadVaultConfig(t, func(c *config.Config) {
		c.Rehearsal.UpgradeMode = "same_path_redeploy"
		c.Rehearsal.Source.PackagePath = "gno.land/r/rootshift/vaultsame"
		c.Rehearsal.Source.SourceDir = "../../testdata/rehearsal/samepath-v1"
		c.Rehearsal.Source.SeedCalls = nil // v1 init seeds the full baseline
		c.Rehearsal.Target.PackagePath = "gno.land/r/rootshift/vaultsame"
		c.Rehearsal.Target.SourceDir = "../../testdata/rehearsal/samepath-v2"
		c.Realm.PackagePath = "gno.land/r/rootshift/vaultsame"
		c.Realm.UpgradeMode = "same_path_redeploy"
	})
	res := runIntegration(t, cfg)
	assertAllInvariantsPass(t, res)
	if res.Report.Policy.Decision == analyzer.DecisionBlock {
		t.Fatalf("valid same-path staging migration blocked: %+v", res.Report.Policy)
	}
}
