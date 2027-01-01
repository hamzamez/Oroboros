package ir

import (
	"fmt"
	"math/big"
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
	end  *End   // the claim's, where the typing answers it
	zero bool   // v is a buffer made of 0.0, said so by its making and by no program
}

// OwesSortFor claims that v is of ty's kind, decided once v is typed, of a claim whose end is x, written where v's type is found to be of ty's kind at every depth.
func (b *Builder) OwesSortFor(v V, ty, said string, line int32, x *End) {
	b.sorts = append(b.sorts, sortClaim{v, ty, said, line, "", x, false})
}

// SortsOwed is how many claims of sorts there are, and MadeOfZeros says of those after the first n that they are a table's making and not a program's claim.
func (b *Builder) SortsOwed() int { return len(b.sorts) }

func (b *Builder) MadeOfZeros(n int) {
	for i := n; i < len(b.sorts); i++ {
		b.sorts[i].zero = true
	}
}

// Written is a body as it was written, before what nothing reads is gone: nil where it asks nothing of any kind.
func (b *Builder) Written(params []V, body *Region) *Func {
	if PlantKindsOfTheReadAlone || len(b.sorts) == 0 && len(kindsAsked(body)) == 0 {
		return nil
	}
	return &Func{Params: params, Body: cloneRegion(body), Process: b.Process, makes: b.sorts}
}

// kindsAsked are the operations on a table or a map that body has, each by what it answers.
func kindsAsked(body *Region) map[V]bool {
	on := map[V]bool{}
	(&Func{Body: body}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; len(s.Res) > 0 && (s.Op == OIndex || s.Op == OSet || s.Op == ORead || s.Op == OInsert) {
				on[s.Res[0]] = true
			}
		}
	})
	return on
}

// KindsOfTheGone asks what was written its kinds, where part of what asks one is gone from f: a store of a text in a table of integers that nothing reads is as wrong as one that is read, and a table
// given to a header's set is claimed in it though the definition reads its length alone (TestWhatATableHoldsIsOfOneKind).
func (b *Builder) KindsOfTheGone(f, was *Func) error {
	if was == nil {
		return nil
	}
	left := kindsAsked(f.Body)
	gone := false
	for v := range kindsAsked(was.Body) {
		gone = gone || !left[v]
	}
	claims := make([]sortClaim, len(b.sorts))
	for i, c := range b.sorts {
		gone = gone || int(c.v) < len(f.Types) && f.Types[c.v] == ""
		claims[i] = c
		if c.end != nil { // whose answer is the body's that is left
			claims[i].end = &End{}
		}
	}
	if !gone {
		return nil
	}
	was.Name, was.Types = f.Name, make([]string, b.l.nv)
	typeFunc(b.tg, was, b.decl, b.declared())
	includeIntegers(b.tg, was, b.decl, b.declared())
	for promote(b.tg, was, Options{Decided: true}) {
		typeFunc(b.tg, was, b.decl, b.declared())
	}
	return checkSorts(b.tg, was, claims)
}

// PlantDefaultIsAFact holds a table to the integers that its elements are by default, as before (TestATableIsOfWhatItWasMadeOf).
var PlantDefaultIsAFact bool

// PlantKindsOfTheReadAlone asks nothing of the kind of what nothing reads, as before (TestWhatATableHoldsIsOfOneKind).
var PlantKindsOfTheReadAlone bool

// PlantZerosClaimedTwice holds a table made of 0.0 to numbers after the host wrote in it (TestATableOfZerosIsGivenToBeFilled).
var PlantZerosClaimedTwice bool

// Asked is the values whose kind is asked, for Prune. PlantAskedOfTheGone keeps none of them (TestABodyThatMakesAnElementIsProvenAtItsSet).
func (b *Builder) Asked() (vs []V) {
	for _, c := range b.sorts {
		if !PlantAskedOfTheGone {
			vs = append(vs, c.v)
		}
	}
	return vs
}

var PlantAskedOfTheGone bool

// OwesElement claims that v, a buffer made of a zero, holds values of the zero's set: a fresh buffer is the host's zeroed memory, and where a text or a truth value was
// stored in one made of 0, what was never written read as that kind's zero, "" where the program says 0 (zeros-2026-12-23). PlantZerosOfAnyKind.
func (b *Builder) OwesElement(v V, el, made string, line int32) {
	if !PlantZerosOfAnyKind {
		b.sorts = append(b.sorts, sortClaim{v, "array " + el, "", line, made, nil, false})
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
	if ps := productParts(ty); ps != nil && !PlantProductKindUnasked { // a row of a table or a map's value: its numbers of a row, each of its kind
		ks := make([]string, len(ps))
		for i, p := range ps {
			if ks[i] = inKind(p); ks[i] == "" { // a set whose own parts are not known here, of one place or of several
				return ""
			}
		}
		if len(ks) == 1 {
			return ks[0]
		}
		return "prod(" + strings.Join(ks, ", ") + ")"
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

// productParts are a product's or a record's parts, each itself in parts, nil for another set.
func productParts(ty string) (out []string) {
	ts := core.ProdTypes(ty)
	if core.IsRecord(ty) {
		_, ts = core.RecordFields(ty)
	}
	for _, t := range ts {
		if ps := productParts(t); ps != nil {
			out = append(out, ps...)
		} else {
			out = append(out, t)
		}
	}
	return out
}

// PlantProductKindUnasked asks nothing of the kinds of a map's records and pairs, as before (TestAMapsRecordsAreOfTheirKinds).
var PlantProductKindUnasked bool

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
	if hp, wp := core.ProdTypes(h), core.ProdTypes(w); len(hp) == len(wp) && hp != nil {
		for i := range hp {
			if apart(hp[i], wp[i]) {
				return true
			}
		}
		return false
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
	return targetTells(tg, have, want) && have != "" && want != "" && want != "any" && !tg.Agrees(have, want)
}

// targetTells says how two sets lie is the target's to say, by what it declares of them: one of the two is the host's own, or both are kinds of handle.
func targetTells(tg *emit.Target, have, want string) bool {
	_, _, h := tg.HostDiagonal(have)
	_, _, w := tg.HostDiagonal(want)
	return h || w || tg.HandleKind(have) && tg.HandleKind(want) && !PlantHandlesOrderUnasked
}

// PlantHandlesOrderUnasked asks the target of two kinds of handle nothing, as before: a HANDLE out of a record, given where whatever can be waited for is, was found neither apart nor held, and a claim was asked of nobody (TestAHandleOfARecordIsOfAWiderKind).
var PlantHandlesOrderUnasked bool

// kindHeld says a value of have is of want's kind, at every depth: what is not apart is not yet of it, where one of the two is not known.
func kindHeld(tg *emit.Target, have, want string) bool {
	if want == "any" || tg.IsEmptyInterface(want) {
		return true
	}
	have, want = held(tg.UnfoldType("", have)), held(tg.UnfoldType("", want))
	if want == "" || want == "any" || tg.IsEmptyInterface(want) {
		return true
	}
	hk, hx, hm := core.MapTypes(have)
	wk, wx, wm := core.MapTypes(want)
	if hm && wm {
		return kindHeld(tg, hk, wk) && kindHeld(tg, hx, wx)
	}
	if he, we := core.ArrayElem(have), core.ArrayElem(want); he != "" && we != "" {
		return kindHeld(tg, he, we)
	}
	if hp, wp := productParts(have), productParts(want); wp != nil {
		if hp == nil {
			hp = []string{have}
		}
		if len(hp) != len(wp) {
			return false
		}
		for i := range hp {
			if !kindHeld(tg, hp[i], wp[i]) {
				return false
			}
		}
		return !PlantProductKindUnasked
	}
	if targetTells(tg, have, want) {
		return !PlantHeaderTakesAnyObject && tg.Agrees(have, want)
	}
	hi, wi := inKind(have), inKind(want)
	return hi != "" && wi != "" && !apart(hi, wi) || have != "" && have == want
}

// PlantHeaderTakesAnyObject gives a definition an object of whatever set the host made it at, as before (TestAHeadersSetIsAskedOfAnObject).
var PlantHeaderTakesAnyObject bool

// PlantHostEntrySaidByKind says of an entry the host wrote that its set is another, and not how it is read (TestWhatATableForCIsToldToWrite).
var PlantHostEntrySaidByKind bool

// kindShown is a type's kind as a program writes it.
func kindShown(ty string) string {
	if k := inKind(ty); !strings.Contains(k, "prod(") {
		return core.ShowSet(k)
	}
	return core.ShowSet(held(ty)) // a product by its own parts, a record by its labels
}

// checkSorts decides the claims of sorts, and asks each operation on a table or a map its own.
func checkSorts(tg *emit.Target, f *Func, claims []sortClaim) error {
	if PlantInnerKindsUnasked {
		return nil
	}
	var whole func(V) bool
	for _, c := range claims {
		// A NUMBER GIVEN WHERE AN INTEGER IS WANTED, of a type found by its uses: the digits a decimal is read from are added to by
		// numbers, and are integers by the grid of what is stored in them, 1's, which the numbers' pass finds. PlantFractionAsInteger.
		if int(c.v) < len(f.Types) && c.end != nil && inKind(f.Types[c.v]) == core.NumType && inKind(tg.UnfoldType("", c.ty)) == "int" {
			if whole == nil {
				whole = integers(tg, f)
			}
			if PlantFractionAsInteger || whole(c.v) {
				c.end.done()
				continue
			}
		}
		// and an integer where a number is: it is one, and the inclusion of it stands where the number is handed on (includeIntegers)
		if u := tg.UnfoldType("", c.ty); int(c.v) < len(f.Types) && inKind(f.Types[c.v]) == "int" && (core.IsF64Set(u) || tg.IsHostDouble(u) && tg.OwedAt(u) == "") && !PlantCallsIntegerLeft {
			if c.end != nil {
				c.end.done()
			}
			continue
		}
		if int(c.v) < len(f.Types) && otherKind(f.Types[c.v], tg.UnfoldType("", c.ty)) {
			if c.made != "" {
				return fmt.Errorf("%s: this table is made of %s, and its elements are in %s: make it of a value of that set", f.at(&Stmt{Line: c.line}), c.made, kindShown(core.ArrayElem(held(f.Types[c.v]))))
			}
			return fmt.Errorf("%s: %s is %s, but %s is required here", f.at(&Stmt{Line: c.line}), c.said, kindShown(f.Types[c.v]), kindShown(tg.UnfoldType("", c.ty)))
		}
		if int(c.v) < len(f.Types) && c.made == "" && !PlantHeaderTakesAnyObject && objectsApart(tg, f.Types[c.v], c.ty) &&
			!(c.zero && tg.IsHostDouble(core.ArrayElem(held(f.Types[c.v]))) && !PlantZerosClaimedTwice) {
			if tg.IsHostDouble(f.Types[c.v]) && core.IsF64Set(tg.UnfoldType("", c.ty)) && !PlantHostEntrySaidByKind { // an entry of a table the host fills, whose set is known once the table is typed (the book's finding 419)
				return fmt.Errorf("%s: %s is the host's %s, which may be NaN or an infinity and is no number until it is read as one: `num.of_double` of the entry, or `num.numbers` of the whole table, each an Option (ADR 0322)",
					f.at(&Stmt{Line: c.line}), c.said, core.ShowSet(f.Types[c.v]))
			}
			return fmt.Errorf("%s: %s is %s, but %s is required here%s", f.at(&Stmt{Line: c.line}), c.said, core.ShowSet(held(f.Types[c.v])), core.ShowSet(c.ty),
				wholeForFloats(tg, f, c.v, f.Types[c.v], c.ty, strings.TrimSpace(c.said[strings.LastIndex(c.said, ": ")+1:])))
		}
		if c.end != nil && int(c.v) < len(f.Types) && kindHeld(tg, f.Types[c.v], c.ty) {
			c.end.done()
		}
	}
	var err error
	var region func(r *Region)
	region = func(r *Region) {
		if r == nil {
			return
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if err == nil {
				err = f.asksKinds(s)
			}
			if err == nil && s.Op == OCall {
				err = writesNumbers(tg, f, s)
			}
			for _, sub := range s.Sub {
				region(sub)
			}
		}
		if !PlantArmsKindsUnasked {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	return err
}

// PlantArmsKindsUnasked asks nothing of the kinds in an arm that ends a loop's turn, as before (TestAKindIsAskedInALoopsArm).
var PlantArmsKindsUnasked bool

// PlantFractionAsInteger takes a number for an integer wherever its type was found by the decision and not by the staging, as before
// (TestANumberIsNoInteger).
var PlantFractionAsInteger bool

// integers says which of f's numbers are held at the grid of 1, by the numbers' own pass on a copy: its fixed point is of the whole function.
func integers(tg *emit.Target, f *Func) func(V) bool {
	g := f.Clone()
	n := &numbers{tg: tg, f: g, den: map[V]*big.Int{}, inf: map[V]bool{}, dn: map[V]V{}, konstOf: map[V]int64{}}
	n.quotients()
	g.Results = nil // whose grids are asked in their place
	if n.err != nil || n.scales() != nil {
		return func(V) bool { return false }
	}
	return func(v V) bool { return !n.inf[v] && n.sc(v).Cmp(bigOne) == 0 }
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

// writesNumbers refuses a table of the program's numbers where the host writes its own floats, NaN and the infinities among them: whoever holds the table would go on reading numbers (ADR 0322 item 3). One that leaves in it what was there,
// `x'[p] ∈ elems(x)`, as a sort does, writes no other.
func writesNumbers(tg *emit.Target, f *Func, s *Stmt) error {
	p := tg.Prims.At(s.Name)
	for j, a := range s.Args {
		e := core.ArrayElem(unbuffer(f.Types[a]))
		if PlantHostWritesNumbers || writesOf(tg, p, j) == "" || !core.IsF64Set(e) && e != core.NumType {
			continue
		}
		set, x := core.ShowSet(core.BufferElem(p.Args[j])), "it"
		if j < len(p.Names) {
			x = core.ShowName(p.Names[j])
		}
		return fmt.Errorf("%s: %s writes what is in %s's set, NaN and the infinities too, in %s, and the table given there is of numbers to whoever gave it: say `Array(%s)` where it comes in, and read each number of it by `num.of_double`, or all of them by `num.numbers` (ADR 0322)",
			f.at(s), core.ShowName(s.Name), set, x, set)
	}
	return nil
}

// PlantHostWritesNumbers lets the host write its floats in a table of numbers (TestCWritesNoTableOfNumbers).
var PlantHostWritesNumbers bool
