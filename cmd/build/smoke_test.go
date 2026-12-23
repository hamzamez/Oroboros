package build

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

// examples/net/smoke.oro IS A TEST BINARY (targets/go/testing.oro, golib-hosted-2026-12-23): Go's own runner keeps its four functions and calls them, and what it says of them
// is what `go test` says. Two sites on 127.0.0.1, one as a site is to be and one that answers every request with a page.
func TestSmokeIsATestBinary(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "net/smoke.oro")
	site := func(good bool) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case good && r.Method != "GET":
				w.WriteHeader(http.StatusMethodNotAllowed)
			case good && r.URL.Path != "/":
				http.NotFound(w, r)
			default:
				w.Header().Set("ETag", `"one"`)
				if good {
					http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader("<p>first"))
				} else {
					fmt.Fprint(w, "<p>first")
				}
			}
		}))
		t.Cleanup(s.Close)
		return s.URL
	}
	took := regexp.MustCompile(`\(\d+\.\d+s\)`)
	good, bad := site(true), site(false)
	out, errs, status := ranFor(t, exe, "", "-url", good+"/", "-test.v")
	for _, says := range []string{"--- PASS: TestFirstPage (T)\n", "--- PASS: TestMissing (T)\n", "    --- PASS: TestMissing/no/such/page.html (T)\n", "--- PASS: TestSamePage (T)\n",
		"--- PASS: TestUnknownMethod (T)\nPASS\n"} {
		if !strings.Contains(took.ReplaceAllString(out, "(T)"), says) {
			t.Errorf("a good site: status %d %q, and it did not say %q:\n%s", status, errs, says, out)
		}
	}
	if status != 0 {
		t.Errorf("a good site: status %d", status)
	}
	out, _, status = ranFor(t, exe, "", "-url="+bad)
	for _, says := range []string{"--- FAIL: TestMissing (T)\n", "GET /no-such-page answered 200\n", "GET /no/such/page.html answered 200\n", "GET /%20 answered 200\n",
		"--- FAIL: TestSamePage (T)\n", "GET / of the page it had answered 200\n", "--- FAIL: TestUnknownMethod (T)\n", "BREW / answered 200\nFAIL\n"} {
		if !strings.Contains(took.ReplaceAllString(out, "(T)"), says) {
			t.Errorf("a bad site: it did not say %q:\n%s", says, out)
		}
	}
	if status != 1 || strings.Contains(out, "TestFirstPage") {
		t.Errorf("a bad site: status %d\n%s", status, out)
	}
	if out, _, status = ranFor(t, exe, "", "-url", bad, "-test.run", "First"); out != "PASS\n" || status != 0 {
		t.Errorf("the first test alone: status %d, %q", status, out)
	}
}
