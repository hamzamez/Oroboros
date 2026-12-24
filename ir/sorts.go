package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE KIND OF WHAT IS IN A TABLE OR A MAP (types.md §3; ADR 0186, 0204). A value's kind the evaluator knows as it stages; what a table holds only the
// typing does, whose stores and inserts give it. So what is claimed of it is asked here, once every value has its type: a parameter's set at a call
// (`m ∈ Map(String, Int)` given a map of integers), and each operation's own: an index is an integer, a map's keys are one kind and its values one, and
// so are a table's elements. Nothing had asked it: a false claim was assumed, `m[1] := 2; m["a"] := 3` was Go's to refuse and ran in a browser, and a
// text for an index was refused in the verifier's words.

// sortClaim is that v is of ty's kind: what a message says of it, and its line.
type sortClaim struct {
	v    V
	ty   string
	said string
	line int32
	made string // v is a buffer made of this value, and what is stored in it is to be of its set
}

// OwesSort claims that v is of ty's kind, decided once v is typed.
func (b *Builder) OwesSort(v V, ty, said string, line int32) {
	b.sorts = append(b.sorts, sortClaim{v, ty, said, line, ""})
}

// OwesElement claims that v, a buffer made of a zero, holds values of the zero's set: a fresh buffer is the host's zeroed memory, and where a text or a truth value was
// stored in one made of 0, what was never written read as that kind's zero, "" where the program says 0 (zeros-2026-12-23). PlantZerosOfAnyKind.
func (b *Builder) OwesElement(v V, el, made string, line int32) {
	if !PlantZerosOfAnyKind {
		b.sorts = append(b.sorts, sortClaim{v, "array " + el, "", line, made})
	}
}

// PlantZerosOfAnyKind lets a buffer made of `0` hold anything (TestATableOfZerosIsOfNumbers).
var PlantZerosOfAnyKind bool

// held is a type without the buffer it is written through.
func held(ty string) string {
	if t, ok := strings.CutPrefix(ty, "buffer "); ok {
		if strings.HasPrefix(t, "map ") {
			return t
		}
		return "array " + t
	}
	return ty
}

// inKind is ty with each of its numbers' sets forgotten, "" where what it is is not known here (a host's set, a set's variable).
func inKind(ty string) string {
	ty = held(ty)
	if k, x, ok := core.MapTypes(ty); ok {
		return "map " + orAny(inKind(k)) + " " + orAny(inKind(x))
	}
	if el := core.ArrayElem(ty); el != "" {
		return "array " + orAny(inKind(el))
	}
	switch {
	case ty == "string" || ty == "bool":
		return ty
	case isZ(ty) || ty == "u64":
		return "int"
	case ty == core.NumType || ty == core.F64Name || strings.HasPrefix(ty, "fixed ") || core.IsF64Set(ty):
		return core.NumType
	}
	return ""
}

func orAny(k string) string {
	if k == "" {
		return "_"
	}
	return k
}

// otherKind says a value of have is none of want: both known, and somewhere of two kinds.
func otherKind(have, want string) bool {
	h, w := inKind(have), inKind(want)
	if h == "" || w == "" {
		return false
	}
	return apart(h, w)
}

func apart(h, w string) bool {
	if h == "_" || w == "_" || h == w || h == "int" && w == core.NumType {
		return false
	}
	hk, hx, hm := core.MapTypes(h)
	wk, wx, wm := core.MapTypes(w)
	if hm && wm {
		return apart(hk, wk) || apart(hx, wx)
	}
	if he, we := core.ArrayElem(h), core.ArrayElem(w); he != "" && we != "" {
		return apart(he, we)
	}
	return true
}

// objectsApart says that somewhere in the two a host's object is wanted or held and what is held is none of the set wanted, by the verifier's own relation (Agrees, W5): `Array(bytes.Reader)` given a table of strings.Readers.
func objectsApart(tg *emit.Target, have, want string) bool {
	have, want = held(tg.UnfoldType("", have)), held(tg.UnfoldType("", want))
	hk, hx, hm := core.MapTypes(have)
	wk, wx, wm := core.MapTypes(want)
	if hm && wm {
		return objectsApart(tg, hk, wk) || objectsApart(tg, hx, wx)
	}
	if he, we := core.ArrayElem(have), core.ArrayElem(want); he != "" && we != "" {
		return objectsApart(tg, he, we)
	}
	_, _, h := tg.HostDiagonal(have)
	_, _, w := tg.HostDiagonal(want)
	return (h || w) && have != "" && want != "" && want != "any" && !tg.Agrees(have, want)
}

// PlantHeaderTakesAnyObject gives a definition an object of whatever set the host made it at, as before (TestAHeadersSetIsAskedOfAnObject).
var PlantHeaderTakesAnyObject bool

// kindShown is a type's kind as a program writes it.
func kindShown(ty string) string { return core.ShowSet(inKind(ty)) }

// checkSorts decides the claims of sorts, and asks each operation on a table or a map its own.
func checkSorts(tg *emit.Target, f *Func, claims []sortClaim) error {
	if PlantInnerKindsUnasked {
		return nil
	}
	for _, c := range claims {
		if int(c.v) < len(f.Types) && otherKind(f.Types[c.v], tg.UnfoldType("", c.ty)) {
			if c.made != "" {
				return fmt.Errorf("%s: this table is made of %s, and its elements are in %s: make it of a value of that set", f.at(&Stmt{Line: c.line}), c.made, kindShown(core.ArrayElem(held(f.Types[c.v]))))
			}
			return fmt.Errorf("%s: %s is %s, but %s is required here", f.at(&Stmt{Line: c.line}), c.said, kindShown(f.Types[c.v]), kindShown(tg.UnfoldType("", c.ty)))
		}
		if int(c.v) < len(f.Types) && c.made == "" && !PlantHeaderTakesAnyObject && objectsApart(tg, f.Types[c.v], c.ty) {
			return fmt.Errorf("%s: %s is %s, but %s is required here", f.at(&Stmt{Line: c.line}), c.said, core.ShowSet(held(f.Types[c.v])), core.ShowSet(c.ty))
		}
	}
	var err error
	var region func(r *Region)
	region = func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if err == nil {
				err = f.asksKinds(s)
			}
			for _, sub := range s.Sub {
				region(sub)
			}
		}
	}
	region(f.Body)
	return err
}

// asksKinds asks one operation on a table or a map that what it takes is of the kinds the table or the map holds.
func (f *Func) asksKinds(s *Stmt) error {
	ask := func(v V, want, what, of string) error {
		if !otherKind(f.Types[v], want) {
			return nil
		}
		return fmt.Errorf("%s: %s is %s, and %s %s", f.at(s), what, kindShown(f.Types[v]), of, kindShown(want))
	}
	const keys, values = "every key of this map is in", "every value of this map is in"
	switch s.Op {
	case OIndex, OSet:
		if len(s.Args) < 2 {
			return nil
		}
		if err := ask(s.Args[1], "int", "an index", "a table's index is in"); err != nil {
			return err
		}
		if el := core.ArrayElem(held(f.Types[s.Args[0]])); s.Op == OSet && len(s.Args) == 3 && el != "" {
			return ask(s.Args[2], el, "the value stored", "every element of this table is in")
		}
	case ORead, OInsert:
		k, x, ok := core.MapTypes(held(f.Types[s.Args[0]]))
		if !ok || len(s.Args) < 2 {
			return nil
		}
		if err := ask(s.Args[1], k, "a key", keys); err != nil {
			return err
		}
		if s.Op == OInsert && len(s.Args) == 3 {
			return ask(s.Args[2], x, "a value", values)
		}
	case OMap:
		k, x, ok := core.MapTypes(held(f.Types[s.Res[0]]))
		if !ok {
			return nil
		}
		for j := 0; j+1 < len(s.Args); j += 2 {
			if err := ask(s.Args[j], k, "a key", keys); err != nil {
				return err
			}
			if err := ask(s.Args[j+1], x, "a value", values); err != nil {
				return err
			}
		}
	}
	return nil
}

// PlantInnerKindsUnasked asks nothing of the kind of what a table or a map holds, as before (TestWhatATableHoldsIsOfOneKind).
var PlantInnerKindsUnasked bool
