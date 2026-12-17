# A value is its own equal, to the judge (2026-12-17)

The check's random programs failed once on a fresh seed (491130987744, its second program): *the text denies itself: a-f: %222,
a choice's result, says 3..3 and has 0..0*. The judge (`ir/judge`, carried-research step 6), which reads the IR's text and
believes nothing that made it, had read `if a <= a { 3 } else { … }` as either way.

## What it was

- **Bisected**: present on main and every commit back to 4de01440 (2026-12-14, "What two values are to each other is asked of the
  text"); absent the day before. The random test meets it only on seeds whose program compares a value with itself, which the
  generator writes now and then (`if a <= a`).
- **The compiler was right**: a ≤ a holds, so the choice is 3. The judge decided a comparison's truth by its operands' ranges,
  and a range overlaps itself, so `le %220 %220` with %220 in 0..1 could be false as far as it knew. The dead arm's yield, with
  the arm's `pi (%220 gt %220)` not denied either, made the text look wrong. A checker's false alarm, not a wrong answer.

## What changed

Reflexivity, in the judge's two readings of a comparison:
- **A comparison's truth**: x == x, x <= x and x >= x hold, and x < x, x > x and x != x do not, whatever x's range.
- **An arm's reach**: a π of a name under a strict test of itself (`%220 gt %220`) is no value, so no run comes to its arm.

`PlantSelfUnrelated` reads them by ranges alone again. `TestTheTextIsAsked` has two cases more, and the fault makes the first
one's text judged wrong. The seed passes.

## Paid and bought

- **Judge lines:** +20. Test +12.
- **The compiler:** unchanged.
- **Owed still:** the judge gap of record-2026-12-16 (a π-name made false in the second `if` of `if a && b`) is another case
  of an arm the judge does not see dead, and stays in not-built.md.
