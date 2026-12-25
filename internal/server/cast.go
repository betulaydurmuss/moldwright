package server

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/diff"
	"github.com/betulaydurmuss/moldwright/internal/words"
)

const maxAnswers = 1 << 20

func readBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAnswers)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "the answers have to be a JSON object of at most 1 MiB")
		return false
	}
	return true
}

// cast fills a mold in memory and returns every file with its origins.
func (s *Server) cast(w http.ResponseWriter, r *http.Request) {
	e := s.entry(w, r.PathValue("id"))
	var answers map[string]any
	if e == nil || !readBody(w, r, &answers) {
		return
	}
	writeJSON(w, http.StatusOK, cast.Build(e.Mold, answers))
}

func (s *Server) zip(w http.ResponseWriter, r *http.Request) {
	e := s.entry(w, r.PathValue("id"))
	var answers map[string]any
	if e == nil || !readBody(w, r, &answers) {
		return
	}
	folder := e.Mold.Name
	if len(e.Mold.Questions) > 0 {
		if v, ok := answers[e.Mold.Questions[0].Name].(string); ok && cast.CheckPath(words.Slug(v)) == nil {
			folder = words.Slug(v)
		}
	}
	p := cast.Build(e.Mold, answers)
	var buf bytes.Buffer
	if err := cast.Zip(&buf, folder, p, cast.NewLock(e.Mold, p)); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	download(w, folder+".zip", "application/zip", buf.Bytes())
}

// Side is one side of a comparison.
type Side struct {
	Mold    string         `json:"mold"`
	Answers map[string]any `json:"answers"`
}

func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	var q struct{ A, B Side }
	if !readBody(w, r, &q) {
		return
	}
	a := s.entry(w, q.A.Mold)
	if a == nil {
		return
	}
	b := s.entry(w, q.B.Mold)
	if b == nil {
		return
	}
	before, after := cast.Build(a.Mold, q.A.Answers), cast.Build(b.Mold, q.B.Answers)
	writeJSON(w, http.StatusOK, struct {
		Files     []diff.File    `json:"files"`
		ProblemsA []cast.Problem `json:"problemsA"`
		ProblemsB []cast.Problem `json:"problemsB"`
	}{diff.Projects(before, after), before.Problems, after.Problems})
}
