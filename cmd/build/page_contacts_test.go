package build

import (
	"net/http"
	"testing"
)

// AN ADDRESS BOOK IN THE BROWSER'S DATABASE, IN A PAGE (examples/page/contacts.oro): people in the order of their names whatever the order they came in, a name kept again has the new number, the names that begin with a text alone are
// shown, also where two listings are asked at once, and another page of the site finds them.
func TestContactsInABrowser(t *testing.T) {
	t.Parallel()
	const type3 = `const id = (n, d = document) => d.getElementById(n), list = (d = document) => [...d.querySelectorAll("#people li")].map(e => e.textContent).join("|");
const out = [], see = async (want, ask = list) => { for (let i = 0; i < 50 && ask() !== want; i++) await fetch("/pause"); out.push(ask()) };
const add = (n, p) => { id("name").value = n; id("phone").value = p; id("add").requestSubmit() };
const begin = s => { id("with").value = s; id("with").dispatchEvent(new Event("input")) };
for (let i = 0; i < 10; i++) await fetch("/pause"); // the database opened
add("Zoë", "1"); await see("Zoë: 1"); add("Ada", "2"); add("Alan", "3"); add("Émile", "4"); add("Ada", "5"); await see("Ada: 5|Alan: 3|Zoë: 1|Émile: 4");
add("", "6"); out.push(id("why").textContent);
begin("Al"); await see("Alan: 3"); begin("q"); begin("A"); begin("Al"); begin("A"); await see("Ada: 5|Alan: 3");
begin("q"); await see("");
const f = document.createElement("iframe"); f.src = "/again"; document.body.append(f); await new Promise(r => f.onload = r); await see("Ada: 5|Alan: 3|Zoë: 1|Émile: 4", () => list(f.contentDocument));
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`
	const again = `<!doctype html><ul id="people"></ul><script type="module" src="contacts.mjs"></script>`
	has(t, inChrome(t, "contacts", type3, map[string]http.HandlerFunc{
		"/again": func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(again)) },
		"/pause": pause,
	}), "[Zoë: 1;Ada: 5|Alan: 3|Zoë: 1|Émile: 4;a person has a name;Alan: 3;Ada: 5|Alan: 3;;Ada: 5|Alan: 3|Zoë: 1|Émile: 4]")
}
