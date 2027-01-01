package golang

import (
	"slices"
	"strconv"

	"github.com/hamzamez/oroboros/ir"
)

// PlantCopiedByPlaces copies a table a place at a time, as before (TestACopyIsOneOperation), and PlantCopiedWhole all of the table for its first places.
var PlantCopiedByPlaces, PlantCopiedWhole bool

// copied prints the copy of a table that begins at r's i-th statement, `append([]T{}, t[:n]...)`, or `make` and `copy` where n is a number, and says which statement ends it. The two are held alike, and what is in them is a value and never written into: a number of any size
// is an object here, that a buffer may go on writing in.
func (p *printer) copied(r *ir.Region, i int) (int, bool) {
	s := &r.Stmts[i]
	if s.Op != ir.OTabulate && s.Op != ir.ONew || PlantCopiedByPlaces || !p.pl.Live(s) {
		return 0, false
	}
	c, ok := p.pl.CopiedAt(r, i)
	if !ok || !slices.Contains([]string{"[]int", "[]uint64", "[]int32", "[]uint32", "[]int16", "[]uint16", "[]int8", "[]byte", "[]uint8", "[]bool", "[]float64", "[]float32", "[]string"}, p.typeOf(c.To)) || p.typeOf(c.Of) != p.typeOf(c.To) {
		return 0, false
	}
	from, n := p.ref(c.Of), p.ref(c.N)
	if n != "len("+from+")" && !PlantCopiedWhole {
		from += "[:" + n + "]"
	}
	if sp, ok := p.spare[c.New]; ok && c.New != nil { // the loop's one buffer, taken again
		p.line("copy(%s, %s)", sp, from)
		p.line("%s := %s", p.name(c.To), sp)
	} else if _, err := strconv.Atoi(n); err == nil { // so many places, known to Go: it moves them without a call, where append asks how much there is room for (copyfree-2027-01-01)
		p.line("%s := make(%s, %s)", p.name(c.To), p.typeOf(c.To), n)
		p.line("copy(%s, %s)", p.name(c.To), from)
	} else {
		p.line("%s := append(%s{}, %s...)", p.name(c.To), p.typeOf(c.To), from)
	}
	if p.pl.Uses[c.To] == 0 {
		p.line("_ = %s", p.name(c.To))
	}
	return c.Last, true
}
