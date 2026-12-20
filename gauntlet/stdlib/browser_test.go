package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
)

// A BROWSER DECLARATION IS ITS INTERFACE'S MEMBER (ADR 0193 items 2 and 3). targets/browser
// is written by hand, by someone who read the standards, and checked three ways:
//
//   - against WebIDL: the member's result, name and required arguments, each set the one its
//     type erases to, and the host's text the one its kind gives, a method's `${self}.m(…)`,
//     an attribute's `${self}.a`, its setter's `${self}.a = ${v}`;
//   - against TypeScript's declaration, an independent derivation of the same standards: our
//     sets erased to its types are its types;
//   - against the browser, where Chrome is installed: the member is there.
//
// A `kept` parameter names its host's sentence. An interface's `: Parent` is its `include`.
// The faults, each refused: a method renamed, its result taken for another, an argument
// dropped, a null dropped, an inheritance and a kept parameter no row has.
func TestTheBrowsersDeclarationsAreItsInterfaces(t *testing.T) {
	rows := browserRows(t)
	load := func() *emit.Target {
		tg, err := emit.LoadTarget(filepath.Join(root, "targets", "browser"))
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	tg := load()
	for _, e := range checkBrowser(tg, rows) {
		t.Error(e)
	}
	mutate := func(what, name string, f func(p emit.Prim) emit.Prim) {
		m := load()
		p, ok := m.Prims.Get(name)
		if !ok {
			t.Fatalf("%s: no %s", what, name)
		}
		m.SetPrim(name, f(p))
		if len(checkBrowser(m, rows)) == 0 {
			t.Errorf("%s: accepted, the check cannot fail", what)
		}
	}
	const add = "browser/EventTarget.addEventListener"
	raw := emit.RawName("browser/document.getElementById")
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
	mutate("kept forgotten", add, func(p emit.Prim) emit.Prim { p.Kept = nil; return p })
	// console's: the value its log was declared to return until 2026-12-11, `undefined` in the standard; a variadic's
	// member at an arity its name does not say; a trailing optional of the wrong set
	mutate("console.log returning a value", "js/console.log", func(p emit.Prim) emit.Prim { p.Result = "any"; return p })
	mutate("log2 at one argument", "js/console.log2", func(p emit.Prim) emit.Prim { p.Args = p.Args[:1]; p.Form = "console.log(%s)"; return p })
	mutate("time's label of another set", "js/console.time", func(p emit.Prim) emit.Prim { p.Args = []string{"bool"}; return p })
	// a null dropped: the call declared as itself, with no retraction
	nn := load()
	p := nn.Prims.At(raw)
	nn.DeletePrim(raw)
	p.Name = "browser/document.getElementById"
	nn.SetPrim(p.Name, p)
	if len(checkBrowser(nn, rows)) == 0 {
		t.Error("a null dropped: accepted, the check cannot fail")
	}
	for _, drop := range []string{"Element : Node", "EventTarget.addEventListener kept", "Node.set_textContent"} {
		less := map[string][2]string{}
		for k, v := range rows {
			if k != drop {
				less[k] = v
			}
		}
		if len(checkBrowser(tg, less)) == 0 {
			t.Errorf("no row %s: accepted, the check cannot fail", drop)
		}
	}
	more := map[string][2]string{"Node.nodeName": {"readonly attribute DOMString nodeName;", "nodeName: string;"}}
	for k, v := range rows {
		more[k] = v
	}
	if len(checkBrowser(tg, more)) == 0 {
		t.Error("a row no declaration has: accepted, the check cannot fail")
	}
	inBrowser(t, rows)
}

func browserRows(t *testing.T) map[string][2]string {
	b, err := os.ReadFile(filepath.Join(root, "gauntlet", "stdlib", "browser-evidence.txt"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][2]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			t.Fatalf("a row has declaration, WebIDL and TypeScript: %q", line)
		}
		out[f[0]] = [2]string{f[1], f[2]}
	}
	return out
}

// browserMembers are the interfaces' own declarations, `Interface.member`, an included
// copy left out, whose declaration is checked at its interface.
func browserMembers(tg *emit.Target) map[string]emit.Prim {
	out := map[string]emit.Prim{}
	for n, p := range tg.Prims.All() {
		d := declOf(n)
		// THE JAVASCRIPT BASE'S CONSOLE is WHATWG's namespace, in the browser and Node alike, checked here with the
		// browser's own members (fraghost-research)
		if c, ok := strings.CutPrefix(d, "js/console."); ok {
			out["console."+core.Spell(c)] = p
			continue
		}
		if !strings.HasPrefix(d, "browser/") {
			continue
		}
		m := core.Spell(strings.TrimPrefix(d, "browser/"))
		// A NULLABLE RESULT'S CALL IS RAW (emit/retract.go), its declaration the
		// retraction's definition
		if d == n {
			p.Retract = nil
		} else {
			p.Retract = core.Name("Option")
		}
		iface := m[:strings.Index(m, ".")]
		if iface != "document" && len(p.Args) > 0 && p.Args[0] != "browser."+iface {
			out[m] = p // the receiver is not its interface: checked, and refused
			continue
		}
		inherited := false
		for _, up := range tg.Implements["browser."+iface] {
			if _, ok := tg.Prims.Get(strings.Replace(up, ".", "/", 1) + d[strings.LastIndex(d, "."):]); ok {
				inherited = true
			}
		}
		if !inherited {
			out[m] = p
		}
	}
	return out
}

var (
	idlMethod = regexp.MustCompile(`^(?:\[[^]]*\] )?(\S+) (\w+)\((.*)\);$`)
	idlAttr   = regexp.MustCompile(`^(?:\[[^]]*\] )?(readonly )?attribute (\S+) (\w+);$`)
	tsMethod  = regexp.MustCompile(`^(\w*)\((.*?)\): (.*);$`)
	tsAttr    = regexp.MustCompile(`^(?:readonly )?(\w+): (.*);$`)
)

// idlErased is a WebIDL type's set as our declarations write it, and its TypeScript.
func idlErased(ty string) (ours, ts string, nullable bool) {
	nullable = strings.HasSuffix(ty, "?")
	switch base := strings.TrimSuffix(ty, "?"); base {
	case "undefined":
		return core.UnitType, "void", nullable
	case "DOMString":
		return "string", "string", nullable
	case "boolean":
		return "bool", "boolean", nullable
	case "any":
		return "any", "any", nullable
	case "EventListener":
		return emit.CallbackPrefix + "browser.EventListener", "EventListenerOrEventListenerObject", nullable
	default:
		return "browser." + base, base, nullable
	}
}

func checkBrowser(tg *emit.Target, rows map[string][2]string) []error {
	var errs []error
	bad := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	used := map[string]bool{}
	member := browserMembers(tg)
	var names []string
	for m := range member {
		names = append(names, m)
	}
	sort.Strings(names)
	for _, m := range names {
		p := member[m]
		row, ok := rows[m]
		local := m[strings.Index(m, ".")+1:]
		// A VARIADIC'S FAMILY: `log2` is `log(any... data)`'s member at two arguments, `log` at one, Go's rule for its
		// variadics (B or Bk is B's family member at arity k); its row is B's
		if !ok {
			base := strings.TrimRight(local, "0123456789")
			if k, err := strconv.Atoi(strings.TrimPrefix(local, base)); err == nil && k >= 2 && len(p.Args) == k {
				if r, ok2 := rows[m[:strings.Index(m, ".")+1]+base]; ok2 && strings.Contains(r[0], "...") {
					row, ok, local = r, true, base
					used[m[:strings.Index(m, ".")+1]+base] = true
				}
			}
		}
		if !ok {
			bad("%s has no row", m)
			continue
		}
		used[m] = true
		recv, args := "%s", p.Args
		if strings.HasPrefix(m, "document.") {
			recv = "document"
		} else if strings.HasPrefix(m, "console.") {
			recv = "console" // a namespace, no receiver
		} else if len(args) > 0 {
			args = args[1:]
		}
		result := p.Result
		nullResult := p.Retract != nil
		if am := idlAttr.FindStringSubmatch(row[0]); am != nil {
			ours, ts, nullable := idlErased(am[2])
			tm := tsAttr.FindStringSubmatch(row[1])
			if nullable {
				ts += " | null"
			}
			if tm == nil || tm[1] != am[3] || tm[2] != ts {
				bad("%s: TypeScript's is %q, and WebIDL's erased is %s", m, row[1], ts)
			}
			if local == "set_"+am[3] {
				// a nullable attribute written with a value of the set is a write
				// of it: String ⊆ String + 1
				if am[1] != "" || len(args) != 1 || args[0] != ours || result != core.UnitType || p.Form != recv+"."+am[3]+" = %s" {
					bad("%s is not %q's setter: %v (%s) %s", m, row[0], args, result, p.Form)
				}
			} else if local != am[3] || len(args) != 0 || p.Form != recv+"."+am[3] || nullable != nullResult {
				bad("%s is not %q: %v (%s) %s", m, row[0], args, result, p.Form)
			}
			continue
		}
		im := idlMethod.FindStringSubmatch(row[0])
		if im == nil || im[2] != local {
			bad("%s: no member of WebIDL in %q", m, row[0])
			continue
		}
		ours, ts, nullable := idlErased(im[1])
		if nullable {
			ts += " | null"
		}
		tm := tsMethod.FindStringSubmatch(row[1])
		if tm == nil || tm[1] != local || tm[3] != ts {
			bad("%s: TypeScript's is %q, and WebIDL's erased is %s", m, row[1], ts)
			continue
		}
		var want []string
		tsArgs := strings.Split(tm[2], ", ")
		holes := []string{}
		for i, a := range strings.Split(im[3], ", ") {
			if a == "" {
				break
			}
			// A TRAILING OPTIONAL MAY BE PASSED: the declaration given `label` is the member's restriction to the
			// calls that pass it, TypeScript's `label?: string`
			optional := strings.HasPrefix(a, "optional ")
			if optional && len(want) >= len(args) {
				break
			}
			a = strings.TrimPrefix(a, "optional ")
			if d := strings.Index(a, " = "); d >= 0 {
				a = a[:d]
			}
			ty, name, _ := strings.Cut(a, " ")
			// A VARIADIC `T... data` at the declaration's arity k: k arguments of T, TypeScript's `...data: T[]`
			if et, ok := strings.CutSuffix(ty, "..."); ok {
				o, tt, _ := idlErased(et)
				if i >= len(tsArgs) || tsArgs[i] != "..."+name+": "+tt+"[]" {
					bad("%s: TypeScript's parameter %d is %v, and WebIDL's erased is ...%s: %s[]", m, i+1, tsArgs, name, tt)
				}
				for len(want) < len(args) {
					want, holes = append(want, o), append(holes, "%s")
				}
				break
			}
			o, tt, n := idlErased(ty)
			if n {
				tt += " | null"
			}
			tsName := name
			if optional {
				tsName += "?"
			}
			if i >= len(tsArgs) || tsArgs[i] != tsName+": "+tt {
				bad("%s: TypeScript's parameter %d is %v, and WebIDL's erased is %s: %s", m, i+1, tsArgs, tsName, tt)
			}
			want, holes = append(want, o), append(holes, "%s")
		}
		if strings.Join(args, "; ") != strings.Join(want, "; ") {
			bad("%s takes %v, and its interface %v", m, args, want)
		}
		form := fmt.Sprintf("%s.%s(%s)", recv, local, strings.Join(holes, ", "))
		if p.Form != form {
			bad("%s is %q, and its member's call %q", m, p.Form, form)
		}
		if nullable != nullResult || result != ours {
			bad("%s gives %s (%v), and its interface %q", m, result, p.Retract, im[1])
		}
		if len(p.Kept) > 0 {
			k, ok := rows[m+" kept"]
			if !ok || k[0] == "" {
				bad("%s keeps its function, and no sentence says so", m)
			}
		}
		if _, ok := rows[m+" kept"]; ok {
			used[m+" kept"] = true
			if len(p.Kept) == 0 {
				bad("%s's function is kept, and its declaration does not say so", m)
			}
		}
	}
	for sub, ups := range tg.Implements {
		if !strings.HasPrefix(sub, "browser.") {
			continue
		}
		for _, up := range ups {
			// the direct edge, or the closure of two
			r := strings.TrimPrefix(sub, "browser.") + " : " + strings.TrimPrefix(up, "browser.")
			if row, ok := rows[r]; ok {
				used[r] = true
				head := strings.Split(r, " : ")
				if row[0] != "interface "+r+" {" || !strings.HasPrefix(row[1], "interface "+head[0]+" extends "+head[1]) {
					bad("%s: its rows are of another interface", r)
				}
				continue
			}
			through := false
			for _, mid := range ups {
				_, a := rows[strings.TrimPrefix(sub, "browser.")+" : "+strings.TrimPrefix(mid, "browser.")]
				_, b := rows[strings.TrimPrefix(mid, "browser.")+" : "+strings.TrimPrefix(up, "browser.")]
				through = through || a && b
			}
			if !through {
				bad("%s is an edge no interface has", r)
			}
		}
	}
	if _, ok := tg.Callbacks["browser.EventListener"]; ok {
		used["EventListener"] = true
		c := tg.Callbacks["browser.EventListener"]
		if strings.Join(c.Types, ";") != "Event" || c.Result != core.UnitType {
			bad("EventListener is %v (%s), and its interface's handleEvent takes an Event and gives nothing", c.Types, c.Result)
		}
	}
	for r := range rows {
		if !used[r] {
			bad("the row %s is of nothing declared", r)
		}
	}
	return errs
}

// inBrowser asks Chrome for each member, where it is installed: an independent account
// of what is there.
func inBrowser(t *testing.T, rows map[string][2]string) {
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Log("Chrome is not installed, so the browser was not asked")
		return
	}
	var tests []string
	for r := range rows {
		i := strings.Index(r, ".")
		if i < 0 || strings.Contains(r, " ") {
			continue
		}
		m := strings.TrimPrefix(r[i+1:], "set_")
		obj := r[:i] + ".prototype"
		if r[:i] == "document" || r[:i] == "console" {
			obj = r[:i] // an object, not an interface: its members are its own (console a namespace, WebIDL §2.6)
		}
		tests = append(tests, fmt.Sprintf("(%q in %s)", m, obj))
	}
	sort.Strings(tests)
	ask := func(tests []string) string {
		dir := t.TempDir()
		page := filepath.Join(dir, "p.html")
		html := "<!doctype html><body><p id=r>?</p><script>document.getElementById('r').textContent = [" + strings.Join(tests, ", ") + "].join(' ')</script>"
		if err := os.WriteFile(page, []byte(html), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(chrome, "--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir="+filepath.Join(dir, "profile"),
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
	want := strings.TrimSpace(strings.Repeat("true ", len(tests)))
	if got := ask(tests); got != want {
		t.Errorf("Chrome has %s of %v", got, tests)
	}
	if got := ask([]string{`("addListener" in EventTarget.prototype)`}); got != "false" {
		t.Errorf("a member no browser has: Chrome answered %s, the check cannot fail", got)
	}
}
