package ir

import "github.com/hamzamez/oroboros/core"

// A LITERAL JOINED WITH A TEXT MADE HERE IS OWNED WITH IT. `case m[k] { 'some(s) -> s; 'none -> "?" }`, `if c { "a" ++ s } else { "b" }`, a loop begun at "" that appends: each is a text made here on some paths and a
// literal on the others, and was no one's, so what was made was lost. But who ends a text asks the count, and a literal, which lies in the program's own image, has none and is never given back (llvm/shares). So
// giving back a join of the two is right on every path, and a literal is owned by whoever has it: the unit of ownership's product. Such a text's end is always the one that asks, `release-text` or a word's.
//
// It is a text's alone: where the bytes of one leave the function as a table, whoever ends them asks no count (asBytes).

// PlantLiteralNobodys has such a join be no one's, as before (TestATextOrALiteralIsGivenBack). PlantLiteralUnasked gives one back as a text made here (the same: W11 refuses it).
var PlantLiteralNobodys, PlantLiteralUnasked bool

// nobodys says v is a literal, which any table of texts may hold and end.
func (c *relCtx) nobodys(v V) bool {
	d := c.defOf[v]
	if d == nil || d.Op != OConst || d.Lit == nil || d.Lit.Kind != core.KStr {
		return false
	}
	return d.Lit.Str == "" || termRealized(c.tg, releaseText) && !PlantLiteralNobodys
}

// literalInto says s, one of the values v joins, is a literal and v a text.
func (c *relCtx) literalInto(v, s V) bool {
	if !c.nobodys(s) || !isString(c.f.Types[v]) || !termRealized(c.tg, releaseText) || PlantLiteralNobodys {
		return false
	}
	if c.leaving == nil {
		find := c.classes()
		bytes := c.asBytes(find)
		c.leaving = func(v V) bool { return bytes[find(v)] }
	}
	return !c.leaving(v)
}

// someMade are the values of which one made here is among those they join.
func (c *relCtx) someMade() map[V]bool {
	is := map[V]bool{}
	for v := range c.births {
		is[v] = true
	}
	for changed := true; changed; {
		changed = false
		for v, from := range c.edges {
			for _, s := range from {
				if !is[v] && is[s] {
					is[v], changed = true, true
				}
			}
		}
	}
	return is
}
