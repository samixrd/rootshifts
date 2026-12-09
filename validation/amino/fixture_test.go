package amino

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

const onyxEvidencePath = "../evidence/phase1-finalization/onyx-readonly-20261202T074936898Z.json"

var knownTypes = map[string]struct{}{
	"/gno.DeclaredType":  {},
	"/gno.FuncType":      {},
	"/gno.HeapItemValue": {},
	"/gno.PointerType":   {},
	"/gno.PointerValue":  {},
	"/gno.PrimitiveType": {},
	"/gno.RefType":       {},
	"/gno.RefValue":      {},
	"/gno.StructType":    {},
}

type capturedEvidence struct {
	Queries []struct {
		Name        string `json:"name"`
		DecodedData string `json:"decoded_data"`
		DecodeState string `json:"decode_status"`
	} `json:"queries"`
}

func TestCapturedOnyxPayloadsUseRecognizedAminoTypes(t *testing.T) {
	data, err := os.ReadFile(onyxEvidencePath)
	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("captured Onyx fixture absent (public export excludes validation/evidence): %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	var evidence capturedEvidence
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatalf("decode evidence index: %v", err)
	}

	payloads := make(map[string][]byte, len(evidence.Queries))
	for _, query := range evidence.Queries {
		if query.DecodeState == "json_decoded" && query.DecodedData != "" {
			payloads[query.Name] = []byte(query.DecodedData)
		}
	}
	for _, name := range []string{"qpkg", "qobject", "qtype", "qeval"} {
		if len(payloads[name]) == 0 {
			t.Fatalf("captured query %q has no decoded JSON fixture", name)
		}
	}

	packageCounts, err := inspectPayload(payloads["qpkg"])
	if err != nil {
		t.Fatalf("inspect qpkg fixture: %v", err)
	}
	if packageCounts["/gno.RefType"] == 0 || packageCounts["/gno.RefValue"] == 0 ||
		packageCounts["/gno.PrimitiveType"] == 0 || packageCounts["/gno.FuncType"] == 0 {
		t.Fatalf("qpkg fixture is missing observed types: %v", packageCounts)
	}
	var packagePayload struct {
		Names  []string          `json:"names"`
		Values []json.RawMessage `json:"values"`
	}
	if err := json.Unmarshal(payloads["qpkg"], &packagePayload); err != nil {
		t.Fatal(err)
	}
	if len(packagePayload.Names) == 0 || len(packagePayload.Names) != len(packagePayload.Values) {
		t.Fatalf("qpkg names/values lengths = %d/%d", len(packagePayload.Names), len(packagePayload.Values))
	}

	objectCounts, err := inspectPayload(payloads["qobject"])
	if err != nil {
		t.Fatalf("inspect qobject fixture: %v", err)
	}
	if objectCounts["/gno.HeapItemValue"] != 1 || objectCounts["/gno.RefType"] == 0 ||
		objectCounts["/gno.RefValue"] == 0 {
		t.Fatalf("qobject fixture is missing observed types: %v", objectCounts)
	}

	typeCounts, err := inspectPayload(payloads["qtype"])
	if err != nil {
		t.Fatalf("inspect qtype fixture: %v", err)
	}
	if typeCounts["/gno.DeclaredType"] == 0 || typeCounts["/gno.StructType"] == 0 ||
		typeCounts["/gno.PointerType"] == 0 || typeCounts["/gno.PrimitiveType"] == 0 {
		t.Fatalf("qtype fixture is missing observed type declarations: %v", typeCounts)
	}

	evalCounts, err := inspectPayload(payloads["qeval"])
	if err != nil {
		t.Fatalf("inspect qeval fixture: %v", err)
	}
	if evalCounts["/gno.PrimitiveType"] != 1 {
		t.Fatalf("qeval fixture primitive type count = %d, want 1", evalCounts["/gno.PrimitiveType"])
	}
}

func TestInspectPayloadRejectsMalformedAndUnknownAmino(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "malformed JSON", data: `{"results":`},
		{name: "null payload", data: `null`},
		{name: "trailing JSON", data: `{} {}`},
		{name: "unknown discriminator", data: `{"@type":"/gno.UnknownValue"}`},
		{name: "missing discriminator", data: `{"T":{"value":"16"},"V":{}}`},
		{name: "invalid numeric bytes", data: `{"N":"%%%not-base64%%%"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := inspectPayload([]byte(test.data)); err == nil {
				t.Fatal("invalid fixture was accepted")
			}
		})
	}
}

func inspectPayload(data []byte) (map[string]int, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var payload any
	if err := decoder.Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode JSON: %w", err)
	}
	switch payload.(type) {
	case map[string]any, []any:
	default:
		return nil, errors.New("Amino payload root must be an object or array")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("payload contains more than one JSON value")
		}
		return nil, fmt.Errorf("check trailing JSON: %w", err)
	}

	counts := make(map[string]int)
	if err := walkAmino(payload, counts); err != nil {
		return nil, err
	}
	return counts, nil
}

func walkAmino(value any, counts map[string]int) error {
	switch typed := value.(type) {
	case map[string]any:
		if discriminator, exists := typed["@type"]; exists {
			name, ok := discriminator.(string)
			if !ok || name == "" {
				return errors.New("Amino @type must be a non-empty string")
			}
			if _, known := knownTypes[name]; !known {
				return fmt.Errorf("unsupported Amino discriminator %q", name)
			}
			if err := validateTypedObject(name, typed); err != nil {
				return err
			}
			counts[name]++
		}
		if typeValue, exists := typed["T"]; exists {
			aminoType, ok := typeValue.(map[string]any)
			if !ok {
				return errors.New("Amino T field must be a typed object")
			}
			if _, exists := aminoType["@type"]; !exists {
				return errors.New("Amino T field has no @type discriminator")
			}
		}
		if number, exists := typed["N"]; exists {
			encoded, ok := number.(string)
			if !ok {
				return errors.New("Amino N field must be a base64 string")
			}
			if _, err := base64.StdEncoding.DecodeString(encoded); err != nil {
				return fmt.Errorf("decode Amino N field: %w", err)
			}
		}
		for _, child := range typed {
			if err := walkAmino(child, counts); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range typed {
			if err := walkAmino(child, counts); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateTypedObject(name string, value map[string]any) error {
	requiredString := func(field string) error {
		text, ok := value[field].(string)
		if !ok || text == "" {
			return fmt.Errorf("%s requires non-empty %s", name, field)
		}
		return nil
	}
	switch name {
	case "/gno.DeclaredType":
		if err := requiredString("Name"); err != nil {
			return err
		}
		if err := requiredString("PkgPath"); err != nil {
			return err
		}
	case "/gno.PrimitiveType":
		if err := requiredString("value"); err != nil {
			return err
		}
	case "/gno.RefType":
		return requiredString("ID")
	case "/gno.RefValue":
		return requiredString("ObjectID")
	case "/gno.StructType":
		if _, ok := value["Fields"].([]any); !ok {
			return errors.New("/gno.StructType requires Fields array")
		}
	case "/gno.FuncType":
		if _, ok := value["Params"].([]any); !ok {
			return errors.New("/gno.FuncType requires Params array")
		}
		if _, ok := value["Results"].([]any); !ok {
			return errors.New("/gno.FuncType requires Results array")
		}
	case "/gno.HeapItemValue":
		if _, ok := value["ObjectInfo"].(map[string]any); !ok {
			return errors.New("/gno.HeapItemValue requires ObjectInfo object")
		}
		if _, ok := value["Value"].(map[string]any); !ok {
			return errors.New("/gno.HeapItemValue requires Value object")
		}
	case "/gno.PointerType", "/gno.PointerValue":
	}
	return nil
}
