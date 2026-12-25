// Package store keeps the molds the panel shows, reads folders again when
// they change and tells who listens.
package store

import (
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/betulaydurmuss/moldwright/internal/check"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/trial"
)

// MaxMolds is how many molds are kept at once.
const MaxMolds = 40

// ErrFull says that there is no room for another mold.
var ErrFull = errors.New("too many molds are open")

// Info describes a mold in a list.
type Info struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Title   string    `json:"title"`
	Version string    `json:"version"`
	About   string    `json:"about"`
	Origin  string    `json:"origin"`
	Read    time.Time `json:"read"`
	// Revision counts how often the mold was read again.
	Revision  int    `json:"revision"`
	Questions int    `json:"questions"`
	Files     int    `json:"files"`
	Trials    int    `json:"trials"`
	Failed    int    `json:"failed"`
	Bad       int    `json:"bad"`
	Warn      int    `json:"warn"`
	Info      int    `json:"info"`
	Error     string `json:"error,omitempty"` // of the last try to read it again
}

// Entry is a mold with what was found out about it.
type Entry struct {
	Info     Info
	Mold     *mold.Mold
	Trials   *trial.Result
	Findings []check.Finding

	reload func() (*mold.Mold, error)
}

// Set is the shelf of molds. It is safe for concurrent use.
type Set struct {
	mu      sync.Mutex
	entries []*Entry
	next    int
	subs    map[chan struct{}]bool
	now     func() time.Time
}

// NewSet returns an empty shelf.
func NewSet() *Set { return &Set{subs: map[chan struct{}]bool{}, now: time.Now} }

func examine(m *mold.Mold, origin string) *Entry {
	e := &Entry{Mold: m, Trials: trial.Run(m)}
	e.Findings = check.Run(m, e.Trials)
	title := m.Title
	if title == "" {
		title = m.Name
	}
	e.Info = Info{Name: m.Name, Title: title, Version: m.Version, About: m.About, Origin: origin, Revision: 1,
		Questions: len(m.Questions), Files: len(m.Files), Trials: len(e.Trials.Cases), Failed: e.Trials.Failed}
	for _, f := range e.Findings {
		switch f.Level {
		case check.Bad:
			e.Info.Bad++
		case check.Warn:
			e.Info.Warn++
		default:
			e.Info.Info++
		}
	}
	return e
}

// Add tries a mold out and puts it on the shelf. reload, if there is one,
// reads it again from where it came.
func (s *Set) Add(m *mold.Mold, origin string, reload func() (*mold.Mold, error)) (Info, error) {
	e := examine(m, origin)
	e.reload = reload
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.entries) >= MaxMolds {
		return Info{}, ErrFull
	}
	s.next++
	e.Info.ID = "m" + strconv.Itoa(s.next)
	e.Info.Read = s.now().UTC()
	s.entries = append(s.entries, e)
	s.tell()
	return e.Info, nil
}

// Get returns a mold, nil if there is none with this id.
func (s *Set) Get(id string) *Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.entries {
		if e.Info.ID == id {
			return e
		}
	}
	return nil
}

// Infos lists the molds in the order they came.
func (s *Set) Infos() []Info {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Info, len(s.entries))
	for i, e := range s.entries {
		out[i] = e.Info
	}
	return out
}

// Refresh reads every mold that comes from a folder again and replaces
// those that changed. A mold that cannot be read any more stays as it was,
// with the reason in its Info.
func (s *Set) Refresh() {
	s.mu.Lock()
	entries := slices.Clone(s.entries)
	s.mu.Unlock()
	for _, old := range entries {
		if old.reload == nil {
			continue
		}
		m, err := old.reload()
		var e *Entry
		switch {
		case err != nil && old.Info.Error != err.Error():
			c := *old
			c.Info.Error = err.Error()
			e = &c
		case err == nil && (m.Hash != old.Mold.Hash || old.Info.Error != ""):
			e = examine(m, old.Info.Origin)
			e.reload = old.reload
			e.Info.ID, e.Info.Revision = old.Info.ID, old.Info.Revision+1
		default:
			continue
		}
		s.mu.Lock()
		e.Info.Read = s.now().UTC()
		if i := slices.Index(s.entries, old); i >= 0 {
			s.entries[i] = e
		}
		s.tell()
		s.mu.Unlock()
	}
}

// Subscribe returns a channel that gets a value after changes.
func (s *Set) Subscribe() (<-chan struct{}, func()) {
	c := make(chan struct{}, 1)
	s.mu.Lock()
	s.subs[c] = true
	s.mu.Unlock()
	return c, func() {
		s.mu.Lock()
		delete(s.subs, c)
		s.mu.Unlock()
	}
}

func (s *Set) tell() {
	for c := range s.subs {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}
