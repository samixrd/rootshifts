package amino

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func loadOnyxFixturePayloads(t *testing.T) map[string][]byte {
	t.Helper()
	path := filepath.Join("..", "..", "validation", "evidence", "phase1-finalization", "onyx-readonly-20261202T074936898Z.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("captured Onyx fixture absent (public export excludes validation/evidence): %v", err)
	}
	if err != nil {
		t.Fatalf("read Onyx fixture: %v", err)
	}
	var evidence struct {
		Queries []struct {
			Name        string `json:"name"`
			DecodedData string `json:"decoded_data"`
			DecodeState string `json:"decode_status"`
		} `json:"queries"`
	}
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatalf("unmarshal Onyx fixture: %v", err)
	}
	out := make(map[string][]byte)
	for _, q := range evidence.Queries {
		if q.DecodeState == "json_decoded" && q.DecodedData != "" {
			out[q.Name] = []byte(q.DecodedData)
		}
	}
	return out
}

func TestDecodeCapturedOnyxFixtures(t *testing.T) {
	payloads := loadOnyxFixturePayloads(t)

	pkg, err := DecodePackageQuery(payloads["qpkg"])
	if err != nil {
		t.Fatalf("DecodePackageQuery: %v", err)
	}
	if len(pkg.Names) == 0 || len(pkg.Names) != len(pkg.Values) {
		t.Fatalf("unexpected qpkg lengths: names=%d values=%d", len(pkg.Names), len(pkg.Values))
	}
	if pkg.Names[0] != "Token" {
		t.Fatalf("first export = %q, want Token", pkg.Names[0])
	}
	pkgRefs, pkgTypeRefs := ExtractPackageRefs(pkg)
	if len(pkgRefs) == 0 || len(pkgTypeRefs) == 0 {
		t.Fatalf("expected non-empty refs from qpkg: obj=%d type=%d", len(pkgRefs), len(pkgTypeRefs))
	}

	obj, err := DecodeObjectQuery(payloads["qobject"])
	if err != nil {
		t.Fatalf("DecodeObjectQuery: %v", err)
	}
	if obj.ObjectID.String() != "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:18" {
		t.Fatalf("objectid = %s", obj.ObjectID)
	}
	if obj.Value == nil || obj.Value.Kind != "/gno.HeapItemValue" {
		t.Fatalf("unexpected object root value: %+v", obj.Value)
	}
	objRefs, objTypeRefs := ExtractObjectRefs(obj)
	if len(objRefs) != 1 || objRefs[0].ObjectID.String() != "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:19" {
		t.Fatalf("unexpected objRefs: %+v", objRefs)
	}
	if len(objTypeRefs) != 1 || objTypeRefs[0].TypeID != "gno.land/p/nt/grc20/v0.Token" {
		t.Fatalf("unexpected objTypeRefs: %+v", objTypeRefs)
	}

	typ, err := DecodeTypeQuery(payloads["qtype"])
	if err != nil {
		t.Fatalf("DecodeTypeQuery: %v", err)
	}
	if typ.TypeID != "gno.land/p/nt/grc20/v0.Token" {
		t.Fatalf("typeid = %q", typ.TypeID)
	}
	if typ.Type == nil || typ.Type.Kind != "/gno.DeclaredType" || typ.Type.Base == nil || typ.Type.Base.Kind != "/gno.StructType" {
		t.Fatalf("unexpected decoded type: %+v", typ.Type)
	}
}

func TestDecodeCompositeValuesAndDeterminism(t *testing.T) {
	raw := []byte(`{
		"objectid": "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:1",
		"value": {
			"@type": "/gno.StructValue",
			"Fields": [
				{
					"T": {"@type": "/gno.PrimitiveType", "value": "16"},
					"V": {"@type": "/gno.StringValue", "value": "hello"}
				},
				{
					"T": {"@type": "/gno.SliceType", "Elt": {"@type": "/gno.PrimitiveType", "value": "1"}},
					"V": {
						"@type": "/gno.SliceValue",
						"Base": {"@type": "/gno.ArrayValue", "Data": "AQID"},
						"Offset": "0",
						"Length": "3",
						"Maxcap": "3"
					}
				},
				{
					"T": {"@type": "/gno.MapType"},
					"V": {
						"@type": "/gno.MapValue",
						"List": [
							{
								"Key": {"T": {"@type": "/gno.PrimitiveType", "value": "16"}, "V": {"@type": "/gno.StringValue", "value": "k"}},
								"Value": {"T": {"@type": "/gno.RefType", "ID": "gno.land/r/demo/app.Item"}, "V": {"@type": "/gno.RefValue", "ObjectID": "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:2"}}
							}
						]
					}
				}
			]
		}
	}`)

	obj1, err := DecodeObjectQuery(raw)
	if err != nil {
		t.Fatalf("DecodeObjectQuery 1: %v", err)
	}
	obj2, err := DecodeObjectQuery(raw)
	if err != nil {
		t.Fatalf("DecodeObjectQuery 2: %v", err)
	}
	if !bytes.Equal(obj1.RawJSON, obj2.RawJSON) {
		t.Fatal("RawJSON is not deterministic across runs")
	}
	objRefs, typeRefs := ExtractObjectRefs(obj1)
	if len(objRefs) != 1 || objRefs[0].ObjectID.String() != "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:2" {
		t.Fatalf("unexpected refs: %+v", objRefs)
	}
	if len(typeRefs) != 1 || typeRefs[0].TypeID != "gno.land/r/demo/app.Item" {
		t.Fatalf("unexpected typeRefs: %+v", typeRefs)
	}
}

func TestParseObjectID(t *testing.T) {
	valid, err := ParseObjectID("0A4270B76E39219AA1EDF989B9F5930B4DD5FE25:42")
	if err != nil {
		t.Fatalf("ParseObjectID valid: %v", err)
	}
	if valid.String() != "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:42" {
		t.Fatalf("canonical string = %q", valid.String())
	}

	invalid := []string{
		"",
		"0a4270b76e39219aa1edf989b9f5930b4dd5fe25",
		"short:1",
		"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz:1",
		"0a4270b76e39219aa1edf989b9f5930b4dd5fe25:-1",
		"0a4270b76e39219aa1edf989b9f5930b4dd5fe25:abc",
	}
	for _, s := range invalid {
		if _, err := ParseObjectID(s); !errors.Is(err, ErrInvalidObjectID) {
			t.Fatalf("ParseObjectID(%q) error = %v, want ErrInvalidObjectID", s, err)
		}
	}
}

func TestStrictRejectionsAndUnknownPreservation(t *testing.T) {
	tests := []struct {
		name string
		fn   func() error
		kind ErrorKind
	}{
		{
			name: "malformed JSON",
			fn:   func() error { _, err := DecodePackageQuery([]byte(`{"names":`)); return err },
			kind: KindMalformedJSON,
		},
		{
			name: "trailing JSON",
			fn:   func() error { _, err := DecodePackageQuery([]byte(`{"names":[],"values":[]} {}`)); return err },
			kind: KindTrailingData,
		},
		{
			name: "null root",
			fn:   func() error { _, err := DecodeObjectQuery([]byte(`null`)); return err },
			kind: KindNullRoot,
		},
		{
			name: "names/values length mismatch",
			fn:   func() error { _, err := DecodePackageQuery([]byte(`{"names":["a"],"values":[]}`)); return err },
			kind: KindLengthMismatch,
		},
		{
			name: "missing @type discriminator",
			fn:   func() error { _, err := DecodeTypedValue([]byte(`{"T":{"value":"16"}}`)); return err },
			kind: KindMissingType,
		},
		{
			name: "unknown @type discriminator",
			fn: func() error {
				_, err := DecodeTypedValue([]byte(`{"T":{"@type":"/gno.FutureType"}}`))
				return err
			},
			kind: KindUnknownType,
		},
		{
			name: "invalid base64 in N",
			fn: func() error {
				_, err := DecodeTypedValue([]byte(`{"T":{"@type":"/gno.PrimitiveType","value":"1024"},"N":"%%%"}`))
				return err
			},
			kind: KindInvalidBase64,
		},
		{
			name: "depth limit exceeded",
			fn: func() error {
				_, err := DecodeTypeQueryWithOptions(
					[]byte(`{"typeid":"x","type":{"@type":"/gno.PointerType","Elt":{"@type":"/gno.PointerType","Elt":{"@type":"/gno.PrimitiveType","value":"16"}}}}`),
					DecodeOptions{MaxDepth: 2},
				)
				return err
			},
			kind: KindDepthExceeded,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.fn()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			var decErr *DecodeError
			if !errors.As(err, &decErr) || decErr.Kind != tc.kind {
				t.Fatalf("got %v, want DecodeError kind %s", err, tc.kind)
			}
		})
	}

	t.Run("preserve unknown type when opted in", func(t *testing.T) {
		raw := []byte(`{"objectid":"0a4270b76e39219aa1edf989b9f5930b4dd5fe25:9","value":{"@type":"/gno.FutureValue","Foo":"bar"}}`)
		obj, err := DecodeObjectQueryWithOptions(raw, DecodeOptions{PreserveUnknownTypes: true})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(obj.Unsupported) != 1 || obj.Unsupported[0].Discriminator != "/gno.FutureValue" {
			t.Fatalf("expected 1 unsupported entry, got %+v", obj.Unsupported)
		}
		if !obj.Value.Unknown || len(obj.Value.RawJSON) == 0 {
			t.Fatalf("expected unknown node with preserved RawJSON, got %+v", obj.Value)
		}
	})
}
