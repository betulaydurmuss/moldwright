package tmpl

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/words"
)

// Filter changes a value on its way to the output.
type Filter struct {
	Name    string `json:"name"`
	Args    int    `json:"args"`
	Help    string `json:"help"`
	Example string `json:"example"`
	Result  string `json:"result"`

	fn func(v any, args []any) (any, error)
}

// maxText bounds what a filter may produce, so that no template can grow
// text without end.
const maxText = 1 << 20

func onText(f func(string) string) func(any, []any) (any, error) {
	return func(v any, _ []any) (any, error) {
		switch x := v.(type) {
		case string:
			return f(x), nil
		case []any:
			out := make([]any, len(x))
			for i, e := range x {
				s, ok := e.(string)
				if !ok {
					return nil, fmt.Errorf("works on text, and the list holds %s", Kind(e))
				}
				out[i] = f(s)
			}
			return out, nil
		}
		return nil, fmt.Errorf("works on text, not on %s", Kind(v))
	}
}

// withTexts wraps a filter on text whose arguments are texts too.
func withTexts(f func(s string, args []string) (any, error)) func(any, []any) (any, error) {
	return func(v any, args []any) (any, error) {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("works on text, not on %s", Kind(v))
		}
		ts := make([]string, len(args))
		for i, a := range args {
			if ts[i], ok = a.(string); !ok {
				return nil, fmt.Errorf("wants text in its brackets, not %s", Kind(a))
			}
		}
		return f(s, ts)
	}
}

func onList(f func([]any) (any, error)) func(any, []any) (any, error) {
	return func(v any, _ []any) (any, error) {
		x, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("works on a list, not on %s", Kind(v))
		}
		return f(x)
	}
}

// Filters lists every filter with an example that is also its test.
var Filters = []Filter{
	{"kebab", 0, "words joined by dashes, for folders and packages", `"Order HTTPDesk" | kebab`, "order-http-desk", onText(words.Kebab)},
	{"snake", 0, "words joined by underscores", `"Order Desk" | snake`, "order_desk", onText(words.Snake)},
	{"camel", 0, "words run together, the first one small", `"Order Desk" | camel`, "orderDesk", onText(words.Camel)},
	{"pascal", 0, "words run together, each with a capital", `"order-desk" | pascal`, "OrderDesk", onText(words.Pascal)},
	{"constant", 0, "capitals joined by underscores, for environment variables", `"orderDesk" | constant`, "ORDER_DESK", onText(words.Constant)},
	{"title", 0, "words with capitals and spaces, for headings", `"order_desk" | title`, "Order Desk", onText(words.Title)},
	{"slug", 0, "kebab without accents, for addresses", `"Çiçek Dükkânı" | slug`, "cicek-dukkani", onText(words.Slug)},
	{"ascii", 0, "accented letters replaced by plain ones", `"Łódź" | ascii`, "Lodz", onText(words.ASCII)},
	{"upper", 0, "all capitals", `"desk" | upper`, "DESK", onText(strings.ToUpper)},
	{"lower", 0, "all small letters", `"Desk" | lower`, "desk", onText(strings.ToLower)},
	{"plural", 0, "the usual English plural", `"category" | plural`, "categories", onText(words.Plural)},
	{"trim", 0, "without spaces and line ends around it", `"  desk " | trim`, "desk", onText(strings.TrimSpace)},
	{"quote", 0, "in double quotes, escaped as JSON, Go and YAML read it", `"say \"hi\"" | quote`, `"say \"hi\""`, onText(quote)},
	{"replace", 2, "one text put in place of another", `"a.b.c" | replace(".", "/")`, "a/b/c", withTexts(func(s string, a []string) (any, error) {
		if a[0] == "" {
			return nil, errors.New("cannot replace an empty text")
		}
		if n := strings.Count(s, a[0]); len(s)+n*len(a[1]) > maxText {
			return nil, errors.New("the result is too long")
		}
		return strings.ReplaceAll(s, a[0], a[1]), nil
	})},
	{"split", 1, "a list, cut at a separator", `"a/b/c" | split("/") | join(" ")`, "a b c", withTexts(func(s string, a []string) (any, error) {
		out := []any{}
		for _, x := range strings.Split(s, a[0]) {
			out = append(out, x)
		}
		return out, nil
	})},
	{"indent", 1, "every line after the first moved right", `"a\nb" | indent(2)`, "a\n  b", indentBy},
	{"prefix", 1, "every line with a text before it, for comments", `"a\nb" | prefix("# ")`, "# a\n# b", withTexts(func(s string, a []string) (any, error) {
		if (strings.Count(s, "\n")+1)*len(a[0])+len(s) > maxText {
			return nil, errors.New("the result is too long")
		}
		return a[0] + strings.ReplaceAll(s, "\n", "\n"+a[0]), nil
	})},
	{"default", 1, "another value where this one is empty", `"" | default("none")`, "none", func(v any, a []any) (any, error) {
		if Truth(v) {
			return v, nil
		}
		return a[0], nil
	}},
	{"join", 1, "a list as text", `["a", "b"] | join(", ")`, "a, b", join},
	{"count", 0, "how many items a list or letters a text has", `["a", "b"] | count`, "2", func(v any, _ []any) (any, error) {
		switch x := v.(type) {
		case []any:
			return float64(len(x)), nil
		case string:
			return float64(len([]rune(x))), nil
		}
		return nil, fmt.Errorf("works on lists and text, not on %s", Kind(v))
	}},
	{"first", 0, "the first item of a list", `["a", "b"] | first`, "a", onList(func(xs []any) (any, error) {
		if len(xs) == 0 {
			return nil, errors.New("the list is empty")
		}
		return xs[0], nil
	})},
	{"last", 0, "the last item of a list", `["a", "b"] | last`, "b", onList(func(xs []any) (any, error) {
		if len(xs) == 0 {
			return nil, errors.New("the list is empty")
		}
		return xs[len(xs)-1], nil
	})},
	{"sort", 0, "a list of texts in order", `["b", "a"] | sort | join(" ")`, "a b", onList(sorted)},
	{"json", 0, "any value as JSON", `["a", "b"] | json`, `["a","b"]`, func(v any, _ []any) (any, error) { return marshal(v) }},
}

var filterByName = func() map[string]*Filter {
	m := map[string]*Filter{}
	for i := range Filters {
		m[Filters[i].Name] = &Filters[i]
	}
	return m
}()

func knownFilter(name string, args int) error {
	f := filterByName[name]
	if f == nil {
		return fmt.Errorf("there is no filter %q", name)
	}
	if f.Args != args {
		return fmt.Errorf("the filter %s takes %d values in brackets, not %d", name, f.Args, args)
	}
	return nil
}

func quote(s string) string {
	out, _ := marshal(s)
	return out
}

func marshal(v any) (string, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

func indentBy(v any, a []any) (any, error) {
	s, ok := v.(string)
	n, ok2 := a[0].(float64)
	if !ok || !ok2 || n < 0 || n > 200 {
		return nil, errors.New("works on text and wants a number from 0 to 200")
	}
	if strings.Count(s, "\n")*int(n)+len(s) > maxText {
		return nil, errors.New("the result is too long")
	}
	return strings.ReplaceAll(s, "\n", "\n"+strings.Repeat(" ", int(n))), nil
}

func join(v any, a []any) (any, error) {
	xs, ok := v.([]any)
	sep, ok2 := a[0].(string)
	if !ok || !ok2 {
		return nil, fmt.Errorf("joins a list with a text, not %s with %s", Kind(v), Kind(a[0]))
	}
	ts := make([]string, len(xs))
	size := 0
	for i, x := range xs {
		s, err := Text(x)
		if err != nil {
			return nil, err
		}
		if size += len(s) + len(sep); size > maxText {
			return nil, errors.New("the result is too long")
		}
		ts[i] = s
	}
	return strings.Join(ts, sep), nil
}

func sorted(xs []any) (any, error) {
	for _, x := range xs {
		if _, ok := x.(string); !ok {
			return nil, fmt.Errorf("sorts texts, and the list holds %s", Kind(x))
		}
	}
	out := slices.Clone(xs)
	slices.SortStableFunc(out, func(a, b any) int { return strings.Compare(a.(string), b.(string)) })
	return out, nil
}
