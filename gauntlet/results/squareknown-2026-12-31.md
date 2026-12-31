# squareknown: a divisor's square is known past the rung (2026-12-31)

Found by random loops over integers on Windows, three of 360 (`TestALoopsIntegersOnWindows`, seeds 21000107, 21000213 and 21000305): a correct program is refused, *1 of N integer operation(s) cannot be proven to stay
inside the word*. No wrong answer: it is told at compile time. Main's compiler refuses them too.

## The program

Reduced, this was refused, and compiled when `% 10^300` was left out:

```oro
fn f(n ∈ 0..12, k ∈ 1..9) (Int) {
    loop i = 0, b = 1, c = k * 10^30 {
        i >= n -> c
        else -> again(i + 1, (4 - k) % 10^300, c % ((k + b) * (k + b) + 3))
    }
}
```

## The cause

`c` is past one word and inside two. Windows divides such a value by a word where the divisor is known to be above 0, and `(k + b)·(k + b) + 3` is: a square is 0 or more.

That is known of a product of **one** value by itself. `b` is a remainder by 10³⁰⁰, so it is computed as an integer of any size and read back into a word. After that, the two sums `k + b` are two values that happen to be
equal, their product is any product of [-4, 12] by [-4, 12], and the divisor may be 0 or less. So the two words were not chosen for `c`, and nothing else had been: the choice had been made before, when the square was known.

**What is known is carried** ([pastrung](pastrung-2026-12-28.md)) already said the remedy: what was proven of an operation is stated on it, where its operands' sets do not say it. It was said only where those sets take the
operation out of the word. A square's `0 or more` does not, and was lost. It is now said wherever the proven set is narrower than what the operands' sets give.

## Paid and bought

| | |
|---|---|
| refusals | the three programs compile and answer their meaning; none is refused that was not |
| compiler lines | 1 changed, and the fault |
| emitted text | of 489 examples: Windows 2, `partitions` and `map/words`, by the name of a function and nothing else; Go none; the browser 1, `peg`, which no longer adds a 0 |
| compile time | none seen: Windows 1,709 s and 1,751 s for all the examples, side by side, Go 1,269 s and 1,246 s |
| language, proofs, rules made less general | none |

## Witness

`TestADivisorsSquareIsKnownPastTheRung` (`PlantSquareForgotten`), its nine answers computed in Python.
