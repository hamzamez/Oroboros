package core

import (
	"fmt"
	"strings"
)

// A HOST WRITING A CELL (spec/local.md §5, §6).
//
// An out-parameter is a result: f : X × Ref T → R that writes its cell and keeps
// no address is, observably, X × T → R × T, because a cell the compiler owns is
// unaliased. Inside the call the cell is a REFERENCE, the address of a fresh
// copy of its value, and after it the cell holds what the copy holds:
//
//	S⟦(f a… c …)⟧ = let r = (#ref c) in let y = (f a… r …) in let c = (#deref r) in (y, state)
//
// `#ref` and `#deref` are impure, so the effect discipline (ADR 0010) keeps them
// on either side of the call. The reference is an ordinary argument, so it
// passes unchanged through a fallible declaration's retraction, a variadic
// call's list and Go's box; after the call the cell is a loop variable again.
//
// `(out τ)` at a cell parameter is a cell for that one call, holding τ's zero,
// `(#fresh "τ")`, and the call's value is the cells' values, then the declared
// result's components: the order a buffer's write-borrow returns.

// RefName, FreshName and DerefName are the reference's introductions and its
// elimination: (#ref v) a reference to a fresh copy of v, (#fresh "τ") one to
// τ's zero, and (#deref r) the value it holds. The language's, injected into
// every target, impure, and out of a program's reach.
const (
	RefName   = "#ref"
	FreshName = "#fresh"
	DerefName = "#deref"
	// StoreRefName writes through a reference, (#store-ref r v), its value
	// the unit: a cell a λ the host applies during a call writes, threaded in
	// the host's order as a reference to a fresh copy (ADR 0143, Theorem T₁;
	// ADR 0048's form, the λ the writer).
	StoreRefName = "#store-ref"
	// OutName is the sugar's, `out T` as an argument, recognized only at a cell parameter, and out of a program's reach as the others are: named
	// `out`, it was also what a program's `out(b)` is read as, and a definition `fn out(b) { … }` was passed by, each call of it doing nothing and nothing
	// said (base64-2026-12-19).
	OutName = "#out"
)

// PlantOutIsAWord reads `out T` as an application of the name `out` (TestAProgramsOutIsItsOwn).
var PlantOutIsAWord bool

// outName is the reader's: the sugar's name.
func outName() string {
	if PlantOutIsAWord {
		return "out"
	}
	return OutName
}

// IsOut reports the sugar's name.
func IsOut(n string) bool { return n == outName() }

// CellDecl is what a declaration says about its cell parameters: their
// indices, the index its variadic list of cells starts at (-1 when none), and
// its declared result's arity, which (out τ) spreads after the cells.
type CellDecl struct {
	Params []int
	List   int
	Arity  int
	// CTypes are the cell parameters' C type names where the type has a C
	// layout (llvm.md §6b), and Records their record sets: such a cell holds
	// its record's leaves. Both "" for any other cell.
	CTypes, Records []string
	// Sets are the scalar cell parameters' element sets, a range such as a
	// DWORD's 0..2^32-1, "" for any other cell: a program's cell passed there
	// owes its value's membership (translateCall).
	Sets []string
	// Outs are a C declaration's out-results (ADR 0131): cell parameters after
	// its NArgs − len(Outs) declared ones, each of the set in OutSets, which a
	// caller omits; the translation fills each with `out T`.
	Outs    []int
	OutSets []string
	NArgs   int
	// Lens are the determined lengths of the struct cells' table fields (ADR
	// 0136 item 1): each leaf's length is claimed in its field's C type.
	Lens []LenClaim
	// Kept are the struct cells the host keeps past the call (ADR 0191, core/keptstruct.go),
	// with each one's C type: no reference is made there, the cell's slot is passed.
	Kept      []int
	KeptTypes []string
	// KeptRecords are the records those types are.
	KeptRecords []string
}

// LenClaim is a determined length, `= len(m)`: the struct cell at argument
// Param, its table leaf Leaf, and the C type Set its length is claimed in.
type LenClaim struct {
	Param, Leaf int
	Set         string
}

// GivenName is the claim `x ↦ _` as a declaration's `ensure` holds it, (#given x):
// the call gives the memory of its result x, which no other name has (ADR 0191). In its `where`, the call takes the memory of its parameter x,
// {x ↦ _} f {emp}: whoever calls it has it no more.
//
// `ensure k ↦ x`, (#given k x), says what k holds: k is new, and x, a parameter's memory, is out until the call that takes k (ADR 0292 item 1).
const GivenName = "#given"

// Given reads a claim of GivenName: of whose memory it is, and what it holds, "" where `↦ _` says nothing of that.
func Given(t *Term) (x, holds string, ok bool) {
	if t == nil || t.Kind != KApp || len(t.Kids) < 2 || len(t.Kids) > 3 || t.Kids[0].Kind != KName || t.Kids[0].Name != GivenName {
		return "", "", false
	}
	if len(t.Kids) == 3 {
		holds = t.Kids[2].Name
	}
	return t.Kids[1].Name, holds, true
}

// GivenPart reads such a claim of a part of a struct, `t.id ↦ _`: the struct's name, the part's path, and what it holds.
func GivenPart(t *Term) (x string, path []string, holds string, ok bool) {
	if _, holds, ok = Given(t); !ok {
		return "", nil, "", false
	}
	of := t.Kids[1]
	if x, l, dotted := strings.Cut(of.Name, "."); of.Kind == KName && dotted { // a parameter's name has no dot
		return x, strings.Split(l, "."), holds, true
	}
	for of.Kind == KApp && len(of.Kids) == 3 && of.Kids[0].Kind == KName && of.Kids[0].Name == GetName {
		path, of = append([]string{of.Kids[1].Str}, path...), of.Kids[2]
	}
	if of.Kind != KName || len(path) == 0 {
		return "", nil, "", false
	}
	return of.Name, path, holds, true
}

// FixedLen is the set an inline array's length is claimed in, {n} (ADR 0136
// item 3), and fixedLen reads it back.
func FixedLen(n int64) string { return fmt.Sprintf("int %d %d", n, n) }

func fixedLen(set string) (int64, bool) {
	lo, hi, ok := IntRange(set)
	return lo, ok && lo == hi && lo > 0
}

// inlineAt reports whether the struct cell at argument i holds an inline array.
func (d CellDecl) inlineAt(i int) bool {
	for _, l := range d.Lens {
		if _, fixed := fixedLen(l.Set); fixed && l.Param == i {
			return true
		}
	}
	return false
}

// CellDeclTerm is the form a target hands the loader, (cells ARITY LIST i…).
func CellDeclTerm(d CellDecl) *Term {
	kids := []*Term{Name("cells"), Int(int64(d.Arity)), Int(int64(d.List))}
	for _, i := range d.Params {
		kids = append(kids, Int(int64(i)))
	}
	for i := range d.CTypes {
		kids = append(kids, Str(d.CTypes[i]), Str(d.Records[i]), Str(d.Sets[i]))
	}
	if len(d.Outs) > 0 {
		outs := []*Term{Name("outs"), Int(int64(d.NArgs))}
		for j, i := range d.Outs {
			outs = append(outs, Int(int64(i)), Str(d.OutSets[j]))
		}
		kids = append(kids, &Term{Kind: KApp, Kids: outs})
	}
	if len(d.Lens) > 0 {
		lens := []*Term{Name("lens")}
		for _, l := range d.Lens {
			lens = append(lens, Int(int64(l.Param)), Int(int64(l.Leaf)), Str(l.Set))
		}
		kids = append(kids, &Term{Kind: KApp, Kids: lens})
	}
	if len(d.Kept) > 0 {
		kept := []*Term{Name("kept")}
		for j, i := range d.Kept {
			kept = append(kept, Int(int64(i)), Str(d.KeptTypes[j]), Str(d.KeptRecords[j]))
		}
		kids = append(kids, &Term{Kind: KApp, Kids: kept})
	}
	return &Term{Kind: KApp, Kids: kids}
}

func readCellDecl(t *Term) (CellDecl, error) {
	if t == nil || t.Kind != KApp || len(t.Kids) < 3 {
		return CellDecl{}, fmt.Errorf("a cells form is (cells ARITY LIST i…), got %s", t)
	}
	var ints []int
	var strs []string
	var outs, lens, keptT *Term
	for _, k := range t.Kids[1:] {
		switch {
		case k.Kind == KApp && len(k.Kids) >= 2 && k.Kids[0].Kind == KName && k.Kids[0].Name == "outs":
			outs = k
		case k.Kind == KApp && len(k.Kids) >= 1 && k.Kids[0].Kind == KName && k.Kids[0].Name == "lens":
			lens = k
		case k.Kind == KApp && len(k.Kids) >= 1 && k.Kids[0].Kind == KName && k.Kids[0].Name == "kept":
			keptT = k
		case k.Kind == KStr:
			strs = append(strs, k.Str)
		case k.Kind == KInt && strs == nil:
			ints = append(ints, int(k.Int))
		default:
			return CellDecl{}, fmt.Errorf("a cells form is (cells ARITY LIST i… \"C\" \"R\" \"S\"…), got %s", t)
		}
	}
	d := CellDecl{Arity: ints[0], List: ints[1], Params: ints[2:]}
	for i := 0; i+2 < len(strs); i += 3 {
		d.CTypes, d.Records, d.Sets = append(d.CTypes, strs[i]), append(d.Records, strs[i+1]), append(d.Sets, strs[i+2])
	}
	if outs != nil {
		d.NArgs = int(outs.Kids[1].Int)
		for j := 2; j+1 < len(outs.Kids); j += 2 {
			d.Outs, d.OutSets = append(d.Outs, int(outs.Kids[j].Int)), append(d.OutSets, outs.Kids[j+1].Str)
		}
	}
	if keptT != nil {
		for j := 1; j+2 < len(keptT.Kids); j += 3 {
			d.Kept, d.KeptTypes = append(d.Kept, int(keptT.Kids[j].Int)), append(d.KeptTypes, keptT.Kids[j+1].Str)
			d.KeptRecords = append(d.KeptRecords, keptT.Kids[j+2].Str)
		}
	}
	if lens != nil {
		for j := 1; j+2 < len(lens.Kids); j += 3 {
			d.Lens = append(d.Lens, LenClaim{Param: int(lens.Kids[j].Int), Leaf: int(lens.Kids[j+1].Int), Set: lens.Kids[j+2].Str})
		}
	}
	return d, nil
}

// at reports whether argument i of a call is a cell parameter.
func (d CellDecl) at(i int) bool {
	if d.List >= 0 && i >= d.List {
		return true
	}
	for _, p := range d.Params {
		if p == i {
			return true
		}
	}
	return false
}

// structAt is the C type with a layout the cell parameter at argument i
// holds, and its record set, or "".
func (d CellDecl) structAt(i int) (string, string) {
	for j, p := range d.Params {
		if p == i && j < len(d.CTypes) && d.CTypes[j] != "" {
			return d.CTypes[j], d.Records[j]
		}
	}
	return "", ""
}

// lenAt is the set the length of leaf j of the struct cell at argument i is
// claimed in, or "".
func (d CellDecl) lenAt(i, j int) string {
	for _, l := range d.Lens {
		if l.Param == i && l.Leaf == j {
			return l.Set
		}
	}
	return ""
}

// IsCStringList reports a set of tables whose elements are strings or tuples
// of strings: a list of C strings, `const char *` to s₁ 0 s₂ 0 … sₙ 0 0
// (ADR 0163), C's PCZZSTR. A tuple's components are flattened in order, so an
// open dialog's (description, pattern) pairs are d₁ 0 p₁ 0 … 0.
func IsCStringList(ty string) bool {
	e := ArrayElem(ty)
	if e == "string" {
		return true
	}
	cs, ok := ProdTypes(e), true
	if !ok || len(cs) == 0 {
		return false
	}
	for _, c := range cs {
		if c != "string" {
			return false
		}
	}
	return true
}

// A LIST OF C STRINGS IS A PREFIX CODE'S CONCATENATION (ADR 0163). Each part s
// of the list is encoded s·0, and {s·0 : s ∈ (Σ ∖ {0})⁺} is a prefix code:
// every codeword ends in its only NUL, and none begins with one. A prefix
// code generates a free submonoid (Berstel and Perrin), so the encoding
//
//	E(s₁, …, sₙ) = s₁·0 ⋯ sₙ·0,   then the table's own trailing 0
//
// is injective and a C reader decodes it from the left, stopping at the
// first empty part, the double NUL. So each part is claimed in ker ν ∩
// λ⁻¹(true), `nulfree(s) && s != ""`: an empty part would end the list
// early, and a NUL split a part in two. The empty list is the one NUL, which a
// reader reads as no part at all, NULL's meaning.
//
// cstringList is E(t) as a term, the J loop
//
//	loop i = 0, acc = "" { i < len(t) -> again(i + 1, acc ++ part(t[i]…)); else -> acc }
func (c *cellTr) cstringList(t *Term, lf leaf) *Term {
	// t is a projection of the cell, pure, so it is written where it is read:
	// a binder for it is shadowed by, or shadows, the cell's own threaded
	// name, and a residual's binders are named apart (ADR 0036)
	i, acc := c.fresh(), c.fresh()
	def := strings.Join(lf.path, ".")
	part := func(s *Term, at string) *Term {
		body := App(Name(ConcatName), s, Str("\x00"))
		if PlantCStringNulDropped {
			body = s
		}
		if PlantCStringPartUnclaimed {
			return body
		}
		body = &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(SaidClaim(def, at+` != ""`)), NotEmpty(s), body}}
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(SaidClaim(def, "nulfree("+at+")")), App(Name("nulfree"), s), body}}
	}
	var next *Term
	read := App(t, Name(i))
	if cs := ProdTypes(ArrayElem(lf.ty)); len(cs) > 0 {
		ps := make([]string, len(cs))
		val := Name(acc)
		for k := range cs {
			ps[k] = c.fresh()
			val = App(Name(ConcatName), val, part(Name(ps[k]), fmt.Sprintf("%s[i][%d]", def, k)))
		}
		next = App(read, Fn(ps, App(Name("again"), App(Name("+"), Name(i), Int(1)), val)))
	} else {
		// the element bound by a let, so each part's claim names it: a claim
		// on the projection itself is erased otherwise than the body is
		x := c.fresh()
		next = App(Fn([]string{x}, App(Name("again"), App(Name("+"), Name(i), Int(1)), App(Name(ConcatName), Name(acc), part(Name(x), def+"[i]")))), read)
	}
	body := App(Name("if"), App(Name("<"), Name(i), App(Name("len"), t)), next, Name(acc))
	return App(Name("loop"), Fn([]string{i, acc}, body), Int(0), Str(""))
}

// SaidClaim is a claim the compiler writes for a program's value, `of` and the claim as the program would write it, `lpstrFilter[i][0]
// != ""`: a value the compiler's own loop reads has no name the program wrote (the book's finding 313: it said `…`).
// PlantPartUnsaid writes `of` alone again (TestAListOfCStringsAtAConstantIsAConstant).
func SaidClaim(of, said string) string {
	if PlantPartUnsaid {
		return of
	}
	return of + SaidSep + said
}

// SaidSep separates a claim's `of` from what it says (SaidClaim).
const SaidSep = "\x1f"

// PlantPartUnsaid writes a list of C strings' claims without what they say.
var PlantPartUnsaid bool

// PlantCStringNulDropped encodes each part without its NUL: the parts run
// together into one, and SHFileOperationA deletes no file of the list.
var PlantCStringNulDropped bool

// PlantCStringPartUnclaimed encodes a list of C strings with no claim on its
// parts: an empty description then ends the open dialog's filter early.
var PlantCStringPartUnclaimed bool

// PlantOutsUnfilled leaves a C call's out-results for the caller to write, as
// before ADR 0131: GetClientRect(w) is then a call of too few arguments
// (TestAnOutParameterIsAResult).
var PlantOutsUnfilled bool

// OptionElem is X where ty is Option(X), or "".
func OptionElem(ty string) string {
	if strings.HasPrefix(ty, "option(") && strings.HasSuffix(ty, ")") {
		return ty[len("option(") : len(ty)-1]
	}
	return ""
}

// AN OPTION AT A POINTER FIELD IS A NICHE AT NULL (ADR 0164). Option(X) is
// 1 + X, and where X's C encoding is a pointer that is never NULL (a C
// string's bytes, s + 8; a handle, whose failure is NULL by its declaration's
// niche, ADR 0146) the encoding extends to 1 + X by none ↦ NULL: the section
// s(none) = NULL, s(some(x)) = x's pointer, and the retraction r(NULL) =
// none, r(p) = some(p), with r ∘ s = id exactly because NULL is no x's
// encoding. A `const char *` is never read back, so an Option(String) field
// takes s alone; a handle the host writes takes r after the call.
//
// The loader's primitives, a `#` keeping them from a program: the C string's
// bytes, NULL at a kind, and NULL's test at a kind (emit/layout.go).
const CStringBytesName = "#cstr-bytes"

// NullName is NULL typed at the kind k, `ptr` for a string's pointer.
func NullName(k string) string { return "#null:" + strings.ReplaceAll(k, ".", ":") }

// IsNullName is the test of a kind's value against NULL.
func IsNullName(k string) string { return "#null?:" + strings.ReplaceAll(k, ".", ":") }

// CLeafType is the set a struct cell's leaf holds in the region, its C value:
// for Option(X) the section's pointer, X for a kind and `ptr` for a string
// (ADR 0164); a list of C strings its String; any other leaf its record set.
func CLeafType(ty string) string {
	switch x := OptionElem(ty); {
	case x == "string":
		return "ptr"
	case x != "":
		return x
	case IsCStringList(ty):
		return "string"
	}
	return ty
}

// At reports whether argument i of a call is a cell parameter, StructAt its C type with a layout and its record, SetAt a scalar's set.
func (d CellDecl) At(i int) bool                  { return d.at(i) }
func (d CellDecl) StructAt(i int) (c, rec string) { return d.structAt(i) }
