// Package tmpl is the template language of molds: text with {{ tags }}
// that print values, choose, repeat and include. Rendering remembers for
// every piece of output which answers are in it and which decided that it
// is there.
package tmpl

import (
	"errors"
	"fmt"
	"strings"
)

// Error is a mistake in a template, with its place.
type Error struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Msg  string `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg) }

type node interface{}

type (
	textNode struct {
		line int
		s    string
	}
	printNode struct {
		line int
		x    Expr
	}
	arm struct {
		line int
		cond Expr // nil for else
		body []node
	}
	ifNode  struct{ arms []arm }
	forNode struct {
		line int
		v    string
		x    Expr
		body []node
		none []node
	}
	includeNode struct {
		line   int
		part   string
		indent string
		alone  bool // the tag had its line to itself
	}
)

// Template is a parsed text.
type Template struct {
	File string
	body []node
}

type tag struct {
	line   int
	word   string // if, else, end, for, include or "" for a value
	rest   string
	indent string
	alone  bool
	text   string // of a textNode; word is "text"
}

type reader struct {
	file string
	tags []tag
	at   int
	deep int
}

// Parse reads a template. The error, if any, is an *Error.
func Parse(file, src string) (*Template, error) {
	tags, err := scan(file, src)
	if err != nil {
		return nil, err
	}
	r := &reader{file: file, tags: tags}
	body, err := r.body()
	if err != nil {
		return nil, err
	}
	if r.at < len(r.tags) {
		t := r.tags[r.at]
		return nil, r.fail(t.line, "{{ %s }} closes nothing", t.word)
	}
	return &Template{File: file, body: body}, nil
}

func (r *reader) fail(line int, format string, args ...any) error {
	return &Error{File: r.file, Line: line, Msg: fmt.Sprintf(format, args...)}
}

// scan cuts a template into texts and tags. A block tag, an include or a
// comment that has a line to itself takes the whole line with it, so that
// templates can be laid out without leaving empty lines behind.
func scan(file, src string) ([]tag, error) {
	var out []tag
	line, from := 1, 0
	text := func(to int) {
		if to > from {
			out = append(out, tag{word: "text", line: line, text: src[from:to]})
			line += strings.Count(src[from:to], "\n")
		}
	}
	for i := 0; i < len(src); {
		n := strings.Index(src[i:], "{{")
		if n < 0 {
			break
		}
		open := i + n
		end, err := closing(src, open)
		if err != nil {
			return nil, &Error{file, line + strings.Count(src[from:open], "\n"), err.Error()}
		}
		// ${{ ... }} belongs to CI files and is left as it is.
		if open > 0 && src[open-1] == '$' {
			i = end
			continue
		}
		t := tag{}
		inner := strings.TrimSpace(src[open+2 : end-2])
		word, rest, _ := strings.Cut(strings.ReplaceAll(inner, "\n", " "), " ")
		start, stop := open, end
		switch {
		case strings.HasPrefix(inner, "#"):
			t.word = "#"
		case word == "if" || word == "else" || word == "end" || word == "for" || word == "include" || word == "raw":
			t.word, t.rest = word, strings.TrimSpace(rest)
		case inner == "":
			return nil, &Error{file, line + strings.Count(src[from:open], "\n"), "the tag is empty"}
		default:
			t.rest = inner
		}
		if t.word != "" {
			start, stop, t.indent, t.alone = wholeLine(src, from, open, end)
		}
		text(start)
		t.line = line + strings.Count(src[start:open], "\n")
		line += strings.Count(src[start:stop], "\n")
		from, i = stop, stop
		if t.word == "raw" {
			at := strings.Index(src[stop:], "{{ end }}")
			if at < 0 {
				return nil, &Error{file, t.line, "{{ raw }} is never closed; it ends at {{ end }}, written exactly so"}
			}
			open = stop + at
			var after int
			start, after, _, _ = wholeLine(src, from, open, open+len("{{ end }}"))
			text(start)
			line += strings.Count(src[start:after], "\n")
			from, i = after, after
			continue
		}
		if t.word != "#" {
			out = append(out, t)
		}
	}
	text(len(src))
	return out, nil
}

// closing finds the end of the tag that opens at i. Braces inside a
// quoted text do not count, except in comments.
func closing(src string, i int) (int, error) {
	j := i + 2
	comment := strings.HasPrefix(strings.TrimLeft(src[j:min(len(src), j+20)], " \t"), "#")
	var quote byte
	for ; j < len(src); j++ {
		c := src[j]
		switch {
		case quote != 0 && c == '\\':
			j++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case !comment && (c == '"' || c == '\''):
			quote = c
		case c == '}' && j+1 < len(src) && src[j+1] == '}':
			return j + 2, nil
		}
	}
	return 0, errors.New("a tag starts with {{ and never ends")
}

// wholeLine widens a tag to its line when there is nothing else on it. It
// never reaches back before from, where the last tag ended.
func wholeLine(src string, from, open, end int) (start, stop int, indent string, alone bool) {
	begin := strings.LastIndexByte(src[:open], '\n') + 1
	if begin < from || strings.TrimSpace(src[begin:open]) != "" {
		return open, end, "", false
	}
	next := strings.IndexByte(src[end:], '\n')
	if next < 0 {
		next = len(src)
	} else {
		next += end + 1
	}
	if strings.TrimSpace(src[end:next]) != "" {
		return open, end, "", false
	}
	return begin, next, src[begin:open], true
}

func (r *reader) expr(t tag, s string) (Expr, error) {
	if s == "" {
		return nil, r.fail(t.line, "{{ %s }} needs an expression", t.word)
	}
	x, err := ParseExpr(s)
	if err != nil {
		return nil, r.fail(t.line, "%v", err)
	}
	return x, nil
}

// body reads nodes up to an else, an end or the end of the file.
func (r *reader) body() ([]node, error) {
	if r.deep++; r.deep > maxNesting {
		return nil, r.fail(r.tags[r.at-1].line, "blocks are nested too deep")
	}
	defer func() { r.deep-- }()
	var out []node
	for r.at < len(r.tags) {
		t := r.tags[r.at]
		if t.word == "else" || t.word == "end" {
			return out, nil
		}
		r.at++
		var n node
		var err error
		switch t.word {
		case "text":
			n = textNode{t.line, t.text}
		case "":
			var x Expr
			x, err = r.expr(t, t.rest)
			n = printNode{t.line, x}
		case "include":
			n, err = r.include(t)
		case "if":
			n, err = r.branch(t)
		case "for":
			n, err = r.loop(t)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (r *reader) include(t tag) (node, error) {
	x, err := r.expr(t, t.rest)
	if err != nil {
		return nil, err
	}
	l, _ := x.(lit)
	s, ok := l.v.(string)
	if !ok {
		return nil, r.fail(t.line, `include wants the name of a part in quotes, such as {{ include "license" }}`)
	}
	return includeNode{t.line, s, t.indent, t.alone}, nil
}

func (r *reader) branch(t tag) (node, error) {
	var n ifNode
	cond, err := r.expr(t, t.rest)
	if err != nil {
		return nil, err
	}
	open := t
	for {
		body, err := r.body()
		if err != nil {
			return nil, err
		}
		n.arms = append(n.arms, arm{t.line, cond, body})
		if r.at == len(r.tags) {
			return nil, r.fail(open.line, "{{ if }} is never closed with {{ end }}")
		}
		last := cond == nil
		t = r.tags[r.at]
		r.at++
		if t.word == "end" {
			return n, nil
		}
		if last {
			return nil, r.fail(t.line, "nothing but {{ end }} can follow {{ else }}")
		}
		cond = nil
		if t.rest != "" {
			rest, ok := strings.CutPrefix(t.rest, "if ")
			if !ok {
				return nil, r.fail(t.line, "{{ else }} stands alone or with an if")
			}
			if cond, err = r.expr(t, rest); err != nil {
				return nil, err
			}
		}
	}
}

func (r *reader) loop(t tag) (node, error) {
	v, x, err := ParseEach(t.rest)
	if err != nil {
		return nil, r.fail(t.line, "%v", err)
	}
	n := forNode{line: t.line, v: v, x: x}
	if n.body, err = r.body(); err != nil {
		return nil, err
	}
	if r.at < len(r.tags) && r.tags[r.at].word == "else" {
		if e := r.tags[r.at]; e.rest != "" {
			return nil, r.fail(e.line, "the {{ else }} of a loop stands alone")
		}
		r.at++
		if n.none, err = r.body(); err != nil {
			return nil, err
		}
	}
	if r.at == len(r.tags) || r.tags[r.at].word != "end" {
		return nil, r.fail(t.line, "{{ for }} is never closed with {{ end }}")
	}
	r.at++
	return n, nil
}

// ParseEach reads "item in items", as loops and file rules write it.
func ParseEach(s string) (string, Expr, error) {
	v, rest, ok := strings.Cut(strings.TrimSpace(s), " in ")
	v = strings.TrimSpace(v)
	if !ok || !IsName(v) {
		return "", nil, errors.New(`a loop is written as "item in items"`)
	}
	x, err := ParseExpr(rest)
	return v, x, err
}
