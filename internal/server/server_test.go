package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/store"
)

func newServer(t *testing.T, change func(*Options)) *Server {
	t.Helper()
	set := store.NewSet()
	for _, n := range []string{"go-service", builtin.Draft} {
		m, err := builtin.Open(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := set.Add(m, "built-in", nil); err != nil {
			t.Fatal(err)
		}
	}
	opt := Options{Set: set, MaxUpload: 1 << 20, Meta: Meta{Version: "test"}}
	if change != nil {
		change(&opt)
	}
	return New(opt)
}

func do(s http.Handler, method, target, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = "127.0.0.1:8773"
	for i := 0; i < len(headers); i += 2 {
		if headers[i] == "Host" {
			r.Host = headers[i+1]
			continue
		}
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func into(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("%d %.200s: %v", w.Code, w.Body.String(), err)
	}
}

func TestPageAndHeaders(t *testing.T) {
	s := newServer(t, nil)
	w := do(s, "GET", "/", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "moldwright") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	if w := do(s, "GET", "/healthz", ""); w.Body.String() != "ok\n" {
		t.Error("healthz")
	}
	var meta struct {
		Version string
		Uploads bool
		Molds   []store.Info
	}
	into(t, do(s, "GET", "/api/meta", ""), &meta)
	if meta.Version != "test" || !meta.Uploads || len(meta.Molds) != 2 || meta.Molds[1].Bad == 0 {
		t.Errorf("%+v", meta)
	}
	for _, p := range []string{"/api/checks", "/api/filters", "/api/molds"} {
		if w := do(s, "GET", p, ""); w.Code != 200 || !json.Valid(w.Body.Bytes()) || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}

func TestToken(t *testing.T) {
	s := newServer(t, func(o *Options) { o.Token = "hush" })
	for _, x := range []struct {
		target, auth string
		want         int
	}{{"/api/meta", "", 401}, {"/api/meta?token=no", "", 401}, {"/api/meta?token=hush", "", 200}, {"/api/meta", "Bearer hush", 200}, {"/", "", 200}} {
		if w := do(s, "GET", x.target, "", "Authorization", x.auth, "Host", "panel.example"); w.Code != x.want {
			t.Errorf("%s %s: %d", x.target, x.auth, w.Code)
		}
	}
}

// Other sites must not reach a panel without a token, neither by pointing
// a name of theirs at it nor by posting to it.
func TestOtherSites(t *testing.T) {
	s := newServer(t, nil)
	for host, want := range map[string]int{"localhost:8773": 200, "[::1]:8773": 200, "127.0.0.1": 200, "evil.example:8773": 403, "192.0.2.1:8773": 403} {
		if w := do(s, "GET", "/api/meta", "", "Host", host); w.Code != want {
			t.Errorf("%s: %d", host, w.Code)
		}
	}
	if w := do(s, "POST", "/api/molds/m1/cast", "{}", "Sec-Fetch-Site", "cross-site"); w.Code != 403 {
		t.Errorf("cross-site post: %d", w.Code)
	}
	if w := do(s, "POST", "/api/molds/m1/cast", "{}", "Sec-Fetch-Site", "same-origin"); w.Code != 200 {
		t.Errorf("own post: %d", w.Code)
	}
}
