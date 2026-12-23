package build

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// examples/net/hops.oro SAYS WHERE AN ADDRESS LEADS as Go's client goes there, its two functions hung on the same two events (golib-hosted-2026-12-23). Everything
// is on 127.0.0.1.
func TestHopsFollowsAsGosClientDoes(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "hops.exe")
	if err := run("../../targets", "../../examples/net/hops.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	last := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	defer last.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/n/{n}", func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscan(r.PathValue("n"), &n)
		if n == 0 {
			http.Redirect(w, r, last.URL+"/end", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/n/%d", n-1), http.StatusMovedPermanently+n%2)
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	gos := func(url string, most int) (string, int) {
		var out strings.Builder
		var made, again atomic.Int64
		ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{GotConn: func(i httptrace.GotConnInfo) {
			if i.Reused {
				again.Add(1)
			} else {
				made.Add(1)
			}
		}})
		c := &http.Client{Transport: &http.Transport{}, CheckRedirect: func(next *http.Request, before []*http.Request) error {
			fmt.Fprintf(&out, "%d %s -> %s\n", next.Response.StatusCode, before[len(before)-1].URL, next.URL)
			if len(before) > most {
				return fmt.Errorf("stopped")
			}
			return nil
		}}
		defer c.CloseIdleConnections()
		q, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
		a, err := c.Do(q)
		if err != nil {
			return out.String(), 1
		}
		a.Body.Close()
		fmt.Fprintf(&out, "%d %s\n%d connections made, %d used again\n", a.StatusCode, a.Request.URL, made.Load(), again.Load())
		return out.String(), 0
	}
	for _, c := range []struct {
		url  string
		most int
	}{{last.URL + "/", 10}, {s.URL + "/n/0", 10}, {s.URL + "/n/3", 10}, {s.URL + "/n/3", 4}, {s.URL + "/n/3", 3}, {s.URL + "/n/3", 0}, {"http://127.0.0.1:1/", 10}} {
		want, code := gos(c.url, c.most)
		got, errs, status := ranFor(t, exe, "", "-n", fmt.Sprint(c.most), c.url)
		if got != want || status != code || (code == 0) != (errs == "") {
			t.Errorf("%s at most %d: status %d\n%s%s\nwant %d\n%s", c.url, c.most, status, got, errs, code, want)
		}
	}
	if got, _, _ := ranFor(t, exe, "", s.URL+"/n/3"); strings.Count(got, "->") != 4 || !strings.HasSuffix(got, "2 connections made, 3 used again\n") {
		t.Errorf("four redirections are said as\n%s", got)
	}
	for _, bad := range [][]string{nil, {"a", "b"}, {"http://a b/"}} {
		if _, _, status := ranFor(t, exe, "", bad...); status != 2 {
			t.Errorf("%q: status %d, want 2", bad, status)
		}
	}
}
