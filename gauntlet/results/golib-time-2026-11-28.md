# golib-time: time, a torsor over the integers

2026-11-28. The Go library's eighth batch, the first after the assessment, by the method of
[golib](golib-2026-11-28.md). Time limit: the batch, met.

The assessment's item 1, the full check, ran first. Every step passed but one test of the tooling
step, which asked for a witness that strings' new Special maps land in UTF-8. They are Map by a
special case's mapping, and Map's witness holds for them. The tooling package then passed whole.

## What was declared

`time` from 2 to 119 of its 138 names.

**The algebra.**
- **A Duration is an integer of nanoseconds in the word**, a subset of the group (ℤ, +), declared
  as the integer it is and converted in each template. So `2 * time.Second` is the language's own
  arithmetic.
  - Truncate rounds toward zero to a multiple; Round rounds to the nearest, saturating.
  - Abs is |d|, with |−2⁶³| = 2⁶³ − 1, the one place the word lacks the group's inverse.
  - Milliseconds and Microseconds are ℤ's quotients, stated as `ensure r == self / 1000000`.
- **The instants are a torsor over Duration.** Add is the action, Sub the unique difference
  (saturated), and Before, After, Equal and Compare the total order.
- **The calendar is a bijection with the proleptic Gregorian dates**, normalizing: October 32 is
  November 1. Each field's range is declared: Month 1..12, Weekday 0..6, Nanosecond 0..10⁹ − 1,
  YearDay 1..366, ISOWeek's week 1..53.
- **Unix and its kin** are affine maps to ℤ and their inverses.
- **Parse** is Format's partial inverse, a sum.
- **A Location** maps instants to (name, offset).
- **Now, Since and Until read the clock**, an effect; Sleep blocks.

Not declared:
- **Timer, Ticker, After, Tick and AfterFunc**: channels and another goroutine, concurrency
  (ADR 0081, not built).
- **The Unmarshal methods on *Time**: the host writes the program's value, a cell `inout`, not
  tried.
- **LoadLocationFromTZData.**

## The checker's two new rules

The coercions decision (hosttype-2026-11-27) holds that a host integer type is a representation of
its integer set at a boundary and inside alike. The checker accepted that at an argument (os's
FileMode) and now at the two other places:
- **at a result**: `int64(t.Sub(u))` declared −2⁶³..2⁶³ − 1, Month declared 1..12;
- **at a receiver**: `time.Duration(%s).Hours()`.

`TestANamedIntegerTypeIsItsSet` checks that Month declared a string, and Hours calling Minutes
through the conversion, are both caught. Under `PlantUnderlyingResultAny` the string passes.

**A constant is checked against the manifest's value** (`const April = 4`), as a variable is
checked against its type. `TestAConstantIsCheckedAgainstTheManifest` declares April as 5, which is
caught; the plant lets it pass.

## What failed first

- **Date's month is a time.Month**, so the template converts it inside a function literal applied
  to the call's results, `func(y int, m time.Month, d int) (…) { … }(t.Date())`, in which the check
  sees the host's `%s.Date(` call.
- **Sleep is a statement**, its value its argument, so the result rule reads it as the program's own
  integer.
- **A heredoc ate `\n` again**, in the constant rule's Go source, and Edit fixed it.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none; `examples/os/ls.oro` emits the same text |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `time.oro` 43 → 260 lines |
| programs | `acceptance/time.oro`; its reference in `golib_test.go` |
| check lines | `tooling_test.go`: a named integer at a result and a receiver, the constant rule, each with a fault; `sigma_test.go`: three witnesses |
| emitted text changed | none |
| rules made less general | none |
| coverage | the tool's 31 packages, 1,263 names, 1,075 declared, 85.1% |
| owed | timers with concurrency; the Unmarshals by a cell |
