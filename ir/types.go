package ir

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// TYPES (spec §4). Inside the compiler a type is its CANONICAL SPELLING, the
// string every pass already speaks: `int`, `int 0 255`, `array f64`,
// `map int array f64`, `go.bytestring`. In the file it is written as a term:
// `int`, `(int 0 255)`, `(array f64)`, `(map int (array f64))`. The two
// spellings are inverse bijections (TypeText ∘ typeOf = id on terms the printer
// makes, and typeOf ∘ TypeText = id on canonical strings), which the round-trip
// test pins.

// TypeText is a canonical type as the file writes it.
// PlantUnitUnwritten writes the unit by its spelling, as before: a program calling a host statement does not read back
// (TestTheUnitIsWrittenAsTheEmptyProduct).
var PlantUnitUnwritten bool

func TypeText(ty string) string {
	switch {
	case ty == "":
		return "any"
	case ty == core.UnitType && !PlantUnitUnwritten:
		// THE EMPTY PRODUCT IS A PRODUCT: the unit, a statement's value that is none (`flag.Parse()`, `sort.Ints`), written
		// `(prod)` and read back as it. Written as its spelling, `prod()`, the text did not read back (golibflag-2026-12-17).
		return "(prod)"
	case core.IsRecord(ty):
		// A HOST STRUCT'S TYPE, braces, colons and semicolons, is written as the
		// string it is (llvm.md §6b), and read back as one.
		return quote(ty)
	case appliedSet(ty) && !PlantAppliedSetBare:
		// A SET APPLIED TO SETS, `go/hash.constructor(go/hash.Hash)` (hash.factory, sha1's New as a value), is one spelling with
		// brackets in it: written bare, the reader took it for a name and a list, and totp's text did not read back
		// (totp-2026-12-21). Written as the string it is, as a struct's type, and read back as one. PlantAppliedSetBare.
		return quote(ty)
	case strings.HasPrefix(ty, core.CallbackPrefix):
		// A CALLBACK'S CLAIM is written by its name in quotes, as a call's callee
		// is: a lending variant's has a '#', which no identifier does (ADR 0171).
		if PlantCallbackNameBare {
			return "(" + ty + ")"
		}
		return "(callback " + quote(strings.TrimPrefix(ty, core.CallbackPrefix)) + ")"
	case strings.HasPrefix(ty, "array "), strings.HasPrefix(ty, "buffer "):
		i := strings.IndexByte(ty, ' ')
		return "(" + ty[:i] + " " + TypeText(ty[i+1:]) + ")"
	}
	if k, v, ok := core.MapTypes(ty); ok {
		return "(map " + TypeText(k) + " " + TypeText(v) + ")"
	}
	// A MAP'S PRODUCT VALUE (emit/mapprod.go), its components in order.
	if parts := core.ProdTypes(ty); len(parts) >= 2 {
		out := "(prod"
		for _, c := range parts {
			out += " " + TypeText(c)
		}
		return out + ")"
	}
	if strings.Contains(ty, " ") {
		// A range, or any other spelling of several words (`int 0 inf`): its
		// words, as a list.
		return "(" + ty + ")"
	}
	return ty
}

// typeOf reads a type term back to its canonical spelling.
func typeOf(t *core.Term) (string, error) {
	switch t.Kind {
	case core.KName:
		return t.Name, nil
	case core.KStr:
		if core.IsRecord(t.Str) || appliedSet(t.Str) {
			return t.Str, nil
		}
		return "", fmt.Errorf("%s is not a type", t)
	case core.KApp:
	default:
		return "", fmt.Errorf("%s is not a type", t)
	}
	if len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return "", fmt.Errorf("%s is not a type", t)
	}
	head := t.Kids[0].Name
	switch head {
	case "callback":
		if len(t.Kids) != 2 || t.Kids[1].Kind != core.KStr {
			return "", fmt.Errorf("(callback \"Q\") takes a claim's name")
		}
		return core.CallbackPrefix + t.Kids[1].Str, nil
	case "array", "buffer":
		if len(t.Kids) != 2 {
			return "", fmt.Errorf("(%s τ) takes one type", head)
		}
		e, err := typeOf(t.Kids[1])
		if err != nil {
			return "", err
		}
		return head + " " + e, nil
	case "map":
		if len(t.Kids) != 3 {
			return "", fmt.Errorf("(map κ τ) takes two types")
		}
		k, err := typeOf(t.Kids[1])
		if err != nil {
			return "", err
		}
		v, err := typeOf(t.Kids[2])
		if err != nil {
			return "", err
		}
		return "map " + k + " " + v, nil
	case "prod":
		if len(t.Kids) == 1 {
			return core.UnitType, nil // the empty product, the unit
		}
		if len(t.Kids) < 3 {
			return "", fmt.Errorf("(prod τ…) takes no type, or two or more")
		}
		parts := make([]string, len(t.Kids)-1)
		for i, k := range t.Kids[1:] {
			c, err := typeOf(k)
			if err != nil {
				return "", err
			}
			parts[i] = c
		}
		return "prod(" + strings.Join(parts, ", ") + ")", nil
	}
	words := []string{head}
	for _, k := range t.Kids[1:] {
		switch k.Kind {
		case core.KInt:
			words = append(words, fmt.Sprint(k.Int))
		case core.KName:
			words = append(words, k.Name)
		case core.KDec:
			// a double's range, `f64 LO HI`, its ends decimals as core.F64Type writes them; read as an endpoint's
			// expression they were refused, which IR_A's text met first (an array of F64 parameter, viagen-2026-12-06)
			words = append(words, k.Dec.String())
		default:
			v, ok := core.EvalEndpoint(k)
			if !ok {
				return "", fmt.Errorf("%s is not a type's word", k)
			}
			words = append(words, v.String())
		}
	}
	return strings.Join(words, " "), nil
}

// sortOf erases every range in a type to the representation ρ_T picks for it,
// `int`, `u64` or `big` (ADR 0026): the type's SORT, which is what IR_A's flow
// rule compares (spec §3, W5).
func sortOf(tg *emit.Target, ty string) string {
	switch {
	case strings.HasPrefix(ty, "array "), strings.HasPrefix(ty, "buffer "):
		i := strings.IndexByte(ty, ' ')
		return ty[:i+1] + sortOf(tg, ty[i+1:])
	}
	if k, v, ok := core.MapTypes(ty); ok {
		return "map " + sortOf(tg, k) + " " + sortOf(tg, v)
	}
	if parts := core.ProdTypes(ty); len(parts) >= 2 {
		for i, c := range parts {
			parts[i] = sortOf(tg, c)
		}
		return "prod(" + strings.Join(parts, ", ") + ")"
	}
	if lo, _, ok := core.IntRangeBig(ty); ok {
		if tg.ValueType(ty) == core.BigType && tg.BigRepr == "limbs" && lo.Sign() >= 0 {
			// A FINITE, non-negative range above the word is held as a TABLE OF
			// LIMBS where the target chooses limbs (ADR 0029), so its sort is that
			// table's: ρ_T's kernel, as for a host alias of `(array E)`. The atom
			// `big` is different: an unbounded or signed value takes the host's
			// bignum even then, since limbs hold a magnitude.
			return "array int"
		}
		return tg.ValueType(ty)
	}
	return ty
}

// unbuffer reads a buffer as the table it is (ADR 0020); linearity is W7's.
func unbuffer(ty string) string {
	if strings.HasPrefix(ty, "buffer ") {
		return "array " + unbuffer(ty[len("buffer "):])
	}
	if strings.HasPrefix(ty, "array ") {
		return "array " + unbuffer(ty[len("array "):])
	}
	if k, v, ok := core.MapTypes(ty); ok {
		return "map " + k + " " + unbuffer(v)
	}
	return ty
}

// subtype is τ ≤ σ on final types (spec §4.1): ⟦τ⟧ ⊆ ⟦σ⟧. Ranges by
// containment, `int` as the target's word, and tables and maps covariantly,
// since they are immutable values. A table's element REPRESENTATION must also
// agree (spec §4.3, Theorem D), which the element ranges alone do not say.
func subtype(tg *emit.Target, a, b string) bool {
	a, b = unbuffer(a), unbuffer(b)
	if a == b {
		return true
	}
	rng := func(t string) (lo, hi *big.Int, ok bool) {
		if t == "int" {
			return big.NewInt(tg.Word.Lo), big.NewInt(tg.Word.Hi), true
		}
		return core.IntRangeBig(t)
	}
	if la, ha, ok := rng(a); ok {
		if lb, hb, ok := rng(b); ok {
			return la.Cmp(lb) >= 0 && ha.Cmp(hb) <= 0
		}
		return false
	}
	if strings.HasPrefix(a, "array ") && strings.HasPrefix(b, "array ") {
		ea, eb := a[len("array "):], b[len("array "):]
		return subtype(tg, ea, eb) && tg.HostType(a) == tg.HostType(b)
	}
	if ka, va, ok := core.MapTypes(a); ok {
		if kb, vb, ok := core.MapTypes(b); ok {
			return ka == kb && subtype(tg, va, vb) && tg.HostType(a) == tg.HostType(b)
		}
	}
	return false
}

// ElemOf is the element type of a table type: `(array τ)`, `(buffer τ)`, or a
// host alias the target realizes as one (spec §4.1). "" when ty is no table.
//
// A HOST ALIAS IS A FUNCTION OF THE TARGET AND THE SPELLING ALONE, so it is
// computed once per pair: the search builds a unifier holding every element
// type the target knows and asks each its host type, and the interval
// analysis asked it at every declared value of every pass, a quarter of
// pow-big's twelve-minute windows compile (checktime-2026-11-27).
func ElemOf(tg *emit.Target, ty string) string {
	if e := core.ArrayElem(ty); e != "" {
		return e
	}
	key := elemKey{ty}
	if e, ok := tg.Cache().Load(key); ok && !PlantElemUnmemoized {
		return e.(string)
	}
	e := ""
	if a, ok := newUnifier(tg).aliasOf(ty); ok {
		e = a
	}
	tg.Cache().Store(key, e)
	return e
}

// elemKey names ElemOf's answer in its target's Cache.
type elemKey struct{ ty string }

// PlantElemUnmemoized searches for a host alias at every call, as before.
var PlantElemUnmemoized bool

// involvesBig reports whether a type is above the word: `big`, or a range the
// target realizes as one.
func involvesBig(tg *emit.Target, ty string) bool {
	if _, _, ok := core.IntRangeBig(ty); ok {
		return tg.ValueType(ty) == core.BigType
	}
	return false
}

// Typed reports whether a target's BACKEND spells a static type for every
// value: Go and Java do; JavaScript and x86 do not, whatever types their
// declarations document (JavaScript's `int` is "number"). On an untyped
// backend `any` is a final type.
func Typed(tg *emit.Target) bool {
	b, err := tg.ResolveBackend()
	return err == nil && (b == "go" || b == "java" || b == emit.OwnPrinter)
}

// PlantCallbackNameBare writes a callback's claim with its name bare, as before
// ordered-2026-11-29: `WNDENUMPROC#lend` does not read
// (TestACallbacksClaimReadsBack).
var PlantCallbackNameBare bool

// appliedSet says a type's spelling is a set applied to sets, a name followed by one or more arguments in brackets, no space before them.
func appliedSet(ty string) bool {
	i := strings.IndexByte(ty, '(')
	return i > 0 && strings.HasSuffix(ty, ")") && len(ty) > i+2 && !strings.ContainsAny(ty[:i], " {") // `prod()`, the unit's spelling, has none
}

// PlantAppliedSetBare writes an applied set bare, as before (TestAnAppliedSetReadsBack).
var PlantAppliedSetBare bool
