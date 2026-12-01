package core

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// A STRUCT THE HOST KEEPS THE ADDRESS OF (ADR 0191, views-finish-research §4: FindTextA keeps &fr, writes the
// text into fr's buffer as the user types, and posts the window a message that carries &fr).
//
// THE ALGEBRA. `fr ∈ T inout kept` is {fr ↦ _} F {emp}: the view is taken and not given back, so the memory must
// outlive every message, and it is the entry point's own block's, as a kept function's state is (core/kept.go,
// Theorem 1): one, static, ADR 0133's slot. What is new is that the host reads and writes the slot too, so the slot
// is held AS THE HOST HOLDS IT: T's C layout (Theorem L), its determined fields the layout's, its buffers static. A
// slot's leaf is then a load or a store at the layout's offset, an Option's section and retraction (ADR 0164), and a
// table field's read its copy, a value, since what the host writes next is another.
//
// THE PROTOCOL NEEDS NO EPOCH. The host runs inside a call the program makes (Theorem L of the window note): every
// write of the host's is inside one, and a slot's read is an effect in program order, so what a read finds is what the
// last call left. A field the program writes is written in place, and the rest of the struct is as it was.

// SAddrName is a slot's address, (#saddr (#sref N)), at a parameter the host keeps.
const SAddrName = "#saddr"

// hostMark separates a host slot's name from its C type and its tables' lengths: the name carries both, so a
// program reprints from its text alone (ADR 0038).
const hostMark = "@"

// IsHostSlot says slot n is held in a C struct's layout.
func IsHostSlot(n string) bool { return strings.Contains(n, hostMark) }

// HostSlotName is slot n's primitive op of the whole struct: its address or its constants' store.
func HostSlotName(n, op string) string { return n + "~0~" + op }

// HostSlot reads a host slot's name: its C type, and by leaf each table's length.
func HostSlot(n string) (ctype string, lens map[int]int64, ok bool) {
	parts := strings.Split(n, hostMark)
	if len(parts) != 3 {
		return "", nil, false
	}
	lens = map[int]int64{}
	for _, f := range strings.Split(parts[2], "_") {
		if f == "" {
			continue
		}
		a, b, _ := strings.Cut(f, ".")
		j, e1 := strconv.Atoi(a)
		l, e2 := strconv.ParseInt(b, 10, 64)
		if e1 != nil || e2 != nil {
			return "", nil, false
		}
		lens[j] = l
	}
	return parts[1], lens, true
}

// tableMark separates a program slot's name from the lengths of its tables, `main~slot1=1.128`, as hostMark does a host
// slot's: a table [0, N) → V is N cells, so a leaf that is one is N of them, and N is in the name, which an IR file's calls carry.
const tableMark = "="

// SlotTables are the lengths of slot n's tables, by leaf.
func SlotTables(n string) map[int]int64 {
	if _, lens, ok := HostSlot(n); ok {
		return lens
	}
	_, ls, ok := strings.Cut(n, tableMark)
	if !ok {
		return nil
	}
	_, lens, _ := HostSlot("x" + hostMark + "x" + hostMark + strings.ReplaceAll(ls, ":", "."))
	return lens
}

// IsTableSlot says slot n has a table among its leaves.
func IsTableSlot(n string) bool { return strings.Contains(n, tableMark) }

// slotName is a program slot's name with the length of each table its initial value gives one of its leaves.
func (p *Program) slotName(base, set, x string, init *Term) (string, error) {
	if !IsRecord(set) || PlantSlotNoTable {
		return base, nil
	}
	ls, err := p.slotLens(recordLeaves("", set, nil), x, init, "a callback's state")
	if err != nil || ls == "" {
		return base, err
	}
	return base + tableMark + strings.ReplaceAll(ls, ".", ":"), nil
}

// PlantSlotNoTable keeps no table in a callback's state, as before (TestAWindowKeepsATable).
var PlantSlotNoTable bool

// keptStructs are the declarations that keep a struct, each with its parameters' C types.
func keptStructs(p *Program) map[string]map[int]string {
	out := map[string]map[int]string{}
	for n, d := range p.Cells {
		for j, i := range d.Kept {
			if out[n] == nil {
				out[n] = map[int]string{}
			}
			out[n][i] = d.KeptTypes[j]
		}
	}
	return out
}

// keptStructPositions are keptStructs and what is handed on to one: a definition's cell parameter its body
// passes there, the least fixpoint, as a kept function's is (keptPositions).
func keptStructPositions(p *Program) map[string]map[int]string {
	kept := keptStructs(p)
	if len(kept) == 0 || PlantKeptNotHandedOn {
		return kept
	}
	for grew := true; grew; {
		grew = false
		for _, q := range p.Order {
			d, sig := p.Defs[q], p.Sigs[q]
			if d == nil || d.Kind != KFn || sig == nil || len(sig.Params) != len(d.Params) {
				continue
			}
			at := map[string]int{}
			for i, x := range d.Params {
				if IsCell(sig.Params[i].Type) {
					at[x] = i
				}
			}
			var walk func(t *Term)
			walk = func(t *Term) {
				if t == nil {
					return
				}
				if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName {
					for i, c := range kept[t.Kids[0].Name] {
						if i+1 < len(t.Kids) && t.Kids[i+1].Kind == KName {
							if j, ok := at[t.Kids[i+1].Name]; ok && kept[q][j] == "" {
								if kept[q] == nil {
									kept[q] = map[int]string{}
								}
								kept[q][j], grew = c, true
							}
						}
					}
				}
				if t.Kind == KFn {
					walk(t.Body())
					return
				}
				for _, k := range t.Kids {
					walk(k)
				}
			}
			walk(d.Body())
		}
	}
	return kept
}

// keptStruct decides the argument a of a parameter the host keeps, in q: a cell of the entry point's own block, or
// the definition's own cell parameter, whose caller is asked the same.
func (p *Program) keptStruct(q string, a *Term, find func(x string) (kind string, once, ok bool), ctype string) error {
	if headIs(a, SAddrName) && len(a.Kids) == 2 {
		a = a.Kids[1]
	}
	refuse := func(x, why string) error {
		return fmt.Errorf("a host keeps the address of the struct it is given here, and %s %s: it takes a `var` of the "+
			"entry point's own block, one for the whole run (ADR 0191)", x, why)
	}
	if a.Kind != KName {
		return refuse(ShowTerm(a), "is a value")
	}
	kind, once, ok := find(a.Name)
	switch {
	case !ok:
		return refuse(Spell(a.Name), "is no cell in scope")
	case kind == "inout":
		return nil // handed on
	case kind == "buffer":
		return refuse(Spell(a.Name), "is a buffer")
	case !once && !PlantKeptAnywhere:
		return refuse(Spell(a.Name), "is of a scope that runs more than once, or is not the entry point's")
	}
	key := q + "\x00" + a.Name
	if c := p.hostCells[key]; c != "" && c != ctype {
		return refuse(Spell(a.Name), "is kept as "+ShowSet(c)+" and as "+ShowSet(ctype))
	}
	p.keptCells[key], p.hostCells[key] = true, ctype
	return nil
}

// markKept writes each struct argument a declaration keeps as its address, (#saddr x).
func (p *Program) markKept() {
	kept := keptStructs(p)
	if len(kept) == 0 {
		return
	}
	var walk func(t *Term) *Term
	walk = func(t *Term) *Term {
		if t == nil || len(t.Kids) == 0 {
			return t
		}
		c := *t
		c.Kids = make([]*Term, len(t.Kids))
		for i, k := range t.Kids {
			c.Kids[i] = walk(k)
		}
		if t.Kind == KApp && t.Kids[0].Kind == KName {
			for i := range kept[t.Kids[0].Name] {
				if i+1 < len(c.Kids) && (c.Kids[i+1].Kind == KName || c.Kids[i+1].Kind == KBound) {
					c.Kids[i+1] = App(Name(SAddrName), c.Kids[i+1])
				}
			}
		}
		return &c
	}
	for _, q := range p.Order {
		p.Defs[q] = walk(p.Defs[q])
	}
}

// hostSlotName is the slot's name with its C type and, by leaf, the length of each table its initial value gives a
// table field, which is the static buffer's and so a constant.
func (p *Program) hostSlotName(base, ctype, x string, init *Term) (string, error) {
	ls, err := p.slotLens(p.hostLeaves(ctype), x, init, "a struct a host keeps")
	if err != nil {
		return "", err
	}
	return base + hostMark + ctype + hostMark + ls, nil
}

// slotLens are the lengths of the tables init gives a slot's leaves, a name's part: each a constant, since the slot's memory
// is the program's for the whole run.
func (p *Program) slotLens(leaves []leaf, x string, init *Term, what string) (string, error) {
	fields := initFields(init, nil)
	var js []int
	lens := map[int]int64{}
	for j, lf := range leaves {
		if ArrayElem(lf.ty) == "" || IsCStringList(lf.ty) {
			continue
		}
		e := fields[strings.Join(lf.path, ".")]
		n, ok := p.tableLen(e)
		if !ok {
			return "", fmt.Errorf("%s.%s is a buffer of %s, whose memory is the program's for the whole "+
				"run, so its length is a constant: give it `alloc(array { e : k ∈ 0..n - 1 })` or a literal", Spell(x), strings.Join(lf.path, "."), what)
		}
		js, lens[j] = append(js, j), n
	}
	sort.Ints(js)
	var parts []string
	for _, j := range js {
		parts = append(parts, fmt.Sprintf("%d.%d", j, lens[j]))
	}
	return strings.Join(parts, "_"), nil
}

// hostLeaves are the leaves of the record a C type is.
func (p *Program) hostLeaves(ctype string) []leaf {
	for _, d := range p.Cells {
		for j, c := range d.KeptTypes {
			if c == ctype && j < len(d.KeptRecords) {
				return recordLeaves("", d.KeptRecords[j], nil)
			}
		}
	}
	return nil
}

// initFields are a record value's components by path.
func initFields(t *Term, path []string) map[string]*Term {
	out := map[string]*Term{}
	var walk func(t *Term, path []string)
	walk = func(t *Term, path []string) {
		if t != nil && t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == len(t.Kids)-1 {
			b := t.Kids[0].OpenWith(t.Kids[1:])
			if b.Kind == KApp && len(b.Kids) > 1 && headIs(b, RecName) {
				t = b
			}
		}
		if t != nil && headIs(t, RecName) && len(t.Kids) > 1 && t.Kids[1].Kind == KStr {
			for i, l := range strings.Fields(t.Kids[1].Str) {
				if i+2 < len(t.Kids) {
					walk(t.Kids[i+2], append(append([]string(nil), path...), l))
				}
			}
			return
		}
		out[strings.Join(path, ".")] = t
	}
	walk(t, path)
	return out
}

// tableLen is the length of a table written as a literal or a rule of a constant length.
func (p *Program) tableLen(t *Term) (int64, bool) {
	if t == nil {
		return 0, false
	}
	if headIs(t, "alloc") && len(t.Kids) == 2 {
		return p.tableLen(t.Kids[1])
	}
	if headIs(t, "array") {
		return int64(len(t.Kids) - 1), len(t.Kids) > 1
	}
	if headIs(t, "table") && len(t.Kids) >= 2 {
		return p.constInt(t.Kids[1], 8)
	}
	return 0, false
}

// constInt is a closed integer term's value: a literal, a constant of the program's, a sum or a difference.
func (p *Program) constInt(t *Term, depth int) (int64, bool) {
	if t == nil || depth < 0 {
		return 0, false
	}
	switch {
	case t.Kind == KInt:
		return t.Int, true
	case t.Kind == KName && p.Defs[t.Name] != nil:
		return p.constInt(p.Defs[t.Name], depth-1)
	case t.Kind == KApp && len(t.Kids) == 3 && (headIs(t, "+") || headIs(t, "-")):
		a, ok := p.constInt(t.Kids[1], depth-1)
		b, ok2 := p.constInt(t.Kids[2], depth-1)
		if headIs(t, "-") {
			b = -b
		}
		return a + b, ok && ok2
	}
	return 0, false
}

// hostPath is the slot and the path a projection of its read names, (#get "l" (#sget N)), `fr.l`.
func hostPath(t *Term) (n, path string, ok bool) {
	var labels []string
	for headIs(t, GetName) && len(t.Kids) == 3 && t.Kids[1].Kind == KStr {
		labels = append([]string{t.Kids[1].Str}, labels...)
		t = t.Kids[2]
	}
	if headIs(t, DerefPName) && len(t.Kids) == 2 && isSRef(t.Kids[1]) {
		t = App(Name(SGetName), t.Kids[1].Kids[1])
	}
	if headIs(t, SGetName) && len(t.Kids) == 2 && t.Kids[1].Kind == KStr &&
		(IsHostSlot(t.Kids[1].Str) || !PlantSlotReadWhole) {
		return t.Kids[1].Str, strings.Join(labels, "."), true
	}
	return "", "", false
}

// hostSlotRead is the field at path of host slot n, or the whole record: each leaf a load at its offset, an
// Option read back by its retraction, a table its copy.
func hostSlotRead(n, ty, path string) *Term {
	j := 0
	var build func(ty string, at []string) *Term
	build = func(ty string, at []string) *Term {
		labels, types := RecordFields(ty)
		kids := []*Term{Name(RecName), Str(strings.Join(labels, " "))}
		var found *Term
		for i, ct := range types {
			p := append(append([]string{}, at...), labels[i])
			here := strings.Join(p, ".")
			var v *Term
			if IsRecord(ct) {
				v = build(ct, p)
			} else {
				k := j
				j++
				v = hostLeafRead(n, k, ct)
			}
			switch {
			case here == path:
				return v
			case path != "" && strings.HasPrefix(path, here+"."):
				found = v
			}
			kids = append(kids, v)
		}
		if found != nil {
			return found
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	return build(ty, nil)
}

func hostLeafRead(n string, j int, ct string) *Term {
	get := App(Name(SlotLeafName(n, j, "get")))
	if x := OptionElem(ct); x != "" {
		return optionRetraction(get, x, func() string { return "#hs" })
	}
	if ArrayElem(ct) != "" && !IsCStringList(ct) {
		lens := SlotTables(n)
		if PlantKeptTableShared {
			return get
		}
		// its copy: a table is a value, and the host writes the buffer again
		copied := App(Name("alloc"), App(Name("table"), Int(lens[j]), Fn([]string{"#hk"}, App(Name("#hb"), Name("#hk")))))
		return App(Fn([]string{"#hb"}, copied), get)
	}
	return get
}

// hostSlotWrite stores v in host slot n: a field of it, where v is the slot's own value with one replaced, and
// otherwise every leaf.
func hostSlotWrite(n, ty string, v *Term) *Term {
	if out := hostFieldWrite(n, ty, v); out != nil {
		return out
	}
	var stores []*Term
	for j, lf := range recordLeaves("", ty, nil) {
		g := Name("#sv")
		for _, l := range lf.path {
			g = App(Name(GetName), Str(l), g)
		}
		stores = append(stores, hostLeafWrite(n, j, lf, g))
	}
	body := tupleOf(nil)
	for i := len(stores) - 1; i >= 0; i-- {
		body = App(Fn([]string{"#_"}, body), stores[i])
	}
	return App(Fn([]string{"#sv"}, body), v)
}

// hostFieldWrite is a write of a field alone, `fr.l := v`, D's ((fn (#wb) (#with "l" #wb v)) fr), v bound before it:
// the field stored, the rest of the struct as it is. nil for any other value, `fr with { l : e }` among them, which is
// the struct read and then written whole.
func hostFieldWrite(n, ty string, v *Term) *Term {
	// the same, reduced before the place was known: the place's read is an effect, so its binding is a let
	if headIs(v, "let") && len(v.Kids) == 3 && v.Kids[2].Kind == KFn {
		v = &Term{Kind: KApp, Kids: []*Term{v.Kids[2], v.Kids[1]}}
	}
	if v.Kind != KApp || len(v.Kids) != 2 || v.Kids[0].Kind != KFn || len(v.Kids[0].Params) != 1 ||
		v.Kids[0].Params[0] != "#wb" || PlantKeptWrittenWhole {
		return nil
	}
	if m, path, ok := hostPath(v.Kids[1]); !ok || m != n || path != "" {
		return nil
	}
	type put struct {
		path string
		v    *Term
	}
	var puts []put
	var walk func(t *Term, at []string) bool
	walk = func(t *Term, at []string) bool {
		if !headIs(t, WithName) || len(t.Kids) != 4 || t.Kids[1].Kind != KStr {
			b := t
			k := len(at)
			for ; k > 0 && headIs(b, GetName) && len(b.Kids) == 3 && b.Kids[1].Kind == KStr && b.Kids[1].Str == at[k-1]; k-- {
				b = b.Kids[2]
			}
			return k == 0 && b.Kind == KName && b.Name == "#wb" // the base, unchanged
		}
		p := append(append([]string{}, at...), t.Kids[1].Str)
		if headIs(t.Kids[3], WithName) {
			return walk(t.Kids[2], at) && walk(t.Kids[3], p)
		}
		puts = append(puts, put{strings.Join(p, "."), t.Kids[3]})
		return walk(t.Kids[2], at)
	}
	if !walk(openNamed(v.Kids[0]), nil) {
		return nil
	}
	body := tupleOf(nil)
	for _, q := range puts {
		done := false
		for j, lf := range recordLeaves("", ty, nil) {
			name := strings.Join(lf.path, ".")
			if name != q.path && !strings.HasPrefix(name, q.path+".") {
				continue
			}
			g := q.v
			for _, l := range lf.path[len(strings.Split(q.path, ".")):] {
				g = App(Name(GetName), Str(l), g)
			}
			body, done = App(Fn([]string{"#_"}, body), hostLeafWrite(n, j, lf, g)), true
		}
		if !done {
			return nil
		}
	}
	return body
}

// PlantKeptWrittenWhole writes every field for one, the buffers' copies with them (TestAStructTheHostKeeps).
var PlantKeptWrittenWhole bool

func hostLeafWrite(n string, j int, lf leaf, v *Term) *Term {
	set := func(x *Term) *Term { return App(Name(SlotLeafName(n, j, "set")), x) }
	name := strings.Join(lf.path, ".")
	if base, _, _ := strings.Cut(n, tableMark); !IsHostSlot(n) && len(lf.path) > 0 {
		name = base + "#" + name
	} else if !IsHostSlot(n) {
		name = base
	}
	if OptionElem(lf.ty) != "" {
		return set(optionSectionTerm(v, lf.ty, lf.path, func() func() string {
			k := 0
			return func() string { k++; return fmt.Sprintf("#ho%d", k) }
		}()))
	}
	if ArrayElem(lf.ty) != "" && !IsCStringList(lf.ty) {
		// the buffer is the struct's, so what is stored is the table's entries, and it has as many
		lens := SlotTables(n)
		cond := App(Name("="), App(Name("len"), Name("#ht")), Int(lens[j]))
		in := Name("#ht")
		if IsTableSlot(n) {
			in = slotClaim(name, lf.ty, in)
		}
		return App(Fn([]string{"#ht"}, App(Name(RequireWhereName), Str("len("+strings.Join(lf.path, ".")+")"), cond, set(in))), App(Name(SExtName), v))
	}
	return set(slotClaim(name, lf.ty, v))
}

// PlantKeptTableShared reads a buffer of a kept struct as the buffer and not its copy: what the host writes next
// changes a table the program already read (TestAStructTheHostKeeps).
var PlantKeptTableShared bool

// SExtName is a table stored in a slot's leaf, (#sext v): a rule there is its extension, as at any host's argument (ADR 0176),
// since what is stored is its entries.
const SExtName = "#sext"

// slotExt is (#sext v), v where it is no rule.
//
//go:noinline
func (e *Env) slotExt(v *Term, fuel *int) (*Term, error) {
	n, err := normalize(v, e, fuel)
	if err != nil {
		return nil, err
	}
	if headIs(n, "table") {
		return normalize(App(Name("alloc"), n), e, fuel)
	}
	return n, nil
}

// allocFields is a record value with each rule among its components its extension.
func allocFields(init *Term) *Term {
	for _, e := range initFields(init, nil) {
		if headIs(e, "table") {
			init = replaceTerm(init, e, App(Name("alloc"), e))
		}
	}
	return init
}

func replaceTerm(t, from, to *Term) *Term {
	if t == from {
		return to
	}
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = replaceTerm(k, from, to)
	}
	return &c
}

// PlantSlotReadWhole reads the whole of a callback's state for one component, as before: every leaf loaded, a table copied
// (TestAStatesComponentIsReadAlone).
var PlantSlotReadWhole bool

// passedAtNone says cell x is passed at no cell parameter of the program's.
func passedAtNone(p *Program, t *Term, x string, cellParams map[string][]int) bool {
	_, err := slotSet(p, t, x, cellParams)
	return err != nil && strings.Contains(err.Error(), "is passed to no cell")
}
