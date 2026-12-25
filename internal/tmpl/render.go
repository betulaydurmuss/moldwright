package tmpl

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Piece is a run of output with its origin.
type Piece struct {
	Text string `json:"text"`
	// File and Line name the place in the mold.
	File string `json:"file"`
	Line int    `json:"line"`
	// From lists the answers whose value this is; empty for fixed text.
	From []string `json:"from,omitempty"`
	// Why lists the answers that decided that it is here.
	Why []string `json:"why,omitempty"`
}

// Limits of one rendering.
const (
	maxOutput   = 4 << 20
	maxSteps    = 1 << 20
	maxIncludes = 16
)

type binding struct {
	v    any
	from []string
}

// Env holds the values a template can name.
type Env struct {
	vars map[string]binding
	used map[string]bool
}

// NewEnv makes an environment of answers, each its own origin.
func NewEnv(values map[string]any) *Env {
	e := &Env{vars: map[string]binding{}}
	for k, v := range values {
		e.vars[k] = binding{v, []string{k}}
	}
	return e
}

// With returns a copy with one more name, whose value came from others.
func (e *Env) With(name string, v any, from []string) *Env {
	c := &Env{vars: make(map[string]binding, len(e.vars)+1)}
	for k, b := range e.vars {
		c.vars[k] = b
	}
	c.vars[name] = binding{v, from}
	return c
}

// Eval works an expression out and lists the answers it looked at.
func (e *Env) Eval(x Expr) (any, []string, error) {
	e.used = map[string]bool{}
	v, err := e.eval(x)
	var from []string
	for k := range e.used {
		from = append(from, k)
	}
	slices.Sort(from)
	return v, from, err
}

func (e *Env) eval(x Expr) (any, error) {
	switch x := x.(type) {
	case lit:
		return x.v, nil
	case name:
		b, ok := e.vars[x.s]
		if !ok {
			return nil, fmt.Errorf("there is no %q", x.s)
		}
		for _, f := range b.from {
			e.used[f] = true
		}
		return b.v, nil
	case list:
		out := make([]any, len(x.xs))
		for i, y := range x.xs {
			v, err := e.eval(y)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	case member:
		return e.member(x)
	case call:
		v, err := e.eval(x.x)
		if err != nil {
			return nil, err
		}
		args := make([]any, len(x.args))
		for i, a := range x.args {
			if args[i], err = e.eval(a); err != nil {
				return nil, err
			}
		}
		return apply(x.f, v, args)
	case unary:
		v, err := e.eval(x.x)
		return !Truth(v), err
	case binary:
		return e.binary(x)
	}
	return nil, fmt.Errorf("cannot work out %T", x)
}

func apply(filter string, v any, args []any) (any, error) {
	out, err := filterByName[filter].fn(v, args)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filter, err)
	}
	return out, nil
}

// member reads a field of a record; on any other value the name is that
// of a filter, so that file names can say {{project.kebab}}.
func (e *Env) member(x member) (any, error) {
	v, err := e.eval(x.x)
	if err != nil {
		return nil, err
	}
	if rec, ok := v.(map[string]any); ok {
		if f, ok := rec[x.s]; ok {
			return f, nil
		}
		return nil, fmt.Errorf("the record has no %q", x.s)
	}
	if err := knownFilter(x.s, 0); err != nil {
		return nil, err
	}
	return apply(x.s, v, nil)
}

func (e *Env) binary(x binary) (any, error) {
	l, err := e.eval(x.l)
	if err != nil {
		return nil, err
	}
	if x.op == "and" && !Truth(l) || x.op == "or" && Truth(l) {
		return Truth(l), nil
	}
	r, err := e.eval(x.r)
	if err != nil {
		return nil, err
	}
	switch x.op {
	case "and", "or":
		return Truth(r), nil
	case "==":
		return Equal(l, r)
	case "!=":
		same, err := Equal(l, r)
		return !same, err
	case "in":
		return contains(l, r)
	case "+":
		return add(l, r)
	case "-":
		a, ok := l.(float64)
		b, ok2 := r.(float64)
		if !ok || !ok2 {
			return nil, fmt.Errorf("cannot take %s from %s", Kind(r), Kind(l))
		}
		return a - b, nil
	}
	n, err := order(l, r)
	if err != nil {
		return nil, err
	}
	switch x.op {
	case "<":
		return n < 0, nil
	case "<=":
		return n <= 0, nil
	case ">":
		return n > 0, nil
	}
	return n >= 0, nil
}

type run struct {
	parts map[string]*Template
	size  int
	steps int
	out   []Piece
}

// Render writes a template out. The error, if any, is an *Error.
func Render(t *Template, env *Env, parts map[string]*Template) ([]Piece, error) {
	r := &run{parts: parts}
	if err := r.nodes(t.File, t.body, env, nil, 0); err != nil {
		return nil, err
	}
	return r.out, nil
}

// Join puts the text of pieces together.
func Join(ps []Piece) string {
	var b strings.Builder
	for _, p := range ps {
		b.WriteString(p.Text)
	}
	return b.String()
}

func (r *run) emit(p Piece) error {
	if p.Text == "" {
		return nil
	}
	if r.size += len(p.Text); r.size > maxOutput {
		return errors.New("the output is larger than 4 MiB")
	}
	r.out = append(r.out, p)
	return nil
}

func (r *run) nodes(file string, ns []node, env *Env, why []string, deep int) error {
	for _, n := range ns {
		line := 0
		var err error
		if r.steps++; r.steps > maxSteps {
			err = errors.New("the template repeats itself too often")
		}
		switch n := n.(type) {
		case textNode:
			line = n.line
			if err == nil {
				err = r.emit(Piece{Text: n.s, File: file, Line: line, Why: why})
			}
		case printNode:
			line = n.line
			v, from, e := env.Eval(n.x)
			s := ""
			if e == nil {
				s, e = Text(v)
			}
			if err = errors.Join(err, e); err == nil {
				err = r.emit(Piece{Text: s, File: file, Line: line, From: from, Why: why})
			}
		case ifNode:
			line = n.arms[0].line
			if err == nil {
				line, err = r.branch(file, n, env, why, deep)
			}
		case forNode:
			line = n.line
			if err == nil {
				err = r.loop(file, n, env, why, deep)
			}
		case includeNode:
			line = n.line
			if err == nil {
				err = r.include(n, env, why, deep)
			}
		}
		if err != nil {
			var at *Error
			if errors.As(err, &at) {
				return at
			}
			return &Error{File: file, Line: line, Msg: err.Error()}
		}
	}
	return nil
}

// branch renders the first arm that holds. The answers looked at on the
// way there all have a say in it.
func (r *run) branch(file string, n ifNode, env *Env, why []string, deep int) (int, error) {
	for _, a := range n.arms {
		if a.cond != nil {
			v, from, err := env.Eval(a.cond)
			if err != nil {
				return a.line, err
			}
			why = merge(why, from)
			if !Truth(v) {
				continue
			}
		}
		return a.line, r.nodes(file, a.body, env, why, deep)
	}
	return n.arms[0].line, nil
}

func (r *run) loop(file string, n forNode, env *Env, why []string, deep int) error {
	v, from, err := env.Eval(n.x)
	if err != nil {
		return err
	}
	xs, ok := v.([]any)
	if !ok {
		return fmt.Errorf("can only repeat over a list, not over %s", Kind(v))
	}
	why = merge(why, from)
	if len(xs) == 0 {
		return r.nodes(file, n.none, env, why, deep)
	}
	for i, x := range xs {
		if r.steps++; r.steps > maxSteps {
			return errors.New("the template repeats itself too often")
		}
		inner := env.With(n.v, x, from).With("loop", map[string]any{
			"index": float64(i + 1), "first": i == 0, "last": i == len(xs)-1, "count": float64(len(xs)),
		}, from)
		if err := r.nodes(file, n.body, inner, why, deep); err != nil {
			return err
		}
	}
	return nil
}

// include renders a part in place. When the tag has its line to itself,
// every line of the part gets the indent of the tag.
func (r *run) include(n includeNode, env *Env, why []string, deep int) error {
	t := r.parts[n.part]
	if t == nil {
		return fmt.Errorf("there is no part %q", n.part)
	}
	if deep >= maxIncludes {
		return fmt.Errorf("parts include each other without end, at %q", n.part)
	}
	from := len(r.out)
	if err := r.nodes(t.File, t.body, env, why, deep+1); err != nil {
		return err
	}
	if !n.alone || from == len(r.out) {
		return nil
	}
	start := true
	for i := from; i < len(r.out); i++ {
		before := len(r.out[i].Text)
		r.out[i].Text, start = indentLines(r.out[i].Text, n.indent, start)
		if r.size += len(r.out[i].Text) - before; r.size > maxOutput {
			return errors.New("the output is larger than 4 MiB")
		}
	}
	if !start {
		last := r.out[len(r.out)-1]
		return r.emit(Piece{Text: "\n", File: last.File, Line: last.Line, Why: why})
	}
	return nil
}

// indentLines puts indent before every line of s that is not empty; start
// tells whether s begins at the start of a line, and the result whether
// what follows does.
func indentLines(s, indent string, start bool) (string, bool) {
	if indent == "" {
		return s, strings.HasSuffix(s, "\n")
	}
	var b strings.Builder
	for _, line := range strings.SplitAfter(s, "\n") {
		if line == "" {
			continue
		}
		if start && strings.TrimSpace(line) != "" {
			b.WriteString(indent)
		}
		b.WriteString(line)
		start = strings.HasSuffix(line, "\n")
	}
	return b.String(), start
}

func merge(a, b []string) []string {
	out := a
	for _, x := range b {
		if !slices.Contains(out, x) {
			out = append(slices.Clip(out), x)
		}
	}
	return out
}
