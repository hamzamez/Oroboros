# A program in a directory named for a target: four programs refused for the browser by another file since 11-30, the refusal pinned

2026-12-09, found while moving declclaims' test layers out of the tree. A refusal of correct programs, so ahead of the plan.

## What was found

A program's own directory is always its nearest target layer (target-system.md: "the source's own directory is always the
nearest layer"), so a directory beside it named for a target holds that target's files. `examples/browser/counter.oro`, the
counter page's program (b47c1217, 2026-11-30), sat in such a directory. Every program in `examples/` compiled for the browser
read it as a file of the browser target and was refused:

    gen: examples\browser\counter.oro: line 36: "export" begins no form of a target file

That is four programs (`dot`, `hello`, `modules`, `smooth`), each refused on the browser since 11-30 for a file not theirs. The emission baseline
recorded the refusals as their outcomes, so the check pinned them as expected. That is a refusal hiding behind a pinned text,
the lesson "a test can pin a stale text" met again.

## The fix

The rule is right, and its message says what is wrong: a directory named for a target beside a program is a layer, and a
program does not belong in one. The counter and its page move to `examples/page/`, with every reference (the README, the
three tests that read it, its own header). The four are still refused on the browser, now for their own reasons: `hello`
uses `go/fmt` and the other three `num/f64`, which the browser does not provide. Those are the refusals the baseline should
have held.

Not done: a check that a refusal in the baseline is a refusal of the program and not of its surroundings. The baseline holds
a refusal's text, and that text named the other file, which a reader of the diff that recorded it could have seen.

## Paid and bought

- **Emission**: the counter's outcomes renamed (12 accepted changes); four programs' browser refusals now name their own
  cause, still refused.
- **Lines**: none of the compiler's.
