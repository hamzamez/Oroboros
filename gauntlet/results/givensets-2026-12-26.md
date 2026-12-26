# What a header says of a function it is given: 2026-12-26

Found by the worker who made the library's vocabulary ([algebra](algebra-2026-12-26.md) §4): a record's function said to be `fn(a ∈ F64, b ∈ F64) (F64)` was given `a + b`, which is no double, and accepted.

## What it was

`op ∈ fn(a ∈ S) (R)` is id_R ∘ f ∘ id_S: S is owed where the body applies the function, R of what it answers. ADR 0178 and the claims after it built that for a **range of integers**, and every other set was passed over with nothing said. Asked one by one:

| the set | as an answer | as an argument |
|---|---|---|
| a range of integers, a named one | asked | asked |
| `Array(0..9)` | **not** | **not** |
| `(0..9, 0..9)` | **not** | **not** |
| `Option(0..9)` | **not** | **not** |
| doubles between two | **not** | **not** |
| `set { y ∈ 0..100 : y mod 2 == 0 }` | asked | **not** |
| an end at another parameter, `0..len(a) - 1` | asked (this day's, [ascribed](ascribed-2026-12-26.md)) | **not** |

So `once(op ∈ fn(k ∈ 0..9) (Array(0..9)), …)` took a function that answers 14. In main, on every target, since functions could be given.

**No program was got to compute wrongly by it.** The function is put in where it is applied, so its own values are what is computed, and a definition proven once assumes an answer's set of ranges alone (`PlantArrowAnswerUnknown`), where it was asked. A claim, owed and asked of no one.

## What is asked now

Both sides' sets are owed at the application, by the rule a parameter's and a result's are owed by (`intoSet`), for each set but a range answered, which a sentence of the `where` says of every argument and still does. What a header says of the arguments beyond their sets, a condition or an end at another parameter, is kept in the header
as a sentence of the function (`core.AppliedTo`), and owed there too.

`TestAGivenFunctionsSetsAreOwed`: nine sets, each with a right program and a wrong one, on Go and Windows, with `PlantArrowSetsOfRangesAlone` and `PlantArrowConditionDropped`.

## Found beside it, and left

**A number that is no double, where a header says F64**: `fn h(y ∈ F64) (Bool) { y <= 1.0 }` is given `x + 0.1` of an integer x, computed exactly as tenths. The sum is not a double, and the header's claim is false. The answer is right, the exact one; three programs were written to conclude something false from it, and each is refused, no target rounding such a sum. The ends of a set of doubles are
asked and its grid is not. In [not-built.md](../../docs/decisions/not-built.md).

## Paid and bought

- **Bought**: eleven forms of a false claim refused.
- **Emitted text, refusals of the corpus**: the same for every program on Go (399), windows (299) and the browser (250), and the others refused by both; the JVM not compared.
- **Compiler**: 147 lines, half of them comments and faults. **Language**: none; a program refused by it said something false in its header.
- **Compile time**: not measured.
