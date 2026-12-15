# The book's compiler faults, 318 to 324: 2026-12-15

**What it was.** The first item of [assessment-2026-12-15](../../docs/assessment-2026-12-15.md) §5: the faults the book's chapters met, by dependence, an internal message reaching a
program first (318, 319), then the refusals that give the wrong reason (320, 321, 323, 324). 322 was fixed with 317 the day before (e914b3e0).

## What each was, and its answer

| finding | what a program met | what it was | the answer |
|---|---|---|---|
| 318 | `g[1][2] := 5` into a table of tables: *W7: stores into %10, which is not a live buffer* under `-checked`, a bound true of the row as the reason without it | a row is a value, and its storage was written as a buffer's | refused saying so: a row's store is not built (spec/local.md decides a tuple's component alone), a number has no cells |
| 319 | `a == b` of two `Array(Array(0..9))`: *IR_P does not verify … W5 … flows into (eq …)* | Δ of a table is its length's and its elements' (ADR 0186), and a table of tables reached a target's equality of a table of words | built: row by row, at every depth, by the declared type (`eval/call.go`, `rowsEqual`) |
| 320 | Pascal's triangle, each row from the one above, in a buffer of rows: *an operand is [−∞, +∞] … only a value in the signed word widens* | two faults of ADR 0189's classes: a table of constants placed as static data fixed its class at the word, so a table a loop carried from `array { 1 }` could not leave it; and a table of tables' rows were each a class apart, so a row read knew nothing of the rows stored | built: a table of constants fixes nothing, and where its class is chosen ℤ the rung makes the table of the same constants widened (`globalInZ`); ρ([0, n) → ([0, m) → ℤ)) = [0, n) → ρ([0, m) → ℤ), every row put into or read out of one class of tables one class (`ir/ztable.go`, `rowsOf`) |
| 321 | `export fn f(k ∈ fn(u ∈ 0..9) (Int) pure, n ∈ 0..9) (Int) { k(n) }`: *k[n] is an indexing* | an entry point's parameter is its host's value, and its unknown was made as a table's | refused saying so: a host has no function of the language to give (ADR 0178) |
| 323 | a 64-bit rotation by a variable on the browser: *shr of a value held in the unsigned word as a pair … not a constant: not built* | the pair's shifts were the double word's theory at a constant count | built: `vshl` and `vshru`, the theory at a count known at run time, its cases branches and k = 0 apart (`targets/theory/double.oro`, `ir/pairs.go`) |
| 324 | `len(g[0]) > 0 && …` does not prove `g[0][0]` | `&&` reads the first `g[0]` inside a choice the arm is not in, and each read of a row had its own length | congruence: a table is a function and a value, so every read of one table at one index has one length, a function of the table and the index (`ir/prove.go`, `length`) |

## The algebra

**318.** A table is a function [0, n) → S and a value; a buffer is a sequence of such values in program order (ADR 0047). `g[i][j] := x` means g := g[i ↦ g[i][j ↦ x]], which is
decided where g[i] is a tuple (products.md: a component written alone). For a row the meaning is the same, and nothing builds it; the refusal says so. An element held as an
unknown is a row or a number, which the evaluator does not tell apart before the function's types are inferred, and the message names both.

**319.** Δ_{Array(S)} = ⋃ₙ Δ_Sⁿ (ADR 0186), by induction on the type: the same length, and each pair of elements equal by Δ_S. A target's equality of tables is of words; a table of
tables is the induction's step, so `rowsEqual` loops over the rows and compares each by its own type's Δ, a word table's being the target's.

**320.** ADR 0189: a table is represented position by position, its element a node of the rung's least fixed point, a class of tables sharing it. A class is fixed where its
representation is another's (a host's, a boundary's). Static data was counted among them; but `(global NAME (array c…))` is integers that are ℤ's as much as the word's, its layout
the word class's, so it demands nothing, and where its class is chosen ℤ the same constants are made a table of ℤ, as a literal past the word already is. The second fault was
the same law one level up: ρ([0, n) → T) = [0, n) → ρ(T) with T itself a table, so a table of tables' element is a class of tables. Every row put into, read out of, or made an
element of one class of tables of tables is one class, and a boundary fixing the outer fixes its rows.

**321.** An entry point's parameters are given by its host (ADR 0147). A function's set is a definition's parameter, given a λ at each call (ADR 0178); no host gives one.

**323.** The pair is ℤ/2⁶⁴ over two digits of ℤ/2³², the double word's theory at width 32. Its shifts were instances at a constant count, ⌊x / 2^k⌋ = (h >> k, (l >> k) | (h << (32 − k)) mod 2³²)
below the width and (0, h >> (k − 32)) from it. At a count known at run time the same function's case is a branch; k = 0 is the identity apart, where the carried term would move by
the whole digit and a host's shift takes its count modulo it (JavaScript's `<<` by 32 is by 0). Each digit then moves by a count in [0, 31].

**324.** Congruence: f(x) = f(y) where x = y. A table is a function, so t(i) and t(i) are one value, and so is their length. The prover named a row's length by the read's value;
it names it by the read's term, `(index g 0)`, a compound of the table's length and the index, so what is known of one read is known of every read of it. A buffer is not a
value, and keeps a length per read.

## What failed first

1. **318's first test of the row's sort** read `e.sortOf`, which is "" for a value read out of a table: the refusal never fired.
2. **320 was named, not built, at first**: a refusal by name at a row's element (ADR 0189 item 6's old text) was written and found to be the wrong place, the operand being a sum of two
   joins and not a read. Bisecting with seven small programs found that a buffer of `Int` grew past the word and a table a loop carried did not: the literal `array { 1, 1 }` is a
   global, and a global fixed its class. The naming was taken out.
3. **The first widening of a global's constants** wrote each as a constant of ℤ; Java printed `new BigInteger[]{1}`. A small constant reaches ℤ by its widening, `big-of`, as a literal's
   element does.
4. **324's first answer was a pass sharing reads** that dominate one another. It did not apply: `&&` is a Boolean value, `if c { len(g[0]) > 0 } else { false }`, and the first read is
   inside it, dominating nothing after. It would also have changed the emitted code of every program reading a table twice. The answer is the prover's, by congruence, in one place.
5. **318's first narrowing** refused a table of maps, whose element is inserted into, and gave a row's reason for a table of integers.
6. **The plain check failed twice**: `TestWhatIsNotBuiltIsNot`, equality of tables of tables being built (its entry struck from not-built.md and gauntlet/notbuilt.txt),
   and the judge's denial below.

## Beside it: the judge said the text denied itself, and it did not

The plain check's random programs found seed 880532552722's *a-f: %434, a choice's result, says 1..1 and has 4..4*, on the committed tree too, so before this step. The choice is
`if i <= 0 { 4 } else { 1 }` in the else arm of a test `(j < 35) && (i <= 1)`, where j is always below 35: so i ≥ 2 there, the first arm is never taken, and the decision's 1..1 is
right. The judge (`ir/judge`, ADR 0239) read the arm as taken because its ranges did not carry i ≥ 2; its relations did, but a flow of the constant 4 has no names, so the
question it asks the relations started from nothing and met none of them. **A flow no run takes says nothing against the text**: a range apart from what is said is now wrong
only where the relations leave the flow a value, the question starting also from the names of the innermost arm's own tests, from which the outer tests are reached by what
connects them (`tally`, `tests`). `PlantApartBeforeRelated` judges as before; `TestAFlowNoRunTakesIsNoDenial`. Not a wrong answer: the checker was wrong, the compiler not.

## Measured

The check (ck213, accepting): the emission changed in the new case's four files alone, so no program of the corpus has a byte of emitted code changed. 6,035 of 6,037 integer
operations proven, the 21 more the new case's; 1,349 of 1,467 loops, unchanged. Compile time 1.53× the baseline's median, noted under the check's load and not judged.

The rotation, against BigInt's, on the browser's code through Node: 19,648 cases (307 values × every count 0 to 63), none wrong. The pair's theory against ℤ by the IR's interpreter:
`vshl` and `vshru` at every count on 30 values. Pascal's triangle to row 69, both forms, C(69, 34) = 56093138908331422716 on go, browser, java, windows and windows32.

## Paid and bought

| | |
|---|---|
| compile time | noted, not judged: a run of the whole check, the machine full. A quiet `-timing` run is owed |
| run time | none: no program's emitted code changed. The rotation on the browser is two branches on 32-bit digits, where it was refused |
| code size | none outside the new case |
| proofs | +21 operations, the new case's; a row's length named by congruence, which proves 324's form and no claim that was not proven before in the corpus |
| refusals changed | 318, 321 by their reason; 319, 320, 323 and 324 no longer refused; `eq-tables-of-tables` struck from what is not built |
| compiler lines | +269 (with their comments) in `eval/` 68, `ir/` 158 (`ztable.go` 84, `judge/` 38), `emit/` 10, the theory 11; tests +313 in seven files |
| language lines | the theory's two functions, `vshl` and `vshru` |
| emitted text changed | the new case's, on go, browser, java and windows |
| a rule made less general | none: the judge's verdict of wrong now asks the relations first, which only takes back a verdict no run could witness |

## Not built

- A store into a row of a table of tables, `g[i][j] := x`: refused saying so, until a program needs it.
- A shift by a variable of the double word on windows (width 64, `expanddouble.go`): `vshl` and `vshru` are the theory's at every width, used only by the pair.
