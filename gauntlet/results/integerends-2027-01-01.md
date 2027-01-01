# Two ends are a range where the set is of integers

*2027-01-01. The raylib session's wall 65: a true program refused.*

```oro
pub fn root(a ∈ llvm.double) (r ∈ F64) pure where 0 <= a && a <= 2^20 { host expr "call double @llvm.sqrt.f64(${a})" }
```

`root(7.5)` was refused, *a float literal is N, but 0..2^20 is required here*, and `root(7)` too. With the end `1048576.5` the same declaration was taken.

**Cause.** A host's `where` that gives one parameter two constant ends says `x ∈ lo..hi` of it (ADR 0075), a set of integers. That is so of an integer. The rule asked whether the set was of doubles and named them: `F64` first, the formats of ADR 0291 when one was missed, and C's `double` and `float` were missed now.

**Mend.** It asks whether the set is of integers. Every parameter with two such ends in the eight targets that load by themselves is one: a range, or `int`.

The ends stay in the `where`, as `F64`'s do, and the prover decides them: `root(1048577)` is refused, *between.root requires a <= 1048576*.

## Checked

`TestADoublesWhere`, with a host's own kind, and `TestACsDoubleBetweenTwoWholeEnds`, run on both Windows widths against a C library, each end passed by a whole number and by a half. One fault stands for the two there were.

## Paid and bought

| | |
|---|---|
| bought | a `where` of two whole ends on any number of the host's that is no integer |
| compiler | two lines fewer, and one planted fault fewer |
| emitted text, refusals | none: 954 compiles of the corpus, text and messages compared with the compiler before |
| a rule made less general | the range, of integers alone |
