# A table of constants has no place: 2026-12-27

Found by the book's session and hamza, reading `next/fold`: the first program one writes with it was refused.

```oro
t = array { 3, 1, 4, 1, 5, 9, 2, 6 }
io.print_int(fold.over(t, fold.sum()))      // "a loop's invariant does not hold at every iteration"
```

The same table given to a function was proven, and so was a table made by a rule.

## 1. What it is

A static value has no place in the program that runs: it is staged where it is read. So a claim over `array { t[k] : k ∈ 0..n }`, with `t` written out, holds a table of constants made **in the rule's own body**, once for each index, and each claim made its own.
The prover asked two questions of it as of any value made in a body:

- *what is the rule at i?* A value made in the body may be another at each index, so it answered nothing. A table of constants is the same at every index: the rule at i is t(i).
- *are two of them one?* One table stands for another of the same term where it is computed before it on every way. Two made in two rules' bodies are in neither order, so they were two tables, and `t[i]` as the program runs was the element of a third.

**A closed term's value depends on no environment**, so it is one value wherever it stands. That is the rule, `ofConstants` in `ir/content.go`, and one table stands for all of the same constants, the least deep of them (`constantTable`, `ir/prove.go`).

## 2. What failed first

The first form asked for the one that comes before and took any other where none does. Which one stood for the rest then depended on who asked, and one made inside a rule's body could stand for one outside. `TestAClaimOfALiteralTable` refused what it had
decided, `count(t, 2, 87) == 1`. Right claims refused, no false one proven. A name for a class must be a function of the class.

## 3. What is asked

| | |
|---|---|
| `TestAFoldOfATableWrittenOut` | the review's five folds and one of two elements, on Go, the browser and Windows; the sum of a table's first i, claimed of a function; the same claim of **another** table refused; the fault `PlantConstantsHaveAPlace` seen |
| the tests that name a fault of the two files | 99, all passing |
| `TestNoFalseClaimIsProven` | 2,255 false claims from two new seeds (73 and 74), none proven |

The search for false claims was first run by a name that matches no test, and so tested nothing; then with 4,000 claims a seed, which ended at its time limit and is counted for nothing.

## 4. Paid and bought

- **Compiler**: about 40 lines. **Language**: none. **Emitted text**: the corpus is compared by the next batch's check; owed until then.
- **Compile time**: owed, a quiet machine.
- **Bought**: the first program of the module, and every claim over a table written out.

## 5. Not mended here

`fold.joined` of `by`'s table answers wrongly for a fold whose joining is not commutative (`first`, `last`, a subtraction). Only its comment is corrected. That it should ask `Commutative`, or be two functions, waits for hamza's review.
