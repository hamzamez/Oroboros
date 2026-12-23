package build

import (
	"bufio"
	"encoding/json"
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
	"sync"
	"testing"
	"time"
)

// examples/net/gateway.oro ANSWERS AS THE SAME GATEWAY WRITTEN IN GO, and counts what it answered (golib-hosted-2026-12-23): two servers that say back what they
// were sent, a third that is not there, and sixteen clients at once. Its functions are ones net/http keeps and calls on the goroutine of each connection, so
// what is asked at the end is that no count was lost. Everything is on 127.0.0.1.
func TestGatewayAnswersAndCounts(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "gateway.exe")
	if err := run("../../targets", "../../examples/net/gateway.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	behind := func(name string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Server", "something/1.0")
			w.Header().Set("X-Kept", name)
			if strings.HasSuffix(r.URL.Path, "missing") {
				w.WriteHeader(http.StatusNotFound)
			}
			fmt.Fprintf(w, "%s %s %s host %v for %q proto %q", name, r.Method, r.URL, strings.HasPrefix(r.Host, "127.0.0.1:"), r.Header.Get("X-Forwarded-For"), r.Header.Get("X-Forwarded-Proto"))
		}))
		t.Cleanup(s.Close)
		return s
	}
	routes := map[string]string{"/": behind("site").URL, "/api/": behind("api").URL, "POST /gone/": "http://127.0.0.1:1"}
	args := []string{"-a", "127.0.0.1:0"}
	mux := http.NewServeMux()
	for p, to := range routes {
		args = append(args, p+"="+to)
		u, _ := url.Parse(to)
		mux.Handle(p, &httputil.ReverseProxy{
			Rewrite:        func(r *httputil.ProxyRequest) { r.SetURL(u); r.SetXForwarded() },
			ModifyResponse: func(a *http.Response) error { a.Header.Del("Server"); return nil },
			ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
				http.Error(w, "the server behind this address does not answer", http.StatusBadGateway)
			},
			ErrorLog: log.New(io.Discard, "", 0),
		})
	}
	theirs := httptest.NewServer(mux)
	defer theirs.Close()
	cmd := program(exe, args...)
	says, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	in := bufio.NewReader(says)
	first, _ := in.ReadString('\n')
	ours := regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(first)
	if ours == "" {
		t.Fatalf("no address in %q", first)
	}
	lines := make(chan string, 4096)
	go func() {
		for {
			l, err := in.ReadString('\n')
			if err != nil {
				return
			}
			lines <- l
		}
	}()
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 32}}
	ask := func(base, method, path string) string {
		r, err := http.NewRequest(method, base+path, nil)
		if err != nil {
			t.Error(err)
			return ""
		}
		a, err := client.Do(r)
		if err != nil {
			t.Error(err)
			return ""
		}
		defer a.Body.Close()
		b, _ := io.ReadAll(a.Body)
		return fmt.Sprintf("%d server %q kept %q %s", a.StatusCode, a.Header.Get("Server"), a.Header.Get("X-Kept"), b)
	}
	asked := [][2]string{{"GET", "/"}, {"GET", "/a/b?q=1"}, {"GET", "/api/x%2Fy"}, {"DELETE", "/api/missing"}, {"POST", "/gone/x"}, {"GET", "/gone/x"}}
	const clients, rounds = 16, 5
	var wg sync.WaitGroup
	for range clients {
		wg.Go(func() {
			for range rounds {
				for _, q := range asked {
					if got, want := ask(ours, q[0], q[1]), ask(theirs.URL, q[0], q[1]); got != want {
						t.Errorf("%v: %s, want %s", q, got, want)
					}
				}
			}
		})
	}
	wg.Wait()
	vars := func() (v struct {
		Requests, Connections int
		Answers               map[string]int
	}) {
		a, err := client.Get(ours + "/debug/vars")
		if err != nil {
			t.Fatal(err)
		}
		defer a.Body.Close()
		if err := json.NewDecoder(a.Body).Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	v := vars()
	n := clients * rounds
	if v.Requests != n*len(asked)+1 || v.Answers["2xx"] != 4*n || v.Answers["4xx"] != n || v.Answers["5xx"] != n || v.Connections < 1 || v.Connections > clients {
		t.Errorf("counted %+v, of %d requests of %d clients", v, n*len(asked), clients)
	}
	// every connection closed but the one that asks
	client.CloseIdleConnections()
	for end := time.Now().Add(2 * time.Second); vars().Connections != 1; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Errorf("%d connections open, and one is", vars().Connections)
			break
		}
	}
	logged := map[string]int{}
	for i := 0; i < n*(len(asked)+1); i++ { // and why the third server does not answer
		select {
		case l := <-lines:
			f := strings.Fields(l)
			logged[f[len(f)-1]]++
		case <-time.After(2 * time.Second):
			t.Fatalf("%d lines logged, %v", i, logged)
		}
	}
	if logged["200"] != 4*n || logged["404"] != n || logged["502"] != n {
		t.Errorf("logged %v", logged)
	}
	for _, bad := range [][]string{nil, {"/"}, {"/=nowhere"}, {"/=http://a b/"}, {"/=http://h/path"}} {
		if _, _, status := ranFor(t, exe, "", bad...); status != 2 {
			t.Errorf("%q: status %d, want 2", bad, status)
		}
	}
}
