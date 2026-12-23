package build

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"path/filepath"
	"strings"
	"testing"
)

// examples/net/replay.oro SENDS WHAT WAS RECORDED AND CARRIES THE COOKIES (targets/go/net/http/cookiejar.oro, httputil.oro; golib-http-2026-12-22). The recording is
// written here by Go's client side; the server counts a session kept in a cookie and says back what it was sent; what the program prints is
// the answers' dumps, compared with the dumps of the answers Go's own client gets to the same requests in the same order.
func TestReplaySendsTheRecordingWithItsCookies(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "replay.exe")
	if err := run("../../targets", "../../examples/net/replay.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header()["Date"] = nil // the clock's
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: string(b), Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "only", Value: "here", Path: "/login"})
		case "/logout":
			http.SetCookie(w, &http.Cookie{Name: "session", Path: "/", MaxAge: -1})
		case "/break":
			c, _, _ := http.NewResponseController(w).Hijack()
			c.Close()
			return
		}
		fmt.Fprintf(w, "%s %s host %s cookies %q note %q body %q", r.Method, r.URL, r.Host, r.Cookies(), r.Header.Get("X-Note"), b)
	}))
	defer s.Close()
	host := strings.TrimPrefix(s.URL, "http://")
	record := func(method, path, note, body string) string {
		r, err := http.NewRequest(method, "http://recorded.example"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-Note", note)
		var b bytes.Buffer
		if err := r.Write(&b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	answer := func(method, path, cookies, note, body string, set ...string) string {
		w := &http.Response{StatusCode: 200, ProtoMajor: 1, ProtoMinor: 1, Header: http.Header{"Content-Type": {"text/plain; charset=utf-8"}}}
		for _, c := range set {
			w.Header.Add("Set-Cookie", c)
		}
		text := fmt.Sprintf("%s %s host %s cookies %s note %q body %q", method, path, host, cookies, note, body)
		w.Header.Set("Content-Length", fmt.Sprint(len(text)))
		w.ContentLength, w.Body = int64(len(text)), io.NopCloser(strings.NewReader(text))
		b, err := httputil.DumpResponse(w, true)
		if err != nil {
			t.Fatal(err)
		}
		return string(b) + "\n"
	}
	in := record("GET", "/?a=1", "one", "") + record("POST", "/login", "two", "k7") + record("GET", "/", "three", "") + record("PUT", "/x/y", "four", "body") +
		record("GET", "/logout", "five", "") + record("GET", "/", "six", "")
	want := answer("GET", "/?a=1", "[]", "one", "") +
		answer("POST", "/login", "[]", "two", "k7", "session=k7; Path=/", "only=here; Path=/login") +
		answer("GET", "/", `["session=k7"]`, "three", "") + answer("PUT", "/x/y", `["session=k7"]`, "four", "body") +
		answer("GET", "/logout", `["session=k7"]`, "five", "", "session=; Path=/; Max-Age=0") + answer("GET", "/", "[]", "six", "")
	if out, errs, status := ranFor(t, exe, in, s.URL); out != want || status != 0 {
		t.Errorf("status %d (stderr %q):\n%s\nwant\n%s", status, errs, out, want)
	}
	// a request that is not answered is said by its number, and those after it are sent
	in = record("GET", "/break", "", "") + record("GET", "/", "after", "")
	if out, errs, status := ranFor(t, exe, in, s.URL); out != answer("GET", "/", "[]", "after", "") || !strings.HasPrefix(errs, "replay: request 1: ") || status != 1 {
		t.Errorf("one unanswered: status %d, %q, stderr %q", status, out, errs)
	}
	for _, c := range []struct {
		in, base string
		status   int
	}{{"", s.URL, 0}, {"no request\r\n\r\n", s.URL, 1}, {"GET / HTTP/1.1\r\nHost: a", s.URL, 1}, {"", "ftp://127.0.0.1/", 2}, {"", "http://a b/", 2}} {
		if out, errs, status := ranFor(t, exe, c.in, c.base); out != "" || status != c.status {
			t.Errorf("%q to %q: status %d, %q, stderr %q, want %d", c.in, c.base, status, out, errs, c.status)
		}
	}
}
