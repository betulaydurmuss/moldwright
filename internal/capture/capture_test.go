package capture

import (
	"strings"
	"testing"
	"testing/fstest"
)

func project(files ...string) fstest.MapFS {
	m := fstest.MapFS{}
	for i := 0; i < len(files); i += 2 {
		m[files[i]] = &fstest.MapFile{Data: []byte(files[i+1]), Mode: 0o644}
	}
	return m
}

func TestRun(t *testing.T) {
	fsys := project(
		"cmd/order-desk/main.go", "package main // orderDesk OrderDesk ORDER_DESK_ADDR border-desks\n",
		"README.md", "# Order Desk\nby Ada\n", "ci.yml", "x: ${{ secrets.ORDER_DESK }} order_desk\n", "t.txt", "{{ x }} ${order-desk} {order-desk}} ${{ \"q\" }}",
		"plain.txt", "{{ untouched }}", "bin.dat", "\x00order-desk", ".env", "KEY=1", ".git/config", "x", "run.sh", "#!/bin/sh\n", "k.pem", "x")
	fsys["run.sh"].Mode = 0o755
	c, err := Run(fsys, "desk", []Name{{"project", "Order Desk"}, {"author", "Ada"}})
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"files/cmd/{{project.kebab}}/main.go.mold": "package main // {{ project | camel }} {{ project | pascal }} {{ project | constant }}_ADDR border-desks\n",
		"files/README.md.mold":                     "# {{ project }}\nby {{ author }}\n",
		"files/ci.yml.mold":                        "x: ${{ secrets.ORDER_DESK }} {{ project | snake }}\n",
		"files/t.txt.mold":                         `{{ "{{" }} x }} {{ "${" + project | kebab }}} {{ "{" + project | kebab }}}} {{ "${{" }} "q" }}`,
		"files/plain.txt":                          "{{ untouched }}", "files/bin.dat": "\x00order-desk",
	} {
		if got := string(c.Files[file]); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", file, got, want)
		}
	}
	if got := strings.Join(c.LeftOut, " "); got != ".env .git/ k.pem" {
		t.Errorf("left out: %s", got)
	}
	if c.Templates != 4 || c.Copied != 3 || c.Tags["author"] != 1 || c.Tags["project"] != 8 {
		t.Errorf("counts: %+v %d %d", c.Tags, c.Templates, c.Copied)
	}
	if d := string(c.Files["mold.json"]); !strings.Contains(d, `"match": "run.sh"`) || !strings.Contains(string(c.Files["samples/original.json"]), "Order Desk") {
		t.Errorf("description: %s", d)
	}
}
