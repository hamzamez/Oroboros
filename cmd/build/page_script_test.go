package build

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// scriptClaims are what targets/js says of JavaScript's own library that a wrong word of it would make false: each program's text, and what ECMA-262 says it writes, worked out by hand.
var scriptClaims = []struct{ what, oro, want string }{
	{"JSON.stringify answers a text", `written(JSON.stringify(Array.of("a\"b")))`, `["a\"b"]`},
	{"or none, of undefined", `written(JSON.stringify(js.at(js.Array(0), 0)))`, "no text"},
	{"or throws, of what holds itself", `a = js.Array(0); ignore(Array.push(a, a)); written(JSON.stringify(a))`, "TypeError"},
	{"JSON.parse", `case JSON.parse("{") { result.'ok(_) -> say("read"); result.'err(e) -> say(Error.name(e)) }`, "SyntaxError"},
	{"Object.keys is a table, its indices first", `m = js.object(); js.put(m, "b", 1); js.put(m, "a", 2); js.put(m, "7", 3); ks = Object.keys(m); js.put(m, "c", 4); say(decimal(len(ks)) ++ list(ks))`, "3 7 b a"},
	{"Object.values makes a new list", `m = js.object(); js.put(m, "a", 1); v = Object.values(m); w = Object.values(m); ignore(Array.push(v, 2)); say(js.text(Array.join(v, "-")) ++ " " ++ js.text(Array.join(w, "-")))`, "1-2 1"},
	{"Number.toFixed takes 0 to 100", `say(Number.toFixed(round(F64, 1.5), 0) ++ " " ++ decimal(String.length(Number.toFixed(round(F64, 1.5), 100))))`, "2 102"},
	{"Date.now is an integer", `n = Date.now(); say(if n > 1700000000000 && n - 1 < n { "whole" } else { "not" })`, "whole"},
	{"Array.slice makes a new array", `a = Array.of(1); b = Array.slice(a, 0, 1); ignore(Array.push(a, 2)); say(js.text(Array.join(b, "-")) ++ " " ++ js.text(Array.join(Array.slice(a, -1, 9), "-")))`, "1 2"},
	{"Array.concat, flat and from too", `a = Array.of(1); b = Array.concat(a, a); c = Array.flat(Array.of(a)); d = Array.from(a); ignore(Array.push(a, 2)); say(js.text(Array.join(b, "-")) ++ " " ++ js.text(Array.join(c, "-")) ++ " " ++ js.text(Array.join(d, "-")))`, "1-1 1 1"},
	{"Array.indexOf is an integer from -1", `a = Array.of("x"); ignore(Array.push(a, "x")); say(decimal(Array.indexOf(a, "x")) ++ decimal(Array.lastIndexOf(a, "x")) ++ decimal(Array.indexOf(a, "y")))`, "01-1"},
	{"Array.push answers the array, pop its last", `a = Array.push(js.Array(0), 5); say(js.text(js.String(Array.pop(a))) ++ " " ++ js.text(js.String(Array.pop(a))))`, "5 undefined"},
	{"String.length counts units", `say(decimal(String.length("a\u{1F600}")))`, "3"},
	{"String.charAt past the end is empty", `say("[" ++ js.text(String.charAt("ab", 1)) ++ js.text(String.charAt("ab", 2)) ++ js.text(String.charAt("ab", -1)) ++ "]")`, "[b]"},
	{"String.charCodeAt inside the text", `s = "\u{1F600}"; if 1 < String.length(s) { say(decimal(String.charCodeAt(s, 1))) } else { () }`, "56832"},
	{"String.codePointAt, or none", `say(point("\u{1F600}", 0) ++ " " ++ point("a", 1))`, "128512 none"},
	{"String.at, from the end, or none", `say(at("ab", -1) ++ " " ++ at("ab", 2))`, "b none"},
	{"String.slice counts from the end, substring from 0", `say(js.text(String.slice("abc", -2, 9)) ++ " " ++ js.text(String.substring("abc", -2, 2)))`, "bc ab"},
	{"String.indexOf is an integer from -1", `say(decimal(String.indexOf("abc", "c")) ++ decimal(String.indexOf("abc", "d")))`, "2-1"},
	{"String.split is a table", `t = String.split("a,,b", ","); say(decimal(len(t)) ++ list(t))`, "3 a  b"},
	{"String.fields makes a new array", `var a := String.fields(" a  b "); b = String.fields(" a  b "); if len(a) > 1 { a[1] := "c"; say(js.text(a[0]) ++ "-" ++ js.text(a[1]) ++ " " ++ js.text(Array.join(b, "-"))) } else { () }`, "a-c a-b"},
	{"String.repeat and padStart", `say(js.text(String.repeat("ab", 2)) ++ js.text(String.repeat("ab", 0)) ++ js.text(String.padStart("7", 3, "0")) ++ js.text(String.padStart("7", -3, "0")))`, "abab0077"},
	{"String.fromCharCode", `say(String.fromCharCode(233))`, "\u00e9"},
	{"String.replace reads its marks, once", `say(js.text(String.replace("aXbX", "X", "[$&]")) ++ js.text(String.replaceAll("aXbX", "X", "$$")))`, "a[X]bXa$b$"},
	{"Map.delete says whether it was there", "m = Map.new(); ignore(Map.`set`(m, 1, 2)); say(yes(Map.delete(m, 1)) ++ yes(Map.delete(m, 1)) ++ decimal(Map.size(m)))", "yesno0"},
	{"Set.delete too", `s = Set.new(); ignore(Set.add(s, 1)); say(decimal(Set.size(s)) ++ yes(Set.delete(s, 1)) ++ yes(Set.delete(s, 1)))`, "1yesno"},
	{"a size read before a change is what it was", "m = Map.new(); n = Map.size(m); h = Map.has(m, 1); ignore(Map.`set`(m, 1, 2)); say(decimal(n) ++ yes(h) ++ decimal(Map.size(m)) ++ yes(Map.has(m, 1)))", "0no1yes"},
	{"a call that writes 32-bit floats writes a table of the host's", `c = OfflineAudioContext.new3(1, 4, 8000); b = BaseAudioContext.createBuffer(c, 1, 4, 8000); var a := array { 1.5, 2.5, 3.5 }; AudioBuffer.copyToChannel(b, array { 0.25, 0.5, 0.75, 1.0 }, 0); AudioBuffer.copyFromChannel3(b, a, 0, 2); case num.numbers(F64, a) { 'some(t) -> say(double.decimal(t[0]) ++ " " ++ double.decimal(t[1]) ++ " " ++ double.decimal(t[2])); 'none -> say("none") }`, "0.75 1 3.5"},
	{"Math answers no number and never throws", `say(js.text(js.String(Math.sqrt(-1))) ++ " " ++ js.text(js.String(Math.log(0))) ++ " " ++ js.text(js.String(Math.round(round(F64, -2.5)))))`, "NaN -Infinity -2"},
	{"half a character is a text of JavaScript's and none of ours", `s = String.slice("\u{1F600}!", 0, 1); say(yes(js.valid(s)) ++ yes(js.valid(js.text(s))) ++ js.text(s) ++ js.text("whole"))`, "noyes\uFFFDwhole"},
	{"two halves that differ are two, and one text", `a = String.fromCharCode(55357); b = String.fromCharCode(55358); say(yes(a == b) ++ yes(js.text(a) == js.text(b)))`, "noyes"},
	{"String.fromCharCode of many", `say(String.fromCharCode(104, 105))`, "hi"},
	{"Math.max of none and of three", `say(js.text(js.String(Math.max())) ++ js.text(js.String(Math.max(1.5, 3.5, 2.5))))`, "-Infinity3.5"},
	{"JSON.stringify with its spaces", `case JSON.stringify(Array.of(1), js.null(), 1) { result.'ok(t) -> case t { 'some(s) -> say(decimal(String.length(s))); 'none -> () }; result.'err(_) -> () }`, "6"},
}

// JAVASCRIPT'S LIBRARY (targets/js/namespaces.oro, methods.oro) is as it is declared: each claim is a function of one program, run in Chrome, and what it writes is what the standard says. A claim that is false writes something else, so it
// writes what the line said before: `Set.delete` as a statement answered the set, `charAt` past the end undefined.
func TestJavaScriptsLibraryInABrowser(t *testing.T) {
	t.Parallel()
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("Chrome is not installed")
	}
	src := `use double
use num
use browser/AudioBuffer
use browser/BaseAudioContext
use browser/OfflineAudioContext
use js
use js/Array
use js/Date
use js/Error
use js/JSON
use js/Map
use js/Math
use js/Number
use js/Object
use js/Set
use js/String
use js/console
use result
fn say(s ∈ js.DOMString) { console.log(s) }
fn yes(b ∈ Bool) (String) { if b { "yes" } else { "no" } }
fn written(r ∈ result.Result(Option(String), js.Error)) {
    case r { result.'err(e) -> say(Error.name(e)); result.'ok(t) -> case t { 'none -> say("no text"); 'some(s) -> say(s) } }
}
fn point(s ∈ String, i ∈ 0..9) (String) { case String.codePointAt(s, i) { 'none -> "none"; 'some(n) -> decimal(n) } }
fn at(s ∈ String, i ∈ -9..9) (String) { case String.at(s, i) { 'none -> "none"; 'some(c) -> js.text(c) } }
fn list(t ∈ Array(js.DOMString)) (String) { loop s = "", i = 0 { i < len(t) -> again(s ++ " " ++ js.text(t[i]), i + 1); else -> s } }
`
	var calls, want []string
	for i, c := range scriptClaims {
		n := "claim" + string(rune('a'+i/26)) + string(rune('a'+i%26))
		src += "// " + c.what + "\nfn " + n + "() { " + c.oro + " }\n"
		calls = append(calls, "    "+n+"()")
		want = append(want, c.what+": "+c.want)
	}
	src += "export fn main() {\n" + strings.Join(calls, "\n") + "\n}\n"
	dir := t.TempDir()
	oro, mod := filepath.Join(dir, "script.oro"), filepath.Join(dir, "script.mjs")
	if err := os.WriteFile(oro, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", oro, "browser", mod, "../../lib", false, false, ""); err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	js, err := os.ReadFile(mod)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/script.mjs" {
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(js)
			return
		}
		w.Write([]byte(`<!doctype html><meta charset=utf-8><title>script</title><p id=r></p><script>
const said = [], end = () => { document.getElementById("r").textContent = "ZZ" + encodeURIComponent(said.join("\n")) + "ZZ" };
console.log = x => { said.push(typeof x == "string" ? x : "not a text: " + typeof x) };
onerror = m => { said.push("threw " + m); end() };
</script><script type=module src=script.mjs></script><script type=module>end()</script>`))
	}))
	defer srv.Close()
	chromes <- struct{}{}
	defer func() { <-chromes }()
	page := chromeOf(t, chrome, dir, srv.URL+"/", "--virtual-time-budget=5000")
	_, s, ok := strings.Cut(page, `id="r">ZZ`)
	if s, _, _ = strings.Cut(s, "ZZ"); !ok {
		t.Fatalf("the page came to no end:\n%s", page)
	}
	s, err = url.PathUnescape(s)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(s, "\n")
	if len(got) != len(want) {
		t.Fatalf("%d claims wrote %d lines:\n%s", len(want), len(got), s)
	}
	for i, c := range scriptClaims {
		is(t, c.what+": "+got[i], want[i])
	}
}
