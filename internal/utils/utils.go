package utils

import (
	"fmt"
	"reflect"
)

func WrapError(err error, er error) error {
	if err != nil && er != nil {
		err = fmt.Errorf("%w: %w", err, er)
	} else if er != nil {
		err = er
	}
	return err

}

func Sign(n int) int {
	if n > 0 {
		return 1
	} else if n < 0 {
		return -1
	}
	return 0
}

// Int extracts an int parameter with default fallback
// Returns error if key exists but is wrong type
func Int(params map[string]any, key string, def int) (int, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	switch x := v.(type) {
	case int:
		return x, nil
	case float64:
		return int(x), nil
	default:
		return 0, fmt.Errorf("param %q: expected int, got %T", key, v)
	}
}

// Int extracts an int parameter with default fallback
// Returns error if key exists but is wrong type
func UInt64(params map[string]any, key string, def uint64) (uint64, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	switch x := v.(type) {
	case int:
		return uint64(x), nil
	case uint64:
		return x, nil
	case float64:
		return uint64(x), nil
	default:
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Uint64 {
			return rv.Uint(), nil
		}
		return 0, fmt.Errorf("param %q: expected uint, got %T", key, v)
	}
}

// Float64 extracts a float64 parameter with default fallback.
// Returns error if key exists but is wrong type.
func Float64(params map[string]any, key string, def float64) (float64, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	switch x := v.(type) {
	case float64:
		return x, nil
	case int:
		return float64(x), nil
	default:
		return 0, fmt.Errorf("param %q: expected float64, got %T", key, v)
	}
}

// Bool extracts a bool parameter with default fallback
// Returns error if key exists but is wrong type
func Bool(params map[string]any, key string, def bool) (bool, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("param %q: expected bool, got %T", key, v)
	}
	return b, nil
}

// String extracts a string parameter with default fallback
// Returns error if key exists but is wrong type
func String(params map[string]any, key string, def string) (string, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.String {
			return rv.String(), nil
		}
		return "", fmt.Errorf("param %q: expected string, got %T", key, v)
	}
	return s, nil
}

// String extracts a string parameter with default fallback
// Returns error if key exists but is wrong type
func StringSlice(params map[string]any, key string, def []string) ([]string, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	s, ok := v.([]string)
	if !ok {
		return nil, fmt.Errorf("param %q: expected slice of string, got %T", key, v)
	}
	return s, nil
}

// String extracts a string parameter with default fallback
// Returns error if key exists but is wrong type
func Uint64Slice(params map[string]any, key string, def []uint64) ([]uint64, error) {
	v, ok := params[key]
	if !ok || v == nil {
		return def, nil
	}
	switch s := v.(type) {
	case []uint64:
		return s, nil
	case []any:
		out := make([]uint64, len(s))
		for i, elem := range s {
			switch n := elem.(type) {
			case float64:
				out[i] = uint64(n)
			case uint64:
				out[i] = n
			case int:
				out[i] = uint64(n)
			default:
				return nil, fmt.Errorf("param %q: element %d has unexpected type %T", key, i, elem)
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("param %q: expected slice of uint64, got %T", key, v)
	}
}
