package tmpl

import (
	"slices"
	"strings"
	"testing"
)

var answers = map[string]any{
	"project": "Order Desk", "port": 8080.0, "docker": true, "license": "mit",
	"hosts": []any{"a.example", "b.example"}, "none": []any{},
	"services": []any{map[string]any{"name": "api", "port": 1.0}, map[string]any{"name": "jobs", "port": 2.0}},
}

func eval(t *testing.T, src string) (any, []string, error) {
	t.Helper()
	x, err := ParseExpr(src)
	if err != nil {
		return nil, nil, err
	}
	return NewEnv(answers).Eval(x)
}

func TestExpressions(t *testing.T) {
	for src, want := range map[string]any{
		`project | kebab`: "order-desk", `project.snake`: "order_desk", `port + 1`: 8081.0, `port - 80 == 8000`: true,
		`docker and license == "mit"`: true, `not docker or port > 80`: true, `not (docker and docker)`: false,
		`"a.example" in hosts`: true, `license in ["bsd", "isc"]`: false, `"esk" in project`: true,
		`hosts.count >= 2`: true, `"x" + 'y'`: "xy", `(none + hosts) | first`: "a.example", `1 < 2 and 2 <= 2 and 3 != 4`: true,
		`false or none`: false, `project | replace(" ", "\n") | indent(2)`: "Order\n  Desk", `services | first | json`: `{"name":"api","port":1}`,
	} {
		got, _, err := eval(t, src)
		if err != nil || got != want {
			t.Errorf("%s = %v (%v), want %v", src, got, err, want)
		}
	}
}

func TestExpressionErrors(t *testing.T) {
	for src, want := range map[string]string{
		``: "too early", `project |`: "name of a filter", `project | shout`: `no filter "shout"`, `project | join`: "takes 1 values",
		`(port`: ") is missing", `port port`: "left over", `"open`: "never ends", `port == "80"`: "compare a number with text",
		`missing`: `no "missing"`, `project < 3`: "only numbers", `hosts | kebab | upper | first | first`: "works on a list",
		`port in 3`: "cannot look for", `project - 1`: "cannot take", `docker + 1`: "cannot add", `a & b`: `"&"`, `"\q"`: "no escape",
		`none | first`: "empty", `if`: "cannot stand", `(services | first).age`: `no "age"`, `[1, 2`: "comma",
		strings.Repeat("(", 300) + "1": "too deep", strings.Repeat("not ", 300) + "1": "too deep", `project.`: "after the dot",
	} {
		if want == "after the dot" {
			want = "follow the dot"
		}
		if _, _, err := eval(t, src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%.30s: %v, want %q", src, err, want)
		}
	}
}

func TestEvalTellsWhatItLookedAt(t *testing.T) {
	_, from, err := eval(t, `docker and project.kebab == license`)
	if err != nil || !slices.Equal(from, []string{"docker", "license", "project"}) {
		t.Fatalf("%v %v", from, err)
	}
}

func TestIsName(t *testing.T) {
	for s, want := range map[string]bool{"a": true, "a_b2": true, "2a": false, "": false, "for": false, "a-b": false, "ş": false} {
		if IsName(s) != want {
			t.Errorf("IsName(%q)", s)
		}
	}
}
