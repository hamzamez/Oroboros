package webidl

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Set is what a WebIDL type is in the language, at one place: a parameter's, or a result's.
type Set struct {
	J    string // as a declaration writes it, `Array(F64)`
	Ours string // as the loader holds it, `array f64`
	Tag  string // the end of a name that tells one arm of a union, or one overload, from another
	Wrap string // around the argument in the host's call, "" where it is the argument
	// Copied says WebIDL converts the value by making its own, a sequence: the call writes none of it and keeps none, `x' == x && x' ↦ _`
	Copied bool
	Kept   bool // written into a dictionary, an object of the page's, which holds the table itself until it is given to a call: `x' == x` alone
	// New says the result is an object no one else has: a sequence's array, `r ↦ _`
	New  bool
	Null bool   // T?
	Host string // the typed array the result is held in, "" where the browser's own answer is held as it is: a sequence of these numbers is a plain array of JavaScript's
	Fn   bool   // a callback's
	Opt  bool   // T? given: Option(T)
}

func ints(lo, hi, jlo, jhi string) Set {
	return Set{J: jlo + ".." + jhi, Ours: "int " + lo + " " + hi, Tag: "Int"}
}

var prims = map[string]Set{
	"undefined":          {J: "()", Ours: "prod()"},
	"boolean":            {J: "Bool", Ours: "bool", Tag: "Bool"},
	"byte":               ints("-128", "127", "-128", "127"),
	"octet":              ints("0", "255", "0", "255"),
	"short":              ints("-32768", "32767", "-32768", "32767"),
	"unsigned short":     ints("0", "65535", "0", "65535"),
	"long":               ints("-2147483648", "2147483647", "-2^31", "2^31-1"),
	"unsigned long":      ints("0", "4294967295", "0", "2^32-1"),
	"long long":          ints("-9007199254740991", "9007199254740991", "-2^53+1", "2^53-1"), // a Number holds these and no more: past them the browser's answer is rounded
	"unsigned long long": ints("0", "9007199254740991", "0", "2^53-1"),
	"DOMString":          {J: "js.DOMString", Ours: "js.DOMString", Tag: "String"}, // words over 16-bit units, JavaScript's own; a USVString is ours, by its conversion (ADR 0281)
	"USVString":          {J: "String", Ours: "string", Tag: "String"},
	"CSSOMString":        {J: "js.DOMString", Ours: "js.DOMString", Tag: "String"},
	"ByteString":         {J: "String", Ours: "string", Tag: "String"},
	"any":                {J: "browser.Value", Ours: "browser.Value", Tag: "Value"},
	"object":             {J: "browser.Value", Ours: "browser.Value", Tag: "Value"},
	"float":              {J: "F64", Ours: "f64", Tag: "F64"}, // WebIDL's `float` and `double` are the finite ones, which are F64's; `unrestricted` has NaN and the infinities too, which are JavaScript's
	"unrestricted float": {J: "js.number", Ours: "js.number", Tag: "F64"},
}

// the typed arrays, each the table whose representation it is on this host (targets/js/js.oro); a Float32Array is made of a table of doubles, and read as one
var arrays = map[string]string{"Uint8Array": "octet", "Uint8ClampedArray": "octet", "Int8Array": "byte", "Uint16Array": "unsigned short", "Int16Array": "short",
	"Uint32Array": "unsigned long", "Int32Array": "long", "Float32Array": "unrestricted float", "Float64Array": "unrestricted float"}

// formerly are the names the page has of what is written once, a LegacyWindowAlias.
var formerly = map[string]string{"SVGPoint": "DOMPoint", "SVGRect": "DOMRect", "SVGMatrix": "DOMMatrix", "WebKitCSSMatrix": "DOMMatrix", "webkitURL": "URL"}

// held is the typed array a table of e is (targets/js/js.oro's repr), "" where it is a plain array.
func held(e Set) string {
	for _, a := range []string{"Uint8Array", "Int8Array", "Uint16Array", "Int16Array", "Uint32Array", "Int32Array"} {
		if prims[arrays[a]].Ours == e.Ours {
			return a
		}
	}
	return ""
}

func table(e Set) Set { return Set{J: "Array(" + e.J + ")", Ours: "array " + e.Ours, Tag: e.Tag + "s"} }

// given are the arms of a parameter: each set it may be of. One that may be null is an Option, 1 + T, given as an answer of the host's is, `insertBefore(b, x, firstChild(b))`; of a union that may be null, its first arm. A function is no value a
// program can hold in one, and a table has a text of its own around it: there null is an arm, written in the call, and no parameter of ours (`set_onclick_null(e)`).
func (d *IDL) given(t Type, known Known) ([]Set, string) {
	ss, why := d.Of(t, true, known)
	null := false
	for i := range ss {
		null = null || ss[i].Null
		ss[i].Null = false
	}
	if len(ss) > 0 && null && !ss[0].Fn && ss[0].Wrap == "" && !strings.HasPrefix(ss[0].J, "Array(") && !PlantNullIsAnArm {
		ss[0].Opt, null = true, false
	}
	if null {
		ss = append(ss, Set{Ours: "null", Tag: "null", Wrap: "null"})
	}
	return ss, why
}

// PlantNullIsAnArm makes a call of its own of each null given, as before (TestAnArgumentLeftOutIsOptional).
var PlantNullIsAnArm bool

// Known says a name is declared: the generator's, of an interface that both standards have.
type Known func(name string) bool

// Of is what t is, an arm of a union each, and why where it is none. in says it is a parameter's, where a union is a choice; a result that is one is a Value, asked what it is by its interface's `as`.
func (d *IDL) Of(t Type, in bool, known Known) ([]Set, string) {
	one := func(s Set) ([]Set, string) { s.Null = s.Null || t.Nullable; return []Set{s}, "" }
	if len(t.Arms) > 0 {
		if !in {
			return one(prims["any"])
		}
		var out []Set
		why, seen := "", map[string]bool{}
		for _, a := range t.Arms {
			ss, w := d.Of(a, in, known)
			if w != "" {
				why = w
			}
			for _, s := range ss {
				if !seen[s.Ours+s.Wrap] {
					seen[s.Ours+s.Wrap] = true
					s.Null = s.Null || t.Nullable
					out = append(out, s)
				}
			}
		}
		if len(out) > 0 {
			why = ""
		}
		slices.SortStableFunc(out, func(a, b Set) int { // a function before a text to be read as one, setTimeout's
			switch {
			case a.Fn && !b.Fn:
				return -1
			case b.Fn && !a.Fn:
				return 1
			}
			return 0
		})
		return out, why
	}
	if in && t.Name == "USVString" { // what is given is converted
		t.Name = "DOMString"
	}
	if s, ok := prims[t.Name]; ok {
		return one(s)
	}
	if n, ok := formerly[t.Name]; ok {
		t.Name = n
	}
	switch t.Name {
	case "double":
		return one(prims["float"])
	case "unrestricted double":
		return one(prims["unrestricted float"])
	case "BufferSource", "AllowSharedBufferSource", "ArrayBufferView":
		if in {
			return one(table(prims["octet"]))
		}
		return one(prims["any"])
	case "ArrayBuffer", "DataView", "SharedArrayBuffer":
		return one(Set{J: "browser." + t.Name, Ours: "browser." + t.Name, Tag: t.Name})
	case "record":
		return one(Set{J: "browser.Record", Ours: "browser.Record", Tag: "Record"})
	case "WindowProxy":
		return one(Set{J: "browser.Window", Ours: "browser.Window", Tag: "Window"})
	case "Promise":
		e := prims["any"]
		if t.Args[0].Name != "undefined" {
			es, why := d.Of(t.Args[0], false, known)
			if why == "" && !es[0].Null {
				e = es[0]
			}
		}
		return one(Set{J: "browser.Promise(" + e.J + ")", Ours: "browser.Promise(" + e.Ours + ")", Tag: "Promise"})
	case "sequence", "FrozenArray", "ObservableArray":
		es, why := d.Of(t.Args[0], in, known)
		if why != "" {
			return nil, why
		}
		var out []Set
		for _, e := range es {
			if e.Fn {
				why = "a list of functions"
				continue
			}
			if e.Null { // a list some of whose elements may be null is one of values
				e = prims["any"]
			}
			s := table(e)
			s.Copied, s.New, s.Null = in, !in && t.Name == "sequence", t.Nullable
			if !in {
				s.Host = held(e)
			}
			out = append(out, s)
		}
		if len(out) == 0 {
			return nil, why
		}
		return out, ""
	}
	if e, ok := arrays[t.Name]; ok {
		s := table(prims[e])
		if in && (t.Name == "Float32Array" || t.Name == "Float64Array" || t.Name == "Uint8ClampedArray") { // no table of ours is one: a table of doubles is a plain array, a table of bytes a Uint8Array, and Chrome refuses either
			s.Wrap = "new " + t.Name + "(%s)"
		}
		return one(s)
	}
	def := d.Defs[t.Name]
	if def == nil {
		return nil, t.Name + " is in no two engines"
	}
	if def.Kind == "typedef" {
		u := def.Type
		u.Nullable = u.Nullable || t.Nullable
		return d.Of(u, in, known)
	}
	if !known(t.Name) && !strings.HasPrefix(def.Kind, "callback") { // TypeScript names few of the callbacks
		return nil, t.Name + " is in no two engines"
	}
	s := Set{J: "browser." + t.Name, Ours: "browser." + t.Name, Tag: t.Name}
	if strings.HasPrefix(def.Kind, "callback") {
		if !in {
			return nil, "a function as an answer"
		}
		s.Ours, s.Fn = "callback "+s.Ours, true
	}
	return one(s)
}

// Call is one way a member is called: a declaration's name, parameters and result.
type Call struct {
	Name   string // the declaration's, in its interface's module
	Params []Param
	Sets   []Set
	Res    Set
	Form   string // the host's, `${self}.m(${a})`
	Stmt   bool
	Pure   bool
	Throws bool   // said by its line: it is not there on a page served over plain http, and to call it is a TypeError or a ReferenceError
	Loose  bool   // the host may answer undefined, which is none
	Why    string // why there is none
	Least  int    // how many arguments are given at least, where a call may leave out the last
	base   string // the member's name, and the count of arguments its number says, 0 where it has none
	size   int
}

// secure says a member is in a secure context alone, by its own line, or its interface's where it is asked of the interface's name: whoever holds an object of such an interface is in one.
func (d *IDL) secure(name string, m Member) bool {
	if PlantNoSecureContext {
		return false
	}
	def := d.Defs[name]
	return def != nil && def.Secure() && (m.Static || m.Kind == "const" || m.Kind == "constructor") || m.Secure() && !(def != nil && def.Secure())
}

// PlantNoSecureContext reads no [SecureContext] (TestWhatNeedsASecureContextSaysSo).
var PlantNoSecureContext bool

// answered is the host's text of a call's result as the language holds it: undefined is the null that none is read from, and a list held in a typed array is made one.
func (c *Call) answered() {
	switch {
	case c.Res.Host != "" && c.Res.Null:
		c.Form = "((x) => x == null ? null : " + c.Res.Host + ".from(x))(" + c.Form + ")"
	case c.Res.Host != "":
		c.Form = c.Res.Host + ".from(" + c.Form + ")"
	case c.Loose:
		c.Form = "(" + c.Form + " ?? null)"
	}
}

// Calls are the ways member m of an interface is called, name being the interface's; self is what it is called on, "${self}", or a global's name, "" for a constructor and a static.
// A parameter that may be left out is left out in the call named for the member, and given in the one named with its count; an arm of a union, and an overload of the same count, by its set.
func (d *IDL) Calls(name, self string, ms []Member, known Known) []Call {
	m := ms[0]
	if byIdentity[name+"."+m.Name] {
		return []Call{{Name: m.Name, Why: "the host looks for the same function again, and a function of ours is its values: AddEventListenerOptions' signal and once take one away"}}
	}
	if len(fills[name+"."+m.Name]) > 1 {
		return []Call{{Name: m.Name, Why: "it writes two tables, and a call that is lent two is not built (ADR 0070)"}}
	}
	at := self + "."
	if m.Static || m.Kind == "const" {
		at = name + "."
	}
	if self == "" { // the page's own functions stand alone
		at = ""
	}
	result := func(c *Call, t Type) bool {
		ss, why := d.Of(t, false, known)
		if why != "" {
			c.Why = why
			return false
		}
		c.Res = ss[0]
		c.Stmt = c.Res.J == "()"
		return true
	}
	switch m.Kind {
	case "const":
		c := Call{Name: m.Name, Res: Set{J: m.Value + ".." + m.Value, Ours: "const"}, Form: member(at, m.Name), Pure: true}
		if d.secure(name, m) { // its interface's name may not be there, and the number is the standard's
			c.Form = m.Value
		}
		return []Call{c}
	case "attribute":
		var out []Call
		get := Call{Name: m.Name, Form: member(at, m.Name)}
		if at == "" {
			get.Form = "window." + m.Name
		}
		if result(&get, m.Type) && d.secure(name, m) {
			get.Res.Null, get.Loose = true, true
			if m.Static {
				get.Form, get.Loose = "(typeof "+name+" === \"undefined\" ? null : "+get.Form+")", false
			}
		}
		if get.Why == "" || m.Readonly {
			out = append(out, get)
		}
		if m.Readonly {
			return out
		}
		ss, why := d.given(m.Type, known)
		if why != "" {
			return append(out, Call{Name: "set_" + m.Name, Why: why})
		}
		for i, s := range ss {
			c := Call{Name: "set_" + m.Name, Params: []Param{{Name: "value", Type: m.Type}}, Sets: []Set{s}, Res: prims["undefined"], Stmt: true, Form: get.Form + " = " + wrap(s, "value")}
			if i > 0 {
				c.Name += "_" + s.Tag
			}
			out = append(out, c)
		}
		return out
	}
	var out []Call
	used := map[string]bool{}
	least := -1
	for _, m := range ms {
		if n := sizesOf(m)[0]; least < 0 || n < least {
			least = n
		}
	}
	for _, m := range ms {
		for i, size := range sizesOf(m) {
			alts := [][]Set{nil}
			why := ""
			for _, p := range m.Params[:size] {
				ss, w := d.given(p.Type, known)
				if w != "" {
					why = w
					break
				}
				var next [][]Set
				for i, s := range ss {
					for j, a := range alts {
						if i > 0 && j > 0 { // each arm once, beside the first of the others
							continue
						}
						if p.Variadic {
							if s.J == "" {
								continue
							}
							w := table(s)
							w.Copied = true
							next = append(next, append(append([]Set(nil), a...), w))
							continue
						}
						next = append(next, append(append([]Set(nil), a...), s))
					}
				}
				alts = next
			}
			base := m.Name
			if m.Kind == "constructor" {
				base = "new"
			}
			if why != "" {
				if i == 0 { // where the call is said with fewer, what it cannot be given is left out
					out = append(out, Call{Name: base, Why: why})
				}
				continue
			}
			for _, sets := range alts {
				c := Call{Params: m.Params[:size], Sets: sets, Throws: d.secure(name, m)}
				var args []string
				for i, p := range c.Params {
					a := wrap(sets[i], p.Name)
					if p.Variadic {
						a = "..." + a
					}
					args = append(args, a)
				}
				c.Form = filled(name+"."+m.Name, member(at, m.Name)+"("+strings.Join(args, ", ")+")")
				if m.Kind == "constructor" {
					c.Form = "new " + name + "(" + strings.Join(args, ", ") + ")"
					c.Res = Set{J: "browser." + name, Ours: "browser." + name}
				} else if !result(&c, m.Type) {
					c.Name = base
					out = append(out, c)
					continue
				}
				c.Name = base
				if size > least && size > 0 {
					c.Name = fmt.Sprintf("%s%d", base, size)
				}
				if used[c.Name] && nullLast[name+"."+m.Name] && sets[len(sets)-1].J == "" {
					c.Name += "_null"
				}
				for i := 0; used[c.Name] && i < len(sets); i++ {
					if i == len(sets)-1 || !same(out, i, sets[i]) {
						c.Name += "_" + sets[i].Tag
					}
				}
				if used[c.Name] {
					continue
				}
				used[c.Name] = true
				c.base, c.size, c.Least = base, 0, given(c)
				if size > least && size > 0 {
					c.size = size
				}
				out = append(out, c)
			}
		}
	}
	return d.folded(name, out)
}

// folded are the calls with each that is another with an argument more, and nothing else about it, one declaration whose last arguments may be left out (ADR 0280): `open()`, `open(url)` and `open(url, target)` are
// `open(url optional, target optional)`. What is left loses the number that told it from the shorter, where nothing else has the name.
func (d *IDL) folded(iface string, cs []Call) (out []Call) {
	if PlantArgumentsNumbered {
		return cs
	}
	type key struct{ base, arm string }
	of := func(c Call) key {
		if c.Why != "" || c.base == "" {
			return key{c.Name, "?"}
		}
		n := c.base
		if c.size > 0 {
			n = fmt.Sprintf("%s%d", c.base, c.size)
		}
		return key{c.base, strings.TrimPrefix(c.Name, n)}
	}
	names := map[string]bool{}
	groups, order := map[key][]Call{}, []key{}
	for _, c := range cs {
		names[c.Name] = true
		k := of(c)
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], c)
	}
	for _, k := range order {
		g := groups[k]
		if k.arm == "?" {
			out = append(out, g...)
			continue
		}
		sort.SliceStable(g, func(i, j int) bool { return given(g[i]) < given(g[j]) })
		var chains [][]Call
	next:
		for _, c := range g {
			for i, ch := range chains {
				if ch[len(ch)-1].oneMore(c) && !d.apart(iface, c) {
					chains[i] = append(ch, c)
					continue next
				}
			}
			chains = append(chains, []Call{c})
		}
		for i, ch := range chains {
			c := ch[len(ch)-1]
			c.Name, c.Least = ch[0].Name, given(ch[0])
			if free := k.base + k.arm; (len(ch) > 1 || i == 0) && !names[free] {
				c.Name = free
				names[free] = true
			}
			out = append(out, c)
		}
	}
	return out
}

// apart says a sentence is of c's count of arguments, which its name has.
func (d *IDL) apart(iface string, c Call) bool { return c.size > 0 && d.Apart[iface+"."+c.Name] }

// PlantArgumentsNumbered writes a declaration for each count of arguments, as before (TestAnArgumentLeftOutIsOptional).
var PlantArgumentsNumbered bool

// least is how many arguments a call gives at least.
func least(c Call) int {
	if c.base == "" {
		return given(c)
	}
	return c.Least
}

// given is how many arguments a program gives the call, beside what it is of: null is written in the text.
func given(c Call) (n int) {
	for _, s := range c.Sets {
		if s.J != "" {
			n++
		}
	}
	return n
}

// oneMore says b is a with one argument more, its last, and the same in all else: what it takes, answers and does.
func (a Call) oneMore(b Call) bool {
	n := len(a.Params)
	if len(b.Params) != n+1 || a.Res != b.Res || a.Stmt != b.Stmt || a.Pure != b.Pure || a.Throws != b.Throws || a.Loose != b.Loose || b.Params[n].Variadic || b.Sets[n].J == "" || n > 0 && a.Params[n-1].Variadic {
		return false
	}
	for i := range n {
		if a.Params[i].Name != b.Params[i].Name || a.Sets[i] != b.Sets[i] {
			return false
		}
	}
	last := wrap(b.Sets[n], b.Params[n].Name) + ")"
	sep := ", "
	if n == 0 {
		sep = ""
	}
	return strings.HasSuffix(b.Form, sep+last) && strings.TrimSuffix(b.Form, sep+last)+")" == a.Form
}

// sizesOf are the counts of arguments a member is called with: those it needs, and each more it may have. Where all but a list are needed, with the list alone.
func sizesOf(m Member) (out []int) {
	need, n := 0, len(m.Params)
	for _, p := range m.Params {
		if !p.Optional && !p.Variadic {
			need++
		}
	}
	if n > 0 && m.Params[n-1].Variadic && need == n-1 {
		return []int{n}
	}
	for i := need; i <= n; i++ {
		out = append(out, i)
	}
	return out
}

// nullLast are the members whose arm that gives null last is named for it. Of the others that have such an arm after two arguments the name is the set's before it, XMLHttpRequest's `open4_Bool`, and a program may use it.
var nullLast = map[string]bool{"Document.createNodeIterator": true, "Document.createTreeWalker": true, "XPathExpression.evaluate": true}

func same(out []Call, i int, s Set) bool {
	return len(out) > 0 && len(out[0].Sets) > i && out[0].Sets[i].Ours == s.Ours
}

// byIdentity are the calls that ask for a function given before. A function of ours is what it answers, so two written alike are one and one given twice may be two; the host would find none.
var byIdentity = map[string]bool{"EventTarget.removeEventListener": true, "MediaQueryList.removeListener": true}

// fills are the parameters of 32-bit floats a call writes, by the standard's prose: no table of ours is a Float32Array, so the call is given one and what it wrote is put back.
var fills = map[string][]string{"AnalyserNode.getFloatFrequencyData": {"array"}, "AnalyserNode.getFloatTimeDomainData": {"array"}, "AudioBuffer.copyFromChannel": {"destination"},
	"BiquadFilterNode.getFrequencyResponse": {"magResponse", "phaseResponse"}, "IIRFilterNode.getFrequencyResponse": {"magResponse", "phaseResponse"}}

func filled(m, form string) string {
	before, after := "", ""
	for i, p := range fills[m] {
		v := fmt.Sprintf("$%d", i+1) // no name a program can have
		form = strings.Replace(form, "new Float32Array(${"+p+"})", v, 1)
		before += "const " + v + " = new Float32Array(${" + p + "}); "
		after += "; " + v + ".forEach(($x, $i) => { ${" + p + "}[$i] = $x; })"
	}
	if before == "" {
		return form
	}
	return "{ " + before + form + after + "; }"
}

// member is a member named after what it is read of; a name that is no JavaScript identifier, `font-family`, is written in brackets.
func member(at, name string) string {
	if strings.Contains(name, "-") {
		return strings.TrimSuffix(at, ".") + "['" + name + "']"
	}
	return at + name
}

func wrap(s Set, name string) string {
	h := "${" + name + "}"
	if s.Wrap != "" {
		return strings.Replace(s.Wrap, "%s", h, 1)
	}
	return h
}
