// Package webidl reads the web's standards: an interface's members off WebIDL's own notation, folded over its partial definitions and its mixins, and what each type is in the
// language (docs/browser-api.md). Two readers share it: the generator that writes a declaration's first draft and its evidence (gauntlet/stdlib/browsergen.go), and the check that
// compares what was then written by hand with that evidence (browser_test.go).
package webidl

import (
	"fmt"
	"regexp"
	"strings"
)

// Type is a WebIDL type: a name with its arguments, or a union of Arms.
type Type struct {
	Name     string
	Args     []Type
	Arms     []Type
	Nullable bool
	Exts     string // the extended attributes before it, [EnforceRange]
}

func (t Type) String() string {
	s := t.Name
	if len(t.Arms) > 0 {
		var parts []string
		for _, a := range t.Arms {
			parts = append(parts, a.String())
		}
		s = "(" + strings.Join(parts, " or ") + ")"
	}
	if len(t.Args) > 0 {
		var parts []string
		for _, a := range t.Args {
			parts = append(parts, a.String())
		}
		s += "<" + strings.Join(parts, ", ") + ">"
	}
	if t.Exts != "" {
		s = t.Exts + " " + s
	}
	if t.Nullable {
		s += "?"
	}
	return s
}

// Param is an operation's parameter, or a dictionary's member.
type Param struct {
	Type               Type
	Name, Default      string
	Optional, Variadic bool
	Required           bool // of a dictionary's member
}

// Member is one of an interface's: Kind is attribute, operation, constructor, const, iterable, maplike, setlike, or field, a dictionary's.
type Member struct {
	Kind, Name       string
	Type             Type
	Value            string // a const's
	Key              *Type  // of an iterable or a maplike of pairs
	Params           []Param
	Readonly, Static bool
	Special          string // getter, setter, deleter, stringifier
	Exts             string
}

// Def is a definition: an interface, a mixin, a namespace, a dictionary, an enum, a callback or a typedef.
type Def struct {
	Kind, Name, Parent string
	Partial            bool
	Exts               string
	Members            []Member
	Values             []string // an enum's
	Type               Type     // a typedef's, a callback's result
	Params             []Param  // a callback's
	Spec               string   // the file it is of
}

const secureOnly = "[SecureContext]"

var secureContext = regexp.MustCompile(`\bSecureContext\b`)

// Secure says the member is there in a secure context alone: a page served over plain http has it not (Web IDL 3.3.15).
func (m Member) Secure() bool { return secureContext.MatchString(m.Exts) }

// Secure says so of the interface, whose name a page served over plain http has not.
func (d *Def) Secure() bool { return secureContext.MatchString(d.Exts) }

// IDL is what a set of files says, partial definitions and mixins folded in.
type IDL struct {
	Defs     map[string]*Def
	Includes map[string][]string
	// Apart are the calls of one count of arguments that a sentence of a standard's says something of, `TextDecoder.new1`: a declaration of its own, whatever else is one with it (folded)
	Apart map[string]bool
}

var (
	comment = regexp.MustCompile(`(?s)"[^"\n]*"|//[^\n]*|/\*.*?\*/`) // or a string, which may hold two slashes
	token   = regexp.MustCompile(`"[^"]*"|-?(?:0[xX][0-9A-Fa-f]+|\d+\.?\d*(?:[eE][-+]?\d+)?)|\.\.\.|[A-Za-z_][\w-]*|[^\s\w]`)
)

func bare(text string) string {
	return comment.ReplaceAllStringFunc(text, func(c string) string {
		if c[0] == '"' {
			return c
		}
		return " "
	})
}

type reader struct {
	toks []string
	at   int
}

func (r *reader) peek() string {
	if r.at < len(r.toks) {
		return r.toks[r.at]
	}
	return ""
}

func (r *reader) next() string { t := r.peek(); r.at++; return t }

func (r *reader) take(t string) bool {
	if r.peek() == t {
		r.at++
		return true
	}
	return false
}

func (r *reader) want(t string) {
	if got := r.next(); got != t {
		lo := max(0, r.at-12)
		panic(fmt.Sprintf("%q where %q was expected, after %s", got, t, strings.Join(r.toks[lo:min(r.at, len(r.toks))], " ")))
	}
}

func (r *reader) ident() string { return strings.TrimPrefix(r.next(), "_") }

// exts reads `[…]`, its text.
func (r *reader) exts() string {
	if r.peek() != "[" {
		return ""
	}
	lo, depth := r.at, 0
	for {
		switch r.next() {
		case "[", "(":
			depth++
		case "]", ")":
			depth--
		case "":
			panic("an attribute with no end")
		}
		if depth == 0 {
			return strings.Join(r.toks[lo:r.at], "")
		}
	}
}

// Read adds a file's definitions.
func (d *IDL) Read(spec, text string) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%s: %v", spec, e)
		}
	}()
	if d.Defs == nil {
		d.Defs, d.Includes = map[string]*Def{}, map[string][]string{}
	}
	r := &reader{toks: token.FindAllString(bare(text), -1)}
	for r.peek() != "" {
		ext := r.exts()
		partial := r.take("partial")
		def := &Def{Partial: partial, Exts: ext, Spec: spec}
		switch k := r.next(); k {
		case "interface", "namespace", "dictionary":
			if def.Kind = k; k == "interface" && r.take("mixin") {
				def.Kind = "mixin"
			}
			def.Name = r.ident()
			if r.take(":") {
				def.Parent = r.ident()
			}
			r.body(def)
		case "enum":
			def.Kind, def.Name = k, r.ident()
			r.want("{")
			for !r.take("}") {
				if v := r.next(); v != "," {
					def.Values = append(def.Values, strings.Trim(v, `"`))
				}
			}
			r.want(";")
		case "callback":
			def.Kind = k
			if r.take("interface") {
				def.Kind = "callback interface"
				def.Name = r.ident()
				r.body(def)
				break
			}
			def.Name = r.ident()
			r.want("=")
			def.Type = r.typ()
			def.Params = r.params()
			r.want(";")
		case "typedef":
			def.Kind = k
			def.Type = r.typ()
			def.Name = r.ident()
			r.want(";")
		default: // A includes B;
			r.want("includes")
			d.Includes[k] = append(d.Includes[k], r.ident())
			r.want(";")
			continue
		}
		if def.Secure() && (def.Partial || def.Kind == "mixin") { // said of the part, it is so of each member the part has
			for i := range def.Members {
				if !def.Members[i].Secure() {
					def.Members[i].Exts = secureOnly + def.Members[i].Exts
				}
			}
		}
		if was := d.Defs[def.Name]; was != nil && (def.Partial || was.Partial) {
			was.Members = append(was.Members, def.Members...)
			if !def.Partial {
				def.Members, def.Partial = was.Members, false
				d.Defs[def.Name] = def
			}
			continue
		}
		d.Defs[def.Name] = def
	}
	return nil
}

func (r *reader) body(def *Def) {
	r.want("{")
	for !r.take("}") {
		if def.Kind == "dictionary" {
			ext := r.exts()
			p := Param{Required: r.take("required")}
			p.Type = r.typ()
			p.Name = r.ident()
			if r.take("=") {
				p.Default = r.value()
			}
			r.want(";")
			def.Members = append(def.Members, Member{Kind: "field", Name: p.Name, Type: p.Type, Value: p.Default, Exts: ext, Params: []Param{p}})
			continue
		}
		def.Members = append(def.Members, r.member())
	}
	r.want(";")
}

func (r *reader) value() string {
	v := r.next()
	if v == "[" || v == "{" {
		v += r.next()
	}
	return v
}

func (r *reader) member() Member {
	m := Member{Exts: r.exts()}
	for {
		switch r.peek() {
		case "static":
			r.at++
			m.Static = true
			continue
		case "readonly":
			r.at++
			m.Readonly = true
			continue
		case "inherit", "async":
			r.at++
			continue
		case "getter", "setter", "deleter", "stringifier":
			m.Special = r.next()
			if m.Special == "stringifier" && r.take(";") {
				m.Kind, m.Name, m.Type = "operation", "toString", Type{Name: "DOMString"}
				return m
			}
			continue
		}
		break
	}
	switch r.peek() {
	case "constructor":
		r.at++
		m.Kind, m.Name = "constructor", "constructor"
		m.Params = r.params()
	case "const":
		r.at++
		m.Kind = "const"
		m.Type = r.typ()
		m.Name = r.ident()
		r.want("=")
		m.Value = r.value()
	case "attribute":
		r.at++
		m.Kind = "attribute"
		m.Type = r.typ()
		m.Name = r.ident()
	case "iterable", "maplike", "setlike", "async_iterable":
		m.Kind = r.next()
		r.want("<")
		t := r.typ()
		if r.take(",") {
			k := t
			m.Key = &k
			t = r.typ()
		}
		m.Type = t
		r.want(">")
		if r.peek() == "(" {
			m.Params = r.params()
		}
	default:
		m.Kind = "operation"
		m.Type = r.typ()
		if r.peek() != "(" {
			m.Name = r.ident()
		} else {
			m.Name = m.Special // the unnamed getter
		}
		m.Params = r.params()
	}
	r.want(";")
	return m
}

func (r *reader) params() []Param {
	r.want("(")
	var out []Param
	for !r.take(")") {
		r.take(",")
		ext := r.exts()
		p := Param{Optional: r.take("optional")}
		p.Type = r.typ()
		if p.Type.Exts == "" {
			p.Type.Exts = ext
		}
		p.Variadic = r.take("...")
		p.Name = r.ident()
		if r.take("=") {
			p.Default = r.value()
		}
		out = append(out, p)
	}
	return out
}

func (r *reader) typ() Type {
	t := Type{Exts: r.exts()}
	if r.take("(") {
		for {
			t.Arms = append(t.Arms, r.typ())
			if !r.take("or") {
				break
			}
		}
		r.want(")")
	} else {
		t.Name = r.next()
		for { // `unsigned long long`, `unrestricted double`
			switch t.Name {
			case "unsigned", "unrestricted", "unsigned long", "long":
				if p := r.peek(); p == "short" || p == "long" || p == "float" || p == "double" {
					t.Name += " " + r.next()
					continue
				}
			}
			break
		}
		if r.take("<") {
			for !r.take(">") {
				if !r.take(",") {
					t.Args = append(t.Args, r.typ())
				}
			}
		}
	}
	t.Nullable = r.take("?")
	return t
}

// Members are an interface's own: its partial definitions', and those of the mixins it includes.
func (d *IDL) Members(name string) []Member {
	def := d.Defs[name]
	if def == nil {
		return nil
	}
	out := append([]Member(nil), def.Members...)
	for _, m := range d.Includes[name] {
		out = append(out, d.Members(m)...)
	}
	return out
}

// Text is a member as WebIDL writes it, the evidence's column, which ParseMember reads back.
func (m Member) Text() string {
	var ps []string
	for _, p := range m.Params {
		s := ""
		if p.Optional {
			s = "optional "
		}
		s += p.Type.String()
		if p.Variadic {
			s += "..."
		}
		s += " " + p.Name
		if p.Default != "" {
			s += " = " + p.Default
		}
		ps = append(ps, s)
	}
	args := "(" + strings.Join(ps, ", ") + ");"
	pre := ""
	if m.Secure() {
		pre = secureOnly + " "
	}
	if m.Static {
		pre += "static "
	}
	switch m.Kind {
	case "constructor":
		return pre + "constructor" + args
	case "const":
		return pre + "const " + m.Type.String() + " " + m.Name + " = " + m.Value + ";"
	case "attribute":
		if m.Readonly {
			pre += "readonly "
		}
		return pre + "attribute " + m.Type.String() + " " + m.Name + ";"
	case "field":
		if m.Params[0].Required {
			pre += "required "
		}
		s := pre + m.Type.String() + " " + m.Name
		if m.Value != "" {
			s += " = " + m.Value
		}
		return s + ";"
	case "iterable", "maplike", "setlike", "async_iterable":
		s := pre + m.Kind + "<"
		if m.Readonly {
			s = pre + "readonly " + m.Kind + "<"
		}
		if m.Key != nil {
			s += m.Key.String() + ", "
		}
		return s + m.Type.String() + ">;"
	}
	return pre + m.Type.String() + " " + m.Name + args
}

// ParseMember reads a row's WebIDL.
func ParseMember(text string) (m Member, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%q is no member: %v", text, e)
		}
	}()
	r := &reader{toks: token.FindAllString(text, -1)}
	return r.member(), nil
}
