package build

import (
	"net/http"
	"testing"
	"time"
)

// A JSON FILE ASKED OF THE SERVER, IN A PAGE (examples/page/shelf.oro): what is asked is shown, and each way it can fail says so. A slow answer that comes after a later question's is not shown.
func TestShelfInABrowser(t *testing.T) {
	t.Parallel()
	const pick = `const menu = document.getElementById("shelf"), text = id => document.getElementById(id).textContent;
const wait = () => new Promise(done => setTimeout(done, 100));
const pick = v => { menu.add(new Option(v, v)); menu.value = v; menu.dispatchEvent(new Event("change")) };
const out = [];
await wait(); out.push([...document.querySelectorAll("#books li")].map(e => e.textContent).join("|") + "/" + text("why"));
for (const v of ["none.json", "bad.json", "one.json", "cut.json", "http://127.0.0.1:1/"]) { pick(v); await wait(); out.push(v + "=" + text("why")) }
pick("slow.json"); pick("poems.json"); await wait(); out.push(text("books") + "/" + text("why"));
document.body.append("[" + out.join(";") + "]");`
	send := func(s string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(s)) }
	}
	has(t, inChrome(t, "shelf", pick, map[string]http.HandlerFunc{
		"/novels.json": send(`[{"title": "Emma", "year": 1815}, {"title": "Middle<b>march", "year": "?"}, 7, {"year": 1}]`),
		"/poems.json":  send(`[{"title": "Fleurs", "year": 1857}]`),
		"/bad.json":    send(`[{"title": `),
		"/one.json":    send(`{"title": "Emma"}`),
		"/cut.json": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			w.Write([]byte(`[{"title"`))
		},
		"/slow.json": func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(300 * time.Millisecond)
			w.Write([]byte(`[{"title": "late"}]`))
		},
	}), "[Emma, 1815|Middle&lt;b&gt;march|no book|a book without a title/;none.json=the server says 404;bad.json=the shelf is no JSON: SyntaxError;one.json=the shelf is no list;"+
		"cut.json=the answer is cut short;http://127.0.0.1:1/=no answer;Fleurs, 1857/]")
}
