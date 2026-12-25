package words

import "strings"

// folds lists letters of European alphabets with the plain letters people
// write for them where only ASCII is allowed.
var folds = strings.NewReplacer(
	"ä", "a", "à", "a", "á", "a", "â", "a", "ã", "a", "å", "a", "ą", "a", "ă", "a",
	"Ä", "A", "À", "A", "Á", "A", "Â", "A", "Ã", "A", "Å", "A", "Ą", "A", "Ă", "A",
	"ç", "c", "ć", "c", "č", "c", "Ç", "C", "Ć", "C", "Č", "C",
	"ď", "d", "đ", "d", "Ď", "D", "Đ", "D",
	"è", "e", "é", "e", "ê", "e", "ë", "e", "ę", "e", "ě", "e",
	"È", "E", "É", "E", "Ê", "E", "Ë", "E", "Ę", "E", "Ě", "E",
	"ğ", "g", "Ğ", "G",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ı", "i",
	"Ì", "I", "Í", "I", "Î", "I", "Ï", "I", "İ", "I",
	"ł", "l", "Ł", "L",
	"ñ", "n", "ń", "n", "ň", "n", "Ñ", "N", "Ń", "N", "Ň", "N",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ő", "o",
	"Ò", "O", "Ó", "O", "Ô", "O", "Õ", "O", "Ö", "O", "Ø", "O", "Ő", "O",
	"ř", "r", "Ř", "R",
	"ś", "s", "š", "s", "ş", "s", "ș", "s", "Ś", "S", "Š", "S", "Ş", "S", "Ș", "S",
	"ť", "t", "ț", "t", "Ť", "T", "Ț", "T",
	"ù", "u", "ú", "u", "û", "u", "ü", "u", "ů", "u", "ű", "u",
	"Ù", "U", "Ú", "U", "Û", "U", "Ü", "U", "Ů", "U", "Ű", "U",
	"ý", "y", "ÿ", "y", "Ý", "Y",
	"ź", "z", "ż", "z", "ž", "z", "Ź", "Z", "Ż", "Z", "Ž", "Z",
	"æ", "ae", "Æ", "Ae", "œ", "oe", "Œ", "Oe", "ß", "ss", "þ", "th", "ð", "d",
)

// ASCII replaces accented letters by plain ones and drops what is left
// outside ASCII.
func ASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if r > 126 {
			return -1
		}
		return r
	}, folds.Replace(s))
}

// Slug writes a name that is safe in addresses and file names.
func Slug(s string) string { return Kebab(ASCII(s)) }

// Plural gives the usual English plural of a word, keeping its case.
func Plural(s string) string {
	low := strings.ToLower(s)
	end := func(xs ...string) bool {
		for _, x := range xs {
			if strings.HasSuffix(low, x) {
				return true
			}
		}
		return false
	}
	switch {
	case s == "":
		return ""
	case end("s", "x", "z", "ch", "sh"):
		return s + "es"
	case end("y") && !end("ay", "ey", "iy", "oy", "uy") && len(s) > 1:
		return s[:len(s)-1] + "ies"
	}
	return s + "s"
}
