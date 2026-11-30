package emit

import (
	"fmt"
	"strings"

	"oroboros/core"
)

// A STRUCT THE HOST KEEPS IS ITS LAYOUT IN STATIC MEMORY (core/keptstruct.go): a global of the struct's bytes, one of
// each table field's buffer after its length (llvm.md §4), and a primitive for each thing done with them. All are
// impure: the host writes them inside any call it makes.

// RegisterHostSlot registers host slot n's primitives, and answers their names.
func (tg *Target) RegisterHostSlot(n string) ([]string, error) {
	if b, _ := tg.ResolveBackend(); b != "llvm" {
		return nil, fmt.Errorf("a struct a host keeps is a C struct, and target %s has none", tg.Name)
	}
	ctype, lens, ok := core.HostSlot(n)
	if !ok {
		return nil, fmt.Errorf("slot %s names no struct", n)
	}
	lay, err := tg.Layout(ctype)
	if err != nil {
		return nil, err
	}
	_, rec, ok := tg.CStruct(ctype)
	if !ok {
		return nil, fmt.Errorf("%s has no C layout", core.ShowSet(ctype))
	}
	if len(lay.Ptrs) > 0 {
		return nil, fmt.Errorf("%s holds a nested struct's address, and a struct a host keeps with one is not built", core.ShowSet(ctype))
	}
	g := fmt.Sprintf("@%q", n)
	buf := func(j int) string { return fmt.Sprintf("@%q", fmt.Sprintf("%s~%d~buf", n, j)) }
	at := func(off int64) string { return fmt.Sprintf("ptr getelementptr (i8, ptr %s, i64 %d)", g, off) }
	decls := []string{fmt.Sprintf("%s = internal global [%d x i8] zeroinitializer, align 8", g, lay.Extent)}
	types := core.RecordLeafTypes(rec)
	for j := range lay.Leaves {
		if l, ok := lens[j]; ok {
			decls = append(decls, fmt.Sprintf("%s = internal global { i64, [%d x i8] } { i64 %d, [%d x i8] zeroinitializer }, align 8",
				buf(j), l, l, l))
		}
	}
	decl := strings.Join(decls, "\n")
	var names []string
	add := func(p Prim) {
		p.Import = decl
		tg.SetPrim(p.Name, p)
		names = append(names, p.Name)
	}
	add(Prim{Name: core.HostSlotName(n, "addr"), Result: "cell " + ctype, Kind: "expr",
		Form: fmt.Sprintf("getelementptr i8, ptr %s, i64 0", g)})
	var init []string
	for _, k := range lay.Consts {
		if PlantKeptStructUninit {
			continue
		}
		init = append(init, fmt.Sprintf("store %s %d, %s, align 1", k.LL, k.Value, at(k.Offset)))
	}
	for j, lf := range lay.Leaves {
		if lf.Inline > 0 || lf.CStr {
			return nil, fmt.Errorf("a struct a host keeps with an inline array or a string is not built: %s", core.ShowSet(ctype))
		}
		if l, ok := lens[j]; ok {
			init = append(init, fmt.Sprintf("store ptr getelementptr (i8, ptr %s, i64 8), %s, align 1", buf(j), at(lf.Offset)))
			for _, k := range lay.Lens {
				if k.Of == j {
					init = append(init, fmt.Sprintf("store %s %d, %s, align 1", k.LL, l, at(k.Offset)))
				}
			}
			get := core.SlotLeafName(n, j, "get")
			add(Prim{Name: get, Result: types[j], Kind: "expr", Form: fmt.Sprintf("getelementptr i8, ptr %s, i64 0", buf(j)),
				Ensures: core.App(core.Name("="), core.App(core.Name("len"), core.Name(core.ResultName)), core.Int(l))})
			var copy []string
			for i := int64(0); i < l; {
				w := int64(8)
				for w > l-i {
					w /= 2
				}
				copy = append(copy,
					fmt.Sprintf("%%%%f%d%%u = getelementptr i8, %%1, i64 %d", i, 8+i),
					fmt.Sprintf("%%%%v%d%%u = load i%d, ptr %%%%f%d%%u, align 1", i, 8*w, i),
					fmt.Sprintf("store i%d %%%%v%d%%u, ptr getelementptr (i8, ptr %s, i64 %d), align 1", 8*w, i, buf(j), 8+i))
				i += w
			}
			add(Prim{Name: core.SlotLeafName(n, j, "set"), Args: []string{types[j]}, Names: []string{"t"}, Unwritten: map[string]bool{"t": true}, Back: map[string]bool{"t": true}, Result: core.UnitType, Kind: "stmt",
				Form: strings.Join(copy, "\n")})
			continue
		}
		ty := core.CLeafType(types[j])
		get, set := core.SlotLeafName(n, j, "get"), core.SlotLeafName(n, j, "set")
		if !lf.Trunc {
			add(Prim{Name: get, Result: ty, Kind: "expr", Form: fmt.Sprintf("load %s, %s, align 1", lf.LL, at(lf.Offset))})
			add(Prim{Name: set, Args: []string{ty}, Names: []string{"v"}, Result: core.UnitType, Kind: "stmt",
				Form: fmt.Sprintf("store %%1, %s, align 1", at(lf.Offset))})
			continue
		}
		ext := "zext"
		if lf.Signed {
			ext = "sext"
		}
		add(Prim{Name: get, Result: ty, Kind: "expr",
			Form: fmt.Sprintf("%%%%c%%u = load %s, %s, align 1\n%%r = %s %s %%%%c%%u to i64", lf.LL, at(lf.Offset), ext, lf.LL)})
		add(Prim{Name: set, Args: []string{ty}, Names: []string{"v"}, Result: core.UnitType, Kind: "stmt",
			Form: fmt.Sprintf("%%%%c%%u = trunc %%1 to %s\nstore %s %%%%c%%u, %s, align 1", lf.LL, lf.LL, at(lf.Offset))})
	}
	add(Prim{Name: core.HostSlotName(n, "init"), Result: core.UnitType, Kind: "stmt", Form: strings.Join(append(init, ""), "\n")})
	return names, nil
}

// PlantKeptStructUninit writes none of a kept struct's constants: its size is 0, and the host refuses it
// (TestAStructTheHostKeeps).
var PlantKeptStructUninit bool
