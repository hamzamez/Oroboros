package eval

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A HOST'S STRUCT IS A RECORD LAID OUT (ADR 0128, llvm.md §6b): a reference to a region written with the record's leaves, each in its
// set and by its encoding, an Option's section at a pointer, a list of C strings their concatenation, a table its copy; and the record
// read back leaf by leaf after the call that wrote it.

// structRef is a reference to a record's encoding. lens is the set each table leaf's length is claimed in, copied says the host may
// write its tables.
func (e *ev) structRef(st, rec string, v Val, lens func(j int) string, copied bool) dyn {
	ty, _, ok := e.tg.CStruct(st)
	if !ok {
		e.refuse("a struct cell of %s, which has no C layout (llvm.md §6b)", st)
	}
	lay, err := e.tg.Layout(st)
	if err != nil {
		e.refuse("%v", err)
	}
	var args []ir.V
	for j, lf := range core.LeavesOf(rec) {
		x := e.along(v, lf.Path)
		set := ""
		if lens != nil {
			set = lens(j)
		}
		args = append(args, e.atom(e.leaf(x, lf, set, lay.Leaves[j].Rows, copied)))
	}
	r := e.one(ir.Stmt{Op: ir.OCellRef, Type: ty, Args: args})
	e.b.Declare(r.v, "cell "+ty)
	return r
}

// PlantFieldRowsAsHeld gives C, at a struct's field, a table of records in the order of the record's labels and not of the struct's (TestATableInARecordIsCsArray).
var PlantFieldRowsAsHeld bool

// structOf is the C struct that the cell argument i of a call is of.
func structOf(cd core.CellDecl, i int) string {
	st, _ := cd.StructAt(i)
	return st
}

// along is a record's component at a path.
func (e *ev) along(v Val, path []string) Val {
	for _, l := range path {
		v = e.get(v, l)
	}
	return v
}

// leaf is a record's component as its struct's field holds it.
func (e *ev) leaf(x Val, lf core.Leaf, set string, rows []int, copied bool) Val {
	path := lf.PathOf()
	switch o := core.OptionElem(lf.Type); {
	case strings.HasPrefix(lf.Type, core.CallbackPrefix):
		return e.kept(x, strings.TrimPrefix(lf.Type, core.CallbackPrefix))
	case o != "":
		return e.section(x, o, path)
	case core.IsCStringList(lf.Type):
		if !PlantCStringListUnfolded {
			if s, ok := e.cstringsAt(x, path); ok {
				return lit{core.Str(s)}
			}
		}
		f := e.eval(e.rd.exp(core.CStringListTerm(lf)), nil)
		return e.apply(f, []Val{x})
	case core.ArrayElem(lf.Type) != "":
		x = e.asDouble(x, lf.Type) // a cell's, and one of a struct only read is so already (asDoubles)
		n := e.length(x)
		if set != "" {
			if p, args, _ := e.formula(func() Val { return prop{e.inSet(n, set)} }); p != nil {
				said := "the claim len(" + path + ") ∈ " + core.ShowSet(set) // the field's length, said as its claim
				e.requireSaying(p, args, core.ClaimDef, e.what(p, args)+" at len("+path+")", said+" is not proven", said+" is false")
			}
		}
		if rows != nil && !PlantFieldRowsAsHeld {
			if copied && len(rows) > 1 { // what C writes there is read back out of the copy, and the program's own table stays as it is
				return e.interleave(e.table(e.read(x)), rows)
			}
			if !copied {
				return e.asRows(x, rows)
			}
		}
		if !copied {
			return x
		}
		return e.tabulate(rule{n: n, f: x})
	}
	x = e.asDouble(x, lf.Type)
	e.owesFormat(x, lf.Type, core.ClaimDef, path)
	return e.in(x, lf.Type, core.ClaimDef, path)
}

// A LIST OF C STRINGS AT A CONSTANT IS A CONSTANT (ADR 0163): E(s₁, …, sₙ) = s₁·0 ⋯ sₙ·0 is a homomorphism of the free monoid, so at
// a table every entry of which is a literal it is the literal string, and each part's claim, nulfree(s) ∧ s != "", is decided on
// that entry: a part that breaks it is named by its index, `lpstrFilter[0][0]`, and the claim is false, not undecided. A table
// with an entry staging does not know is E's term, its loop over the table at run time. PlantCStringListUnfolded takes the
// loop at a constant too, its claims undecided again (TestAListOfCStringsAtAConstantIsAConstant).
func (e *ev) cstringsAt(x Val, path string) (string, bool) {
	g, ok := e.read(x).(graph)
	if !ok {
		return "", false
	}
	str := func(v Val) (string, bool) {
		if l, ok := e.read(v).(lit); ok && l.t.Kind == core.KStr {
			return l.t.Str, true
		}
		return "", false
	}
	type part struct {
		at string
		k  int
		s  string
	}
	var parts []part
	for k, el := range g.vs {
		at := fmt.Sprintf("%s[%d]", path, k)
		if t, ok := e.read(el).(tup); ok {
			for c, v := range t.vs {
				s, ok := str(v)
				if !ok {
					return "", false
				}
				parts = append(parts, part{fmt.Sprintf("%s[%d]", at, c), k, s})
			}
			continue
		}
		s, ok := str(el)
		if !ok {
			return "", false
		}
		parts = append(parts, part{at, k, s})
	}
	var b strings.Builder
	for _, p := range parts {
		if !core.PlantCStringPartUnclaimed {
			entry, whole := fmt.Sprintf("%s[%d]", path, p.k), e.showVal(g.vs[p.k])
			if strings.ContainsRune(p.s, 0) {
				e.refuse("%s requires nulfree(%s), which is false: %s is %s", path, p.at, entry, whole)
			}
			if p.s == "" {
				e.refuse("%s requires %s != \"\", which is false: %s is %s", path, p.at, entry, whole)
			}
		}
		b.WriteString(p.s)
		if !core.PlantCStringNulDropped {
			b.WriteByte(0)
		}
	}
	return b.String(), true
}

// PlantCStringListUnfolded encodes a constant list of C strings by E's loop, as a run-time list is.
var PlantCStringListUnfolded bool

// section is s : Option(X) → the pointer, NULL for none (ADR 0164).
func (e *ev) section(v Val, x, path string) Val {
	t, ok := v.(tup)
	if !ok || len(t.vs) != 2 {
		e.refuse("%s is an Option, and is given %s", path, e.kindSaid(v))
	}
	some := e.global(core.SomeTag())
	return e.branch(e.prim("=", []Val{t.vs[0], some}), func() Val {
		if x != "string" {
			return t.vs[1]
		}
		if p, args, _ := e.formula(func() Val { return e.logicPrim("nulfree", []Val{t.vs[1]}) }); p != nil {
			e.require(p, args, path, e.what(p, args))
		}
		return e.prim(core.CStringBytesName, []Val{t.vs[1]})
	}, func() Val {
		if x == "string" {
			return e.prim(core.NullName("ptr"), nil)
		}
		return e.prim(core.NullName(x), nil)
	})
}

// retraction is r : the pointer → Option(X), NULL's none, its tag computed.
func (e *ev) retraction(h Val, x string) Val {
	tag := e.branch(e.prim(core.IsNullName(x), []Val{h}), func() Val { return e.global(core.NoneTag()) }, func() Val { return e.global(core.SomeTag()) })
	return tup{vs: []Val{tag, h}}
}

// readBack is the record a struct's region holds, each leaf read; a leaf the host only reads is what was written.
func (e *ev) readBack(r dyn, rec, st string, before Val, lens func(j int) string, gives map[string]emit.Prim, answer Val) Val {
	lay, err := e.tg.Layout(st)
	if err != nil {
		e.refuse("%v", err)
	}
	j := 0
	var build func(ty string, path []string) Val
	build = func(ty string, path []string) Val {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for i, t := range ts {
			p := append(append([]string(nil), path...), ls[i])
			if core.IsRecord(t) {
				vs[i] = build(t, p)
				continue
			}
			read := func() Val {
				d := e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{e.name(r.v)}, Lit: core.Int(int64(j))})
				if g, given := gives[strings.Join(p, ".")]; given { // said to be new (emit/parts.go)
					e.b.Declare(d.v, g.Result)
					s := ir.Stmt{Op: ir.OCall, Name: g.Name, Args: []ir.V{d.v}}
					if g.When != nil {
						s.Args = append(s.Args, e.atom(answer))
					}
					d = e.one(s)
				}
				if core.ArrayElem(t) != "" { // the copy the call was given, of the length it had
					if lens != nil {
						if n, fixed := core.FixedLenOf(lens(j)); fixed {
							if e.lens == nil {
								e.lens = map[ir.V]Val{}
							}
							n *= int64(max(1, len(lay.Leaves[j].Rows))) // the one column has each record's fields beside each other
							e.lens[d.v] = integer(n)
							e.saysLen(d, n)
						}
					}
					back := e.known(d.v, t)
					if tb, ok := back.(tab); ok && tb.strided && !PlantFieldRowsAsHeld {
						tb.at = lay.Leaves[j].Rows
						back = tb
					}
					if before != nil {
						e.sameLen(back, e.along(before, p))
					}
					return back
				}
				if core.OptionElem(t) == "" {
					return e.known(d.v, t)
				}
				return d
			}
			switch x := core.OptionElem(t); {
			case (t == "string" || x == "string" || core.IsCStringList(t) || strings.HasPrefix(t, core.CallbackPrefix)) && before != nil:
				vs[i] = e.along(before, p)
			case x != "":
				vs[i] = e.retraction(read(), x)
			default:
				vs[i] = read()
			}
			j++
		}
		return rec_(ls, vs)
	}
	return build(rec, nil)
}

func rec_(ls []string, vs []Val) Val { return rec{ls, vs} }

// zeroLeaves is a struct's zero with its inline arrays tables of zeros, where the host's bytes are read back into.
func (e *ev) zeroLeaves(d core.CellDecl, i int, rec_ string) Val {
	j := 0
	var build func(ty string) Val
	build = func(ty string) Val {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for k, t := range ts {
			if core.IsRecord(t) {
				vs[k] = build(t)
				continue
			}
			if n, fixed := core.FixedLenOf(d.LenAt(i, j)); fixed {
				vs[k] = e.tabulate(rule{n: integer(n), f: e.zerosOf(t, n)})
			} else if strings.HasPrefix(t, "int") {
				vs[k] = integer(0)
			} else if x := core.OptionElem(t); x != "" {
				vs[k] = e.global(core.NoneName())
			} else {
				vs[k] = absent{}
			}
			j++
		}
		return rec{ls, vs}
	}
	return build(rec_)
}

// zerosOf is n zeros of the elements of t, a table's set.
func (e *ev) zerosOf(t string, n int64) Val {
	el := core.ArrayElem(t)
	if !core.IsRecord(el) && !e.tg.IsHostDouble(el) {
		return zeroRule
	}
	zero := func(ty string) Val {
		if e.tg.IsHostDouble(ty) {
			return lit{core.Decimal(core.DecOfFloat64(0))}
		}
		return integer(0)
	}
	z := zero(el)
	if core.IsRecord(el) { // of one C type each, so a field's is a number's
		ls, ts := core.RecordFields(el)
		r := rec{ls, make([]Val, len(ts))}
		for i, f := range ts {
			r.vs[i] = zero(f)
		}
		z = r
	}
	return graph{vs: slices.Repeat([]Val{z}, int(n))}
}

// zeroRule is the rule of a table of zeros.
var zeroRule = clo{lam: Lam{id: -1, Params: []string{"_"}, Body: Lit{T: core.Int(0)}}}

// inStructs encodes each `_In_` struct argument (ADR 0130): a reference to a fresh copy, which the host only reads.
func (e *ev) inStructs(name string, as []Val) []Val {
	ins := e.prog.env.InStructs(name)
	if len(ins) == 0 {
		return as
	}
	out := append([]Val(nil), as...)
	for _, in := range ins {
		if in.Index >= len(out) {
			continue
		}
		v := e.read(out[in.Index])
		r, ok := v.(rec)
		if !ok {
			e.refuse("argument %d of %s is %s, and is given %s", in.Index+1, core.ShowName(name), core.ShowSet(in.CType), e.kindSaid(v))
		}
		e.labels(r, in.Rec, "")
		out[in.Index] = e.structRef(in.CType, in.Rec, r, func(j int) string {
			if n := in.Fixed[j]; n > 0 {
				return core.FixedLen(n)
			}
			return ""
		}, false)
	}
	return out
}

// sameLen assumes two tables are as long as each other.
func (e *ev) sameLen(a, b Val) {
	p, args, _ := e.formula(func() Val { return e.logicCompare("eq", e.length(a), e.length(b)) })
	if p != nil {
		e.assumeThat(p, args, "a table's copy")
	}
}

// refersTo remembers what a cell held when its reference was made.
func (e *ev) refersTo(r dyn, held Val) {
	if e.refOf == nil {
		e.refOf = map[ir.V]Val{}
	}
	e.refOf[r.v] = held
}

// PlantPartTakenOfTheAddress looks for the part a call takes in the address of a struct it writes in place, as before (TestWhatACStructOwns).
var PlantPartTakenOfTheAddress bool

// partsTaken gives up what a call says it takes of the structs it was given, `where t.id ↦ _`, now that it has had them (emit/parts.go).
func (e *ev) partsTaken(name string, p emit.Prim, as []Val) {
	for i := range p.Args {
		for _, l := range slices.Sorted(maps.Keys(e.tg.StructParts(name, i, true))) {
			g := e.tg.StructParts(name, i, true)[l]
			of := e.read(as[i])
			if d, ok := of.(dyn); ok && e.refOf[d.v] != nil && !PlantPartTakenOfTheAddress { // a struct it writes in place: what was there before the call
				of = e.refOf[d.v]
			}
			x := e.along(of, strings.Split(l, "."))
			e.b.Call(e.cur.Region, g.Name, g, []ir.V{e.atom(e.known(e.atom(x), g.Args[0]))})
		}
	}
}

// PlantPartsNotTaken forgets that a call takes a part (TestWhatACStructOwns).
var PlantPartsNotTaken bool

// saysLen says in the program that d, a part of what the host wrote, is n long, where a body may be given it. Here it is known, and folded; the body has it from what its calls give, which is read off the program (ir.SetsIn).
// PlantPartsLengthUnsaid.
func (e *ev) saysLen(d dyn, n int64) {
	if e.prog.closing == nil || e.logic != nil || PlantPartsLengthUnsaid {
		return
	}
	is := e.one(ir.Stmt{Op: ir.OEq, Args: []ir.V{e.one(ir.Stmt{Op: ir.OLen, Args: []ir.V{d.v}}).v, e.atom(integer(n))}})
	e.emit(ir.Stmt{Op: ir.OAssume, Args: []ir.V{is.v}})
}

// PlantPartsLengthUnsaid leaves it to staging alone (TestABodyIsGivenAPartOfAKnownLength).
var PlantPartsLengthUnsaid bool
