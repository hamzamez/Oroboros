# What reading the whole compiler found

2026-12-30, on `after`. A book that explains all of the compiler's code was written this night, for hamza (outside the repository). Its writer read every file and wrote down what looked wrong; no wrong answer was among them. Six are mended here, each confirmed by a program first.

1. **What follows a choice of pairs was written once in each arm.** `(p, q) = if c { (a, 1) } else { (b, 2) }` is an application: a pair is held under one binder, and what takes it apart is the function it is given, the rest of the block. The evaluator puts an application into the arms of a choice, since a choice of *functions* is nothing a program can hold; so the rest of the block went with it, and each such line doubled what came after. Twelve of them were 16,387 lines of Go and are 81. A choice of products is joined now, and what follows runs once after it. A `case` of a choice of constructors goes into the arms still: there the constructor decides, and nothing is left of it. `PlantPairsArmsCopied`.
2. **A refusal said `false at: h = 11` of `h * (20 - h) <= 99`**, and 11 · 9 is 99. The prover knows a product by its ends, and the values were its model's. Each product in the model is now multiplied; one that is wrong is told right at that point, and the model asked again, twelve times at most (the incremental linearization that `curved` does of squares, of any product). Where none comes out right no values are said. It says `h = 10`. `PlantModelsProductBelieved`.
3. **A loop that fills a table was known only where the arm that leaves is written first.** `loop i = 0 { i < n -> { t[i] := …; again(i + 1) }; else -> () }` is the same loop, and its table was made of zeros and then written whole. The theorem reads the test the other way round where the other arm leaves. `PlantLeavingArmFirst`.
4. **`array { 0 : k ∈ 0..n - 1 }` wrote its zeros**, by a loop, into memory the host gives zeroed; `array { 0 : _ ∈ 0..n - 1 }` did not. An index a rule does not read is no index. `PlantNamedIndexFilled`.
5. **`x ^ 3` was a loop of three rounds**, each asking which digits of 3 were left. An exponent that is known, 64 at most, is its products: two for a cube, five for a thirteenth power. `PlantKnownPowerLooped`.
6. **The arms of a choice, each in a word and the two in none**, were held in two words (the night check's own finding, by the law of a choice of one value twice, seed 1019939340691). `x = if a < b { e } else { e }` of a natural e: one arm's interval goes below 0, the other's past the signed word, and neither was asked of the other's word. Both are, where what the choice is of is in none. `PlantJoinsArmsUnasked`.

## Paid and bought

- **Emitted text**: of 487 programs a target, 23 change on Windows, 18 on Go, 4 on the browser's JavaScript and 5 on the JVM; the rest is main's to the byte. No program is refused that was not. Go's `etag` is 185 lines where it was 353, `letter` 345 of 372, `levels` 236 of 263. On Windows a loop that writes zeros, a byte a round, is one call of `RtlZeroMemory` or none, the block being the host's zeroed one; where a program had no such call before, its helper is in the text, so `figures` grows by 131 lines.
- **Proofs counted**: fewer, with the loops that are gone: each such loop was one proven to end and one operation inside its word.
- **Compile time**: within 10% of main's of the ten longest (hills 34.7 and 36.2 s, who 50.6 and 48.0, unitless 51.6 and 48.8, from empty stores at one moment).

- **Compiler**: about 330 lines in. **Language**: nothing. **Refusals**: none changed but in the values one says.
- **Run time**: owed. The loops taken out wrote each new buffer once, 4,096 bytes at a time in most.

## Not mended, of what was found

- On Go, `(a * b) % m` of three words asks `h % m < m`, always true, before the division whose premise it is, and works the remainder out from the quotient where `bits.Div64` gives it. The test is what the proof stands on, a comparison and a branch beside a division; the remainder is a product and a difference. A row in not-built.
- A text put into a table twice and not used after gets two shares and a release, where one share would do.
- Bounds that a header says in its `where` do not narrow what a double's overflow owes, and the same bounds said as a set do.
- Functions nothing calls, fields nothing reads, a dozen files without code, and comments about the reducer that was deleted: a step of its own.
