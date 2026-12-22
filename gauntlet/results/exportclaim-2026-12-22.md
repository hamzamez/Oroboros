# An export's claim is owed: 2026-12-22

A wrong answer, found beside [given](given-2026-12-22.md): each of these compiled, on main as on the branch.

```oro
export fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 { 1 }
export fn f(n ∈ 0..100, m ∈ Map(Int, 0..9)) (0..3) { n }
export fn f(n ∈ 0..9) (r ∈ Int) ensure q == 3 { n }
```

**The cause.** A definition's claim is decided once, of its body at unknowns of its sets. Where it cannot be, it is left to each call: a map's values are a premise no call owes there; a claim false of a constant is refused by the evaluator before there is a function to ask, as a name nothing binds is. An
export's call is its host's, and no call of the program stands for it. The entry owed the claim under `-checked` alone (`eval/entry.go`, the book's finding 317, 2026-12-15), whose cause was the same and was read as `-checked`'s.

**The rule**: a claim left to each call is owed at the entry too, whatever left it. A claim proven of the body is not asked again.

A function that is no export was refused at its call and is now as it was; one nothing calls, whose claim is left to each call, is still accepted, and is no code.

**Witness**: `TestAnExportsClaimIsOwed`, four false claims and three true, with `PlantExportClaimUnasked`. A callback's claim was asked by hand, two, and is refused.

## What is handed back

The precheck of that rule refused a program of the corpus, `examples/kara/workspace.oro`: its `mac_into` answers `(w' ∈ Array(0..65535) linear)`, the buffer it was lent, by a body that ends in `()`, and the header's results were claimed of the body's value alone, here of `()`. It was a second fault, and had both faces on main:

```oro
export fn f(w ∈ Array(0..255) linear, n ∈ 0..99) (w' ∈ Array(0..255) linear, k ∈ 0..3) where 1 <= len(w) { w[0] := n; n }     // compiled: two results stated and one value, so neither was asked of anything
fn g(w ∈ Array(0..255) linear, n ∈ 0..9) (w' ∈ Array(0..255) linear) where 1 <= len(w) { w[0] := n }                         // refused at every call: "len of ()"
```

A result `w'` is the parameter w as the body leaves it (ADR 0140), whatever the body ends in, so what a definition gives is its value with those in their places (`withLent`, `eval/define.go`), and the sets are asked of that. Witness: `TestWhatIsHandedBackIsOfItsSet`, five false and three true, `PlantHandedNotGiven`.

A header that hands back fewer buffers than it is lent does not say which here, the names being dropped by the reader; each of the others is asked too, which is more than is owed.

**Why no search found it.** The random false claims (`cmd/gen/randomclaim_test.go`) are of functions a `main` calls. Owed: that search over exports.

## Paid and bought

| | |
|---|---|
| bought | an exported function's header is true |
| emitted text, proofs of the corpus | no text of the corpus changed, on any target, by the four steps of this batch together (the two texts of `table-eq` are [deadarms](deadarms-2026-12-22.md)'s); no export of it had a false claim |
| compile time | an export whose claim is left to its calls is decided once more, at its entry; the batch's times are [frame](frame-2026-12-22.md)'s |
| compiler | one condition, and 50 lines for what is handed back |
| refusals | an export whose claim was false, or of no meaning, is refused, and a function's of a result beside a buffer it hands back; a function that hands a buffer back and ends in `()` is no longer |
