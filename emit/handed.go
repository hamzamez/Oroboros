package emit

import "oroboros/core"

// WHAT A TERM HANDS BACK (ADR 0198, finding 210). A table of products, or a map of them, is flattened by its arity, which is a
// fact of the buffer and so of every version of it: a store's, a loop's, and what a conditional that writes hands on, one
// value or a product of several. handing.of reads it off the tails, at n results: each tail's i-th value's arity, the first an
// arm knows, since a program that type checks has one.
type handing struct {
	tgt  *Target
	root func(t *core.Term) string // the name t is a version of, or ""
	at   func(name string) int     // its arity, 0 unknown
}
