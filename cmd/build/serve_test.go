package build

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// examples/net/serve.oro SERVES AS GO'S HANDLERS DO, AND examples/net/lookup.oro IS A PROCESS OF ITS (golib-http-2026-12-22). The server is the
// program, started at a port the system chose, and the client is Go's; the same requests are asked of the same term over Go's handlers, and
// each status, type, length and body compared. The CGI program answers by its own process, so its answers are compared with the
// lines of the file. Everything is on 127.0.0.1.
func TestServeServesAsGosHandlersDo(t *testing.T) {
	dir := t.TempDir()
	built := func(name string) string {
		exe := filepath.Join(dir, name+".exe")
		if err := run("../../targets", "../../examples/net/"+name+".oro", "go", exe, "../../lib", false, false, ""); err != nil {
			t.Fatalf("build %s: %v", name, err)
		}
		return exe
	}
	server, child, www := built("serve"), built("lookup"), filepath.Join(dir, "www")
	words := filepath.Join(dir, "words")
	for p, text := range map[string]string{filepath.Join(www, "a.txt"): "0123456789", filepath.Join(www, "d", "b.html"): "<p>two", words: "one\ntwo\nthree\ntwo and one\n"} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := program(server, "-a", "127.0.0.1:0", "-cgi", child, "-env", "LOOKUP_FILE", www)
	// A PROGRAM IS BUILT AS GO 1.21'S (emit/target.go writes `go 1.21` in its go.mod), so Go gives it that year's behaviour: a mux with no patterns
	// ("/{$}" matches nothing), and a refusal of a range that keeps the file's headers. The variable asks for the toolchain's own; it goes
	// when the module says the toolchain's version (golib-http-2026-12-22, bugs).
	cmd.Env = append(os.Environ(), "LOOKUP_FILE="+words, "GODEBUG=httpmuxgo121=0,httpservecontentkeepheaders=0")
	says, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	line, err := bufio.NewReader(says).ReadString('\n')
	at := regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(line)
	if err != nil || at == "" {
		t.Fatalf("no address in %q (%v)", line, err)
	}

	mux := http.NewServeMux()
	mux.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir(www))))
	mux.Handle("/{$}", http.RedirectHandler("/files/", http.StatusFound))
	ours := httptest.NewServer(mux)
	defer ours.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	type answer struct {
		status                           int
		kind, to, ranged, modified, body string
	}
	ask := func(base, method, path string, header ...string) answer {
		r, err := http.NewRequest(method, base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i+1 < len(header); i += 2 {
			r.Header.Set(header[i], header[i+1])
		}
		a, err := client.Do(r)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer a.Body.Close()
		b, err := io.ReadAll(a.Body)
		if err != nil {
			t.Fatal(err)
		}
		return answer{a.StatusCode, a.Header.Get("Content-Type"), a.Header.Get("Location"), a.Header.Get("Content-Range"), a.Header.Get("Last-Modified"), string(b)}
	}
	since := ask(ours.URL, "GET", "/files/a.txt").modified
	for _, c := range [][]string{
		{"GET", "/"}, {"GET", "/files/"}, {"GET", "/files/a.txt"}, {"HEAD", "/files/a.txt"}, {"GET", "/files/d"}, {"GET", "/files/d/b.html"},
		{"GET", "/files/a.txt", "Range", "bytes=2-4"}, {"GET", "/files/a.txt", "Range", "bytes=50-"}, {"GET", "/files/a.txt", "If-Modified-Since", since},
		{"GET", "/none"}, {"GET", "/files/none"}, {"GET", "/files/../../words"},
	} {
		if got, want := ask(at, c[0], c[1], c[2:]...), ask(ours.URL, c[0], c[1], c[2:]...); got != want {
			t.Errorf("%v: %+v, want %+v", c, got, want)
		}
	}
	for _, c := range []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/cgi/?q=two", 200, "2: two\n4: two and one\n"},
		{"GET", "/cgi/?q=two%20and", 200, "4: two and one\n"},
		{"GET", "/cgi/?q=four", 404, "no line has it\n"},
		{"GET", "/cgi/", 400, "which word? q=\n"},
		{"HEAD", "/cgi/?q=two", 200, ""},
		{"DELETE", "/cgi/?q=two", 405, "GET, HEAD or POST\n"},
	} {
		if a := ask(at, c.method, c.path); a.status != c.status || a.body != c.body {
			t.Errorf("%s %s: status %d and %q, want %d and %q", c.method, c.path, a.status, a.body, c.status, c.body)
		}
	}
	if a, err := http.Post(at+"/cgi/", "application/x-www-form-urlencoded", strings.NewReader("q=three")); err != nil {
		t.Error(err)
	} else {
		b, _ := io.ReadAll(a.Body)
		a.Body.Close()
		if string(b) != "3: three\n" {
			t.Errorf("a form posted: %d %q", a.StatusCode, b)
		}
	}
	// expvar's object, the two variables Go's package publishes by itself
	var vars map[string]json.RawMessage
	if err := json.Unmarshal([]byte(ask(at, "GET", "/debug/vars").body), &vars); err != nil || vars["cmdline"] == nil || vars["memstats"] == nil {
		t.Errorf("/debug/vars: %v, %d names", err, len(vars))
	}
	if a := ask(at, "GET", "/debug/goroutines?debug=1"); a.status != 200 || !strings.HasPrefix(a.body, "goroutine profile: total ") {
		t.Errorf("/debug/goroutines: status %d and %.80q", a.status, a.body)
	}
	if _, errs, status := ranFor(t, server, "", "-a", strings.TrimPrefix(at, "http://"), www); status != 1 || errs == "" {
		t.Errorf("a port already taken: status %d and %q, want 1", status, errs)
	}
	if _, _, status := ranFor(t, server, ""); status != 2 {
		t.Errorf("no directory: status %d, want 2", status)
	}
}
