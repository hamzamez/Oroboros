package core

import "strings"

// Leaf is a record set's leaf: its path and its set.
type Leaf struct {
	Path []string
	Type string
}

// LeavesOf are a record set's leaves in canonical order, depth first.
func LeavesOf(rec string) []Leaf {
	var out []Leaf
	for _, lf := range recordLeaves("", rec, nil) {
		out = append(out, Leaf{lf.path, lf.ty})
	}
	return out
}

// LenAt is the set the length of leaf j of the struct cell at argument i is claimed in, or "".
func (d CellDecl) LenAt(i, j int) string { return d.lenAt(i, j) }

// InlineAt reports whether the struct cell at argument i holds an inline array.
func (d CellDecl) InlineAt(i int) bool { return d.inlineAt(i) }

// FixedLenOf reads FixedLen back.
func FixedLenOf(set string) (int64, bool) { return fixedLen(set) }

// CStringListTerm is a list of C strings' encoding as a function of the list (ADR 0163).
func CStringListTerm(lf Leaf) *Term {
	c := &cellTr{}
	return Fn([]string{"#list"}, c.cstringList(Name("#list"), leaf{ty: lf.Type, path: lf.Path}))
}

// PathOf is a leaf's path as a message writes it.
func (l Leaf) PathOf() string { return strings.Join(l.Path, ".") }
