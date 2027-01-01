# A host's set of decimals is asked of each call (2027-01-01)

Raylib's wall 63, a wrong answer, passed on by the book session (B126).

```oro
pub fn root(x ∈ set { x ∈ F64 : 0 <= x }) (r ∈ F64) pure { host expr "math.Sqrt(${x})" import "math" }
```

`box.root(round(F64, 0 - 5 - n))` was accepted, and answered no number in a value said to be an F64. The same set at a function of the program's own was refused, and so was `where 0 <= x` at the host's.

## The cause

What a host's call is given was asked three questions: is it in a range of integers, is it a value of C's `float`, is it of the right kind. A set of decimals with an end is none of the three, and nothing said so. The mend is one condition in `owesFormat`: where the host's set is a set of numbers, the number owes it by the rule that a function's own parameter does.

| given to the host | before | now |
|---|---|---|
| `round(F64, 0 - 5 - n)` | accepted | refused, *not proven (it is in [-55, -5])* |
| `0 - 2`, `0 - 0.5` | accepted | refused, *is not in it* |
| `round(F64, n ÷ 7)`, `n`, `2.5` | accepted | accepted |
| a table with such a number in it | refused | refused |

A `fixed(2, …)` given to a host is refused as not built, before and after.

## What a host answers in such a set (wall 64)

The other side of the same declaration, which gave no wrong answer:

| | before | now |
|---|---|---|
| `fn one() (a ∈ set { a ∈ F64 : 0 <= a && a <= 1 }) …` | refused, *its result is in #f64, which module pair neither declares* | accepted, as a named set is |
| `one() > 0`, its set named | *IR_P does not verify: W5* | compared as a double |
| `one() > 0.5`, its set named | a product past the word, held exactly | compared as a double |
| `one()` given where that set is taken | | proven by what the host says |

Two causes: a result's set was read by a list of set formers in which this one was missing, and the pass that makes numbers doubles was begun by a function's parameters and roundings and not by what a host answers.

## And what the refusal says

An end that is the format's own is left out. `set { x ∈ F64 : 0 <= x }` was said back with 309 digits after it.

## Paid and bought

- **Bought**: a wrong answer less.
- **Paid**: 50 lines. A call is asked one thing more only where its host takes such a set, and no declaration of `targets/` or `lib/` does.

**Tests**: `TestAHostsSetOfDecimalsIsAsked`, with `PlantHostsNumbersUnasked` and `PlantFormatsEndsSaid`; `TestAHostsAnswerIsInItsSetOfDecimals`, with `PlantResultsSetUnread` and `PlantHostsNumbersPlain`.
