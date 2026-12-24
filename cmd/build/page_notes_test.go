package build

import (
	"net/http"
	"testing"
	"time"
)

// pause answers after a while of the world's own time: Chrome's clock, which a test's page is run by, stands still while an answer is owed, so what another process of Chrome does meanwhile, a database, another site's frame, is done.
func pause(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) }

// NOTES KEPT BETWEEN VISITS, IN A PAGE (examples/page/notes.oro): what is written is there after a reload and in another frame of the same site, which draws again; what somebody else left in the store is taken for none, and a page the
// browser gives no store says so.
func TestNotesInABrowser(t *testing.T) {
	t.Parallel()
	const type3 = `const id = (n, d = document) => d.getElementById(n), wait = () => new Promise(done => setTimeout(done, 200));
const list = (d = document) => [...d.querySelectorAll("#notes li")].map(e => e.firstChild.data.trim()).join("|");
const add = s => { id("text").value = s; id("add").requestSubmit() };
const f = document.createElement("iframe"); f.src = "/plain";
const out = [];
localStorage.setItem("notes", "{no list"); add("milk"); add(""); add("<b>&"); add("tea");
out.push(list(), localStorage.getItem("notes"));
document.body.append(f); await new Promise(r => f.onload = r); await wait(); out.push(list(f.contentDocument));
id("notes").querySelectorAll("button")[1].click(); await wait(); out.push(list(), list(f.contentDocument));
id("notes").click(); out.push(list());
const big = "x".repeat(6000000); add(big); out.push(id("why").textContent, list()); // more than a store holds
add("jam"); out.push(id("why").textContent, list());
const g = document.createElement("iframe"); g.sandbox = "allow-scripts"; // a page of nobody's site, which has no store
g.srcdoc = '<p id="why"></p><script>' + (await (await fetch("notes.mjs")).text()).replaceAll("export ", "") + 'parent.postMessage(document.getElementById("why").textContent, "*")</scr' + 'ipt>';
const said = new Promise(r => onmessage = m => r(m.data));
document.body.append(g); for (let i = 0; i < 5; i++) await fetch("/pause"); out.push(await said); // Chrome's clock waits for the answer, while the other frame starts
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`
	const plain = `<!doctype html><p id="why"></p><ol id="notes"></ol><script type="module" src="notes.mjs"></script>`
	has(t, inChrome(t, "notes", type3, map[string]http.HandlerFunc{
		"/plain": func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(plain)) },
		"/pause": pause,
	}), `[milk|&lt;b&gt;&amp;|tea;["milk","&lt;b&gt;&amp;","tea"];milk|&lt;b&gt;&amp;|tea;milk|tea;milk|tea;milk|tea;not kept: QuotaExceededError;milk|tea;;milk|tea|jam;this browser keeps nothing for this page: SecurityError]`)
}
