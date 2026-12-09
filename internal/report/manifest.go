package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ManifestInput describes a single named byte payload to include in a Manifest.
type ManifestInput struct {
	Name string
	Data []byte
}

// BuildManifest computes deterministic SHA-256 checksums for the given named
// artifact payloads. It rejects duplicate or blank names and does not include
// self-referential manifest hashes.
func BuildManifest(r Report, inputs []ManifestInput) (Manifest, error) {
	seen := make(map[string]struct{}, len(inputs))
	refs := make([]ArtifactRef, 0, len(inputs))

	for _, in := range inputs {
		name := strings.TrimSpace(in.Name)
		if name == "" {
			return Manifest{}, errors.New("manifest input name must not be blank")
		}
		if _, dup := seen[name]; dup {
			return Manifest{}, fmt.Errorf("duplicate manifest input %q", name)
		}
		seen[name] = struct{}{}

		sum := sha256.Sum256(in.Data)
		refs = append(refs, ArtifactRef{
			Name:   name,
			SHA256: "sha256:" + hex.EncodeToString(sum[:]),
			Bytes:  int64(len(in.Data)),
		})
	}

	sort.Slice(refs, func(i, j int) bool {
		return refs[i].Name < refs[j].Name
	})

	return Manifest{
		SchemaVersion: SchemaVersion,
		ToolVersion:   r.ToolVersion,
		ReportHash:    r.CanonicalHash,
		ConfigSHA256:  r.ConfigSHA256,
		SnapshotHash:  r.SnapshotHash,
		Artifacts:     refs,
	}, nil
}

// MarshalJSONIndented renders the Manifest as deterministic indented JSON.
func (m Manifest) MarshalJSONIndented() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

// WriteBundle writes report.json, report.md, and manifest.json (plus optional
// snapshot.json if provided) into dir, returning the resulting Manifest.
func WriteBundle(dir string, r Report, snapshotJSON []byte) (Manifest, error) {
	if err := Validate(r); err != nil {
		return Manifest{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Manifest{}, fmt.Errorf("create report directory %q: %w", dir, err)
	}

	reportJSON, err := r.MarshalJSONIndented()
	if err != nil {
		return Manifest{}, err
	}
	reportMD := []byte(RenderMarkdown(r))

	inputs := []ManifestInput{
		{Name: "report.json", Data: reportJSON},
		{Name: "report.md", Data: reportMD},
	}
	if len(snapshotJSON) > 0 {
		inputs = append(inputs, ManifestInput{Name: "snapshot.json", Data: snapshotJSON})
	}

	manifest, err := BuildManifest(r, inputs)
	if err != nil {
		return Manifest{}, err
	}
	manifestJSON, err := manifest.MarshalJSONIndented()
	if err != nil {
		return Manifest{}, err
	}

	for _, in := range inputs {
		if err := os.WriteFile(filepath.Join(dir, in.Name), in.Data, 0o644); err != nil {
			return Manifest{}, fmt.Errorf("write %s: %w", in.Name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), manifestJSON, 0o644); err != nil {
		return Manifest{}, fmt.Errorf("write manifest.json: %w", err)
	}

	return manifest, nil
}
