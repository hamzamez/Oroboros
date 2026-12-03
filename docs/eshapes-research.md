# The double word's last two shapes: an `if` whose value is in E, and a division by a run-time word (2026-12-02)

[assessment-2026-12-02c](assessment-2026-12-02c.md) §5 item 1. A `-checked` trap is done
([checkedheld](../gauntlet/results/checkedheld-2026-12-02.md)). Two shapes remain between the Go printer's code for the double word
and its deletion. Each is read here by the algebra first; neither needs a decision of hamza's, since each follows from what is
decided.

## 1. An `if` whose value is in E

**Built** ([ifjoin](../gauntlet/results/ifjoin-2026-12-02.md)), on Go, the JVM and windows.

**What happens.** `x = if k == 0 { a + b } else { a - b }; x / 2` over full words is refused on Go, the JVM and windows: "2 of 3
integer operation(s) cannot be proven". Each arm's value lies in E, and the quotient is a word. The double word's selection
(ir/double.go) carries a loop's variable and result as E's residue (ADR 0153). An `if`'s result it reads as a use that leaves E,
so both arms are dropped from E and refused. The rung does not take them either: D_A holds in ℤ only what passes S, U and E, and
these do not pass E. So the program is refused, though ADR 0150 promises that no operation is refused for its size short of a
sink.

**The algebra.** r : ℤ → ℤ/2¹²⁸ commutes with a choice, r(if c then a else b) = if c then r(a) else r(b). This is ADR 0153's
reason for a loop's join, and an `if` is the other join point (ADR 0198 names both). So an `if`'s result whose inputs are words
or E's, and whose fact is E's and neither word's, is E's. Its arms' yields flow into it as a loop's breaks flow into its result.

**What it touches.**
- **SelectDouble**: the `if`'s yields join its results, beside the loop's joins.
- **W14**: an arm's yield of E is allowed into an E result.
- **The plan's digit flow** (`joinDigits`): an `if` result of E keeps both digits where read, as a loop's does.
- **The printers**:
  - LLVM: an i128 result, its slot typed by the value (to check, likely already generic).
  - The JVM: two digits through the `if`, as its loops carry them.
  - Go: the expansion, an `if` result split into digits as a loop's is (`expandable`'s `OIf` case today refuses), so Go's printer
    needs nothing new.
- **A witness**: the program above, answering ℤ's quotient on three targets, with a fault dropping the `if` from the joins.

## 2. A division by a run-time word

**Built** for a natural dividend ([divw](../gauntlet/results/divw-2026-12-03.md)); a signed one is the selection's, owed.

**What happens.** `(a * 3) / w`, its quotient proven a word, is the double word's 2-by-1 division by w, printed by Go as
`bits.Div64(h, l, w)`. The expansion leaves the function to the printer at the division (`ORO_EXPANDWHY`). The same program's
remainder `(a * 3) % w`, whose quotient is not proven a word, goes to ℤ (`*big.Int`) on Go and the JVM. On windows it is refused
at its limbs, a separate matter noted below.

**The theorem.** For x = h·2⁶⁴ + l with 0 ≤ l < 2⁶⁴ and w ≥ 1:

    ⌊x / w⌋ < 2⁶⁴  ⇔  x < 2⁶⁴·w  ⇔  h < w

The first by the division's definition, the second because l < 2⁶⁴. So the 2-by-1 division's precondition h < w is the decision's
own proof that the quotient is a word, which the program already owes. There is nothing new to prove, only something to carry.

**Why the theory cannot write it.** `((h << 64) | l) / w` decided alone, as each instance is, under h, l ∈ U and w ∈ [1, 2⁶⁴),
has a quotient up to 2¹²⁸, no word's. Under `where h < w`, the logic would need the relation ⌊(h·2⁶⁴ + l) / w⌋ < 2⁶⁴, whose
coefficient 2⁶⁴ is past int64 (ADR 0179). With a constant divisor d the interval [0, d − 1] on h did it; a relation with a run-time
w is no interval.

**The algebra's choice.** The kernel is where the theory leans on E (iota-research §3.1). With a constant divisor the kernel is
E's division read back, decided by the instance's intervals. With a run-time word it is the same operation whose precondition is
relational. That precondition is exactly the theorem's left side, the program's proven quotient. So:

1. **The 2-by-1 division by a word is a kernel operation of its own**, `divw(h, l, w) where h < w` and `remw` beside it,
   declared once with the theorem as its contract. Its quotient is in U, and so is its remainder, below w. Each printer realizes it
   as it does now: Go's `bits.Div64`, the JVM's `oroDivlu`, LLVM's `udiv i128` truncated. It is not decided as a term; it is
   declared, as a host operation is declared as it is (ADR 0088), and checked over ℤ by the interpreter.
2. **The expansion discharges `h < w` by the theorem**, from the program's proven quotient: an `assume` of the relation at the
   site, as the digit facts of the constant divisor are ascriptions of the value's fact (divisor-2026-12-02). Its witness is a
   planted fault that drops the assumption, so the kernel's precondition is undecided and the program refused.
3. **A signed dividend** goes through its magnitude, as with a constant (abs, then sgn or mods), with the same theorem on the
   magnitude.

**Why not**:
- **Teach the logic coefficients past int64.** That is real work, the second time it was asked (σ was the first, and needed it
  not). It is deferred while the theorem carries what is needed.
- **Leave the division to the printer for good.** Then the deletion never happens, and the printer keeps its whole E code for one
  operation.
- **Write it as Horner's two divisions by w.** Each step's dividend is (r·2⁶⁴ + digit) with r < w, the same precondition one
  level down. Nothing is gained.

## 3. Before the deletion: the expansion total over the selection

**Built** ([eshift](../gauntlet/results/eshift-2026-12-03.md)): `eshl`, `eshru`, `eshrs` and `eor`, the expansion taking each. Then
([heldcopy](../gauntlet/results/heldcopy-2026-12-03.md)) a signed quotient reaching −2⁶³ by `sgnr`, an unsigned parameter its own
low digit, and an inlined callee's verdicts decided again at the site: no corpus function is left to the printer
(`ORO_EXPANDWHY` over the emission corpus).

Measured on 2026-12-03 by a probe in the Go printer over the emission sweep, the differential and the book: the printer's code for
the double word is reached only by kernel forms. Those are a sum, difference or product of two words, the digits' composition,
the read-backs `>> 64` and `& (2⁶⁴ − 1)`, and the 2-by-1 divisions. 222 statements, none with an operand of E meeting E. The
rest is reached only by the tests that switch the expansion off.

The deletion is sound only where the expansion takes every operation the double word's selection can produce. Otherwise a correct
program the selection accepts would be refused on Go alone, and the language promises every target. Three selected forms have no
theory yet: a shift by a constant kept in E (`<<`, and `>>` of each reading), and `|` of two values of E. Each is a digit-wise
term (a shift moves bits between the digits; an or is the digits' or). They come before the deletion, then the deletion, its
witnesses the forms' answers over ℤ.

## 4. Noted on the way

On windows, `(a * 3) % w` with w a run-time word whose quotient is not proven a word is refused at its fixed limbs ("r ·
4611686018427387904 · 4"). Go and the JVM hold it in ℤ. Whether windows's K(ℕ\*) or fixed limbs should take it is the rung's, not
the double word's. It is recorded for the rewrite once over S, U, ℤ.

## 5. The order

§1 first: a correct program refused comes before the deletion, which changes no answer. Then §2, then the Go printer's E code
deleted but the kernel's lines, measured by what the deletion removes.
