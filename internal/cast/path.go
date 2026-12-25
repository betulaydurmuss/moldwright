package cast

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// devices are names Windows keeps for itself, with any extension.
var devices = map[string]bool{"con": true, "prn": true, "aux": true, "nul": true, "conin$": true, "conout$": true}

func init() {
	for _, n := range "123456789" {
		devices["com"+string(n)] = true
		devices["lpt"+string(n)] = true
	}
}

// CheckPath refuses a path that leaves the project, that some system
// cannot store, or that would change how git behaves: a file in .git can
// be a program that runs on the next commit.
func CheckPath(p string) error {
	switch {
	case p == "":
		return errors.New("the path is empty")
	case strings.HasPrefix(p, "/"):
		return fmt.Errorf("%q starts at the root", p)
	case len(p) > 240:
		return fmt.Errorf("%.40q... is longer than 240 bytes", p)
	case !utf8.ValidString(p):
		return errors.New("the path is not valid UTF-8")
	case strings.EqualFold(p, LockFile):
		return fmt.Errorf("%s belongs to moldwright", LockFile)
	}
	for _, r := range p {
		if strings.ContainsRune(`\:*?"<>|`, r) || unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return fmt.Errorf("%q holds %q, which is not allowed in file names everywhere", p, r)
		}
	}
	for _, s := range strings.Split(p, "/") {
		low := strings.ToLower(s)
		stem, _, _ := strings.Cut(low, ".")
		switch {
		case s == "":
			return fmt.Errorf("%q has a part without a name", p)
		case s == "." || s == "..":
			return fmt.Errorf("%q leaves its folder", p)
		case low == ".git" || low == "git~1":
			return fmt.Errorf("%q reaches into .git", p)
		case strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") || strings.HasPrefix(s, " "):
			return fmt.Errorf("%q has a name with a dot or space at its end", p)
		case devices[strings.TrimRight(stem, " ")]:
			return fmt.Errorf("%q uses a name Windows keeps for itself", p)
		}
	}
	return nil
}
