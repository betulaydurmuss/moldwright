package tmpl

import (
	"errors"
	"fmt"
	"strconv"
)

// Expr is a parsed expression.
type Expr interface{}

type (
	lit    struct{ v any }
	name   struct{ s string }
	member struct {
		x Expr
		s string
	}
	call struct {
		x    Expr
		f    string
		args []Expr
	}
	list   struct{ xs []Expr }
	unary  struct{ x Expr }
	binary struct {
		op   string
		l, r Expr
	}
)

const maxNesting = 100

type parser struct {
	toks  []token
	at    int
	depth int
}

// ParseExpr reads a whole expression, such as the "when" of a rule.
func ParseExpr(s string) (Expr, error) {
	toks, err := lex(s)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	x, err := p.expr()
	if err != nil {
		return nil, err
	}
	return x, p.done()
}

func (p *parser) peek() token { return p.toks[p.at] }

func (p *parser) next() token {
	t := p.toks[p.at]
	if t.kind != "end" {
		p.at++
	}
	return t
}

func (p *parser) op(ops ...string) (string, bool) {
	t := p.peek()
	for _, o := range ops {
		if t.kind == "op" && t.text == o || t.kind == "name" && t.text == o {
			p.at++
			return o, true
		}
	}
	return "", false
}

func (p *parser) done() error {
	if t := p.peek(); t.kind != "end" {
		return fmt.Errorf("%q is left over", t.text)
	}
	return nil
}

func (p *parser) expr() (Expr, error) {
	if p.depth++; p.depth > maxNesting {
		return nil, errors.New("the expression is nested too deep")
	}
	defer func() { p.depth-- }()
	return p.chain([]string{"or"}, func() (Expr, error) { return p.chain([]string{"and"}, p.not) })
}

// chain reads operands joined by operators of the same strength.
func (p *parser) chain(ops []string, operand func() (Expr, error)) (Expr, error) {
	l, err := operand()
	for err == nil {
		op, ok := p.op(ops...)
		if !ok {
			return l, nil
		}
		var r Expr
		if r, err = operand(); err == nil {
			l = binary{op, l, r}
		}
	}
	return nil, err
}

func (p *parser) not() (Expr, error) {
	if _, ok := p.op("not"); ok {
		if p.depth++; p.depth > maxNesting {
			return nil, errors.New("the expression is nested too deep")
		}
		defer func() { p.depth-- }()
		x, err := p.not()
		return unary{x}, err
	}
	return p.compare()
}

func (p *parser) compare() (Expr, error) {
	l, err := p.sum()
	if err != nil {
		return nil, err
	}
	op, ok := p.op("==", "!=", "<=", ">=", "<", ">", "in")
	if !ok {
		return l, nil
	}
	r, err := p.sum()
	return binary{op, l, r}, err
}

func (p *parser) sum() (Expr, error) { return p.chain([]string{"+", "-"}, p.pipe) }

// pipe reads filters: x | kebab | default("a").
func (p *parser) pipe() (Expr, error) {
	x, err := p.postfix()
	if err != nil {
		return nil, err
	}
	for {
		if _, ok := p.op("|"); !ok {
			return x, nil
		}
		t := p.next()
		if t.kind != "name" {
			return nil, errors.New("the name of a filter must follow |")
		}
		var args []Expr
		if _, ok := p.op("("); ok {
			if args, err = p.args(")"); err != nil {
				return nil, err
			}
		}
		if err := knownFilter(t.text, len(args)); err != nil {
			return nil, err
		}
		x = call{x, t.text, args}
	}
}

func (p *parser) args(closing string) ([]Expr, error) {
	var out []Expr
	if _, ok := p.op(closing); ok {
		return nil, nil
	}
	for {
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		out = append(out, x)
		if _, ok := p.op(closing); ok {
			return out, nil
		}
		if _, ok := p.op(","); !ok {
			return nil, fmt.Errorf("a comma or %q is missing", closing)
		}
	}
}

func (p *parser) postfix() (Expr, error) {
	x, err := p.primary()
	for err == nil {
		if _, ok := p.op("."); !ok {
			return x, nil
		}
		t := p.next()
		if t.kind != "name" {
			return nil, errors.New("a name must follow the dot")
		}
		x = member{x, t.text}
	}
	return nil, err
}

func (p *parser) primary() (Expr, error) {
	t := p.next()
	switch {
	case t.kind == "text":
		return lit{t.text}, nil
	case t.kind == "number":
		f, err := strconv.ParseFloat(t.text, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is no number", t.text)
		}
		return lit{f}, nil
	case t.kind == "name" && (t.text == "true" || t.text == "false"):
		return lit{t.text == "true"}, nil
	case t.kind == "name" && reserved[t.text] && t.text != "loop":
		return nil, fmt.Errorf("%q cannot stand here", t.text)
	case t.kind == "name":
		return name{t.text}, nil
	case t.kind == "op" && t.text == "(":
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, ok := p.op(")"); !ok {
			return nil, errors.New("a ) is missing")
		}
		return x, nil
	case t.kind == "op" && t.text == "[":
		xs, err := p.args("]")
		return list{xs}, err
	case t.kind == "end":
		return nil, errors.New("the expression ends too early")
	}
	return nil, fmt.Errorf("%q cannot stand here", t.text)
}
