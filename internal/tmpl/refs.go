package tmpl

import "slices"

// Ref is a name an expression uses.
type Ref struct {
	Name string `json:"name"` // a question
	// Field is the field of a record of it, when the use goes that deep.
	Field string `json:"field,omitempty"`
	Line  int    `json:"line"`
}

// Match is a comparison of a question with a fixed text.
type Match struct {
	Name, Text string
	Line       int
}

// Include is a use of a part.
type Include struct {
	Part string
	Line int
}

// Uses is what a template refers to.
type Uses struct {
	Refs     []Ref
	Matches  []Match
	Includes []Include
}

// Names lists the questions used, each once.
func (u Uses) Names() []string {
	var out []string
	for _, r := range u.Refs {
		if !slices.Contains(out, r.Name) {
			out = append(out, r.Name)
		}
	}
	return out
}

// scope maps loop variables to the question whose items they hold; "" is
// a value with no such question.
type scope map[string]string

type walker struct {
	uses Uses
	line int
}

// Uses lists what the template refers to, except its loop variables.
func (t *Template) Uses(vars map[string]string) Uses {
	w := &walker{}
	w.nodes(t.body, scope(vars))
	return w.uses
}

// UsesOf lists what a single expression refers to.
func UsesOf(x Expr, vars map[string]string) Uses {
	w := &walker{line: 1}
	w.expr(x, scope(vars))
	return w.uses
}

// Origin returns the question an expression is, or "" when it is more
// than a name.
func Origin(x Expr, vars map[string]string) string {
	if n, ok := x.(name); ok {
		if from, ok := vars[n.s]; ok {
			return from
		}
		return n.s
	}
	return ""
}

func (w *walker) nodes(ns []node, sc scope) {
	for _, n := range ns {
		switch n := n.(type) {
		case printNode:
			w.line = n.line
			w.expr(n.x, sc)
		case ifNode:
			for _, a := range n.arms {
				if w.line = a.line; a.cond != nil {
					w.expr(a.cond, sc)
				}
				w.nodes(a.body, sc)
			}
		case forNode:
			w.line = n.line
			w.expr(n.x, sc)
			inner := scope{"loop": ""}
			for k, v := range sc {
				inner[k] = v
			}
			inner[n.v] = Origin(n.x, sc)
			w.nodes(n.body, inner)
			w.nodes(n.none, sc)
		case includeNode:
			w.uses.Includes = append(w.uses.Includes, Include{n.part, n.line})
		}
	}
}

func (w *walker) ref(s, field string, sc scope) {
	if from, ok := sc[s]; ok {
		if s = from; s == "" {
			return
		}
	} else {
		field = "" // only items of a list have fields
	}
	w.uses.Refs = append(w.uses.Refs, Ref{s, field, w.line})
}

func (w *walker) expr(x Expr, sc scope) {
	switch x := x.(type) {
	case name:
		w.ref(x.s, "", sc)
	case member:
		if n, ok := x.x.(name); ok {
			w.ref(n.s, x.s, sc)
			return
		}
		w.expr(x.x, sc)
	case call:
		w.expr(x.x, sc)
		for _, a := range x.args {
			w.expr(a, sc)
		}
	case unary:
		w.expr(x.x, sc)
	case list:
		for _, y := range x.xs {
			w.expr(y, sc)
		}
	case binary:
		w.expr(x.l, sc)
		w.expr(x.r, sc)
		w.match(x, sc)
	}
}

// match notes name == "text" and "text" in name, either way round.
func (w *walker) match(x binary, sc scope) {
	if x.op != "==" && x.op != "!=" && x.op != "in" {
		return
	}
	note := func(n, l Expr) {
		at, ok := n.(name)
		if !ok {
			return
		}
		texts := []Expr{l}
		if xs, ok := l.(list); ok {
			texts = xs.xs
		}
		for _, t := range texts {
			if t, ok := t.(lit); ok {
				if s, ok := t.v.(string); ok && Origin(at, sc) != "" {
					w.uses.Matches = append(w.uses.Matches, Match{Origin(at, sc), s, w.line})
				}
			}
		}
	}
	note(x.l, x.r)
	note(x.r, x.l)
}
