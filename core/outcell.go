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
	// OutName is the sugar, recognized only at a cell parameter.
	OutName = "out"
)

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
// the call gives the memory of its result x, which no other name has (ADR 0191).
const GivenName = "#given"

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

// zeroRef is `out T` of a struct with an inline array: a reference to T's zero,
// its inline arrays tables of zeros the host's bytes are read back into, where
// any other struct's is its zeroed region alone (#fresh).
func (c *cellTr) zeroRef(d CellDecl, i int, st, rec string) *Term {
	ref := []*Term{Name(RefName), Str(st)}
	for j, lf := range recordLeaves("", rec, nil) {
		n, fixed := fixedLen(d.lenAt(i, j))
		switch {
		case fixed:
			k := c.fresh()
			ref = append(ref, App(Name("alloc"), App(Name("table"), Int(n), Fn([]string{k}, Int(0)))))
		case strings.HasPrefix(lf.ty, "int"):
			ref = append(ref, Int(0))
		case OptionElem(lf.ty) == "string":
			ref = append(ref, App(Name(NullName("ptr"))))
		case OptionElem(lf.ty) != "":
			ref = append(ref, App(Name(NullName(OptionElem(lf.ty)))))
		default:
			ref = append(ref, Name(AnyName))
		}
	}
	return &Term{Kind: KApp, Kids: ref}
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

// setAt is cell argument i's element set where it is a scalar's range, or "".
func (d CellDecl) setAt(i int) string {
	for j, p := range d.Params {
		if p == i && j < len(d.Sets) {
			return d.Sets[j]
		}
	}
	return ""
}

// cellCall reports a call of a declaration with cell parameters.
func (c *cellTr) cellCall(t *Term) (CellDecl, bool) {
	if t == nil || t.Kind != KApp || len(t.Kids) == 0 || t.Kids[0].Kind != KName {
		return CellDecl{}, false
	}
	d, ok := c.decls[t.Kids[0].Name]
	return d, ok
}

// asWritten reports a call some cell parameter of which holds what the
// program wrote, not a reference the translation bound: a compiler name,
// which a program cannot write, is one.
func (c *cellTr) asWritten(t *Term, d CellDecl) bool {
	// a C call whose out-results the caller omits (ADR 0131): the translation
	// fills them, exactly when fillOuts would, so a call it leaves as it is
	// is not translated again and again
	if len(d.fillOuts(t).Kids) != len(t.Kids) {
		return true
	}
	for i, a := range t.Kids[1:] {
		if d.at(i) && !compilerMade(a) {
			return true
		}
	}
	return false
}

// compilerMade reports a name or a form the translation made, which starts with
// `#`: a reference bound to a name, or `(#ref c)` and `(#fresh "τ")` left where
// they stand.
func compilerMade(a *Term) bool {
	if a.Kind == KName {
		return strings.HasPrefix(a.Name, "#")
	}
	return a.Kind == KApp && len(a.Kids) > 0 && a.Kids[0].Kind == KName && strings.HasPrefix(a.Kids[0].Name, "#")
}

func isOut(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == OutName
}

// PlantOneResultUnbound gives a call's one result to a λ of its components as it is: `case
// json.Unmarshal(data, n) { … }`, a sum taken apart where it is made, is refused
// (TestACallsResultIsTakenApartWhereItIsMade).
var PlantOneResultUnbound bool

// apartOf is k as the λ a call of outs cells and arity results is applied to, where the one
// result is a product or a sum that k takes apart: λ(x̄, r). r (λȳ. k x̄ ȳ), the call's result
// bound and then eliminated, which is what binding it to a name and taking that apart says.
func (c *cellTr) apartOf(k *Term, outs, arity int) *Term {
	if arity != 1 || len(k.Params) <= outs+1 || PlantOneResultUnbound {
		return k
	}
	r := c.fresh()
	names := append(append([]string(nil), k.Params[:outs]...), r)
	return Fn(names, App(Name(r), Fn(k.Params[outs:], k.Body())))
}

// translateCall is S⟦·⟧ of a call of a declaration with cell parameters, with
// k its continuation when it is eliminated, nil when it stands as a value.
func (c *cellTr) translateCall(call *Term, d CellDecl, k *Term, inLoop bool, carried []string) (*Term, error) {
	// A C CALL'S OUT-RESULTS ARE THE CALL'S OWN (ADR 0131): a caller writes the
	// declared parameters, and each out-result is `out T` at its position, so
	// the call's value is the cells' values, then the C function's result.
	call = d.fillOuts(call)
	if err := lentOnce(call, d.at); err != nil {
		return nil, err
	}
	head := call.Kids[0]
	kids := []*Term{head}
	var outAt, cellAt []int // argument positions, in order
	var cellNames []string
	for i, a := range call.Kids[1:] {
		if !d.at(i) {
			kids = append(kids, a)
			continue
		}
		st, _ := d.structAt(i)
		switch {
		case a.Kind == KName && c.isCell(a.Name):
			kids = append(kids, c.hostCellRef(d, i, a))
			cellAt, cellNames = append(cellAt, i), append(cellNames, a.Name)
		case isOut(a):
			ty := TypeName(a.Kids[1])
			if a.Kids[1].Kind == KStr {
				ty = a.Kids[1].Str // an out-result's set, filled by the translation
			}
			if ty == "" {
				return nil, fmt.Errorf("%s: `out S` takes a set, got %s", ShowTerm(call), ShowTerm(a.Kids[1]))
			}
			if st != "" {
				ty = st // the declaration's struct: its layout, whatever name `out` used
			}
			if _, rec := d.structAt(i); st != "" && d.inlineAt(i) {
				kids = append(kids, c.zeroRef(d, i, st, rec))
			} else {
				kids = append(kids, App(Name(FreshName), Str(ty)))
			}
			outAt = append(outAt, i)
		default:
			return nil, fmt.Errorf("%s: argument %d of %s is a cell the host writes, and takes a cell in "+
				"scope or `out S`; %s is neither. A host that writes through the address of a value the "+
				"program cannot read again has written into nothing (spec/local.md §5)",
				ShowTerm(call), i+1, ShowName(head.Name), ShowTerm(a))
		}
	}
	// The continuation's parameters: the out cells' values, then the declared
	// result's components.
	var outParams, resParams []string
	var body *Term
	if k != nil {
		k = c.apartOf(k, len(outAt), d.Arity)
		if len(k.Params) != len(outAt)+d.Arity {
			return nil, fmt.Errorf("%s gives %d cell value(s) and then its declared result's %d "+
				"component(s), and the λ it is applied to takes %d (spec/local.md §6)",
				ShowTerm(call), len(outAt), d.Arity, len(k.Params))
		}
		outParams, resParams = k.Params[:len(outAt)], k.Params[len(outAt):]
		for _, p := range k.Params {
			c.locals[p] = true
		}
		b, err := c.stLoop(k.Body(), inLoop, carried)
		if err != nil {
			return nil, err
		}
		body = b
	}
	// The head stays where it is: the loader's variadic rewrite reads the
	// call by its declaration's name, so only the arguments are threaded.
	written := call.Kids[1:] // each cell as it is before the call
	return c.thread(kids[1:], inLoop, carried, true, func(vs []*Term) *Term {
		call := App(head, vs...)
		deref := func(at []int) []*Term {
			out := make([]*Term, len(at))
			for j, i := range at {
				out[j] = c.hostCellBack(d, i, vs[i], written[i])
			}
			return out
		}
		outs, cells := deref(outAt), deref(cellAt)
		// AFTER THE CALL: the out cells' values, then each cell rebound to what
		// its reference holds, in argument order.
		after := func(rest *Term, names []string, vals []*Term) *Term {
			if len(names) == 0 {
				return rest
			}
			return App(Fn(names, rest), vals...)
		}
		if k != nil {
			inner := after(body, append(append([]string(nil), outParams...), cellNames...), append(outs, cells...))
			if d.Arity == 0 {
				return App(Fn([]string{c.fresh()}, inner), call)
			}
			if d.Arity == 1 {
				// ONE RESULT IS NO PRODUCT, so its elimination is a let: the call,
				// impure, is bound first (ADR 0010), and the cells are read after it
				// (ADR 0112; every Go cell call so far answered a product).
				return App(Fn(resParams, inner), call)
			}
			return App(App(Name(ElimName), call), Fn(resParams, inner))
		}
		// AS A VALUE: the call's own value, or the out cells' values then the
		// declared result's components.
		y := c.fresh()
		value := Name(y)
		if len(outAt) > 0 {
			if d.Arity == 0 && len(outs) == 1 {
				value = outs[0]
			} else if d.Arity == 0 {
				value = Fn([]string{"#k"}, App(Name("#k"), outs...))
			} else if d.Arity == 1 {
				value = Fn([]string{"#k"}, App(Name("#k"), append(outs, Name(y))...))
			} else {
				ys := make([]string, d.Arity)
				yv := make([]*Term, d.Arity)
				for j := range ys {
					ys[j] = c.fresh()
					yv[j] = Name(ys[j])
				}
				value = App(Name(y), Fn(ys, Fn([]string{"#k"}, App(Name("#k"), append(outs, yv...)...))))
			}
		}
		rest := after(c.tup(value), cellNames, cells)
		return App(Fn([]string{y}, rest), call)
	})
}

// hostCellRef is the argument a host's cell parameter i takes for the cell a in
// scope: a struct's, a reference to its leaves; a scalar's, a reference to a
// fresh copy of its claimed value. hostCellBack is the cell's value after the
// call, read back through the reference r.
func (c *cellTr) hostCellRef(d CellDecl, i int, a *Term) *Term {
	if st, rec := d.structAt(i); st != "" {
		// A STRUCT'S CELL IS A REFERENCE TO ITS LEAVES (llvm.md §6b): the
		// region the printer lays out, written with the record's leaves in
		// canonical order, and read back leaf by leaf.
		ref := []*Term{Name(RefName), Str(st)}
		for j, lf := range recordLeaves("", rec, nil) {
			v := leafClaim(lf, lf.read(a))
			switch {
			case OptionElem(lf.ty) != "":
				v = c.optionSection(v, lf)
			case IsCStringList(lf.ty):
				v = c.cstringList(v, lf)
			case ArrayElem(lf.ty) != "" && !PlantTableFieldUncopied:
				v = c.tableCopy(v, lf, d.lenAt(i, j))
			}
			ref = append(ref, v)
		}
		return &Term{Kind: KApp, Kids: ref}
	}
	// A SCALAR CELL AT A HOST'S CELL OF SET T (ADR 0048, 0126): the host
	// reads the value and writes one back, so the cell fits iff its value
	// is in T at the call, a claim decided as any is, and T is within the
	// cell's own set, which a cell's ℤ always holds. The reference is to a
	// fresh copy of the claimed value, a cell of T.
	// Written (#ref "T" v), as a struct's cell names its set: a word's
	// ascription is erased before lowering, and the reference's set is
	// what a read after the call is known to hold.
	ref := App(Name(RefName), a)
	if ty := d.setAt(i); ty != "" {
		var v *Term = &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(ClaimDef), Str(a.Name), Str(ty), a}}
		if PlantCellSetUnclaimed {
			v = a
		}
		ref = App(Name(RefName), Str(ty), v)
	}
	return ref
}

func (c *cellTr) hostCellBack(d CellDecl, i int, r, written *Term) *Term {
	if st, rec := d.structAt(i); st != "" {
		return derefStruct(r, rec, written, c.fresh)
	}
	return App(Name(DerefName), r)
}

// A TABLE FIELD IS A VALUE, COPIED WITH ITS STRUCT (ADR 0136 item 1, ADR
// 0048): the host writes the region the field points to, so the field is a
// fresh copy of the table, alloc(table(n, k ↦ t[k])), extensionally t, its
// storage a birth the IR places and the call's own. A determined length is
// the copy's length, n = len(t), claimed in the field's C type: the encoding
// is defined only where len(t) ∈ ⟦DWORD⟧, so the claim is the call's
// obligation. After the call the leaf is read back as the copy the host
// wrote, its length unchanged.
func (c *cellTr) tableCopy(t *Term, lf leaf, set string) *Term {
	n := App(Name("len"), t)
	if set != "" && !PlantTableLengthUnclaimed {
		n = &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(ClaimDef),
			Str("len(" + strings.Join(lf.path, ".") + ")"), Str(set), n}}
	}
	k := c.fresh()
	return App(Name("alloc"), App(Name("table"), n, Fn([]string{k}, App(t, Name(k)))))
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

// PlantTableLengthUnclaimed writes a determined length unclaimed: a table
// whose length may pass the field's C type then reaches the host truncated.
var PlantTableLengthUnclaimed bool

// PlantTableFieldUncopied passes a table field's own storage, not a copy: the
// host then writes a table the program still reads as it was
// (TestATableFieldIsCopiedWithItsStruct).
var PlantTableFieldUncopied bool

// derefStruct is what a struct's cell holds after the call, the record of its
// leaves each read back, (#deref r j) for leaf j in canonical order: the
// isomorphism's inverse, recordOfLeaves, over the reads. A leaf the layout
// passes as `const char *`, a String or a list of them, is the value written,
// read off before, the cell before the call: const is the host's promise not
// to write through it, so the round trip is the identity there (ADR 0163).
func derefStruct(r *Term, ty string, before *Term, fresh func() string) *Term {
	j := 0
	var build func(ty string, path []string) *Term
	build = func(ty string, path []string) *Term {
		labels, types := RecordFields(ty)
		kids := []*Term{Name(RecName), Str(strings.Join(labels, " "))}
		for i, ct := range types {
			p := append(append([]string{}, path...), labels[i])
			if IsRecord(ct) {
				kids = append(kids, build(ct, p))
				continue
			}
			switch x := OptionElem(ct); {
			case (ct == "string" || x == "string" || IsCStringList(ct)) && before != nil && !PlantConstFieldReadBack:
				kids = append(kids, leaf{path: p}.read(before))
			case x != "":
				kids = append(kids, optionRetraction(App(Name(DerefName), r, Int(int64(j))), x, fresh))
			default:
				kids = append(kids, App(Name(DerefName), r, Int(int64(j))))
			}
			j++
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	return build(ty, nil)
}

// PlantConstFieldReadBack reads a `const char *` field back from the host's
// copy, as every other leaf: the printer then refuses the struct, a C string
// read back being ADR 0091's C string into ours (TestAFilterIsAListOfPairs).
var PlantConstFieldReadBack bool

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
	part := func(s *Term) *Term {
		body := App(Name("concat"), s, Str("\x00"))
		if PlantCStringNulDropped {
			body = s
		}
		if PlantCStringPartUnclaimed {
			return body
		}
		body = &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(def), NotEmpty(s), body}}
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(def), App(Name("nulfree"), s), body}}
	}
	var next *Term
	read := App(t, Name(i))
	if cs := ProdTypes(ArrayElem(lf.ty)); len(cs) > 0 {
		ps := make([]string, len(cs))
		val := Name(acc)
		for k := range cs {
			ps[k] = c.fresh()
			val = App(Name("concat"), val, part(Name(ps[k])))
		}
		next = App(read, Fn(ps, App(Name("again"), App(Name("+"), Name(i), Int(1)), val)))
	} else {
		// the element bound by a let, so each part's claim names it: a claim
		// on the projection itself is erased otherwise than the body is
		x := c.fresh()
		next = App(Fn([]string{x}, App(Name("again"), App(Name("+"), Name(i), Int(1)), App(Name("concat"), Name(acc), part(Name(x))))), read)
	}
	body := App(Name("if"), App(Name("<"), Name(i), App(Name("len"), t)), next, Name(acc))
	return App(Name("loop"), Fn([]string{i, acc}, body), Int(0), Str(""))
}

// PlantCStringNulDropped encodes each part without its NUL: the parts run
// together into one, and SHFileOperationA deletes no file of the list.
var PlantCStringNulDropped bool

// PlantCStringPartUnclaimed encodes a list of C strings with no claim on its
// parts: an empty description then ends the open dialog's filter early.
var PlantCStringPartUnclaimed bool

// PlantCellSetUnclaimed passes a scalar cell at a host's cell of T with no
// claim that its value is in T: a value outside T then reaches the host
// (TestAScalarCellIsTheHostsCell).
var PlantCellSetUnclaimed bool

// fillOuts is a C call with each out-result the caller omits (ADR 0131)
// written `out T` at its position, the trailing parameters: a call of the
// declared arity is left as it is.
func (d CellDecl) fillOuts(call *Term) *Term {
	if len(d.Outs) == 0 || len(call.Kids)-1 != d.NArgs-len(d.Outs) || PlantOutsUnfilled {
		return call
	}
	kids := append([]*Term(nil), call.Kids...)
	for j := range d.Outs {
		kids = append(kids, App(Name(OutName), Str(d.OutSets[j])))
	}
	return &Term{Kind: KApp, Kids: kids}
}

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

// optionSection is s on a struct cell's Option leaf: the C value, a pointer.
func (c *cellTr) optionSection(v *Term, lf leaf) *Term {
	return optionSectionTerm(v, lf.ty, lf.path, c.fresh)
}

// optionSectionTerm is s on an Option leaf of set ty, the label path its
// claim names, wherever a struct is encoded: a cell's reference at an
// `inout` call, or an `_In_` struct's fresh copy (record.go).
func optionSectionTerm(v *Term, ty string, path []string, fresh func() string) *Term {
	x := OptionElem(ty)
	t, p := fresh(), fresh()
	var some, none *Term
	if x == "string" {
		some = App(Name(CStringBytesName), Name(p))
		if !PlantOptionStringUnclaimed {
			some = &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(strings.Join(path, ".")),
				App(Name("nulfree"), Name(p)), some}}
		}
		none = App(Name(NullName("ptr")))
	} else {
		some, none = Name(p), App(Name(NullName(x)))
	}
	if PlantOptionNoneNotNull {
		none = some
	}
	if PlantOptionSomeNull {
		some = none
	}
	body := App(Name("if"), App(Name("="), Name(t), Name("some#tag")), some, none)
	return App(v, Fn([]string{t, p}, body))
}

// optionRetraction is r on a struct cell's Option leaf read back: NULL is
// none, any other pointer some of it. A variant is its tag and its slots (ADR
// 0042), so r(h) is one value with a computed tag,
//
//	r(h) = ⟨if NULL?(h) then none's tag else some's tag, h⟩
//
// and not `if NULL?(h) then none else some(h)`, a conditional whose value is a
// sum: case-of-case pushes every elimination of the record into both of its
// branches, and four handle fields reduced the rest of the program up to 2⁴
// times (13× the steps, optfield's sweep). With the tag computed, a `case` on
// the field is the one test of its tag, and its slot is h whatever the tag.
func optionRetraction(read *Term, x string, fresh func() string) *Term {
	h := fresh()
	test := App(Name(IsNullName(x)), Name(h))
	if PlantOptionReadSome {
		test = Bool(false)
	}
	var value *Term
	if PlantOptionRetractionBranches {
		value = App(Name("if"), test, Name("none"), App(Name("some"), Name(h)))
	} else {
		tag := App(Name("if"), test, Name("none#tag"), Name("some#tag"))
		value = Fn([]string{TupleBinder}, App(Name(TupleBinder), tag, Name(h)))
	}
	return App(Fn([]string{h}, value), read)
}

// PlantOptionRetractionBranches writes the retraction as the conditional of
// two sums, as first built: the message loop's and the menu's programs then
// reduce their continuations once per branch (TestARetractionIsOneValue).
var PlantOptionRetractionBranches bool

// PlantOptionStringUnclaimed passes some(s) with no claim that s is NUL-free.
var PlantOptionStringUnclaimed bool

// PlantOptionNoneNotNull encodes none as some's term, the slot's unset value,
// where it is NULL: ShellExecuteExA then reads a directory it was not given.
var PlantOptionNoneNotNull bool

// PlantOptionSomeNull encodes some(x) as NULL, the section's none: a class
// registered under an instance is then registered under none, and
// UnregisterClassA under the instance finds nothing.
var PlantOptionSomeNull bool

// PlantOptionReadSome reads a handle field back as some whatever it holds: the
// retraction without its niche, so a NULL the host left is a handle.
var PlantOptionReadSome bool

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
func (d CellDecl) SetAt(i int) string             { return d.setAt(i) }
