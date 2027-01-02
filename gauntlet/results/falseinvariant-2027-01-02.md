# A false invariant is refused where it is written

*2027-01-02. [ADR 0333](../../docs/decisions/0333-a-written-invariant-is-of-its-definition.md).*

```oro
fn f(n ∈ 0..10) (Int) {
    loop i = 0, s = 0 invariant s <= 20 { i >= n -> s; else -> again(i + 1, s + i) }
}
f(3)            // f, line 2: a loop's invariant does not hold at every iteration: it is not kept by every `again`, s <= 20
                //   false at: n = 7, s = 21, i = 6
```

It was accepted: f(3) keeps it, and what a body owes is each call's.

## Built

- Each definition with an invariant that is no entry point and is not proven whole is staged at unknowns of its header's sets and run, by the runs that find a false claim of an entry point (`ir.RunFalse`, `eval/falseinv.go`). No proof is sought.
- That nothing was found is kept on disk, as a proof is. That something was is run again, for its words.

- The values are said by their names, a table's too, and of the runs that are false the one said in the fewest letters is told: `t = 0` where the first drawn was `t = -73786976294837980190`. That costs as many runs again, of a program that is refused and of no other.

What failed first:

- The second compile of a false one was accepted. The disk said that the run had not held, without its reason, and the pass went on.
- What is staged only to be run must reach nothing. On Windows a first compile of a program that reads its arguments was told that a claim inside the library's `ReadFile` was asked of nobody, and a second compile, which had the answer, was told nothing.
- An example of the book was replaced by this step's own, of the same name; each chapter being checked found it.

## Not found

A run draws values, so an invariant that is false at few of them can pass, and is then refused by the call that meets one, as before. A definition over a set it is given, or one that takes a function, is run only as far as its header can be drawn: one that takes a function is left to its calls.

## Checked

`TestAFalseInvariantIsRefusedWhereItIsWritten`, six false and two true; `PlantFalseInvariantUnasked`, `PlantFalseRemembered` and `PlantFirstFalseSaid` seen. The whole batch against main, 954 compiles of the corpus on Go and Windows: none accepted or refused otherwise.

## Paid and bought

| | |
|---|---|
| bought | a sentence in a program that is false is not accepted |
| compiler | about 90 lines |
| compile time | the run is 1.8% of freight's compile and 2% of card's, by their profiles |
| refusals of right programs | none, in the corpus, the chapters and the outside programs |
| emitted text | none can change: what it stages is thrown away |
