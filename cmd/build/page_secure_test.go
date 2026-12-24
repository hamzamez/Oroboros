package build

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A PAGE OVER PLAIN HTTP SAYS WHAT IT HAS NOT (the browser review of 2026-12-24, §2): there the page has no cryptography, camera, WebGPU or codecs, and each example says so where a call on what is undefined stopped it. The page is served under
// a host's name that is not this machine's, which Chrome is told is.
func TestPagesOverPlainHTTP(t *testing.T) {
	t.Parallel()
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("Chrome is not installed")
	}
	dir := t.TempDir()
	mux := http.NewServeMux()
	frames := ""
	for name, script := range map[string]string{
		"hash":   `id("text").value = "abc"; id("text").dispatchEvent(new Event("input")); say(id("hash").textContent)`,
		"signed": `id("signature").value = "0".repeat(64); id("check").click(); say(id("answer").textContent)`,
		"mirror": `say(id("state").textContent)`,
		"codecs": `say(id("vp8").textContent)`,
		"disc":   `say(id("why").textContent)`,
	} {
		if err := run("../../targets", "../../examples/page/"+name+".oro", "browser", filepath.Join(dir, name+".mjs"), "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		page, err := os.ReadFile("../../examples/page/" + name + ".html")
		if err != nil {
			t.Fatal(err)
		}
		load := `<script type="module" src="` + name + `.mjs"></script>`
		text := strings.Replace(string(page), load, load+`<script type=module>
const id = x => document.getElementById(x), say = s => { parent.document.body.append("[`+name+`: " + s + "]") };
`+script+`
</script>`, 1)
		mux.HandleFunc("/"+name, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(text)) })
		mux.HandleFunc("/"+name+".mjs", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript")
			http.ServeFile(w, r, filepath.Join(dir, name+".mjs"))
		})
		frames += `<iframe src="/` + name + `"></iframe>`
	}
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<!doctype html><body><script>document.body.append("[secure: " + isSecureContext + "]")</script>` + frames))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	chromes <- struct{}{}
	defer func() { <-chromes }()
	has(t, chromeOf(t, chrome, dir, strings.Replace(srv.URL, "127.0.0.1", "plain.test", 1)+"/", "--host-resolver-rules=MAP plain.test 127.0.0.1", "--virtual-time-budget=5000"),
		"[secure: false]", "[hash: no hash over plain http]", "[signed: cannot be checked over plain http]", "[mirror: no page has the camera over plain http]",
		"[codecs: not over plain http]", "[disc: no WebGPU here]")
}

// A DICTIONARY HOLDS THE TABLE WRITTEN INTO IT: `o.outputChannelCount = b` is JavaScript's assignment, and the browser copies the list when the dictionary is given to a call. So a table written after it was put there is refused, and one that is not is taken: with the
// table said to be given back, the first program printed 7, 7 where it is 7, 1.
func TestADictionaryKeepsItsTable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	try := func(name, after string) error {
		src := filepath.Join(dir, name+".oro")
		if err := os.WriteFile(src, []byte(`use browser
use browser/AudioWorkletNodeOptions
use js/console

export fn main() {
    o = AudioWorkletNodeOptions.new()
    var b := array { 1, 1 }
    AudioWorkletNodeOptions.set_outputChannelCount(o, b)
    `+after+`
    case AudioWorkletNodeOptions.outputChannelCount(o) { 'some(t) -> if len(t) == 2 { console.log(decimal(t[0])) } else { () }; 'none -> () }
}
`), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", src, "browser", filepath.Join(dir, name+".mjs"), "../../lib", false, false, "")
	}
	if err := try("after", "b[0] := 7\n    console.log(decimal(b[0]))"); err == nil || !strings.Contains(err.Error(), "the host may keep it") {
		t.Errorf("a table written after a dictionary holds it: %v", err)
	}
	if err := try("not", "()"); err != nil {
		t.Errorf("a table no one writes after: %v", err)
	}
}
