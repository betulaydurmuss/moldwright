package tmpl

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Values in templates are string, float64, bool, []any and map[string]any.

// Kind names the type of a value the way messages do.
func Kind(v any) string {
	switch v.(type) {
	case string:
		return "text"
	case float64:
		return "a number"
	case bool:
		return "yes or no"
	case []any:
		return "a list"
	case map[string]any:
		return "a record"
	case nil:
		return "nothing"
	}
	return fmt.Sprintf("%T", v)
}

// Truth tells whether a value counts as yes in a condition: empty text, 0
// and empty lists do not.
func Truth(v any) bool {
	switch x := v.(type) {
	case string:
		return x != ""
	case float64:
		return x != 0
	case bool:
		return x
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return false
}

// Text writes a value into the output. Lists and records have no single
// way to be written, so they need a filter.
func Text(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case float64:
		return Number(x), nil
	case bool:
		return strconv.FormatBool(x), nil
	case []any:
		return "", errors.New(`a list cannot be printed as it is: use join(", ") or json`)
	case map[string]any:
		return "", errors.New("a record cannot be printed as it is: name one of its fields or use json")
	}
	return "", fmt.Errorf("cannot print %s", Kind(v))
}

// Number writes a number without needless digits.
func Number(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// Equal compares two values of the same kind.
func Equal(a, b any) (bool, error) {
	switch x := a.(type) {
	case string:
		if y, ok := b.(string); ok {
			return x == y, nil
		}
	case float64:
		if y, ok := b.(float64); ok {
			return x == y, nil
		}
	case bool:
		if y, ok := b.(bool); ok {
			return x == y, nil
		}
	}
	return false, fmt.Errorf("cannot compare %s with %s", Kind(a), Kind(b))
}

func order(a, b any) (int, error) {
	x, ok := a.(float64)
	y, ok2 := b.(float64)
	if !ok || !ok2 {
		return 0, fmt.Errorf("only numbers have an order, not %s and %s", Kind(a), Kind(b))
	}
	switch {
	case x < y:
		return -1, nil
	case x > y:
		return 1, nil
	}
	return 0, nil
}

func contains(x, in any) (bool, error) {
	switch c := in.(type) {
	case []any:
		for _, v := range c {
			if same, err := Equal(x, v); err != nil {
				return false, err
			} else if same {
				return true, nil
			}
		}
		return false, nil
	case string:
		if s, ok := x.(string); ok {
			return strings.Contains(c, s), nil
		}
	}
	return false, fmt.Errorf("cannot look for %s in %s", Kind(x), Kind(in))
}

func add(a, b any) (any, error) {
	switch x := a.(type) {
	case float64:
		if y, ok := b.(float64); ok {
			return x + y, nil
		}
	case string:
		if y, ok := b.(string); ok {
			return x + y, nil
		}
	case []any:
		if y, ok := b.([]any); ok {
			return append(append([]any{}, x...), y...), nil
		}
	}
	return nil, fmt.Errorf("cannot add %s and %s", Kind(a), Kind(b))
}
