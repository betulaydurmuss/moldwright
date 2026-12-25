package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// zero is the value of a question that was not answered.
func (q *Question) zero() any {
	switch q.Type {
	case Number:
		return 0.0
	case Bool:
		return false
	case Choices, List, Records:
		return []any{}
	}
	return ""
}

// Coerce turns an answer into the value of a question. Answers come from
// JSON with their types, or as text from the command line: "yes", "8080",
// "a, b, c".
func (q *Question) Coerce(v any) (any, error) {
	v, err := q.typed(v)
	if err != nil {
		return nil, err
	}
	return v, q.limits(v)
}

func (q *Question) typed(v any) (any, error) {
	s, isText := v.(string)
	switch q.Type {
	case Text:
		if !isText {
			return nil, errors.New("has to be text")
		}
		return s, q.clean(s)
	case Number:
		f, ok := v.(float64)
		if isText {
			var err error
			f, err = strconv.ParseFloat(strings.TrimSpace(s), 64)
			ok = err == nil
		}
		if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, errors.New("has to be a number")
		}
		return f, nil
	case Bool:
		if isText {
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "true", "yes", "y", "1", "on":
				return true, nil
			case "false", "no", "n", "0", "off":
				return false, nil
			}
		}
		if b, ok := v.(bool); ok {
			return b, nil
		}
		return nil, errors.New("has to be yes or no")
	case Choice:
		if !isText || !q.Offers(s) {
			return nil, fmt.Errorf("has to be one of %s", q.offered())
		}
		return s, nil
	case Records:
		return q.records(v)
	}
	return q.texts(v)
}

func (q *Question) offered() string {
	var vs []string
	for _, o := range q.Options {
		vs = append(vs, o.Value)
	}
	return strings.Join(vs, ", ")
}

// clean refuses text that would break out of its line or cannot be seen.
func (q *Question) clean(s string) error {
	if !utf8.ValidString(s) {
		return errors.New("is not valid UTF-8")
	}
	for _, r := range s {
		if q.Multiline && (r == '\n' || r == '\t') {
			continue
		}
		if r == '\n' || r == '\r' {
			return errors.New("has to stay on one line")
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return fmt.Errorf("holds the invisible character U+%04X", r)
		}
	}
	return nil
}

func (q *Question) texts(v any) (any, error) {
	var in []any
	switch x := v.(type) {
	case []any:
		in = x
	case string:
		for _, s := range strings.Split(x, ",") {
			if s = strings.TrimSpace(s); s != "" {
				in = append(in, s)
			}
		}
	default:
		return nil, errors.New("has to be a list")
	}
	if len(in) > maxItems {
		return nil, fmt.Errorf("has more than %d items", maxItems)
	}
	out, seen := []any{}, map[string]bool{}
	for _, e := range in {
		s, ok := e.(string)
		if !ok {
			return nil, errors.New("has to be a list of texts")
		}
		if err := q.clean(s); err != nil {
			return nil, fmt.Errorf("item %q %w", s, err)
		}
		if q.Type == Choices && !q.Offers(s) {
			return nil, fmt.Errorf("has no option %q; there are %s", s, q.offered())
		}
		if seen[s] {
			return nil, fmt.Errorf("holds %q twice", s)
		}
		seen[s] = true
		out = append(out, s)
	}
	if q.Type == Choices { // in the order of the options
		out = []any{}
		for _, o := range q.Options {
			if seen[o.Value] {
				out = append(out, o.Value)
			}
		}
	}
	return out, nil
}

func (q *Question) records(v any) (any, error) {
	if s, ok := v.(string); ok {
		var x any
		if err := json.Unmarshal([]byte(s), &x); err != nil {
			return nil, errors.New(`has to be JSON, such as [{"name": "api"}]`)
		}
		v = x
	}
	in, ok := v.([]any)
	if !ok {
		return nil, errors.New("has to be a list of records")
	}
	if len(in) > maxItems {
		return nil, fmt.Errorf("has more than %d records", maxItems)
	}
	out := make([]any, 0, len(in))
	for i, e := range in {
		rec, ok := e.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("record %d has to be an object", i+1)
		}
		got := map[string]any{}
		for j := range q.Fields {
			f := &q.Fields[j]
			raw, there := rec[f.Name]
			if !there {
				raw = f.Default
			}
			if raw == nil {
				if f.Required {
					return nil, fmt.Errorf("record %d: %s is missing", i+1, f.Name)
				}
				got[f.Name] = f.zero()
				continue
			}
			x, err := f.Coerce(raw)
			if err != nil {
				return nil, fmt.Errorf("record %d: %s %w", i+1, f.Name, err)
			}
			got[f.Name] = x
		}
		for k := range rec {
			if _, ok := got[k]; !ok {
				return nil, fmt.Errorf("record %d: there is no field %q", i+1, k)
			}
		}
		out = append(out, got)
	}
	return out, nil
}

func (q *Question) limits(v any) error {
	n, unit := 0.0, ""
	switch x := v.(type) {
	case float64:
		n = x
	case string:
		n, unit = float64(utf8.RuneCountInString(x)), " letters"
		if n > maxLength {
			return fmt.Errorf("is longer than %d letters", maxLength)
		}
		if q.Required && strings.TrimSpace(x) == "" {
			return errors.New("must not be empty")
		}
		if x == "" {
			return nil // an optional text left out
		}
		if err := q.matches(x); err != nil {
			return err
		}
	case []any:
		n, unit = float64(len(x)), " items"
		if q.Required && len(x) == 0 {
			return errors.New("must not be empty")
		}
		for _, e := range x {
			if s, ok := e.(string); ok {
				if err := q.matches(s); err != nil {
					return fmt.Errorf("item %q %w", s, err)
				}
			}
		}
	default:
		return nil
	}
	if q.Min != nil && n < *q.Min {
		return fmt.Errorf("has to be at least %v%s", *q.Min, unit)
	}
	if q.Max != nil && n > *q.Max {
		return fmt.Errorf("has to be at most %v%s", *q.Max, unit)
	}
	return nil
}

func (q *Question) matches(s string) error {
	if q.pattern == nil || q.pattern.MatchString(s) {
		return nil
	}
	if q.Hint != "" {
		return errors.New("does not fit: " + q.Hint)
	}
	return fmt.Errorf("does not match %s", q.Pattern)
}
