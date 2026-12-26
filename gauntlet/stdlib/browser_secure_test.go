package stdlib

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/webidl"
)

// WHAT A PAGE SERVED OVER PLAIN HTTP HAS NOT IS SAID TO BE MISSING (the browser review of 2026-12-24, §2): `navigator.clipboard` is undefined there, and `new VideoDecoder` a ReferenceError. The declarations take it of [SecureContext] in the
// evidence's lines, and Chrome is asked apart from them: the same members of a page of 127.0.0.1, a secure context, and of the same page under another host's name, which is none. What the second alone lacks is marked, each.
func TestWhatPlainHTTPHasNotIsSaidToBeMissing(t *testing.T) {
	t.Parallel()
	pg, err := webidl.Evidence(browserRows(t))
	if err != nil {
		t.Fatal(err)
	}
	files, _, _, _, _ := pg.Draft()
	for _, want := range []string{
		"pub fn clipboard(self ∈ browser.Navigator) (Option(browser.Clipboard)) { host expr \"(${self}.clipboard ?? null)\" }",
		"pub fn randomUUID(self ∈ browser.Crypto) (result.Result(js.DOMString, js.Error)) throws {",
		"pub fn new(init ∈ browser.VideoDecoderInit) (result.Result(browser.VideoDecoder, js.Error)) throws {",
		"pub fn decode(self ∈ browser.VideoDecoder, chunk ∈ browser.EncodedVideoChunk) () {", // who holds one is in a secure context
		"pub fn MAP_READ() (0x0001..0x0001) pure { host expr \"0x0001\" }",
		"pub fn supportsReliableOnly() (Option(Bool)) {",
	} {
		if !slices.ContainsFunc([]string{files["html"], files["webcrypto"], files["webcodecs"], files["webgpu"], files["webtransport"]}, func(s string) bool { return strings.Contains(s, want) }) {
			t.Errorf("no declaration is drafted as %s", want)
		}
	}
	if _, err := os.Stat(chromePath()); err != nil {
		t.Skip("Chrome is not installed")
	}
	var asked [][2]string
	marked := map[string]bool{}
	for n, def := range pg.Defs {
		if def.Kind != "interface" || strings.Contains(def.Exts, "Exposed=") && !strings.Contains(def.Exts, "Window") {
			continue
		}
		asked = append(asked, [2]string{n, ""})
		marked[n+"."] = def.Secure()
		for _, m := range def.Members {
			if m.Kind == "attribute" && !m.Static || m.Kind == "operation" && !m.Static {
				asked = append(asked, [2]string{n, m.Name})
				marked[n+"."+m.Name] = def.Secure() || m.Secure()
			}
		}
	}
	js, _ := json.Marshal(asked)
	page := `<!doctype html><p id=r>?</p><script>
document.getElementById("r").textContent = "ZZ" + (isSecureContext ? "S" : "P") + ` + string(js) + `.map(([n, m]) => {
	const o = globalThis[n]; return (o && (m === "" || m in (o.prototype || {}) || n === "Window" && m in window)) ? 1 : 0 }).join("") + "ZZ"</script>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(page))
	}))
	defer srv.Close()
	ask := func(url, context string) string {
		cmd := exec.Command(chromePath(), "--headless=new", "--disable-component-update", "--disable-background-networking", "--disable-gpu", "--no-first-run", "--user-data-dir="+filepath.Join(t.TempDir(), "profile"),
			"--host-resolver-rules=MAP plain.test 127.0.0.1", "--dump-dom", url)
		timer := time.AfterFunc(60*time.Second, func() { _ = cmd.Process.Kill() })
		b, _ := cmd.Output()
		timer.Stop()
		time.Sleep(500 * time.Millisecond) // its children let the profile go
		m := regexp.MustCompile(`>ZZ([SP])([01]+)ZZ<`).FindSubmatch(b)
		if m == nil || string(m[1]) != context || len(m[2]) != len(asked) {
			t.Fatalf("%s: Chrome answered %.300s", url, b)
		}
		return string(m[2])
	}
	secure, plain := ask(srv.URL+"/", "S"), ask(strings.Replace(srv.URL, "127.0.0.1", "plain.test", 1)+"/", "P")
	var gone, kept []string
	for i, a := range asked {
		k := a[0] + "." + a[1]
		switch {
		case secure[i] == '1' && plain[i] == '0':
			gone = append(gone, k)
			if !marked[k] {
				t.Errorf("%s: not there over plain http, and its line has no [SecureContext]", k)
			}
		case plain[i] == '1' && marked[k]:
			kept = append(kept, k)
		}
	}
	if len(gone) < 200 || !slices.Contains(gone, "Navigator.clipboard") || !slices.Contains(gone, "Crypto.subtle") {
		t.Errorf("over plain http Chrome lacks %d members, and Navigator.clipboard and Crypto.subtle are to be among them", len(gone))
	}
	t.Logf("over plain http Chrome lacks %d of %d; and has, marked, %v", len(gone), len(asked), kept)
}
