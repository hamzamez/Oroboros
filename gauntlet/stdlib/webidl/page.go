package webidl

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// Page is what a page of the web can call: the standards' WebIDL and TypeScript's derivation of the same standards, which says what two engines at least have.
type Page struct {
	IDL
	TS *TS
	// Disagree are the declared calls that no line of TypeScript's says, by interface and name, each with why (agree.go)
	Disagree map[string]string
	calls    map[string]map[string]Call
}

// Known says a name is declared: both accounts have it, or it is a function's, few of which TypeScript names.
func (pg *Page) Known(n string) bool {
	def := pg.Defs[n]
	if def == nil {
		return false
	}
	switch def.Kind {
	case "interface", "dictionary":
		return pg.TS.Members[n] != nil
	case "namespace":
		return pg.TS.Statics[n] != nil || pg.TS.Named[n] != ""
	}
	return strings.HasPrefix(def.Kind, "callback") || pg.TS.Named[n] != ""
}

// weaker takes the less that either account says of an answer: one that may be missing by TypeScript's word may be missing, and a promise that TypeScript says is nothing, a scroll's, which one engine
// answers and others do not, is answered as nothing.
func (pg *Page) weaker(c *Call, lines []string) {
	if strings.HasPrefix(c.Name, "set_") || c.Res.J == "" {
		return
	}
	none, void := false, len(lines) > 0
	for _, l := range lines {
		r, _, _ := Result(l)
		none = none || pg.has(r, func(a string) bool { return a == "null" })
		void = void && r == "void"
	}
	if void && strings.HasPrefix(c.Res.J, "browser.Promise(") {
		c.Res, c.Stmt = prims["undefined"], true
	}
	if ok, _ := pg.Agrees(*c, lines); !ok && none && !c.Res.Null {
		c.Res.Null = true
	}
}

// Evidence is the page its rows say, Draft's: name, WebIDL, TypeScript's lines or -, by file.
func Evidence(rows map[string]string) (*Page, error) {
	pg := &Page{TS: &TS{Members: map[string]map[string][]string{}, Statics: map[string]map[string][]string{}, Named: map[string]string{}}}
	for _, first := range []bool{true, false} { // each name, then its members
		for f, text := range rows {
			for l := range strings.Lines(text) {
				c := strings.Split(strings.TrimSuffix(l, "\n"), "\t")
				if len(c) != 3 {
					return nil, fmt.Errorf("%s: a row is a name, its WebIDL and its TypeScript: %q", f, l)
				}
				n, member, of := strings.Cut(c[0], ".")
				if of == first {
					continue
				}
				if first && c[1] == "-" { // a name of TypeScript's alone
					pg.TS.Named[n] = c[2]
					continue
				}
				if first {
					if err := pg.Read(f, c[1]); err != nil {
						return nil, err
					}
					if def := pg.Defs[n]; def == nil || def.Text() != c[1] {
						return nil, fmt.Errorf("%s: %q is no definition of %s", f, c[1], n)
					}
					if pg.TS.Named[n] = c[2]; c[2] == "-" {
						delete(pg.TS.Named, n)
					}
					pg.TS.Members[n] = map[string][]string{}
					continue
				}
				def := pg.Defs[n]
				if def == nil {
					return nil, fmt.Errorf("%s: %s is a member of nothing", f, c[0])
				}
				if err := pg.Read(f, "partial "+def.Kind+" "+n+" {"+c[1]+"};"); err != nil {
					return nil, err
				}
				m := def.Members[len(def.Members)-1]
				if m.Text() != c[1] {
					return nil, fmt.Errorf("%s: %s is %q, read as %q", f, c[0], c[1], m.Text())
				}
				if c[2] == "-" {
					continue
				}
				into := pg.TS.Members
				if member == "new" || m.Static || m.Kind == "const" {
					into = pg.TS.Statics
				}
				if into[n] == nil {
					into[n] = map[string][]string{}
				}
				switch m.Kind {
				case "iterable", "maplike", "setlike", "async_iterable":
					member = "forEach"
				}
				into[n][member] = strings.Split(c[2], " ┃ ")
			}
		}
	}
	return pg, nil
}

// Text is a definition as WebIDL writes it, its members, which are rows of their own, left out where it is no function's.
func (d *Def) Text() string {
	up := ""
	if d.Parent != "" {
		up = ": " + d.Parent + " "
	}
	switch d.Kind {
	case "enum":
		return "enum " + d.Name + " { \"" + strings.Join(d.Values, `", "`) + "\" };"
	case "typedef":
		return "typedef " + d.Type.String() + " " + d.Name + ";"
	case "callback":
		return "callback " + d.Name + " = " + strings.TrimSuffix(Member{Kind: "operation", Type: d.Type, Name: "", Params: d.Params}.Text(), ";") + ";"
	case "callback interface":
		s := "callback interface " + d.Name + " {"
		for _, m := range d.Members {
			s += " " + m.Text()
		}
		return s + " };"
	}
	var exts []string // said where a window has it not by its name, or has it in a secure context alone
	if d.Kind == "interface" && !(&Def{Kind: d.Kind, Exts: d.Exts}).hasName() {
		if strings.Contains(d.Exts, "LegacyNoInterfaceObject") {
			exts = append(exts, "LegacyNoInterfaceObject")
		} else {
			exts = append(exts, anyExposed.FindString(d.Exts))
		}
	}
	if d.Secure() {
		exts = append(exts, "SecureContext")
	}
	ext := ""
	if len(exts) > 0 {
		ext = "[" + strings.Join(exts, ", ") + "] "
	}
	return ext + d.Kind + " " + d.Name + " " + up + "{};"
}

// file is where an interface is written: its standard's, and HTML's in four.
func file(def *Def) string {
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

func q(name string) string { return core.Spell(strings.ReplaceAll(name, "_", "-")) } // the word the reader makes of a name written with `_`

var tsWord = regexp.MustCompile(`\b[A-Z]\w+`)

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

func res(s Set) string {
	if s.Null {
		return "Option(" + s.J + ")"
	}
	return s.J
}

func declaration(c Call, iface, self string) string {
	var ps []string
	if self != "" {
		ps = append(ps, "self ∈ browser."+iface)
	}
	var ens []string
	n := 0
	for i, p := range c.Params {
		s := c.Sets[i]
		if s.J == "" { // null, written in the call
			continue
		}
		if s.Opt {
			s.J = "Option(" + s.J + ")"
		}
		ps = append(ps, q(p.Name)+" ∈ "+s.J)
		if n++; n > least(c) {
			ps[len(ps)-1] += " optional"
		}
		if s.Copied {
			ens = append(ens, fmt.Sprintf("%s' == %s", q(p.Name), q(p.Name)))
		}
		if s.Copied && !s.Kept {
			ens = append(ens, q(p.Name)+"' ↦ _")
		}
	}
	r := res(c.Res)
	throws := ""
	if c.Throws {
		r, throws = "result.Result("+r+", js.Error)", " throws"
	}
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
	return fmt.Sprintf("pub fn %s(%s) %s%s%s%s { host %s %q }", q(c.Name), strings.Join(ps, ", "), r, throws, pure, ensure, kind, form)
}

// uses is what a module whose calls may throw reads.
func uses(body string) string {
	if strings.Contains(body, "result.Result(") {
		return "    use result\n"
	}
	return ""
}

// below says every member of a is one of b.
func (pg *Page) below(a, b Set) bool {
	if a.J == b.J || b.J == "browser.Value" || (b.J == "String" || b.J == "js.DOMString") && pg.Defs[strings.TrimPrefix(a.J, "browser.")] != nil && pg.Defs[strings.TrimPrefix(a.J, "browser.")].Kind == "enum" {
		return a.Null == b.Null || b.Null
	}
	for x := pg.Defs[strings.TrimPrefix(a.J, "browser.")]; x != nil && x.Parent != ""; x = pg.Defs[x.Parent] {
		if "browser."+x.Parent == b.J {
			return a.Null == b.Null || b.Null
		}
	}
	return false
}

// own is c's name on interface n: with its result's set where an interface above has one of the name that answers or takes another, BeforeUnloadEvent's returnValue, a text where every
// Event's is a truth value.
func (pg *Page) own(n string, c Call) string {
	for p := pg.Defs[n].Parent; p != "" && pg.Known(p); p = pg.Defs[p].Parent {
		if pg.calls[p] == nil {
			pg.calls[p] = map[string]Call{}
			for _, g := range groups(pg.Members(p)) {
				if m := g[0]; !m.Static && (m.Kind == "attribute" || m.Kind == "operation") && len(pg.TS.Of(p, m.Name, false)) > 0 {
					for _, x := range pg.Calls(p, "${self}", g, pg.Known) {
						if x.Why == "" {
							pg.calls[p][x.Name] = x
						}
					}
				}
			}
		}
		up, ok := pg.calls[p][c.Name]
		if !ok {
			continue
		}
		fits := len(up.Sets) <= len(c.Sets) && least(c) <= least(up) && pg.below(c.Res, up.Res) // it takes every call the one above does
		for i := 0; fits && i < len(up.Sets); i++ {
			fits = up.Sets[i].J == c.Sets[i].J && up.Sets[i].Null == c.Sets[i].Null && up.Sets[i].Opt == c.Sets[i].Opt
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

// event is what TypeScript says a handler is given, `onclick: ((this: GlobalEventHandlers, ev: PointerEvent) => any) | null`.
var event = regexp.MustCompile(`\bev: (\w+)`)

// through are the ways an interface that is gone through is: its elements a table, new each time it is asked, or each given to a function before the call ends; and what a map or a set of the
// language's own is asked, `maplike` and `setlike`.
func (pg *Page) through(n string, m Member) (out []string) {
	set := func(t Type) (in, res0 string) {
		ss, why := pg.Of(t, false, pg.Known)
		if why != "" || ss[0].Null {
			return "browser.Value", "browser.Value"
		}
		return ss[0].J, ss[0].J
	}
	v, _ := set(m.Type)
	k := v
	if m.Key != nil {
		k, _ = set(*m.Key)
	}
	fn := func(sig, form string, a ...any) {
		out = append(out, fmt.Sprintf("pub fn "+sig, a...)+" { host "+form+" }")
	}
	self := "self ∈ browser." + n
	if m.Kind == "async_iterable" {
		return []string{"// " + m.Text() + ": what comes later, one after another"}
	}
	if m.Kind != "setlike" && (m.Kind == "maplike" || m.Key != nil) {
		fn("keys(%s) (r ∈ Array(%s)) ensure r ↦ _", `expr "Array.from(${self}.keys())"`, self, k)
		fn("forEach(%s, callback ∈ fn(value ∈ %s, key ∈ %s) () ordered) () ensure callback' ↦ _", `stmt "${self}.forEach(${callback})"`, self, v, k)
	} else {
		fn("forEach(%s, callback ∈ fn(value ∈ %s) () ordered) () ensure callback' ↦ _", `stmt "${self}.forEach(${callback})"`, self, v)
	}
	fn("values(%s) (r ∈ Array(%s)) ensure r ↦ _", `expr "Array.from(${self}.values())"`, self, v)
	if m.Kind == "iterable" {
		return out
	}
	fn("size(%s) (0..2^32-1)", `expr "${self}.size"`, self)
	fn("has(%s, key ∈ %s) (Bool)", `expr "${self}.has(${key})"`, self, k)
	if m.Kind == "maplike" {
		fn("get(%s, key ∈ %s) (Option(%s))", `expr "(${self}.get(${key}) ?? null)"`, self, k, v)
	}
	if m.Readonly {
		return out
	}
	if m.Kind == "maplike" {
		fn("set(%s, key ∈ %s, value ∈ %s) ()", `stmt "${self}.set(${key}, ${value})"`, self, k, v)
	} else {
		fn("add(%s, value ∈ %s) ()", `stmt "${self}.add(${value})"`, self, v)
	}
	fn("delete(%s, key ∈ %s) (Bool)", `expr "${self}.delete(${key})"`, self, k)
	fn("clear(%s) ()", `stmt "${self}.clear()"`, self)
	return out
}

// groups are an interface's members by name, overloads together, in the standard's order.
func groups(ms []Member) (out [][]Member) {
	at := map[string]int{}
	for _, m := range ms {
		k := fmt.Sprint(m.Kind, " ", m.Name, m.Static)
		if i, ok := at[k]; ok {
			out[i] = append(out[i], m)
			continue
		}
		at[k] = len(out)
		out = append(out, []Member{m})
	}
	return out
}

// prelude is what every declaration stands on: what a page's `any` is, and a promise.
const prelude = `axiom Any ⊆ browser.Value
axiom browser.DOMException ⊆ js.Error
axiom js.Error ⊆ browser.Interface
module browser {
    // VALUE is what the standards call any: whatever a page can hold. Each set is below it, and a member of it is asked what it is: an interface's by its prototype, as.
    pub set Value = host "any"
    // INTERFACE is what a page can be asked of: the values made by an interface it has by name. A dictionary is any object with its members, an enumeration a text, and what WebGL calls an extension has no name in the page, so
    // of none of those is there an as. Where the page has not the interface, being served over plain http, no value is of it.
    pub set Interface = host "object"
    axiom Interface ⊆ browser.Value
    pub fn as(T ⊆ browser.Interface) {
        fn(x ∈ browser.Value) (Option(T)) pure { host expr "((x) => typeof ${T} === \"function\" && x instanceof ${T} ? x : null)(${x})" }
    }
    // BYTES asks whether a value is bytes, and is them as a table: a Uint8Array, ImageData's pixels, or an ArrayBuffer, which a hash, a response's body and a socket's message are.
    pub fn bytes(x ∈ browser.Value) (Option(Array(0..255))) { host expr "((x) => x instanceof Uint8Array || x instanceof Uint8ClampedArray ? x : x instanceof ArrayBuffer ? new Uint8Array(x) : null)(${x})" }
    pub set Promise(T) = host "Promise<${T}>"
    pub set Record = host "object"
    pub set ArrayBuffer = host "ArrayBuffer"
    pub set SharedArrayBuffer = host "SharedArrayBuffer"
    pub set DataView = host "DataView"
    module Promise {
        pub fn then(T ⊆ browser.Value) {
            fn(self ∈ browser.Promise(T), onFulfilled ∈ fn(value ∈ T) () ordered) () { host stmt "${self}.then(${onFulfilled})" }
        }
        pub fn then2(T ⊆ browser.Value) {
            fn(self ∈ browser.Promise(T), onFulfilled ∈ fn(value ∈ T) () ordered, onRejected ∈ fn(reason ∈ browser.Value) () ordered) () { host stmt "${self}.then(${onFulfilled}, ${onRejected})" }
        }
    }
`

// named says that the page has the interface by its name: exposed in a window, and not an old one whose name is kept from the page (Web IDL 3.3.8, 3.4.2). PlantEverySetNamed says it of every set.
func (d *Def) named() bool {
	if PlantEverySetNamed {
		return true
	}
	return d.hasName()
}

func (d *Def) hasName() bool {
	return d.Kind == "interface" && !strings.Contains(d.Exts, "LegacyNoInterfaceObject") && (exposed.MatchString(d.Exts) || !anyExposed.MatchString(d.Exts)) // the evidence says an exposure that is not a window's
}

var (
	exposed    = regexp.MustCompile(`Exposed\s*=\s*(\*|\(?[^)\]]*\bWindow\b)`)
	anyExposed = regexp.MustCompile(`Exposed\s*=\s*(\*|\([^)]*\)|\w+)`)
)

// PlantEverySetNamed gives as every set of the page's, as before (TestOnlyAnInterfaceIsAsked).
var PlantEverySetNamed bool

func (pg *Page) namedAbove(n string) bool {
	for ; n != "" && pg.Defs[n] != nil && pg.Known(n); n = pg.Defs[n].Parent {
		if pg.Defs[n].named() {
			return true
		}
	}
	return false
}

// Draft is every declaration the two accounts give, file by file, and the rows it is read off (Evidence); walls counts what the language has no set for, by its reason.
func (pg *Page) Draft() (files, rows map[string]string, walls map[string]int, names, members int) {
	pg.calls, pg.Disagree = map[string]map[string]Call{}, map[string]string{}
	var all []string
	for n := range pg.Defs {
		if n == "console" || pg.Defs[n].Kind == "mixin" { // the JavaScript layer's (targets/js); and what an interface includes is its own
			continue
		}
		if pg.Known(n) || pg.Defs[n].Kind == "typedef" {
			all = append(all, n)
		}
	}
	sort.Strings(all)
	text := map[string]*strings.Builder{}
	at := func(m map[string]*strings.Builder, k string) *strings.Builder {
		if m[k] == nil {
			m[k] = &strings.Builder{}
		}
		return m[k]
	}
	evidence := map[string]*strings.Builder{}
	var sets, axioms strings.Builder
	walls = map[string]int{}
	for _, n := range all {
		def := pg.Defs[n]
		f := file(def)
		var body strings.Builder
		ev := at(evidence, f)
		line := func(s string) { fmt.Fprintf(&body, "    %s\n", s) }
		row := func(name, idl string, ts []string) {
			if len(ts) == 0 {
				ts = []string{"-"}
			}
			fmt.Fprintf(ev, "%s\t%s\t%s\n", name, idl, strings.Join(ts, " ┃ "))
		}
		row(n, def.Text(), []string{pg.TS.Named[n]})
		judge := func(c Call, ls []string) {
			if ok, why := pg.Agrees(c, ls); !ok {
				pg.Disagree[n+"."+c.Name] = why + "\t" + strings.Join(ls, " ┃ ")
			}
		}
		switch def.Kind {
		case "enum":
			fmt.Fprintf(&sets, "    pub set %s = host %q\n", n, n)
			fmt.Fprintf(&axioms, "    axiom %s ⊆ String\n", n)
			for _, v := range def.Values {
				line(fmt.Sprintf("pub fn %s() (browser.%s) pure { host expr %q }", constant(v), n, fmt.Sprintf("%q", v)))
			}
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
					break // a function of JavaScript's is given more than it reads
				}
				ss, w := pg.Of(p.Type, false, pg.Known)
				if w != "" {
					ss, _ = pg.Of(Type{Name: "any"}, false, pg.Known) // of an interface that is in one engine
				}
				args = append(args, q(p.Name)+" ∈ "+res(ss[0]))
			}
			r := "()"
			if rt.Name != "undefined" && rt.Name != "any" {
				ss, w := pg.Of(rt, true, pg.Known)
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
			fmt.Fprintf(&sets, "    pub set %s = fn(%s) %s ordered\n", n, strings.Join(args, ", "), r)
			continue
		case "typedef":
			continue
		case "dictionary":
			fmt.Fprintf(&sets, "    pub set %s = host %q\n", n, n)
			var req []Param
			var opt []Member
			for p := def; p != nil; p = pg.Defs[p.Parent] {
				for _, m := range p.Members {
					if m.Params[0].Required {
						req = append(req, m.Params[0])
					}
				}
			}
			for _, m := range pg.Members(n) {
				ls := pg.TS.Of(n, m.Name, false)
				if len(ls) > 0 {
					opt = append(opt, m)
				}
				if len(ls) > 0 || m.Params[0].Required {
					row(n+"."+m.Name, m.Text(), ls)
				}
			}
			var ps, fields []string
			why := ""
			for _, p := range req {
				ss, w := pg.Of(p.Type, true, pg.Known)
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
				line(fmt.Sprintf("repr browser.%s record", n)) // a program writes one as a record of its members (ADR 0285)
				line(fmt.Sprintf("pub fn new(%s) (browser.%s) { host expr %q }", strings.Join(ps, ", "), n, strings.Replace("({ "+strings.Join(fields, ", ")+" })", "({  })", "({})", 1)))
			} else {
				line("// new: " + why)
			}
			for _, m := range opt {
				members++
				at := Member{Kind: "attribute", Name: m.Name, Type: m.Type}
				read := at
				read.Readonly = true
				if !m.Params[0].Required { // read, it may be missing; written, it is what the standard says
					read.Type.Nullable = true
				}
				cs := pg.Calls(n, "${self}", []Member{read}, pg.Known)
				for _, c := range pg.Calls(n, "${self}", []Member{at}, pg.Known) {
					if strings.HasPrefix(c.Name, "set_") {
						cs = append(cs, c)
					}
				}
				fine := false
				for _, c := range cs {
					if c.Why != "" {
						line("// " + c.Name + ": " + c.Why)
						continue
					}
					fine = true
					c.Loose = !c.Stmt && !m.Params[0].Required
					c.answered()
					for i := range c.Sets {
						c.Sets[i].Kept = true
					}
					judge(c, pg.TS.Of(n, m.Name, false))
					line(declaration(c, n, "self"))
				}
				if !fine {
					walls["a dictionary's member"]++
				}
			}
		case "interface", "namespace":
			if def.Kind == "interface" {
				fmt.Fprintf(&sets, "    pub set %s = host %q\n", n, n)
			}
			for _, g := range groups(pg.Members(n)) {
				m := g[0]
				name, static := m.Name, m.Static || m.Kind == "const" || def.Kind == "namespace"
				switch m.Kind {
				case "constructor":
					name, static = "new", true
					if strings.Contains(m.Exts, "HTMLConstructor") { // for a class that extends the element: called, it always throws, Illegal constructor
						continue
					}
				case "iterable", "maplike", "setlike", "async_iterable":
					name = "forEach"
				}
				ls := pg.TS.Of(n, name, static)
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
					row(n+"."+k, o.Text(), ls)
				}
				if name == "forEach" {
					for _, l := range pg.through(n, m) {
						line(l)
					}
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
				for _, c := range pg.Calls(n, recv, g, pg.Known) {
					if c.Why != "" {
						line("// " + c.Name + ": " + c.Why)
						walls[c.Why]++
						continue
					}
					fine = true
					if ev := event.FindStringSubmatch(strings.Join(ls, " ")); m.Kind == "attribute" && len(c.Sets) == 1 && c.Sets[0].Fn && ev != nil && pg.Known(ev[1]) {
						c.Sets[0].J = "fn(ev ∈ browser." + ev[1] + ") () ordered"
					}
					if self != "" {
						c.Name = pg.own(n, c)
					} else if m.Static && len(pg.TS.Of(n, m.Name, false)) > 0 { // Response.json, one of the interface and another of each
						c.Name += "_static"
					}
					if def.Kind != "namespace" {
						pg.weaker(&c, ls)
						judge(c, ls)
					}
					c.answered()
					line(declaration(c, n, self))
					if n == "Window" || n == "Document" {
						c.Form = strings.ReplaceAll(c.Form, "${self}", strings.ToLower(n))
						fmt.Fprintf(at(text, strings.ToLower(n)), "    %s\n", declaration(c, n, ""))
					}
				}
				_ = fine
			}
		}
		if p := def.Parent; p != "" && pg.Known(p) {
			fmt.Fprintf(&axioms, "    axiom %s ⊆ %s\n", n, p)
		}
		if def.named() && !pg.namedAbove(def.Parent) {
			fmt.Fprintf(&axioms, "    axiom %s ⊆ Interface\n", n)
		}
		if body.Len() > 0 {
			fmt.Fprintf(at(text, f), "module browser/%s {\n%s%s}\n\n", n, uses(body.String()), body.String())
		}
	}
	files, rows = map[string]string{"sets": prelude + sets.String() + axioms.String() + "}\n"}, map[string]string{}
	for f, b := range text {
		if files[f] = b.String(); f == "window" || f == "document" {
			files[f] = "module browser/" + f + " {\n" + uses(files[f]) + files[f] + "}\n"
		}
	}
	for f, b := range evidence {
		rows[f] = b.String() // in the standard's order, which names its overloads
	}
	// the types TypeScript gives a name of its own, `type InsertPosition = "beforebegin" | …`, where a line above says one
	said, more := map[string]string{}, slices.Collect(maps.Values(rows))
	for len(more) > 0 {
		var next []string
		for _, text := range more {
			for _, w := range tsWord.FindAllString(text, -1) {
				if a := pg.TS.Named[w]; pg.Defs[w] == nil && said[w] == "" && strings.HasPrefix(a, "type ") {
					said[w] = a
					next = append(next, a)
				}
			}
		}
		more = next
	}
	for _, w := range slices.Sorted(maps.Keys(said)) {
		rows["typescript"] += w + "\t-\t" + said[w] + "\n"
	}
	return files, rows, walls, len(all), members
}
