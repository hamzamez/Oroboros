package build

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var chromes = make(chan struct{}, 2) // as many as run at once, each some 300 MB

// inChrome builds examples/page/NAME.oro, serves it with NAME.html beside it on 127.0.0.1, does what script says once the program's main has run, and answers the page Chrome then has. A page served so is as one on the web, with
// a secure context's names. More paths are served by handle, where a page asks for them. Chrome runs five seconds of the page's own time, in as long as its work takes.
func inChrome(t *testing.T, name, script string, handle map[string]http.HandlerFunc) string {
	t.Helper()
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("Chrome is not installed")
	}
	dir := t.TempDir()
	mod := filepath.Join(dir, name+".mjs")
	if err := run("../../targets", "../../examples/page/"+name+".oro", "browser", mod, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../../examples/page/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	load := `<script type="module" src="` + name + `.mjs"></script>`
	if !strings.Contains(string(page), load) {
		t.Fatalf("%s.html does not load %s.mjs", name, name)
	}
	html := strings.Replace(string(page), load, load+"\n<script type=module>\n"+script+"\n</script>", 1)
	mux := http.NewServeMux()
	for p, h := range handle {
		mux.HandleFunc(p, h)
	}
	mux.HandleFunc("/"+name+".mjs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		http.ServeFile(w, r, mod)
	})
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(html)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	chromes <- struct{}{}
	defer func() { <-chromes }()
	return chromeOf(t, chrome, dir, srv.URL+"/", "--virtual-time-budget=5000")
}

// It downloads nothing: each run on a new profile fetched Chrome's components, 9 MB, and left them, 3.5 GB in two days (2026-12-26).
// chromeOf is a page as Chrome leaves it, headless, its profile in dir. Where Chrome ends well and a child of its holds the output a little longer, the page is whole.
func chromeOf(t *testing.T, chrome, dir, url string, flags ...string) string {
	t.Helper()
	args := append([]string{"--headless=new", "--disable-component-update", "--disable-background-networking", "--disable-gpu", "--no-first-run", "--user-data-dir=" + filepath.Join(dir, "profile")}, flags...)
	b, err := program(chrome, append(args, "--dump-dom", url)...).Output()
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) { // Chrome itself hung and was killed, once in the runs of a full check: asked once more, in a profile of its own
		t.Logf("Chrome is asked again: %v", err)
		args[3] += "2"
		b, err = program(chrome, append(args, "--dump-dom", url)...).Output()
	}
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		t.Fatalf("Chrome: %v", err)
	}
	time.Sleep(500 * time.Millisecond) // Chrome's children let the profile go
	return string(b)
}

// has says of each piece whether the page has it.
func has(t *testing.T, page string, pieces ...string) {
	t.Helper()
	for _, p := range pieces {
		if !strings.Contains(page, p) {
			t.Errorf("no %q in\n%s", p, page)
		}
	}
}

// A CALL THAT THROWS, IN A PAGE (examples/page/find.oro): a selector that is one is counted, and one that is none is the browser's SyntaxError, a value here, the last count kept.
func TestFindInABrowser(t *testing.T) {
	t.Parallel()
	const type3 = `const box = document.getElementById("selector");
for (const s of ["li", "li.a", "li["]) { box.value = s; box.dispatchEvent(new Event("input")); document.body.append(document.getElementById("count").textContent + ";"); }`
	has(t, inChrome(t, "find", type3, nil), "3;2;2;", `<span id="why">SyntaxError</span>`)
}
