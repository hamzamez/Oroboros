package winhdr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// COM'S INTERFACES, EACH ASKED FOR BY ITS NAME (docs/com-research.md §4, §9). The SDK's C headers write an interface I as a struct of one field, the address of a table, and the table as a struct IVtbl whose fields are I's
// methods in their order. So a method is a function's row with a place in a table: `method I.m place=5` and its prototype, `HRESULT __stdcall I_m(I *This, …)`, and is drafted by the rules of a function, but for its call,
// `call This[0][5](This, …)`, and for what COM's rules say of every method and no header repeats:
//
//	an object given   the caller's still: who wants it longer asks for an owner of his own (AddRef)
//	memory given      the caller's still, who may free it when the call has answered
//	an object left    new, the caller's to end, and of the apartment the object is, which it so holds
//	a BSTR given      the caller's still; one left is new and the caller's, and of no apartment
//	a VARIANT given   by value, its tag and its two words; one that has an address in it is not given (automation.oro)
//
// (Microsoft, Rules for Managing Reference Counts; Memory Management Rules.) What the C text has lost, an interface's number and its base, is in the header's C++ half, and a class's number beside it.
//
// interfaces.txt names what is asked for: `IPersistFile`, or `class ShellLink IShellLinkW`, a class and the interface it is made at.

// Wanted is what interfaces.txt names.
type Wanted struct {
	Interfaces []string
	Classes    [][2]string
}

// ReadWanted reads interfaces.txt.
func ReadWanted(dir string) (a Wanted, err error) {
	b, err := os.ReadFile(filepath.Join(dir, "interfaces.txt"))
	if err != nil {
		return a, err
	}
	for _, l := range strings.Split(string(b), "\n") {
		l, _, _ = strings.Cut(strings.TrimSpace(l), "#")
		switch f := strings.Fields(l); {
		case len(f) == 0:
		case len(f) == 1:
			a.Interfaces = append(a.Interfaces, f[0])
		case len(f) == 3 && f[0] == "class":
			a.Classes = append(a.Classes, [2]string{f[1], f[2]})
		default:
			return a, fmt.Errorf("interfaces.txt: %q names no interface, and is no `class C I`", l)
		}
	}
	return a, nil
}

const guid = `"([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})"`

// base is every interface's first three, which are written by hand in each module (head).
var base = []string{"QueryInterface", "AddRef", "Release"}

// comRows are the rows of what is asked for that this unit has and none before it did, and the declarations of the types they name.
func (h *Header) comRows(h86 *Header, a Wanted, done map[string]bool, need map[*Decl]bool) (rows []Row, err error) {
	source := func(d *Decl) (string, error) {
		b, err := os.ReadFile(h.Files[d.File])
		return string(b), err
	}
	for _, i := range a.Interfaces {
		d := h.TagD["struct "+i+"Vtbl"]
		if done[i] || d == nil || !h.IsSDK[d.File] {
			continue
		}
		done[i] = true
		mod := Module(h.Files[d.File]) + "/" + i
		text, err := source(d)
		if err != nil {
			return nil, err
		}
		m := regexp.MustCompile(`MIDL_INTERFACE\(` + guid + `\)\s*` + i + `\b\s*(?::\s*public\s+(\w+))?`).FindStringSubmatch(text)
		class := false // C++ alone has it (classes.go)
		if m == nil {
			m = regexp.MustCompile(`(?m)^interface\s+\w+\(` + guid + `\)\s+` + i + `\s*:\s*public\s+(\w+)`).FindStringSubmatch(text)
			class = m != nil
		}
		if m == nil {
			return nil, fmt.Errorf("%s: its header does not say its number", i)
		}
		facts := map[string]string{"iid": m[1]}
		if m[2] != "" {
			facts["base"] = m[2]
		}
		rows = append(rows, Row{Header: mod, Kind: "interface", Name: i, Facts: facts})
		ms, err := methods(i, d.Text)
		if err != nil {
			return nil, err
		}
		from := len(base) // the methods of what it extends are that interface's, and are had by asking for it
		if up := h.TagD["struct "+m[2]+"Vtbl"]; up != nil {
			ups, err := methods(m[2], up.Text)
			if err != nil {
				return nil, err
			}
			from = len(ups)
		}
		of86 := ""
		if e := h86.TagD["struct "+i+"Vtbl"]; e != nil {
			of86 = e.Text
		}
		ms86, _ := methods(i, of86)
		for k, f := range ms {
			if k < len(base) && f[0] != base[k] {
				return nil, fmt.Errorf("%s: its place %d is %s, and every interface has %s there", i, k, f[0], base[k])
			}
			if k < from {
				continue
			}
			r := Row{Header: mod, Kind: "method", Name: f[0], Text: f[1], Facts: map[string]string{"place": strconv.Itoa(k)}}
			if class {
				r.Text = h.byAddress(f[1], h.Recs["struct "+i+"Vtbl"].Fields[k])
			}
			if k >= len(ms86) || ms86[k] != f {
				r.Facts["no"] = "its prototype is another on i686"
			}
			rows = append(rows, r)
		}
		for _, f := range h.Recs["struct "+i+"Vtbl"].Fields[from:] {
			h.reach(&Decl{Names: []Param{f}}, need)
		}
	}
	for _, c := range a.Classes {
		d := h.TagD["struct "+c[1]+"Vtbl"]
		if done["class "+c[0]] || d == nil || !h.IsSDK[d.File] {
			continue
		}
		text, err := source(d)
		if err != nil {
			return nil, err
		}
		m := regexp.MustCompile(`DECLSPEC_UUID\(` + guid + `\)\s*` + c[0] + `\s*;`).FindStringSubmatch(text)
		clsid := ""
		if m != nil {
			clsid = m[1]
		} else if m = regexp.MustCompile(`DEFINE_GUID\(\s*CLSID_` + c[0] + `\s*,([^)]*)\)`).FindStringSubmatch(text); m != nil { // or as the eleven numbers a GUID is made of
			if clsid, err = eleven(m[1]); err != nil {
				return nil, fmt.Errorf("class %s: %v", c[0], err)
			}
		} else {
			return nil, fmt.Errorf("class %s: %s's header does not say its number", c[0], c[1])
		}
		done["class "+c[0]] = true
		rows = append(rows, Row{Header: Module(h.Files[d.File]) + "/" + c[0], Kind: "class", Name: c[0], Facts: map[string]string{"clsid": clsid, "makes": c[1]}})
	}
	return rows, nil
}

// byAddress is the prototype of a class's method, which writes a struct it answers where its caller says: C's own rule for a function that answers one is another, and a method of C++ has this one whatever the struct's length.
func (h *Header) byAddress(text string, f Param) string {
	t := f.Type
	for t != nil && t.K == KPtr {
		t = t.To
	}
	if t == nil || t.K != KFunc {
		return text
	}
	r := t.Fn.Result.Type
	for r != nil && r.K == KName {
		r = h.Types[r.Name]
	}
	if r == nil || r.K != KTag || strings.HasPrefix(r.Name, "enum ") {
		return text
	}
	of, rest, _ := strings.Cut(text, " __stdcall ")
	this, args, more := strings.Cut(strings.TrimSuffix(rest, ")"), ", ")
	if more {
		args = ", " + args
	}
	return "void __stdcall " + this + ", _Out_ " + of + " *answer" + args + ")"
}

var reMethod = regexp.MustCompile(`^(.*?)\(__stdcall \*(\w+)\)\((.*)\)$`)

// methods are a table's functions in their order, each its name and its prototype under the interface's name.
func methods(i, table string) (out [][2]string, err error) {
	_, body, ok := strings.Cut(table, "{")
	end := strings.LastIndex(body, "}")
	if !ok || end < 0 {
		return nil, fmt.Errorf("%s: its table has no body", i)
	}
	for _, f := range strings.Split(body[:end], ";") { // no prototype has one inside
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		m := reMethod.FindStringSubmatch(f)
		if m == nil {
			return nil, fmt.Errorf("%s: a field of its table is no function: %s", i, f)
		}
		out = append(out, [2]string{m[2], strings.TrimSpace(m[1]) + " __stdcall " + i + "_" + m[2] + "(" + m[3] + ")"})
	}
	return out, nil
}

// last is a module's own name, the end of its path.
func last(mod string) string { return mod[strings.LastIndex(mod, "/")+1:] }

// isModule says a path is one a program can write.
func isModule(mod string) bool {
	for _, s := range strings.Split(mod, "/") {
		if !identifier(s) {
			return false
		}
	}
	return true
}

// symbol is the name a row's prototype declares.
func (r Row) symbol() string {
	if r.Kind == "method" {
		return last(r.Header) + "_" + r.Name
	}
	return r.Name
}

// object is what a method is given or leaves where it is the address of an interface that is asked for: an object, by that interface. A function of a library is not read so: COM's rules bind an interface's
// methods, and SHSetThreadRef keeps an object with no owner of its own, so of a function a person reads whose the object is.
func (d *decl) object(c class) class {
	if d.row.Kind != "method" {
		return c
	}
	if c.K == cHandle && c.Mod == "wtypes" && c.Name == "BSTR" { // a kind that ends itself, and wtypes' is the word of it
		return class{K: cHandle, Mod: "bstr", Name: "Text", Const: c.Const, com: true, whole: true}
	}
	if c.K != cPtr {
		return c
	}
	if p := d.m.classOf(c.To); p.K == cCOM {
		if i := strings.TrimPrefix(p.Name, "struct "); d.m.coms[i].Name != "" {
			return class{K: cHandle, Mod: d.m.coms[i].Header, Name: i, Const: c.Const, com: true}
		}
	}
	return c
}

// number is a GUID as a record.
func number(s string) string {
	h := strings.ReplaceAll(s, "-", "")
	at := func(a, b int) uint64 { n, _ := strconv.ParseUint(h[a:b], 16, 64); return n }
	var bs []string
	for i := 16; i < 32; i += 2 {
		bs = append(bs, strconv.FormatUint(at(i, i+2), 10))
	}
	return fmt.Sprintf("record { Data1 : %d, Data2 : %d, Data3 : %d, Data4 : array { %s } }", at(0, 8), at(8, 12), at(12, 16), strings.Join(bs, ", "))
}

// eleven is a GUID written as DEFINE_GUID's arguments, in the form an annotation has.
func eleven(args string) (string, error) {
	var n []uint64
	for i, a := range strings.Split(args, ",") {
		bits := 8
		if i < 3 {
			bits = []int{32, 16, 16}[i]
		}
		v, err := strconv.ParseUint(strings.TrimSpace(a), 0, bits)
		if err != nil {
			return "", err
		}
		n = append(n, v)
	}
	if len(n) != 11 {
		return "", fmt.Errorf("a GUID of %d numbers", len(n))
	}
	return fmt.Sprintf("%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x", n[0], n[1], n[2], n[3], n[4], n[5], n[6], n[7], n[8], n[9], n[10]), nil
}

const unknown = "unknwnbase/IUnknown"

// heads writes what every interface's module has, and every class's.
func (m *Model) heads() {
	for _, r := range m.classes {
		i, ok := m.coms[r.Facts["makes"]]
		if !ok {
			m.head[r.Header] = "    // left out: " + r.Facts["makes"] + ", which it is made at, is not asked for\n"
			continue
		}
		k, hr := m.ref(r.Header, i.Header, i.Name), m.ref(r.Header, "winnt", "HRESULT")
		g, dw, a := m.ref(r.Header, "guiddef", "GUID"), m.ref(r.Header, "minwindef", "DWORD"), m.ref(r.Header, "com", "Apartment")
		m.uses[r.Header]["../result"] = true
		m.head[r.Header] = "    CLSID = " + number(r.Facts["clsid"]) + "\n    IID = " + number(i.Facts["iid"]) + "\n" +
			"    fn CoCreateInstance(a ∈ " + a + ", rclsid ∈ " + g + ", dwClsContext ∈ " + dw + ", riid ∈ " + g + ") (ppv ∈ Option(" + k + "), r ∈ " + hr + ") ensure ppv ↦ a && a' ↦ _ {\n" +
			"        host expr call CoCreateInstance(&rclsid, NULL, dwClsContext, &riid, &ppv) stdcall lib \"ole32\"\n    }\n" +
			"    // a new one, by this process or by a server of its own on this machine; 'err is why there is none\n" +
			"    pub fn new(a ∈ " + a + ") (result.Result(" + k + ", " + hr + ")) { (p, r) = CoCreateInstance(a, CLSID, 5, IID); case p { 'some(k) -> result.'ok(k); 'none -> result.'err(r) } }\n"
	}
	for i, r := range m.coms {
		var b strings.Builder
		fmt.Fprintf(&b, "    pub set %s = host \"%s*\"\n", i, i)
		if r.Header != unknown {
			up := "`windows/" + unknown + "`.IUnknown"
			if of, ok := m.coms[r.Facts["base"]]; ok && of.Header != unknown {
				up = "`windows/" + of.Header + "`." + of.Name + " ∩ " + up
			}
			fmt.Fprintf(&b, "    axiom %s ⊆ %s\n", i, up)
		}
		fmt.Fprintf(&b, "    fn Release(This ∈ %s) () implicit where This ↦ _ { host stmt call This[0][2](This) stdcall }\n", i)
		if r.Header != unknown {
			any, hr := m.ref(r.Header, unknown, "IUnknown"), m.ref(r.Header, "winnt", "HRESULT")
			m.uses[r.Header]["../result"] = true
			fmt.Fprintf(&b, "    IID = %s\n", number(r.Facts["iid"]))
			fmt.Fprintf(&b, "    fn QueryInterface(This ∈ %s, riid ∈ %s) (ppvObject ∈ Option(%s), r ∈ %s) ensure ppvObject ↦ This && This' ↦ _ { host expr call This[0][0](This, &riid, &ppvObject) stdcall }\n",
				any, m.ref(r.Header, "guiddef", "GUID"), i, hr)
			b.WriteString("    // the same object, by this interface; 'err where it has none\n")
			fmt.Fprintf(&b, "    pub fn of(This ∈ %s) (result.Result(%s, %s)) { (p, r) = QueryInterface(This, IID); case p { 'some(k) -> result.'ok(k); 'none -> result.'err(r) } }\n", any, i, hr)
		}
		m.head[r.Header] = b.String()
	}
}

// FileOf is the file of targets/win32 a module is in: a header's by its name, and an interface's by its own.
func FileOf(mod string) string { return last(mod) + ".oro" }
