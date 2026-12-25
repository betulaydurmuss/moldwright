package schema

import (
	"reflect"
	"strings"
	"testing"
)

const kinds = `{"name": "t", "type": "text", "min": 2, "max": 5, "pattern": "[a-z]+", "hint": "small letters"},
 {"name": "m", "type": "text", "multiline": true}, {"name": "n", "type": "number", "min": 1, "max": 9}, {"name": "b", "type": "bool"},
 {"name": "c", "type": "choice", "options": ["x", "y"]}, {"name": "cs", "type": "choices", "options": ["x", "y"]},
 {"name": "l", "type": "list", "max": 2, "pattern": "[a-z]"},
 {"name": "r", "type": "records", "fields": [{"name": "id", "type": "text", "required": true}, {"name": "port", "type": "number", "default": 80}, {"name": "on", "type": "bool"}]}`

func TestCoerce(t *testing.T) {
	d := describe(t, kinds)
	for _, x := range []struct {
		q    string
		in   any
		want any
	}{
		{"t", "abc", "abc"}, {"t", "", ""}, {"m", "a\n\tb", "a\n\tb"}, {"n", "3", 3.0}, {"n", 4.0, 4.0}, {"b", "Yes", true}, {"b", "off", false}, {"b", true, true},
		{"c", "y", "y"}, {"cs", "y, x", []any{"x", "y"}}, {"cs", []any{}, []any{}}, {"l", "a,b", []any{"a", "b"}},
		{"r", `[{"id": "a"}]`, []any{map[string]any{"id": "a", "port": 80.0, "on": false}}},
	} {
		got, err := d.Question(x.q).Coerce(x.in)
		if err != nil || !reflect.DeepEqual(got, x.want) {
			t.Errorf("%s %v: %v (%v), want %v", x.q, x.in, got, err, x.want)
		}
	}
}

func TestCoerceErrors(t *testing.T) {
	d := describe(t, kinds)
	for _, x := range []struct {
		q    string
		in   any
		want string
	}{
		{"t", 3.0, "has to be text"}, {"t", "a\nb", "one line"}, {"t", "a\u202eb", "U+202E"}, {"t", "a\x00", "U+0000"}, {"t", "\xff", "UTF-8"},
		{"t", "a", "at least 2 letters"}, {"t", "abcdef", "at most 5 letters"}, {"t", "ABC", "does not fit: small letters"},
		{"m", strings.Repeat("a", 20_001), "longer than"},
		{"n", "x", "a number"}, {"n", "NaN", "a number"}, {"n", 10.0, "at most 9"}, {"b", "maybe", "yes or no"}, {"c", "z", "one of x, y"},
		{"cs", "z", `no option "z"`}, {"cs", 1.0, "has to be a list"}, {"l", "a,a", "twice"}, {"l", "a,b,c", "at most 2 items"}, {"l", "A", "does not match"},
		{"l", []any{1.0}, "list of texts"}, {"r", "x", "has to be JSON"}, {"r", `{}`, "list of records"}, {"r", `[1]`, "record 1 has to be an object"},
		{"r", `[{}]`, "record 1: id is missing"}, {"r", `[{"id": "a", "prot": 1}]`, `no field "prot"`}, {"r", `[{"id": "a", "port": "x"}]`, "record 1: port has to be a number"},
	} {
		if got, err := d.Question(x.q).Coerce(x.in); err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s %.20v: %v %v, want %q", x.q, x.in, got, err, x.want)
		}
	}
}
