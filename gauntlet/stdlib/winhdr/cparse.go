package winhdr

import (
	"fmt"
	"regexp"
	"strings"
)

// C'S DECLARATIONS, AS THE SDK WRITES THEM: typedefs, structs, unions, enums and prototypes, each with its SAL. The preprocessor is clang's (sdk.go), so what comes here has every macro done but SAL's, whose
// names are left standing where the header wrote them. What a declaration is not read as is skipped to its end and counted (Bad), so a reader that goes blind is seen.

// Tok is a token and where it stands.
type Tok struct {
	S    string
	File int // of Reader.Files
	Pack int // the packing in force, 0 for none
}

// Ann is an annotation of SAL's, `_In_reads_(n)`, its arguments as they are written.
type Ann struct {
	Name, Args string
	Has        bool // it has parentheses
}

// TypeKind says which of C's formers a type is made by.
type TypeKind int

const (
	KBase  TypeKind = iota // `unsigned long`, `void`
	KName                  // a typedef's name
	KTag                   // `struct T`
	KPtr                   // a pointer to To
	KArray                 // Len of To
	KFunc                  // a function
)

// Type is a C type. A tag's definition is the reader's, by its name.
type Type struct {
	K     TypeKind
	Name  string // a base type, a typedef, `struct T`, `union T`, `enum T`
	To    *Type
	Len   string // an array's, as it is written
	Const bool
	Fn    *Fn
}

// Param is a parameter, a field or a result: its annotations, its type, its name.
type Param struct {
	SAL  []Ann
	Type *Type
	Name string
	Bits string // a bit field's width
	Held string // of a whole of bit fields, which bits are whose
}

// Fn is a function's type.
type Fn struct {
	Params   []Param
	Result   Param
	Variadic bool
	Conv     string // stdcall, cdecl, or what else its header names
	NoReturn bool
}

// Rec is a struct or a union.
type Rec struct {
	Tag    string // `struct _RECT`
	Union  bool
	Fields []Param
	Pack   int
	Align  bool // `__declspec(align(n))`
	SAL    []Ann
}

// Enum is an enumeration's names.
type Enum struct {
	Tag     string
	Members []string
	Base    string // the type it is stored as, where it says
}

// Decl is one declaration at the margin: its text, and what it says.
type Decl struct {
	File  int
	Pack  int
	Text  string
	Names []Param // each declarator; for a typedef the names it gives
	What  string  // "typedef", "fn", "var", "tag"
	Tags  []string
	Fn    *Fn // a prototype's
	Body  bool
}

// Reader is what was read.
type Reader struct {
	Files []string
	Decls []*Decl
	Types map[string]*Type // a typedef's name to its type
	TypeD map[string]*Decl
	Recs  map[string]*Rec
	Enums map[string]*Enum
	TagD  map[string]*Decl
	Fns   []*Decl
	FnD   map[string]*Decl
	Bad   []string

	toks []Tok
	i    int
	anon int
	d    *Decl
}

// NewReader is one that has read nothing.
func NewReader() *Reader {
	return &Reader{Types: map[string]*Type{}, TypeD: map[string]*Decl{}, Recs: map[string]*Rec{}, Enums: map[string]*Enum{}, TagD: map[string]*Decl{}, FnD: map[string]*Decl{}}
}

// Lex appends a line's tokens.
func Lex(out []Tok, s string, file, pack int) []Tok {
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v' || c == '\n':
			i++
			continue
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '$' || c >= 128:
			j := i
			for j < len(s) && (s[j] == '_' || s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9' || s[j] == '$' || s[j] >= 128) {
				j++
			}
			out = append(out, Tok{s[i:j], file, pack})
			i = j
		case c >= '0' && c <= '9':
			j := i
			for j < len(s) && (s[j] == '_' || s[j] == '.' || s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9') {
				j++
			}
			out = append(out, Tok{s[i:j], file, pack})
			i = j
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(s) && s[j] != c {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			j = min(j+1, len(s))
			out = append(out, Tok{s[i:j], file, pack})
			i = j
		default:
			n := 1
			for _, op := range []string{"...", "<<", ">>", "->", "==", "!=", "<=", ">=", "&&", "||", "++", "--", "##"} {
				if strings.HasPrefix(s[i:], op) {
					n = len(op)
					break
				}
			}
			out = append(out, Tok{s[i : i+n], file, pack})
			i += n
		}
	}
	return out
}

func (r *Reader) tok() string {
	if r.i < len(r.toks) {
		return r.toks[r.i].S
	}
	return ""
}

func (r *Reader) at(k int) string {
	if r.i+k < len(r.toks) {
		return r.toks[r.i+k].S
	}
	return ""
}

func (r *Reader) take(s string) bool {
	if r.tok() == s {
		r.i++
		return true
	}
	return false
}

type badC struct{ why string }

func (r *Reader) fail(f string, a ...any) { panic(badC{fmt.Sprintf(f, a...)}) }

func (r *Reader) want(s string) {
	if !r.take(s) {
		r.fail("%q where %q is wanted", r.tok(), s)
	}
}

// balanced takes a bracketed group, and is its text without its brackets.
func (r *Reader) balanced() string {
	open := r.tok()
	shut := map[string]string{"(": ")", "[": "]", "{": "}"}[open]
	start := r.i + 1
	depth := 0
	for r.i < len(r.toks) {
		switch r.toks[r.i].S {
		case open:
			depth++
		case shut:
			depth--
			if depth == 0 {
				r.i++
				return Text(r.toks[start : r.i-1])
			}
		}
		r.i++
	}
	r.fail("a %q with no end", open)
	return ""
}

// Text writes tokens as a person would, on one line.
func Text(ts []Tok) string {
	var b strings.Builder
	for i, t := range ts {
		if i > 0 && spaced(ts[i-1].S, t.S) {
			b.WriteByte(' ')
		}
		b.WriteString(t.S)
	}
	return b.String()
}

func isWord(s string) bool {
	c := s[0]
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '"' || c == '\'' || c == '$' || c >= 128
}

func spaced(a, b string) bool {
	switch {
	case b == "," || b == ";" || b == ")" || b == "]" || b == "[" || a == "(" || a == "[" || a == "." || b == "." || a == "->" || b == "->" || a == "!" || a == "~":
		return false
	case b == "(":
		return !isWord(a) && a != ")" && a != "("
	case a == "*":
		return false
	case b == "*":
		return a != "*" && a != "("
	}
	return true
}

var reAnn = regexp.MustCompile(`^_[A-Z][A-Za-z0-9]*(_[A-Za-z0-9]+)*_$`)

// ckeywords begin with two underscores and are C's as Microsoft has it, not SAL's.
var ckeywords = map[string]bool{"__int8": true, "__int16": true, "__int32": true, "__int64": true, "__int128": true, "__stdcall": true, "__cdecl": true, "__fastcall": true, "__vectorcall": true,
	"__thiscall": true, "__clrcall": true, "__declspec": true, "__attribute__": true, "__pragma": true, "__inline": true, "__forceinline": true, "__inline__": true, "__ptr64": true, "__ptr32": true,
	"__restrict": true, "__unaligned": true, "__w64": true, "__extension__": true, "__asm": true, "__asm__": true, "__volatile__": true, "__const": true, "__signed": true, "__signed__": true,
	"__alignof": true, "__int3264": true, "__sptr": true, "__uptr": true, "__va_list_tag": true, "__builtin_va_list": true, "__leave": true, "__try": true, "__except": true, "__finally": true}

func (r *Reader) isAnn(s string) bool {
	if _, ok := r.Types[s]; ok {
		return false
	}
	if reAnn.MatchString(s) {
		return true
	}
	switch s {
	case "IN", "OUT", "OPTIONAL", "RESERVED", "CRITICAL", "_SA_annotes0", "_SA_annotes1", "_SA_annotes2", "_SA_annotes3":
		return true
	}
	return strings.HasPrefix(s, "__") && len(s) > 3 && s[2] >= 'a' && s[2] <= 'z' && !ckeywords[s]
}

func (r *Reader) annotation() Ann {
	a := Ann{Name: r.tok()}
	r.i++
	if r.tok() == "(" {
		a.Has, a.Args = true, r.balanced()
	}
	return a
}

var baseWords = map[string]bool{"void": true, "char": true, "short": true, "int": true, "long": true, "float": true, "double": true, "signed": true, "unsigned": true, "_Bool": true, "__int8": true,
	"__int16": true, "__int32": true, "__int64": true, "__int128": true, "__int3264": true, "__w64": true, "wchar_t": false}

type specs struct {
	sal                       []Ann
	typedef, noret, body, inl bool
	conv                      string
	typ                       *Type
	align                     bool
	seen                      bool
}

func convOf(s string) string {
	switch s {
	case "__stdcall", "_stdcall":
		return "stdcall"
	case "__cdecl", "_cdecl":
		return "cdecl"
	case "__fastcall", "__vectorcall", "__thiscall", "__clrcall":
		return s[2:]
	}
	return ""
}

func (r *Reader) specs() specs {
	var s specs
	var words []string
	isConst := false
	for {
		t := r.tok()
		switch {
		case t == "":
			r.fail("the end of the text in a declaration")
		case t == "typedef":
			s.typedef = true
			r.i++
		case t == "extern":
			r.i++
			if strings.HasPrefix(r.tok(), "\"") {
				r.i++
			}
		case t == "static" || t == "inline" || t == "__inline" || t == "__inline__" || t == "__forceinline" || t == "_inline":
			s.inl = true
			r.i++
		case t == "register" || t == "volatile" || t == "__unaligned" || t == "__ptr64" || t == "__ptr32" || t == "__restrict" || t == "restrict" || t == "__extension__" || t == "__sptr" || t == "__uptr":
			r.i++
		case t == "const" || t == "__const":
			isConst = true
			r.i++
		case t == "__declspec" || t == "_declspec" || t == "__attribute__" || t == "__pragma" || t == "_Pragma" || t == "_Alignas" || t == "DECLSPEC_ALIGN":
			r.i++
			g := r.balanced()
			s.noret = s.noret || strings.Contains(g, "noreturn")
			s.align = s.align || strings.Contains(g, "align(")
		case t == "_Noreturn":
			s.noret = true
			r.i++
		case convOf(t) != "":
			s.conv = convOf(t)
			r.i++
		case r.isAnn(t) && !r.named():
			s.sal = append(s.sal, r.annotation())
		case t == "[" && s.typ == nil && len(words) == 0: // an attribute of MIDL's, `[in]`
			r.balanced()
		case t == "struct" || t == "union" || t == "enum" || t == "interface":
			if s.typ != nil || len(words) > 0 {
				r.fail("two types")
			}
			s.typ = r.tagged(&s)
		case baseWords[t]:
			if s.typ != nil {
				goto done
			}
			words = append(words, t)
			r.i++
		case isWord(t) && t[0] > '9' && t[0] != '"' && t[0] != '\'':
			if s.typ != nil || len(words) > 0 {
				goto done
			}
			// a name before a parenthesis is what is declared, its type left out
			if r.at(1) == "(" && r.Types[t] == nil {
				goto done
			}
			s.typ = &Type{K: KName, Name: t}
			r.i++
		default:
			goto done
		}
	}
done:
	if len(words) > 0 {
		s.typ = &Type{K: KBase, Name: baseName(words)}
	}
	if s.typ == nil {
		s.typ = &Type{K: KBase, Name: "int"}
	} else {
		s.seen = true
	}
	if isConst {
		c := *s.typ
		c.Const = true
		s.typ = &c
	}
	return s
}

// baseName is a base type's name in one order: `long unsigned int` is `unsigned long`.
func baseName(ws []string) string {
	uns, sgn, long := false, false, 0
	core := ""
	for _, w := range ws {
		switch w {
		case "unsigned":
			uns = true
		case "signed":
			sgn = true
		case "long":
			long++
		case "__w64":
		case "int":
			if core == "" {
				core = "int"
			}
		default:
			core = w
		}
	}
	switch {
	case core == "double" && long > 0:
		return "long double"
	case long == 1:
		core = "long"
	case long >= 2:
		core = "__int64"
	case core == "":
		core = "int"
	case core == "__int32":
		core = "int"
	case core == "__int16":
		core = "short"
	case core == "__int8":
		core = "char"
		if !uns {
			sgn = true
		}
	}
	if core == "char" && sgn {
		return "signed char"
	}
	if uns {
		return "unsigned " + core
	}
	return core
}

// tagged reads `struct T`, `union { … }`, `enum T : unsigned { … }`.
func (r *Reader) tagged(s *specs) *Type {
	kind := r.tok()
	if kind == "interface" {
		kind = "struct"
	}
	r.i++
	for {
		if t := r.tok(); t == "__declspec" || t == "__attribute__" || t == "_declspec" {
			r.i++
			s.align = strings.Contains(r.balanced(), "align(") || s.align
		} else if t != "{" && t != ":" && r.isAnn(t) && (r.at(1) == "(" || r.at(1) != "" && isWord(r.at(1))) {
			s.sal = append(s.sal, r.annotation())
		} else {
			break
		}
	}
	tag := ""
	if t := r.tok(); t != "{" && t != ":" && isWord(t) {
		tag = t
		r.i++
	}
	named := tag != ""
	if !named {
		r.anon++
		tag = fmt.Sprintf("%d", r.anon)
	}
	name := kind + " " + tag
	base := ""
	if kind == "enum" && r.take(":") {
		var ws []string
		for r.tok() != "{" && r.tok() != ";" && r.tok() != "" {
			ws = append(ws, r.tok())
			r.i++
		}
		base = strings.Join(ws, " ")
	}
	if r.tok() == "{" {
		if r.d != nil {
			r.d.Tags = append(r.d.Tags, name)
		}
		if kind == "enum" {
			r.enum(name, base)
		} else {
			r.rec(name, kind == "union", s)
		}
	} else if !named {
		r.fail("a %s of no name", kind)
	}
	return &Type{K: KTag, Name: name}
}

func (r *Reader) enum(name, base string) {
	e := &Enum{Tag: name, Base: base}
	r.want("{")
	for !r.take("}") {
		for r.isAnn(r.tok()) && r.at(1) != "," && r.at(1) != "=" && r.at(1) != "}" {
			r.annotation()
		}
		if r.tok() == "" {
			r.fail("an enum with no end")
		}
		e.Members = append(e.Members, r.tok())
		r.i++
		depth := 0
		for r.tok() != "" && (depth > 0 || r.tok() != "," && r.tok() != "}") {
			switch r.tok() {
			case "(", "{":
				depth++
			case ")", "}":
				depth--
			}
			r.i++
		}
		r.take(",")
	}
	if r.Enums[name] == nil {
		r.Enums[name], r.TagD[name] = e, r.d
	}
}

func (r *Reader) rec(name string, union bool, s *specs) {
	c := &Rec{Tag: name, Union: union, Pack: r.toks[r.i].Pack, SAL: s.sal}
	r.want("{")
	for !r.take("}") {
		if r.take(";") {
			continue
		}
		if r.isAnn(r.tok()) && r.at(1) == "}" { // `PCSTR SecurityDescriptor; OPTIONAL }`
			r.annotation()
			continue
		}
		fs := r.specs()
		c.Align = c.Align || fs.align
		if r.tok() == ";" { // an anonymous struct or union, or a field with no name
			r.i++
			c.Fields = append(c.Fields, Param{SAL: fs.sal, Type: fs.typ})
			continue
		}
		for {
			f := r.declarator(fs)
			if r.take(":") {
				start := r.i
				for r.tok() != "," && r.tok() != ";" && r.tok() != "" {
					r.i++
				}
				f.Bits = Text(r.toks[start:r.i])
			}
			for r.isAnn(r.tok()) {
				f.SAL = append(f.SAL, r.annotation())
			}
			c.Fields = append(c.Fields, f)
			if !r.take(",") {
				break
			}
		}
		r.want(";")
	}
	c.Align = c.Align || s.align
	if r.Recs[name] == nil {
		r.Recs[name], r.TagD[name] = c, r.d
	}
}

// declarator reads one, over what its specifiers gave.
func (r *Reader) declarator(s specs) Param {
	p := Param{SAL: append([]Ann(nil), s.sal...)}
	conv := s.conv
	p.Name, p.Type = r.declr(s.typ, &p.SAL, &conv, s.noret)
	return p
}

func (r *Reader) declr(t *Type, sal *[]Ann, conv *string, noret bool) (string, *Type) {
	for {
		switch w := r.tok(); {
		case w == "*" || w == "&" || w == "^":
			t = &Type{K: KPtr, To: t}
			r.i++
		case w == "const" || w == "__const":
			c := *t
			c.Const = true
			t = &c
			r.i++
		case w == "volatile" || w == "__ptr64" || w == "__ptr32" || w == "__restrict" || w == "restrict" || w == "__unaligned" || w == "far" || w == "near" || w == "__sptr" || w == "__uptr":
			r.i++
		case convOf(w) != "":
			*conv = convOf(w)
			r.i++
		case w == "__declspec" || w == "__attribute__" || w == "_declspec":
			r.i++
			r.balanced()
		case w != "" && r.isAnn(w) && !r.named():
			*sal = append(*sal, r.annotation())
		default:
			goto done
		}
	}
done:
	if r.tok() == "(" && r.nested() {
		open := r.i
		r.balanced()
		t = r.suffixes(t, conv, noret, sal)
		end := r.i
		r.i = open + 1
		inner := *conv
		n, t2 := r.declr(t, sal, &inner, false)
		if t2.K == KPtr && t2.To != nil && t2.To.K == KFunc && inner != "" {
			f := *t2.To
			g := *f.Fn
			g.Conv = inner
			f.Fn = &g
			t2 = &Type{K: KPtr, To: &f, Const: t2.Const}
		}
		r.i = end
		return n, t2
	}
	name := ""
	if w := r.tok(); w != "" && isWord(w) && w[0] > '9' && w[0] != '"' && w[0] != '\'' {
		name = w
		r.i++
	}
	return name, r.suffixes(t, conv, noret, sal)
}

// named says a word that could be an annotation is what is declared: `__local_stdio_printf_options(void) {`.
func (r *Reader) named() bool {
	if k := r.at(1); k == ";" || k == "," || k == "[" || k == "=" {
		return strings.HasPrefix(r.tok(), "__")
	} else if k != "(" {
		return false
	}
	depth := 0
	for k := 1; ; k++ {
		switch r.at(k) {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return r.at(k+1) == ";" || r.at(k+1) == "{"
			}
		case "":
			return false
		}
	}
}

// nested says a parenthesis opens a declarator and not a list of parameters.
func (r *Reader) nested() bool {
	for k := 1; ; k++ {
		w := r.at(k)
		switch {
		case w == "*" || w == "(" || w == "^":
			return true
		case convOf(w) != "" || w == "const":
			continue
		case w == "" || w == ")" || !isWord(w):
			return false
		case r.isAnn(w):
			if r.at(k+1) == "(" { // `(_In_reads_(n) …`: a parameter's
				return false
			}
			continue
		}
		_, typ := r.Types[w]
		return !typ && !baseWords[w] && w != "struct" && w != "union" && w != "enum" && w != "void" && r.at(k+1) == ")"
	}
}

func (r *Reader) suffixes(t *Type, conv *string, noret bool, sal *[]Ann) *Type {
	switch r.tok() {
	case "[":
		n := r.balanced()
		return &Type{K: KArray, Len: n, To: r.suffixes(t, conv, noret, sal)}
	case "(":
		f := r.params()
		f.Result = Param{SAL: *sal, Type: t}
		f.Conv, f.NoReturn = *conv, noret
		return &Type{K: KFunc, Fn: f}
	}
	return t
}

func (r *Reader) params() *Fn {
	f := &Fn{}
	r.want("(")
	for !r.take(")") {
		for r.isAnn(r.tok()) && r.at(1) == "..." { // `IN ... OPTIONAL`
			r.annotation()
		}
		if r.take("...") {
			f.Variadic = true
			for r.isAnn(r.tok()) {
				r.annotation()
			}
			continue
		}
		s := r.specs()
		p := r.declarator(s)
		for r.isAnn(r.tok()) {
			p.SAL = append(p.SAL, r.annotation())
		}
		if r.tok() == "=" { // a default of C++'s
			for r.tok() != "," && r.tok() != ")" && r.tok() != "" {
				r.i++
			}
		}
		f.Params = append(f.Params, p)
		if !r.take(",") && r.tok() != ")" {
			r.fail("%q in a list of parameters", r.tok())
		}
	}
	if len(f.Params) == 1 && f.Params[0].Name == "" && f.Params[0].Type.K != KPtr && r.isVoid(f.Params[0].Type) {
		f.Params = nil
	}
	return f
}

func (r *Reader) isVoid(t *Type) bool {
	for t != nil && t.K == KName {
		t = r.Types[t.Name]
	}
	return t != nil && t.K == KBase && t.Name == "void"
}

// Read takes the declarations of a text, preprocessed or a row's.
func (r *Reader) Read(toks []Tok) {
	r.toks, r.i = toks, 0
	for r.i < len(r.toks) {
		r.top()
	}
	r.toks = nil
}

func (r *Reader) top() {
	if r.take(";") || r.take("}") {
		return
	}
	start := r.i
	d := &Decl{File: r.toks[start].File, Pack: r.toks[start].Pack}
	defer func() {
		if e := recover(); e != nil {
			b, ok := e.(badC)
			if !ok {
				panic(e)
			}
			at := r.i
			// on to the end of it, from where it began
			r.i = start
			depth := 0
			for r.i < len(r.toks) {
				switch r.toks[r.i].S {
				case "{", "(", "[":
					depth++
				case "}", ")", "]":
					depth--
				}
				if s := r.toks[r.i].S; depth <= 0 && (s == ";" || s == "}" && r.i+1 < len(r.toks) && r.toks[r.i+1].S != ";") {
					r.i++
					break
				}
				r.i++
			}
			file := ""
			if d.File < len(r.Files) {
				file = r.Files[d.File]
			}
			r.Bad = append(r.Bad, fmt.Sprintf("%s: %s: … %s", file, b.why, Text(r.toks[max(start, at-6):min(at+6, len(r.toks))])))
		}
	}()
	r.d = d
	if r.tok() == "_Static_assert" || r.tok() == "static_assert" || r.tok() == "__pragma" || r.tok() == "_Pragma" {
		r.i++
		r.balanced()
		return
	}
	if r.tok() == "extern" && strings.HasPrefix(r.at(1), "\"") && r.at(2) == "{" {
		r.i += 3
		return
	}
	s := r.specs()
	switch {
	case s.typedef:
		d.What = "typedef"
	case r.tok() == ";":
		d.What = "tag"
	default:
		d.What = "var"
	}
	for r.tok() != ";" {
		p := r.declarator(s)
		for r.isAnn(r.tok()) || r.tok() == "__attribute__" || r.tok() == "__declspec" {
			if r.isAnn(r.tok()) {
				p.SAL = append(p.SAL, r.annotation())
			} else {
				r.i++
				r.balanced()
			}
		}
		d.Names = append(d.Names, p)
		if s.typedef {
			if p.Name == "" {
				r.fail("a typedef of no name")
			}
			if _, have := r.Types[p.Name]; !have {
				r.Types[p.Name], r.TypeD[p.Name] = p.Type, d
			}
		} else if p.Type.K == KFunc && p.Name != "" {
			d.What, d.Fn = "fn", p.Type.Fn
			d.Fn.Result.SAL = p.SAL
			d.Text = Text(r.toks[start:r.i])
			if r.tok() == "{" {
				r.balanced()
				d.Body = true
				r.Decls = append(r.Decls, d)
				return
			}
			if !s.inl && r.FnD[p.Name] == nil {
				r.FnD[p.Name] = d
				r.Fns = append(r.Fns, d)
			}
		}
		if r.tok() == "=" {
			depth := 0
			for r.tok() != "" && (depth > 0 || r.tok() != "," && r.tok() != ";") {
				switch r.tok() {
				case "(", "{":
					depth++
				case ")", "}":
					depth--
				}
				r.i++
			}
		}
		if !r.take(",") {
			break
		}
	}
	if d.Text == "" {
		d.Text = Text(r.toks[start:r.i])
	}
	r.want(";")
	r.Decls = append(r.Decls, d)
}
