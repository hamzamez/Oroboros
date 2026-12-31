package ir

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A VALUE OF ONE KIND WHERE ANOTHER IS TAKEN IS SAID IN THE PROGRAM'S WORDS, WHEREVER IT IS (entrykind-2026-12-24).
//
// The evaluator asks it of what it knows the kind of as it stages. What is read out of a table that was made, stored in and joined has its type from the IR's typing alone, and `line[i] < line[j]`, two texts,
// reached the verifier, which refused it as a fault of the compiler's. The verifier's W5 knows every place a value flows into, so its rule is asked here first, of the function as it was staged, and what it
// finds between two of the language's kinds is the program's: a text, a truth value, a number, a table, a map.

// PlantKindsLeftToTheVerifier leaves such a value to the verifier, as before (TestAnEntryIsOfItsTablesKind).
var PlantKindsLeftToTheVerifier bool

// PlantLiteralLeftToTheVerifier leaves a literal of another kind than its value's to it, which a proof does not ask (TestABodyThatMakesAnElementIsProvenAtItsSet).
var PlantLiteralLeftToTheVerifier bool

// wholeForFloats says what to write where a table of whole numbers, t as the program names it, is given for the host's floats, "" of any other two (the book's finding 421).
func wholeForFloats(tg *emit.Target, f *Func, x V, got, want, t string) string {
	e := core.ArrayElem(unbuffer(want))
	if !tg.IsHostDouble(e) || valueKind(core.ArrayElem(unbuffer(got))) != "integer" || PlantWholeTableUntold {
		return ""
	}
	how := ": it is held as whole numbers, which is what the program stores in it or compares it with, and "
	written := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for j, a := range r.Stmts[i].Args {
				written = written || a == x && r.Stmts[i].Op == OCall && writesOf(tg, tg.Prims.At(r.Stmts[i].Name), j) != ""
			}
		}
	})
	if written {
		return how + "the host writes its own floats there, each a number once `num.of_double` has read it"
	}
	set := "F64"
	if _, bytes := tg.CElem(e); bytes == 4 {
		set = "num.F32"
	}
	if strings.Contains(t, " ") { // no name of a program's
		t = "t"
	}
	return how + fmt.Sprintf("a table of them as the host's floats is `array { round(%s, %s[i]) : i ∈ 0..len(%s) - 1 }`", set, t, t)
}

// PlantWholeTableUntold says of a table of integers given where the host reads floats its set alone (TestWhatATableForCIsToldToWrite).
var PlantWholeTableUntold bool

func checkKinds(tg *emit.Target, f *Func, proof bool) error {
	if PlantKindsLeftToTheVerifier {
		return nil
	}
	var err error
	v := &verifier{tg: tg, p: &Program{Target: tg.Name, Stage: StageA, Funcs: []*Func{f}}, f: f, add: func(string, ...any) {}}
	v.wrong = func(x V, want, where string) {
		got := v.ty(x)
		if g, w := valueKind(got), valueKind(want); err != nil || g == "" || w == "" || g == w || g == core.F64Name || w == core.F64Name {
			return
		}
		// a proof's table of numbers past the word has entries of the sort that holds them, on windows a table of digits (sortOf), and in a program each is a number again before this is asked. A table of numbers that is added to is one at
		// every set a definition is given, and refused where the program is compiled. PlantDigitsAreATable.
		if proof && tg.BigRepr == "limbs" && got == "array int" && valueKind(want) == "integer" && !PlantDigitsAreATable {
			return
		}
		said, more := core.ShowSet(want), ""
		if valueKind(want) == "integer" {
			said = "a number"
			if valueKind(got) == "string" && v.cur != nil && v.cur.Op.IsCmp() && v.cur.Op != OEq && v.cur.Op != ONe {
				more = ": the order of texts is `order.compare_strings(s, t) < 0`, with `use order`"
			}
		}
		if how := wholeForFloats(tg, f, x, got, want, f.said(x, v.def)); how != "" {
			more = how
		}
		err = fmt.Errorf("%s: in %s: %s is %s, but %s is required here%s", f.at(v.cur), f.takes(v.cur, x, where), f.said(x, v.def), setSaid(got), said, more)
	}
	for _, ys := range v.regions() {
		for j, y := range ys {
			if j < len(f.Results) {
				v.cur = nil
				v.flowDeclared(y, f.Results[j], "the function's result")
			}
		}
	}
	// A TEXT IS NO TABLE (state.md §3): its length and its indexing are not in the language, and a host's own answer to them is another on each target, bytes on Go and UTF-16's units on JavaScript
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			// a literal where a loop or a choice hands on a value of another kind, whose type the literal's value is given: `loop x = t[0] { … -> again(6) }`, t of texts
			if lk := v.litKind(s); lk != "" && err == nil && !PlantLiteralLeftToTheVerifier {
				err = fmt.Errorf("%s: %s is %s, but %s is required here", f.at(s), s.Lit, setSaid(map[string]string{"integer": "int"}[lk]+strings.TrimPrefix(lk, "integer")), setSaid(v.ty(s.Res[0])))
			}
			if (s.Op == OLen || s.Op == OIndex) && len(s.Args) > 0 && valueKind(v.ty(s.Args[0])) == "string" && err == nil && !s.FromTerm {
				what := map[Op]string{OLen: "len(…)", OIndex: "an index"}[s.Op]
				err = fmt.Errorf("%s: %s is a table's, and %s is a String, a text, the free monoid over Unicode scalars, not a table: its length and its indexing are not in the language: utf8_encode gives its bytes "+
					"(docs/spec/strings.md)", f.at(s), what, f.said(s.Args[0], v.def))
			}
		}
	})
	return err
}

// PlantDigitsAreATable refuses a proof that computes with an entry of a table of numbers past the word, on windows (TestAMessageHoldsATableOfNumbersPastTheWord).
var PlantDigitsAreATable bool

// setSaid is a set as a program writes it, the integers with no end stated Int.
func setSaid(ty string) string {
	if valueKind(ty) == "integer" {
		return "Int"
	}
	return strings.ReplaceAll(core.ShowSet(ty), "(..)", "(Int)")
}

// takes says the place x flows into.
func (f *Func) takes(s *Stmt, x V, where string) string {
	if s == nil {
		return where
	}
	k := 0
	for i, a := range s.Args {
		if a == x {
			k = i + 1
			break
		}
	}
	sign := map[Op]string{OAdd: "+", OSub: "-", OMul: "*", ODiv: "/", ORem: "%", OMod: "mod", OLt: "<", OLe: "<=", OGt: ">", OGe: ">=", OEq: "==", ONe: "!=", ONeg: "-"}[s.Op]
	switch {
	case s.Op == OCall && k > 0:
		return fmt.Sprintf("argument %d of %s", k, core.ShowName(s.Name))
	case sign != "" && k > 0:
		return fmt.Sprintf("argument %d of `%s`", k, sign)
	case s.Op == OIndex && k == 2:
		return "an index"
	case s.Op == OSet && k == 3:
		return "a store"
	}
	return "a " + s.Op.String()
}

// said names a value for a message: a parameter by its name, a constant by its text, an entry by its table and index.
func (f *Func) said(x V, def map[V]*Stmt) string {
	for i, p := range f.Params {
		if p == x && i < len(f.ParamNames) {
			return f.ParamNames[i]
		}
	}
	s := def[x]
	switch {
	case s == nil:
		return "a value"
	case s.Binder != "":
		return s.Binder
	case s.Op == OConst && s.Lit != nil:
		if s.Lit.Kind == core.KStr {
			return strconv.Quote(s.Lit.Str)
		}
		return core.ShowTerm(s.Lit)
	case s.Op == OIndex && len(s.Args) == 2:
		if t := f.said(s.Args[0], def); t != "a value" {
			return t + "[" + f.said(s.Args[1], def) + "]"
		}
		return "an entry of a table"
	case s.Src != nil:
		return core.ShowTerm(s.Src)
	}
	return "a value"
}
