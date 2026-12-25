package cast

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/betulaydurmuss/moldwright/internal/mold"
)

const desc = `{"name": "shop", "version": "VERSION", "next": "cd {{ project | kebab }}", "questions": [
 {"name": "project", "type": "text", "required": true}, {"name": "docker", "type": "bool"},
 {"name": "services", "type": "records", "fields": [{"name": "name", "type": "text"}]}],
 "files": [{"match": "Dockerfile", "when": "docker"}, {"match": "svc.go", "each": "s in services", "as": "svc/{{ s.name.kebab }}.go"}, {"match": "run.sh", "executable": true}]}`

// shop makes a mold; pairs of names and texts add files or replace them.
func shop(t *testing.T, version string, extra ...string) *mold.Mold {
	t.Helper()
	m := fstest.MapFS{
		"mold.json":                 {Data: []byte(strings.Replace(desc, "VERSION", version, 1))},
		"files/README.mold":         {Data: []byte("# {{ project }}\n")},
		"files/Dockerfile":          {Data: []byte("FROM scratch\n")},
		"files/svc.go.mold":         {Data: []byte("package {{ s.name.snake }}\n")},
		"files/run.sh":              {Data: []byte("echo\n")},
		"files/pixel.png":           {Data: []byte{0, 1}},
		"files/{{project.kebab}}/a": {Data: nil},
	}
	for i := 0; i < len(extra); i += 2 {
		if extra[i+1] == "-" {
			delete(m, extra[i])
			continue
		}
		m[extra[i]] = &fstest.MapFile{Data: []byte(extra[i+1])}
	}
	out, err := mold.Load(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func answers() map[string]any {
	return map[string]any{"project": "Order Desk", "services": []any{map[string]any{"name": "Jobs"}, map[string]any{"name": "Web API"}}}
}

func paths(p *Project) string {
	var out []string
	for _, f := range p.Files {
		out = append(out, f.Path)
	}
	return strings.Join(out, " ")
}

func TestBuild(t *testing.T) {
	p := Build(shop(t, "1.0.0"), answers())
	if err := p.Err(); err != nil {
		t.Fatal(err)
	}
	if got := paths(p); got != "README order-desk/a pixel.png run.sh svc/jobs.go svc/web-api.go" {
		t.Errorf("files: %s", got)
	}
	if len(p.Skipped) != 1 || p.Skipped[0].Path != "Dockerfile" || p.Skipped[0].Reason != "docker" {
		t.Errorf("skipped: %+v", p.Skipped)
	}
	last := p.Files[5]
	if string(last.Data) != "package web_api\n" || !slices.Equal(last.Why, []string{"services"}) || last.Lines != 1 {
		t.Errorf("svc: %+v", last)
	}
	if !p.Files[3].Executable || !p.Files[2].Binary || p.Files[2].Pieces != nil || p.Next != "cd order-desk" {
		t.Errorf("flags: %+v", p.Files)
	}
	p = Build(shop(t, "1.0.0"), map[string]any{"project": "x", "docker": true})
	if got := paths(p); !strings.Contains(got, "Dockerfile") || !strings.Contains(p.Skipped[0].Reason, "there are none") {
		t.Errorf("with docker: %s, %+v", got, p.Skipped)
	}
}

func TestBuildProblems(t *testing.T) {
	for name, x := range map[string]struct {
		extra   []string
		answers map[string]any
		kind    string
		want    string
	}{
		"no answer":   {nil, map[string]any{}, BadAnswer, "project needs an answer"},
		"broken":      {[]string{"files/b.mold", "{{ if"}, answers(), BadRender, "files/b.mold:1: a tag starts"},
		"render":      {[]string{"files/b.mold", "\n{{ nope }}"}, answers(), BadRender, `files/b.mold:2: there is no "nope"`},
		"path name":   {[]string{"files/{{nope}}/b", ""}, answers(), BadPath, `there is no "nope"`},
		"escape":      {[]string{"files/{{project}}/b", ""}, map[string]any{"project": ".."}, BadPath, "leaves its folder"},
		"collision":   {[]string{"files/readme", ""}, answers(), Collision, "and so does files/README.mold"},
		"file folder": {[]string{"files/readme/x", ""}, answers(), Collision, "needs the folder readme"},
		"two items": {nil, map[string]any{"project": "x", "services": []any{map[string]any{"name": "a b"}, map[string]any{"name": "a-b"}}},
			Collision, "writes svc/a-b.go"},
	} {
		p := Build(shop(t, "1.0.0", x.extra...), x.answers)
		if !slices.ContainsFunc(p.Problems, func(p Problem) bool { return p.Kind == x.kind && strings.Contains(p.String(), x.want) }) {
			t.Errorf("%s: %v", name, p.Problems)
		}
	}
}
