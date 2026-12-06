# ADR 0213: A range is a static set, erased by staging or refused

Status: Accepted (hamza, 2026-12-06: "go with option 2, leave option 3 as a maybe in the future, it would give us
reflection. follow the algebra where it leads")

## Context

Law S (spec/typevalues.md §1, ADR 0063): a set is a static value, and a residual holds no set. The old reducer checked it
after reduction, walking the residual for a `..` left in it, so it refused a range a loop carried even when the range never
changed. The evaluator had no counterpart. Since its first commit (645e917a) it read `lo..hi` in a computation as the pair of
its ends, `tup{lo, hi}`, with `inf` and `sup` the pair's projections. The products' machinery then carried the pair wherever
it went, a loop's variable a pair of loop variables and a choice of ranges a pair of φs. So a range whose value depended on
the run compiled, carried by the projection the program read (emitstaged-2026-12-06's "For hamza").

The pair is a map ℤ × ℤ → P(ℤ), (lo, hi) ↦ {k : lo ≤ k ≤ hi}, and it is no injection: every pair with lo > hi is ∅.
`inf` and `sup` are defined on the nonempty sets, the projections everywhere. So ∅ was given ends: `sup(3..1)` compiled to 1,
and `sup(3..n)` to n where 3..n is empty, a wrong answer (emptyrange-2026-12-06).

Three readings were set out by example: Law S strict (any set a loop variable or an arm's value refused), Law S as erasure, and
sets as data (a range a run-time value).

## Decision

1. **A range is a static set.** In a computation, `lo..hi` with both ends known at compile time is the set
   {k ∈ ℤ : lo ≤ k ≤ hi}, the evaluator's static set value, a range type, ∅ where lo > hi. It has no atoms, so nothing
   carries it to run time.
2. **A range whose end is known only at run time is refused where it is written** (Law S): the set would depend on the run.
3. **Erased wherever staging can erase it**: bound, passed, carried by a loop the same at every back edge, chosen by a
   condition staging decides, and read by `inf` and `sup`, which give its literal ends. A program never holds a set at run
   time.
4. **Refused wherever it would reach run time**: a choice of two different ranges by a run-time condition, a loop variable
   whose range changes, a range given to a host, stored, or returned. These are the places the evaluator takes a value's
   atoms, where a set is refused in Law S's words ("… is a set, a static value, and has no value at run time").
5. **∅ has no end** (ADR 0090): `inf` and `sup` of an empty range are refused at compile time, the range being static.

## Why not

- **Law S strict, the old reducer's.** It refuses a program whose set staging erases (a range carried unchanged by a loop of
  any length) for how it is written, not for what it means. Staging is evaluation (ADR 0203): what staging decides is
  static, whatever the syntax around it.
- **Sets as data, a range a run-time value.** It would give reflection: a set computed, compared and inspected at run time.
  But it is an extension of the language that needs its own specification first. ∅ has many pairs and no ends, so `inf` and
  `sup` owe emptiness at run time. Which projections are defined, and with what meaning (`∈`, `len`, equality)? Which sets
  can be data at all: a range is a pair of integers, but a separation `set { x ∈ S : φ }` has a formula, and the logic never
  prints (ADR 0049). Kept as a maybe for the future, at reflection's trigger.
- **The pair, with an emptiness obligation at `inf` and `sup`.** It closes the wrong answer and keeps sets as data by
  accident: an encoding nobody specified would become the language.
- **A separate check after staging, as the old reducer's.** The evaluator has no residual term to walk, and a check that
  runs only where a caller asks is no property (lessons). A set with no atoms makes it the representation's property.

## Consequences

- `sup(3..n)` with n known only at run time is refused; it had compiled to `n`. No program of the corpus or the book reads
  one (the old reducer refused them too).
- spec/typevalues.md §1's Law S is restated: what staging erases holds no set, wherever it is written.
- `eval`'s `TestARangeIsAStaticSet`: E1 and E2 accepted, E3 refused, ∅'s ends refused; planted, `PlantRangeAsPair`
  restores the pair.
