package emit

import (
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A C TYPE'S LAYOUT (llvm.md §6b, ADR 0128 items 8–9; records-research §3.2).
//
// A C struct is two things, and a header module states them apart:
//
//	set RECT = record { left ∈ winnt.LONG, top ∈ winnt.LONG, … }    the set, the language's record
//	repr RECT c(left, top, right, bottom)                          its representation at a C boundary
//
// The record set is a function on its labels and has no order (data.md §4.4);
// the order and the packing are the representation's, chosen by place and
// stated by the declaration, never chosen (ADR 0083). The name RECT is the C
// type's, its typedef (ADR 0126), so it denotes the set and selects the
// layout: a parameter `cell(windef.RECT)` holds a record of RECT's set laid
// out as RECT's C definition lays it.
//
// The layout is derived, the fold L_{M,p} over the fields in the C order, M
// the triple's data model:
//
//	off₁ = 0,  offᵢ₊₁ = ⌈offᵢ + kᵢ⌉ at min(aᵢ₊₁, p),  A = max min(aᵢ, p),  N = ⌈end⌉ at A
//
// THEOREM L: in the declared order this is the least layout, every field at an
// offset its alignment divides and no two overlapping; and N's rounding is
// forced by a table of the struct, whose element j puts field l at j·N + off_l,
// aligned for every j iff A | N. Checked against clang's on both triples,
// never trusted (emit/layout_test.go).

// CLayout is a C type's layout as its header states it: the record's labels
// in the C definition's order, and the packing, 0 for none.
// CallbackSig is a named claim declared as a callback type (ADR 0133,
// llvm.md §6c): its parameters, their sets and its result's set as written in
// module Mod, and its C signature, the parameters in C's order and the
// convention.
type CallbackSig struct {
	Mod           string
	Params, Types []string
	Result        string
	Answer        *core.Term // Result as it is written, whose variant's names are the module's (answers.go)
	Order         []string
	Conv          string
	// The host's promises about its calls (ADR 0143): Calls the count, a
	// range of naturals as written ("0..", "1", "0..1"), "" the default 0..;
	// Ordered that they come one after another, on the caller's thread, the
	// sequence documented or the host's answer (ADR 0192).
	Calls   string
	Ordered bool
	// Where is what the host promises of what it gives the λ, over Params (ADR 0200).
	Where *core.Term
	// Keeps are the object's methods whose answers this one leaves as they were, `length(self') == length(self)` (ADR 0284): what another's Where says of the object rests on it.
	Keeps []string
	// Lent says the claim is a lending variant's (lend.go): its last parameter
	// and its result's first component the buffer the call lends, which the
	// host never passes; a printer binds it to the lent buffer.
	Lent bool
	// LentN is how many buffers, its last parameters and its result's first components, where Lent; 0 is one.
	LentN int
	// Raw says the claim is at its host's own values (absent.go).
	Raw bool
}

// CallsAtMostOne reports whether the claim's count is at most one, which makes
// its order trivial: one activation has one order (ADR 0143 item 3).
func (c CallbackSig) CallsAtMostOne() bool {
	lo, hi, ok := core.RangeEnds(c.Calls)
	return ok && lo != nil && hi != nil && hi.Cmp(big.NewInt(1)) <= 0
}

// InOrder reports whether the host's activations come one after another in a
// sequence that is documented or is its answer (ADR 0192), by its marker or by
// a count of at most one.
func (c CallbackSig) InOrder() bool { return c.Ordered || c.CallsAtMostOne() }

// CallbackDecl is the claim q with its sets resolved, and its C signature
// (ADR 0133).
func (tg *Target) CallbackDecl(q string) (core.CallbackDecl, CallbackSig, bool) {
	c, ok := tg.Callbacks[q]
	if !ok {
		return core.CallbackDecl{}, c, false
	}
	d := core.CallbackDecl{Names: c.Params, Result: tg.SetIn(c.Mod, c.Result)}
	for _, t := range c.Types {
		d.Params = append(d.Params, tg.SetIn(c.Mod, t))
	}
	return d, c, true
}

// RegisterSlotLeaf registers leaf k of slot n, of set lt (ADR 0133,
// core/slot.go): a static global of the triple, `n~k~get` its load and
// `n~k~set` its store, both impure, so they keep their place in program order.
// The loader's slots and an IR file's calls (ir.RegisterProgram) register them
// alike, so a program reprints from its text alone (ADR 0038).
func (tg *Target) RegisterSlotLeaf(n string, k int, lt string) error {
	if b, _ := tg.ResolveBackend(); b == "js" {
		return tg.registerJSSlotLeaf(n, k, lt)
	} else if b == "go" {
		return tg.registerGoSlotLeaf(n, k, lt)
	}
	ll, zero := "i64", "0"
	switch {
	case lt == "ptr":
		ll, zero = "ptr", "null"
	case lt == "bool":
		ll, zero = "i1", "false"
	case tg.HandleKind(lt) && !PlantHandleNoState:
		if ll = tg.KindRep(lt); ll == "ptr" { // a handle, the host's pointer (ADR 0146), or its number
			zero = "null"
		}
	case core.ArrayElem(lt) != "":
		return tg.registerSlotTable(n, k, lt)
	case !strings.HasPrefix(lt, "int"):
		return fmt.Errorf("a callback's state is a record of integers, booleans, pointers, handles, an Option of these two, "+
			"and tables of integers of one length (ADR 0133, 0199), and its leaf %s is %s", core.ShowName(n), core.ShowSet(lt))
	}
	g := fmt.Sprintf("@%q", fmt.Sprintf("%s~%d", n, k))
	decl := fmt.Sprintf("%s = internal global %s %s", g, ll, zero)
	get, set := core.SlotLeafName(n, k, "get"), core.SlotLeafName(n, k, "set")
	tg.SetPrim(get, Prim{Name: get, Result: lt, Kind: "expr", Form: fmt.Sprintf("load %s, ptr %s", ll, g), Import: decl})
	tg.SetPrim(set, Prim{Name: set, Args: []string{lt}, Names: []string{"v"}, Result: lt, Kind: "stmt",
		Form: fmt.Sprintf("store %%1, ptr %s", g), Import: decl})
	return nil
}

// registerSlotTable is the leaf of a slot that is a table, N cells: a static region after its length (llvm.md §4), N in the
// slot's name, `n~k~get` its address, of which the reader takes a copy, and `n~k~set` the copy of a table's N elements into it.
func (tg *Target) registerSlotTable(n string, k int, lt string) error {
	l, ok := core.SlotTables(n)[k]
	lo, hi, isRange := core.IntRange(core.ArrayElem(lt))
	if !ok || l <= 0 || l > 1<<16 || !isRange && core.ArrayElem(lt) != "int" {
		return fmt.Errorf("a callback's state keeps a table of integers of a constant length, up to 65536 (ADR 0199), and its leaf "+
			"%s is %s", core.ShowName(n), core.ShowSet(lt))
	}
	w, ext := int64(8), "zext"
	if isRange {
		w = int64(tg.ReprBytes(lo, hi))
		if lo < 0 {
			ext = "sext"
		}
	}
	g := fmt.Sprintf("@%q", fmt.Sprintf("%s~%d", n, k))
	decl := fmt.Sprintf("%s = internal global { i64, [%d x i%d] } { i64 %d, [%d x i%d] zeroinitializer }, align 8", g, l, 8*w, l, l, 8*w)
	get, set := core.SlotLeafName(n, k, "get"), core.SlotLeafName(n, k, "set")
	tg.SetPrim(get, Prim{Name: get, Result: lt, Kind: "expr", Form: fmt.Sprintf("getelementptr i8, ptr %s, i64 0", g), Import: decl,
		Ensures: core.App(core.Name("="), core.App(core.Name("len"), core.Name(core.ResultName)), core.Int(l))})
	tg.SetPrim(set, Prim{Name: set, Args: []string{lt}, Names: []string{"t"}, Unwritten: map[string]bool{"t": true}, Back: map[string]bool{"t": true},
		Result: lt, Kind: "stmt", Form: strings.Join(copyBytes("%%1", g, l*w), "\n"), Import: decl})
	where := fmt.Sprintf("%%%%p%%u = getelementptr i%d, ptr getelementptr (i8, ptr %s, i64 8), %%1\n", 8*w, g)
	if w == 8 {
		tg.slotEntry(n, k, lt, decl, where+"%r = load i64, ptr %%p%u, align 8", where+"store %2, ptr %%p%u, align 8")
		return nil
	}
	tg.slotEntry(n, k, lt, decl, where+fmt.Sprintf("%%%%c%%u = load i%d, ptr %%%%p%%u, align %d\n%%r = %s i%d %%%%c%%u to i64", 8*w, w, ext, 8*w),
		where+fmt.Sprintf("%%%%c%%u = trunc %%2 to i%d\nstore i%d %%%%c%%u, ptr %%%%p%%u, align %d", 8*w, 8*w, w))
	return nil
}

// slotEntry registers the two primitives of one entry of a slot's table, where it stands: `n~k~at` its read and `n~k~put` its write, at an index the
// evaluator owes inside the table. Without them each entry written costs the whole table, twice.
func (tg *Target) slotEntry(n string, k int, lt, decl, read, write string) {
	el := core.ArrayElem(lt)
	at, put := core.SlotLeafName(n, k, "at"), core.SlotLeafName(n, k, "put")
	tg.SetPrim(at, Prim{Name: at, Args: []string{"int"}, Names: []string{"i"}, Result: el, Kind: "expr", Form: read, Import: decl})
	tg.SetPrim(put, Prim{Name: put, Args: []string{"int", el}, Names: []string{"i", "v"}, Result: el, Kind: "stmt", Form: write, Import: decl})
}

// slotTableLen is the length of leaf k of slot n where it is a table a state's variable holds on a target that gives memory back by itself (ADR 0199): of integers
// of the word, truth values or texts.
func (tg *Target) slotTableLen(n string, k int, lt string) (int64, bool) {
	l, ok := core.SlotTables(n)[k]
	el := core.ArrayElem(lt)
	lo, hi, isRange := core.IntRangeBig(el)
	return l, ok && l > 0 && l <= 1<<16 && (isRange && tg.Word.Contains(lo, hi) || el == "int" || el == "bool" || el == "string")
}

// copyBytes copies n bytes of a table's elements into the region g after its length, a word at a time.
func copyBytes(from, g string, n int64) []string {
	var out []string
	for i := int64(0); i < n; {
		w := int64(8)
		for w > n-i {
			w /= 2
		}
		out = append(out,
			fmt.Sprintf("%%%%f%d%%u = getelementptr i8, %s, i64 %d", i, strings.ReplaceAll(from, "%%", "%"), 8+i),
			fmt.Sprintf("%%%%v%d%%u = load i%d, ptr %%%%f%d%%u, align 1", i, 8*w, i),
			fmt.Sprintf("store i%d %%%%v%d%%u, ptr getelementptr (i8, ptr %s, i64 %d), align 1", 8*w, i, g, 8+i))
		i += w
	}
	return out
}

// PlantHandleNoState refuses a handle in a callback's state, as before (TestTinyRetroPadFindsAndReplaces).
var PlantHandleNoState bool

// registerJSSlotLeaf is the leaf on JavaScript, a variable of the module's own scope,
// where a kept λ of an event finds it (ADR 0193): its set inside the word, a Number.
func (tg *Target) registerJSSlotLeaf(n string, k int, lt string) error {
	zero := "0"
	g := jsMangle(strings.NewReplacer("~", "_", "=", "_", ":", "_").Replace(fmt.Sprintf("%s~%d", n, k)))
	get, set := core.SlotLeafName(n, k, "get"), core.SlotLeafName(n, k, "set")
	if l, ok := tg.slotTableLen(n, k, lt); ok {
		decl := fmt.Sprintf("let %s = [];", g)
		tg.SetPrim(get, Prim{Name: get, Result: lt, Kind: "expr", Form: g, Import: decl,
			Ensures: core.App(core.Name("="), core.App(core.Name("len"), core.Name(core.ResultName)), core.Int(l))})
		tg.SetPrim(set, Prim{Name: set, Args: []string{lt}, Names: []string{"t"}, Unwritten: map[string]bool{"t": true}, Back: map[string]bool{"t": true},
			Result: lt, Kind: "stmt", Form: g + " = Array.from(%s)", Import: decl})
		tg.slotEntry(n, k, lt, decl, g+"[%s]", g+"[%s] = %s")
		return nil
	}
	switch lo, hi, isRange := core.IntRangeBig(lt); {
	case lt == "bool":
		zero = "false"
	case lt == "string":
		zero = `""`
	case isRange && lo.IsInt64() && hi.IsInt64() && tg.Word.Contains(lo, hi):
	default:
		return fmt.Errorf("a kept function's state is a record of integers of the word, booleans, strings "+
			"and tables of these of one constant length, up to 65536 (ADR 0193, 0199), and its leaf %s is %s", core.ShowName(n), core.ShowSet(lt))
	}
	decl := fmt.Sprintf("let %s = %s;", g, zero)
	tg.SetPrim(get, Prim{Name: get, Result: lt, Kind: "expr", Form: g, Import: decl})
	tg.SetPrim(set, Prim{Name: set, Args: []string{lt}, Names: []string{"v"}, Result: lt, Kind: "stmt",
		Form: g + " = %s", Import: decl})
	return nil
}

// GoUnitHole stands in a declaration of the package's for the program's name (GoUnit), which the printer knows: two programs of one package
// declare two variables.
const GoUnitHole = "oro\x00"

// registerGoSlotLeaf is the leaf on Go, a variable of the package, where a function the host keeps finds it whenever it is called (ADR 0133's slot,
// kept-research §3): an integer of the word, a truth value, or a text, the language's or Go's.
func (tg *Target) registerGoSlotLeaf(n string, k int, lt string) error {
	ty := tg.HostType(lt)
	g := GoUnitHole + mangle(strings.NewReplacer("~", "_", "=", "_", ":", "_").Replace(fmt.Sprintf("%s~%d", n, k)))
	get, set := core.SlotLeafName(n, k, "get"), core.SlotLeafName(n, k, "set")
	if l, ok := tg.slotTableLen(n, k, lt); ok { // Go's array of l, whose entries are its own
		decl := fmt.Sprintf("var %s [%d]%s", g, l, strings.TrimPrefix(ty, "[]"))
		tg.SetPrim(get, Prim{Name: get, Result: lt, Kind: "expr", Form: g + "[:]", Import: decl,
			Ensures: core.App(core.Name("="), core.App(core.Name("len"), core.Name(core.ResultName)), core.Int(l))})
		tg.SetPrim(set, Prim{Name: set, Args: []string{lt}, Names: []string{"t"}, Unwritten: map[string]bool{"t": true}, Back: map[string]bool{"t": true},
			Result: lt, Kind: "stmt", Form: "copy(" + g + "[:], %s)", Import: decl})
		read, write := g+"[%s]", g+"[%s] = %s"
		if el := strings.TrimPrefix(ty, "[]"); el != "string" && el != "bool" && el != tg.HostType("int") { // held narrower than the word, as Go's tables of a range are
			read, write = tg.HostType("int")+"("+read+")", g+"[%s] = "+el+"(%s)"
		}
		tg.slotEntry(n, k, lt, decl, read, write)
		return nil
	}
	lo, hi, isRange := core.IntRangeBig(lt)
	switch {
	case isRange && tg.Word.Contains(lo, hi):
		ty = tg.HostType("int")
	case isRange && tg.Word.Unsigned && lo.Sign() >= 0 && hi.BitLen() <= 64: // a generator's state, a hash: the unsigned word
		ty = tg.HostType("u64")
	case lt == "bool", !isRange && ty == "string":
	default:
		return fmt.Errorf("a kept function's state is a record of integers of the word, booleans, strings "+
			"and tables of these of one constant length, up to 65536 (ADR 0193, 0199), and its leaf %s is %s", core.ShowName(n), core.ShowSet(lt))
	}
	decl := fmt.Sprintf("var %s %s", g, ty)
	tg.SetPrim(get, Prim{Name: get, Result: lt, Kind: "expr", Form: g, Import: decl})
	tg.SetPrim(set, Prim{Name: set, Args: []string{lt}, Names: []string{"v"}, Result: lt, Kind: "stmt",
		Form: g + " = %s", Import: decl})
	return nil
}

// RegisterSlotLock registers the lock of slot n, which calls that may overlap share (ADR 0267): `n~0~lock` takes it and `n~0~unlock` gives it up, impure, so each
// keeps its place in program order. On Go a mutex beside the slot; a page has one thread, and windows is not built.
func (tg *Target) RegisterSlotLock(n string) error {
	if b, _ := tg.ResolveBackend(); b != "go" {
		return fmt.Errorf("calls that may overlap share %s, whose lock is not built on target %s (ADR 0267)", core.ShowName(n), tg.Name)
	}
	g := GoUnitHole + mangle(strings.NewReplacer("~", "_").Replace(n+"~mu"))
	for op, m := range map[string]string{"lock": "Lock", "unlock": "Unlock"} {
		k := core.SlotLeafName(n, 0, op)
		tg.SetPrim(k, Prim{Name: k, Result: core.UnitType, Kind: "stmt", Form: g + "." + m + "()", Import: "var " + g + GoMutex})
	}
	return nil
}

// GoMutex ends the declaration of a slot's lock, whose package the printer imports.
const GoMutex = " sync.Mutex"

// CallbackPrefix begins a callback type's set, `callback Q`: opaque to every
// set operation, a pointer at a C boundary.
const CallbackPrefix = core.CallbackPrefix

type CLayout struct {
	Fields []string
	Pack   int
	// ModelPack is a packing the data model states (commdlg.h's
	// `#if !defined(_WIN64)` pack(1)): by model, ILP32 or LLP64, ADR 0126's
	// criterion, a definition reaching _WIN64 being the model's.
	ModelPack map[string]int
	// Det are the fields the declaration determines (Theorem F, ADR 0128 item
	// 12), not data and so not in the record: by label, the C type's set and
	// what it is, the layout's size, 0, or a sibling buffer's length.
	Det map[string]Determined
	// Inline are the inline arrays, by label their declarator's length: N
	// elements in the struct itself, where a table field's region is elsewhere
	// and the struct holds its pointer (ADR 0136 item 3).
	Inline map[string]int64
	// ByPtr are the nested structs the field holds the address of, `&l` (ADR 0136
	// item 2): the record holds the nested record's value, and the pointer is the
	// layout's.
	ByPtr map[string]bool
}

// Determined is a field the declaration determines: its set, and Kind "size",
// "0" or "len" of the field Arg.
type Determined struct {
	Type, Kind, Arg string
}

// LeafLayout is one leaf of a struct, in the record view's canonical order: its
// absolute offset and its C type.
type LeafLayout struct {
	Offset int64
	LL     string // the LLVM type
	Trunc  bool   // narrower than the word: trunc in, sext or zext out
	Signed bool
	// CStr is a C string field, `const char *` (Theorem P′): the string's
	// bytes, s + 8 (llvm.md §4), lent for the call; never read back.
	CStr bool
	// Elems is a table field (ADR 0136 item 1): a pointer to the bytes of the
	// table's copy, t + 8, and read back as that copy, the pointer − 8.
	Elems bool
	// Inline is an inline array's length N (ADR 0136 item 3), 0 for any other
	// leaf: the bytes of the table's copy lie at Offset in the struct itself,
	// written into it before the call and read back into the copy after.
	Inline int64
	// Bytes is an inline array's size in the struct: N of its elements', each as C holds it.
	Bytes int64
	// Rows is, where the field is a table of a C struct, the place in the struct of each field of the record's, in the record's order (rowsLayout).
	Rows []int
}

// LenLeaf is a determined length, `= len(m)` (ADR 0136 item 1): at Offset, of
// C type LL, the length of the table leaf Of, read off the table's header.
type LenLeaf struct {
	Offset int64
	LL     string
	Of     int
	Set    string // the field's C type, the set its length is claimed in
}

// StructLayout is a struct's size N, alignment A, its leaves, and the
// determined fields the encoding writes (a 0 is the zero fill's).
//
// A NESTED STRUCT BY POINTER (ADR 0136 item 2) lies in the same region, after the
// struct: the encoding of a record whose fields hold addresses is a function into
// one region of Extent bytes, aligned Align, the pointer fields written last (Ptrs),
// so the nested leaves are leaves at an offset like any other, read back from where
// the layout put them and not through the field the host may have rewritten.
type StructLayout struct {
	Size, Align, Extent int64
	Leaves              []LeafLayout
	Consts              []ConstLeaf
	Lens                []LenLeaf
	Ptrs                []PtrLeaf
}

// PtrLeaf is a pointer field at Offset and the offset in the region of the nested
// struct it points to.
type PtrLeaf struct{ Offset, To int64 }

// ConstLeaf is a determined field at an offset and its value.
type ConstLeaf struct {
	Offset int64
	LL     string
	Value  int64
}

// CStruct is a C type with a layout, by its key, and its record set, unfolded. ok is false for any other set.
func (tg *Target) CStruct(name string) (string, string, bool) {
	if _, ok := tg.Layouts[name]; !ok {
		return "", "", false
	}
	rec := tg.SetIn("", tg.Aliases[name])
	if !core.IsRecord(rec) {
		return "", "", false
	}
	return name, rec, true
}

// Layout is the C type's layout on this target, or why it has none.
func (tg *Target) Layout(name string) (StructLayout, error) {
	k, _, ok := tg.CStruct(name)
	if !ok {
		return StructLayout{}, fmt.Errorf("%s has no C layout (llvm.md §6b): its header states none", core.ShowSet(name))
	}
	f, err := tg.fold(k)
	if err != nil {
		return StructLayout{}, err
	}
	var leaves []LeafLayout
	var consts []ConstLeaf
	var lens []LenLeaf
	var ptrs []PtrLeaf
	extent, align := f.size, f.align
	var walk func(f folded, base int64)
	walk = func(f folded, base int64) {
		at := map[string]int{} // a label of this struct's own to its leaf
		for _, i := range f.canonical {
			fl := f.fields[i]
			if fl.byPtr {
				a := fl.sub.align
				to := (extent + a - 1) / a * a
				extent, align = to+fl.sub.size, max(align, a)
				ptrs = append(ptrs, PtrLeaf{Offset: base + fl.off, To: to})
				walk(*fl.sub, to)
				continue
			}
			if fl.sub != nil {
				walk(*fl.sub, base+fl.off)
				continue
			}
			at[fl.label] = len(leaves)
			leaves = append(leaves, LeafLayout{Offset: base + fl.off, LL: fl.ll, Trunc: fl.trunc, Signed: fl.signed, CStr: fl.cstr, Elems: fl.elems, Inline: fl.inline, Bytes: fl.size, Rows: fl.rows})
		}
		for _, fl := range f.fields {
			switch fl.det {
			case "size":
				consts = append(consts, ConstLeaf{Offset: base + fl.off, LL: fl.ll, Value: f.size})
			case "len":
				lens = append(lens, LenLeaf{Offset: base + fl.off, LL: fl.ll, Of: at[fl.lenOf], Set: fl.lenSet})
			}
		}
	}
	walk(f, 0)
	return StructLayout{Size: f.size, Align: align, Extent: extent, Leaves: leaves, Consts: consts, Lens: lens, Ptrs: ptrs}, nil
}

type foldedField struct {
	off, size, align int64
	ll               string
	trunc, signed    bool
	sub              *folded
	det              string // a determined field's kind, "" for a record's
	cstr, elems      bool
	inline           int64
	byPtr            bool   // sub is elsewhere, and the field its address
	label, lenOf     string // the field's label, and a determined length's table
	lenSet           string // a determined length's C type
	rows             []int  // a table of a C struct's: LeafLayout.Rows
}

type folded struct {
	fields      []foldedField // in C order
	canonical   []int         // the C indices in the record view's order
	size, align int64
}

// PlantNaturalLayout ignores a layout's packing: richedit's pack(4) structs on
// x86_64 are laid out naturally, FORMATRANGE 8-aligned where it is 4.
var PlantNaturalLayout bool

// PlantNestedByValue lays a nested struct by pointer out in the struct itself: the
// layout is then not C's (TestANestedStructByPointer).
var PlantNestedByValue bool

// PlantInlineAsPointer lays an inline array out as a table field's pointer: the
// host then writes the array's bytes over the fields after it, and past the
// struct's end (TestAnInlineArrayIsTheStructsOwn).
var PlantInlineAsPointer bool

// PlantInlineAsBytes counts an inline array's elements for its bytes (TestAnInlineArrayIsOfAnyCType).
var PlantInlineAsBytes bool

// PlantFieldTableAtItsLength gives C, at a record's field, a table of elements wider than a byte from its length on, as before 2027-01-01 (TestATableInARecordIsCsArray).
var PlantFieldTableAtItsLength bool

// fold is the layout of the C type k, a qualified name with a layout. A
// field's type is read off the set's definition as written, so a field whose
// type is another C type with a layout (FORMATRANGE's rc, a RECT) is laid out
// as that type, and any other field is a C scalar.
func (tg *Target) fold(k string) (folded, error) {
	lay := tg.Layouts[k]
	mod := moduleOf(k)
	raw := tg.Aliases[k]
	labels, types := core.RecordFields(raw)
	if labels == nil {
		return folded{}, fmt.Errorf("%s's layout names a set that is no record: %s", k, core.ShowSet(raw))
	}
	typeOf := map[string]string{}
	for i, l := range labels {
		typeOf[l] = types[i]
	}
	if len(lay.Fields)-len(lay.Det) != len(labels) {
		return folded{}, fmt.Errorf("%s's layout lists %d of the record's fields and its record has %d "+
			"labels: a layout orders the record's labels, each once, and the fields it determines (llvm.md §6b)",
			k, len(lay.Fields)-len(lay.Det), len(labels))
	}
	for l, d := range lay.Det {
		if _, in := typeOf[l]; in {
			return folded{}, fmt.Errorf("%s's layout determines %s, which is a label of its record: a "+
				"determined field is not data, so the record has no such label (Theorem F)", k, core.Spell(l))
		}
		if d.Kind == "len" {
			// A DETERMINED LENGTH IS ITS TABLE'S (ADR 0136 item 1): m a label
			// of the record whose set is a table of bytes
			mt, in := typeOf[d.Arg]
			if _, cross, _, ok := tg.CType(tg.SetIn(mod, mt)); !in || !ok || cross != "elems" {
				return folded{}, fmt.Errorf("%s's %s = len(%s): a determined length is a table field's, and %s "+
					"is no table of bytes of the record (ADR 0136 item 1)", k, core.Spell(l), core.Spell(d.Arg), core.Spell(d.Arg))
			}
		}
		typeOf[l] = d.Type
	}
	pack := lay.Pack
	if p, ok := lay.ModelPack[tg.dataModel()]; ok {
		pack = p
	}
	if PlantNaturalLayout {
		pack = 0
	}
	var f folded
	off := int64(0)
	f.align = 1
	for _, l := range lay.Fields {
		ct, ok := typeOf[l]
		if !ok {
			return folded{}, fmt.Errorf("%s's layout names %s, which its record does not have", k, core.Spell(l))
		}
		fl := foldedField{label: l}
		if d, ok := lay.Det[l]; ok {
			fl.det = d.Kind
			if d.Kind == "len" {
				fl.lenOf, fl.lenSet = d.Arg, tg.SetIn(mod, d.Type)
			}
		}
		if n, _, ok := tg.CStruct(tg.setNamed(mod, ct)); ok && fl.det == "" {
			sub, err := tg.fold(n)
			if err != nil {
				return folded{}, err
			}
			fl.sub, fl.size, fl.align = &sub, sub.size, sub.align
			if lay.ByPtr[l] && !PlantNestedByValue {
				sz, err := tg.cSize("ptr")
				if err != nil {
					return folded{}, err
				}
				fl.byPtr, fl.ll, fl.size, fl.align = true, "ptr", sz, sz
			}
		} else if lay.ByPtr[l] {
			return folded{}, fmt.Errorf("%s's &%s ∈ %s: a field by pointer is a nested C struct's, one with a layout "+
				"(ADR 0136 item 2)", k, core.Spell(l), core.ShowSet(tg.SetIn(mod, ct)))
		} else {
			u := tg.SetIn(mod, ct)
			cll, cross, signed, ok := tg.CType(u)
			// A LIST OF C STRINGS (ADR 0163) is C's PCZZSTR, a const char * to
			// the prefix code's concatenation, which the call computes
			// (core/outcell.go): the field holds that String's bytes
			if core.IsCStringList(u) && fl.det == "" {
				cll, cross, signed, ok = "ptr", "cstr", false, true
			}
			// AN OPTION AT A POINTER FIELD (ADR 0164): its C value is the
			// section's pointer, NULL for none, computed at the call
			if x := core.OptionElem(u); x != "" && fl.det == "" {
				if xl, _, _, xok := tg.CType(x); xok && xl == "ptr" {
					cll, cross, signed, ok = "ptr", "", false, true
				}
			}
			if !ok || cll == "void" || cross == "elems" && fl.det != "" {
				return folded{}, fmt.Errorf("%s's field %s ∈ %s is no C scalar type this layout holds "+
					"(llvm.md §6b)", k, core.Spell(l), core.ShowSet(u))
			}
			// A TABLE FIELD IS A VALUE, its pointer the layout's (ADR 0136
			// item 1): C's char *, the bytes of the table's copy
			fl.ll, fl.trunc, fl.signed, fl.cstr, fl.elems = cll, cross == "trunc", signed, cross == "cstr", cross == "elems" || cross == "table" && !PlantFieldTableAtItsLength
			if core.IsRecord(core.ArrayElem(u)) {
				el := tg.setNamed(mod, core.ArrayElem(ct))
				if tg.Layouts[el].Fields == nil {
					return folded{}, fmt.Errorf("%s's field %s is a table of records, and C's array of structs is laid out as a set with a layout says, `set P = record { x ∈ …, y ∈ … }` and `repr P c(x, y)` (ADR 0323)", k, core.Spell(l))
				}
				at, err := tg.rowsLayout(el)
				if err != nil {
					return folded{}, err
				}
				fl.rows = at
			}
			sz, err := tg.cSize(cll)
			if err != nil {
				return folded{}, err
			}
			fl.size, fl.align = sz, sz
			// AN INLINE ARRAY IS A TABLE FIELD OF ITS LENGTH, laid out in the
			// struct: N of them, aligned as its element (ADR 0136 item 3)
			if n, in := lay.Inline[l]; in && !PlantInlineAsPointer {
				atoms, wide := tg.CElem(core.ArrayElem(u))
				if cross != "elems" && cross != "table" || atoms == 0 {
					return folded{}, fmt.Errorf("%s's field %s[%d] ∈ %s: an inline array is a table of a C type's elements "+
						"(ADR 0136 item 3)", k, core.Spell(l), n, core.ShowSet(u))
				}
				fl.ll, fl.inline, fl.size, fl.align = "i8", n, n*int64(atoms*wide), int64(wide)
				if PlantInlineAsBytes {
					fl.size = n
				}
			}
		}
		a := fl.align
		if pack > 0 && int64(pack) < a {
			a = int64(pack)
		}
		off = (off + a - 1) / a * a
		fl.off = off
		off += fl.size
		if a > f.align {
			f.align = a
		}
		f.fields = append(f.fields, fl)
	}
	f.size = (off + f.align - 1) / f.align * f.align
	// the record view's order, the labels sorted by spelling, as RecordFields
	for _, l := range labels {
		for i, m := range lay.Fields {
			if m == l {
				f.canonical = append(f.canonical, i)
			}
		}
	}
	return f, nil
}

// dataModel is the triple's data model, ILP32 or LLP64 (ADR 0122 item 2): a
// pointer of 4 bytes or of 8, long 4 on both Windows triples.
func (tg *Target) dataModel() string {
	if n, err := tg.cSize("ptr"); err == nil && n == 4 {
		return "ILP32"
	}
	return "LLP64"
}

// cSize is an LLVM scalar's size in bytes on this triple: iw is w/8, and a
// pointer the triple's ISA word, 8 bytes on x86_64 and 4 on i686, which is the
// data model's pointer width (LLP64 and ILP32, ADR 0122 item 2, 0124).
func (tg *Target) cSize(ll string) (int64, error) {
	switch ll {
	case "i8":
		return 1, nil
	case "i16":
		return 2, nil
	case "i32", "float":
		return 4, nil
	case "half", "bfloat":
		return 2, nil
	case "i64", "double":
		return 8, nil
	case "ptr":
		bits, err := tg.DigitBits()
		if err != nil {
			return 0, fmt.Errorf("a struct holding a pointer has no layout: %v", err)
		}
		return int64(bits / 8), nil
	}
	return 0, fmt.Errorf("an LLVM %s has no size this layout states", ll)
}

// optionPrims registers the loader's primitives an Option leaf of the record
// rec needs at a C struct (ADR 0164, core/outcell.go): a C string's bytes, NULL
// at each kind, and NULL's test, the LLVM layer's own `null` and `is_null`
// typed at the kind.
func (tg *Target) optionPrims(rec string) { tg.optionLeafPrims(core.RecordLeafTypes(rec)) }

// optionLeafPrims is optionPrims of the leaves alone.
func (tg *Target) optionLeafPrims(leaves []string) {
	null, ok1 := tg.Prims.Get("llvm.null")
	isNull, ok2 := tg.Prims.Get("llvm.is-null")
	if !ok1 || !ok2 {
		return
	}
	add := func(p Prim) {
		if _, have := tg.Prims.Get(p.Name); !have {
			tg.SetPrim(p.Name, p)
			tg.Names = append(tg.Names, p.Name)
		}
	}
	for _, ty := range leaves {
		x := core.OptionElem(ty)
		switch {
		case x == "":
		case x == "string":
			// s ↦ s + 8, the string's bytes (llvm.md §4), a C string's pointer
			add(Prim{Name: core.CStringBytesName, Args: []string{"string"}, Names: []string{"s"}, Result: "ptr",
				Kind: "expr", Form: "getelementptr inbounds i8, %1, i64 8", Pure: true})
			add(Prim{Name: core.NullName("ptr"), Result: "ptr", Kind: "expr", Form: null.Form, Pure: true})
		default:
			add(Prim{Name: core.NullName(x), Result: x, Kind: "expr", Form: null.Form, Pure: true})
			add(Prim{Name: core.IsNullName(x), Args: []string{x}, Names: isNull.Names, Result: "bool",
				Kind: "expr", Form: isNull.Form, Pure: true})
		}
	}
	sort.Strings(tg.Names)
}

// FieldLayout is a C type's fields in their C order with each one's offset,
// and its size and alignment: what clang's layout is compared with.
func (tg *Target) FieldLayout(name string) ([]string, []int64, int64, int64, error) {
	k, _, ok := tg.CStruct(name)
	if !ok {
		return nil, nil, 0, 0, fmt.Errorf("%s has no C layout", name)
	}
	f, err := tg.fold(k)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	offs := make([]int64, len(f.fields))
	for i, fl := range f.fields {
		offs[i] = fl.off
	}
	return tg.Layouts[k].Fields, offs, f.size, f.align, nil
}

// Cross is how a leaf's value crosses, as CType says of its set: "trunc" for an integer narrower than the word, "float" for a double held narrower in memory (ADR 0291), "" as it is.
func (l LeafLayout) Cross() string {
	switch {
	case l.Trunc:
		return "trunc"
	case l.LL == "float" || l.LL == "half" || l.LL == "bfloat":
		return "float"
	}
	return ""
}
