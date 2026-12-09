package rehearsal

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// Workspace manages an isolated temporary directory for a single rehearsal run.
type Workspace struct {
	RootDir          string
	HomeDir          string
	WorkDir          string
	SourceDir        string
	TargetDir        string
	TargetWorkDir    string // target package placed at its package path inside the gnowork tree
	SourcePackageDir string // alias used by staging backend (source at package path in gnowork)
}

// AllocateLoopbackPort allocates an unused TCP port bound strictly to 127.0.0.1.
func AllocateLoopbackPort(host string) (string, error) {
	h := strings.TrimSpace(host)
	if h == "" || h == "localhost" {
		h = "127.0.0.1"
	}
	if h != "127.0.0.1" {
		return "", fmt.Errorf("refusing non-loopback rehearsal RPC host %q", host)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("allocate loopback port: %w", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr, nil
}

// ProvisionWorkspace creates an isolated temporary workspace with a fresh
// throwaway home directory and gnowork.toml tree.
func ProvisionWorkspace(sourcePkgPath, sourceSrcDir, targetPkgPath, targetSrcDir string) (*Workspace, error) {
	root, err := os.MkdirTemp("", "rootshift-rehearsal-*")
	if err != nil {
		return nil, fmt.Errorf("create temp rehearsal dir: %w", err)
	}
	ws := &Workspace{
		RootDir:          root,
		HomeDir:          filepath.Join(root, "home"),
		WorkDir:          filepath.Join(root, "gnowork"),
		SourceDir:        filepath.Join(root, "gnowork", filepath.FromSlash(sourcePkgPath)),
		TargetDir:        filepath.Join(root, "target_pkg"),
		TargetWorkDir:    filepath.Join(root, "gnowork", filepath.FromSlash(targetPkgPath)),
		SourcePackageDir: filepath.Join(root, "gnowork", filepath.FromSlash(sourcePkgPath)),
	}
	for _, dir := range []string{ws.HomeDir, ws.WorkDir, ws.SourceDir, ws.TargetDir, ws.TargetWorkDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			_ = os.RemoveAll(root)
			return nil, fmt.Errorf("create workspace subdir %q: %w", dir, err)
		}
	}

	if err := os.WriteFile(filepath.Join(ws.WorkDir, "gnowork.toml"), []byte("[gnowork]\n"), 0o644); err != nil {
		_ = os.RemoveAll(root)
		return nil, fmt.Errorf("write gnowork.toml: %w", err)
	}
	if err := copyPackageFiles(sourceSrcDir, ws.SourceDir); err != nil {
		_ = os.RemoveAll(root)
		return nil, fmt.Errorf("copy source package %q: %w", sourceSrcDir, err)
	}
	if targetSrcDir != "" {
		if err := copyPackageFiles(targetSrcDir, ws.TargetDir); err != nil {
			_ = os.RemoveAll(root)
			return nil, fmt.Errorf("copy target package %q: %w", targetSrcDir, err)
		}
		// Also place the target at its package path in the gnowork tree so the
		// staging backend can eager-load it (same_path_redeploy overwrites the
		// source path placement; new_path_migrate sits alongside it).
		if ws.TargetWorkDir != ws.SourceDir {
			if err := copyPackageFiles(targetSrcDir, ws.TargetWorkDir); err != nil {
				_ = os.RemoveAll(root)
				return nil, fmt.Errorf("copy target package into gnowork %q: %w", targetSrcDir, err)
			}
		}
		// same_path_redeploy: TargetWorkDir == SourceDir. The overlay is
		// deliberately deferred until after source capture (OverlayTargetOntoSource)
		// so the source node still sees v1 code during baseline capture.
	}
	return ws, nil
}

// DirSizeBytes returns the total size of regular files under dir.
func DirSizeBytes(dir string) (int64, error) {
	var total int64
	err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			info, ierr := d.Info()
			if ierr != nil {
				return ierr
			}
			total += info.Size()
		}
		return nil
	})
	return total, err
}

// OverlayTargetOntoSource replaces the source package files in the gnowork tree
// with the target package files. Used by the staging backend for
// same_path_redeploy after baseline capture.
func (w *Workspace) OverlayTargetOntoSource() error {
	entries, err := os.ReadDir(w.SourceDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".gno") || name == "gnomod.toml" {
			if err := os.Remove(filepath.Join(w.SourceDir, name)); err != nil {
				return err
			}
		}
	}
	return copyPackageFiles(w.TargetDir, w.SourceDir)
}

// Cleanup removes only the isolated temporary workspace directory created by ProvisionWorkspace.
func (w *Workspace) Cleanup() error {
	if w == nil || w.RootDir == "" {
		return nil
	}
	base := filepath.Base(w.RootDir)
	if !strings.HasPrefix(base, "rootshift-rehearsal-") {
		return fmt.Errorf("refusing to remove unexpected directory %q", w.RootDir)
	}
	return os.RemoveAll(w.RootDir)
}

func copyPackageFiles(srcDir, dstDir string) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	copied := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".gno") && name != "gnomod.toml" {
			continue
		}
		if err := copyFile(filepath.Join(srcDir, name), filepath.Join(dstDir, name)); err != nil {
			return err
		}
		copied++
	}
	if copied == 0 {
		return errors.New("no .gno or gnomod.toml files found")
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
