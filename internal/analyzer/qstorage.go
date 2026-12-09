package analyzer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/samixrd/rootshifts/internal/chain"
)

// StorageParseStatus classifies the result of parsing a vm/qstorage response.
type StorageParseStatus string

const (
	StorageParsed      StorageParseStatus = "parsed"
	StorageParseError  StorageParseStatus = "parse_error"
	StorageQueryError  StorageParseStatus = "query_error"
	StorageEmpty       StorageParseStatus = "empty"
	StorageUnsupported StorageParseStatus = "unsupported"
)

// StorageMetrics holds the parsed baseline values from vm/qstorage.
type StorageMetrics struct {
	StorageBytes int64  `json:"storage_bytes"`
	DepositUgnot int64  `json:"deposit_ugnot"`
	DepositUnit  string `json:"deposit_unit"`
}

// StorageObservation records a read-only vm/qstorage baseline observation.
type StorageObservation struct {
	PackagePath       string              `json:"package_path"`
	RequestedHeight   int64               `json:"requested_height"`
	ResponseHeight    int64               `json:"response_height"`
	HasResponseHeight bool                `json:"has_response_height"`
	HeightBinding     chain.HeightBinding `json:"height_binding"`
	ProofAvailable    bool                `json:"proof_available"`
	EvidenceClass     chain.EvidenceClass `json:"evidence_class"`
	RuntimeVersion    string              `json:"runtime_version,omitempty"`
	ParseStatus       StorageParseStatus  `json:"parse_status"`
	Metrics           *StorageMetrics     `json:"metrics,omitempty"`
	RawText           string              `json:"raw_text,omitempty"`
	RawResponse       json.RawMessage     `json:"raw_response,omitempty"`
	Error             string              `json:"error,omitempty"`
}

// ParseQStoragePayload strictly parses a Gno v1.8.0-rc.1 vm/qstorage payload
// of the form "storage: <int64>, deposit: <int64>[ugnot]".
func ParseQStoragePayload(raw []byte) (StorageMetrics, error) {
	if len(raw) == 0 {
		return StorageMetrics{}, errors.New("empty qstorage payload")
	}
	if !utf8.Valid(raw) {
		return StorageMetrics{}, errors.New("qstorage payload is not valid UTF-8")
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return StorageMetrics{}, errors.New("blank qstorage payload")
	}

	parts := strings.Split(text, ",")
	if len(parts) != 2 {
		return StorageMetrics{}, fmt.Errorf("expected 2 comma-separated fields in qstorage payload, got %q", text)
	}

	var (
		hasStorage bool
		hasDeposit bool
		metrics    StorageMetrics
	)

	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), ":", 2)
		if len(kv) != 2 {
			return StorageMetrics{}, fmt.Errorf("malformed key:value pair %q in qstorage payload", part)
		}
		key := strings.TrimSpace(kv[0])
		valStr := strings.TrimSpace(kv[1])

		switch key {
		case "storage":
			if hasStorage {
				return StorageMetrics{}, errors.New("duplicate storage field in qstorage payload")
			}
			v, err := parseNonNegativeInt64(valStr)
			if err != nil {
				return StorageMetrics{}, fmt.Errorf("invalid storage value %q: %w", valStr, err)
			}
			metrics.StorageBytes = v
			hasStorage = true

		case "deposit":
			if hasDeposit {
				return StorageMetrics{}, errors.New("duplicate deposit field in qstorage payload")
			}
			unit := "ugnot_implicit"
			numPart := valStr
			if strings.HasSuffix(valStr, "ugnot") {
				unit = "ugnot"
				numPart = strings.TrimSpace(strings.TrimSuffix(valStr, "ugnot"))
			}
			v, err := parseNonNegativeInt64(numPart)
			if err != nil {
				return StorageMetrics{}, fmt.Errorf("invalid deposit value %q: %w", valStr, err)
			}
			metrics.DepositUgnot = v
			metrics.DepositUnit = unit
			hasDeposit = true

		default:
			return StorageMetrics{}, fmt.Errorf("unexpected qstorage field %q", key)
		}
	}

	if !hasStorage || !hasDeposit {
		return StorageMetrics{}, errors.New("qstorage payload missing required storage or deposit field")
	}
	return metrics, nil
}

func parseNonNegativeInt64(s string) (int64, error) {
	if s == "" {
		return 0, errors.New("empty integer")
	}
	if strings.HasPrefix(s, "-") {
		return 0, errors.New("negative integer not allowed")
	}
	u, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, err
	}
	if u > math.MaxInt64 {
		return 0, fmt.Errorf("integer %d overflows int64", u)
	}
	return int64(u), nil
}

// ObserveStorage queries vm/qstorage via the read-only ChainClient and records
// the raw response, height binding, proof availability, and parsed baseline.
func ObserveStorage(ctx context.Context, client chain.ChainClient, packagePath string, height int64, prove bool, runtimeVersion string) StorageObservation {
	obs := StorageObservation{
		PackagePath:     packagePath,
		RequestedHeight: height,
		RuntimeVersion:  runtimeVersion,
		EvidenceClass:   EvidenceUnverified,
	}
	if client == nil {
		obs.ParseStatus = StorageQueryError
		obs.Error = "nil ChainClient"
		return obs
	}

	resp, err := client.ABCIQuery(ctx, chain.ABCIRequest{
		Path:   "vm/qstorage",
		Data:   []byte(packagePath),
		Height: height,
		Prove:  prove,
	})
	obs.ResponseHeight = resp.ResponseHeight
	obs.HasResponseHeight = resp.HasResponseHeight
	obs.HeightBinding = resp.HeightBinding()
	obs.ProofAvailable = resp.HasProof()
	if len(resp.RawResponse) > 0 {
		obs.RawResponse = append(json.RawMessage(nil), resp.RawResponse...)
	}

	if err != nil {
		var appErr *chain.ApplicationError
		if errors.As(err, &appErr) && strings.Contains(strings.ToLower(err.Error()), "unknown query") {
			obs.ParseStatus = StorageUnsupported
		} else {
			obs.ParseStatus = StorageQueryError
		}
		obs.Error = err.Error()
		return obs
	}

	if len(resp.Data) == 0 {
		obs.ParseStatus = StorageEmpty
		obs.Error = "empty vm/qstorage response data"
		return obs
	}

	obs.RawText = string(resp.Data)
	metrics, err := ParseQStoragePayload(resp.Data)
	if err != nil {
		obs.ParseStatus = StorageParseError
		obs.Error = err.Error()
		return obs
	}

	obs.ParseStatus = StorageParsed
	obs.Metrics = &metrics
	obs.EvidenceClass = EvidenceRPCObserved
	return obs
}
