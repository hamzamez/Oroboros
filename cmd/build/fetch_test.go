package build

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ranFor is what a program wrote and its status, given its input.
func ranFor(t *testing.T, exe, stdin string, args ...string) (stdout, stderr string, status int) {
	t.Helper()
	cmd := program(exe, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		status = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("%s: %v", filepath.Base(exe), err)
	}
	return out.String(), errs.String(), status
}

// examples/net/fetch.oro SENDS WHAT GO'S CLIENT SENDS AND ANSWERS WHAT IT READS (targets/go/net/http.oro; golib-http-2026-12-22). The server is
// Go's and says back what it was sent, so each request of the program's is compared with the same request made here; and each answer, its
// status line, its header and its body, with the one Go's client reads. A redirection is one answer without -L and followed with it, a cut body and a
// server that does not answer are status 1. Everything is on 127.0.0.1.
func TestFetchAgreesWithGosClient(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "fetch.exe")
	if err := run("../../targets", "../../examples/net/fetch.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("Date", "none")
		fmt.Fprintf(w, "%s %s %s host %s length %d header %v body %q\n", r.Method, r.URL, r.Proto, r.Host, r.ContentLength, r.Header, b)
	})
	mux.Handle("/away", http.RedirectHandler("/echo?q=1", http.StatusFound))
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/loop", http.StatusSeeOther) })
	mux.HandleFunc("/gone", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no more", http.StatusGone) })
	mux.HandleFunc("/long", func(w http.ResponseWriter, r *http.Request) {
		io.Copy(w, strings.NewReader(strings.Repeat("0123456789", 100_000)))
	})
	mux.HandleFunc("/cut", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "ten bytes.")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	})
	s := httptest.NewServer(mux)
	defer s.Close()

	// the request the flags say, made by Go, and what fetch owes of its answer: the body, after the head where -i asks
	want := func(method, path, body, header, value, cookie string, whole bool) string {
		r, err := http.NewRequest(method, s.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if header != "" {
			r.Header.Set(header, value)
		}
		if cookie != "" {
			k, v, _ := strings.Cut(cookie, "=")
			r.AddCookie(&http.Cookie{Name: k, Value: v})
		}
		a, err := http.DefaultTransport.RoundTrip(r)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Body.Close()
		var out bytes.Buffer
		if whole {
			fmt.Fprintf(&out, "%s %s\n", a.Proto, a.Status)
			a.Header.Write(&out)
			fmt.Fprintln(&out)
		}
		io.Copy(&out, a.Body)
		return out.String()
	}
	for _, c := range []struct {
		name, out string
		status    int
		args      []string
	}{
		{"GET", want("GET", "/echo", "", "", "", "", false), 0, []string{s.URL + "/echo"}},
		{"a query, escaped", want("GET", "/echo?q=a%20b&r=%E2%88%80", "", "", "", "", false), 0, []string{s.URL + "/echo?q=a%20b&r=%E2%88%80"}},
		{"-d, a POST", want("POST", "/echo", "x=1&y=2", "", "", "", false), 0, []string{"-d", "x=1&y=2", s.URL + "/echo"}},
		{"-m over -d", want("PUT", "/echo", "x", "", "", "", false), 0, []string{"-m", "PUT", "-d", "x", s.URL + "/echo"}},
		{"-H and -b", want("GET", "/echo", "", "x-one", "two words", "n=a b", false), 0, []string{"-H", "x-one:  two words ", "-b", "n=a b", s.URL + "/echo"}},
		{"-i", want("GET", "/echo", "", "", "", "", true), 0, []string{"-i", s.URL + "/echo"}},
		{"HEAD", want("HEAD", "/echo", "", "", "", "", true), 0, []string{"-m", "HEAD", "-i", s.URL + "/echo"}},
		{"a redirection, one answer", want("GET", "/away", "", "", "", "", false), 0, []string{s.URL + "/away"}},
		{"400 or more", "no more\n", 22, []string{s.URL + "/gone"}},
		{"a megabyte", strings.Repeat("0123456789", 100_000), 0, []string{s.URL + "/long"}},
		{"a body cut short", "ten bytes.", 1, []string{s.URL + "/cut"}},
		{"-t, an answer that does not begin", "", 1, []string{"-t", "50ms", s.URL + "/slow"}},
		{"nobody there", "", 1, []string{"http://127.0.0.1:1/"}},
		{"ten redirections", "", 1, []string{"-L", s.URL + "/loop"}},
		{"no colon in -H", "", 2, []string{"-H", "x", s.URL + "/echo"}},
		{"a method that is no token", "", 2, []string{"-m", "GE T", s.URL + "/echo"}},
		{"no URL", "", 2, nil},
	} {
		out, errs, status := ranFor(t, exe, "", c.args...)
		if out != c.out || status != c.status {
			t.Errorf("%s: status %d and %.300q, want %d and %.300q (stderr %q)", c.name, status, out, c.status, c.out, errs)
		}
	}
	// followed, by Go's client's own rule, the Referer among the header
	a, err := http.Get(s.URL + "/away")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(a.Body)
	a.Body.Close()
	if out, errs, status := ranFor(t, exe, "", "-L", s.URL+"/away"); out != string(b) || status != 0 {
		t.Errorf("-L: status %d and %q, want %q (stderr %q)", status, out, b, errs)
	}
}
