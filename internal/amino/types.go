package amino

import "encoding/json"

const (
	// DefaultMaxDepth is the default maximum JSON/AST recursion depth.
	DefaultMaxDepth = 64
)

// DecodeOptions configures Amino decoding behavior.
type DecodeOptions struct {
	// MaxDepth bounds recursion depth. Defaults to DefaultMaxDepth when <= 0.
	MaxDepth int
	// PreserveUnknownTypes, when true, records unknown @type discriminators
	// in Unsupported and preserves their raw JSON rather than failing the
	// entire payload decode. Malformed JSON, missing required fields, and
	// invalid base64 still fail.
	PreserveUnknownTypes bool
}

func (o DecodeOptions) effectiveMaxDepth() int {
	if o.MaxDepth <= 0 {
		return DefaultMaxDepth
	}
	return o.MaxDepth
}

// UnsupportedType records an encountered unknown @type discriminator without
// silently omitting it.
type UnsupportedType struct {
	Path          string          `json:"path"`
	Discriminator string          `json:"discriminator"`
	RawJSON       json.RawMessage `json:"raw_json"`
}

// PackageResponse represents a decoded vm/qpkg_json response.
type PackageResponse struct {
	Names       []string          `json:"names"`
	Values      []TypedValue      `json:"values"`
	RawJSON     json.RawMessage   `json:"raw_json,omitempty"`
	Unsupported []UnsupportedType `json:"unsupported,omitempty"`
}

// ObjectResponse represents a decoded vm/qobject_json response.
type ObjectResponse struct {
	ObjectID    ObjectID          `json:"objectid"`
	Value       *ValueNode        `json:"value"`
	RawJSON     json.RawMessage   `json:"raw_json,omitempty"`
	Unsupported []UnsupportedType `json:"unsupported,omitempty"`
}

// TypeResponse represents a decoded vm/qtype_json response.
type TypeResponse struct {
	TypeID      string            `json:"typeid"`
	Type        *TypeNode         `json:"type"`
	RawJSON     json.RawMessage   `json:"raw_json,omitempty"`
	Unsupported []UnsupportedType `json:"unsupported,omitempty"`
}

// TypedValue represents a Gno Amino TypedValue (T + V/N/S).
type TypedValue struct {
	T       *TypeNode       `json:"T,omitempty"`
	V       *ValueNode      `json:"V,omitempty"`
	N       string          `json:"N,omitempty"`
	NBytes  []byte          `json:"-"`
	S       *string         `json:"S,omitempty"`
	RawJSON json.RawMessage `json:"raw_json,omitempty"`
}

// ObjectInfo represents Gno ObjectInfo metadata inside HeapItemValue.
type ObjectInfo struct {
	ID             string `json:"ID"`
	Hash           string `json:"Hash,omitempty"`
	ModTime        string `json:"ModTime,omitempty"`
	RefCount       string `json:"RefCount,omitempty"`
	IsEscaped      bool   `json:"IsEscaped,omitempty"`
	LastObjectSize string `json:"LastObjectSize,omitempty"`
}

// FieldType represents a Gno struct field or function parameter/result.
type FieldType struct {
	Name     string    `json:"Name"`
	Type     *TypeNode `json:"Type,omitempty"`
	Embedded bool      `json:"Embedded,omitempty"`
	Tag      string    `json:"Tag,omitempty"`
	PkgPath  string    `json:"PkgPath,omitempty"`
}

// MapItem represents a key/value entry inside MapValue.List.
type MapItem struct {
	Key   TypedValue `json:"Key"`
	Value TypedValue `json:"Value"`
}

// TypeNode represents a decoded Gno Amino Type discriminated by @type.
type TypeNode struct {
	Kind           string          `json:"@type"`
	PrimitiveValue string          `json:"value,omitempty"`
	ID             string          `json:"ID,omitempty"`
	PkgPath        string          `json:"PkgPath,omitempty"`
	Name           string          `json:"Name,omitempty"`
	Base           *TypeNode       `json:"Base,omitempty"`
	Elt            *TypeNode       `json:"Elt,omitempty"`
	Key            *TypeNode       `json:"Key,omitempty"`
	Value          *TypeNode       `json:"Value,omitempty"`
	Len            string          `json:"Len,omitempty"`
	Vrd            bool            `json:"Vrd,omitempty"`
	Fields         []FieldType     `json:"Fields,omitempty"`
	Params         []FieldType     `json:"Params,omitempty"`
	Results        []FieldType     `json:"Results,omitempty"`
	Methods        []FieldType     `json:"Methods,omitempty"`
	Elts           []*TypeNode     `json:"Elts,omitempty"`
	Dir            string          `json:"Dir,omitempty"`
	Generic        string          `json:"Generic,omitempty"`
	Sealed         bool            `json:"Sealed,omitempty"`
	Unknown        bool            `json:"unknown,omitempty"`
	RawJSON        json.RawMessage `json:"raw_json,omitempty"`
}

// ValueNode represents a decoded Gno Amino Value discriminated by @type.
type ValueNode struct {
	Kind       string          `json:"@type"`
	ObjectID   *ObjectID       `json:"object_id,omitempty"`
	Hash       string          `json:"Hash,omitempty"`
	PkgPath    string          `json:"PkgPath,omitempty"`
	PkgName    string          `json:"PkgName,omitempty"`
	Name       string          `json:"Name,omitempty"`
	FileName   string          `json:"FileName,omitempty"`
	TV         *TypedValue     `json:"TV,omitempty"`
	Base       *ValueNode      `json:"Base,omitempty"`
	Index      string          `json:"Index,omitempty"`
	Offset     string          `json:"Offset,omitempty"`
	Length     string          `json:"Length,omitempty"`
	Maxcap     string          `json:"Maxcap,omitempty"`
	ObjectInfo *ObjectInfo     `json:"ObjectInfo,omitempty"`
	Value      *TypedValue     `json:"Value,omitempty"`
	Fields     []TypedValue    `json:"Fields,omitempty"`
	List       []TypedValue    `json:"List,omitempty"`
	MapList    []MapItem       `json:"MapList,omitempty"`
	Data       string          `json:"Data,omitempty"`
	DataBytes  []byte          `json:"-"`
	StringVal  string          `json:"string_val,omitempty"`
	BigVal     string          `json:"big_val,omitempty"`
	ElemType   *TypeNode       `json:"ElemType,omitempty"`
	Type       *TypeNode       `json:"Type,omitempty"`
	Source     *ValueNode      `json:"Source,omitempty"`
	Closure    *ValueNode      `json:"Closure,omitempty"`
	Func       *ValueNode      `json:"Func,omitempty"`
	Receiver   *TypedValue     `json:"Receiver,omitempty"`
	Block      *ValueNode      `json:"Block,omitempty"`
	Values     []TypedValue    `json:"Values,omitempty"`
	Unknown    bool            `json:"unknown,omitempty"`
	RawJSON    json.RawMessage `json:"raw_json,omitempty"`
}
