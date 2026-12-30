# What reading the whole compiler found

2026-12-30, on `after`. A book that explains all of the compiler's code was written this night, for hamza (outside the repository). Its writer read every file and wrote down what looked wrong; no wrong answer was among them. Six are mended here, each confirmed by a program first.

1. **What follows a choice of pairs was written once in each arm.** `(p, q) = if c { (a, 1) } else { (b, 2) }` is an application: a pair is held under one binder, and what takes it apart is the function it is given, the rest of the block. The evaluator puts an application into the arms of a choice, since a choice of *functions* is nothing a program can hold; so the rest of the block went with it, and each such line doubled what came after. Twelve of them were 16,387 lines of Go and are 81. A choice of products is joined now, and what follows runs once after it. A `case` of a choice of constructors goes into the arms still: there the constructor decides, and nothing is left of it. `PlantPairsArmsCopied`.
2. **A refusal said `false at: h = 11` of `h * (20 - h) <= 99`**, and 11 · 9 is 99. The prover knows a product by its ends, and the values were its model's. Each product in the model is now multiplied; one that is wrong is told right at that point, and the model asked again, twelve times at most (the incremental linearization that `curved` does of squares, of any product). Where none comes out right no values are said. It says `h = 10`. `PlantModelsProductBelieved`.
3. **A loop that fills a table was known only where the arm that leaves is written first.** `loop i = 0 { i < n -> { t[i] := …; again(i + 1) }; else -> () }` is the same loop, and its table was made of zeros and then written whole. The theorem reads the test the other way round where the other arm leaves. `PlantLeavingArmFirst`.
4. **`array { 0 : k ∈ 0..n - 1 }` wrote its zeros**, by a loop, into memory the host gives zeroed; `array { 0 : _ ∈ 0..n - 1 }` did not. An index a rule does not read is no index. `PlantNamedIndexFilled`.
5. **`x ^ 3` was a loop of three rounds**, each asking which digits of 3 were left. An exponent that is known, 64 at most, is its products: two for a cube, five for a thirteenth power. `PlantKnownPowerLooped`.
6. **The arms of a choice, each in a word and the two in none**, were held in two words (the night check's own finding, by the law of a choice of one value twice, seed 1019939340691). `x = if a < b { e } else { e }` of a natural e: one arm's interval goes below 0, the other's past the signed word, and neither was asked of the other's word. Both are, where what the choice is of is in none. `PlantJoinsArmsUnasked`.

## Found by the raylib session's programs, before the merge

- **A compile that did not end**, this branch's own: `games/roundelay/test.oro` went past 7 GB where main takes 53 s. A claim's terms are shared while it is made and written out by whoever reads it. A point turned seventy times, each of its numbers used twice in the next, is a few hundred terms and 2^198 parts. A loop in a claim had stopped it before, until a loop whose rounds are known was read as its rounds ([comparing](comparing-2026-12-30.md)). A term grows so only through a name used twice, so its size is asked where a name in a claim is bound, 65,536 parts at most; a claim that says more is proven at its elements, whose calls are run as code, and code shares what it computes. The program compiles in 32 s. `PlantTermOfAnySize`, `eval/termsize_test.go`.
- **A host call declared to answer `()` that writes a cell it is lent** answered what C's function did (their wall 53): it is the unit, as any other is.
- **A refusal that names what takes a thing** named twenty-five functions for an image never unloaded, `UnloadImage` the last but one (their wall 54). It names those after which nothing is owed, and which a program can call. `PlantTakersAll`.
- **A function written where it is given had a new address each time it was given to C**, also out of one variable (their wall 52), where C finds what to take off by its address. A λ is its text and what it is bound in: out of one variable it is one text over one environment, touching the same slots, so it is the function given before. Written at two places, or answered by a maker at two arguments, it is two. `PlantKeptAtEachGift`.

## Found by the round before the merge

- **The second judge took a host's word for the program's proof**, of a call taken apart from its error (`#raw:go/os/File:ReadAt`): it cut the name at the first `#`, which is where such a name begins, and so stopped `io/cmp.oro`, a right program, where its made-up host read more than a buffer holds. Main's judge does so too of a table written `array { 0 : _ ∈ … }`. `PlantRawCallsWordProven`.
- Two witnesses had their tables of zeros by a named index, known now as any other's: one refusal says the length it finds false, and the order of two tables given back is asked with tables that hold something.

## Found by the merge check

- **What a guard had asked was refused at the call it guards**: `if split.fits(t, ",") { split.join(t, ",") }` of a table of two texts. Since this branch a claim opens a loop whose rounds are known, and the guard's loop is code, so the two were no longer one thing. Any `where` that loops over a table of known length had it. Now a claim of the program's own values
  keeps its loop, run where it is proven, and what the loop opens to is known beside it, as an equation: μF = F(μF). A claim that speaks of a quantified variable, which no guard has asked, is opened as it was. `PlantLoopOfTheProgramsOpened`.
- **A claim whose loop prints was accepted**, its prints run for nobody. A loop with an effect is not opened. `PlantEffectOpened`.
- **Three tests asked what this branch had changed under them**: the sum's set is said `0..2^20-1`; the table `squeeze.oro` restores into is known to be zeros, whatever a function is taken to write, so the fault has a table that holds something; and one test's module had been replaced by another's, by an edit of mine that no run followed.
- One compile, `expenses.oro` on the JVM, was stopped at ten minutes, my own tests running beside it. It takes four to seven, and the limit, which is for a compile that never ends, is twenty.
- **The check ended itself for its memory**, ten compiles holding 6.9 GB of the 7.6 it had been granted. A test group is put aside there and run again; now a compile is too, the one that began last, and those put aside run again half as many at once. `PlantYieldedKept`.
- **A program of the library took 4 GB and did not end**, `next/format`'s columns: a loop over a table whose length is not known has a known state in every round, so the claim's opening went 64 rounds before it gave up, and a loop inside it the same in each of those, and one inside that. A loop that did not end is not opened again in the opening it
  stands in: the program compiles in 9 s with 0.25 GB, its text main's to the byte on three targets; two such loops open 322 rounds where they opened 4,354. `PlantEndlessLoopOpenedAgain`. The third start of the check ended itself for it, one test process holding 7.1 GB, and each test of that group run alone told which in four minutes.
- The round before had run 366 tests by name, those that name a fault of the files it was given, and none of these seven was among them: two name no fault at all, and the files whose faults the others name were not all asked for.

## Paid and bought

- **Emitted text**: of 487 programs a target, 23 change on Windows, 18 on Go, 4 on the browser's JavaScript and 5 on the JVM; the rest is main's to the byte. No program is refused that was not. Go's `etag` is 185 lines where it was 353, `letter` 345 of 372, `levels` 236 of 263. On Windows a loop that writes zeros, a byte a round, is one call of `RtlZeroMemory` or none, the block being the host's zeroed one; where a program had no such call before, its helper is in the text, so `figures` grows by 131 lines.
- **Proofs counted**: fewer, with the loops that are gone: each such loop was one proven to end and one operation inside its word.
- **Compile time**: within 10% of main's of the ten longest (hills 34.7 and 36.2 s, who 50.6 and 48.0, unitless 51.6 and 48.8, from empty stores at one moment).

- **Compiler**: about 460 lines in. **Language**: nothing. **Refusals**: none changed but in the values one says.
- **Run time**: owed. The loops taken out wrote each new buffer once, 4,096 bytes at a time in most.

## Not mended, of what was found

- On Go, `(a * b) % m` of three words asks `h % m < m`, always true, before the division whose premise it is, and works the remainder out from the quotient where `bits.Div64` gives it. The test is what the proof stands on, a comparison and a branch beside a division; the remainder is a product and a difference. A row in not-built.
- A text put into a table twice and not used after gets two shares and a release, where one share would do.
- Bounds that a header says in its `where` do not narrow what a double's overflow owes, and the same bounds said as a set do.
- Functions nothing calls, fields nothing reads, a dozen files without code, and comments about the reducer that was deleted: a step of its own.
