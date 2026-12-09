package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

//go:embed rootshift.schema.json
var schemaJSON []byte

type jsonSchemaNode struct {
	Type                 any                       `json:"type"`
	Required             []string                  `json:"required"`
	Properties           map[string]jsonSchemaNode `json:"properties"`
	AdditionalProperties *bool                     `json:"additionalProperties"`
	Items                *jsonSchemaNode           `json:"items"`
	Enum                 []any                     `json:"enum"`
	Pattern              string                    `json:"pattern"`
	MinLength            *int                      `json:"minLength"`
	Minimum              *float64                  `json:"minimum"`
	Maximum              *float64                  `json:"maximum"`
}

func normalizeYAMLValue(v any) (any, error) {
	switch val := v.(type) {
	case nil, bool, string:
		return val, nil
	case int:
		return int64(val), nil
	case int64:
		return val, nil
	case uint64:
		if val > math.MaxInt64 {
			return nil, fmt.Errorf("integer %d overflows int64", val)
		}
		return int64(val), nil
	case float64:
		return val, nil
	case []any:
		out := make([]any, len(val))
		for i, elem := range val {
			n, err := normalizeYAMLValue(elem)
			if err != nil {
				return nil, err
			}
			out[i] = n
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, elem := range val {
			n, err := normalizeYAMLValue(elem)
			if err != nil {
				return nil, err
			}
			out[k] = n
		}
		return out, nil
	case map[any]any:
		out := make(map[string]any, len(val))
		for k, elem := range val {
			ks, ok := k.(string)
			if !ok {
				return nil, fmt.Errorf("non-string YAML map key %T", k)
			}
			n, err := normalizeYAMLValue(elem)
			if err != nil {
				return nil, err
			}
			out[ks] = n
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported YAML value type %T", v)
	}
}

func validateAgainstSchema(doc any) error {
	var root jsonSchemaNode
	if err := json.Unmarshal(schemaJSON, &root); err != nil {
		return fmt.Errorf("load embedded schema: %w", err)
	}
	var errs ValidationErrors
	validateNode(doc, root, "", &errs)
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func validateNode(val any, schema jsonSchemaNode, path string, errs *ValidationErrors) {
	if !matchesType(val, schema.Type) {
		*errs = append(*errs, ValidationError{
			Field:   path,
			Message: fmt.Sprintf("unexpected type %s", describeType(val)),
		})
		return
	}

	if len(schema.Enum) > 0 {
		matched := false
		for _, candidate := range schema.Enum {
			if fmt.Sprint(val) == fmt.Sprint(candidate) {
				matched = true
				break
			}
		}
		if !matched {
			*errs = append(*errs, ValidationError{
				Field:   path,
				Message: fmt.Sprintf("value %v is not in allowed enum %v", val, schema.Enum),
			})
		}
	}

	switch typed := val.(type) {
	case string:
		if schema.MinLength != nil && len(typed) < *schema.MinLength {
			*errs = append(*errs, ValidationError{
				Field:   path,
				Message: fmt.Sprintf("length %d < minimum %d", len(typed), *schema.MinLength),
			})
		}
		if schema.Pattern != "" {
			re := regexp.MustCompile(schema.Pattern)
			if !re.MatchString(typed) {
				*errs = append(*errs, ValidationError{
					Field:   path,
					Message: fmt.Sprintf("value %q does not match pattern %s", typed, schema.Pattern),
				})
			}
		}
	case int64:
		f := float64(typed)
		if schema.Minimum != nil && f < *schema.Minimum {
			*errs = append(*errs, ValidationError{
				Field:   path,
				Message: fmt.Sprintf("value %d < minimum %v", typed, *schema.Minimum),
			})
		}
		if schema.Maximum != nil && f > *schema.Maximum {
			*errs = append(*errs, ValidationError{
				Field:   path,
				Message: fmt.Sprintf("value %d > maximum %v", typed, *schema.Maximum),
			})
		}
	case map[string]any:
		for _, req := range schema.Required {
			if _, ok := typed[req]; !ok {
				*errs = append(*errs, ValidationError{
					Field:   joinPath(path, req),
					Message: "missing required field",
				})
			}
		}
		for k, v := range typed {
			childPath := joinPath(path, k)
			prop, ok := schema.Properties[k]
			if !ok {
				if schema.AdditionalProperties != nil && !*schema.AdditionalProperties {
					*errs = append(*errs, ValidationError{
						Field:   childPath,
						Message: "unknown field",
					})
				}
				continue
			}
			validateNode(v, prop, childPath, errs)
		}
	case []any:
		if schema.Items != nil {
			for i, elem := range typed {
				validateNode(elem, *schema.Items, fmt.Sprintf("%s[%d]", path, i), errs)
			}
		}
	}
}

func matchesType(val any, expected any) bool {
	if expected == nil {
		return true
	}
	var allowed []string
	switch t := expected.(type) {
	case string:
		allowed = []string{t}
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok {
				allowed = append(allowed, s)
			}
		}
	}
	actual := describeType(val)
	for _, a := range allowed {
		if a == actual {
			return true
		}
		if a == "number" && actual == "integer" {
			return true
		}
	}
	return false
}

func describeType(val any) string {
	switch val.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case int64:
		return "integer"
	case float64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return fmt.Sprintf("%T", val)
	}
}

func joinPath(base, field string) string {
	if base == "" {
		return field
	}
	return strings.TrimSuffix(base, ".") + "." + field
}
