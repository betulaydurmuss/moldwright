package tmpl

import (
	"fmt"
	"strconv"
	"strings"
)

type token struct {
	kind string // name, text, number, op, end
	text string
}

// ops are the operators, longest first.
var ops = []string{"==", "!=", "<=", ">=", "<", ">", "|", "(", ")", "[", "]", ",", ".", "+", "-"}

// lex cuts the inside of a tag into tokens.
func lex(s string) ([]token, error) {
	var out []token
next:
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case letter(c):
			j := i
			for j < len(s) && (letter(s[j]) || digit(s[j])) {
				j++
			}
			out = append(out, token{"name", s[i:j]})
			i = j
		case digit(c):
			j := i
			for j < len(s) && (digit(s[j]) || s[j] == '.' && j+1 < len(s) && digit(s[j+1])) {
				j++
			}
			out = append(out, token{"number", s[i:j]})
			i = j
		case c == '"' || c == '\'':
			text, n, err := quoted(s[i:])
			if err != nil {
				return nil, err
			}
			out = append(out, token{"text", text})
			i += n
		default:
			for _, op := range ops {
				if strings.HasPrefix(s[i:], op) {
					out = append(out, token{"op", op})
					i += len(op)
					continue next
				}
			}
			r := []rune(s[i:])[0]
			return nil, fmt.Errorf("%s has no meaning here", strconv.Quote(string(r)))
		}
	}
	return append(out, token{kind: "end"}), nil
}

// quoted reads a text in single or double quotes and returns how many
// bytes it took.
func quoted(s string) (string, int, error) {
	q := s[0]
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		switch c := s[i]; {
		case c == q:
			return b.String(), i + 1, nil
		case c == '\\' && i+1 < len(s):
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '\\', '"', '\'':
				b.WriteByte(s[i])
			default:
				return "", 0, fmt.Errorf(`\%c is no escape; there are \n, \t, \\, \" and \'`, s[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", 0, fmt.Errorf("a text starts with %c and never ends", q)
}

func letter(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func digit(c byte) bool  { return c >= '0' && c <= '9' }

// IsName tells whether s can name a question, a list item or a part.
func IsName(s string) bool {
	if s == "" || !letter(s[0]) || reserved[s] {
		return false
	}
	for i := range len(s) {
		if !letter(s[i]) && !digit(s[i]) {
			return false
		}
	}
	return true
}

// reserved words cannot be names.
var reserved = map[string]bool{
	"if": true, "else": true, "end": true, "for": true, "in": true, "include": true, "raw": true,
	"and": true, "or": true, "not": true, "true": true, "false": true, "loop": true,
}
