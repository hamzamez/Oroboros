# What constants hold is known everywhere, and at a place of one residue

2026-12-28. **This batch had begun to refuse a table of pairs written out and read in two arms of a choice, which main proves. It is proven again, and for a better reason.** Nobody met it: the batch is not merged.

```oro
ts = array { 40, 0, 60, 1, 100, 2, 110, 4 }
fn small(x, n ∈ Int) (Int) where x <= n + 4 { x mod 5 }
export fn f(c ∈ 0..1, k ∈ 0..3, n ∈ 0..9) (Int) {
    if c == 0 { small(ts[2 * k + 1], n) } else { 1 + small(ts[2 * k + 1], n) }    // each second member is 4 at the most
}
```

It was found by `TestAGrammarWritesAProgramsTree`, whose events are such a list of pairs.

## What it was

[foldliteral](foldliteral-2026-12-27.md) had made two tables of the same constants one table, wherever each is made, and rightly: such a table has no place. **But what it holds was still known at a place**, that of the copy which stands for all, and that was in another arm. Of the second reading the prover knew only the bounds of the whole table, 0 to 110. The tables' entries one by one were among its premises, a case for each, and three readings of a table of twenty made 20³.

## What was built

- **What constants hold is known everywhere** (`read`, ir/prove.go): the fact goes where the table's identity went.
- **At a place of one residue** (`ir/constcolumn.go`): an index whose every variable has a multiple of m, `m·x + r`, reaches the places ≡ r mod m, so what is read is among the entries there. At `2k + 1` that is 0 to 4, found without a case. The intervals had columns for a table of pairs; this needs no such reading of it, and any m to 64.
- **What is known of a reading is said as one**: the whole table's bounds, its column's and these are met, and the least of them is a premise. The first form said each apart, and `examples/win/schedule.oro` was refused for it: twice the premises, half of them empty of news, and a proof past its limit.

## Paid and bought

| | |
|---|---|
| bought | what [foldliteral](foldliteral-2026-12-27.md) had lost, with what it won kept |
| compiler | 75 lines, half of them comment |
| compile time | `grammar_tree.oro` 3.4 s, as with the rule off and as main |
| emitted text, run time, language | none |
| made less general | nothing |
| witnesses | `TestAConstantIsKnownEverywhere`; `TestAConstantsPlaceIsOfItsResidue`, with a fault that knows less and one that says of a place what stands beside it, by which a false claim is proven |
