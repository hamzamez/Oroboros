# A loop carries a record and an option: 2026-12-01

The book's finding 201. A cell that holds a record or an option, written in a loop, is what programs write
(a parser's state, an accumulator with "none yet"). Of 120 random programs with such cells, loops and conditionals, the compiler of 2026-11-30
refused 89; this one refuses 1; §5 has the programs with an oracle.

## 1. The algebra

- **A loop's variables are its state's components.** The currying isomorphism at a loop's binder was made where a variable's first value was a record
  written out (recordvar-2026-11-30). A product is a product: a record, a tuple, a sum by its tag and its slots, and one whose first value is a
  conditional is taken apart before the loop (`loopVars`).
- **1 is a product too.** A loop of the unit, `(P (fn () K))`, has no component to hand back: it stands before K.
- **A variable every `again` passes on is its initial value**, by induction (core/loopconst.go). A cell whose write was folded away is one, and a
  loop that only passes a buffer on no longer takes it.
- **A loop's initial values are simultaneous**, as `again`'s arguments are: a buffer handed on as one is read beside it.
- **A tuple pattern's value is its body's** for the linearity check: a join's arm that runs a loop first and hands the buffer on is that buffer.
- **An ascription's ends are constants its loop states.** The decision proved x mod 97 in 0..96; `mod` is then its definition with the proven range
  ascribed, and the second decision, whose widening did not stop at that range, lost what the first had proven. A rewrite justified by a fact may
  not lose the fact.
- **A rule's binder is named apart from what it stands over** ([openapart](openapart-2026-12-01.md)): the second currying of one loop named its
  temporaries as the first had.

## 2. What failed first

1. **A wrong answer**: `r := record { x : (r.y + i) mod 97, y : r.x }` in a loop gave y the new x. Nothing saw it, because the old compiler refuses
   the program and the comparison was with the old compiler. An oracle written apart saw it in the first case it was given (§4), and asking where
   else the law was not kept found the wrong answer on main (openapart).
2. **`ledger` compiled six times slower** (0.6 s to 4.1 s), since joins-2026-11-30, and the sweep's median said 1.14×. Three checks walked a
   product's producer once for each of its components, so n patterns one in another were mⁿ walks: the types (`componentTypes`, one walk and the
   tails joined), the lengths (`lazyLen`, found where a name is measured) and the buffers (`tailBufs`). 0.62 s, main's.
3. **A fault that had no witness**, twice: `isBuf`'s pattern rule after `tailBufs` took its place, and the let's after the generator's programs changed.
4. **A claim of an open set was refused at its caller**, `ensure ∃ j ∈ 0.. : r == j`: `+∞` was a name nothing binds. A call bound to a
   name was refused so before; one written as an argument now carries the claim too, and the full check's own test met it.
5. **A scope's buffer was no table after the one walk** (`(b, n) = framed(…)`): the freeze is at the scope's exit. The book's chapter 18 met it.

## 3. Compile time

| `gen`, ms, the least of 5 | main | joins | now |
|---|---:|---:|---:|
| `ledger`, Go | 593 | 2,254 | 615 |
| `ledger`, windows | 2,530 | 6,156 | 2,680 |

## 4. The oracle

`cmd/gen/random_test.go`, in the check: a generator writes each construct as a pair, its text in J and its meaning, a Go function of the state, by
one walk. Cells of an integer, a table, a record and an option; blocks that bind a name again; loops of the unit, that carry a record, that give a
number; conditionals, cases, a definition called; prints. Each program accepted is run on 0..9 and what it prints and answers compared. Thirty fixed
seeds and twenty from a fresh one, at most one in eight refused; under `PlantOpenedByHint` and `PlantFieldCaptured` 5 of 280 answer wrongly, and three of
those seeds are its control. Its first disagreement without a fault was its own: a jump stands in its block's scope, where a `p` bound
there hides the loop's, and the generator read the loop's.

## 5. What it says

| programs | seeds | refused | wrong |
|---|---|---:|---:|
| before this step's last four rules | 100 | 7 | 0 |
| now | 1000–1359 | 7 at most, each by the reduction's step limit | 0 |

The four: a buffer handed to a loop read by a value beside it (§1), a temporary of the second currying, a product handed whole to a loop or read by nothing
(`tupleJoin`: its components are a φ's, and what follows stands once), and the linearity check's pattern.

## 6. Not built

A sum's cell written in both arms of a conditional pushes what follows into each, so several in a row are copied (finding 192's remainder): the
random programs that reach the reduction's step limit are those. Making every product a φ was tried: `roundtrip` went from 223 lines of Go to 325, the
cases that its consumer would have reduced by, once inlined, left as tests.

## 7. Faults

`core.PlantLoopTupleWhole`, `core.PlantLetTupleKept` (three programs), `core.PlantAgainCaptured`, `emit.PlantPatternNoBuffer`, `emit.PlantInitsInOrder`,
`ir.PlantAscriptionNoThreshold` (`TestALoopCarriesAnOption`), `core.PlantConstantVariable` and `core.PlantConstantVariableFirst`
(`TestALoopsConstantVariableIsItsValue`), `emit.PlantTailTypesFirst` (`TestALoopsTailsAgree`); `gauntlet/differential/cases/loopcarry.oro`, its
values computed in Python.

## Paid and bought

| | |
|---|---|
| bought | the programs above, and a compile of `ledger` at main's time |
| proofs | 14,770 of 14,822 and 2,119 of 2,431, as joins-2026-11-30 left them |
| emitted text | `freq`, `collatz` on windows a variable fewer; `visitor`, `find-win` and `wndproc-win` renumbered; the rest joins-2026-11-30's |
| refusals | fewer |
| compiler | about 500 lines |
| language | none |
