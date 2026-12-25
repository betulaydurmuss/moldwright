package server

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/store"
)

func TestStream(t *testing.T) {
	var set *store.Set
	srv := httptest.NewServer(newServer(t, func(o *Options) { set, o.Heartbeat = o.Set, 20*time.Millisecond }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	lines.Buffer(nil, 1<<20)
	wait := func(prefix string) string {
		for lines.Scan() {
			if strings.HasPrefix(lines.Text(), prefix) {
				return lines.Text()
			}
		}
		t.Fatalf("no %q: %v", prefix, lines.Err())
		return ""
	}
	wait("event: hello")
	wait(": beat")
	m, _ := builtin.Open("static-site")
	if _, err := set.Add(m, "built-in", nil); err != nil {
		t.Fatal(err)
	}
	wait("event: molds")
	if d := wait("data: "); !strings.Contains(d, "static-site") {
		t.Errorf("%s", d)
	}
}
