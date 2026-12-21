# What a parse promises of its events, 2026-12-21

The plan's last item, the book's finding 333: `grammar.parse` (lib/grammar.oro) now says `2 * ne <= len(ev)` and that each event's
position is in the text, `∀ k ∈ 0..ne - 1 : 0 <= ev[2k + 1] <= len(src)`, proven of the library's machine by the claims' prover.

## The algebra

The machine's state is (pc, pos, sp, ne, fail, far) and four buffers. Every position it writes or saves is a value pos had, and pos
moves only past a byte there is (`pos < len(src)` before `pos + 1`, a span stopping at the end) or back to a saved one, which the
backtrack takes only where it is not a return's −1; every count of events it saves is an ne, and ne stops at evcap = len(ev) / 2.
The buffers' zero fill is in every set these name, so the loop's invariant is of each whole buffer, with no relation between a saved
count and the current one: `0 <= pos <= len(src)`, `0 <= ne <= evcap`, and ∀ over kpos (−1 to len(src)), kev (0 to evcap) and
ev's odd places (0 to len(src)).

## What was measured

- **It is proven, and a false one is not**: the same `ensure` with `< len(src)` is refused, false at an empty text.
- **It is used**: `examples/json/peg.oro`'s fold drops its `2 * k >= len(ev)`, proven with the promise and refused without it.
- **Compile time**, `oro check` serial and warm, least of 3, twice: peg 1.78 → 2.08 s, the book's lists 1.87 → 1.95, its json level
  (2.64 → 2.66).

## Paid and bought

- **Bought**: every fold over a parse's events may read them with no test of their count or positions.
- **Compile time**: up to 0.3 s for a program that parses, the machine's invariant proven again in each. It mentions nothing of the
  grammar, so it is the library's property, and proven once it would cost nothing: a memo of a library definition's proof across
  programs is not built, its trigger a library proof past a second.
- **Emission**: peg's (its test gone); measured by the check.
- **Not built**: that a token's bytes are its rule's (the finding's other half), which needs the grammar's meaning in the claim.
