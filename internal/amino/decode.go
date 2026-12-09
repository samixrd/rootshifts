package amino

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// DecodePackageQuery strictly decodes a vm/qpkg_json payload using default options.
func DecodePackageQuery(data []byte) (*PackageResponse, error) {
	return DecodePackageQueryWithOptions(data, DecodeOptions{})
}

// DecodePackageQueryWithOptions decodes a vm/qpkg_json payload with the given options.
func DecodePackageQueryWithOptions(data []byte, opts DecodeOptions) (*PackageResponse, error) {
	root, raw, err := decodeRootObject(data)
	if err != nil {
		return nil, err
	}
	d := newDecoder(opts)

	namesRaw, err := reqArray(root, "names", "$.names")
	if err != nil {
		return nil, err
	}
	valuesRaw, err := reqArray(root, "values", "$.values")
	if err != nil {
		return nil, err
	}
	if len(namesRaw) != len(valuesRaw) {
		return nil, &DecodeError{
			Kind:    KindLengthMismatch,
			Path:    "$",
			Message: fmt.Sprintf("names length (%d) != values length (%d)", len(namesRaw), len(valuesRaw)),
		}
	}

	names := make([]string, len(namesRaw))
	for i, item := range namesRaw {
		s, ok := item.(string)
		if !ok || s == "" {
			return nil, &DecodeError{
				Kind:    KindInvalidField,
				Path:    fmt.Sprintf("$.names[%d]", i),
				Message: "package export name must be a non-empty string",
			}
		}
		names[i] = s
	}

	values := make([]TypedValue, len(valuesRaw))
	for i, item := range valuesRaw {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, &DecodeError{
				Kind:    KindInvalidField,
				Path:    fmt.Sprintf("$.values[%d]", i),
				Message: "package export value must be a JSON object",
			}
		}
		tv, err := d.decodeTypedValue(obj, fmt.Sprintf("$.values[%d]", i), 1)
		if err != nil {
			return nil, err
		}
		values[i] = tv
	}

	return &PackageResponse{
		Names:       names,
		Values:      values,
		RawJSON:     raw,
		Unsupported: d.unsupported,
	}, nil
}

// DecodeObjectQuery strictly decodes a vm/qobject_json payload using default options.
func DecodeObjectQuery(data []byte) (*ObjectResponse, error) {
	return DecodeObjectQueryWithOptions(data, DecodeOptions{})
}

// DecodeObjectQueryWithOptions decodes a vm/qobject_json payload with the given options.
func DecodeObjectQueryWithOptions(data []byte, opts DecodeOptions) (*ObjectResponse, error) {
	root, raw, err := decodeRootObject(data)
	if err != nil {
		return nil, err
	}
	d := newDecoder(opts)

	oidStr, err := reqString(root, "objectid", "$.objectid")
	if err != nil {
		return nil, err
	}
	oid, err := ParseObjectID(oidStr)
	if err != nil {
		if de, ok := err.(*DecodeError); ok {
			de.Path = "$.objectid"
		}
		return nil, err
	}

	valMap, err := reqObject(root, "value", "$.value")
	if err != nil {
		return nil, err
	}
	valNode, err := d.decodeValueNode(valMap, "$.value", 1)
	if err != nil {
		return nil, err
	}

	return &ObjectResponse{
		ObjectID:    oid,
		Value:       valNode,
		RawJSON:     raw,
		Unsupported: d.unsupported,
	}, nil
}

// DecodeTypeQuery strictly decodes a vm/qtype_json payload using default options.
func DecodeTypeQuery(data []byte) (*TypeResponse, error) {
	return DecodeTypeQueryWithOptions(data, DecodeOptions{})
}

// DecodeTypeQueryWithOptions decodes a vm/qtype_json payload with the given options.
func DecodeTypeQueryWithOptions(data []byte, opts DecodeOptions) (*TypeResponse, error) {
	root, raw, err := decodeRootObject(data)
	if err != nil {
		return nil, err
	}
	d := newDecoder(opts)

	typeID, err := reqString(root, "typeid", "$.typeid")
	if err != nil {
		return nil, err
	}
	typeMap, err := reqObject(root, "type", "$.type")
	if err != nil {
		return nil, err
	}
	typeNode, err := d.decodeTypeNode(typeMap, "$.type", 1)
	if err != nil {
		return nil, err
	}

	return &TypeResponse{
		TypeID:      typeID,
		Type:        typeNode,
		RawJSON:     raw,
		Unsupported: d.unsupported,
	}, nil
}

// DecodeTypedValue strictly decodes a standalone Amino TypedValue JSON object.
func DecodeTypedValue(data []byte) (TypedValue, error) {
	root, _, err := decodeRootObject(data)
	if err != nil {
		return TypedValue{}, err
	}
	d := newDecoder(DecodeOptions{})
	return d.decodeTypedValue(root, "$", 1)
}

type decoder struct {
	opts        DecodeOptions
	maxDepth    int
	unsupported []UnsupportedType
}

func newDecoder(opts DecodeOptions) *decoder {
	return &decoder{
		opts:     opts,
		maxDepth: opts.effectiveMaxDepth(),
	}
}

func (d *decoder) checkDepth(path string, depth int) error {
	if depth > d.maxDepth {
		return &DecodeError{
			Kind:    KindDepthExceeded,
			Path:    path,
			Message: fmt.Sprintf("depth %d exceeds max %d", depth, d.maxDepth),
			Err:     ErrDepthExceeded,
		}
	}
	return nil
}

func (d *decoder) decodeTypedValue(m map[string]any, path string, depth int) (TypedValue, error) {
	if err := d.checkDepth(path, depth); err != nil {
		return TypedValue{}, err
	}

	var tv TypedValue
	if raw, err := marshalDeterministic(m); err == nil {
		tv.RawJSON = raw
	}

	if tRaw, exists := m["T"]; exists && tRaw != nil {
		tMap, ok := tRaw.(map[string]any)
		if !ok {
			return TypedValue{}, &DecodeError{
				Kind:    KindInvalidField,
				Path:    path + ".T",
				Message: "TypedValue.T must be a JSON object",
			}
		}
		tn, err := d.decodeTypeNode(tMap, path+".T", depth+1)
		if err != nil {
			return TypedValue{}, err
		}
		tv.T = tn
	}

	if vRaw, exists := m["V"]; exists && vRaw != nil {
		vMap, ok := vRaw.(map[string]any)
		if !ok {
			return TypedValue{}, &DecodeError{
				Kind:    KindInvalidField,
				Path:    path + ".V",
				Message: "TypedValue.V must be a JSON object",
			}
		}
		vn, err := d.decodeValueNode(vMap, path+".V", depth+1)
		if err != nil {
			return TypedValue{}, err
		}
		tv.V = vn
	}

	if nRaw, exists := m["N"]; exists && nRaw != nil {
		nStr, ok := nRaw.(string)
		if !ok {
			return TypedValue{}, &DecodeError{
				Kind:    KindInvalidField,
				Path:    path + ".N",
				Message: "TypedValue.N must be a base64 string",
			}
		}
		decoded, err := base64.StdEncoding.DecodeString(nStr)
		if err != nil {
			return TypedValue{}, &DecodeError{
				Kind:    KindInvalidBase64,
				Path:    path + ".N",
				Message: fmt.Sprintf("invalid base64 in N: %v", err),
				Err:     err,
			}
		}
		tv.N = nStr
		tv.NBytes = decoded
	}

	if sRaw, exists := m["S"]; exists && sRaw != nil {
		sVal, ok := sRaw.(string)
		if !ok {
			return TypedValue{}, &DecodeError{
				Kind:    KindInvalidField,
				Path:    path + ".S",
				Message: "TypedValue.S must be a string",
			}
		}
		tv.S = &sVal
	}

	return tv, nil
}

func (d *decoder) decodeTypeNode(m map[string]any, path string, depth int) (*TypeNode, error) {
	if err := d.checkDepth(path, depth); err != nil {
		return nil, err
	}

	disc, ok := m["@type"].(string)
	if !ok || disc == "" {
		return nil, &DecodeError{
			Kind:    KindMissingType,
			Path:    path,
			Message: "TypeNode requires non-empty @type discriminator",
		}
	}

	node := &TypeNode{Kind: disc}
	if raw, err := marshalDeterministic(m); err == nil {
		node.RawJSON = raw
	}

	switch disc {
	case "/gno.PrimitiveType":
		val, err := reqString(m, "value", path+".value")
		if err != nil {
			return nil, err
		}
		node.PrimitiveValue = val

	case "/gno.RefType":
		id, err := reqString(m, "ID", path+".ID")
		if err != nil {
			return nil, err
		}
		node.ID = id

	case "/gno.DeclaredType":
		pkgPath, err := reqString(m, "PkgPath", path+".PkgPath")
		if err != nil {
			return nil, err
		}
		name, err := reqString(m, "Name", path+".Name")
		if err != nil {
			return nil, err
		}
		node.PkgPath = pkgPath
		node.Name = name
		sealed, err := optBool(m, "Sealed", path+".Sealed")
		if err != nil {
			return nil, err
		}
		node.Sealed = sealed
		baseMap, hasBase, err := optObject(m, "Base", path+".Base")
		if err != nil {
			return nil, err
		}
		if hasBase {
			baseNode, err := d.decodeTypeNode(baseMap, path+".Base", depth+1)
			if err != nil {
				return nil, err
			}
			node.Base = baseNode
		}

	case "/gno.StructType":
		pkgPath, err := optString(m, "PkgPath", path+".PkgPath")
		if err != nil {
			return nil, err
		}
		node.PkgPath = pkgPath
		fieldsRaw, err := reqArray(m, "Fields", path+".Fields")
		if err != nil {
			return nil, err
		}
		fields, err := d.decodeFieldTypes(fieldsRaw, path+".Fields", depth+1)
		if err != nil {
			return nil, err
		}
		node.Fields = fields

	case "/gno.PointerType":
		eltMap, hasElt, err := optObject(m, "Elt", path+".Elt")
		if err != nil {
			return nil, err
		}
		if hasElt {
			elt, err := d.decodeTypeNode(eltMap, path+".Elt", depth+1)
			if err != nil {
				return nil, err
			}
			node.Elt = elt
		}

	case "/gno.ArrayType":
		lenStr, err := optStringOrNumber(m, "Len", path+".Len")
		if err != nil {
			return nil, err
		}
		node.Len = lenStr
		vrd, err := optBool(m, "Vrd", path+".Vrd")
		if err != nil {
			return nil, err
		}
		node.Vrd = vrd
		eltMap, hasElt, err := optObject(m, "Elt", path+".Elt")
		if err != nil {
			return nil, err
		}
		if hasElt {
			elt, err := d.decodeTypeNode(eltMap, path+".Elt", depth+1)
			if err != nil {
				return nil, err
			}
			node.Elt = elt
		}

	case "/gno.SliceType":
		vrd, err := optBool(m, "Vrd", path+".Vrd")
		if err != nil {
			return nil, err
		}
		node.Vrd = vrd
		eltMap, hasElt, err := optObject(m, "Elt", path+".Elt")
		if err != nil {
			return nil, err
		}
		if hasElt {
			elt, err := d.decodeTypeNode(eltMap, path+".Elt", depth+1)
			if err != nil {
				return nil, err
			}
			node.Elt = elt
		}

	case "/gno.MapType":
		keyMap, hasKey, err := optObject(m, "Key", path+".Key")
		if err != nil {
			return nil, err
		}
		if hasKey {
			kt, err := d.decodeTypeNode(keyMap, path+".Key", depth+1)
			if err != nil {
				return nil, err
			}
			node.Key = kt
		}
		valMap, hasVal, err := optObject(m, "Value", path+".Value")
		if err != nil {
			return nil, err
		}
		if hasVal {
			vt, err := d.decodeTypeNode(valMap, path+".Value", depth+1)
			if err != nil {
				return nil, err
			}
			node.Value = vt
		}

	case "/gno.FuncType":
		paramsRaw, err := reqArray(m, "Params", path+".Params")
		if err != nil {
			return nil, err
		}
		params, err := d.decodeFieldTypes(paramsRaw, path+".Params", depth+1)
		if err != nil {
			return nil, err
		}
		resultsRaw, err := reqArray(m, "Results", path+".Results")
		if err != nil {
			return nil, err
		}
		results, err := d.decodeFieldTypes(resultsRaw, path+".Results", depth+1)
		if err != nil {
			return nil, err
		}
		node.Params = params
		node.Results = results

	case "/gno.InterfaceType":
		pkgPath, err := optString(m, "PkgPath", path+".PkgPath")
		if err != nil {
			return nil, err
		}
		node.PkgPath = pkgPath
		generic, err := optString(m, "Generic", path+".Generic")
		if err != nil {
			return nil, err
		}
		node.Generic = generic
		methodsRaw, hasMethods, err := optArray(m, "Methods", path+".Methods")
		if err != nil {
			return nil, err
		}
		if hasMethods {
			methods, err := d.decodeFieldTypes(methodsRaw, path+".Methods", depth+1)
			if err != nil {
				return nil, err
			}
			node.Methods = methods
		}

	case "/gno.TupleType":
		eltsRaw, hasElts, err := optArray(m, "Elts", path+".Elts")
		if err != nil {
			return nil, err
		}
		if hasElts {
			elts := make([]*TypeNode, len(eltsRaw))
			for i, item := range eltsRaw {
				em, ok := item.(map[string]any)
				if !ok {
					return nil, &DecodeError{
						Kind:    KindInvalidField,
						Path:    fmt.Sprintf("%s.Elts[%d]", path, i),
						Message: "TupleType element must be an object",
					}
				}
				en, err := d.decodeTypeNode(em, fmt.Sprintf("%s.Elts[%d]", path, i), depth+1)
				if err != nil {
					return nil, err
				}
				elts[i] = en
			}
			node.Elts = elts
		}

	case "/gno.ChanType":
		dir, err := optStringOrNumber(m, "Dir", path+".Dir")
		if err != nil {
			return nil, err
		}
		node.Dir = dir
		eltMap, hasElt, err := optObject(m, "Elt", path+".Elt")
		if err != nil {
			return nil, err
		}
		if hasElt {
			elt, err := d.decodeTypeNode(eltMap, path+".Elt", depth+1)
			if err != nil {
				return nil, err
			}
			node.Elt = elt
		}

	case "/gno.PackageType", "/gno.NativeType", "/gno.BlockType":
		// Recognized marker/metadata types with no required child fields.

	default:
		if !d.opts.PreserveUnknownTypes {
			return nil, &DecodeError{
				Kind:          KindUnknownType,
				Path:          path,
				Discriminator: disc,
				Message:       "unsupported Amino Type @type discriminator",
				Err:           ErrUnknownType,
			}
		}
		node.Unknown = true
		d.unsupported = append(d.unsupported, UnsupportedType{
			Path:          path,
			Discriminator: disc,
			RawJSON:       node.RawJSON,
		})
	}

	return node, nil
}

func (d *decoder) decodeFieldTypes(items []any, path string, depth int) ([]FieldType, error) {
	if err := d.checkDepth(path, depth); err != nil {
		return nil, err
	}
	out := make([]FieldType, len(items))
	for i, item := range items {
		fm, ok := item.(map[string]any)
		if !ok {
			return nil, &DecodeError{
				Kind:    KindInvalidField,
				Path:    fmt.Sprintf("%s[%d]", path, i),
				Message: "FieldType must be a JSON object",
			}
		}
		fPath := fmt.Sprintf("%s[%d]", path, i)
		name, err := optString(fm, "Name", fPath+".Name")
		if err != nil {
			return nil, err
		}
		embedded, err := optBool(fm, "Embedded", fPath+".Embedded")
		if err != nil {
			return nil, err
		}
		tag, err := optString(fm, "Tag", fPath+".Tag")
		if err != nil {
			return nil, err
		}
		pkgPath, err := optString(fm, "PkgPath", fPath+".PkgPath")
		if err != nil {
			return nil, err
		}
		var tn *TypeNode
		if tMap, hasT, err := optObject(fm, "Type", fPath+".Type"); err != nil {
			return nil, err
		} else if hasT {
			tn, err = d.decodeTypeNode(tMap, fPath+".Type", depth+1)
			if err != nil {
				return nil, err
			}
		}
		out[i] = FieldType{
			Name:     name,
			Type:     tn,
			Embedded: embedded,
			Tag:      tag,
			PkgPath:  pkgPath,
		}
	}
	return out, nil
}

func (d *decoder) decodeValueNode(m map[string]any, path string, depth int) (*ValueNode, error) {
	if err := d.checkDepth(path, depth); err != nil {
		return nil, err
	}

	disc, ok := m["@type"].(string)
	if !ok || disc == "" {
		return nil, &DecodeError{
			Kind:    KindMissingType,
			Path:    path,
			Message: "ValueNode requires non-empty @type discriminator",
		}
	}

	node := &ValueNode{Kind: disc}
	if raw, err := marshalDeterministic(m); err == nil {
		node.RawJSON = raw
	}

	switch disc {
	case "/gno.RefValue":
		oidStr, err := reqString(m, "ObjectID", path+".ObjectID")
		if err != nil {
			return nil, err
		}
		oid, err := ParseObjectID(oidStr)
		if err != nil {
			if de, ok := err.(*DecodeError); ok {
				de.Path = path + ".ObjectID"
			}
			return nil, err
		}
		node.ObjectID = &oid
		node.Hash, err = optString(m, "Hash", path+".Hash")
		if err != nil {
			return nil, err
		}
		node.PkgPath, err = optString(m, "PkgPath", path+".PkgPath")
		if err != nil {
			return nil, err
		}

	case "/gno.PointerValue":
		if tvMap, hasTV, err := optObject(m, "TV", path+".TV"); err != nil {
			return nil, err
		} else if hasTV {
			tv, err := d.decodeTypedValue(tvMap, path+".TV", depth+1)
			if err != nil {
				return nil, err
			}
			node.TV = &tv
		}
		if baseMap, hasBase, err := optObject(m, "Base", path+".Base"); err != nil {
			return nil, err
		} else if hasBase {
			base, err := d.decodeValueNode(baseMap, path+".Base", depth+1)
			if err != nil {
				return nil, err
			}
			node.Base = base
		}
		idx, err := optStringOrNumber(m, "Index", path+".Index")
		if err != nil {
			return nil, err
		}
		node.Index = idx

	case "/gno.HeapItemValue":
		infoMap, err := reqObject(m, "ObjectInfo", path+".ObjectInfo")
		if err != nil {
			return nil, err
		}
		info, err := decodeObjectInfo(infoMap, path+".ObjectInfo")
		if err != nil {
			return nil, err
		}
		node.ObjectInfo = &info
		valMap, err := reqObject(m, "Value", path+".Value")
		if err != nil {
			return nil, err
		}
		tv, err := d.decodeTypedValue(valMap, path+".Value", depth+1)
		if err != nil {
			return nil, err
		}
		node.Value = &tv

	case "/gno.StructValue":
		fieldsRaw, err := reqArray(m, "Fields", path+".Fields")
		if err != nil {
			return nil, err
		}
		fields, err := d.decodeTypedValueSlice(fieldsRaw, path+".Fields", depth+1)
		if err != nil {
			return nil, err
		}
		node.Fields = fields

	case "/gno.ArrayValue":
		if listRaw, hasList, err := optArray(m, "List", path+".List"); err != nil {
			return nil, err
		} else if hasList {
			list, err := d.decodeTypedValueSlice(listRaw, path+".List", depth+1)
			if err != nil {
				return nil, err
			}
			node.List = list
		}
		if dataStr, err := optString(m, "Data", path+".Data"); err != nil {
			return nil, err
		} else if dataStr != "" {
			decoded, err := base64.StdEncoding.DecodeString(dataStr)
			if err != nil {
				return nil, &DecodeError{
					Kind:    KindInvalidBase64,
					Path:    path + ".Data",
					Message: fmt.Sprintf("invalid base64 in ArrayValue.Data: %v", err),
					Err:     err,
				}
			}
			node.Data = dataStr
			node.DataBytes = decoded
		}

	case "/gno.SliceValue":
		if baseMap, hasBase, err := optObject(m, "Base", path+".Base"); err != nil {
			return nil, err
		} else if hasBase {
			base, err := d.decodeValueNode(baseMap, path+".Base", depth+1)
			if err != nil {
				return nil, err
			}
			node.Base = base
		}
		var err error
		if node.Offset, err = optStringOrNumber(m, "Offset", path+".Offset"); err != nil {
			return nil, err
		}
		if node.Length, err = optStringOrNumber(m, "Length", path+".Length"); err != nil {
			return nil, err
		}
		if node.Maxcap, err = optStringOrNumber(m, "Maxcap", path+".Maxcap"); err != nil {
			return nil, err
		}

	case "/gno.MapValue":
		if listRaw, hasList, err := optArray(m, "List", path+".List"); err != nil {
			return nil, err
		} else if hasList {
			items := make([]MapItem, len(listRaw))
			for i, entry := range listRaw {
				em, ok := entry.(map[string]any)
				if !ok {
					return nil, &DecodeError{
						Kind:    KindInvalidField,
						Path:    fmt.Sprintf("%s.List[%d]", path, i),
						Message: "MapValue item must be a JSON object",
					}
				}
				itemPath := fmt.Sprintf("%s.List[%d]", path, i)
				km, err := reqObject(em, "Key", itemPath+".Key")
				if err != nil {
					return nil, err
				}
				kTV, err := d.decodeTypedValue(km, itemPath+".Key", depth+1)
				if err != nil {
					return nil, err
				}
				vm, err := reqObject(em, "Value", itemPath+".Value")
				if err != nil {
					return nil, err
				}
				vTV, err := d.decodeTypedValue(vm, itemPath+".Value", depth+1)
				if err != nil {
					return nil, err
				}
				items[i] = MapItem{Key: kTV, Value: vTV}
			}
			node.MapList = items
		}

	case "/gno.StringValue":
		s, err := optString(m, "value", path+".value")
		if err != nil {
			return nil, err
		}
		node.StringVal = s

	case "/gno.BigintValue", "/gno.BigdecValue":
		v, err := optString(m, "V", path+".V")
		if err != nil {
			return nil, err
		}
		node.BigVal = v

	case "/gno.DataByteValue":
		if baseMap, hasBase, err := optObject(m, "Base", path+".Base"); err != nil {
			return nil, err
		} else if hasBase {
			base, err := d.decodeValueNode(baseMap, path+".Base", depth+1)
			if err != nil {
				return nil, err
			}
			node.Base = base
		}
		var err error
		if node.Index, err = optStringOrNumber(m, "Index", path+".Index"); err != nil {
			return nil, err
		}
		if elemMap, hasElem, err := optObject(m, "ElemType", path+".ElemType"); err != nil {
			return nil, err
		} else if hasElem {
			et, err := d.decodeTypeNode(elemMap, path+".ElemType", depth+1)
			if err != nil {
				return nil, err
			}
			node.ElemType = et
		}

	case "/gno.TypeValue":
		if tMap, hasT, err := optObject(m, "Type", path+".Type"); err != nil {
			return nil, err
		} else if hasT {
			tn, err := d.decodeTypeNode(tMap, path+".Type", depth+1)
			if err != nil {
				return nil, err
			}
			node.Type = tn
		}

	case "/gno.FuncValue":
		var err error
		if node.PkgPath, err = optString(m, "PkgPath", path+".PkgPath"); err != nil {
			return nil, err
		}
		if node.Name, err = optString(m, "Name", path+".Name"); err != nil {
			return nil, err
		}
		if node.FileName, err = optString(m, "FileName", path+".FileName"); err != nil {
			return nil, err
		}
		if tMap, hasT, err := optObject(m, "Type", path+".Type"); err != nil {
			return nil, err
		} else if hasT {
			tn, err := d.decodeTypeNode(tMap, path+".Type", depth+1)
			if err != nil {
				return nil, err
			}
			node.Type = tn
		}
		if srcMap, hasSrc, err := optObject(m, "Source", path+".Source"); err != nil {
			return nil, err
		} else if hasSrc {
			src, err := d.decodeValueNode(srcMap, path+".Source", depth+1)
			if err != nil {
				return nil, err
			}
			node.Source = src
		}
		if clsMap, hasCls, err := optObject(m, "Closure", path+".Closure"); err != nil {
			return nil, err
		} else if hasCls {
			cls, err := d.decodeValueNode(clsMap, path+".Closure", depth+1)
			if err != nil {
				return nil, err
			}
			node.Closure = cls
		}

	case "/gno.BoundMethodValue":
		if fnMap, hasFn, err := optObject(m, "Func", path+".Func"); err != nil {
			return nil, err
		} else if hasFn {
			fn, err := d.decodeValueNode(fnMap, path+".Func", depth+1)
			if err != nil {
				return nil, err
			}
			node.Func = fn
		}
		if recMap, hasRec, err := optObject(m, "Receiver", path+".Receiver"); err != nil {
			return nil, err
		} else if hasRec {
			rec, err := d.decodeTypedValue(recMap, path+".Receiver", depth+1)
			if err != nil {
				return nil, err
			}
			node.Receiver = &rec
		}

	case "/gno.PackageValue":
		var err error
		if node.PkgName, err = optString(m, "PkgName", path+".PkgName"); err != nil {
			return nil, err
		}
		if node.PkgPath, err = optString(m, "PkgPath", path+".PkgPath"); err != nil {
			return nil, err
		}
		if blkMap, hasBlk, err := optObject(m, "Block", path+".Block"); err != nil {
			return nil, err
		} else if hasBlk {
			blk, err := d.decodeValueNode(blkMap, path+".Block", depth+1)
			if err != nil {
				return nil, err
			}
			node.Block = blk
		}

	case "/gno.BlockValue":
		if srcMap, hasSrc, err := optObject(m, "Source", path+".Source"); err != nil {
			return nil, err
		} else if hasSrc {
			src, err := d.decodeValueNode(srcMap, path+".Source", depth+1)
			if err != nil {
				return nil, err
			}
			node.Source = src
		}
		if valsRaw, hasVals, err := optArray(m, "Values", path+".Values"); err != nil {
			return nil, err
		} else if hasVals {
			vals, err := d.decodeTypedValueSlice(valsRaw, path+".Values", depth+1)
			if err != nil {
				return nil, err
			}
			node.Values = vals
		}

	default:
		if !d.opts.PreserveUnknownTypes {
			return nil, &DecodeError{
				Kind:          KindUnknownType,
				Path:          path,
				Discriminator: disc,
				Message:       "unsupported Amino Value @type discriminator",
				Err:           ErrUnknownType,
			}
		}
		node.Unknown = true
		d.unsupported = append(d.unsupported, UnsupportedType{
			Path:          path,
			Discriminator: disc,
			RawJSON:       node.RawJSON,
		})
	}

	return node, nil
}

func (d *decoder) decodeTypedValueSlice(items []any, path string, depth int) ([]TypedValue, error) {
	if err := d.checkDepth(path, depth); err != nil {
		return nil, err
	}
	out := make([]TypedValue, len(items))
	for i, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, &DecodeError{
				Kind:    KindInvalidField,
				Path:    fmt.Sprintf("%s[%d]", path, i),
				Message: "TypedValue element must be a JSON object",
			}
		}
		tv, err := d.decodeTypedValue(m, fmt.Sprintf("%s[%d]", path, i), depth+1)
		if err != nil {
			return nil, err
		}
		out[i] = tv
	}
	return out, nil
}

func decodeObjectInfo(m map[string]any, path string) (ObjectInfo, error) {
	id, err := reqString(m, "ID", path+".ID")
	if err != nil {
		return ObjectInfo{}, err
	}
	hash, err := optString(m, "Hash", path+".Hash")
	if err != nil {
		return ObjectInfo{}, err
	}
	modTime, err := optStringOrNumber(m, "ModTime", path+".ModTime")
	if err != nil {
		return ObjectInfo{}, err
	}
	refCount, err := optStringOrNumber(m, "RefCount", path+".RefCount")
	if err != nil {
		return ObjectInfo{}, err
	}
	isEscaped, err := optBool(m, "IsEscaped", path+".IsEscaped")
	if err != nil {
		return ObjectInfo{}, err
	}
	lastSize, err := optStringOrNumber(m, "LastObjectSize", path+".LastObjectSize")
	if err != nil {
		return ObjectInfo{}, err
	}
	return ObjectInfo{
		ID:             id,
		Hash:           hash,
		ModTime:        modTime,
		RefCount:       refCount,
		IsEscaped:      isEscaped,
		LastObjectSize: lastSize,
	}, nil
}

func decodeRootObject(data []byte) (map[string]any, json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return nil, nil, &DecodeError{
			Kind:    KindMalformedJSON,
			Path:    "$",
			Message: err.Error(),
			Err:     err,
		}
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, nil, &DecodeError{
			Kind:    KindTrailingData,
			Path:    "$",
			Message: "unexpected trailing JSON data",
			Err:     ErrMalformedJSON,
		}
	}
	if raw == nil {
		return nil, nil, &DecodeError{
			Kind:    KindNullRoot,
			Path:    "$",
			Message: "Amino payload root must not be null",
			Err:     ErrMalformedJSON,
		}
	}
	root, ok := raw.(map[string]any)
	if !ok {
		return nil, nil, &DecodeError{
			Kind:    KindMalformedJSON,
			Path:    "$",
			Message: fmt.Sprintf("Amino payload root must be a JSON object, got %T", raw),
			Err:     ErrMalformedJSON,
		}
	}
	normRaw, err := marshalDeterministic(root)
	if err != nil {
		return nil, nil, err
	}
	return root, normRaw, nil
}

func marshalDeterministic(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func reqString(m map[string]any, key, path string) (string, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return "", &DecodeError{Kind: KindMissingField, Path: path, Message: "missing required string field"}
	}
	s, ok := raw.(string)
	if !ok || s == "" {
		return "", &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a non-empty string"}
	}
	return s, nil
}

func optString(m map[string]any, key, path string) (string, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return "", nil
	}
	s, ok := raw.(string)
	if !ok {
		return "", &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a string"}
	}
	return s, nil
}

func optStringOrNumber(m map[string]any, key, path string) (string, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return "", nil
	}
	switch v := raw.(type) {
	case string:
		return v, nil
	case json.Number:
		return v.String(), nil
	default:
		return "", &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a string or number"}
	}
}

func optBool(m map[string]any, key, path string) (bool, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return false, nil
	}
	b, ok := raw.(bool)
	if !ok {
		return false, &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a boolean"}
	}
	return b, nil
}

func reqObject(m map[string]any, key, path string) (map[string]any, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return nil, &DecodeError{Kind: KindMissingField, Path: path, Message: "missing required object field"}
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil, &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a JSON object"}
	}
	return obj, nil
}

func optObject(m map[string]any, key, path string) (map[string]any, bool, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return nil, false, nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil, false, &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a JSON object"}
	}
	return obj, true, nil
}

func reqArray(m map[string]any, key, path string) ([]any, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return nil, &DecodeError{Kind: KindMissingField, Path: path, Message: "missing required array field"}
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a JSON array"}
	}
	return arr, nil
}

func optArray(m map[string]any, key, path string) ([]any, bool, error) {
	raw, exists := m[key]
	if !exists || raw == nil {
		return nil, false, nil
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, false, &DecodeError{Kind: KindInvalidField, Path: path, Message: "field must be a JSON array"}
	}
	return arr, true, nil
}
