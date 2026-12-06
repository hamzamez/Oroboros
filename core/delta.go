package core

import ()

// AN UNFOLDING IS A FUNCTION OF ITS DEFINITION (delta-2026-11-28). δ replaces a
// definition's name by its body, and reduction takes the body to normal form
// where it finds the name, before any argument is known: nf(Defs[f]). A
// definition is closed, so that normal form reads no binder of the place it is
// unfolded at. It reads the environment, which one Normalize does not change but
// by additions that are functions of a term (a lifted λ named by its text, an
// instance by its sets), and one dynamic bit, noClaims, under which a call marks
// no claim of its own. So within one Normalize
//
//	nf(Defs[f]) = N(f, noClaims > 0)
//
// is tabulated. Before it, it was computed at every occurrence of the name, and a
// definition's own unfoldings again inside each: a definition n deep in calls,
// each callee named twice, was reduced 2ⁿ times. pe's 3,047 repeated unfoldings
// cost it 568,582 steps where 145,138 suffice.
//
// A HIT IS A COPY. Reducing again built a new term at every place, and the analyses
// key what they know of a place on its term (ir/require.go's marks, the checker's
// maps). A mark at two places is decided for both at once, so one shared term
// accepts nothing false that is known; the copy keeps what the consumers were
// written for, one term a place.

type deltaKey struct {
	name     string
	noClaims bool
}
