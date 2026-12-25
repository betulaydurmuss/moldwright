package main

import "testing"

func TestLook(t *testing.T) {
	try(t, demoDir(t), []use{
		{"list", 0, "static-site"},
		{"list -format json", 0, `"name": "go-service"`},
		{"show go-service", 0, "r in resources"},
		{"show DIR/static-site -format json", 0, `"contents"`},
		{"check go-service", 0, "nothing to improve"},
		{"check DIR/first-draft", 1, "unknown-option"},
		{"check first-draft -fail-on never", 0, "unknown-option"},
		{"test go-service -all", 0, "order-desk"},
		{"test first-draft", 1, "failed"},
		{"compare go-service -to docker=yes -names", 0, "added    Dockerfile"},
		{"compare go-service -to storage=memory", 0, "-func Open"},
		{"compare go-service -with DIR/go-service", 0, "0 files differ"},
		{"checks", 0, "never-written"},
		{"filters -format markdown", 0, "| kebab |"},
	})
}

func TestLookWrong(t *testing.T) {
	try(t, demoDir(t), []use{
		{"show", 2, "usage: moldwright show"},
		{"show nothing", 1, "no built-in mold"},
		{"show DIR", 1, "no mold.json"},
		{"show go-service -format xml", 1, "not table"},
		{"list extra", 2, "usage"},
		{"check -nope x", 2, "flag provided but not defined"},
		{"check go-service -fail-on some", 1, "want bad, warn"},
		{"compare go-service", 1, "say what is different"},
		{"compare go-service -to dokcer=no", 1, "is it docker?"},
	})
}
