# A buffer of static contents as a static value: built, measured, reverted (2026-12-08)

[assessment-2026-12-08](../../docs/assessment-2026-12-08.md) item 1, ADR 0217's remainder: TinyRetroPad's Go To template is
a constant (enc of a constant dialog), and its encoder writes a buffer, which staging made storage at once, so no loop of the
encoder was static and the template was computed at run time (dialogvalue-2026-12-08).

## What was built (in a worktree)

A fresh buffer of a static length up to 1,024 entries was its graph, each store a function update `b{i ← x}` where the index
and the value were known; where a use needed storage (a store at a run-time index, a host lent it or given a λ that could
write it, a loop or a choice staging did not decide), the buffer's scope was evaluated again with storage from the start
(`restage`, the build's own retry, as a store of another shape retries it). A program filling a buffer at known places
printed its answer with no table made, and one storing at a run-time index gave the run's answers (9, 16, 16 for 0, 1, 2
arguments).

## What it measured

- The emission sweep: 57 files changed, none refused; TinyRetroPad 33,280 → 31,744 bytes; the dialog's template still
  computed at run time.
- The full check: **twenty-one compiler tests failed**, every one a rule of the memory model a buffer's storage carries (its
  release at its death, W11; a buffer read elsewhere not reused; a lent value copied; a table a name holds copied; a linear
  result handed its parameter; the zero fill kept where read; a token's variant as its result's storage), each witness's
  program now folding past what it witnessed; and **one crash**: `trp-surface` on both windows triples, 0xc0000005, a
  buffer's graph reaching a host as the program's constant table (read-only data) where the host writes it through a path
  that is no lend. The gauntlet's three windows files changed and the differential failed with them.
- The dialog's template stayed code for a reason of its own: on LLVM a block's integer arguments are generalized to values
  (the size dial, rewrite-research §3.4) and a literal table to the program's constant data, so the encoder's calls were not
  static when the buffer was.

## Why reverted, and what the algebra says instead

The storage of a buffer is a representation, and choosing it while staging put a representation decision where every
analysis of the memory model expects storage: a static graph in a place is invisible to the release pass, P3 and the
lending rules, and a host given its constant data writes read-only memory. The literature's answer is a pass on the IR after
the decision: **scalar replacement of an aggregate** (SROA; the classical promotion of a memory object whose every access
is at a constant offset to SSA values, LLVM's `sroa` and `mem2reg`), here a table of a static length whose every read and
store is at a constant index replaced by its elements' values, which the IR's folding then computes; a table any access of
which is at a run-time index, or that a host is given, keeps its storage. It decides after legality (ADR 0210), so the
memory model's rules are checked on the program as written, and it is local to the IR.

## Paid and bought

- Nothing kept: no code, emission, count or refusal changed. Measured: the sweep, a full check, a run by hand.

## Not built

- SROA on the IR, next in item 1's place; the dialog's template also needs the size dial not to generalize a call staging
  can compute whole (a measurement of what that does to the proof counts first: a first attempt counted loops twice).
