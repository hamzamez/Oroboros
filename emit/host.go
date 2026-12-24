package emit

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Printed is what a program's printing fills beside its functions' text: what the file around them declares. It is the compile's, on its target (Target.Printed), so what one compile emits is a function of its program, whatever was
// compiled before it in the process or is compiled beside it. They were the process's, emptied by each driver before each program: a second program was given the first one's imports, which Go refuses (bufio-2026-10-01), a third its records
// (irtext-2026-10-04), and no two compiles could run at once (sideby-2026-12-23).
type Printed struct {
	Imports, JSImports, JavaImports map[string]bool
	JSGlobals                       map[string]bool   // the module's own variables an emitted function needs, each its declaration: a kept function's state
	JavaRecords                     map[string]string // the records generated for functions with several results, by name, so two of one shape share one
	// The module lines an LLVM program's templates named (a `declare`, a global, a helper's `define`), each written once; its string literals' globals, by content (ir/llvm, docs/spec/llvm.md §6); and the calls the program makes of
	// the target's `window` and `console` ones. The import libraries are the module's own declarations' DLLs, derived from its text (ImportDefs, ADR 0169).
	LLVMImports map[string]bool
	LLVMNames   map[string]string // each C function's name in the module, by its symbol and its DLL (CName)
	LLVMStrings map[string]string
	LLVMCalls   map[string]bool
	// The hosts' constants of ℤ (ADR 0157), each made once in its file, keyed by its decimal, and a read of it is its name: Go's package-level *big.Int, the Java class's static BigInteger, windows' numerals in read-only data (each key
	// its decimal and its base's bits, each value its global's name and its line).
	GoBigConsts, JavaBigConsts map[string]string
	LLVMNumerals               map[string][2]string
	// The tables of constants (consttables-research), each the program's one copy: a declaration line per table, keyed by its text. JavaScript's are JSGlobals' lines, LLVM's LLVMImports'.
	GoTableDecls, JavaTableDecls map[string]bool
	// GoUnit is the program's name in a Go package that may hold several programs' files (cmd/gen's -name, exported): a package-level declaration of the program is named by it as well as by its contents, so two programs of one package
	// declare two names (stepfive-2026-12-03). Empty where the program is its package (cmd/build's main).
	GoUnit string
}

// Printed is what the compile on tg has printed.
func (tg *Target) Printed() *Printed {
	if tg.printed == nil {
		tg.PrintAnew()
	}
	return tg.printed
}

// PrintAnew begins a program on a target that has printed another, as a test does that loads once.
func (tg *Target) PrintAnew() {
	tg.printed = &Printed{Imports: map[string]bool{}, JSImports: map[string]bool{}, JavaImports: map[string]bool{}, JSGlobals: map[string]bool{}, JavaRecords: map[string]string{},
		LLVMImports: map[string]bool{}, LLVMNames: map[string]string{}, LLVMStrings: map[string]string{}, LLVMCalls: map[string]bool{}, GoBigConsts: map[string]string{}, JavaBigConsts: map[string]string{}, LLVMNumerals: map[string][2]string{},
		GoTableDecls: map[string]bool{}, JavaTableDecls: map[string]bool{}}
}

// GoUnitOf is the unit of a program named name, gen's default `gen` where it is named nothing.
func GoUnitOf(name string) string {
	if name == "" {
		name = "gen"
	}
	return ExportName(name)
}

// GoBigConst is the name of the package-level *big.Int holding dec.
func (u *Printed) GoBigConst(dec string) string {
	if n, ok := u.GoBigConsts[dec]; ok {
		return n
	}
	n := fmt.Sprintf("oro%sBig%d", u.GoUnit, len(u.GoBigConsts))
	u.GoBigConsts[dec] = n
	u.Imports["math/big"] = true
	return n
}

// JavaBigConst is the name of the class's static BigInteger holding dec.
func (u *Printed) JavaBigConst(dec string) string {
	if n, ok := u.JavaBigConsts[dec]; ok {
		return n
	}
	n := fmt.Sprintf("oroBig%d", len(u.JavaBigConsts))
	u.JavaBigConsts[dec] = n
	return n
}

// sortedConsts is a registry's declarations, by name.
func sortedConsts(m map[string]string, line func(name, dec string) string) []string {
	out := make([]string, 0, len(m))
	for dec, name := range m {
		out = append(out, line(name, dec))
	}
	sort.Strings(out)
	return out
}

// GoConstDecls are the Go file's constants of ℤ, one package-level *big.Int
// each, made once when the program starts: what both file writers emit.
func (u *Printed) GoConstDecls() string {
	if len(u.GoBigConsts) == 0 && len(u.GoTableDecls) == 0 {
		return ""
	}
	var b strings.Builder
	for _, l := range sortedSet(u.GoTableDecls) {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	for _, l := range sortedConsts(u.GoBigConsts, func(name, dec string) string {
		return fmt.Sprintf("var %s, _ = new(big.Int).SetString(%q, 10)\n", name, dec)
	}) {
		b.WriteString(l)
	}
	b.WriteString("\n")
	return b.String()
}

// JavaConstDecls are the class's constants of ℤ, one static BigInteger each.
func (u *Printed) JavaConstDecls() string {
	if len(u.JavaBigConsts) == 0 && len(u.JavaTableDecls) == 0 {
		return ""
	}
	var b strings.Builder
	for _, l := range sortedSet(u.JavaTableDecls) {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	for _, l := range sortedConsts(u.JavaBigConsts, func(name, dec string) string {
		return fmt.Sprintf("    private static final java.math.BigInteger %s = new java.math.BigInteger(%q);\n", name, dec)
	}) {
		b.WriteString(l)
	}
	b.WriteString("\n")
	return b.String()
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func mangle(s string) string {
	var b strings.Builder
	upper := false
	for _, r := range s {
		switch {
		// `-` word break, `.` qualifier, `/` module path separator: all three
		// become camel-case boundaries so a qualified name is one host identifier.
		case r == '-' || r == '.' || r == '/':
			upper = true
		// `#` starts a name the READER generates and a program cannot write —
		// `match`'s loop variables, `values`' selector. It becomes `_` rather
		// than an escape so the emitted code is readable; a collision with a
		// user's `_m0` is resolved by openFresh like any other.
		case r == '#':
			b.WriteString("_")
		case r == '?':
			b.WriteString("P")
		case r == '!':
			b.WriteString("B")
		case unicode.IsLetter(r) || r == '_':
			if upper {
				b.WriteString(strings.ToUpper(string(r)))
				upper = false
			} else {
				b.WriteRune(r)
			}
		case unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "U%04X", r)
		}
	}
	out := b.String()
	if out == "" || unicode.IsDigit(rune(out[0])) {
		out = "X" + out
	}
	if goKeywords[out] {
		out += "_"
	}
	return out
}

// export makes a legal name exported. Separate from mangle by design.
func export(s string) string {
	m := mangle(s)
	if m == "" {
		return m
	}
	return strings.ToUpper(m[:1]) + m[1:]
}

// goKeywords are Go's reserved words, which mangle suffixes with `_`.
var goKeywords = keywordSet(`break case chan const continue default defer else
	fallthrough for func go goto if import interface map package range return select
	struct switch type var`)

// File wraps emitted functions in a compilable Go file.
func (u *Printed) File(pkg string, funcs map[string]string) string {
	names := make([]string, 0, len(funcs))
	for n := range funcs {
		names = append(names, n)
	}
	sort.Strings(names)

	var out strings.Builder
	out.WriteString("// Code generated by oroboros. DO NOT EDIT.\n\n")
	fmt.Fprintf(&out, "package %s\n\n", pkg)
	named := goFileNames(u.Imports, funcs)
	if len(u.Imports) > 0 {
		for _, i := range sortedSet(u.Imports) {
			fmt.Fprintf(&out, "import %s\n", named.spec(i))
		}
		out.WriteString("\n")
	}
	out.WriteString(u.GoConstDecls())
	for _, n := range names {
		out.WriteString(named.write(funcs[n]))
		out.WriteString("\n")
	}
	return out.String()
}

// jsGlobals is their declarations' text, before the functions.
func (u *Printed) jsGlobals() string {
	var b strings.Builder
	for _, g := range sortedSet(u.JSGlobals) {
		b.WriteString(g + "\n")
	}
	if len(u.JSGlobals) > 0 {
		b.WriteString("\n")
	}
	return b.String()
}

// jsImportAlias names the namespace an import is bound to. `node:fs` becomes
// `fs`, which is what a template writes and what a person would write — the
// specifier is the module's ADDRESS and the alias is its NAME, and a target file
// should not have to repeat the second inside every template.
func jsImportAlias(spec string) string {
	if i := strings.LastIndexAny(spec, ":/"); i >= 0 {
		spec = spec[i+1:]
	}
	return jsMangle(spec)
}

// jsMangle differs from mangle only in its keyword set and in permitting `$`.
// The transformation itself — hyphen to camelCase, ? and ! to letters — is
// identical, which is evidence it belongs to the *language* rather than to
// either target.
func jsMangle(s string) string {
	var b strings.Builder
	upper := false
	for _, r := range s {
		switch {
		// `#` starts a name the READER generates and a program cannot write —
		// `match`'s loop variables, `values`' selector. It becomes `_` rather
		// than an escape so the emitted code is readable; a collision with a
		// user's `_m0` is resolved by openFresh like any other.
		case r == '#':
			b.WriteString("_")
		// `-` word break, `.` qualifier, `/` module path separator: all three
		// become camel-case boundaries so a qualified name is one host identifier.
		case r == '-' || r == '.' || r == '/':
			upper = true
		case r == '?':
			b.WriteString("P")
		case r == '!':
			b.WriteString("B")
		case unicode.IsLetter(r) || r == '_' || r == '$':
			if upper {
				b.WriteString(strings.ToUpper(string(r)))
				upper = false
			} else {
				b.WriteRune(r)
			}
		case unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "u%04X", r)
		}
	}
	out := b.String()
	if out == "" || unicode.IsDigit(rune(out[0])) {
		out = "x" + out
	}
	if jsKeywords[out] {
		out += "_"
	}
	return out
}

// jsKeywords are JavaScript's reserved words.
var jsKeywords = keywordSet(`await break case catch class const continue debugger
	default delete do else enum export extends false finally for function if implements
	import in instanceof interface let new null package private protected public return
	static super switch this throw true try typeof var void while with yield`)

// JSFile wraps emitted functions in an ES module.
func (u *Printed) JSFile(funcs map[string]string) string {
	names := make([]string, 0, len(funcs))
	for n := range funcs {
		names = append(names, n)
	}
	sort.Strings(names)

	var out strings.Builder
	out.WriteString("// Code generated by oroboros. DO NOT EDIT.\n\n")
	out.WriteString(u.jsGlobals())
	for _, n := range names {
		out.WriteString(funcs[n])
		out.WriteString("\n")
	}
	return out.String()
}

func javaRecordName(tys []string) string {
	var b strings.Builder
	b.WriteString("Tup")
	for _, ty := range tys {
		b.WriteByte('_')
		for _, r := range ty {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
				b.WriteRune(r)
			case r == '[':
				b.WriteString("Arr")
			}
		}
	}
	return b.String()
}

// javaMangle is the THIRD instance of the same transformation. Hyphen to
// camelCase, ? to P, ! to B, everything else escaped — identical to mangle and
// jsMangle. Only the keyword set differs. Three targets agreeing is strong
// evidence that mangling belongs to the language rather than to any backend.
func javaMangle(s string) string {
	var b strings.Builder
	upper := false
	for _, r := range s {
		switch {
		// `#` starts a name the READER generates and a program cannot write —
		// `match`'s loop variables, `values`' selector. It becomes `_` rather
		// than an escape so the emitted code is readable; a collision with a
		// user's `_m0` is resolved by openFresh like any other.
		case r == '#':
			b.WriteString("_")
		// `-` word break, `.` qualifier, `/` module path separator: all three
		// become camel-case boundaries so a qualified name is one host identifier.
		case r == '-' || r == '.' || r == '/':
			upper = true
		case r == '?':
			b.WriteString("P")
		case r == '!':
			b.WriteString("B")
		case unicode.IsLetter(r) || r == '_' || r == '$':
			if upper {
				b.WriteString(strings.ToUpper(string(r)))
				upper = false
			} else {
				b.WriteRune(r)
			}
		case unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "u%04X", r)
		}
	}
	out := b.String()
	if out == "" || unicode.IsDigit(rune(out[0])) {
		out = "x" + out
	}
	if javaKeywords[out] {
		out += "_"
	}
	return out
}

// javaKeywords are Java's reserved words and literals.
var javaKeywords = keywordSet(`abstract assert boolean break byte case catch char class
	const continue default do double else enum extends final finally float for goto if
	implements import instanceof int interface long native new package private protected
	public return short static strictfp super switch synchronized this throw throws
	transient try void volatile while true false null var record yield sealed permits`)

// keywordSet is a host's reserved words as a set. Initialised with its
// declaration, so the table cannot be separated from what fills it.
func keywordSet(words string) map[string]bool {
	out := map[string]bool{}
	for _, k := range strings.Fields(words) {
		out[k] = true
	}
	return out
}

// JavaFile wraps emitted methods in a class. Java has no free functions, so the
// wrapper is mandatory — the first structural requirement neither Go nor JS had.
func (u *Printed) JavaFile(class string, funcs map[string]string) string {
	names := make([]string, 0, len(funcs))
	for n := range funcs {
		names = append(names, n)
	}
	sort.Strings(names)

	var out strings.Builder
	out.WriteString("// Code generated by oroboros. DO NOT EDIT.\n\n")
	if len(u.JavaImports) > 0 {
		imps := make([]string, 0, len(u.JavaImports))
		for i := range u.JavaImports {
			imps = append(imps, i)
		}
		sort.Strings(imps)
		for _, i := range imps {
			fmt.Fprintf(&out, "import %s;\n", i)
		}
		out.WriteString("\n")
	}
	fmt.Fprintf(&out, "public final class %s {\n", class)
	out.WriteString(u.JavaConstDecls())
	if len(u.JavaRecords) > 0 {
		recs := make([]string, 0, len(u.JavaRecords))
		for r := range u.JavaRecords {
			recs = append(recs, r)
		}
		sort.Strings(recs)
		for _, r := range recs {
			out.WriteString(u.JavaRecords[r])
		}
		out.WriteString("\n")
	}
	for _, n := range names {
		out.WriteString(funcs[n])
		out.WriteString("\n")
	}
	out.WriteString("}\n")
	return out.String()
}
