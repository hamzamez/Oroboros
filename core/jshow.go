package core

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// J'S RENDERING OF WHAT A MESSAGE QUOTES (spec/j.md, ADR 0068). A message is a
// function of the program, and the program is J, so every fragment of it a
// message quotes is rendered in J: a name by σ_J (ShowName), a set by J's
// formers (ShowSet), and a core term by J's expressions (ShowTerm). The core
// term's own printed form, Term.String, stays the s-expression the IR, the tests
// and ParseTerm read (jmsg-2026-10-20).
//
// ShowTerm inverts D on what D makes (core/desugar.go): a redex is a block, a
// Church tuple a pair, the connectives and comparisons infix, a right-nested
// chain of `if` a guarded `case`, a store `store(b, i, v)`. Its law, on every
// term D makes of the corpus with no unwritable name: ReadTerm(ShowTerm(t)) = t
// (jshow_test.go). A residual's forms D never makes (`let`, `loop`, `build`)
// are rendered as J would write the same meaning, and a mark or an internal
// name as the core spells it.

// ShowName is a name as J writes it: σ_J, a module path quoted
// (“ `go/fmt`.Println “).
func ShowName(n string) string {
	switch n { // the four whose names no program writes (ADR 0296): `++` as it is written, the others' forms by their plain word
	case ConcatName:
		return Spell("++")
	case InsertName, BuildName, TableName:
		return n[1:]
	}
	if base, primed := strings.CutSuffix(n, "'"); primed && base != "" && !strings.ContainsAny(base, "'\"") { // what a call leaves in x is x', no word of odd characters
		if b := ShowName(base); !strings.HasSuffix(b, "`") {
			return b + "'"
		}
	}
	// A C STRING'S VARIANT IS ITS DECLARATION (emit/cstrbuf.go, ADR 0168), `CreateFileA#nul1` the function a program called
	// CreateFileA with a table where a C string is wanted: named by what it wrote, raw or not (the book's finding 343). PlantVariantNamed.
	if i := strings.Index(n, "#nul"); i > 0 && len(n) > i+4 && strings.Trim(n[i+4:], "0123456789") == "" && !PlantVariantNamed {
		n = n[:i]
	}
	// and so is a segment's (emit/segment.go), `Ints#seg0` the function a program called with b[1:3]: of one part, of several, or of a host's own call
	if i := strings.Index(n, "#seg"); i > 0 && strings.Trim(n[i+4:], "0123456789-") == "" && !PlantVariantNamed {
		n = n[:i]
	}
	// and so is a definition's at a set with a condition (oversets.go), of which an instance's name has the base alone
	if i := strings.Index(n, conditionSuffix); i > 0 {
		n = n[:i]
	}
	// and so is a call's that leaves arguments out (optional.go), `open~1`
	n, _ = Shorter(n)
	if s, ok := SetNamed(n); ok { // a family's set, in its member (family.go)
		return ShowSet(s)
	}
	// AN INSTANCE IS ITS FAMILY APPLIED (emit/instance.go), as the program wrote it: `go.send#[int 0 9]` is go.send(0..9). PlantInstanceNamed.
	if f, as, ok := SplitInstance(n); ok && !PlantInstanceNamed {
		for i, a := range as {
			as[i] = ShowSet(strings.ReplaceAll(a, memberDot, "."))
		}
		return ShowName(f) + "(" + strings.Join(as, ", ") + ")"
	}
	// A RAW CALL IS ITS DECLARATION'S HOST PRODUCT (emit/retract.go), named by
	// the declaration a program wrote: `#raw:windows/libloaderapi:F` is
	// windows/libloaderapi.F, RawName's dots back (a module path holds no `:`)
	if q, ok := strings.CutPrefix(n, "#raw:"); ok {
		return Spell(strings.ReplaceAll(q, ":", "."))
	}
	// A PROCESS'S FUNCTION GIVEN ANOTHER is the one the program wrote (eval/suspend.go)
	for _, s := range [...]string{BegunSuffix, HeldSuffix} {
		if i := strings.Index(n, s); i > 0 {
			n = n[:i]
		}
	}
	if a, b, ok := strings.Cut(n, PackMark); ok && a != "" { // a part of a parameter that was one record of functions
		return Spell(a) + "." + b
	}
	if strings.HasPrefix(n, "#") {
		if w, ok := processShown(n); ok {
			return w
		}
		return n
	}
	// an expanded definition's binder is the name the program wrote (hintsApart)
	if i := strings.Index(n, apartSuffix); i > 0 {
		k := i + len(apartSuffix)
		for k < len(n) && n[k] >= '0' && n[k] <= '9' {
			k++
		}
		return ShowName(n[:i] + n[k:])
	}
	// a kept call's fresh symbol is the definition the program wrote (ADR 0160)
	if k, ok := strings.CutPrefix(n, KeptCallPrefix); ok {
		return ShowName(strings.ReplaceAll(k, "·", "."))
	}
	// a claimed λ's definition is the λ the program wrote (ADR 0158)
	if s, ok := showLifted(n); ok {
		return s
	}
	// a cell's incoming value is the cell the program wrote (core/slot.go, ADR 0133)
	n = strings.TrimSuffix(strings.TrimSuffix(n, "#in"), ConditionOf(""))
	// a definition kept apart from the target's realization is the one the
	// program wrote (ADR 0161)
	n = strings.TrimSuffix(n, OwnSuffix)
	// an arm's binder named apart is the one the program wrote (armApart)
	n = strings.Replace(n, armBinderSuffix, "", 1)
	if w := TagWord(n); w != n { // a tag, quoted (tagsym.go)
		return tagJ(w)
	}
	return Spell(n)
}

// PlantInstanceNamed names an instance by the compiler's name for it (TestGosChannels).
var PlantInstanceNamed bool

// SplitInstance is the family and the sets an instance's name was made of, `f#[T₁,…,Tₙ]` (emit.InstanceName).
func SplitInstance(n string) (string, []string, bool) {
	i := strings.Index(n, "#[")
	if i <= 0 || !strings.HasSuffix(n, "]") {
		return "", nil, false
	}
	var args []string
	depth, start, in := 0, 0, n[i+2:len(n)-1]
	for j := 0; j < len(in); j++ { // a set's own arguments are its own: `sync.OnceValues#[go.Chan(int),prod(int, bool)]`
		switch in[j] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				args, start = append(args, in[start:j]), j+1
			}
		}
	}
	return n[:i], append(args, in[start:]), true
}

// ShowNames renders each of a list of names.
func ShowNames(ns []string) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = ShowName(n)
	}
	return out
}

// ShowSet is a type, in the compiler's canonical spelling (TypeName), as J
// writes the set: `0..9`, `Array(0..255)`, `Map(Int, V)`, `A × B`, `()`.
func ShowSet(ty string) string {
	ty = strings.TrimSpace(ty)
	switch {
	case ty == "":
		return ty
	case ty == UnitType:
		return "()"
	case ty == BigType:
		// THE RUNG ABOVE THE WORD IS A REPRESENTATION, and its set is ℤ: a
		// message names the set, `Int` (ADR 0147), never `big`
		return "Int"
	case strings.HasPrefix(ty, "?"):
		return ty
	case strings.Contains(ty, "|"):
		// A FINITE UNION OF RANGES, a host `where`'s disjunction of constant
		// bounds on one parameter (emit/wherebounds.go).
		parts := strings.Split(ty, "|")
		for i, p := range parts {
			parts[i] = ShowSet(p)
		}
		return strings.Join(parts, " ∪ ")
	case strings.HasPrefix(ty, "int "):
		f := strings.Fields(ty)
		if len(f) == 3 && f[1] == "0" && f[2] == "+inf" {
			return NatSet // ℕ, which J names (ADR 0079 item 6)
		}
		if len(f) == 3 {
			return endpointJ(f[1]) + ".." + endpointJ(f[2])
		}
	case strings.HasPrefix(ty, FixedSetName+" "):
		if d, lo, hi, ok := GridRange(ty); ok {
			former := FixedSetName + "(" + d.String() + ", "
			if k, ten := PlacesOf(d); ten {
				former = DecSetName + "(" + itoa(k) + ", "
			}
			return former + endpointJ(lo.String()) + ".." + endpointJ(hi.String()) + ")"
		}
	case strings.HasPrefix(ty, FloatSetName+" "):
		if g, ends, ok := floatFields(ty); ok {
			set := fmt.Sprintf("float(2, %d, %d, %d)", g.P, g.Emin, g.Emax)
			if len(ends) == 0 {
				return set
			}
			if lo, hi, ok := F64Range(ty); ok {
				return betweenEnds(set, g, lo, hi)
			}
		}
	case strings.HasPrefix(ty, F64Name+" "):
		if lo, hi, ok := F64Range(ty); ok {
			g, _ := FloatGrid(ty)
			return betweenEnds("F64", g, lo, hi)
		}
	case ty == NumType:
		return "N"
	case strings.HasPrefix(ty, "array "):
		return "Array(" + ShowSet(ty[len("array "):]) + ")"
	case strings.HasPrefix(ty, "buffer "):
		return "buffer(" + ShowSet(ty[len("buffer "):]) + ")"
	case strings.HasPrefix(ty, "cell "):
		return "cell(" + ShowSet(ty[len("cell "):]) + ")"
	case strings.HasPrefix(ty, "map "):
		rest := ty[len("map "):]
		if i := strings.IndexByte(rest, ' '); i > 0 {
			return "Map(" + ShowSet(rest[:i]) + ", " + ShowSet(rest[i+1:]) + ")"
		}
	case IsRecord(ty):
		// a record set as J writes it, `record { x ∈ Int, y ∈ 0..255 }`
		labels, types := RecordFields(ty)
		parts := make([]string, len(labels))
		for i, l := range labels {
			parts[i] = Spell(l) + " ∈ " + ShowSet(types[i])
		}
		return "record { " + strings.Join(parts, ", ") + " }"
	case strings.HasPrefix(ty, "prod(") && strings.HasSuffix(ty, ")"):
		parts := splitTop(ty[len("prod(") : len(ty)-1])
		for i, p := range parts {
			parts[i] = ShowSet(p)
			if strings.Contains(parts[i], " × ") {
				parts[i] = "(" + parts[i] + ")"
			}
		}
		return strings.Join(parts, " × ")
	case strings.HasSuffix(ty, ")") && strings.IndexByte(ty, '(') > 0 && strings.HasSuffix(ty[:strings.IndexByte(ty, '(')], "#sets") &&
		!PlantShorthandShownApplied:
		// THE READER'S INSTANCE IS THE PROGRAM'S SET (ADR 0247): `I#sets(0..255, 0..5)` is what the reader wrote for `set I = 'byte(0..255)
		// ∪ 'call(0..5)`, a name no program can write, so its one instance, and a message names it as the program did, I
		return setHead(strings.TrimSuffix(ty[:strings.IndexByte(ty, '(')], "#sets"))
	case strings.HasSuffix(ty, ")") && strings.IndexByte(ty, '(') > 0:
		i := strings.IndexByte(ty, '(')
		parts := splitTop(ty[i+1 : len(ty)-1])
		for k, p := range parts {
			parts[k] = ShowSet(p)
		}
		return setHead(ty[:i]) + "(" + strings.Join(parts, ", ") + ")"
	}
	return setHead(ty)
}

// PlantShorthandShownApplied shows the reader's instance of a shorthand as written, `I#sets(…)` (TestAPayloadsSetIsTheVariantsParameter).
var PlantShorthandShownApplied bool

// setHead is a set's name: the language's by the convention (ADR 0067 item 3),
// any other by σ_J.
func setHead(n string) string {
	n = strings.TrimSuffix(n, SetsSuffix) // the reader's generic variant, by the set it is of
	if n == AddressType {
		return AddressSet
	}
	if n == EndingType {
		return EndingSet
	}
	if s, ok := langSets[n]; ok {
		return s
	}
	return ShowName(n)
}

// endpointJ is a range's end: an integer as J writes a bound, and an infinite
// one as nothing, since J omits an absent bound (ADR 0077): `0..`, `..5`.
//
// An end too long to read whole, and no power of two, keeps its size: `1.234e400
// (401 digits)`, as ShowType writes it, a note for the reader and no J.
func endpointJ(s string) string {
	if s == "+inf" || s == "-inf" {
		return ""
	}
	if j := Integer(s); len(j) <= 24 {
		return j
	}
	if v, ok := new(big.Int).SetString(s, 10); ok {
		return showEndpoint(v)
	}
	return s
}

// splitTop splits at the commas outside parentheses.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if rest := strings.TrimSpace(s[start:]); rest != "" || len(out) > 0 {
		out = append(out, rest)
	}
	return out
}

// ShowIndex is an indexing, `t[i]`, which the core writes as the application
// (t i): a message that knows it is one says so.
func ShowIndex(table, at *Term) string { return showAt(table, pPost) + "[" + ShowTerm(at) + "]" }

// showArm is a term as an arm's body. A store is a statement and no expression, so it is in a block: `else -> x := 1` does not read back.
func showArm(t *Term) string {
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "set" {
		return "{ " + ShowTerm(t) + " }"
	}
	return ShowTerm(t)
}

// ShowTerm is a core term as J writes it.
func ShowTerm(t *Term) string { return showAt(stripFnCalls(t), pLowest) }

// ShowTerms renders each term of a list, separated as J separates a list.
func ShowTerms(ts []*Term) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = ShowTerm(t)
	}
	return strings.Join(parts, ", ")
}

// infix are the language's binary operators, by the core's name.
var infix = map[string]struct {
	op   string
	prec int
}{
	"+": {"+", pAdd}, "-": {"-", pAdd}, "*": {"*", pMul}, "/": {"/", pMul}, "%": {"%", pMul},
	"<": {"<", pCmp}, "<=": {"<=", pCmp}, "=": {"==", pCmp}, ">=": {">=", pCmp}, ">": {">", pCmp},
	"!=": {"!=", pCmp}, ConcatName: {"++", pAdd},
	"&": {"&", pMul}, "<<": {"<<", pMul}, ">>": {">>", pMul}, "mod": {"mod", pMul},
	"|": {"|", pAdd}, "⊕": {"⊕", pAdd}, "÷": {"÷", pMul},
}

func paren(s string, inner, min int) string {
	if inner < min {
		return "(" + s + ")"
	}
	return s
}

// ofPack is the parameter a record of its own parts is, as a header's record of functions is written where it was taken apart (packs.go).
func ofPack(labels []string, parts []*Term) (string, bool) {
	m := ""
	for i, l := range labels {
		if parts[i].Kind != KName {
			return "", false
		}
		name, path, ok := strings.Cut(parts[i].Name, PackMark)
		if !ok || path != l || m != "" && name != m {
			return "", false
		}
		m = name
	}
	return m, m != ""
}

// inWritten is a record whose parts are bound in the order they are written, `record { unit : 1, op : f }`, as the record.
func inWritten(t *Term) (*Term, bool) {
	f := t.Kids[0]
	if f.Kind != KFn || len(f.Params) != len(t.Kids)-1 || len(f.Params) == 0 || f.Params[0] != "#rc0" {
		return nil, false
	}
	b := f.Body()
	if b.Kind != KApp || len(b.Kids) != len(t.Kids)+1 || b.Kids[0].Kind != KName || b.Kids[0].Name != RecName {
		return nil, false
	}
	at := map[string]*Term{}
	for i, p := range f.Params {
		at[p] = t.Kids[1+i]
	}
	out := App(b.Kids[0], b.Kids[1])
	for _, k := range b.Kids[2:] {
		if k.Kind != KName || at[k.Name] == nil {
			return nil, false
		}
		out.Kids = append(out.Kids, at[k.Name])
	}
	return out, true
}

func showAt(t *Term, min int) string {
	switch t.Kind {
	case KName:
		return ShowName(t.Name)
	case KStr:
		return quoteJ(t.Str)
	case KInt:
		// DECIMAL, not Integer's powers: a power is folded with a neighbouring
		// literal when read (`2^63-1 + 1` is one literal), so it is a set's
		// spelling and not a term's.
		return paren(strconv.FormatInt(t.Int, 10), pPrefix, min)
	case KFn:
		if s, ok := showTuple(t); ok {
			return s
		}
		return paren("fn("+strings.Join(ShowNames(t.Params), ", ")+") { "+showBody(t.Body())+" }", pLowest+1, min)
	case KApp:
		if v, ok := bigLiteralValue(t); ok {
			return v
		}
		if r, ok := inWritten(t); ok {
			return showAt(r, min)
		}
		// ℤ's ASCRIPTION is the compiler's spelling of a claim of `Int`
		// (AscribedSet), at a binder: J wrote the claim
		// there, never the term, so it shows as its operand
		if len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == AscribeName &&
			t.Kids[1].Kind == KStr && t.Kids[1].Str == ZRange {
			return showAt(t.Kids[2], min)
		}
		// A CALL'S SORT CLAIM (ADR 0154) is the compiler's, on the call's value:
		// J wrote the call, so it shows as the value it marks
		if IsRequireWhere(t) && IsSortClaim(t.Kids[2]) {
			return showAt(t.Kids[3], min)
		}
		// A READ, as J writes it (IndexShow): `t[i]`, not the application
		if len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == IndexShow {
			return ShowIndex(t.Kids[1], t.Kids[2])
		}
		// A SEGMENT, as J writes it, `t[lo:hi]`
		if len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == SegmentName {
			return showAt(t.Kids[1], pPost) + "[" + ShowTerm(t.Kids[2]) + ":" + ShowTerm(t.Kids[3]) + "]"
		}
		return showApp(t, min)
	}
	return t.String()
}

// IndexShow marks, for a message only, an application that is a table's read:
// in a first-order residual a variable applied to one argument is one, and J
// writes it `t[i]` (book finding 7: the word-overflow hint's `acc + t(i)`).
const IndexShow = "#index-show"

// bigLiteralValue is a literal past int64, which the core holds as Horner's
// spine over 10¹⁵ (bigLiteral), as the decimal it was written as. Only the
// exact spine: an arithmetic of literals the program wrote stays arithmetic.
func bigLiteralValue(t *Term) (string, bool) {
	v, ok := EvalEndpoint(t)
	if !ok || v.IsInt64() {
		return "", false
	}
	// the reader's numeral, or its normal form on a 64-bit word (Numeral), the
	// one reduction leaves where each chunk's product fits int64
	full := Word{Lo: math.MinInt64, Hi: math.MaxInt64}
	if s := t.String(); s != IntLiteral(v.String()).String() && s != Numeral(v, full).String() {
		return "", false
	}
	return v.String(), true
}

// showTuple is a Church tuple, `(fn (#k) (#k a b))`, as the pair it is.
func showTuple(t *Term) (string, bool) {
	if len(t.Params) != 1 || t.Params[0] != "#k" {
		return "", false
	}
	b := t.Body()
	if b.Kind != KApp || len(b.Kids) == 0 || b.Kids[0].Kind != KName || b.Kids[0].Name != "#k" {
		return "", false
	}
	return "(" + ShowTerms(b.Kids[1:]) + ")", true
}

// showBody is a block's contents: its bindings and its value, without braces.
func showBody(t *Term) string {
	var stmts []string
	for {
		// A TUPLE LITERAL TAKEN APART, `(a, b) = (x, y)`, is the Church tuple applied to the continuation, whose one parameter
		// `#k` a redex would read as a binding of `#k` (golibdes-2026-12-10)
		if p, v, body, ok := tupleBinding(t); ok && t.Kids[0].Kind == KFn {
			stmts = append(stmts, "("+strings.Join(tupleNamesJ(p), ", ")+") = "+ShowTerm(v))
			t = body
			continue
		}
		if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == 1 {
			// A REDEX IS A BINDING (binding.md): ((fn (x) b) e) is { x = e; b },
			// and a discarded name a statement.
			p := t.Kids[0].Params[0]
			if p == "#_" {
				stmts = append(stmts, ShowTerm(t.Kids[1]))
			} else {
				stmts = append(stmts, ShowName(p)+" = "+ShowTerm(t.Kids[1]))
			}
			t = t.Kids[0].Body()
			continue
		}
		if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "let" &&
			t.Kids[2].Kind == KFn && len(t.Kids[2].Params) == 1 {
			// The residual's let, (let e (fn (x) b)).
			stmts = append(stmts, ShowName(t.Kids[2].Params[0])+" = "+ShowTerm(t.Kids[1]))
			t = t.Kids[2].Body()
			continue
		}
		if p, v, body, ok := tupleBinding(t); ok {
			stmts = append(stmts, "("+strings.Join(tupleNamesJ(p), ", ")+") = "+ShowTerm(v))
			t = body
			continue
		}
		break
	}
	stmts = append(stmts, ShowTerm(t))
	return strings.Join(stmts, "; ")
}

// tupleBinding recognises a tuple pattern's binding, the product's eliminator
// applied to a continuation: (v (fn (a b) body)), D's image of
// `(a, b) = v; body`.
func tupleBinding(t *Term) ([]string, *Term, *Term, bool) {
	if t.Kind != KApp || len(t.Kids) != 2 || t.Kids[1].Kind != KFn || len(t.Kids[1].Params) < 2 {
		return nil, nil, nil, false
	}
	// a λ on the left is a redex, but for a tuple literal, the product's introduction (showTuple)
	if t.Kids[0].Kind == KFn {
		if _, lit := showTuple(t.Kids[0]); !lit {
			return nil, nil, nil, false
		}
	}
	if t.Kids[0].Kind == KName && infixOrForm(t.Kids[0].Name) {
		return nil, nil, nil, false
	}
	return t.Kids[1].Params, t.Kids[0], t.Kids[1].Body(), true
}

func infixOrForm(n string) bool {
	if _, ok := infix[n]; ok {
		return true
	}
	switch n {
	case "if", "let", "loop", "again", "case", "try", "expect", "set", BuildName, "build-map":
		return true
	}
	return false
}

func isBlock(t *Term) bool {
	if t.Kind != KApp || len(t.Kids) == 0 {
		return false
	}
	if len(t.Kids) == 2 && t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == 1 {
		return true
	}
	if len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "let" &&
		t.Kids[2].Kind == KFn && len(t.Kids[2].Params) == 1 {
		return true
	}
	_, _, _, ok := tupleBinding(t)
	return ok
}

func showApp(t *Term, min int) string {
	if len(t.Kids) == 0 {
		return "()"
	}
	if isBlock(t) {
		// A block is a primary, but not a callee: `{ … }(i)` ends a statement.
		return paren("{ "+showBody(t)+" }", pPost-1, min)
	}
	head, args := t.Kids[0], t.Kids[1:]
	if head.Kind == KName {
		n := head.Name
		if op, ok := infix[n]; ok && len(args) == 2 {
			l := showAt(args[0], op.prec)
			r := showAt(args[1], op.prec+1)
			return paren(l+" "+op.op+" "+r, op.prec, min)
		}
		switch {
		case n == "-" && len(args) == 1:
			return paren("-"+showAt(args[0], pPrefix), pPrefix, min)
		case n == "~" && len(args) == 1:
			return paren("~"+showAt(args[0], pPrefix), pPrefix, min)
		case n == "if" && len(args) == 3:
			return showIf(args[0], args[1], args[2], min)
		case n == "again":
			return "again(" + ShowTerms(args) + ")"
		// THE LOGIC'S FORMERS AS J WRITES THEM (ADR 0145): a quantifier extends
		// as far right as it can, so it is parenthesized anywhere but lowest;
		// ⇒ is right-associative, ⇔ neither
		case (n == ForallName || n == ExistsName) && len(args) == 2 && args[1].Kind == KFn && len(args[1].Params) == 1:
			q := "∀"
			if n == ExistsName {
				q = "∃"
			}
			over := showAt(args[0], pCmp+1)
			if args[0].Kind == KName && isLangSpelling(args[0].Name) { // the language's set by its name, a program's of that name being none
				over = args[0].Name
			}
			return paren(q+" "+ShowName(args[1].Params[0])+" ∈ "+over+" : "+ShowTerm(args[1].Body()), pLowest, min)
		case n == MemberName && IsMember(t): // a separation inside a former (lift.go), as J writes it
			return paren(showAt(args[1], pCmp+1)+" ∈ "+showMemberSet(args), pCmp, min)
		case (n == ElemsName || n == "elems") && len(args) == 1: // the set of a table's elements, and what is in it
			return "elems(" + ShowTerm(args[0]) + ")"
		case (n == ElemsName || n == "elems") && len(args) == 2:
			return paren(showAt(args[1], pCmp+1)+" ∈ elems("+ShowTerm(args[0])+")", pCmp, min)
		case n == SuchName && len(args) == 2 && args[1].Kind == KFn && len(args[1].Params) == 1: // a set with a condition, given to a law
			if S, ok := onTheSet(args[1]); ok {
				return Spell(S)
			}
			base := ShowTerm(args[0])
			if s := args[0]; s.Kind == KApp && len(s.Kids) == 3 && s.Kids[0].Kind == KName && s.Kids[0].Name == "int" {
				base = ShowSet(TypeName(s))
			} else if s.Kind == KApp && len(s.Kids) == 2 && s.Kids[0].Kind == KName && s.Kids[0].Name == SetOfName && s.Kids[1].Kind == KStr {
				base = ShowSet(s.Kids[1].Str)
			}
			return "set { " + ShowName(args[1].Params[0]) + " ∈ " + base + " : " + ShowTerm(args[1].Body()) + " }"
		case len(args) == 1 && strings.HasSuffix(n, ConditionOf("")): // what is in a set the definition is given
			return paren(showAt(args[0], pCmp+1)+" ∈ "+ShowName(n), pCmp, min)
		case n == ImpliesName && len(args) == 2:
			return paren(showAt(args[0], pImp+1)+" ⇒ "+showAt(args[1], pImp), pImp, min)
		case n == IffName && len(args) == 2:
			return paren(showAt(args[0], pIff+1)+" ⇔ "+showAt(args[1], pIff+1), pIff, min)
		case n == ".." && len(args) == 2 && (isInf(args[0], "-inf") || isInf(args[1], "+inf")): // an end that is none is left out (ADR 0077)
			lo, hi := showAt(args[0], pRange+1), showAt(args[1], pRange+1)
			switch below, above := isInf(args[0], "-inf"), isInf(args[1], "+inf"); {
			case below && above:
				return "Int"
			case below:
				return paren(".."+hi, pRange, min)
			case lo == "0":
				return "Nat"
			}
			return paren(lo+"..", pRange, min)
		case n == ".." && len(args) == 2:
			return paren(showAt(args[0], pRange+1)+".."+showAt(args[1], pRange+1), pRange, min)
		// A RECORD'S FORMS AS J WRITES THEM (ADR 0128): the former, a
		// projection and an override, never the core's #rec, #get and #with
		case n == RecName && len(args) >= 1 && args[0].Kind == KStr && len(strings.Fields(args[0].Str)) == len(args)-1:
			labels := strings.Fields(args[0].Str)
			if m, ok := ofPack(labels, args[1:]); ok {
				return ShowName(m)
			}
			parts := make([]string, len(labels))
			for i, l := range labels {
				parts[i] = Spell(l) + " : " + ShowTerm(args[1+i])
			}
			return "record { " + strings.Join(parts, ", ") + " }"
		case n == GetName && len(args) == 2 && args[0].Kind == KStr:
			return showAt(args[1], pPost) + "." + Spell(args[0].Str)
		case n == WithName && len(args) == 3 && args[0].Kind == KStr:
			return paren(showAt(args[1], pPost)+" with { "+Spell(args[0].Str)+" : "+ShowTerm(args[2])+" }", pLowest+1, min)
		case n == "set" && len(args) == 3:
			return paren(showAt(args[0], pPost)+"["+ShowTerm(args[1])+"] := "+ShowTerm(args[2]), pLowest+1, min)
		case n == "set" && len(args) == 2:
			return paren(showAt(args[0], pPost)+" := "+ShowTerm(args[1]), pLowest+1, min)
		case n == "loop" && len(args) >= 1 && args[0].Kind == KFn && len(args[0].Params) == len(args)-1:
			return showLoop(args[0], args[1:])
		case n == "case" && len(args) >= 3 && len(args)%2 == 1:
			var arms []string
			for i := 1; i+1 < len(args); i += 2 {
				arms = append(arms, showPat(args[i])+" -> "+showArm(args[i+1]))
			}
			return "case " + showAt(args[0], pCmp+1) + " { " + strings.Join(arms, "; ") + " }"
		case n == "try" && len(args) == 3:
			return "try " + showPat(args[0]) + " = " + ShowTerm(args[1]) + " { " + showBody(args[2]) + " }"
		case n == "expect" && len(args) == 4:
			return "{ expect " + showPat(args[0]) + " = " + ShowTerm(args[1]) + " else " + ShowTerm(args[2]) +
				"; " + showBody(args[3]) + " }"
		}
	}
	shown := make([]string, len(args))
	for i, a := range args {
		if shown[i] = ShowTerm(a); a != nil && a.Kind == KName && isLangSpelling(a.Name) { // the language's set, given to a law
			shown[i] = a.Name
		}
	}
	return showAt(head, pPost) + "(" + strings.Join(shown, ", ") + ")"
}

// showIf is a conditional: a connective where D made one, `!c`, `c && a`,
// `c || b`, a chain of guards as `case { … }`, and otherwise `if … else …`.
func showIf(c, a, b *Term, min int) string {
	isB := func(t *Term, v bool) bool { return t.Kind == KBool && t.IsTrue() == v }
	switch {
	case jumps(a) || jumps(b):
		// a clause whose arm jumps is no connective: `again` is a tail
	case isB(a, false) && isB(b, true):
		// `a != b` is D's (if (= a b) false true), and reads back as it was written
		if c.Kind == KApp && len(c.Kids) == 3 && c.Kids[0].Kind == KName && c.Kids[0].Name == "=" {
			return paren(showAt(c.Kids[1], pCmp+1)+" != "+showAt(c.Kids[2], pCmp+1), pCmp, min)
		}
		return paren("!"+showAt(c, pPrefix), pPrefix, min)
	case isB(b, false):
		return paren(showAt(c, pAnd+1)+" && "+showAt(a, pAnd), pAnd, min)
	case isB(a, true):
		return paren(showAt(c, pOr+1)+" || "+showAt(b, pOr), pOr, min)
	}
	if guards, bodies, last := ifChain(c, a, b); len(guards) > 1 {
		arms := make([]string, len(guards))
		for i := range guards {
			arms[i] = ShowTerm(guards[i]) + " -> " + showArm(bodies[i])
		}
		return paren("case { "+strings.Join(arms, "; ")+"; else -> "+showArm(last)+" }", pLowest+1, min)
	}
	return paren("if "+ShowTerm(c)+" { "+showBody(a)+" } else { "+showBody(b)+" }", pLowest+1, min)
}

// ifChain unfolds a right-nested chain of `if` that is not a connective.
func ifChain(c, a, b *Term) (guards, bodies []*Term, last *Term) {
	guards, bodies = []*Term{c}, []*Term{a}
	for {
		if b.Kind != KApp || len(b.Kids) != 4 || b.Kids[0].Kind != KName || b.Kids[0].Name != "if" {
			return guards, bodies, b
		}
		x, y, z := b.Kids[1], b.Kids[2], b.Kids[3]
		if y.Kind == KBool || z.Kind == KBool {
			return guards, bodies, b
		}
		guards, bodies, b = append(guards, x), append(bodies, y), z
	}
}

// showLoop is `(loop (fn (x…) arms) init…)` as `loop x = init, … { arms }`.
func showLoop(body *Term, inits []*Term) string {
	binds := make([]string, len(inits))
	for i, init := range inits {
		binds[i] = ShowName(body.Params[i]) + " = " + ShowTerm(init)
	}
	var arms []string
	t := body.Body()
	for isChoice(t) {
		c, a, b := t.Kids[1], t.Kids[2], t.Kids[3]
		if !isChoice(b) && isChoice(a) {
			// D BUILT (if (not c) b a) AS (if c a b) (mkIf), so an arm whose
			// guard was negated is the else branch, and the chain goes on in
			// the then branch: `!c -> b`.
			arms = append(arms, "!"+showAt(c, pPrefix)+" -> "+showArm(b))
			t = a
			continue
		}
		arms = append(arms, ShowTerm(c)+" -> "+showArm(a))
		t = b
	}
	arms = append(arms, "else -> "+showArm(t))
	return "loop " + strings.Join(binds, ", ") + " { " + strings.Join(arms, "; ") + " }"
}

// isChoice is an `if` that is not a connective: neither arm a literal, or an
// arm that jumps, `again` being a tail and no operand of `&&` or `||`.
func isChoice(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == "if" &&
		(t.Kids[2].Kind != KBool && t.Kids[3].Kind != KBool || jumps(t.Kids[2]) || jumps(t.Kids[3]))
}

// jumps reports an `again` in t's tails, outside any loop of its own.
func jumps(t *Term) bool {
	if t.Kind != KApp || len(t.Kids) == 0 {
		return false
	}
	// a block's: a binding's body, a statement's, and what takes a tuple apart
	if len(t.Kids) == 2 && t.Kids[0].Kind == KFn {
		return jumps(t.Kids[0].Closed())
	}
	if _, _, b, ok := tupleBinding(t); ok {
		return jumps(b)
	}
	if t.Kids[0].Kind != KName {
		return false
	}
	switch t.Kids[0].Name {
	case "again":
		return true
	case "if":
		return len(t.Kids) == 4 && (jumps(t.Kids[2]) || jumps(t.Kids[3]))
	case "let":
		return len(t.Kids) == 3 && t.Kids[2].Kind == KFn && jumps(t.Kids[2].Closed())
	case "case": // its arms (ADR 0202): `else -> case x { 'none -> again(k + 1); … }` had been printed as an operand of `||`, which does not read back
		for i := 3; i < len(t.Kids); i += 2 {
			if jumps(t.Kids[i]) {
				return true
			}
		}
	case "try", "expect": // the arm that goes on (ADR 0041)
		return jumps(t.Kids[len(t.Kids)-1])
	}
	return false
}

// showPat is a case pattern: a constructor, quoted (ADR 0059), applied to its
// binding, or `else`.
func showPat(p *Term) string {
	switch {
	case p.Kind == KName && p.Name == "else":
		return "else"
	case p.Kind == KName && p.Name == "_" && !PlantWildcardShownAsTag: // a case's wildcard, no tag (grammarlib-2026-12-18)
		return "_"
	case p.Kind == KName:
		return tagJ(p.Name)
	case p.Kind == KApp && len(p.Kids) >= 1 && p.Kids[0].Kind == KName:
		args := make([]string, len(p.Kids)-1)
		for i, k := range p.Kids[1:] {
			args[i] = ShowTerm(k)
		}
		return tagJ(p.Kids[0].Name) + "(" + strings.Join(args, ", ") + ")"
	}
	return ShowTerm(p)
}

// PlantWildcardShownAsTag writes a case's wildcard as a tag, `'_`, and a tuple's discarded component as `#_`, as before
// (TestShowTermReadsBackToItsTerm).
var PlantWildcardShownAsTag bool

// tupleNamesJ are a tuple pattern's names as the program wrote them: a component discarded is `_` (grammarlib-2026-12-18).
func tupleNamesJ(p []string) []string {
	names := ShowNames(p)
	for i, n := range p {
		if n == "#_" && !PlantWildcardShownAsTag {
			names[i] = "_"
		}
	}
	return names
}

// tagJ is a tag, `'name`, or `alias.'name` for a qualified one.
func tagJ(n string) string {
	n = TagWord(n) // a tag quoted already is itself (tagsym.go)
	if i := strings.LastIndexByte(n, '.'); i > 0 {
		return ShowName(n[:i]) + ".'" + word(n[i+1:], true)
	}
	return "'" + word(n, true)
}

// quoteJ writes a string literal with string-literals.md's escapes.
func quoteJ(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f || isBidiControl(r):
			b.WriteString(`\u{` + strconv.FormatInt(int64(r), 16) + `}`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// SetJName is a variant's name as J writes it, the inverse of the reader's
// unsetName: each `-`-separated part of the last segment capitalized and
// joined, `os-error` is OsError and `shape` Shape.
func SetJName(n string) string {
	prefix, last := "", strings.TrimSuffix(n, SetsSuffix) // the reader's own name of a variant it lifted the sets of
	if i := strings.LastIndex(n, "."); i >= 0 {
		prefix, last = n[:i+1], n[i+1:]
	}
	var b strings.Builder
	for _, part := range strings.Split(last, "-") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return prefix + b.String()
}

// PlantVariantNamed shows a C string's variant and a segment's by its own name, `CreateFileA#nul1` and `Ints#seg0`, as before (TestACStringsVariantIsItsDeclaration, TestASegmentsVariantIsItsDeclaration).
var PlantVariantNamed bool

func isInf(t *Term, which string) bool { return t.Kind == KName && t.Name == which }

// betweenEnds is the numbers of a format between two ends, an end that is the format's own unsaid, as it was where the set was written: `0 <= x` was said back with 309 digits after it.
func betweenEnds(set string, g Grid, lo, hi *Dec) string {
	most := g.Max()
	var says []string
	if lo.Rat().Cmp(new(big.Rat).Neg(most)) != 0 || PlantFormatsEndsSaid {
		says = append(says, lo.String()+" <= x")
	}
	if hi.Rat().Cmp(most) != 0 || PlantFormatsEndsSaid {
		says = append(says, "x <= "+hi.String())
	}
	if len(says) == 0 {
		return set
	}
	return "set { x ∈ " + set + " : " + strings.Join(says, " && ") + " }"
}

// PlantFormatsEndsSaid says a format's own end with a set's, as before (TestAHostsSetOfDecimalsIsAsked).
var PlantFormatsEndsSaid bool
