package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

// The page, and the Alpine and Tailwind builds it loads (vendored, so the
// panel works with no network: web/LICENSES.md).
var (
	assets    = mustSub("web")
	indexHTML = mustRead("web/index.html")
)

func mustSub(dir string) fs.FS {
	sub, err := fs.Sub(webFS, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func mustRead(name string) []byte {
	b, err := webFS.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return b
}

// handler is the control panel.
func (p *Proxy) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServerFS(assets)))
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, p.State()) })
	mux.HandleFunc("/api/log", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Disposition", `attachment; filename="micom-tap.jsonl"`)
		enc := json.NewEncoder(w)
		for _, e := range p.hub.Recent() {
			enc.Encode(e)
		}
	})
	mux.HandleFunc("/api/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !sameOrigin(r) {
			http.Error(w, "POST from this page only", http.StatusForbidden)
			return
		}
		var req SendRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f, err := p.Send(req)
		if err != nil {
			status := http.StatusInternalServerError
			var se *sendError
			if errors.As(err, &se) {
				status = se.status
			}
			http.Error(w, err.Error(), status)
			return
		}
		writeJSON(w, map[string]string{"sent": fmt.Sprintf("%x", f.Encode())})
	})
	mux.HandleFunc("/api/policy", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, p.pol.State())
			return
		}
		if !sameOrigin(r) {
			http.Error(w, "cross-origin request refused", http.StatusForbidden)
			return
		}
		var c PolicyChange
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := p.pol.Apply(c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		st := p.pol.State()
		p.logf("policy: %s block dangerous=%v known=%v unknown=%v, %d override(s)", st.Preset, st.BlockDangerous, st.BlockKnown, st.BlockUnknown, len(st.Overrides))
		p.hub.Publish("policy", st)
		writeJSON(w, st)
	})
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no streaming", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		ch, done := p.hub.Subscribe()
		defer done()
		fmt.Fprint(w, ": hello\n\n")
		fl.Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case m := <-ch:
				w.Write(m)
				// Batch what is already waiting into one flush.
				for n := len(ch); n > 0; n-- {
					w.Write(<-ch)
				}
				fl.Flush()
			}
		}
	})
	return guardHost(mux)
}

// serveWeb runs the control panel until ctx ends.
func (p *Proxy) serveWeb(ctx context.Context, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: p.handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for n := 0; ; n++ {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				p.hub.Publish("status", p.Status())
				if n%5 == 4 { // a page that lost events catches up
					p.hub.Publish("state", p.State())
				}
			}
		}
	}()
	go func() { <-ctx.Done(); srv.Close() }()
	p.logf("panel: http://%s/", ln.Addr())
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// guardHost answers only requests addressed by an IP or localhost, so a
// page that rebinds its own name to this machine cannot read or drive it.
func guardHost(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		host = strings.Trim(host, "[]")
		if net.ParseIP(host) == nil && host != "localhost" {
			http.Error(w, "address the panel by IP or localhost", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// sameOrigin refuses a write from a page of another site: this panel can
// let writes through to a car. A browser sends Origin on a cross-site POST;
// a script that sends none (curl) is the user's own.
func sameOrigin(r *http.Request) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		return false
	}
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host == r.Host
}
