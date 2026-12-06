package core

import ()

// WHERE LABELS BECOME POSITIONS ON THE RESIDUAL (ADR 0128, data.md §4.7).
//
// The reducer erases every record it sees built: the δ-rules at a value, and
// the currying isomorphism at each binder a record reaches (a let, β, a loop's
// variable, a header). What it cannot see is a record stored as data, a table
// element read back through `t[i].l`: there the record's labels are its
// table's, known from the table's rule. So the residual, closed, first-order
// and monomorphic (ADR 0036), is walked once with each term's SHAPE, the label
// tree its record set has, computed forward from its values and the names they
// are bound to, and the bijection L ≅ {0 … n−1} is applied:
//
//	(#rec L e…)       the tuple of its leaves, nested records flattened by
//	                  associativity, A × (B × C) ≅ A × B × C
//	(#get l r)        r's leaf at l's position, or the tuple of l's leaves
//	(#with l r x)     the tuple of r's leaves with l's replaced by x's
//
// Then the residual is reduced again, so the tuple's own rules (β-tab, product
// flattening, a loop's exits) apply as to any tuple. A projection whose
// operand has no known shape is refused, saying where.

// shape is a term's record structure: a record's labels and each component's
// shape, or a table's element shape. nil is no record.
type shape struct {
	labels []string
	comps  []*shape
	elem   *shape
	parts  []*shape // a product of several values, not a record: its components' shapes
}

// PlantHeaderUnshaped reduces a definition with no label of its header's, as before: one lent a table of records that writes a
// component is decided nowhere (TestATableOfProductsOwesItsElements).
var PlantHeaderUnshaped bool
