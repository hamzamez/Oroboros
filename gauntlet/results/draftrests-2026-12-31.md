# What rests on a claim a draft left, 2026-12-31

Four findings of the book's session about `-draft` ([ADR 0321](../../docs/decisions/0321-a-draft-runs-what-is-not-quickly-proven.md)), 414 to 417, and one met mending them.

**A claim was neither proven, run nor named** (417). `total` promises `r == sum(t, len(t))`, which nothing proves, and `twice` promises `r == 2 * sum(t, len(t))` for `2 * total(t)`. The draft named `total`'s claim alone. A definition is proven once, for all it may be given, of what each of its calls
will owe: what `total` promises back is taken there, since the program's own call of `total` owes it. A draft may leave that debt unpaid, and `twice`'s proof stood on it. In a draft's second way, what no run can decide is not taken in such a proof (`sureOf`, eval/draft.go), so what rests on it is
asked again, and named. No wrong code came of it: an index is tested still (`lean.oro`), and no storage was chosen by it.

**A function that nothing calls** and whose claim is not proven was "internal: a claim was asked of nobody", under `-draft` and `-checked`. It is what a program half written holds. A draft names it, *nothing calls it*; `-checked` has nothing to run; one that is false is refused in both.

**A draft refused a program that is taken without it.** Every example was compiled strictly and as a draft, each from an empty store, on Go and on Windows (488 each): `examples/net/pages.oro` on Windows alone was refused as a draft. On Windows a program refused with its blocks as functions of their own is compiled again
without, and there its claim is proven. A draft's first way ended at the claim, to save that time, and no run decides it. Now, before a draft is refused, the program is compiled as it is by every way (`DraftWhole`): 30 s, and the same code as without the flag. A refused draft on Windows costs that much more; one that is taken, nothing.

| | before | now |
|---|---|---|
| an exported function's own claim, that no run decides (416) | refused by a draft | named, as any other's |
| what is not checked (415) | `the body does not establish …` | `total, line 4: the body does not establish …` |
| a refusal under `-checked` that no run decides (414) | told twice, with why and without | once, with why |

**Left of 416**: a refused draft does not say that its claim was seen to be false, where the prover's search found it so.

## Paid and bought

| | |
|---|---|
| bought | a draft's list is whole; a program with functions not yet called is a draft |
| compile time, run time, code | none where a program is no draft; of a draft, a proof more for each definition that rests on what was left |
| language | none |
| refusals changed | those above, all under `-draft` or `-checked` |
| emitted text | none |
