package build

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// examples/net/site.oro ANSWERS WHAT A SERVER ANSWERS (targets/go/net/http/httptest.oro; golib-http-2026-12-22): the same paths are asked of Go's file server
// over a connection of 127.0.0.1, whose answers are the program's lines.
func TestSiteAnswersAsAServerWould(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe, www := filepath.Join(dir, "site.exe"), filepath.Join(dir, "www")
	if err := run("../../targets", "../../examples/net/site.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	for name, text := range map[string]string{"index.html": "<p>one", "a.txt": "text", "b.css": "p{}", "d/x.bin": "\x00\x01\x02", "d e/z": "", "s/index.html": "<html>"} {
		p := filepath.Join(www, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := httptest.NewServer(http.FileServer(http.Dir(www)))
	defer s.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	paths := []string{"/", "/index.html", "/a.txt", "/b.css", "/d/", "/d", "/d/x.bin", "/d%20e/z", "/s/", "/s/index.html", "/../a.txt", "/a.txt?q=1", "/none", "/a.txt/"}
	asked := func(paths []string) (want string, status int) {
		for _, p := range paths {
			if u, err := url.ParseRequestURI(p); err != nil || strings.ContainsAny(p, " \t") || !strings.HasPrefix(p, "/") {
				want, status = want+fmt.Sprintf("no path: %q\n", p), 1
				continue
			} else {
				_ = u
			}
			a, err := client.Get(s.URL + p)
			if err != nil {
				t.Fatal(err)
			}
			n, _ := io.Copy(io.Discard, a.Body)
			a.Body.Close()
			want += fmt.Sprintf("%d  %d  %s  %s", a.StatusCode, n, a.Header.Get("Content-Type"), p)
			if to := a.Header.Get("Location"); to != "" {
				want += " -> " + to
			}
			want += "\n"
			if a.StatusCode >= 400 {
				status = 1
			}
		}
		return want, status
	}
	for _, ps := range [][]string{paths, paths[:4], nil, {"a.txt", "/a b", "/%zz"}} {
		want, code := asked(ps)
		in := strings.Join(ps, "\n")
		out, errs, status := ranFor(t, exe, in, www)
		if out != want || status != code {
			t.Errorf("status %d, want %d (stderr %q)", status, code, errs)
			g, w := bufio.NewScanner(strings.NewReader(out)), bufio.NewScanner(strings.NewReader(want))
			for w.Scan() {
				if g.Scan(); g.Text() != w.Text() {
					t.Errorf("  %q\nwant %q", g.Text(), w.Text())
				}
			}
		}
	}
	if _, _, status := ranFor(t, exe, ""); status != 2 {
		t.Errorf("no directory: status %d, want 2", status)
	}
}
