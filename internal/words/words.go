// Package words takes names apart into words and puts them back together
// the way code, files and people write them.
package words

import (
	"strings"
	"unicode"
)

// Split cuts a name into its words: at anything that is no letter or
// digit, where a capital follows a small letter, and before the last
// capital of a run ("HTTPServer" is "HTTP" and "Server").
func Split(s string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = nil
		}
	}
	rs := []rune(s)
	for i, r := range rs {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && len(cur) > 0 {
			prev := cur[len(cur)-1]
			next := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if !unicode.IsUpper(prev) || next {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

// Kebab writes my-first-name.
func Kebab(s string) string { return strings.ToLower(strings.Join(Split(s), "-")) }

// Snake writes my_first_name.
func Snake(s string) string { return strings.ToLower(strings.Join(Split(s), "_")) }

// Constant writes MY_FIRST_NAME.
func Constant(s string) string { return strings.ToUpper(strings.Join(Split(s), "_")) }

// Pascal writes MyFirstName.
func Pascal(s string) string {
	var b strings.Builder
	for _, w := range Split(s) {
		b.WriteString(capital(strings.ToLower(w)))
	}
	return b.String()
}

// Camel writes myFirstName.
func Camel(s string) string {
	var b strings.Builder
	for i, w := range Split(s) {
		if w = strings.ToLower(w); i > 0 {
			w = capital(w)
		}
		b.WriteString(w)
	}
	return b.String()
}

// Title writes My First Name and leaves words that are all capitals.
func Title(s string) string {
	ws := Split(s)
	for i, w := range ws {
		if len(w) == 1 || w != strings.ToUpper(w) {
			ws[i] = capital(strings.ToLower(w))
		}
	}
	return strings.Join(ws, " ")
}

func capital(w string) string {
	rs := []rune(w)
	if len(rs) == 0 {
		return w
	}
	rs[0] = unicode.ToUpper(rs[0])
	return string(rs)
}
