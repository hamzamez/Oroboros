# A struct's fields are in their sets: 2026-12-01

A false claim accepted, ahead of everything (the book's finding 207), since a host's struct was built (structs-2026-11-17):

    ignore(richedit.ExSetSel(e, record { cpMin : 2^40, cpMax : 0 }))      // a LONG is 32 bits
    winuser.PtInRect(rect, record { x : 2^32 + 1, y : 1 })                // the point (1, 1)

Both compiled, on both triples, and the host was given the low half.

## 1. The algebra

A struct's encoding d⁻¹ : S → Bytes is a product of its fields' encodings, and each is defined on its field's set alone: an i32's on −2³¹..2³¹−1. The C type of a
*parameter* is a claim of the call (ADR 0094, 0126, gotarget-2026-09-30); a record's claim is its components' (splitRecordRequire); and the claim of a
record given to a *host* was no one's, because the argument is a reference to a fresh copy before its leaves are seen, `(#ref "S" v₁ … vₙ)`, whose leaves the type
checker read for their sort. A table field's length was claimed, and a kept struct's fields, and a scalar cell's.

Each leaf whose set is a range is claimed in it where the struct is encoded: by its address and by value (`inStructArgs`), and lent to be written
(`hostCellRef`). The claim is of the leaf's path, so it says `rc.left`, and is decided as every claim is.

## 2. What it cost

Nothing of the corpus is refused: its programs give their structs what is in them. TinyRetroPad's modules as they stand too, which were written asking
that each number be a LONG; one of their own false controls, a line's index past one, was how it was found.

## 3. Faults

`core.PlantStructLeafUnclaimed`: seven positions, each with a value in its set, accepted, and one outside, refused, and accepted under the fault
(`TestAStructsFieldsAreClaimed`).

## Paid and bought

| | |
|---|---|
| bought | false claims refused, on both Windows triples |
| emitted text, proofs | the corpus's unchanged but exactcomb-2026-12-01's |
| refusals | a struct's field out of its set |
| compiler | 25 lines |
