# A header's second `where` replaced its first (2027-01-02)

**A wrong answer, in main since the surface's reader (2026-10) at the latest**, on every target.

```oro
fn f(n ∈ 0..100) (Int) where n >= 1 where n <= 9 { n }
export fn main() { io.print_int(f(0)) }
```

It was accepted, and printed 0. The grammar lets clauses follow each other, and the reader kept the last of two: `n >= 1` was owed by nobody, and nothing said so. So with two `ensure`s, where the first was promised and never proven.

**Mended**: *a header gives `where` twice, and one would be dropped; write one, `where a && b`*. It is the rule a host declaration's header has had; the program's reader is another function, which was not given it. Two clauses could mean both, which the grammar suggests. One answer for both headers is kept, and `&&` says it.

Found by writing a program with two of them, to ask whether each could carry a message of its own.

**Witness**: `TestAHeaderGivesAClauseOnce` (cmd/build), eight programs, with `PlantSecondClauseTaken`.

## Paid and bought

| | |
|---|---|
| refused now | a header with two `where`s or two `ensure`s |
| the corpus | no program writes one |
| compiler | 9 lines, 3 of them the fault |
| time, emitted text | nothing |
