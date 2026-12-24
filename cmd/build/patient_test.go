package build

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// A CLIENT'S TRANSPORT IS THE PROGRAM'S (roundtripper-2026-12-24): every request of a client goes through one function of the program's, a redirection's too. A server busy twice is asked three times; one
// always busy five, and its last answer is what the client has; one that is not there is said.
func TestAPatientClient(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "net/patient.oro")
	var asked atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := asked.Add(1)
		switch {
		case r.URL.Path == "/moved":
			http.Redirect(w, r, "/page", http.StatusFound)
		case r.URL.Path == "/never" || n <= 3 && n != 1:
			http.Error(w, "busy", http.StatusServiceUnavailable)
		default:
			w.Write([]byte("the page"))
		}
	}))
	defer s.Close()
	for _, c := range []struct {
		path, want string
		asks       int64
	}{
		{"/moved", "patient: busy patient: busy the page", 4}, // the redirection, and its page at the third asking
		{"/never", "patient: busy patient: busy patient: busy patient: busy busy", 5},
	} {
		asked.Store(0)
		out, err := program(exe, s.URL+c.path).CombinedOutput()
		if got := strings.Join(strings.Fields(string(out)), " "); got != c.want || err != nil || asked.Load() != c.asks {
			t.Errorf("%s: %q after %d requests, %v; want %q after %d", c.path, got, asked.Load(), err, c.want, c.asks)
		}
	}
	out, err := program(exe, "http://localhost:1/").CombinedOutput()
	if n := strings.Count(string(out), "patient:"); err == nil || n != 5 {
		t.Errorf("no server: %d lines and %v; want one a try\n%s", n, err, out)
	}
}
