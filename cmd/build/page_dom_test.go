package build

import (
	"net/http"
	"testing"
	"time"
)

// A LIST KEPT AS ELEMENTS (examples/page/todo.oro): a thing is added by the form, ticked in its box and taken away by its button, the count asked of the page each time; blanks alone are no thing to do.
func TestTodoInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const log = [], left = () => log.push(document.getElementById("left").textContent), what = document.getElementById("what");
const add = s => { what.value = s; document.getElementById("add").requestSubmit(); left(); };
add("  bread "); add("<b>milk</b>"); add("   "); add("tea");
const items = () => document.querySelectorAll("#list li");
items()[0].querySelector("input").click(); left();
items()[1].querySelector("button").click(); left();
document.querySelector("#list span").click(); left();
document.body.append(log.join(";") + "|" + [...items()].map(i => i.querySelector("span").textContent).join(",") + "|" + what.value + "|")`
	has(t, inChrome(t, "todo", script, nil), "1 thing to do;2 things to do;2 things to do;3 things to do;2 things to do;1 thing to do;1 thing to do|bread,tea||")
}

// A FORM CHECKED AS IT IS TYPED (examples/page/signup.oro): each field's words are its own state's, the two passwords are one, and the form may go when every field may.
func TestSignupInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const at = id => document.getElementById(id), log = [];
const type = (id, s) => { at(id).value = s; at(id).dispatchEvent(new Event("input", {bubbles: true})); log.push(at(id).nextElementSibling.textContent + (at("go").disabled ? "" : "!") + at(id).ariaInvalid[0]); };
log.push(at("go").disabled);
type("email", "ada"); type("email", "ada@example.com"); type("age", "17"); type("age", ""); type("age", "36");
type("secret", "short"); type("secret", "long enough"); type("again", "long"); type("again", "long enough"); type("secret", "changed since"); type("again", "changed since");
document.body.append(log.join(";") + "|")`
	has(t, inChrome(t, "signup", script, nil), "true;this is no emailt;f;18 or moret;write somethingt;f;eight letters or moret;f;not the samet;!f;f;!f|")
}

// A TABLE SORTED BY ITS HEADS (examples/page/sorted.oro): numbers as numbers, words as words, rows alike in a column kept in their order both ways, and the head saying which way.
func TestSortedInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const log = [], heads = document.querySelectorAll("th");
const click = k => { heads[k].click(); log.push([...document.querySelectorAll("tbody tr")].map(r => r.cells[0].textContent[0]).join("") + [...heads].map(h => h.ariaSort?.[0] ?? "-").join("")); };
click(2); click(2); click(1); click(1); click(0);
document.body.append(log.join(";") + "|")`
	has(t, inChrome(t, "sorted", script, nil), "BNLRF--a;FRLNB--d;LNFRB-a-;BFRLN-d-;BFLNRa--|")
}

// A DRAWER THAT FOLLOWS THE POINTER (examples/page/drawer.oro): held between its two ends, a place between two pixels rounded, not moved by a pointer that does not hold it, open or shut when it is let go, and by a key.
func TestDrawerInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const drawer = document.getElementById("drawer"), handle = document.getElementById("handle"), log = [];
const now = () => log.push(drawer.style.transform.slice(11, -3) + drawer.ariaHidden[0]);
const pointer = (type, x) => { handle.dispatchEvent(new PointerEvent(type, {pointerId: 1, clientX: x})); now(); };
const key = k => { const e = new KeyboardEvent("keydown", {key: k, cancelable: true}); handle.dispatchEvent(e); now(); log.push(e.defaultPrevented); };
now(); pointer("pointermove", 50);
pointer("pointerdown", 5); pointer("pointermove", 95.4); pointer("pointermove", 1000); pointer("pointermove", -40); pointer("pointermove", 120); pointer("lostpointercapture", 0);
pointer("pointermove", 10);
pointer("pointerdown", 205); pointer("pointermove", 100); pointer("lostpointercapture", 0);
key("Enter"); key("a"); key(" ");
document.body.append(log.join(";") + "|")`
	has(t, inChrome(t, "drawer", script, nil), "-200t;-200t;-200t;-110f;0f;-200t;-85f;0f;0f;0f;-105f;-200t;0f;true;0f;false;-200t;true|")
}

// A LIST THAT GROWS AS IT IS SCROLLED (examples/page/feed.oro): as many lines as the page has room for and no more, more when its end is scrolled to, and an end. A frame is drawn in the machine's
// time and not in the page's, which Chrome hurries once the page is loaded: an image that does not come holds the load until the page has seen what it waits for.
func TestFeedInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const many = () => document.querySelectorAll("#list li").length, log = [], hold = new Image();
hold.src = "/hold"; document.body.append(hold);
const frames = async n => { for (; n > 0; n--) { await new Promise(requestAnimationFrame); if (many() != log.at(-1)) log.push(many()); } };
await frames(10);
const still = many();
for (let k = 0; k < 6; k++) { scrollTo(0, document.documentElement.scrollHeight); await frames(5); }
document.body.append("counts " + still + ":" + log.filter(n => n).join(";") + "|" + document.querySelector("#list li:last-child").textContent + "|");
fetch("/done")`
	done := make(chan struct{})
	held := map[string]http.HandlerFunc{"/done": func(http.ResponseWriter, *http.Request) { close(done) }, "/hold": func(http.ResponseWriter, *http.Request) {
		select {
		case <-done:
		case <-time.After(15 * time.Second):
		}
	}}
	has(t, inChrome(t, "feed", script, held), "counts 30:30;60;90;100|line 100|", ">no more<")
}

// WORDS MARKED IN A PAGE (examples/page/words.oro): each place a word stands, whatever its case and its element, twice in one text as well; a word cut in two by an element is not found; and the page is as it was when nothing is asked.
func TestWordsInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const box = document.getElementById("word"), all = document.querySelector("article"), was = all.innerHTML, log = [];
const find = s => { box.value = s; box.dispatchEvent(new Event("input")); log.push(document.getElementById("count").textContent + ":" + [...all.querySelectorAll("mark")].map(m => m.textContent).join(",")); };
find("sea"); log.push(all.querySelector("p").innerHTML.slice(0, 48)); find("EVERY"); find("everything"); find("every thing"); find("xyz"); find("e"); find(""); log.push(all.innerHTML === was, all.querySelector("p").childNodes.length);
document.body.append(log.join(";") + "@")`
	has(t, inChrome(t, "words", script, nil), "4:sea,sea,sea,sea;The &lt;mark&gt;sea&lt;/mark&gt; is", "2:every,every;1:everything;:;:;", ";:;true;5@")
}

// A SHEET WRITTEN BY HAND (examples/page/rules.oro): a rule typed styles the page, one that is none is the browser's error and changes nothing, and one clicked is gone.
func TestRulesInABrowser(t *testing.T) {
	t.Parallel()
	const script = `const box = document.getElementById("rule"), log = [], colour = () => getComputedStyle(document.querySelector("h1")).color;
const type = s => { box.value = s; box.dispatchEvent(new Event("change")); log.push(document.querySelectorAll("#rules li").length + (document.getElementById("why").textContent ? "?" : "") + colour()); };
type("h1{color:rgb(1,2,3)}"); type("h1 { color: rgb(4, 5, 6)"); type("h1 color"); type("p {} b {}"); type("li:hover { color: red }");
document.querySelectorAll("#rules li")[1].click(); log.push([...document.querySelectorAll("#rules li")].map(l => l.textContent).join("/") + colour());
document.body.append(log.join(";") + "|")`
	has(t, inChrome(t, "rules", script, nil), "1rgb(1, 2, 3);2rgb(4, 5, 6);2?rgb(4, 5, 6);2?rgb(4, 5, 6);3rgb(4, 5, 6);h1 { color: rgb(1, 2, 3); }/li:hover { color: red; }rgb(1, 2, 3)|")
}

// TABS THE ADDRESS KNOWS (examples/page/tabs.oro): a click and the arrows, round, put the tab in the address and the panel on the page; back goes to the one before; and an address that names none is the first's.
func TestTabsInABrowser(t *testing.T) {
	t.Parallel()
	const script = `await new Promise(f => addEventListener("load", f));
const log = [], tabs = [...document.querySelectorAll("[role=tab]")];
const now = () => log.push(location.hash + "=" + [...document.querySelectorAll("[role=tabpanel]")].filter(p => !p.hidden).map(p => p.id) + tabs.map(t => t.ariaSelected[0] + t.tabIndex).join(""));
const key = k => { document.activeElement.dispatchEvent(new KeyboardEvent("keydown", {key: k})); now(); };
const back = async () => { const gone = new Promise(f => addEventListener("popstate", f, {once: true})); history.back(); await gone; now(); };
now(); tabs[1].click(); now(); key("ArrowRight"); key("ArrowRight"); key("ArrowLeft"); key("x");
await back(); await back(); await back(); await back();
document.body.append(log.join(";") + "|")`
	has(t, inChrome(t, "tabs", script, nil), "=breadt0f-1f-1;#milk=milkf-1t0f-1;#tea=teaf-1f-1t0;#bread=breadt0f-1f-1;#tea=teaf-1f-1t0;#tea=teaf-1f-1t0;#bread=breadt0f-1f-1;#tea=teaf-1f-1t0;#milk=milkf-1t0f-1;=breadt0f-1f-1|")
}
