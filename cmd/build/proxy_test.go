package build

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// examples/net/proxy.oro ANSWERS AS GO'S REVERSE PROXY (targets/go/net/http/httputil.oro; golib-http-2026-12-22): the same requests are sent through the
// program and through the same term over Go's handlers, both before one server, which says back what it was sent. A target that is not
// there, one that is slow and a body too long are Go's answers too. Everything is on 127.0.0.1.
func TestProxyAnswersAsGosDoes(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "proxy.exe")
	if err := run("../../targets", "../../examples/net/proxy.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	behind := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/base/slow" {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		}
		b, err := io.ReadAll(r.Body)
		w.Header().Set("X-Seen", r.Header.Get("X-Forwarded-For"))
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprintf(w, "%s %s length %d %q %v", r.Method, r.URL, r.ContentLength, b, err)
	}))
	defer behind.Close()
	const wait, most = 200 * time.Millisecond, 10
	start := func(target string) string {
		cmd := program(exe, "-a", "127.0.0.1:0", "-t", wait.String(), "-max", fmt.Sprint(most), target)
		says, err := cmd.StderrPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
		in := bufio.NewReader(says)
		line, err := in.ReadString('\n')
		at := regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(line)
		if err != nil || at == "" {
			t.Fatalf("no address in %q (%v)", line, err)
		}
		go io.Copy(io.Discard, in)
		return at
	}
	gos := func(target string) string {
		u, err := url.Parse(target)
		if err != nil {
			t.Fatal(err)
		}
		p := httputil.NewSingleHostReverseProxy(u)
		p.ErrorLog = log.New(io.Discard, "", 0)
		p.Transport = &http.Transport{ResponseHeaderTimeout: wait}
		s := httptest.NewServer(http.MaxBytesHandler(p, most))
		t.Cleanup(s.Close)
		return s.URL
	}
	ask := func(base, method, path, body string) string {
		r, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		a, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Body.Close()
		b, err := io.ReadAll(a.Body)
		return fmt.Sprintf("%d seen %q %s %v", a.StatusCode, a.Header.Get("X-Seen"), b, err)
	}
	for _, target := range []string{behind.URL + "/base", "http://127.0.0.1:1/"} {
		ours, theirs := start(target), gos(target)
		for _, c := range [][3]string{{"GET", "/", ""}, {"GET", "/a/b?q=1&r=%20", ""}, {"POST", "/x", "ten bytes."}, {"PUT", "/x", "more than ten bytes"}, {"HEAD", "/", ""}, {"GET", "/slow", ""}} {
			got, want := ask(ours, c[0], c[1], c[2]), ask(theirs, c[0], c[1], c[2])
			if got != want {
				t.Errorf("%v through %s: %s, want %s", c, target, got, want)
			}
			if c[2] == "" && c[1] == "/" && c[0] == "GET" && strings.HasPrefix(target, behind.URL) && got != `202 seen "127.0.0.1" GET /base/ length 0 "" <nil> <nil>` {
				t.Errorf("GET / is answered %s", got)
			}
		}
		if got := ask(ours, "PUT", "/x", "more than ten bytes"); !strings.HasPrefix(got, "502 ") {
			t.Errorf("a body past -max is answered %s", got)
		}
	}
	for _, args := range [][]string{nil, {"/no/host"}, {"http://a", "b"}, {"http://a b/"}} {
		if _, _, status := ranFor(t, exe, "", args...); status != 2 {
			t.Errorf("%q: status %d, want 2", args, status)
		}
	}
}
