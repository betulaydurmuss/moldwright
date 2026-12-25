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
