# A sort that promises an order, and freq's words proven one, 2026-12-12

**What it was.** The plan of 2026-12-12's item 4 ([ADR 0231](../../docs/decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md)), decided by ADR 0177 and 0181 and waiting for `freq`.

**The algebra.** wcmp(u, v) is the order on tables at word(u) and word(v), and the pullback of a total preorder along any function is one. The order on tables is one by
where two tables first differ, the lesser of two such places, and no induction. ADR 0181 had it needing induction, and so waiting for `lemma`; what it
needed was to be asked.

## What is proven

| program | what |
|---|---|
| `lib/order` | `compare` says the place two tables first differ; from it, c(u, v) = −c(v, u) and c(u, v) ≤ 0 ∧ c(v, w) ≤ 0 ⇒ c(u, w) ≤ 0, of any tables |
| `lib/sort` | its result is as long, holds only t's elements, and is in c's order, for every t and every c that orders them, once |
| `examples/io/freq.oro` | its two comparators are orders, of the words in the text and of the counts |
| `examples/logic/lookup.oro` | a binary search, which asks a table in order, given `sort.by`'s; refused given the table as it came, or sorted the other way |

## What failed first

- **`φ ∧ ψ` was proven by ψ.** The first form of a claim proven at its elements took a conjunction's second half for both, and `fn(u, v) { u - v + 1 }` passed for an order.
  A false program asked beside each true one found it at once. It is a planted fault now (`PlantClaimHalfProven`).
- **A claim that writes was accepted**: run for the claim, `assert w(n) == 5` wrote n. A call with an effect is not run for one, and it is refused as it was
  (`TestAnAssertionIsNeverRun`, which the whole package's run found and the new tests had not).
- **A claim believed what a function that never ends says of its result**, found the same evening by asking what the rule rests on, and after the commit: partial correctness is
  enough of a call that was run, and a claim's is not. No program of the corpus had one. It calls what is proven to end now (`TestAClaimCallsWhatEnds`).
- **Four planted faults were seen by nothing**, two of them before this: `PlantVersionStands` and `PlantConstantIndicesUnread` since earlier the same day, their witnesses
  refused or accepted by a later rule; `PlantGlobalFactsDeclared` and `PlantSameUnread` since a body is proven once. Each has a program that needs its rule, the old sort among
  them (`eval/testdata/pass`). They are asked by the daily run alone, so a change to the prover is checked with `-full`.
- **A fact of every row was none of a row.** A table of pairs is read at 2·x and 2·x + 1, and an instance was looked for at x + c alone.
- **`var a := array { t[k] : … }` did not give a[i] == t[i]**, in any program: the loop that fills it is the compiler's, and said nothing.
- **A misspelt set in a function's type was no refusal**: `c ∈ fn(u ∈ Digitz) (Int)` took anything.
- **The sort's body was proven of subtraction and of no other order.** Of an unknown c each claim has five hundred to a thousand facts, of which it needs a few dozen. Three causes,
  each a planted fault: a table's reads and a fact's places cut short, by the order of their names, so that a claim proven alone was refused after another; every fact asked at once; and a choice
  made at every disjunction, those the values in hand satisfy included. The last is the solver's, in every program: 6.6 s to 1.9 s for this proof, and `pe` on
  windows 7.2 s to 3.9 s.
- **The proof's tables were in windows' program**, `examples/logic/msort.oro`'s since it was written: they were looked for after each table had storage, whose release reads it.
  1,660 lines of IR to 1,563.
- **Forty numbers sorted took seven gigabytes**, and the check stopped itself (`TestTheLanguagesSortIsOneAnswer`). An element of a literal table was read at an index, a choice of
  forty, and an order's law speaks of three: 64,000 terms. It is one of the values there are now, 60 MB.
- **A sort's promise slowed what followed it**: a fact of every two elements is hundreds of instances, in a search for bounds of one value, asked by the thousand.
  It is not asked there.

## Paid and bought

| | |
|---|---|
| compile time, of a program that sorts | freq 2.4 → 3.4 s on Go, 7.3 → 9.6 s on windows; a small one 0.2 → 0.3 s |
| and the first on a machine, for a target | 2.5 s more, the sort's proof, then stored |
| compile time, others | nine programs' median 1.00×; `pe` on windows 0.54× |
| run time, code size | the emitted text of every program that sorts is as it was on Go, the JVM and the browser; on windows `sort.by` is one function where it was three |
| refusals changed | a comparator that is no order, at `sort.by`; a set that is none, in a function's type |
| corpus | of 1,116 compiles, those of the six programs that sort or compare changed, and no other |
| compiler | `eval/element.go` 374 lines, `presburger/lazy.go` 154, `ir/theorem.go` 41, and about 800 added and 160 taken elsewhere |
| language lines | `lib/sort.oro` 74 → 137, `examples/logic/lookup.oro` 33 |
| faults | twenty-two, each with a program that needs the rule |

## Not built

- That the result is a permutation of t: each element as often as it was. It is a statement of counts over tables (a multiset), outside the fragment, and by
  ADR 0230's induction a program's to try.
- Stability, as a promise.
- The order on strings' laws by `compare_strings`' cells, each host's own function: `order.compare` of their bytes has them.
