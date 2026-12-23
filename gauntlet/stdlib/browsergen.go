//go:build ignore

// browsergen writes the first draft of the browser's declarations off the web's standards, and the evidence they are checked against. A draft claims the least: what a call takes and answers, that it is an
// effect, that a function given to it is kept and called in no order. What the prose alone says, that a call throws, is pure, calls a function before it answers, is written by whoever reads it, by hand.
//
//	go run gauntlet/stdlib/browsergen.go -data DIR -out DIR        every file, into a folder of its own, to be compared with what is written
//	go run gauntlet/stdlib/browsergen.go -data DIR -rows DIR       the evidence, gauntlet/stdlib/browser/
//
// DIR of -data holds webref-idl-3.88.0 and types-web-0.0.367, two archives of the npm registry (gauntlet/stdlib/browser/README.md).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/webidl"
)

var (
	d     webidl.IDL
	ts    *webidl.TS
	types string
)

func known(n string) bool {
	def := d.Defs[n]
	if def == nil {
		return false
	}
	switch def.Kind {
	case "interface", "dictionary":
		return ts.Members[n] != nil
	case "namespace":
		return ts.Statics[n] != nil || strings.Contains(types, "declare namespace "+n+" {")
	}
	return strings.HasPrefix(def.Kind, "callback") || regexp.MustCompile(`(?m)^(type|interface) `+n+`\b`).MatchString(types)
}

// file is where an interface is written: its standard's, and HTML's in four.
func file(def *webidl.Def) string {
	if def.Spec != "html" {
		return strings.ReplaceAll(strings.ToLower(def.Spec), "-", "_")
	}
	switch n := def.Name; {
	case strings.HasPrefix(n, "HTML") && strings.HasSuffix(n, "Element"):
		return "html_elements"
	case regexp.MustCompile(`Canvas|^Image(Bitmap|Data)|Path2D|TextMetrics`).MatchString(n):
		return "html_canvas"
	}
	return "html"
}

func q(name string) string { return core.Spell(name) }

var word = regexp.MustCompile(`\W+`)

// constant is an enum's value as a name.
func constant(v string) string {
	n := strings.Trim(word.ReplaceAllString(v, "_"), "_")
	if n == "" {
		return "empty"
	}
	if n[0] >= '0' && n[0] <= '9' {
		n = "_" + n
	}
	return q(n)
}

func res(s webidl.Set) string {
	if s.Null {
		return "Option(" + s.J + ")"
	}
	return s.J
}

func declaration(c webidl.Call, iface, self string) string {
	var ps []string
	if self != "" {
		ps = append(ps, "self ∈ browser."+iface)
	}
	var ens []string
	for i, p := range c.Params {
		s := c.Sets[i]
		ps = append(ps, q(p.Name)+" ∈ "+s.J)
		if s.Copied {
			ens = append(ens, fmt.Sprintf("%s' == %s && %s' ↦ _", q(p.Name), q(p.Name), q(p.Name)))
		}
	}
	r := res(c.Res)
	switch {
	case c.Res.New:
		r = "r ∈ " + r
		ens = append(ens, "r ↦ _")
	}
	kind, pure, ensure := "expr", "", ""
	if n := len(c.Params); n > 0 && c.Params[n-1].Variadic {
		pure = " variadic"
	}
	if c.Stmt {
		kind = "stmt"
	}
	if c.Pure {
		pure = " pure"
	}
	if len(ens) > 0 {
		ensure = " ensure " + strings.Join(ens, " && ")
	}
	if r != "()" {
		r = "(" + r + ")"
	}
	form := c.Form
	for _, p := range c.Params {
		form = strings.ReplaceAll(form, "${"+p.Name+"}", "${"+strings.Trim(q(p.Name), "`")+"}")
	}
	return fmt.Sprintf("pub fn %s(%s) %s%s%s { host %s %q }", q(c.Name), strings.Join(ps, ", "), r, pure, ensure, kind, form)
}

// below says every member of a is one of b.
func below(a, b webidl.Set) bool {
	if a.J == b.J || b.J == "browser.Value" || b.J == "String" && d.Defs[strings.TrimPrefix(a.J, "browser.")] != nil && d.Defs[strings.TrimPrefix(a.J, "browser.")].Kind == "enum" {
		return a.Null == b.Null || b.Null
	}
	for x := d.Defs[strings.TrimPrefix(a.J, "browser.")]; x != nil && x.Parent != ""; x = d.Defs[x.Parent] {
		if "browser."+x.Parent == b.J {
			return a.Null == b.Null || b.Null
		}
	}
	return false
}

var calls = map[string]map[string]webidl.Call{}

// own is c's name on interface n: with its result's set where an interface above has one of the name that answers or takes another, BeforeUnloadEvent's returnValue, a text where every
// Event's is a truth value.
func own(n string, c webidl.Call) string {
	for p := d.Defs[n].Parent; p != "" && known(p); p = d.Defs[p].Parent {
		if calls[p] == nil {
			calls[p] = map[string]webidl.Call{}
			for _, g := range groups(d.Members(p)) {
				if m := g[0]; !m.Static && (m.Kind == "attribute" || m.Kind == "operation") && len(ts.Of(p, m.Name, false)) > 0 {
					for _, x := range d.Calls(p, "${self}", g, known) {
						if x.Why == "" {
							calls[p][x.Name] = x
						}
					}
				}
			}
		}
		up, ok := calls[p][c.Name]
		if !ok {
			continue
		}
		fits := len(up.Sets) == len(c.Sets) && below(c.Res, up.Res)
		for i := 0; fits && i < len(c.Sets); i++ {
			fits = up.Sets[i].J == c.Sets[i].J && up.Sets[i].Null == c.Sets[i].Null
		}
		if !fits {
			tag := c.Res.Tag
			for _, s := range c.Sets {
				tag = s.Tag
			}
			return c.Name + "_" + tag
		}
	}
	return c.Name
}

// groups are an interface's members by name, overloads together, in the standard's order.
func groups(ms []webidl.Member) (out [][]webidl.Member) {
	at := map[string]int{}
	for _, m := range ms {
		k := m.Kind + " " + m.Name
		if i, ok := at[k]; ok {
			out[i] = append(out[i], m)
			continue
		}
		at[k] = len(out)
		out = append(out, []webidl.Member{m})
	}
	return out
}

// prelude is what every declaration stands on: what a page's `any` is, and a promise.
const prelude = `axiom Any ⊆ browser.Value
module browser {
    // VALUE is what the standards call any: whatever a page can hold. Each set is below it, and a member of it is asked what it is: an interface's by its prototype, as.
    pub set Value = host "any"
    pub fn as(T ⊆ browser.Value) {
        fn(x ∈ browser.Value) (Option(T)) pure { host expr "((x) => x instanceof ${T} ? x : null)(${x})" }
    }
    pub set Promise(T) = host "Promise<${T}>"
    pub set Record = host "object"
    pub set ArrayBuffer = host "ArrayBuffer"
    pub set SharedArrayBuffer = host "SharedArrayBuffer"
    pub set DataView = host "DataView"
    module Promise {
        pub fn then(T ⊆ browser.Value) {
            fn(self ∈ browser.Promise(T), onFulfilled ∈ fn(value ∈ T) ()) () { host stmt "${self}.then(${onFulfilled})" }
        }
        pub fn then2(T ⊆ browser.Value) {
            fn(self ∈ browser.Promise(T), onFulfilled ∈ fn(value ∈ T) (), onRejected ∈ fn(reason ∈ browser.Value) ()) () { host stmt "${self}.then(${onFulfilled}, ${onRejected})" }
        }
    }
`

func main() {
	data := flag.String("data", "../oroboros-data", "the folder of the two archives")
	out := flag.String("out", "", "write the declarations into this folder")
	rows := flag.String("rows", "", "write the evidence into this folder")
	flag.Parse()
	fs, _ := filepath.Glob(filepath.Join(*data, "webref-idl-3.88.0", "package", "*.idl"))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		if err := d.Read(strings.TrimSuffix(filepath.Base(f), ".idl"), string(b)); err != nil {
			log.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(*data, "types-web-0.0.367", "package", "index.d.ts"))
	if err != nil {
		log.Fatal(err)
	}
	types = string(b)
	ts = webidl.ReadTS(types)
	var names []string
	for n := range d.Defs {
		if known(n) && n != "console" { // the JavaScript layer's (targets/js)
			names = append(names, n)
		}
	}
	sort.Strings(names)
	text := map[string]*strings.Builder{}
	at := func(m map[string]*strings.Builder, k string) *strings.Builder {
		if m[k] == nil {
			m[k] = &strings.Builder{}
		}
		return m[k]
	}
	evidence := map[string]*strings.Builder{}
	var sets, axioms strings.Builder
	members, walls := 0, map[string]int{}
	for _, n := range names {
		def := d.Defs[n]
		f := file(def)
		var body strings.Builder
		ev := at(evidence, f)
		line := func(s string) { fmt.Fprintf(&body, "    %s\n", s) }
		switch def.Kind {
		case "enum":
			fmt.Fprintf(&sets, "    pub set %s = host %q\n    pub fn eq_%s(a ∈ %s, b ∈ %s) (Bool) pure { host expr \"${a} === ${b}\" }\n", n, n, n, n, n)
			fmt.Fprintf(&axioms, "    axiom %s ⊆ String\n", n)
			for _, v := range def.Values {
				line(fmt.Sprintf("pub fn %s() (browser.%s) pure { host expr %q }", constant(v), n, fmt.Sprintf("%q", v)))
			}
			fmt.Fprintf(ev, "%s\tenum\t\"%s\"\n", n, strings.Join(def.Values, `" | "`))
		case "callback", "callback interface":
			ps, rt := def.Params, def.Type
			if def.Kind == "callback interface" {
				for _, m := range def.Members {
					if m.Kind == "operation" {
						ps, rt = m.Params, m.Type
					}
				}
			}
			var args []string
			why := ""
			for _, p := range ps {
				if p.Variadic {
					why = "a function of any number of values"
					break
				}
				ss, w := d.Of(p.Type, false, known)
				if w != "" {
					why = w
					break
				}
				args = append(args, q(p.Name)+" ∈ "+res(ss[0]))
			}
			r := "()"
			if rt.Name != "undefined" && rt.Name != "any" {
				ss, w := d.Of(rt, true, known)
				if w != "" {
					why = w
				} else if r = "(" + res(ss[0]) + ")"; ss[0].J == "()" {
					r = "()"
				}
			}
			if why != "" {
				walls[why]++
				fmt.Fprintf(&sets, "    // %s: %s\n", n, why)
				continue
			}
			fmt.Fprintf(&sets, "    pub set %s = fn(%s) %s\n", n, strings.Join(args, ", "), r)
			fmt.Fprintf(ev, "%s\tcallback\t%s\n", n, strings.Join(args, ", ")+" "+r)
			continue
		case "typedef":
			continue
		case "dictionary":
			fmt.Fprintf(&sets, "    pub set %s = host %q\n", n, n)
			var req []webidl.Param
			var opt []webidl.Member
			for p := def; p != nil; p = d.Defs[p.Parent] {
				for _, m := range p.Members {
					if m.Params[0].Required {
						req = append(req, m.Params[0])
					}
				}
			}
			for _, m := range d.Members(n) {
				if len(ts.Of(n, m.Name, false)) > 0 {
					opt = append(opt, m)
				}
			}
			var ps, fields []string
			why := ""
			for _, p := range req {
				ss, w := d.Of(p.Type, true, known)
				if w != "" {
					why = w
					break
				}
				ps = append(ps, q(p.Name)+" ∈ "+ss[0].J)
				h := "${" + strings.Trim(q(p.Name), "`") + "}"
				if ss[0].Wrap != "" {
					h = strings.Replace(ss[0].Wrap, "%s", h, 1)
				}
				fields = append(fields, p.Name+": "+h)
			}
			if why == "" {
				line(fmt.Sprintf("pub fn new(%s) (browser.%s) { host expr %q }", strings.Join(ps, ", "), n, strings.Replace("({ "+strings.Join(fields, ", ")+" })", "({  })", "({})", 1)))
			} else {
				line("// new: " + why)
			}
			for _, m := range opt {
				members++
				at := webidl.Member{Kind: "attribute", Name: m.Name, Type: m.Type}
				if !m.Params[0].Required {
					at.Type.Nullable = true
				}
				fine := false
				for _, c := range d.Calls(n, "${self}", []webidl.Member{at}, known) {
					if c.Why != "" {
						line("// " + c.Name + ": " + c.Why)
						continue
					}
					fine = true
					if !c.Stmt && !m.Params[0].Required {
						c.Form = "(" + c.Form + " ?? null)"
					}
					line(declaration(c, n, "self"))
				}
				if !fine {
					walls["a dictionary's member"]++
				}
				fmt.Fprintf(ev, "%s.%s\t%s\t%s\n", n, m.Name, m.Text(), strings.Join(ts.Of(n, m.Name, false), " ┃ "))
			}
		case "interface", "namespace":
			if def.Kind == "interface" {
				fmt.Fprintf(&sets, "    pub set %s = host %q\n", n, n)
			}
			for _, g := range groups(d.Members(n)) {
				m := g[0]
				name, static := m.Name, m.Static || m.Kind == "const" || def.Kind == "namespace"
				switch m.Kind {
				case "constructor":
					name, static = "new", true
				case "iterable", "maplike", "setlike", "async_iterable":
					name = "forEach"
				}
				ls := ts.Of(n, name, static)
				if def.Kind == "namespace" {
					ls = []string{"namespace"}
				}
				if len(ls) == 0 || name == "" || name == "getter" || name == "setter" || name == "deleter" {
					continue
				}
				members += len(g)
				for _, o := range g {
					k := name
					if m.Kind != "operation" && m.Kind != "attribute" && m.Kind != "const" && m.Kind != "constructor" {
						k = m.Kind
					}
					fmt.Fprintf(ev, "%s.%s\t%s\t%s\n", n, k, o.Text(), strings.Join(ls, " ┃ "))
				}
				if name == "forEach" {
					line("// " + m.Text())
					walls["what is gone through"]++
					continue
				}
				self, recv := "self", "${self}"
				if static || m.Kind == "constructor" {
					self = ""
				}
				if def.Kind == "namespace" {
					recv = n
				}
				fine := false
				for _, c := range d.Calls(n, recv, g, known) {
					if c.Why != "" {
						line("// " + c.Name + ": " + c.Why)
						walls[c.Why]++
						continue
					}
					fine = true
					if self != "" {
						c.Name = own(n, c)
					}
					line(declaration(c, n, self))
					if n == "Window" || n == "Document" {
						c.Form = strings.ReplaceAll(c.Form, "${self}", strings.ToLower(n))
						fmt.Fprintf(at(text, strings.ToLower(n)), "    %s\n", declaration(c, n, ""))
					}
				}
				_ = fine
			}
		}
		if p := def.Parent; p != "" && known(p) {
			fmt.Fprintf(&axioms, "    axiom %s ⊆ %s\n", n, p)
			fmt.Fprintf(ev, "%s : %s\tinherits\t-\n", n, p)
		}
		if body.Len() > 0 {
			fmt.Fprintf(at(text, f), "module browser/%s {\n%s}\n\n", n, body.String())
		}
	}
	fmt.Printf("%d names, %d members, %d files; walls:\n", len(names), members, len(text))
	var ws []string
	for w := range walls {
		ws = append(ws, w)
	}
	sort.Slice(ws, func(i, j int) bool { return walls[ws[i]] > walls[ws[j]] })
	for _, w := range ws[:min(len(ws), 40)] {
		fmt.Printf("  %d %s\n", walls[w], w)
	}
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	if *out != "" {
		write(filepath.Join(*out, "browser.oro"), prelude+sets.String()+axioms.String()+"}\n")
		for f, b := range text {
			s := b.String()
			if f == "window" || f == "document" {
				s = "module browser/" + f + " {\n" + s + "}\n"
			}
			write(filepath.Join(*out, f+".oro"), s)
		}
	}
	if *rows != "" {
		for f, b := range evidence {
			ls := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
			slices.Sort(ls)
			write(filepath.Join(*rows, f+".tsv"), strings.Join(ls, "\n")+"\n")
		}
	}
}
