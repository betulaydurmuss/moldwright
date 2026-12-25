package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/logging"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/server"
	"github.com/betulaydurmuss/moldwright/internal/store"
)

func init() {
	register(command{"serve", "work on molds in the browser", serveCmd})
}

func serveCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("serve", stderr, "[mold...]")
	addr := fs.String("addr", "127.0.0.1:8773", "panel listen address")
	listenAny := fs.Bool("listen-any", false, "permit a panel address other than loopback")
	token := fs.String("token", os.Getenv("MOLDWRIGHT_TOKEN"), "API token (default $MOLDWRIGHT_TOKEN)")
	demoMode := fs.Bool("demo", false, "open the built-in molds and a draft with mistakes")
	watch := fs.Duration("watch", time.Second, "how often to look for changes in mold folders (0 turns it off)")
	maxUpload := fs.Int64("max-upload", 32<<20, "largest zip the panel may upload, in bytes (0 turns uploads off)")
	logFormat := fs.String("log-format", "text", "log format: text or json")
	logLevel := fs.String("log-level", "info", "log level")
	if err := fs.read(args); err != nil {
		return err
	}
	if err := checkListen(*addr, *listenAny); err != nil {
		return err
	}
	if *listenAny && *token == "" {
		return errors.New("-listen-any needs -token (or $MOLDWRIGHT_TOKEN): molds show how you work")
	}
	if *watch != 0 && *watch < 100*time.Millisecond {
		return errors.New("-watch: use at least 100ms, or 0 for never")
	}
	log, err := logging.New(stderr, *logFormat, *logLevel)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	set := store.NewSet()
	names, mode := fs.args, "molds"
	if len(names) == 0 {
		names = builtin.Names
	}
	if *demoMode {
		names, mode = slices.Concat(builtin.Names, []string{builtin.Draft}, fs.args), "demo"
	}
	for _, name := range names {
		m, err := openMold(name)
		if err != nil {
			return err
		}
		origin, reload := "built-in", (func() (*mold.Mold, error))(nil)
		if info, err := os.Stat(name); err == nil && info.IsDir() {
			origin, reload = name, func() (*mold.Mold, error) { return mold.Open(name) }
		} else if err == nil {
			origin = name
		}
		if _, err := set.Add(m, origin, reload); err != nil {
			return err
		}
	}
	if *watch > 0 {
		go refresh(ctx, set, *watch)
	}

	srv := &http.Server{
		Handler: server.New(server.Options{
			Set: set, Log: log, Token: *token, MaxUpload: *maxUpload,
			Meta: server.Meta{Version: version, Started: time.Now().UTC(), Mode: mode},
		}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	link := panelURL(ln.Addr().String(), *token)
	log.Info("panel", "url", link, "molds", len(set.Infos()), "mode", mode)
	fmt.Fprintf(stdout, "panel: %s\n", link)
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err = <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

func refresh(ctx context.Context, set *store.Set, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			set.Refresh()
		}
	}
}

// checkListen refuses an address outside loopback unless allowed.
func checkListen(addr string, anyAddr bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen address %q: %w", addr, err)
	}
	if anyAddr || strings.EqualFold(host, "localhost") {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("refusing to listen on %q: use a loopback address or pass -listen-any", addr)
}

func panelURL(addr, token string) string {
	u := url.URL{Scheme: "http", Host: addr, Path: "/"}
	if token != "" {
		u.RawQuery = url.Values{"token": {token}}.Encode()
	}
	return u.String()
}
