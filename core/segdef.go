package core

import ()

// A SEGMENT AT A DEFINITION IS THE DEFINITION RESTRICTED (ADR 0190 item 1, 0074, 0132). What a
// C declaration F has derived, F|ᵢ over (b, lo, hi) in its table's place, a definition has too,
// by its own term: f|ᵢ is f with b[lo:hi] for its lent parameter,
//
//	f(…, b[lo:hi], …) = f|ᵢ(…, b, lo, hi, …),   f|ᵢ = λ(…, p, lo, hi, …). body[p ↦ p[lo:hi]]
//
// A read of p, its length, a segment of it and a call it is handed to are the segment's, by
// the former's own rule (reduce.go's segment); a store p[e] := v is p[lo + e] := v on the
// segment's domain, 0 ≤ e < hi − lo, owed there. So the buffer is lent whole, the state
// translation threads it, and a call inside is restricted again: (b[lo:hi])[l:h] = b[lo+l:lo+h].
//
// It is made before the state translation, of the calls the program writes, to a fixed point,
// since a restricted body may lend the segment on. The header's claims are f's, decided at f;
// f|ᵢ has none of its own, its body's obligations being decided where it is inlined.

// PlantSegmentDefUnowed leaves a restricted definition with no header: its premises, the
// segment's set and the `where`, are owed by nobody (TestASegmentIsLentToADefinition).
var PlantSegmentDefUnowed bool
