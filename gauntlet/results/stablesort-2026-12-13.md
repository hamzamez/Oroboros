# Radix sort, proven: stability is an order of positions, 2026-12-13

[ADR 0236](../../docs/decisions/0236-a-stable-sort-is-a-sort-of-the-positions.md). The plan's item 2.

## The program

`examples/logic/cards.oro`, the card sorter of the 1890 census. A run drops each card into the pocket of one column's digit and picks the pockets up in order; three runs, the last column first, sort the deck, and no two
cards are ever compared.

    fn run(a, d, k) where a is in order by k
        ensure the result is in order by (d, k), and holds each card as often as a

It is proven once for every pocket d and every key k. The invariants say that the cards picked up are in order, that those of the pocket in hand came in before the ones still to come, and that each card of an earlier
pocket is all there and of a later one not at all. Three lemmas count the cards before a pocket and in it, so that each has a place. Sorting is three calls, and positional notation: x % 100 = d₁(x)·10 + d₀(x).

| the mistake | |
|---|---|
| the first column first | refused: the body does not establish its `ensure` |
| a column forgotten | refused, the same |
| a pocket picked up from the back | refused: a loop's invariant is not kept |
| a card put twice | refused, the same |
| nine pockets | refused: the run's `ensure` |
| a card skipped | refused: the invariant |

Every loop proven to end and every operation in the word, on four targets. The first compile is 7 s, the run's proof; it is stored (ADR 0231 item 5), and every one after is 1.5, at other pockets too.

## `sort.places`

The positions of t in c's order, ties as they stood: `by` at 0..n − 1, compared by c and then by themselves. Its promise was proven at the first try, in 4.5 s, so it was asked six others: ties turned round, the claim
turned round, no rule for ties, a descending claim and a comparator that is no order are refused, each false. `p[i] < p[j]` is refused and true: it needs that no position comes twice, which `by`'s counts say and nothing here
draws from them.

## What the program met

1. **A table made by a rule with a quotient in it was a table of nothing known.** `alloc(f)(i) = f(i)` was instantiated through sums alone. Substitution is a homomorphism, (a / k)[i] = a[i] / k and f(a)[i] = f(a[i]), so it
   goes through quotients, remainders and functions (`ir/content.go` `composedAt`, `PlantInstanceOfSumsAlone`).
2. **An `assert` before `again` was not built**, for a reason that went with the old compiler. Built, and its entry struck from `notbuilt.txt`.
3. **A count bounded by a lemma alone did not fit the word.** The binder's set is where it is said, `at ∈ 0..n - 1 = m`, and its computed end was known to the logic and not to the intervals (`PlantComputedEndUnread`).

## A wrong answer, made and unmade

For item 3 I first told the intervals what a proven `assert` says, as a fact of the value. They have no notion of where a fact begins. So the assertion was known before its own proof, and **`assert i == 5` passed**, as did every
false comparison I then tried. The test that caught it asserts something false of a loop, and only because an assumption in it was wrong: it meant to be true. It never left this tree; main refuses all of them.

Two lessons are in the tests. A claim's test has false neighbours, not one true form and a fault. And the small program I used to see the repair work passed with the repair switched off by a wrong name (`..` for `int`): the fault was
planted afterwards, and the radix sort was what failed.

## Paid and bought

| | |
|---|---|
| library | `sort.places`, 12 lines |
| compiler | the instance 50 lines, the binder's ends 45, the jump 12 |
| refusals changed | `assert` before a jump accepted |
| compile time | 7 s for the cards the first time, 1.5 after |
| faults | two |
| made less general | nothing |

## Not built

- **A rule with a choice**, `array { if a[i] > 5 { 1 } else { 0 } : … }`, at an index: a formula and not a term.
- **A rule itself in a claim** where a table is asked, `before(h, n, v)` with h a rule: *a table of the compiler's, as a value*.
- `p[i] < p[j]`, above.
