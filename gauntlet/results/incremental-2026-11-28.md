# The incremental half: built, measured, not kept

Date: 2026-11-28. hamza: "go ahead with the incremental half of C, always mathematical and
algebraic" ([analysismemo](analysismemo-2026-11-28.md)'s "not done"), and, after a check with it in the
tree blocked the machine, "yes, go ahead with 1 to 4", item 1 of which drops it.

## The algebra

The body memo (bodymemo-2026-11-28) tabulates F_B, a loop body's evaluation, within one analysis. Across
analyses the same F_B applies, B's content part of its argument. So a second table, the process's, keyed
an evaluation on its key within one analysis, B's content with its value numbers, the types of B's
values and its cone's, the cone's identity, the target and π. 266 lines of `ir/bodymemo.go`.

## Why it is not kept

- **No gain is established.** Seven programs, the least of three serial compiles, with the table against
  without: freq on Go +1%, dot −4%, tree −1% and −3%, crc32 −9%, collatz −6%, wc-nested −4%, and
  render's build 1–5%. Every figure is inside the 15% noise floor, so none is a gain or a loss. The
  first report called crc32 and collatz gains and said no compile slowed; neither was measured.
- **It holds memory**: 65,536 evaluations, each a loop's facts, bounded in number and not in bytes. On
  21 `cmd/build` tests it added about 110 MB live and 150 MB of peak
  ([targetleak](targetleak-2026-11-28.md)).
- **Its key was unsound** as analysismemo's was: the target by its address and its number of declarations
  ([analysismemofix](analysismemofix-2026-11-28.md)).

Its witness passed (10,218 evaluations answered across analyses, each its recomputation; 1,372 differed
with the content, types and cone out of the key), on a corpus that met neither of the key's faults.

## A hypothesis, not measured

That render gains little because `LowerLimbs` rewrites most loops before its largest analyses. No pass's
rewritten share was counted.

## Paid and bought

| | |
|---|---|
| everything | nothing: the code is not in the tree |
| owed | what the passes rewrite, counted, before an incremental analysis is tried again |
