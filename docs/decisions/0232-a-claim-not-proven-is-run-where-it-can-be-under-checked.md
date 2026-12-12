# 0232. Under `-checked`, a claim not proven is run where it can be; builds 0145 L6

Date: 2026-12-12
Status: Accepted (the plan of 2026-12-12, its item 5; ADR 0145's L6, hamza 2026-11-20)

## Context

ADR 0145 decided that under `-checked` a ∀ over a bounded range, not proven, is run as a loop at its point. It was not built: `-checked` turned arithmetic into traps, and refused every
other claim as without it. `claims.md` said that an index was checked at run time, which was not so.

The programs that want it are those whose answer is easier to see right than to prove found right. A sudoku's search is a page of argument; its answer is 81 digits.

## Decision

1. **Every claim is proven, run or refused** (Lemma C, of formulas). A claim is run where its formula is a computation: comparisons, arithmetic, a table's reads and length, the
   connectives, and quantifiers each over lo..hi with both ends said, or a table's elements. It is computed where it is stated; false, the program stops there with the
   claim's sentence.
2. **Whatever states it**: an `assert`, a `where` or a parameter's set at a call, a result's set and `ensure`, a binder's, an invariant at each round, an index, a store.
3. **What is proven is not run, and what is run is known after.** Claims found open are run and the program staged again, so each is a fact for those below it: one check
   of a board where it is made, and none where it is shown.
4. **What is false is refused**, not left to stop the program. So is a claim of every integer, and one of a `spec` or another function of the logic.
5. **A claim known word for word is known**: a quantified claim is a proposition as well, one for one text of the same values.
6. The compiler says how many claims are checks, as it does of operations.

## Why not

- **Run every claim, proven or not** (Eiffel's contracts, Dafny's `expect`): a proof would buy nothing, and a claim's cost would be its reader's to guess.
- **Run them without the flag**: a program that is refused says what it lacks; one that may stop has to be asked for (ADR 0019).
- **A word for a claim to be run**, where it stands: the claim is the same claim, and whether it is proven is the compiler's to find out. With the proof, the check goes.
- **A `spec` run**: it is a recursion, and one a definition computes can be claimed equal to it.

## Consequences

- `examples/table/certified.oro`: `solve` gives an `Option(Solved)`, and the board is checked where it is given out, 243 looks at nine cells. A solver with a rule left out stops, and shows nothing.
- A check costs its formula: ∀ over a table is one pass, two of them its square, an invariant's once a round.
- A definition whose `ensure` is not proven at its unknowns is checked at each call, as it was decided at each call.
