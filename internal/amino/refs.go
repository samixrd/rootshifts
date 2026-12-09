package amino

import "fmt"

// ObjectRef records a discovered persisted object reference and its AST path.
type ObjectRef struct {
	ObjectID ObjectID `json:"object_id"`
	Hash     string   `json:"hash,omitempty"`
	Path     string   `json:"path"`
}

// TypeRef records a discovered Gno type reference (from /gno.RefType) and its AST path.
type TypeRef struct {
	TypeID string `json:"type_id"`
	Path   string `json:"path"`
}

// ExtractPackageRefs returns all ObjectRefs and TypeRefs discovered in a PackageResponse
// in deterministic declaration order.
func ExtractPackageRefs(pkg *PackageResponse) ([]ObjectRef, []TypeRef) {
	if pkg == nil {
		return nil, nil
	}
	var objRefs []ObjectRef
	var typeRefs []TypeRef
	for i := range pkg.Values {
		label := fmt.Sprintf("$.values[%d]", i)
		if i < len(pkg.Names) {
			label = fmt.Sprintf("$.values[%s]", pkg.Names[i])
		}
		collectTypedValueRefs(&pkg.Values[i], label, &objRefs, &typeRefs)
	}
	return objRefs, typeRefs
}

// ExtractObjectRefs returns all ObjectRefs and TypeRefs discovered inside an ObjectResponse.
func ExtractObjectRefs(obj *ObjectResponse) ([]ObjectRef, []TypeRef) {
	if obj == nil || obj.Value == nil {
		return nil, nil
	}
	var objRefs []ObjectRef
	var typeRefs []TypeRef
	collectValueNodeRefs(obj.Value, "$.value", &objRefs, &typeRefs)
	return objRefs, typeRefs
}

// ExtractTypeRefs returns all TypeRefs discovered inside a TypeResponse.
func ExtractTypeRefs(tr *TypeResponse) []TypeRef {
	if tr == nil || tr.Type == nil {
		return nil
	}
	var typeRefs []TypeRef
	collectTypeNodeRefs(tr.Type, "$.type", &typeRefs)
	return typeRefs
}

func collectTypedValueRefs(tv *TypedValue, path string, objRefs *[]ObjectRef, typeRefs *[]TypeRef) {
	if tv == nil {
		return
	}
	if tv.T != nil {
		collectTypeNodeRefs(tv.T, path+".T", typeRefs)
	}
	if tv.V != nil {
		collectValueNodeRefs(tv.V, path+".V", objRefs, typeRefs)
	}
}

func collectTypeNodeRefs(tn *TypeNode, path string, typeRefs *[]TypeRef) {
	if tn == nil {
		return
	}
	if tn.Kind == "/gno.RefType" && tn.ID != "" {
		*typeRefs = append(*typeRefs, TypeRef{TypeID: tn.ID, Path: path})
	}
	if tn.Base != nil {
		collectTypeNodeRefs(tn.Base, path+".Base", typeRefs)
	}
	if tn.Elt != nil {
		collectTypeNodeRefs(tn.Elt, path+".Elt", typeRefs)
	}
	if tn.Key != nil {
		collectTypeNodeRefs(tn.Key, path+".Key", typeRefs)
	}
	if tn.Value != nil {
		collectTypeNodeRefs(tn.Value, path+".Value", typeRefs)
	}
	for i := range tn.Fields {
		if tn.Fields[i].Type != nil {
			collectTypeNodeRefs(tn.Fields[i].Type, fmt.Sprintf("%s.Fields[%d].Type", path, i), typeRefs)
		}
	}
	for i := range tn.Params {
		if tn.Params[i].Type != nil {
			collectTypeNodeRefs(tn.Params[i].Type, fmt.Sprintf("%s.Params[%d].Type", path, i), typeRefs)
		}
	}
	for i := range tn.Results {
		if tn.Results[i].Type != nil {
			collectTypeNodeRefs(tn.Results[i].Type, fmt.Sprintf("%s.Results[%d].Type", path, i), typeRefs)
		}
	}
	for i := range tn.Methods {
		if tn.Methods[i].Type != nil {
			collectTypeNodeRefs(tn.Methods[i].Type, fmt.Sprintf("%s.Methods[%d].Type", path, i), typeRefs)
		}
	}
	for i, elt := range tn.Elts {
		collectTypeNodeRefs(elt, fmt.Sprintf("%s.Elts[%d]", path, i), typeRefs)
	}
}

func collectValueNodeRefs(vn *ValueNode, path string, objRefs *[]ObjectRef, typeRefs *[]TypeRef) {
	if vn == nil {
		return
	}
	if vn.Kind == "/gno.RefValue" && vn.ObjectID != nil {
		*objRefs = append(*objRefs, ObjectRef{
			ObjectID: *vn.ObjectID,
			Hash:     vn.Hash,
			Path:     path,
		})
	}
	if vn.TV != nil {
		collectTypedValueRefs(vn.TV, path+".TV", objRefs, typeRefs)
	}
	if vn.Base != nil {
		collectValueNodeRefs(vn.Base, path+".Base", objRefs, typeRefs)
	}
	if vn.Value != nil {
		collectTypedValueRefs(vn.Value, path+".Value", objRefs, typeRefs)
	}
	if vn.ElemType != nil {
		collectTypeNodeRefs(vn.ElemType, path+".ElemType", typeRefs)
	}
	if vn.Type != nil {
		collectTypeNodeRefs(vn.Type, path+".Type", typeRefs)
	}
	if vn.Source != nil {
		collectValueNodeRefs(vn.Source, path+".Source", objRefs, typeRefs)
	}
	if vn.Closure != nil {
		collectValueNodeRefs(vn.Closure, path+".Closure", objRefs, typeRefs)
	}
	if vn.Func != nil {
		collectValueNodeRefs(vn.Func, path+".Func", objRefs, typeRefs)
	}
	if vn.Receiver != nil {
		collectTypedValueRefs(vn.Receiver, path+".Receiver", objRefs, typeRefs)
	}
	if vn.Block != nil {
		collectValueNodeRefs(vn.Block, path+".Block", objRefs, typeRefs)
	}
	for i := range vn.Fields {
		collectTypedValueRefs(&vn.Fields[i], fmt.Sprintf("%s.Fields[%d]", path, i), objRefs, typeRefs)
	}
	for i := range vn.List {
		collectTypedValueRefs(&vn.List[i], fmt.Sprintf("%s.List[%d]", path, i), objRefs, typeRefs)
	}
	for i := range vn.MapList {
		collectTypedValueRefs(&vn.MapList[i].Key, fmt.Sprintf("%s.MapList[%d].Key", path, i), objRefs, typeRefs)
		collectTypedValueRefs(&vn.MapList[i].Value, fmt.Sprintf("%s.MapList[%d].Value", path, i), objRefs, typeRefs)
	}
	for i := range vn.Values {
		collectTypedValueRefs(&vn.Values[i], fmt.Sprintf("%s.Values[%d]", path, i), objRefs, typeRefs)
	}
}
