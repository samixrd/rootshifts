package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// secretPatterns are substrings that must never appear in generated evidence.
// The scan is a defense-in-depth check: engines never intentionally emit
// secrets, and a hit aborts the bundle write instead of leaking material.
var secretPatterns = []string{
	`"mnemonic"`,
	"PRIVATE KEY-----",
	`"seed_phrase"`,
	`"private_key"`,
	`"priv_key"`,
}

func scanForSecrets(name string, data []byte) error {
	lower := bytes.ToLower(data)
	for _, p := range secretPatterns {
		if bytes.Contains(lower, []byte(strings.ToLower(p))) {
			return fmt.Errorf("refusing to write evidence bundle: secret-like pattern %q found in %s", p, name)
		}
	}
	return nil
}

// writeBundle writes named artifacts into dir (creating it), secret-scans
// every payload first, then writes SHA256SUMS.txt covering all artifacts
// (excluding itself, mirroring report.BuildManifest semantics).
func writeBundle(dir string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	names := make([]string, 0, len(files))
	for name, data := range files {
		if err := scanForSecrets(name, data); err != nil {
			return err
		}
		names = append(names, name)
	}
	sort.Strings(names)
	var sums strings.Builder
	for _, name := range names {
		data := files[name]
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
		sum := sha256.Sum256(data)
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS.txt"), []byte(sums.String()), 0o644); err != nil {
		return fmt.Errorf("write SHA256SUMS.txt: %w", err)
	}
	return nil
}

// readBundleFiles reads back a written bundle directory (used by tests/verify).
func readBundleFiles(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
		if rerr != nil {
			return nil, rerr
		}
		out[e.Name()] = b
	}
	return out, nil
}
