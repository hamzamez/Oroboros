package winhdr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// THE DRAFT: a header's functions as the hand files declare theirs, derived from the rows (rows.go), from what a person wrote in the same files, and from what a person claims beside them (prose.tsv).
// Nothing else is said: what SAL leaves open is left out, with its reason.

// Hand is what a person wrote of a module.
type Hand struct {
	Sets map[string]string // a set's name to what it is
	Fns  map[string]bool   // names declared
	Syms map[string]bool   // C functions called
}

// wrote says a person declares a function of that name.
func (h *Hand) wrote(fn string) bool { return h != nil && h.Fns[fn] }

func (h *Hand) has(set string) string {
	if h == nil {
		return ""
	}
	return h.Sets[set]
}

// Claim is a person's sentence: prose.tsv.
type Claim struct{ Name, Says, Arg, Why string }

// Model is the rows read back as C.
type Model struct {
	R     *Reader
	Fns   []Row
	Const map[string][]Row  // a module's constants
	Value map[string]string // a constant's value, where one name has one
	Hand  map[string]*Hand

	coms    map[string]Row // each interface asked for
	classes []Row
	head    map[string]string // what an interface's module has beside its methods
	fd      map[string]*Decl
	packs   map[string][2]int
	mod     map[string]string // a typedef's or a tag's header
	differs map[string]bool
	ptrs    map[string]bool   // an integer of a pointer's width
	named   map[string]string // a tag to the typedef that names it
	layouts map[string]*rlayout
	recs    map[string]*recSet
	inUse   map[string]bool
	claims  map[string][]Claim
	Used    map[string]bool // claims that something asked for

	sets map[string]map[string]string // module → set → its text
	uses map[string]map[string]bool
	fns  map[string][]string
	left map[string]map[string]string // module → function → why
	ok   map[string][]string          // module → drafted C functions
	alln map[string]map[string]bool   // module → names it declares

	// a record's fields as C reaches them, `s.Offset`, and the record as C names it: what the check asks clang of
	CPath map[string]map[string]string
	CName map[string]string

	gives map[string]string   // a record to the form of it a program gives, or nothing (given.go)
	told  map[string]string   // of each record of a block, why it is not told, or nothing
	Asks  []Asked             // what clang is asked beside the layouts
	notes map[string][]string // a module's lines on what a form of a function was left out for

	home map[string]string // a set a person declares, to its module: a header that says a typedef again is that header's

	Checked86, Has86 int
}

// Mark begins what the generator writes in a file; what is above it is a person's.
const Mark = "// ---- drafted off the SDK's header by gauntlet/stdlib/wingen.go: write above this line, and the generator keeps it"

// NewModel reads rows.
func NewModel(rows []Row, claims []Claim, hand map[string]*Hand) *Model {
	m := &Model{R: NewReader(), Const: map[string][]Row{}, Value: map[string]string{}, Hand: hand, fd: map[string]*Decl{}, packs: map[string][2]int{}, mod: map[string]string{}, differs: map[string]bool{}, ptrs: map[string]bool{},
		named: map[string]string{}, layouts: map[string]*rlayout{}, recs: map[string]*recSet{}, inUse: map[string]bool{}, claims: map[string][]Claim{}, Used: map[string]bool{},
		sets: map[string]map[string]string{}, uses: map[string]map[string]bool{}, fns: map[string][]string{}, left: map[string]map[string]string{}, ok: map[string][]string{}, alln: map[string]map[string]bool{}}
	m.told, m.notes, m.gives = map[string]string{}, map[string][]string{}, map[string]string{}
	m.coms, m.head = map[string]Row{}, map[string]string{}
	m.CPath, m.CName, m.home = map[string]map[string]string{}, map[string]string{}, map[string]string{}
	for mod, h := range hand {
		for s := range h.Sets {
			if m.home[s] != "" {
				m.home[s] = "-" // two modules have one
			} else {
				m.home[s] = mod
			}
		}
	}
	for _, c := range claims {
		m.claims[c.Name] = append(m.claims[c.Name], c)
	}
	known := &Type{K: KBase, Name: "int"}
	for _, r := range rows {
		if r.Kind == "type" && strings.HasPrefix(r.Text, "typedef") {
			for _, n := range strings.Split(r.Name, ",") {
				m.R.Types[n] = known
			}
		}
	}
	for _, r := range rows {
		switch r.Kind {
		case "const":
			m.Const[r.Header] = append(m.Const[r.Header], r)
			m.Value[r.Name] = r.Facts["value"]
			continue
		case "interface":
			m.coms[r.Name] = r
			continue
		case "class":
			m.classes = append(m.classes, r)
			continue
		case "fn", "method":
			m.Fns = append(m.Fns, r)
		}
		n := len(m.R.Decls)
		if r.Kind == "type" {
			for _, x := range strings.Split(r.Name, ",") {
				if m.R.Types[x] == known && m.R.TypeD[x] == nil {
					delete(m.R.Types, x)
				}
			}
		}
		m.R.Read(Lex(nil, r.Text+";", 0, r.Pack(false)))
		for _, d := range m.R.Decls[n:] {
			if r.Kind == "fn" || r.Kind == "method" {
				m.fd[r.symbol()] = d
				continue
			}
			for _, t := range d.Tags {
				if m.mod[t] == "" {
					m.mod[t] = r.Header
					m.packs[t] = [2]int{r.Pack(false), r.Pack(true)}
					m.differs[t] = r.Facts["x86"] != ""
				}
			}
			for _, p := range d.Names {
				if m.mod[p.Name] == "" {
					m.mod[p.Name] = r.Header
					m.differs[p.Name] = r.Facts["x86"] != ""
					m.ptrs[p.Name] = r.Facts["x86"] == "ptr"
					if first := d.Names[0]; m.ptrs[p.Name] && p.Type.K == KPtr && first.Type.K != KPtr { // PULONG_PTR, beside ULONG_PTR, is a pointer to one
						m.ptrs[p.Name], m.differs[p.Name] = false, false
						m.R.Types[p.Name] = &Type{K: KPtr, To: &Type{K: KName, Name: first.Name}}
					}
				}
				if p.Type.K == KTag && m.named[p.Type.Name] == "" {
					m.named[p.Type.Name] = p.Name
				}
			}
		}
	}
	for _, c := range m.R.Recs {
		if slices.ContainsFunc(c.Fields, func(f Param) bool { return f.Bits != "" }) {
			m.units(c)
		}
	}
	return m
}

// claimsOf are a person's sentences of a kind about a name, where it may have several.
func (m *Model) claimsOf(name, says string) []string {
	var out []string
	for _, c := range m.claims[name] {
		if c.Says == says {
			m.Used[name+" "+says] = true
			if arg := c.Arg; says == "where" && strings.Contains(arg, "||") {
				out = append(out, "("+arg+")") // it is one conjunct beside others
			} else {
				out = append(out, arg)
			}
		}
	}
	return out
}

// Numbers are the places of a function's parameters that are addresses given as numbers.
func (m *Model) Numbers(mod, fn string) (out []int) {
	if d := m.fd[fn]; d != nil && d.Fn != nil {
		for i, p := range d.Fn.Params {
			if slices.Contains(m.claimsOf(mod+"."+fn, "number"), p.Name) {
				out = append(out, i)
			}
		}
	}
	return
}

// AnswersABlock says a function's own answer is the address of a block it made, or a handle in name alone, which crosses as an integer of an address's width.
func (m *Model) AnswersABlock(mod, fn string) bool {
	return slices.Contains(m.claimsOf(mod+"."+fn, "number"), "-") || slices.ContainsFunc(m.claimsOf(mod+"."+fn, "freed by"), func(a string) bool { return strings.HasPrefix(a, "- ") })
}

// claim is a person's sentence of a kind about a name, and marks it asked for.
func (m *Model) claim(name, says string) (string, bool) {
	for _, c := range m.claims[name] {
		if c.Says == says {
			m.Used[name+" "+says] = true
			return c.Arg, true
		}
	}
	return "", false
}

// Unused are the claims nothing asked for: of a function not drafted, or of nothing.
func (m *Model) Unused() []Claim {
	var out []Claim
	for _, n := range sorted(m.claims) {
		for _, c := range m.claims[n] {
			mod, fn, _ := strings.Cut(c.Name, ".")
			if h := m.Hand[mod]; c.Says == "lends" && h != nil && (h.Fns[fn] || h.Syms[fn]) {
				continue // a person's declaration, which says it itself: win32lends_test.go holds the two together
			}
			if !m.Used[c.Name+" "+c.Says] {
				out = append(out, c)
			}
		}
	}
	return out
}

type leaveOut struct{ why string }

func out(f string, a ...any) { panic(leaveOut{fmt.Sprintf(f, a...)}) }

// catch is a reason instead of a value.
func catch(f func()) (why string) {
	defer func() {
		if e := recover(); e != nil {
			l, ok := e.(leaveOut)
			if !ok {
				panic(e)
			}
			why = l.why
		}
	}()
	f()
	return ""
}

type kind int

const (
	cInt kind = iota
	cHandle
	cRec
	cPtr
	cVoid
	cFunc
	cFloat
	cArray
	cCOM
	cOther
)

// class is what a type is here.
type class struct {
	K       kind
	Mod     string // the set's, where it has one
	Name    string
	Size    Size
	Signed  bool
	To      *Type
	Len     string // of how many, an array's
	Const   bool
	SAL     []Ann
	Tag     string
	Fn      *Fn
	Why     string
	addr    string // the typedef that names an address, PSID
	unknown bool
	com     bool   // an interface that is asked for (com.go)
	whole   bool   // and what holds nothing: a BSTR
	table   *class // a pointer a person says is a handle, as the pointer it is: with a count it is a table of the program's, and no handle
}

var baseSets = map[string][2]string{"char": {"winnt", "CHAR"}, "signed char": {"winnt", "CHAR"}, "unsigned char": {"minwindef", "BYTE"}, "short": {"winnt", "SHORT"}, "unsigned short": {"minwindef", "WORD"},
	"int": {"minwindef", "INT"}, "unsigned int": {"minwindef", "UINT"}, "long": {"winnt", "LONG"}, "unsigned long": {"minwindef", "DWORD"}, "__int64": {"winnt", "LONGLONG"},
	"unsigned __int64": {"winnt", "ULONGLONG"}, "wchar_t": {"winnt", "WCHAR"}}

var reHandle = regexp.MustCompile(`^(H[A-Z0-9_]+|[A-Z0-9_]*HANDLE)$`)

// classOf reads a type down to what it is, the outermost of the SDK's names its set.
func (m *Model) classOf(t *Type) class {
	switch t.K {
	case KBase:
		switch t.Name {
		case "void":
			return class{K: cVoid, Const: t.Const}
		case "float", "double": // C's two are LLVM's, a number with NaN, the infinities and two zeros beside F64's (ADR 0291)
			return class{K: cFloat, Mod: theLLVM, Name: t.Name, Size: baseSize[t.Name], Const: t.Const}
		}
		s, ok := baseSets[t.Name]
		if !ok {
			return class{K: cOther, Why: "the type " + t.Name}
		}
		return class{K: cInt, Mod: s[0], Name: s[1], Size: baseSize[t.Name], Signed: !strings.HasPrefix(t.Name, "unsigned") && t.Name != "wchar_t", Const: t.Const}
	case KPtr:
		c := class{K: cPtr, To: t.To, Const: t.Const}
		if t.To.K == KFunc {
			return class{K: cFunc, Fn: t.To.Fn}
		}
		// a pointer to a struct no program sees inside is a name for what the host holds, and its kind is the struct's
		if p := m.classOf(t.To); p.K == cRec && m.R.Recs[p.Tag] == nil && strings.HasPrefix(p.Tag, "struct ") {
			name := m.tagName(p.Tag)
			mod := m.mod[m.named[p.Tag]]
			if mod != "" && mod != "c" && m.Hand[mod].has(name) == "" {
				m.handle(mod, name, name+"*")
				return class{K: cHandle, Mod: mod, Name: name, Const: t.Const}
			}
		} else if p.K == cRec && p.Mod != "" && p.Mod != "c" { // or one a person says no program is to look inside
			if _, ok := m.claim(p.Mod+"."+p.Name, "handle"); ok {
				m.handle(p.Mod, p.Name, p.Name+"*")
				return class{K: cHandle, Mod: p.Mod, Name: p.Name, Const: t.Const, table: &c}
			}
		}
		return c
	case KFunc:
		return class{K: cFunc, Fn: t.Fn}
	case KArray:
		return class{K: cArray, To: t.To, Len: t.Len}
	case KTag:
		if m.R.IsInterface(t.Name) {
			return class{K: cCOM, Name: t.Name}
		}
		mod, name := m.mod[t.Name], m.tagName(t.Name)
		if strings.HasPrefix(t.Name, "enum ") {
			if mod == "" {
				return class{K: cOther, Why: "an enumeration no header defines, " + t.Name}
			}
			return class{K: cInt, Mod: mod, Name: name, Size: word(4), Signed: true, Const: t.Const}
		}
		// a union that has a name and is read as an integer is that integer: ULARGE_INTEGER
		if u := m.R.Recs[t.Name]; u != nil && u.Union && m.named[t.Name] != "" && mod != "c" {
			if f := m.choose(u); f != nil {
				if k := m.classOf(f.Type); k.K == cInt && k.Size == m.layout(t.Name).size {
					return class{K: cInt, Mod: m.mod[name], Name: name, Size: k.Size, Signed: k.Signed, Const: t.Const}
				}
			}
		}
		return class{K: cRec, Mod: mod, Name: name, Tag: t.Name, Const: t.Const}
	}
	n := t.Name
	if k, ok := strings.CutPrefix(n, ofKind); ok {
		mod, name, _ := strings.Cut(k, ".")
		return class{K: cHandle, Mod: mod, Name: name, Const: t.Const}
	}
	if signed, ok := ptrSized[n]; ok {
		name := n
		switch n {
		case "size_t", "uintptr_t":
			name = "ULONG_PTR"
		case "intptr_t", "ptrdiff_t", "__int3264":
			name = "LONG_PTR"
		}
		return class{K: cInt, Mod: "basetsd", Name: name, Size: ptrSize, Signed: signed, Const: t.Const}
	}
	mod := m.mod[n]
	to := m.R.Types[n]
	if m.ptrs[n] && mod != "c" && m.Hand[mod].has(n) == "" {
		return class{K: cInt, Mod: mod, Name: n, Size: ptrSize, Signed: !strings.HasPrefix(m.R.base(to), "unsigned"), Const: t.Const}
	}
	if to == nil {
		return class{K: cOther, Why: "the type " + n + ", which no header read defines"}
	}
	if h := m.home[n]; h != "" && h != "-" && mod != "c" {
		mod = h
	}
	c := m.classOf(to)
	if d := m.R.TypeD[n]; d != nil {
		for _, p := range d.Names {
			if p.Name == n {
				c.SAL = append(append([]Ann(nil), p.SAL...), c.SAL...)
			}
		}
	}
	c.Const = c.Const || t.Const
	if h := m.Hand[mod]; h != nil && h.Sets[n] != "" {
		switch rhs := h.Sets[n]; {
		case n == "LPSTR":
		case strings.HasPrefix(rhs, "host \""):
			return class{K: cHandle, Mod: mod, Name: n, Const: c.Const}
		case strings.HasPrefix(rhs, "record"):
			return class{K: cRec, Mod: mod, Name: n, Tag: c.Tag, Const: c.Const}
		case c.K == cRec: // LARGE_INTEGER, a union a person reads as its integer
			z, err := m.SizeOf(to)
			if err != nil {
				return class{K: cOther, Why: err.Error()}
			}
			return class{K: cInt, Mod: mod, Name: n, Size: z, Signed: strings.Contains(rhs, "LONGLONG") && !strings.HasPrefix(rhs, "U"), Const: c.Const}
		}
	}
	if m.differs[n] && c.K == cInt && c.Size.S == 8 && c.Size.S86 == 8 {
		if _, ok := m.claim(mod+"."+n, "word"); ok { // the 32-bit header spells it with #define, and no type is there to read
			return class{K: cInt, Mod: mod, Name: n, Size: ptrSize, Signed: c.Signed, Const: c.Const}
		}
		return class{K: cOther, Why: n + ", a type that differs between x86_64 and i686"}
	}
	if mod == "c" || mod == "" {
		return c
	}
	switch c.K {
	case cFunc:
		c.Mod, c.Name = mod, n
	case cInt:
		c.Mod, c.Name = mod, n
	case cFloat:
		c.Mod, c.Name = m.alias(mod, n, c)
	case cHandle:
		if _, ok := m.claim(mod+"."+n, "handle"); ok { // `typedef HANDLE HPROFILE`, which a function of its own ends
			m.ownKind(mod, n)
			c.Mod, c.Name = mod, n
		} else {
			c.Mod, c.Name = m.alias(mod, n, c)
		}
	case cRec:
		c.Name, c.Mod = n, mod
		if m.named[c.Tag] != "" {
			c.Name, c.Mod = m.named[c.Tag], m.mod[m.named[c.Tag]]
		}
	case cPtr:
		p := m.classOf(c.To)
		if _, ok := m.claim(mod+"."+n, "handle"); ok {
			m.handle(mod, n, n+"__*")
			bytes := c
			bytes.addr = n
			return class{K: cHandle, Mod: mod, Name: n, Const: c.Const, table: &bytes}
		}
		switch {
		case p.K == cVoid && reHandle.MatchString(n):
			m.handle(mod, n, n+"__*")
			return class{K: cHandle, Mod: mod, Name: n, Const: c.Const}
		case p.K == cVoid && !generic[n]:
			c.addr = n
		case p.K == cRec && m.opaque(p.Tag):
			m.handle(mod, n, strings.TrimPrefix(p.Tag, "struct ")+"*")
			return class{K: cHandle, Mod: mod, Name: n, Const: c.Const}
		}
	}
	return c
}

// theLLVM is the module that has C's `double` and `float`, no header's.
const theLLVM = "../llvm"

// ofKind begins the name of a type a person says is a kind of its own, where the header says HANDLE (decl.kinds).
const ofKind = "@"

// generic are the names of `void*` that say nothing of what is there.
var generic = map[string]bool{"PVOID": true, "LPVOID": true, "LPCVOID": true, "PCVOID": true, "PVOID64": true}

// opaque says a struct is one no program sees inside: never defined, or DECLARE_HANDLE's, a struct of one unused integer.
func (m *Model) opaque(tag string) bool {
	c := m.R.Recs[tag]
	return c == nil && !strings.HasPrefix(tag, "union") || c != nil && len(c.Fields) == 1 && c.Fields[0].Name == "unused"
}

func (m *Model) tagName(tag string) string {
	if n := m.named[tag]; n != "" {
		return n
	}
	n := tag[strings.Index(tag, " ")+1:]
	return strings.TrimPrefix(strings.TrimLeft(n, "_"), "tag")
}

func (m *Model) set(mod, name, text string) {
	if m.sets[mod] == nil {
		m.sets[mod] = map[string]string{}
	}
	if h := m.Hand[mod]; h != nil && h.Sets[name] != "" {
		return
	}
	m.sets[mod][name] = text
}

func (m *Model) handle(mod, name, host string) {
	m.set(mod, name, "    pub set "+name+" = host \""+host+"\"\n")
}

func (m *Model) alias(mod, name string, c class) (string, string) {
	if c.Mod == mod && c.Name == name {
		return mod, name
	}
	m.set(mod, name, "    pub set "+name+" = "+m.ref(mod, c.Mod, c.Name)+"\n")
	return mod, name
}

// ref is a set's name as module `from` writes it.
func (m *Model) ref(from, mod, name string) string {
	if from == mod {
		return name
	}
	if m.uses[from] == nil {
		m.uses[from] = map[string]bool{}
	}
	m.uses[from][mod] = true
	return last(mod) + "." + name
}

func intRange(z Size, signed bool) string {
	if signed {
		return fmt.Sprintf("-2^%d..2^%d-1", 8*z.S-1, 8*z.S-1)
	}
	return fmt.Sprintf("0..2^%d-1", 8*z.S)
}

// intSet declares an integer type's set and is its name from a module.
func (m *Model) intSet(from string, c class) string {
	if !identifier(c.Mod) {
		out("a type of %s.h, whose name is no module's", c.Mod)
	}
	text := intRange(c.Size, c.Signed)
	if c.Size.S != c.Size.S86 {
		text = "ULONG_PTR"
		if c.Signed {
			text = "LONG_PTR"
		}
		if c.Name != text {
			text = m.ref(c.Mod, "basetsd", text)
		}
	}
	m.set(c.Mod, c.Name, "    pub set "+c.Name+" = "+text+"\n")
	return m.ref(from, c.Mod, c.Name)
}

var reIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func identifier(s string) bool { return reIdent.MatchString(s) }

var words = map[string]bool{"fn": true, "set": true, "array": true, "map": true, "var": true, "loop": true, "again": true, "case": true, "if": true, "else": true, "try": true, "expect": true, "assert": true,
	"use": true, "module": true, "provides": true, "pub": true, "export": true, "axiom": true, "true": true, "false": true, "record": true, "where": true, "ensure": true, "host": true, "with": true,
	"inout": true, "pure": true, "repr": true, "size": true, "ctx": true, "ptr": true, "in": true, "start": true, "send": true, "receive": true, "none": true, "some": true, "target": true}

// binder is a parameter's name here.
func binder(n string) string {
	if words[n] || core.LanguageSignature[n] {
		return n + "_"
	}
	return n
}

// charOf says a pointee is a character, of one byte or of two.
func (m *Model) charOf(t *Type) (narrow, wide bool) {
	for t.K == KName {
		if t.Name == "BYTE" || t.Name == "UCHAR" || t.Name == "BOOLEAN" {
			return false, false
		}
		if t.Name == "WCHAR" || t.Name == "wchar_t" || t.Name == "OLECHAR" {
			return false, true
		}
		if t = m.R.Types[t.Name]; t == nil {
			return false, false
		}
	}
	return t.K == KBase && t.Name == "char", t.K == KBase && t.Name == "wchar_t"
}

// recSet is a record's set.
type recSet struct {
	why  string // it has none
	mode string // "", "in" where it holds strings, "out" where it holds addresses
	size Size
}

type leaf struct {
	text, repr string
	z          Size
	at         [2]int
	held       string // of an integer that holds bit fields, which bits are whose
}

// pointers says what kinds of pointer a record holds, inside its records too.
func (m *Model) pointers(tag string, deep int) (strs, addrs bool) {
	c := m.R.Recs[tag]
	if c == nil || deep > 8 {
		return false, false
	}
	if c.Union {
		f := m.choose(c)
		if f == nil {
			return false, false
		}
		c = &Rec{Fields: []Param{*f}}
	}
	for _, f := range c.Fields {
		if m.address(tag, f.Name) {
			addrs = true
			continue
		}
		k := m.classOf(f.Type)
		switch k.K {
		case cPtr, cCOM:
			if reserved(f.Name) || m.none(tag, f.Name) {
				continue
			}
			if m.isString(k, f.SAL) {
				strs = true
			} else {
				addrs = true
			}
		case cFunc:
			addrs = addrs || !m.none(tag, f.Name)
		case cRec:
			a, b := m.pointers(k.Tag, deep+1)
			strs, addrs = strs || a, addrs || b
		}
	}
	return
}

// none says a person says that nothing lies where a field, an address, says: the layout writes NULL, and the record holds no address.
func (m *Model) none(tag, field string) bool {
	k := m.classOf(&Type{K: KTag, Name: tag})
	return slices.Contains(m.claimsOf(k.Mod+"."+k.Name, "zero"), field)
}

// address says a person says that a field, an integer, holds an address.
func (m *Model) address(tag, field string) bool {
	k := m.classOf(&Type{K: KTag, Name: tag})
	as := m.claimsOf(k.Mod+"."+k.Name, "address")
	return slices.Contains(as, field)
}

// cellOf is how many bytes a value has that may be given as them: an integer's, or a record's whose layout both windows share. 0 for another.
func (m *Model) cellOf(p class) int {
	switch p.K {
	case cInt:
		if p.Size.S == p.Size.S86 && !m.differs[p.Name] {
			return p.Size.S
		}
	case cRec:
		if len(m.claimsOf(p.Mod+"."+p.Name, "address")) > 0 {
			return 0
		}
		for _, says := range []string{"kept", "fixed", "head", "size"} {
			if _, ok := m.claim(p.Mod+"."+p.Name, says); ok {
				return 0
			}
		}
		if l := m.layout(p.Tag); m.R.Recs[p.Tag] != nil && !m.differs[p.Tag] && l.err == nil && l.size.S == l.size.S86 { // the layout alone: no set is made of what is given as bytes
			return l.size.S
		}
	}
	return 0
}

// oneType says every field of a record is of one C type, the same integer's or the same float's, and is one a program gives: no size of the record's own, which its layout writes.
func (m *Model) oneType(p class) bool {
	var one *class
	var all func(c class) bool
	all = func(c class) bool {
		rc := m.R.Recs[c.Tag]
		if rc == nil || rc.Union || len(rc.Fields) == 0 {
			return false
		}
		var sd Dir
		sd.Read(rc.SAL)
		if _, sized := m.claim(c.Mod+"."+c.Name, "size"); sized || identifier(sd.StructSize) || len(m.claimsOf(c.Mod+"."+c.Name, "zero")) > 0 {
			return false
		}
		for i, f := range rc.Fields {
			switch k := m.classOf(f.Type); k.K {
			case cInt, cFloat:
				if i == 0 && sizeNamed[f.Name] || f.Name == "" || m.address(c.Tag, f.Name) || one != nil && (k.K != one.K || k.Size != one.Size || k.Signed != one.Signed) {
					return false
				}
				one = &k
			case cRec:
				if f.Name == "" || !all(k) {
					return false
				}
			default:
				return false
			}
		}
		return true
	}
	return all(p)
}

// mayPoint says a record holds an address in a member of a union, or, of all, in any field: `pointers` reads the one member a set is made of, and the host reads the one its tag names.
func (m *Model) mayPoint(tag string, deep int, all bool) bool {
	c := m.R.Recs[tag]
	if c == nil || deep > 8 {
		return false
	}
	for _, f := range c.Fields {
		k := m.classOf(f.Type)
		for k.K == cArray && k.To != nil {
			k = m.classOf(k.To)
		}
		if all && m.address(tag, f.Name) {
			return true
		}
		switch k.K {
		case cPtr, cCOM, cFunc, cHandle:
			if (c.Union || all) && !(k.K == cHandle && !all) {
				return true
			}
		case cRec:
			if m.mayPoint(k.Tag, deep+1, all || c.Union) {
				return true
			}
		}
	}
	return false
}

func reserved(name string) bool { return strings.Contains(strings.ToLower(name), "reserved") }

func (m *Model) isString(k class, sal []Ann) bool {
	if k.K != cPtr {
		return false
	}
	narrow, _ := m.charOf(k.To)
	var d Dir
	d.Read(k.SAL)
	d.Read(sal)
	return narrow && d.Z && !d.ZZ && !d.Counted
}

// use marks a record, and what it holds, as one a program makes.
func (m *Model) use(tag string) {
	if m.inUse[tag] {
		return
	}
	m.inUse[tag] = true
	if c := m.R.Recs[tag]; c != nil {
		for _, f := range c.Fields {
			if k := m.classOf(f.Type); k.K == cRec {
				m.use(k.Tag)
			}
		}
	}
}

// record declares a record's set.
func (m *Model) record(c class) *recSet {
	key := c.Mod + "." + c.Name
	if r, ok := m.recs[key]; ok {
		return r
	}
	r := &recSet{why: "it holds itself"}
	m.recs[key] = r
	if h := m.Hand[c.Mod]; h != nil && h.Sets[c.Name] != "" {
		r.why = ""
		z, err := m.SizeOf(&Type{K: KTag, Name: c.Tag})
		if err == nil {
			r.size = z
		}
		return r
	}
	why := catch(func() { m.declareRecord(c, r) })
	r.why = why
	return r
}

func (m *Model) declareRecord(c class, r *recSet) {
	rc := m.R.Recs[c.Tag]
	if c.Mod == "" || rc == nil {
		out("no header read defines it")
	}
	if c.Mod == "c" || !identifier(c.Mod) {
		out("it is of a header that is no module")
	}
	if m.differs[c.Tag] {
		out("it differs between x86_64 and i686")
	}
	l := m.layout(c.Tag)
	if l.err != nil {
		out("%v", l.err)
	}
	r.size = l.size
	strs, addrs := m.pointers(c.Tag, 0)
	switch {
	case addrs || strs && !m.inUse[c.Tag]:
		r.mode = "out"
	case strs:
		r.mode = "in"
	}
	seen := map[string]bool{}
	key := c.Mod + "." + c.Name
	m.CPath[key] = map[string]string{}
	m.CName[key] = c.Tag
	if n := m.named[c.Tag]; n != "" {
		m.CName[key] = n
	}
	leaves := m.leaves(c, rc, l, [2]int{0, 0}, r.mode, seen, "")
	var sets []string
	for _, f := range leaves {
		if f.text != "" {
			sets = append(sets, f.text)
		}
	}
	if len(sets) == 0 {
		out("it has no field a program gives")
	}
	m.set(c.Mod, c.Name, m.layoutText(c, leaves, l))
}

// layoutText is a record's set and its layout, of the fields it lies in.
func (m *Model) layoutText(c class, leaves []leaf, l *rlayout) string {
	var sets, repr []string
	for _, f := range leaves {
		if f.text != "" {
			sets = append(sets, f.text)
		}
		repr = append(repr, f.repr)
	}
	pack := ""
	at := func(p int, x86 bool) ([]int, int, int) {
		var os []int
		n, al := 0, 1
		for _, f := range leaves {
			s, a := f.z.S, f.z.A
			if x86 {
				s, a = f.z.S86, f.z.A86
			}
			if p != 0 {
				a = min(a, p)
			}
			n = alignUp(n, a)
			os = append(os, n)
			n += s
			al = max(al, a)
		}
		return os, alignUp(n, al), al
	}
	fits := func(p int, x86 bool) bool {
		os, n, al := at(p, x86)
		i, want, a := 0, l.size.S, l.size.A
		if x86 {
			i, want, a = 1, l.size.S86, l.size.A86
		}
		for k, f := range leaves {
			if os[k] != f.at[i] {
				return false
			}
		}
		return n == want && al == a
	}
	p := m.packs[c.Tag]
	switch {
	case fits(0, false) && fits(0, true):
	case p[0] == p[1] && fits(p[0], false) && fits(p[1], true):
		pack = fmt.Sprintf(" pack(%d)", p[0])
	case fits(0, false) && fits(p[1], true):
		pack = fmt.Sprintf(" pack(ILP32 : %d)", p[1])
	default:
		out("its layout is one `repr` cannot say")
	}
	held := ""
	for _, f := range leaves {
		if n, _, _ := strings.Cut(f.repr, " "); f.held != "" {
			held += "    // " + c.Name + "." + n + ", by its bits: " + f.held + "\n"
		}
	}
	return held + "    pub set " + c.Name + " = record { " + strings.Join(sets, ", ") + " }\n    repr " + c.Name + " c(" + strings.Join(repr, ", ") + ")" + pack + "\n"
}

func plusAt(a, b [2]int) [2]int { return [2]int{a[0] + b[0], a[1] + b[1]} }

func (m *Model) leaves(c class, rc *Rec, l *rlayout, base [2]int, mode string, seen map[string]bool, path string) []leaf {
	var fs []leaf
	paths := m.CPath[c.Mod+"."+c.Name]
	sizeField := ""
	if a, ok := m.claim(c.Mod+"."+c.Name, "size"); ok {
		sizeField = a
	}
	var sd Dir
	sd.Read(rc.SAL)
	if identifier(sd.StructSize) {
		sizeField = sd.StructSize
	}
	for i, f := range rc.Fields {
		at := plusAt(base, l.at[i])
		z, err := m.SizeOf(f.Type)
		if err != nil {
			out("%v", err)
		}
		k := m.classOf(f.Type)
		name := binder(f.Name)
		if f.Name == "" {
			inner := m.R.Recs[k.Tag]
			if k.K != cRec || inner == nil {
				out("it has a field with no name")
			}
			if inner.Union {
				fs = append(fs, m.union(c, inner, z, at, mode, seen, "", path)...)
			} else {
				fs = append(fs, m.leaves(c, inner, m.layout(k.Tag), at, mode, seen, path)...)
			}
			continue
		}
		if seen[name] {
			out("two of its fields are %s", name)
		}
		seen[name] = true
		paths[name] = path + f.Name
		add := func(set string) {
			fs = append(fs, leaf{name + " ∈ " + set, name, z, at, f.Held})
		}
		given := func(set, v string) {
			fs = append(fs, leaf{"", name + " ∈ " + set + " = " + v, z, at, ""})
		}
		switch k.K {
		case cInt:
			set := m.intSet(c.Mod, k)
			if f.Name == sizeField || i == 0 && sizeNamed[f.Name] && z.S == 4 {
				given(set, "size")
				continue
			}
			if slices.Contains(m.claimsOf(c.Mod+"."+c.Name, "zero"), f.Name) { // how many bytes follow the record, or where they lie, and none does
				given(set, "0")
				continue
			}
			if mode == giveMode {
				if m.address(c.Tag, f.Name) {
					out("it holds an address")
				}
				if t := m.countOf(c, rc, f); t != "" {
					given(set, "len("+binder(t)+")")
					continue
				}
			}
			add(set)
		case cHandle:
			add("Option(" + m.ref(c.Mod, k.Mod, k.Name) + ")")
		case cRec:
			u := m.R.Recs[k.Tag]
			if h := m.Hand[k.Mod]; u != nil && u.Union && (h == nil || h.Sets[k.Name] == "") {
				fs = append(fs, m.union(c, u, z, at, mode, seen, name, path+f.Name+".")...)
				continue
			}
			if m.named[k.Tag] == "" && u != nil && k.Mod == c.Mod && strings.HasPrefix(k.Tag, "struct ") && k.Tag[7] <= '9' {
				out("its field %s is a struct of no name", f.Name)
			}
			r := m.record(k)
			if mode == giveMode && r.why == "" && r.mode == "out" {
				n := m.given(k)
				if n == "" {
					out("its field %s holds an address", f.Name)
				}
				add(m.ref(c.Mod, k.Mod, n))
				continue
			}
			if r.why != "" && u != nil { // a struct that is one table, an IPv6 address: the table
				var ls []leaf
				if l := m.layout(k.Tag); l.err == nil && !m.differs[k.Tag] && catch(func() { ls = m.leaves(c, u, l, at, mode, map[string]bool{}, path+f.Name+".") }) == "" && len(ls) == 1 && strings.HasSuffix(ls[0].text, " ∈ Array(0..255)") {
					ls[0].text = name + " ∈ Array(0..255)"
					ls[0].repr = name + ls[0].repr[strings.Index(ls[0].repr, "["):]
					paths[name] = path + f.Name
					fs = append(fs, ls[0])
					continue
				}
			}
			if r.why != "" {
				out("its field %s is a %s: %s", f.Name, k.Name, r.why)
			}
			if r.mode != "" && r.mode != mode && mode != giveMode {
				out("its field %s holds strings, and it holds addresses", f.Name)
			}
			add(m.ref(c.Mod, k.Mod, k.Name))
		case cArray:
			e := m.classOf(k.To)
			n, err := m.eval(f.Type.arrayLen(m.R))
			if err != nil {
				out("its field %s has %v elements", f.Name, err)
			}
			if i == len(rc.Fields)-1 && n <= 1 {
				out("its last field, %s, is as long as the rest of it", f.Name)
			}
			cell := m.cellOf(e)
			if e.K == cRec && m.mayPoint(e.Tag, 0, true) {
				cell = 0
			}
			if e.K == cFloat { // C's floats, side by side in the record (inlinearray-2027-01-01)
				fs = append(fs, leaf{name + " ∈ Array(" + m.ref(c.Mod, e.Mod, e.Name) + ")", fmt.Sprintf("%s[%d]", name, n), z, at, ""})
				continue
			}
			if cell == 0 {
				out("its field %s is an array of %s, which a record here does not hold", f.Name, or(e.Name, "arrays"))
			}
			fs = append(fs, leaf{name + " ∈ Array(0..255)", fmt.Sprintf("%s[%d]", name, n*cell), Size{z.S, 1, z.S86, 1}, at, ""}) // what is no byte, as its bytes
		case cPtr, cCOM, cFunc:
			switch {
			case reserved(f.Name) || slices.Contains(m.claimsOf(c.Mod+"."+c.Name, "zero"), f.Name):
				given("ptr", "0")
			case (mode == "in" || mode == giveMode) && m.isString(k, f.SAL):
				add("Option(String)")
			case mode == giveMode && k.K == cPtr && m.tableOf(c, rc, f) != "":
				add("Array(0..255)")
			case mode == giveMode:
				out("it holds an address")
			default:
				add(m.ref(c.Mod, "basetsd", "ULONG_PTR"))
			}
		case cFloat:
			add(m.ref(c.Mod, k.Mod, k.Name))
		default:
			out("its field %s is %s", f.Name, or(k.Why, "of a type not read"))
		}
	}
	return fs
}

func (t *Type) arrayLen(r *Reader) string {
	for t.K == KName {
		t = r.Types[t.Name]
	}
	return t.Len
}

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// sizeNamed are the first fields that are a record's own size by their name.
var sizeNamed = map[string]bool{"cbSize": true, "cbStruct": true, "cbStructSize": true, "dwStructSize": true, "StructSize": true, "lStructSize": true, "dwSizeOfStruct": true, "SizeOfStruct": true}

// union reads a union as its first member that is an integer, or records of what a record holds, of the union's own size.
func (m *Model) union(c class, u *Rec, z Size, at [2]int, mode string, seen map[string]bool, name, path string) []leaf {
	l := m.layout(u.Tag)
	if l.err != nil {
		out("%v", l.err)
	}
	f := m.choose(u)
	if f == nil && l.size.S == l.size.S86 && !m.mayPoint(u.Tag, 0, true) && !m.differs[u.Tag] { // as its bytes, where no member may be an address
		n := or(name, "u")
		if seen[n] && name == "" {
			out("two of its fields are %s", n)
		}
		seen[n] = true
		m.CPath[c.Mod+"."+c.Name][n] = strings.TrimSuffix(path, ".")
		return []leaf{{n + " ∈ Array(0..255)", fmt.Sprintf("%s[%d]", n, l.size.S), Size{l.size.S, 1, l.size.S86, 1}, at, ""}}
	}
	if f == nil {
		out("it holds a union no one member of which says it whole")
	}
	k := m.classOf(f.Type)
	if k.K == cRec {
		if f.Name != "" {
			path += f.Name + "."
		}
		return m.leaves(c, m.R.Recs[k.Tag], m.layout(k.Tag), at, mode, seen, path)
	}
	if own, err := m.SizeOf(f.Type); err == nil {
		z = own // the member's alignment, which the union's may be packed below
	}
	n := or(name, binder(f.Name))
	if k.K == cArray {
		if seen[n] && name == "" {
			out("two of its fields are %s", n)
		}
		seen[n] = true
		m.CPath[c.Mod+"."+c.Name][n] = path + f.Name
		return []leaf{{n + " ∈ Array(0..255)", fmt.Sprintf("%s[%d]", n, z.S), Size{z.S, 1, z.S86, 1}, at, ""}}
	}
	if seen[n] && name == "" {
		out("two of its fields are %s", n)
	}
	seen[n] = true
	m.CPath[c.Mod+"."+c.Name][n] = path + f.Name
	return []leaf{{n + " ∈ " + m.intSet(c.Mod, k), n, z, at, f.Held}}
}

// choose is the member a union is read as: of its size and alignment before one of its size alone, an integer before a record. D2D_MATRIX_3X2_F says its six floats three ways, by two sets of names and as a table: its first names.
func (m *Model) choose(u *Rec) *Param {
	l := m.layout(u.Tag)
	if l.err != nil {
		return nil
	}
	for pass := 0; pass < 4; pass++ {
		for i, f := range u.Fields {
			z, err := m.SizeOf(f.Type)
			if err != nil || z.S != l.size.S || z.S86 != l.size.S86 || pass < 2 && z != l.size {
				continue
			}
			k := m.classOf(f.Type)
			if pass%2 == 0 && k.K == cInt || pass%2 == 1 && k.K == cRec && m.R.Recs[k.Tag] != nil && !m.R.Recs[k.Tag].Union && m.plainInside(k.Tag) {
				return &u.Fields[i]
			}
		}
	}
	for i, f := range u.Fields { // or the bytes it is, IN6_ADDR's
		if k := m.classOf(f.Type); k.K == cArray {
			if e := m.classOf(k.To); e.K == cInt && e.Size.S == 1 {
				if z, err := m.SizeOf(f.Type); err == nil && z.S == l.size.S && z.S86 == l.size.S86 && z.S > 1 {
					return &u.Fields[i]
				}
			}
		}
	}
	return nil
}

// plainInside says every field of a record is one a record here holds.
func (m *Model) plainInside(tag string) bool {
	for _, f := range m.R.Recs[tag].Fields {
		switch k := m.classOf(f.Type); k.K {
		case cInt, cFloat, cHandle, cRec:
		default:
			return false
		}
	}
	return true
}

// ReadHand reads what a person wrote in targets/win32 and in the family's other folders.
func ReadHand(targets string) (map[string]*Hand, error) {
	hand := map[string]*Hand{}
	at := func(mod string) *Hand {
		if hand[mod] == nil {
			hand[mod] = &Hand{map[string]string{}, map[string]bool{}, map[string]bool{}}
		}
		return hand[mod]
	}
	for _, pat := range []string{"win32/*.oro", "windows/model.oro"} {
		fs, _ := filepath.Glob(filepath.Join(targets, filepath.FromSlash(pat)))
		sort.Strings(fs)
		for _, f := range fs {
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			text, _, _ := strings.Cut(string(b), Mark)
			mod := ""
			for _, l := range strings.Split(text, "\n") {
				if m := reModule.FindStringSubmatch(l); m != nil {
					mod = m[1]
				}
				if mod == "" || strings.HasPrefix(strings.TrimSpace(l), "//") {
					continue
				}
				if m := reSet.FindStringSubmatch(l); m != nil {
					at(mod).Sets[m[1]] = m[2]
				}
				if m := reFn.FindStringSubmatch(l); m != nil {
					at(mod).Fns[m[1]] = true
				}
				if m := reCall.FindStringSubmatch(l); m != nil {
					at(mod).Syms[m[1]] = true
				}
			}
		}
	}
	return hand, nil
}

var (
	reModule = regexp.MustCompile(`^module windows/([\w/]+) \{`)
	reSet    = regexp.MustCompile(`^\s+(?:pub )?set (\w+) = (.*)$`)
	reFn     = regexp.MustCompile(`^\s+(?:pub )?(?:fn )?(\w+)(?:\(| = )`)
	reCall   = regexp.MustCompile(`\bcall (\w+)`)
)

// ReadClaims reads a folder's prose.tsv and what is beside it, prose_*.tsv.
func ReadClaims(dir string) ([]Claim, error) {
	fs, err := filepath.Glob(filepath.Join(dir, "prose*.tsv"))
	if err != nil || len(fs) == 0 {
		return nil, fmt.Errorf("%s has no prose.tsv: %v", dir, err)
	}
	var all []Claim
	for _, f := range fs {
		cs, err := readClaims(f)
		if err != nil {
			return nil, err
		}
		all = append(all, cs...)
	}
	ls, err := ReadLends(filepath.Join(dir, "lends.tsv"))
	for _, l := range ls {
		if l.Verdict == "lends" {
			all = append(all, Claim{l.Name, "lends", strings.Join(l.Params, ","), l.Why})
		}
	}
	return all, err
}

// Lend is a row of lends.tsv: what a function does, once it has answered, with a table or a text it was given.
type Lend struct {
	Name    string // module.Function, as the header names it
	Params  []string
	Verdict string // lends, keeps, `keeps until G`, silent, before
	Why     string // the rule's letter, or `page: ` and what it says
	Where   string // the page read, or -
}

// ReadLends reads lends.tsv.
func ReadLends(path string) ([]Lend, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ls []Lend
	for i, l := range strings.Split(string(b), "\n") {
		if l == "" || l[0] == '#' {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 5 || slices.Contains(f, "") {
			return nil, fmt.Errorf("%s:%d: a row is a function, its parameters, a verdict, why, and where: %q", path, i+1, l)
		}
		ls = append(ls, Lend{f[0], strings.Split(f[1], ","), f[2], f[3], f[4]})
	}
	return ls, nil
}

func readClaims(path string) ([]Claim, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cs []Claim
	for i, l := range strings.Split(string(b), "\n") {
		if l == "" || l[0] == '#' {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 4 {
			return nil, fmt.Errorf("%s:%d: a claim is a name, what is said, of what, and why: %q", path, i+1, l)
		}
		cs = append(cs, Claim{f[0], f[1], f[2], f[3]})
	}
	return cs, nil
}
