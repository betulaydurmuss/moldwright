package server

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/betulaydurmuss/moldwright/internal/check"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/report"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/store"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
	"github.com/betulaydurmuss/moldwright/internal/trial"
)

// SourceFile is a file of the mold as the panel shows it.
type SourceFile struct {
	Path     string     `json:"path"`
	Template bool       `json:"template"`
	Binary   bool       `json:"binary,omitempty"`
	Size     int        `json:"size"`
	Text     string     `json:"text"`
	Refs     []tmpl.Ref `json:"refs"`
	When     []string   `json:"when"`
	Each     string     `json:"each,omitempty"`
}

// View is everything the panel shows of a mold but its castings.
type View struct {
	Info        store.Info          `json:"info"`
	Description *schema.Description `json:"description"`
	Files       []SourceFile        `json:"files"`
	Samples     []mold.Sample       `json:"samples"`
	Trials      *trial.Result       `json:"trials"`
	Findings    []check.Finding     `json:"findings"`
}

func (s *Server) view(w http.ResponseWriter, r *http.Request) {
	e := s.entry(w, r.PathValue("id"))
	if e == nil {
		return
	}
	v := View{Info: e.Info, Description: e.Mold.Description, Files: []SourceFile{}, Samples: e.Mold.Samples, Trials: e.Trials, Findings: e.Findings}
	add := func(path string, data []byte, template bool, t *tmpl.Template, scope map[string]string) *SourceFile {
		f := SourceFile{Path: path, Template: template, Binary: mold.Binary(data), Size: len(data), Refs: []tmpl.Ref{}, When: []string{}}
		if !f.Binary {
			f.Text = string(data)
		}
		if t != nil {
			f.Refs = append(f.Refs, t.Uses(scope).Refs...)
		}
		v.Files = append(v.Files, f)
		return &v.Files[len(v.Files)-1]
	}
	for _, f := range e.Mold.Files {
		out := add(mold.FilesDir+"/"+f.Source, f.Data, f.IsTemplate(), f.Template, f.Scope())
		// What rules and the path use has no line in the file.
		more := func(u tmpl.Uses) {
			for _, r := range u.Refs {
				r.Line = 0
				out.Refs = append(out.Refs, r)
			}
		}
		if f.Path != nil {
			more(f.Path.Uses(f.Scope()))
		}
		for _, rule := range f.Rules {
			if rule.When != "" {
				out.When = append(out.When, rule.When)
				more(tmpl.UsesOf(rule.Condition(), nil))
			}
			if _, list := rule.Loop(); list != nil {
				out.Each = rule.Each
				more(tmpl.UsesOf(list, nil))
			}
		}
	}
	for _, p := range e.Mold.Parts {
		add(mold.PartsDir+"/"+p.Name+mold.Suffix, p.Data, true, e.Mold.Included[p.Name], nil)
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	e := s.entry(w, r.PathValue("id"))
	if e == nil {
		return
	}
	format := r.URL.Query().Get("format")
	ext, ctype := "md", "text/markdown; charset=utf-8"
	switch format {
	case report.JSON:
		ext, ctype = "json", "application/json"
	case report.Markdown, "":
		format = report.Markdown
	default:
		writeError(w, http.StatusBadRequest, "format: want markdown or json")
		return
	}
	var buf bytes.Buffer
	if err := report.Findings(&buf, format, e.Mold.Name, e.Findings); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	download(w, e.Mold.Name+"-findings."+ext, ctype, buf.Bytes())
}

// pack sends the files of a mold, which cast without the panel.
func (s *Server) pack(w http.ResponseWriter, r *http.Request) {
	e := s.entry(w, r.PathValue("id"))
	if e == nil {
		return
	}
	var buf bytes.Buffer
	if err := mold.ZipFiles(&buf, e.Mold.Raw); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	download(w, e.Mold.Name+"-"+e.Mold.Version+".zip", "application/zip", buf.Bytes())
}

func download(w http.ResponseWriter, name, ctype string, b []byte) {
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	_, _ = w.Write(b)
}

// upload reads a mold posted as a zip file.
func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	if s.opt.MaxUpload <= 0 {
		writeError(w, http.StatusForbidden, "uploads are turned off")
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, s.opt.MaxUpload))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("the file is larger than %d bytes", s.opt.MaxUpload))
		return
	}
	m, err := mold.Zip(b)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	info, err := s.opt.Set.Add(m, "upload", nil)
	if errors.Is(err, store.ErrFull) {
		writeError(w, http.StatusInsufficientStorage, "no room for more molds; restart moldwright to clear them")
		return
	}
	s.opt.Log.Info("mold uploaded", "name", info.Name, "version", info.Version)
	writeJSON(w, http.StatusCreated, info)
}
