package stdlib

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/webidl"
	"github.com/hamzamez/oroboros/planted"
)

// A BROWSER DECLARATION IS ITS INTERFACE'S MEMBER (ADR 0193 items 2 and 3). targets/browser is every name two engines have, and gauntlet/stdlib/browser/ the lines it is read off, WebIDL's and TypeScript's
// (browser/README.md). Each declaration is checked three ways:
//
//   - against WebIDL: it is what the member's line gives (webidl.Page.Draft), its name, sets, result and host text, and every member is declared;
//   - against TypeScript, whose lines are another reading of the same standards: each call is one of its overloads (webidl.Page.Agrees), but where differs.tsv says which is right;
//   - against the browser, where Chrome is installed: the member is there.
//
// WHAT A STANDARD SAYS IN PROSE ALONE IS A PERSON'S: that a call throws, is pure, calls a function before it answers, answers something nobody else has. Each is a row of prose.tsv with its sentence, and no
// declaration says more than its line without one.
func TestTheBrowsersDeclarationsAreItsInterfaces(t *testing.T) {
	rows := browserRows(t)
	pg, err := webidl.Evidence(rows)
	if err != nil {
		t.Fatal(err)
	}
	prose, differs := threeColumns(t, "prose"), threeColumns(t, "differs")
	pg.Apart = map[string]bool{} // what is said of one count of arguments keeps it a declaration of its own
	for k := range prose {
		n, _, _ := strings.Cut(k, " ")
		pg.Apart[n] = true
	}
	files, _, _, _, members := pg.Draft()
	if members < 8000 {
		t.Fatalf("%d members: the rows are not the web's", members)
	}
	top := t.TempDir()
	drafted := filepath.Join(top, "targets")
	copyDir(t, filepath.Join(root, "lib"), filepath.Join(top, "lib"))
	for _, of := range []string{"js", "theory"} {
		copyDir(t, filepath.Join(root, "targets", of), filepath.Join(drafted, of))
	}
	files["browser"] = "glue js\nbackend js\n"
	os.MkdirAll(filepath.Join(drafted, "browser"), 0o755)
	for f, text := range files {
		if err := os.WriteFile(filepath.Join(drafted, "browser", f+".oro"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	load := func(dir string) *emit.Target {
		tg, err := emit.LoadTarget(filepath.Join(dir, "browser"))
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	draft, tg := load(drafted), load(filepath.Join(root, "targets"))
	answers, lines := answersOf(t, filepath.Join(root, "targets")), answersOf(t, drafted)
	for _, e := range checkPage(tg, draft, prose, answers, lines) {
		t.Error(e)
	}
	for _, e := range checkTypeScript(pg.Disagree, differs) {
		t.Error(e)
	}
	inBrowser(t, pg)
	for _, e := range shown(t, prose) {
		t.Error(e)
	}
	if !planted.Due(t) {
		return
	}
	mutate := func(what, name string, f func(p emit.Prim) emit.Prim) {
		p, ok := tg.Prims.Get(name)
		if !ok {
			t.Fatalf("%s: no %s", what, name)
		}
		tg.SetPrim(name, f(p))
		if len(checkPage(tg, draft, prose, answers, lines)) == 0 {
			t.Errorf("%s: accepted, the check cannot fail", what)
		}
		tg.SetPrim(name, p)
	}
	const add = "browser/EventTarget.addEventListener"
	mutate("a method renamed", add, func(p emit.Prim) emit.Prim {
		p.Form = strings.Replace(p.Form, "addEventListener", "addListener", 1)
		return p
	})
	mutate("an argument dropped", add, func(p emit.Prim) emit.Prim { p.Args = p.Args[:2]; return p })
	mutate("a result taken for another", add, func(p emit.Prim) emit.Prim { p.Result = "string"; return p })
	mutate("an argument of another set", add, func(p emit.Prim) emit.Prim {
		p.Args = append([]string(nil), p.Args...)
		p.Args[1] = "bool"
		return p
	})
	mutate("pure, by nobody's word", add, func(p emit.Prim) emit.Prim { p.Pure = true; return p })
	mutate("a function given back, by nobody's word", add, func(p emit.Prim) emit.Prim { p.Back = map[string]bool{"callback": true}; return p })
	raw := emit.RawName("browser/document.getElementById")
	null := tg.Prims.At(raw) // a nullable's call is raw, and its declaration the retraction's
	as := null
	as.Name = declOf(raw)
	tg.DeletePrim(raw)
	tg.SetPrim(as.Name, as)
	if len(checkPage(tg, draft, prose, answers, lines)) == 0 {
		t.Error("a null dropped: accepted, the check cannot fail")
	}
	tg.DeletePrim(as.Name)
	tg.SetPrim(raw, null)
	gone, _ := tg.Prims.Get(add)
	tg.DeletePrim(add)
	if len(checkPage(tg, draft, prose, answers, lines)) == 0 {
		t.Error("a member not declared: accepted, the check cannot fail")
	}
	tg.SetPrim(add, gone)
	if len(checkPage(tg, draft, map[string][2]string{"Node.nodeName throws": {"-", "it does not"}}, answers, lines)) == 0 {
		t.Error("a sentence no declaration has: accepted, the check cannot fail")
	}
	for what, row := range map[string][2]string{"a throw that is none": {`document.querySelector("li")`, "SyntaxError"}, "another error": {`document.querySelector("li[")`, "TypeError"},
		"what is no JavaScript": {`document.querySelector(`, "SyntaxError"}} {
		if _, err := os.Stat(chromePath()); err == nil && len(shown(t, map[string][2]string{"Document.querySelector throws": row})) == 0 {
			t.Errorf("%s: accepted, the check cannot fail", what)
		}
	}
	was := answers["Document.querySelector"]
	answers["Document.querySelector"] = "result.Result(browser.Element, js.Error)"
	if len(checkPage(tg, draft, prose, answers, lines)) == 0 {
		t.Error("a null dropped of a call that throws: accepted, the check cannot fail")
	}
	answers["Document.querySelector"] = was
	// TypeScript's: a member it does not answer so, and a difference that is none
	rows["dom"] = strings.Replace(rows["dom"], "\tElement? getElementById(", "\tEvent? getElementById(", 1)
	if less, err := webidl.Evidence(rows); err != nil {
		t.Error(err)
	} else if less.Draft(); less.Disagree["Document.getElementById"] == "" {
		t.Error("an event where TypeScript says an element: accepted, the check cannot fail")
	}
	if len(checkTypeScript(pg.Disagree, map[string][2]string{"Node.nodeName": {"WebIDL", "it does not"}})) < 2 {
		t.Error("a difference that is none: accepted, the check cannot fail")
	}
}

func copyDir(t *testing.T, from, to string) {
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
}

// browserRows are the evidence's files, WebIDL's and TypeScript's lines.
func browserRows(t *testing.T) map[string]string {
	fs, _ := filepath.Glob(filepath.Join(root, "gauntlet", "stdlib", "browser", "*.tsv"))
	out := map[string]string{}
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.TrimSuffix(filepath.Base(f), ".tsv"); !strings.HasPrefix(n, "prose") && n != "differs" {
			out[n] = string(b)
		}
	}
	return out
}

// threeColumns are the rows a person wrote: prose.tsv's, a declaration and what it says, where the standard does, its sentence; differs.tsv's, a member, which account is right, why.
func threeColumns(t *testing.T, file string) map[string][2]string {
	files, _ := filepath.Glob(filepath.Join(root, "gauntlet", "stdlib", "browser", file+"*.tsv"))
	all := ""
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		all += string(b)
	}
	out := map[string][2]string{}
	for i, line := range strings.Split(all, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 || f[1] == "" || f[2] == "" {
			t.Fatalf("%s.tsv:%d: a row has three columns: %q", file, i+1, line)
		}
		if _, two := out[f[0]]; two {
			t.Fatalf("%s.tsv:%d: %s is said twice", file, i+1, f[0])
		}
		out[f[0]] = [2]string{f[1], f[2]}
	}
	return out
}

// checkTypeScript holds each disagreement of the two accounts to a row, and each row to one.
func checkTypeScript(disagree map[string]string, differs map[string][2]string) (errs []error) {
	used := map[string]bool{}
	for m, why := range disagree {
		of, name, _ := strings.Cut(m, ".")
		ok := false
		for r := range differs { // a member's row is each of its calls'
			i, n, _ := strings.Cut(r, ".")
			if i == of && (n == name || strings.TrimPrefix(name, "set_") == n || strings.HasPrefix(strings.TrimPrefix(name, "set_"), n) && strings.ContainsAny(strings.TrimPrefix(strings.TrimPrefix(name, "set_"), n)[:1], "0123456789_")) {
				used[r], ok = true, true
			}
		}
		if !ok {
			errs = append(errs, fmt.Errorf("%s: %s, and differs.tsv does not say which is right", m, why))
		}
	}
	for r := range differs {
		if !used[r] {
			errs = append(errs, fmt.Errorf("differs.tsv: %s differs in nothing", r))
		}
	}
	return errs
}

// answersThrown says a throwing call answers, where it does not throw, what its line does: nothing is `()`, and a name the line gives its answer stands outside.
func answersThrown(a, l string) bool {
	name, set, named := strings.Cut(l, " ∈ ")
	if !named || strings.ContainsAny(name, "(, ") {
		name, set = "", l
	} else {
		name += " ∈ "
	}
	if set == "" {
		set = "()"
	}
	return a == name+"result.Result("+set+", js.Error)"
}

// answersOf are what each declaration of a folder says it answers, as it is written.
func answersOf(t *testing.T, dir string) map[string]string {
	files, err := filepath.Glob(filepath.Join(dir, "browser", "*.oro"))
	if err != nil || len(files) == 0 {
		t.Fatal(err, "no file")
	}
	out := map[string]string{}
	head := regexp.MustCompile("^    pub fn `?([^`(]+)`?\\(.*?\\) \\((.*?)\\)(?: pure| throws| variadic| where .*| ensure .*)* \\{ host")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		mod := ""
		for _, line := range strings.Split(string(b), "\n") {
			if m, ok := strings.CutPrefix(line, "module "); ok {
				mod = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(m, "browser"), "/"), " {")
			} else if m := head.FindStringSubmatch(line); m != nil {
				out[strings.TrimPrefix(mod+"."+m[1], ".")] = m[2]
			}
		}
	}
	return out
}

var constructor = regexp.MustCompile(`^new\d*([-_~].*)?$`)

// checkPage compares what is written with what the lines give, declaration by declaration: an interface's own, what it takes from one above it being that one's.
func checkPage(tg, draft *emit.Target, prose map[string][2]string, answers, lines map[string]string) (errs []error) {
	bad := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	used := map[string]bool{}
	names := map[string]bool{}
	for _, x := range []*emit.Target{tg, draft} {
		for n := range x.Prims.All() {
			if strings.HasPrefix(declOf(n), "browser") {
				names[n] = true
			}
		}
	}
	inherited := func(n string) bool {
		d := declOf(n)
		at := strings.LastIndex(d, ".")
		if constructor.MatchString(d[at+1:]) { // it is its interface's own, whatever is above it
			return false
		}
		for _, up := range tg.Implements[strings.Replace(d[:max(at, 0)], "/", ".", 1)] {
			above := strings.Replace(up, ".", "/", 1) + d[at:]
			if _, ok := draft.Prims.Get(above); ok {
				return true
			}
			if _, ok := draft.Prims.Get(emit.RawName(above)); ok {
				return true
			}
		}
		return false
	}
	for n := range names {
		if strings.Contains(n, "#seg") { // a segment's variant, the loader's of a table a call writes
			continue
		}
		m := core.Spell(strings.TrimPrefix(strings.TrimPrefix(declOf(n), "browser"), "/"))
		h, ok := tg.Prims.Get(n)
		d, told := draft.Prims.Get(n)
		if !ok || !told { // a call that throws is raw where its line's is not
			if r, is := tg.Prims.Get(emit.RawName(n)); !ok && is && r.Throws {
				h, ok = r, true
			} else if r, is := draft.Prims.Get(declOf(n)); !told && is && h.Throws {
				d, told = r, true
			}
		}
		switch {
		case !ok && !told:
			continue
		case inherited(n): // what its interface's own row says is not asked again, and a row of its own may say it
			if _, said := prose[m+" throws"]; said && h.Throws {
				used[m+" throws"] = true
			}
			if _, said := prose[m+" where"]; said && h.Where != nil {
				used[m+" where"] = true
			}
			continue
		case !ok:
			bad("%s is not declared: %s", m, d.Form)
			continue
		case !told:
			bad("%s is no line's", m)
			continue
		}
		if _, shorter := core.Shorter(declOf(n)); shorter && len(h.Args) == len(d.Args) { // the reader's of the whole declaration (ADR 0280), which is held to its line
			continue
		}
		say := func(what string, differs bool) {
			key := m + " " + what
			if _, ok := prose[key]; ok && differs {
				used[key] = true
			} else if differs {
				bad("%s: %s, and prose.tsv has no sentence for it", m, what)
			}
		}
		form, result, line := h.Form, append([]string{h.Result}, h.Results...), d.Form
		if h.Throws {
			form = h.Call
		}
		if d.Throws {
			line = d.Call
		}
		same := func(a, b any) bool { return fmt.Sprint(a) == fmt.Sprint(b) }
		if form != line || h.Kind != d.Kind && !h.Throws {
			bad("%s is %q, and its line's %q", m, form, line)
		}
		args, writes := append([]string(nil), h.Args...), false // a table the call writes, `inout`, is the line's table: that it is written is a promise
		for i, a := range args {
			if i < len(d.Args) && strings.HasPrefix(a, "buffer ") && d.Args[i] == "array "+a[len("buffer "):] {
				args[i], writes = d.Args[i], true
			}
		}
		if !same(args, d.Args) || h.Variadic != d.Variadic {
			bad("%s takes %v, and its line's %v", m, h.Args, d.Args)
		}
		if _, ok := prose[m+" throws"]; ok && h.Throws { // for a reason of its own beside its line's
			used[m+" throws"] = true
		}
		say("throws", h.Throws && !d.Throws)
		say("where", h.Where != nil || !same(h.Bounds, d.Bounds)) // or a parameter's two ends, taken from it
		if d.Throws && !h.Throws {
			bad("%s throws by its line, being in a secure context alone", m)
		}
		if a, l := answers[m], lines[m]; h.Throws && !answersThrown(a, l) && !(d.Throws && a == l) { // what is missing is in no word of a raw declaration, so it is asked of the text
			bad("%s answers %q, and its line's %q: a call that throws answers result.Result(%s, js.Error)", m, a, l, l)
		}
		say("pure", h.Pure && !d.Pure)
		if d.Pure && !h.Pure {
			bad("%s is pure by its line", m)
		}
		say("answers", !h.Throws && !(writes && d.Result == core.UnitType) && (!same(result, append([]string{d.Result}, d.Results...)) || !same(h.Retract, d.Retract)))
		say("promises", writes || !same(h.Ensures, d.Ensures) || !same(h.New, d.New) || !same(h.Back, d.Back) || !same(h.Unwritten, d.Unwritten) || !same(h.Takes, d.Takes) || !same(h.Alone, d.Alone))
	}
	for sub, ups := range tg.Implements {
		if strings.HasPrefix(sub, "browser.") && !sameSet(ups, draft.Implements[sub]) {
			bad("%s is below %v, and its interface below %v", sub, ups, draft.Implements[sub])
		}
	}
	for n, c := range draft.Callbacks {
		if h := tg.Callbacks[n]; strings.HasPrefix(n, "browser.") && fmt.Sprint(h.Types, h.Result) != fmt.Sprint(c.Types, c.Result) {
			bad("%s is %v (%s), and its line's %v (%s)", n, h.Types, h.Result, c.Types, c.Result)
		}
	}
	for r := range prose {
		if !used[r] {
			bad("prose.tsv: %s is said of no declaration", r)
		}
	}
	return errs
}

func sameSet(a, b []string) bool {
	a, b = slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b))
	return slices.Equal(a, b)
}

func chromePath() string {
	return filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
}

// shown runs each row's expression in Chrome, in a page of 127.0.0.1 so that it has a secure context's names, and compares what it gives, or the name of what it throws, awaited where it is a promise. A row that names the standard's
// address is not run, and is counted.
func shown(t *testing.T, prose map[string][2]string) (errs []error) {
	if _, err := os.Stat(chromePath()); err != nil {
		return nil
	}
	var keys, exprs []string
	read := 0
	for _, k := range slices.Sorted(maps.Keys(prose)) {
		if strings.HasPrefix(prose[k][0], "https://") {
			read++
			continue
		}
		keys = append(keys, k)
		exprs = append(exprs, prose[k][0])
	}
	got := gives(t, exprs)
	for i, k := range keys {
		if got[i] != prose[k][1] {
			errs = append(errs, fmt.Errorf("%s: %s gives %s in Chrome, and its row says %s", k, exprs[i], got[i], prose[k][1]))
		}
	}
	if len(prose) > 1 {
		t.Logf("%d sentences shown by Chrome, %d read in a standard", len(keys), read)
	}
	return errs
}

// gives is what each expression gives in Chrome, awaited, or the name of what it throws: each is run in a frame of its own, so that none is left what another did to its page.
func gives(t *testing.T, exprs []string) []string {
	js, err := json.Marshal(exprs)
	if err != nil {
		t.Fatal(err)
	}
	const frame = `<!doctype html><meta charset=utf-8><title>shown</title><p id=r>?</p><ul id=list><li class=a>one</li><li>two</li></ul><input id=box><canvas id=canvas></canvas><script type=module>
const F = Object.getPrototypeOf(async function () {}).constructor, i = Number(location.search.slice(1)), say = parent.say, e = parent.exprs[i];
let f, r;
try { f = new F("return (" + e + "\n)") } catch (x) { r = "no JavaScript: " + x.message }
try { r ??= String(await f()) } catch (x) { r = String(x?.name) }
say(i, r)</script>`
	drive := `<!doctype html><meta charset=utf-8><title>shown</title><body><script>
var exprs = ` + strings.ReplaceAll(string(js), "</", "<\\/") + `, out = [], say;
(async () => {
	for (let i = 0; i < exprs.length; i++) {
		const f = document.createElement("iframe");
		f.src = "/frame?" + i;
		out[i] = await new Promise(k => { say = (j, r) => { if (j === i) k(r) }; setTimeout(() => k("no answer in 20 s"), 20000); document.body.append(f) });
		f.remove();
		if (i % 20 === 19) fetch("/at", {method: "POST"});
	}
	fetch("/end", {method: "POST", body: JSON.stringify(out)});
})()</script>`
	var mu sync.Mutex
	var got []string
	since := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.Method == "POST" && (r.URL.Path == "/at" || r.URL.Path == "/end") {
			mu.Lock()
			defer mu.Unlock()
			since = time.Now()
			if r.URL.Path == "/end" {
				json.NewDecoder(r.Body).Decode(&got)
			}
		} else if r.URL.Path == "/frame" {
			io.WriteString(w, frame)
		} else {
			io.WriteString(w, drive)
		}
	}))
	defer srv.Close()
	inChrome(t, srv.URL+"/", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return got != nil || time.Since(since) > 2*time.Minute
	})
	if len(got) != len(exprs) {
		t.Fatalf("Chrome came to no end of the expressions: %d answers of %d", len(got), len(exprs))
	}
	return got
}

// inBrowser asks Chrome for each member, where it is installed: an independent account of what is there. Two engines have each, by TypeScript's word, and Chrome may be neither, so few may be missing.
func inBrowser(t *testing.T, pg *webidl.Page) {
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Log("Chrome is not installed, so the browser was not asked")
		return
	}
	var tests, names []string
	for n, def := range pg.Defs {
		if def.Kind != "interface" || strings.Contains(def.Exts, "Exposed=") && !strings.Contains(def.Exts, "Window") {
			continue
		}
		for _, m := range def.Members {
			if m.Kind != "attribute" && m.Kind != "operation" {
				continue
			}
			at := ".prototype"
			if m.Static {
				at = ""
			}
			names = append(names, n+"."+m.Name)
			tests = append(tests, fmt.Sprintf("%q, %q, %q", n, at, m.Name))
		}
	}
	ask := func(tests []string) string {
		dir := t.TempDir()
		page := filepath.Join(dir, "p.html")
		html := "<!doctype html><body><p id=r>?</p><script>const xs = [" + strings.Join(tests, ", ") + "]; let r = '';\n" +
			"for (let i = 0; i < xs.length; i += 3) { const o = window[xs[i]]; r += !o ? '-' : xs[i + 2] in window || (xs[i + 1] ? xs[i + 2] in (o.prototype || {}) : xs[i + 2] in o) ? '1' : '0' }\n" +
			"document.getElementById('r').textContent = r</script>"
		if err := os.WriteFile(page, []byte(html), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(chrome, "--headless=new", "--disable-component-update", "--disable-background-networking", "--disable-gpu", "--no-first-run", "--user-data-dir="+filepath.Join(dir, "profile"),
			"--dump-dom", "file:///"+filepath.ToSlash(page))
		timer := time.AfterFunc(60*time.Second, func() { _ = cmd.Process.Kill() })
		b, _ := cmd.Output()
		timer.Stop()
		time.Sleep(500 * time.Millisecond) // its children let the profile go
		m := regexp.MustCompile(`<p id="r">([^<]*)</p>`).FindSubmatch(b)
		if m == nil {
			t.Fatalf("Chrome answered nothing: %s", b)
		}
		return string(m[1])
	}
	got := ask(append(tests, `"EventTarget", ".prototype", "addListener"`))
	if len(got) != len(tests)+1 || got[len(got)-1] != '0' {
		t.Fatalf("Chrome answered %d of %d, and of a member no browser has %q", len(got), len(tests)+1, got[len(got)-1:])
	}
	var missing []string
	there := 0
	for i, c := range got[:len(tests)] {
		if c == '1' {
			there++
		} else if c == '0' {
			missing = append(missing, names[i])
		}
	}
	sort.Strings(missing)
	t.Logf("Chrome has %d of %d members, and %d of an interface it has not: not %v", there, len(tests), len(tests)-there-len(missing), missing)
	if there*20 < len(tests)*19 {
		t.Errorf("Chrome has %d of %d members", there, len(tests))
	}
}
