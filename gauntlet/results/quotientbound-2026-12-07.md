# quotientbound: a quotient's bound is its operand's (the book's finding 311)

Date: 2026-12-07. The book's finding 311, found rewriting chapter 14 for the evaluator: `area(sides ∈ Array(0..100 ×
0..100)) where len(sides) <= 1000` summed `sides[i][0] * sides[i][1]` into two words and answered a `*big.Int` on Go,
where the old compiler proved the sum in the word. No wrong answer; a proof the rewrite lost, and by hamza's rule of the
day a gap to classify: a program slower than a person's Go (a big integer where an `int` is the obvious form).

## What failed

A table of pairs is its flat table by currying (products.md), and its length is the flat table's over 2: the evaluator
stages `len(sides)` as `len(t) / 2` (`eval/eval.go`, a strided table's length). The entry's `where` is therefore
`assume(len(t) / 2 <= 1000)`. The interval analysis narrows a table's length from an assumption only where the assumed
term is `len(t)` itself (`narrowAssumed`): here it narrowed the quotient, a value nothing else reads, and the loop's
own `len(t)`, a fresh read of the table, stayed [0, 2⁶³ − 1]. Its trip bound was then 2⁶², the sum's 10⁴ · 2⁶², past
the word and the double word. The claims prover (Presburger) decides `len(t) / 2 <= 1000 ⇒ len(t) <= 2001` at a claim,
but a representation is chosen from the intervals' facts, which never saw it. Classified **compiler**: a rule the
interval analysis lacked.

## The algebra

A quotient by a constant is monotone, so an assumption on it bounds its operand by the preimage of the interval:

- y >> k = ⌊y / 2^k⌋ on ℤ: y >> k ∈ [l, h] iff y ∈ [l·2^k, h·2^k + 2^k − 1];
- y / c, c ≥ 1, truncating toward 0: y / c ∈ [l, h] iff y ∈ [l′, h′] with h′ = h·c + c − 1 for h ≥ 0 and h·c for
  h < 0, l′ = l·c for l > 0 and l·c − (c − 1) for l ≤ 0 (the interval {y : y / c = q} is [q·c, q·c + c − 1] for
  q > 0, [q·c − c + 1, q·c] for q < 0, and [−c + 1, c − 1] for q = 0).

An end at infinity stays there. The operand is narrowed by `eq` against the preimage, so a further definition under it
(a length, a π's source) is narrowed in turn; a table's length thereby reaches every later read of the table.

## What was built

- `ir/interval.go`, `narrowAssumed`: the preimage through `/` and `>>` by a constant.
- Planted fault `PlantQuotientPreimageNarrow`: the preimage [l·c, h·c], the c − 1 values whose quotient is h lost.
- Witness `cmd/gen`'s `TestAQuotientsBoundIsItsOperands`: four claims each needing its preimage's end exactly (a
  half, a shift, a negative top and a negative bottom of a truncating division), each one value wider holding and one
  narrower refused; chapter 14's `pairs.oro` summing with no `big.Int`; under the fault the narrower half's and shift's
  claims are proven. The four holding claims were proven before too, by the logic: the claims prove the rule sound
  where it is read first, and `pairs.oro` is what it buys.

## Paid and bought

- **Compile time**: one narrowing more at an assumption on a quotient by a constant; the corpus's emission byte-identical,
  its compiles noted by the check's sweep (0.66× under a load that ended the run, not judged).
- **Run time**: chapter 14's `area` on Go adds in an `int` where it added two words with a carry and built a `*big.Int`
  for its answer; not timed (no gauntlet program), its allocation per call gone.
- **Code size**: `pairs.oro` on Go 36 → 17 lines; `pairs-named.oro` the same.
- **Proofs**: the corpus unchanged (15,633 of 15,635; 2,461 of 2,787); `pairs.oro`'s 14 operations, two of them in
  arbitrary precision, become 8, all in the word.
- **Refusals changed**: none.
- **Compiler and language lines**: `ir/interval.go` +41; the test 80. No language change.
- **Emitted text changed**: none in the corpus; the book's two listings (chapter 14), and its paragraph and "Not built
  yet" item made true again.
- **Rule made less general**: none.

## Not built

- A table of pairs' length as a term the analysis keeps whole (len(t) / 2 for the flat t, with t's length even), so a
  `where` on the pairs' length and a bound on the flat table's are one fact by construction rather than by preimage.
