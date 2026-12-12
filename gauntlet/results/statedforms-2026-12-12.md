# What a target computes with is stated (plan item 6, step 1), 2026-12-12

[ADR 0226](../../docs/decisions/0226-a-target-states-its-residues-its-shift-and-its-equalities.md). Plan item 6 is ρ and ι as each
target's data (ADR 0083 item 1). Read against the code, most of it stood: one choice of rows, the graded system (rho-research §11);
one rewrite for the words and the rung (`ir/rows.go`); each row's operations the target's by `realize` since
[realizego](realizego-2026-12-11.md) and [realizejs](realizejs-2026-12-12.md); the double word, the fixed limbs and K(ℕ\*) theories of
the target's layers (theorydouble, theorylimb, theorynat). What was not data was what the compiler still read off a declaration's
**name**, five things, each now stated by what it is:

| read off a name | what it is | stated |
|---|---|---|
| every operation's default form, by a search over the target's declarations | the first realization | the printers read the statement |
| `mul_wrap`, by its suffix | the residue's operation, π ∘ op | `realize `*` = js.`*` wrap js.mul_wrap checked …` |
| `decimal_word`, by its suffix | `decimal` on the word | a later realization, by its domain |
| `>>`, `shr`, `sar` and `&`, `and` | the shift and mask of x / 2^k and x % 2^k on [0, 2^N) | `repr shift 31 by js.`>>`, js.`&`` |
| `eq_KEY` | Δ at a sort | `realize eq_string = js.eq_string` |

## What it found

- **Windows' `/` and `%` had a form they should not have**: each is a guarded term, and the search supplied `sdiv` and `srem`, partial
  operations, for any the IR left unrealized. None was (0 compiles differ); one that is now has no form, and the printer refuses it.
- **The LLVM family's `repr shift 63` was read by nothing**: the search looked for `shr`, `sar` or `>>`, and LLVM's are `ashr` and
  `lshr`. The line is deleted; LLVM makes the shift itself.
- **A residue's window is checked**: JavaScript's six `*_wrap` declared their results in its whole word, and answer in S₃₂. The loader
  now asks a `wrap` declaration for the window of the target's `repr wrap`.

## Measured

0 of 1,084 compiles differ, with each declaration's statement alone and with all; and 0 of the browser's and Go's under `-checked` and on
fixed limbs, and windows' under `-checked`. `TestAStatingTargetsFormsAreStated` and `TestTheResiduesOperationIsStated` each see their fault
(`PlantFormsSearched`, `PlantDiagonalSpelled`, `PlantWrapUnstated`); the loader's four new refusals are met in
`TestTheLoadersChecksOfMeaningAreMet` and `TestReprAndFactAreRefusedOffTheirShapes`.

## Paid and bought

| | |
|---|---|
| emitted text, run time, size, proofs, refusals of a program | none on the corpus |
| compiler lines | about even: the suffix search and the spelling of the shift gone, the clause and its checks in |
| target lines | 20 |
| notation | `wrap W` in a `realize`, `by SHR, AND` in a `repr shift` |
| a rule made less general | none |

## Left of item 6

- `repr wrap`, `repr double`, `repr divide`, `repr scalar` and `repr big` each say a fact of the host's machine that a realization's
  domain could say: a width at which `+` wraps is the set its residue is in. Each is read in one or two places and stated, so none is
  found by a name; whether a fact stated once is clearer than one derived from six declarations is a question of taste, not of truth.
- The plain JVM's names, found by spelling until it is archived.
