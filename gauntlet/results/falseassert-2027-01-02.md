# An `assert` that is false at a value its header takes is refused where it is written (2027-01-02)

[ADR 0337](../../docs/decisions/0337-a-written-assert-is-of-its-definition.md), by the run that [falseinvariant](falseinvariant-2027-01-02.md) built.

```
oro: mid, line 5: an `assert` is false: 2 * m == lo + hi
  false at: lo = 0, hi = 1, m = 0
```

Before, the program of the book's §46.3 was refused only because one of its calls gives two numbers whose sum is odd, and the values told were the call's (`m = 5, lo = 1, k = 1`). Called as `mid(2, 10)` alone it was accepted.

**What failed first.** A function whose name has two words was named as it is compiled, `last-zero`. So was one with a false invariant. Both are now said as written.

**Witness**: `TestAFalseAssertIsRefusedWhereItIsWritten` (cmd/build), nine programs, with `PlantFalseAssertUnasked`.

## Paid and bought

| | |
|---|---|
| refused now | a definition with a false `assert`, called or not |
| the corpus | no program newly refused; three refusals in the book say shorter values (chapters 46, 48 and 50) |
| not asked | under `-checked` and `-draft`, where an assertion is a test, as an invariant's |
| compiler | 24 lines |
| compile time | a definition with an `assert` is staged once more and run, and its verdict kept on disk: not timed |
