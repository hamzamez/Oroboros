# Relations, rules, and the best of all ways

2026-12-26, item 5 of the library's order. Four modules in `lib/next`, each needed by a program written for it.

| module | what it is | the program |
|---|---|---|
| `relation` | a set of pairs, a table that only goes up; `of`, `union`, `minus`, `common`, `select`, `turned`, `join`, `compose` | `examples/access/who.oro` |
| `rules` | all that follows from facts by rules, `reads(u, d) if inside(u, g), granted(g, d)`; the notation `rules` and one engine | `examples/access/who.oro` |
| `ways` | the best of all ways between any two places, for a record `{ none, here, either, then }` with its laws; `onward` where roads only go on | `examples/graph/freight.oro` (shortest and widest) |
| `reach` | where one can get to from a place, and by which steps | `examples/graph/touched.oro` |

The three programs print the same on Go, the browser and windows. No compiler file is changed.

## The theorem

Over a set with `either` (associative, commutative, `none` its unit) and `then` (associative, `here` its unit, `none` its zero, distributing over `either` on both sides), the matrix closure is one loop, dᵢⱼ ← dᵢⱼ + dᵢₖ·dₖₖ\*·dₖⱼ (Lehmann 1977; Kleene, Floyd and
Warshall are its instances). **One law more removes the star**: either(here, a) = here. Then a\* = here; `either` is idempotent, since either(a, a) = then(a, either(here, here)) = a; a way that comes to a place twice is no better than it with the ring left out, so the sum over infinitely many ways is that
over the finitely many without a ring (Carré 1971; Mohri 2002); and row and column k are not changed by round k, so the loop writes in place. `Choice(S)` asks exactly these, and a record that breaks one is refused where it is given: the longest of ways that go round breaks the last.

Counting ways, and the longest, have no such law and are finite only where roads do not go round. There the places have an order, and one pass over the roads is enough, asking only that a road after a choice is a choice of the road after each (`Onward`).

**When which**: the closure is n³ and n² numbers, whatever the roads are. For reachability, or the fewest steps, from one place, `reach` looks at each step once, n + m. For what follows by rules, `rules` takes each fact up once with those before it, which is semi-naive evaluation a fact at a time.

## What is proven, and what is tried

| | proven | tried on random values against a plain definition |
|---|---|---|
| `of`, `union`, `minus`, `common`, `select` | a relation, and **which rows it has, for every x** | the same |
| `turned`, `join`, `compose` | a relation | which rows |
| `close` | nothing worse than the road there is, for every record of the set | the best of all walks |
| `onward` | its accesses | the longest, and how many ways, by what comes before |
| `reach.from` | nothing is missed: closed under the steps, so whoever walks from s stays in it (`always`) | |
| `reach.traced`, `way` | nothing is made up: each place reached by a step from one reached before, and the steps answered are a way | that none is shorter |
| `rules.follow` | its accesses, 82 of 82 operations | all that follows and no more, by every name in every place until a round adds nothing |

`from` and `traced` are one walk, and each proves one half: with both halves in one invariant it was proven too, in 21 s, and with them in the shared loop it was refused (below).

## The rules: a notation, or functions

`who.oro` has both, and asks that they agree.

- **The rules are the better for what they are for.** Four lines that are read aloud, against a loop whose writer must know that only what is new goes on, that what is new is what is not in all so far, and when to stop. A wrong rule is refused where it is compiled with its line and column.
- **And on deep relations faster by the algorithm**: a chain of 1,000 groups, 500,000 pairs, took 1,632 ms by rounds of `compose`, `minus` and `union`, each round reading everything so far, and the whole program by rules 60 ms.
- **The functions are the better for one join, and for a difference**, which is also how `not` is said: two answers and a `minus`. They compile faster, 3 s against 11 s for the program of each, and what they say is proven.

**Decided here, and small enough to be undone**: a rule has three names at most, and what it asks is tied together. Then a rule is a new fact and two looked up, its engine one loop whatever the rules, proven once; a rule of four names is written as two, which it says. Facts are of one or two names, 32 relations.
**No negation**: it needs strata, and `minus` between two answers is one stratum after another, in the program's own order. **No constants**: one name is a relation of one row. **It proves nothing**: no claim rests on an answer.

## Measured

A shared machine, least of 21 runs in the process, two such series, milliseconds; nothing under 15% is a difference. By hand is Go.

| | Go | windows | by hand |
|---|---|---|---|
| closure, 512 places, 4,096 roads | 52 | 38 | 71 |
| 200,000 pairs sorted into a relation, twice | 27 | 26 | 18 |
| their join, 801,470 rows, sorted | 63 | 56 | 46 |
| their union | 1.5 | 2.5 | below the clock |
| walk of a million places, three million steps, with its ways | 30 | 29 | 35 |
| rules, 502,510 facts (by hand one less, a row of zeros), the whole process | 58 | 41 | 68 |

The hand's closure, walk and rules are the same algorithm; its sort is `slices.Sort`, pattern-defeating quicksort, and ours the library's stable merge sort: that is the difference of the two rows with a sort, 1.2 to 1.5 times, and `lib/sort`'s to answer. The union on windows is not profiled: **owed**.

## Findings: the compiler's, none mended here

1. **On windows a map of integers takes a key's last bits for its place** (`targets/llvm/lang.oro`, "a key is its own hash"), and probes one after another. Keys `a · 2²³ + b`, 300 values of each: **3,505 ms for 90,000, against 2 ms** for `a · 300 + b`, and 4 ms on Go for either. A pair packed in a number is the commonest key there is.
   The rules on windows did not end in 100 s. `rules` stirs its key, a bijection, and takes 41 ms; the map should.
2. **An outlined block that answers a table's length loses it** (`ir/outline.go`): `if done < len(r)` after a block that computed `len(r)` leaves `π (len %0) le …` on a guard that now reads the call's result, and IR_P does not verify (W6) on windows. Met in `join`, called through an `Option`; written by hand in 12 lines it did not come again.
3. **A difference proven not below 0 by a claim is −309..309 to the browser's `ascii`** (W5): `ascii(src, from[i], upto[i] - from[i])` with `from[i] <= upto[i]` known. Go takes it. The program holds lengths instead. Not made small either.
4. **A definition called once is proven among its caller's facts**, and refused in a large caller though it stands alone (`eval/shared.go`, `sharedAt = 2`): `reach.traced` in a program that builds its own graph. Called at two places it is proven by itself, and passes. A right program refused: the thought cause is the prover's limit of 400 facts.
5. **Proving is not linear in a program**: eight operations of `relation` in one `main` took 35 s, the first four 5 s, and the others two at a time 1 s each.
6. **A notation's value as a constant of the file costs 5 s, in a function 0.4 s**: the constant is proven as a definition (`stands`).
7. **What an invariant says of a length is not read where a number's representation is chosen**: a union of tables a loop carries was refused, "a size is [0, 2⁶³ + …]", with `len(all) <= 2^46` in the loop's invariant. `beside` says it again as a guard no relation fails.
8. Sets: `Array(0..top) inout` with `top` a parameter, "is not a type"; `set Weight = 0..FAR` with FAR a constant, "FAR is no end of a range"; `Choice(Weight)`, "Weight is not bound". And `access.called(…)` where `access` is a constant that is a record is read as a module's.

No wrong answer was found.

## What failed first

- The search over a graph with one flag a place: that there is room for one more could not be proven, and the counts that prove it cost more than 100 s. The places as a permutation, those reached first (Briggs and Torczon 1993), need no count: 7 s.
- The rules unrolled into nested loops by staging: 29 s for four rules and an invariant not kept, one copy of the store for each rule. One loop over a table of lines, 6 s.
- Relations bounded at 2²⁶ rows: every caller owed it. A relation's own numbers bound its length, r[i] ≥ i, which is proven once.
- A dense closure proven the best against a logic's function: an index i · n + j under two quantifiers is not instantiated. Only "nothing worse than the road" is proven.

## Paid and bought

| | |
|---|---|
| library | 805 lines, 4 modules; 264 of programs, 628 of tests |
| compiler, language | none |
| compile time, first compile on a loaded machine | `who` 10 s on Go, 38 s on windows; `touched` 6 to 13 s; `freight` 2 to 4 s |
| proofs | `who` 185 of 185 operations and 26 of 30 loops; `freight` 47 of 47 and 9 of 9; `touched` 31 of 31 and 6 of 7 |
| emitted text | no program there was is changed; three are new, and their baselines are **owed** |

Ran, each alone and passing on Go, windows and the browser, each planted fault seen: `TestRelationsAsSets`, `TestRelationsTurnedAndJoined`, `TestRulesSayAllThatFollows`, `TestRulesSayNoMoreThanFollows`, `TestARuleThatIsNoneIsRefusedWhereItIsWrong` (Go), `TestTheBestOfAllWays`, `TestAChoiceOfWaysThatHasNoBestIsRefused` (Go),
`TestAWalkComesToAPlaceByTheFewestSteps`, `TestAWalkStaysWhereOneCanGet` (`cmd/gen`). The last fault of the walk is seen by the proof, not by a longer way. **Not run**: anything else, the emission sweep and the check.

## Not built

The star, for a program that needs the worth of a ring; the way itself out of `close` (following the first step may go round where ways are equal); the wider and then the shorter as one choice (a road after both can make them equal, so it does not distribute); a policy read from a file, since a page has no arguments; relations of three names; a proof that the walk's ways are the shortest and that a join has its rows.
