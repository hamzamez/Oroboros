package emit

import (
	"fmt"
	"maps"

	"github.com/hamzamez/oroboros/core"
)

// A TABLE OF A C TYPE'S ELEMENTS IS C's ARRAY OF THEM (ADR 0323). Let E be a C type's set and c(E) that type. C's T* to n of them is n values of sizeof(T) bytes, one after another, and a table t ∈ Array(E) is held as its elements one after
// another past its length. So &t[0] is the C pointer, with nothing copied, exactly where an element is held in sizeof(c(E)) bytes, as c(E) reads them. A table of bytes was the one such; it is so of each C type, an integer's and a float's, since
// the element of a full range is held in its own carrier (ADR 0189 item 5) and C's `float` in its memory (ADR 0291 item 5).
//
// A STRUCT OF k FIELDS OF ONE C TYPE is k values of it one after another, with no padding (C11 §6.7.2.1: each field at a multiple of its alignment, which is its size), so a table of such records is a table of k·n of that type: the currying
// Π_{(i,j) ∈ n×k} V ≅ Π_i Π_j V, in the layout's order of the fields.

// PlantTableOfBytesAlone gives C no table but one of bytes, as before (TestATableIsCsArray).
var PlantTableOfBytesAlone bool

// PlantRowsAsHeld gives C a record's fields in the order of their names, whatever its layout says (TestATableOfRecordsIsCsArrayOfStructs).
var PlantRowsAsHeld bool

// CElem is how a table of e is C's array: how many values an element of it is, each of bytes bytes; 0 of them where it is none.
func (tg *Target) CElem(e string) (atoms, bytes int) {
	if PlantTableOfBytesAlone || e == "" || core.ArrayElem(e) != "" || core.IsCell(e) {
		return 0, 0
	}
	if core.IsRecord(e) {
		one := ""
		for _, l := range core.RecordLeafTypes(e) {
			n, w := tg.CElem(l)
			if n != 1 || one != "" && l != one {
				return 0, 0
			}
			one, bytes = l, w
			atoms++
		}
		return atoms, bytes
	}
	ll, cross, _, ok := tg.CType(e)
	if !ok || cross != "" && cross != "trunc" && cross != "float" {
		return 0, 0
	}
	if w := map[string]int{"i8": 1, "i16": 2, "i32": 4, "i64": 8, "float": 4, "double": 8}[ll]; w > 0 {
		return 1, w
	}
	return 0, 0
}

// CTable is CElem of a table's own type.
func (tg *Target) CTable(ty string) (atoms, bytes int) { return tg.CElem(core.ArrayElem(ty)) }

// Flat is a table of records of one C type as the storage has it, `array record{x: S; y: S}` as `array S`; any other type is itself.
func (tg *Target) Flat(ty string) string {
	e := core.ArrayElem(ty)
	if !core.IsRecord(e) {
		return ty
	}
	if n, _ := tg.CElem(e); n == 0 {
		return ty
	}
	return ty[:len(ty)-len(e)] + core.RecordLeafTypes(e)[0]
}

// StoredLeaves is the sets of a C struct's leaves as the program holds them: a table of records in it is a table of their numbers, as one given by itself is (Flat).
func (tg *Target) StoredLeaves(rec string) []string {
	ts := core.RecordLeafTypes(rec)
	if PlantLeafTableAsRecords {
		return ts
	}
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = tg.Flat(t)
	}
	return out
}

// PlantLeafTableAsRecords reads a struct's table of records as one of records, which no storage is (TestAnInlineArrayIsOfAnyCType).
var PlantLeafTableAsRecords bool

// Rows is a table of a C struct at a parameter: the struct's set, and of each field in the order the record holds them its place in C's.
type Rows struct {
	Set string
	At  []int
}

// rowsLaid is q with the places of each such table's fields, or why C has no array of them.
func (tg *Target) rowsLaid(q *Prim) error {
	for i, a := range q.Args {
		if !core.IsRecord(core.ArrayElem(a)) {
			continue
		}
		r, ok := q.Rows[i]
		if !ok {
			return fmt.Errorf("%s is a table of records, and C's array of structs is laid out as a set with a layout says, `set P = record { x ∈ …, y ∈ … }` and `repr P c(x, y)` (ADR 0323)", core.ShowName(nameAt(q.Names, i)))
		}
		at, err := tg.rowsLayout(r.Set)
		if err != nil {
			return err
		}
		q.Rows = maps.Clone(q.Rows)
		q.Rows[i] = Rows{Set: r.Set, At: at}
	}
	return nil
}

// rowsLayout is, of each field of a table's record in the order the record holds them, its place in C's: what the layout of set says.
func (tg *Target) rowsLayout(set string) ([]int, error) {
	lay, err := tg.Layout(set)
	if err != nil {
		return nil, err
	}
	_, rec, _ := tg.CStruct(set)
	n, w := tg.CElem(rec)
	if n == 0 || len(lay.Leaves) != n || lay.Size != int64(n*w) || len(lay.Consts)+len(lay.Lens)+len(lay.Ptrs) > 0 {
		return nil, fmt.Errorf("a table of %s is C's array of them where its fields are all of one C type, and its are not (ADR 0323)", core.ShowSet(set))
	}
	at := make([]int, n)
	for i, l := range lay.Leaves {
		if at[i] = int(l.Offset) / w; PlantRowsAsHeld {
			at[i] = i
		}
	}
	return at, nil
}

// StoresNothingNew says that the call q leaves in its table i no element that was not in it: it says that it writes none there, or that each it leaves was one of them.
func StoresNothingNew(q Prim, i int) bool {
	return i < len(q.Names) && q.Unwritten[q.Names[i]] || KeepsElements(q, i)
}

// KeepsElements says that q's `ensure` has each element of its table i after the call one it had before it: `∀ p ∈ 0..len(x) - 1 : x'[p] ∈ elems(x)`, or equal to one,
// `x'[p] == x[len(x) - 1 - p]`, a table turned round.
func KeepsElements(q Prim, i int) bool {
	back := handedBack(q, i)
	if q.Ensures == nil || back == "" {
		return false
	}
	x := core.Name(q.Names[i])
	all := core.App(core.Name(".."), core.Int(0), core.App(core.Name("-"), core.App(core.Name("len"), x), core.Int(1))).String()
	for _, c := range conjuncts(q.Ensures) {
		if !isApp(c, core.ForallName, 2) || c.Kids[1].String() != all || c.Kids[2].Kind != core.KFn {
			continue
		}
		b := c.Kids[2]
		if len(b.Params) != 1 {
			continue
		}
		at, is := core.App(core.Name(back), core.Name(b.Params[0])).String(), b.Body()
		if is.String() == core.App(core.Name("elems"), x, core.App(core.Name(back), core.Name(b.Params[0]))).String() {
			return true
		}
		if isApp(is, "=", 2) && is.Kids[1].String() == at && is.Kids[2].Kind == core.KApp && len(is.Kids[2].Kids) == 2 && is.Kids[2].Kids[0].String() == x.String() {
			return true
		}
	}
	return false
}
