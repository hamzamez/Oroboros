# The windows JSON tree's scan made the old compiler's loop again, by two laws and without a clock (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 3, the windows `tree` 1.10× owed before step 5. The machine
is busy (hamza, 2026-12-03), so the method had to be deterministic. [tree-2026-12-03](tree-2026-12-03.md) had localized the gap to
the parser's loop over the bytes, and falsified the slots' order, the exits' releases alone, and the limit tests' rotation.

## The method: the machine code's shape and a pipeline model

- **`llvm-mca`**, LLVM's model of a core's pipeline, gives a loop body's throughput on a named CPU, deterministically. It assumes
  every branch is predicted, so it is a lower bound per byte.
- **The loop's shape**, read in `clang -O2`'s assembly of the measured function (`tree_measure`, with the parser inlined).

## What was found

1. **The dispatch was two-stage.** The old compiler's loop sends every byte through one jump table: `movzbl`, `lea −9`, `cmp 84`,
   the table. Its target for a space is the back edge, 10 instructions and 3 branches a byte. The evaluator's loop first tested
   a range and a bit set, 0x400100100002600: tab, LF, CR, space, `,` and `:`. Only after that did a jump table take the rest.
   - The cause is the outliner. `space?` is shared by three calls, and `ir/outline.go` made it a function returning `{i64, i1}`,
     which the caller branched on.
   - That is a case of a case: the callee introduces a sum, 𝔹 = 1 + 1, and the caller eliminates it. Apart, the Boolean is
     materialized, and LLVM, inlining it back, speculates the disjunction into one bit test that its switch formation cannot
     fold into the one table.
2. **Three invariant tests stayed in the loop.** The two limits (`nn ≥ 512`, `sp ≥ 32`) and the dead arm `i < 0` were tested at
   every byte.
   - The arm `i < 0` is decided false (i ∈ [0, 1024]); LLVM wrote it as `s5 < −1` at the back edge.
   - The cause is the release pass. The parser's stack table dies at each of the loop's four exits, so it is released in each,
     an inlined `lang.release` with alias scopes of its own. LLVM can neither merge those arms nor fold the dead one. The old
     compiler's state translation carried the table out of the loop and released it once.
   - `llexp4` (tree-2026-12-03, the releases deleted by hand) had shown the tests leave the loop, and still measured no faster,
     because the two-stage dispatch remained.

`llvm-mca` on the loop over a space (`-mcpu=alderlake`): the old compiler's 1.5 cycles a byte against the evaluator's 3.0, bound by
six branches on two branch ports. On Skylake, 1.8 against 3.5.

## The two laws

- **A case of a case stays together where it runs once an iteration** (`chosenAfter`). A block in a loop's body whose truth
  value its region then chooses by stays where it is, so the sum's introduction and its elimination meet in one function, where
  they fuse. This is the dual of the outliner's existing rule, which already kept in place a block that chooses by a truth value
  made before it.
  - The cost model says where. Outlining shares code, which is space, paid once a copy. The fusion saves a materialized truth
    value and its second test, which is time, paid once an execution. Only in a loop's body does a block run more than once a
    call.
  - Kept everywhere, the law made `trp.exe` 35,840 bytes, past its bound of 34,816: TinyRetroPad's choices lie outside its
    loops. Kept in loop bodies alone, it is 34,816, and the tree's scan is still one switch.
- **A release every exit of a loop makes is the loop's continuation's** (`joinExitReleases`). Where each break releases a table
  of one type, late (nothing after it allocates), each break moves the table into one more result of the loop, and that result
  is released once, after the loop. It is owned, since it is a join of owned values each moved in. On every path the same
  storage is released, before any allocation could have reused it.

With both, `clang -O2` gives the evaluator's loop instruction for instruction as the old compiler's. The back edge is
`inc; cmp; je`, the dispatch `movzbl; lea −9; cmp 84; ja; movslq; add; jmp *`, and the limit tests are before the loop with no
guard in it. Same code, same time, so the 1.10× should be gone; the clock that confirms it is owed to a quiet machine.

## What failed first

- The release join first asked for each exit's release at the region's very end. A constant follows the release before the
  break, so it matched nothing. It now asks that nothing after the release allocate.
- It then refused to take one value at two exits, a guard against taking a value twice within one exit that I had applied
  across exits. All four exits release the same table, the loop's own.
- A debug print added through a heredoc lost its `\n` (the standing rule: scripts with escapes go through the Write tool).
- The release join first carried every table out of the loop, and W11 refused two of the old compiler's windows programs
  (`pow-big`, `render`). A table made before the loop, carried out, is no longer owned: a loop lies between its definition and
  the move. Such a table is in scope after the loop anyway, so its release moves there and the loop is unchanged. And the old
  compiler's tables may be moved only once, so one made in its loop is carried out only where it is the evaluator's buffer,
  whose several moves on separate paths W11 owns (`oneJoin`). The old compiler's emission is then byte-identical.
- The case-of-case law kept everywhere cost TinyRetroPad its size bound, caught by `TestTheEvaluatorsSizeIsHeld`, hence the cost
  model above.

## Paid and bought

- **Run time**: modelled, not clocked. The per-byte loop is the old compiler's instructions, which `llvm-mca` puts at 1.5 cycles a
  byte against 3.0. The clock is owed (Q).
- **Emitted text**: the old compiler's, none (the check is byte-identical on 728 programs). The evaluator's windows code for the
  tree changes, its answers the same (the check's `eval` steps).
- **Code size**: the measured parser holds one release where it held four, and `space?` is inlined at its calls in the loop.
  `trp.exe` stays at 34,816 bytes.
- **Compile time**: noted by the check, not judged. **Proofs, refusals**: unchanged.
- **Compiler lines**: `ir/outline.go` +35, `ir/release.go` +110; planted faults `PlantCaseOfCaseOutlined` and
  `PlantReleasePerExit`, witnessed by `TestTheTreesScanIsOneSwitch`.

## Not built

- The other two parse instances (the literal documents') still release in each exit: their exits' releases are not all late, or
  not all of one type. They are not measured.
- The dead arm `i < 0` as `unreachable` (ADR 0183's owed item). With the release joined, LLVM folds it, so no program here needs
  it.
