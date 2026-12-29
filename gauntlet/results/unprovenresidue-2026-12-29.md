# A sum past the word, taken for proven where an operand is held unsigned

A wrong answer, in main since 2026-12-02 (`182b48b4b`), found by the [one-walk trial](../../docs/wrong-answers.md): it refused `examples/io/lc.oro`, which the compiler took.

```oro
n = if v >= 0 { v + 1 } else { 0 }   // v any word: n may be 2^63, so it is held in the unsigned word
again(k + 1, total + n)
```

Given `9223372036854775000 9223372036854775000 5` it printed **-1608**. So did every operation of the ring and of the bits with an operand past the signed word and a result nothing had put in a word:
`n + k`, `n - k`, `n * k`, `n + n`, `0 - n`, `~n`, `n << 1`, `n ⊕ k`. Under `-checked` too, where the trap was lost.

## The algebra

The map r : ℤ → ℤ/2⁶⁴ is a homomorphism, so an operation computed on residues gives the residue of its integer. That is the integer itself only where the integer is known to lie in the word. The premise is of
the integers, and **once the operands are residues nothing can ask it again**: they are other integers.

So the verdict must be carried over from before. It was: the pass wrote the operation as wrapping and ascribed its result "what was proven of it, by the decision before this one". Nobody asked whether that decision had
proven anything, and the ascription cuts a range to the word (`factType`), so an unproven sum became a sum said to be in the word, and counted as proven.

**An operation computed on residues keeps the verdict it was given on the integers.** One whose integer was not proven in the word is written down (`owesItsProof`, `ir/words.go`) and refused as any other unproven operation,
with the range it has over the integers.

`x ^ n` had the same fault and was mended on 2026-11-27, "factType clips to the word", for itself alone. The rule was not looked for elsewhere then.

## What was looked at beside it

- **The bits' operations** did not ascribe: they were decided again, on the residues. Of n in 2⁶⁴ - 5..2⁶⁴ - 1 the residues are -5..-1, and `n << 1` was *proven* there, -4 for 36893488147419103228. The same rule holds them now.
- `mod`, and a term that realizes an operation, copy the operation's mode as its verdict, and every operation is written `exact` before it is decided. No program was found that gets a wrong answer by it: where a word is asked for,
  the claim that asks is decided over the integers, and Go, whose `fmt.Println` asks for one without a claim, realizes these by its own operators. Not changed.
- On Windows, the browser and the JVM such a sum is held in two words or in any size, and was right.

## What changed for programs

Of the corpus's 1,518 programs emitted, **one is refused now**: `examples/io/lc.oro` on Go, whose sum of line counts could pass the word (`[0, 9671397333544996542873600]`), and with it the
program that found this. It is mended: a file longer than 2⁴⁰ is logged as too long to count, with status 1, and its 9 operations are proven. No other program lost a proof.

## Paid and bought

| | |
|---|---|
| bought | the class above refused |
| refusals changed | `examples/io/lc.oro` on Go, until it was mended; none other of the corpus |
| made less general | under `-checked` such an operation is refused and not trapped: a sum of an unsigned and a signed word has no checked form. A right program may need its range said |
| compiler | 45 lines, and one fault planted (`PlantResidueTakenForProven`) |
| tests | `TestAnUnprovenResidueIsRefused`: fifteen operations refused or answered as the integers do, 7 s |
| compile time, run time, emitted text | the emitted text of every other program is the same; no compile time was seen in it, and none was looked for apart (one test of each operation on residues) |
