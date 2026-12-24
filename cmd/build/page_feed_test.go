package build

import (
	"net/http"
	"testing"
	"time"
)

// AN ANSWER READ PIECE BY PIECE, IN A PAGE (examples/page/feed.oro): each piece is shown when it comes, a letter cut between two pieces is one letter, and the end, a cut and a stop are told apart.
func TestFeedInABrowser(t *testing.T) {
	t.Parallel()
	const watch = `const out = [], id = (n, d = document) => d.getElementById(n), said = async (d, ...of) => { for (let i = 0; i < 100 && !of.includes(id("state", d).textContent); i++) await fetch("/pause") };
const told = d => out.push(id("lines", d).textContent + " " + id("state", d).textContent + " " + JSON.stringify(id("log", d).textContent.slice(0, 20)));
const open = async p => { const f = document.createElement("iframe"); f.src = p; document.body.append(f); await new Promise(r => f.onload = r); return f.contentDocument };
await said(document, "ended"); told(document); out.push(id("log").childNodes.length > 1); id("stop").click(); await fetch("/pause"); told(document);
const cut = await open("/cut/"); await said(cut, "cut short"); told(cut);
const none = await open("/none/"); await said(none, "no log"); told(none);
const long = await open("/long/"); while (id("lines", long).textContent < 3) await fetch("/pause"); id("stop", long).click(); await said(long, "stopped"); out.push(id("state", long).textContent);
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`
	page := func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`<!doctype html><span id="lines"></span><span id="state"></span><button id="stop"></button><pre id="log"></pre><script type="module" src="/feed.mjs"></script>`))
	}
	pieces := func(w http.ResponseWriter, of ...string) {
		for _, p := range of {
			w.Write([]byte(p))
			w.(http.Flusher).Flush()
			time.Sleep(150 * time.Millisecond)
		}
	}
	has(t, inChrome(t, "feed", watch, map[string]http.HandlerFunc{
		"/pause": pause, "/cut/": page, "/long/": page, "/none/": page,
		"/none/log": http.NotFound,
		"/log":      func(w http.ResponseWriter, _ *http.Request) { pieces(w, "one\ntw", "o\nth\xc3", "\xa9<i>\n") },
		"/cut/log": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			pieces(w, "one\n")
		},
		"/long/log": func(w http.ResponseWriter, r *http.Request) {
			for i := 0; i < 200 && r.Context().Err() == nil; i++ {
				pieces(w, "line\n")
			}
		},
	}), `[3 ended "one\ntwo\nthé&lt;i&gt;\n";true;3 ended "one\ntwo\nthé&lt;i&gt;\n";1 cut short "one\n"; no log "";stopped]`)
}
