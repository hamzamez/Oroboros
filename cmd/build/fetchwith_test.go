package build

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A TRANSPORT'S FIELDS, WRITTEN BY THEIR NAMES AS A FILE GIVES THEM: examples/net/fetchwith.oro, and what the server saw is what the settings ask.
func TestFetchwithSetsWhatItsFileNames(t *testing.T) {
	t.Parallel()
	saw := make(chan string, 4)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		saw <- r.Header.Get("Accept-Encoding") + " " + r.Header.Get("Connection")
		w.Write([]byte("body\n"))
	}))
	defer s.Close()
	run := golibEncoding(t, "../../examples/net/fetchwith.oro")
	with := func(settings string) string {
		f := filepath.Join(t.TempDir(), "s")
		if err := os.WriteFile(f, []byte(settings), 0o600); err != nil {
			t.Fatal(err)
		}
		return run("", f, s.URL)
	}
	for _, c := range []struct{ settings, out, saw string }{
		{"# nothing\n\n", "body\n", "gzip "},
		{"DisableCompression = true\nDisableKeepAlives=1\nResponseHeaderTimeout = 5s", "fetchwith: DisableCompression set\nfetchwith: DisableKeepAlives set\nfetchwith: ResponseHeaderTimeout set\nbody\n", " close"},
		{"DisableCompression = true\nDisableCompression = false\n", "fetchwith: DisableCompression set\nfetchwith: DisableCompression set\nbody\n", "gzip "},
	} {
		if got := with(c.settings); got != c.out {
			t.Errorf("%q: %q, and it is %q", c.settings, got, c.out)
			continue
		}
		if got := <-saw; got != c.saw {
			t.Errorf("%q: the server saw %q, and it is %q", c.settings, got, c.saw)
		}
	}
	for line, why := range map[string]string{
		"Proxy = x": "Proxy cannot be written as text", "idleMu = 3": "idleMu is no field to be set", "Nope = 1": "Nope is no field", "junk": "junk is not `Name = value`",
		"MaxConnsPerHost = 99999999999999999999": "MaxConnsPerHost is a whole number", "DisableKeepAlives = maybe": "DisableKeepAlives is true or false", "IdleConnTimeout = 5": "IdleConnTimeout is a duration, 1m30s",
	} {
		if got := with(line); strings.TrimSpace(got) != "fetchwith: "+why+"\nexit status 1" {
			t.Errorf("%q: %q", line, got)
		}
	}
	if len(saw) != 0 {
		t.Error("a file that sets nothing was fetched with")
	}
}
