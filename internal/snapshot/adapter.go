package snapshot

import (
	"context"
	"encoding/json"
)

// StateAdapter defines the Stage 1 boundary for optional, developer-supplied
// application-level state export adapters (e.g. a realm exposing an explicit
// read-only snapshot function).
//
// Generic RPC inspection does not depend on StateAdapter, and Stage 1 does not
// execute arbitrary subprocesses or automatic VM-state restoration.
type StateAdapter interface {
	ID() string
	ExportState(ctx context.Context, packagePath string, height int64) (*AdapterExport, error)
}

// AdapterExport holds optional application-level state exported by a StateAdapter.
type AdapterExport struct {
	AdapterID   string          `json:"adapter_id"`
	PackagePath string          `json:"package_path"`
	Height      int64           `json:"height"`
	Payload     json.RawMessage `json:"payload"`
}
