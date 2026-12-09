package invariants

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
)

// DecodeJSONStrict decodes JSON bytes preserving exact numbers via json.Number
// and rejecting trailing tokens.
func DecodeJSONStrict(data []byte) (any, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("empty JSON payload")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var val any
	if err := dec.Decode(&val); err != nil {
		return nil, fmt.Errorf("decode JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected trailing JSON data")
	}
	if val == nil {
		return nil, errors.New("JSON payload must not be null")
	}
	return val, nil
}

// Select resolves a deterministic JSON-path expression (e.g. "$.accounts[*].balance")
// against a decoded JSON value.
func Select(root any, path string) (any, error) {
	if root == nil {
		return nil, errors.New("cannot select from nil value")
	}
	p := strings.TrimSpace(path)
	if p == "" || p == "$" {
		return root, nil
	}
	if !strings.HasPrefix(p, "$.") && !strings.HasPrefix(p, "$[") {
		return nil, fmt.Errorf("selector %q must start with '$'", path)
	}
	tokens, err := tokenizePath(p[1:])
	if err != nil {
		return nil, err
	}
	return evalTokens(root, tokens)
}

type pathToken struct {
	field    string
	wildcard bool
	index    *int
}

func tokenizePath(rest string) ([]pathToken, error) {
	var tokens []pathToken
	i := 0
	for i < len(rest) {
		switch rest[i] {
		case '.':
			i++
			start := i
			for i < len(rest) && rest[i] != '.' && rest[i] != '[' {
				i++
			}
			if i == start {
				return nil, fmt.Errorf("empty field segment in path %q", rest)
			}
			tokens = append(tokens, pathToken{field: rest[start:i]})
		case '[':
			end := strings.IndexByte(rest[i:], ']')
			if end < 0 {
				return nil, fmt.Errorf("unclosed '[' in path %q", rest)
			}
			inside := rest[i+1 : i+end]
			if inside == "*" {
				tokens = append(tokens, pathToken{wildcard: true})
			} else {
				idx, err := strconv.Atoi(inside)
				if err != nil || idx < 0 {
					return nil, fmt.Errorf("invalid array index %q in path %q", inside, rest)
				}
				tokens = append(tokens, pathToken{index: &idx})
			}
			i += end + 1
		default:
			return nil, fmt.Errorf("unexpected character %q in path %q", rest[i], rest)
		}
	}
	return tokens, nil
}

func evalTokens(cur any, tokens []pathToken) (any, error) {
	if len(tokens) == 0 {
		return cur, nil
	}
	tok := tokens[0]
	rem := tokens[1:]

	if tok.wildcard {
		arr, ok := cur.([]any)
		if !ok {
			return nil, fmt.Errorf("wildcard [*] requires array, got %T", cur)
		}
		out := make([]any, len(arr))
		for i, item := range arr {
			v, err := evalTokens(item, rem)
			if err != nil {
				return nil, fmt.Errorf("element[%d]: %w", i, err)
			}
			out[i] = v
		}
		return out, nil
	}

	if tok.index != nil {
		arr, ok := cur.([]any)
		if !ok {
			return nil, fmt.Errorf("index [%d] requires array, got %T", *tok.index, cur)
		}
		if *tok.index >= len(arr) {
			return nil, fmt.Errorf("index [%d] out of range (len=%d)", *tok.index, len(arr))
		}
		return evalTokens(arr[*tok.index], rem)
	}

	obj, ok := cur.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("field %q requires object, got %T", tok.field, cur)
	}
	val, exists := obj[tok.field]
	if !exists {
		return nil, fmt.Errorf("missing field %q", tok.field)
	}
	return evalTokens(val, rem)
}

// ParseExactInt parses an exact base-10 integer into *big.Int, rejecting floats.
func ParseExactInt(v any) (*big.Int, error) {
	switch x := v.(type) {
	case json.Number:
		s := strings.TrimSpace(x.String())
		if strings.ContainsAny(s, ".eE") {
			return nil, fmt.Errorf("non-integer number %q not allowed", s)
		}
		bi, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return nil, fmt.Errorf("invalid integer %q", s)
		}
		return bi, nil
	case string:
		s := strings.TrimSpace(x)
		bi, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return nil, fmt.Errorf("invalid integer string %q", s)
		}
		return bi, nil
	case int:
		return big.NewInt(int64(x)), nil
	case int64:
		return big.NewInt(x), nil
	case uint64:
		return new(big.Int).SetUint64(x), nil
	default:
		return nil, fmt.Errorf("expected exact integer, got %T", v)
	}
}

// CanonicalEqual compares two JSON values deterministically without float coercion.
func CanonicalEqual(a, b any) bool {
	ba, errA := json.Marshal(a)
	bb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	return bytes.Equal(ba, bb)
}
