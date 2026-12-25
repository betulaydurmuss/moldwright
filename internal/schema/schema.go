// Package schema is the description of a mold, mold.json: the questions it
// asks, with their types and limits, and the rules for its files. It also
// turns raw answers into the values templates work with.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/tmpl"
)

// Types of questions.
const (
	Text    = "text"
	Number  = "number"
	Bool    = "bool"
	Choice  = "choice"
	Choices = "choices"
	List    = "list"
	Records = "records"
)

// Limits of a description.
const (
	maxQuestions = 200
	maxItems     = 1000
	maxLength    = 20_000
)

// Option is one of the texts a choice offers. In JSON a plain text is
// enough.
type Option struct {
	Value string `json:"value"`
	Title string `json:"title,omitempty"`
}

// UnmarshalJSON reads "mit" or {"value": "mit", "title": "MIT License"}.
func (o *Option) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &o.Value)
	}
	type plain Option
	return strict(b, (*plain)(o))
}

// Question is a value the mold needs.
type Question struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Title    string   `json:"title,omitempty"`
	Help     string   `json:"help,omitempty"`
	Default  any      `json:"default,omitempty"`
	Required bool     `json:"required,omitempty"`
	Options  []Option `json:"options,omitempty"`
	// Pattern is a regular expression the whole text, or every text of a
	// list, has to match; Hint says in words what it wants.
	Pattern string `json:"pattern,omitempty"`
	Hint    string `json:"hint,omitempty"`
	// Min and Max bound a number, the length of a text or the size of a
	// list.
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	Multiline bool     `json:"multiline,omitempty"`
	// When is an expression over earlier questions; the question is only
	// asked when it holds.
	When string `json:"when,omitempty"`
	// Computed is a template over earlier questions. Such a value is never
	// asked for.
	Computed string `json:"computed,omitempty"`
	// Fields are the questions of each record.
	Fields []Question `json:"fields,omitempty"`

	when     tmpl.Expr
	computed *tmpl.Template
	preset   *tmpl.Template // a default that is a template
	pattern  *regexp.Regexp
}

// Rule says what happens to the files its glob matches.
type Rule struct {
	Match string `json:"match"`
	// When is an expression; the files are only written when it holds.
	When string `json:"when,omitempty"`
	// Each writes a file once per item: "service in services".
	Each string `json:"each,omitempty"`
	// As is a template of the path to write to.
	As string `json:"as,omitempty"`
	// Executable sets the execute bits.
	Executable bool `json:"executable,omitempty"`

	when     tmpl.Expr
	eachVar  string
	eachList tmpl.Expr
}

// Description is mold.json.
type Description struct {
	Name      string     `json:"name"`
	Version   string     `json:"version"`
	Title     string     `json:"title,omitempty"`
	About     string     `json:"about,omitempty"`
	Questions []Question `json:"questions"`
	Files     []Rule     `json:"files,omitempty"`
	// Next is a template of what to tell after the project is written.
	Next string `json:"next,omitempty"`
}

var (
	nameShape    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	versionShape = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

func strict(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.New("something follows after the end of the JSON value")
	}
	return nil
}

// Parse reads and checks a description. All that is wrong with it is told
// at once.
func Parse(b []byte) (*Description, error) {
	var d Description
	if err := strict(b, &d); err != nil {
		var syn *json.SyntaxError
		if errors.As(err, &syn) {
			return nil, fmt.Errorf("line %d: %w", 1+bytes.Count(b[:min(int(syn.Offset), len(b))], []byte("\n")), err)
		}
		return nil, errors.New(strings.TrimPrefix(err.Error(), "json: "))
	}
	return &d, errors.Join(d.prepare()...)
}

func (d *Description) prepare() []error {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	if !nameShape.MatchString(d.Name) {
		fail("name %q: use small letters, digits and dashes", d.Name)
	}
	if !versionShape.MatchString(d.Version) {
		fail("version %q: write it as 1.2.3", d.Version)
	}
	if len(d.Questions) > maxQuestions {
		fail("%d questions are too many; the limit is %d", len(d.Questions), maxQuestions)
	}
	errs = append(errs, prepareAll(d.Questions, "", false)...)
	for i := range d.Files {
		if err := d.Files[i].prepare(); err != nil {
			fail("files %q: %w", d.Files[i].Match, err)
		}
	}
	return errs
}

func prepareAll(qs []Question, inside string, nested bool) []error {
	var errs []error
	seen := map[string]bool{}
	for i := range qs {
		q := &qs[i]
		where := "question " + inside + q.Name
		if seen[q.Name] {
			errs = append(errs, fmt.Errorf("%s: asked twice", where))
		}
		seen[q.Name] = true
		if err := q.prepare(nested); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", where, err))
		}
		if q.Type == Records {
			errs = append(errs, prepareAll(q.Fields, inside+q.Name+".", true)...)
		}
	}
	return errs
}

func (q *Question) prepare(nested bool) error {
	if !tmpl.IsName(q.Name) {
		return errors.New("a name is made of letters, digits and _, and is no word of the template language")
	}
	switch q.Type {
	case Text, Number, Bool, List:
	case Choice, Choices:
		if err := q.checkOptions(); err != nil {
			return err
		}
	case Records:
		if nested {
			return errors.New("records cannot hold records")
		}
		if len(q.Fields) == 0 {
			return errors.New("records need fields")
		}
	default:
		return fmt.Errorf("type %q: use text, number, bool, choice, choices, list or records", q.Type)
	}
	if q.Type != Records && len(q.Fields) > 0 {
		return errors.New("only records have fields")
	}
	if q.Type != Choice && q.Type != Choices && len(q.Options) > 0 {
		return errors.New("only choice and choices have options")
	}
	if nested && (q.When != "" || q.Computed != "") {
		return errors.New("a field of a record has no when and is not computed")
	}
	if q.Min != nil && q.Max != nil && *q.Min > *q.Max {
		return errors.New("min is larger than max")
	}
	return q.compile()
}

func (q *Question) checkOptions() error {
	if len(q.Options) == 0 {
		return errors.New("a choice needs options")
	}
	seen := map[string]bool{}
	for _, o := range q.Options {
		if o.Value == "" || seen[o.Value] {
			return fmt.Errorf("option %q is empty or there twice", o.Value)
		}
		seen[o.Value] = true
	}
	return nil
}

func (q *Question) compile() (err error) {
	if q.Pattern != "" {
		if q.Type != Text && q.Type != List {
			return errors.New("a pattern is for text and lists")
		}
		if q.pattern, err = regexp.Compile(`^(?:` + q.Pattern + `)$`); err != nil {
			return fmt.Errorf("pattern: %w", err)
		}
	}
	if q.When != "" {
		if q.when, err = tmpl.ParseExpr(q.When); err != nil {
			return fmt.Errorf("when: %w", err)
		}
	}
	if q.Computed != "" {
		if q.Type != Text {
			return errors.New("only text can be computed")
		}
		if q.computed, err = tmpl.Parse("computed", q.Computed); err != nil {
			return err
		}
	}
	if s, ok := q.Default.(string); ok && q.Type == Text && strings.Contains(s, "{{") {
		if q.preset, err = tmpl.Parse("default", s); err != nil {
			return err
		}
	}
	return nil
}

func (r *Rule) prepare() (err error) {
	if r.Match == "" {
		return errors.New("match is missing")
	}
	if r.When != "" {
		if r.when, err = tmpl.ParseExpr(r.When); err != nil {
			return fmt.Errorf("when: %w", err)
		}
	}
	if r.Each != "" {
		if r.eachVar, r.eachList, err = tmpl.ParseEach(r.Each); err != nil {
			return fmt.Errorf("each: %w", err)
		}
	}
	return nil
}

// Condition returns the parsed when, nil if there is none.
func (r *Rule) Condition() tmpl.Expr { return r.when }

// Loop returns the variable and list of each; the name is empty if there
// is none.
func (r *Rule) Loop() (string, tmpl.Expr) { return r.eachVar, r.eachList }

// Question finds a question by name.
func (d *Description) Question(name string) *Question {
	for i := range d.Questions {
		if d.Questions[i].Name == name {
			return &d.Questions[i]
		}
	}
	return nil
}

// Offers tells whether a choice has an option with this value.
func (q *Question) Offers(v string) bool {
	for _, o := range q.Options {
		if o.Value == v {
			return true
		}
	}
	return false
}

// Label is the title of a question, or its name.
func (q *Question) Label() string {
	if q.Title != "" {
		return q.Title
	}
	return q.Name
}

// Uses lists the questions the when, the default and the computed value
// refer to.
func (q *Question) Uses() []tmpl.Uses {
	var out []tmpl.Uses
	if q.when != nil {
		out = append(out, tmpl.UsesOf(q.when, nil))
	}
	for _, t := range []*tmpl.Template{q.computed, q.preset} {
		if t != nil {
			out = append(out, t.Uses(nil))
		}
	}
	return out
}
