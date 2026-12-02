# Assessment: step 4's first round, and a regression found (2026-12-02b)

The plan in force is assessment-2026-12-02's §5 (the rewrite's next steps). 25 commits since it, so one is near due by the rule
(assessment-2026-11-15 §3.4); written now because the round changed what the next plan should be.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, step 4: ρ and ι as data | the rows, ρ the least assignment, ι substitution; each pass deleted in the step that replaces it | the rows and ρ: **done in substance, measured** (rho-research §6–§9, rhotrace): the integer rows' choices are rules of one system (`ir/rho.go`), and on the sweep's 131,845 values they are one choice from one set of facts; one decision now serves two rows. ι: **not begun** as code: each target already states each row's operations as host terms, and what is code is each row's signature and the rewrite applying it. **No pass deleted.** |
| 2, step 1's 10,000 random programs, the gauntlet's run time | through the evaluator | **done**: 10,000 programs, the same verdicts and answers as their meaning (fa083dbd); the gauntlet by the evaluator Go 1.004, JavaScript 0.962, the JVM 0.894, windows 1.03, `tree` 1.11× owed |
| 3, step 3's 16 KB | `trp.exe` | 36,864 → **36,352** bytes, below the old compiler's for the first time, after a regression to 45,056 was found and undone (getput); **16 KB not met** |
| 4, step 5 | the old compiler deleted | not begun |

## 2. What this round established

**2.1 The passes chose by more than the facts, and each place they did was a defect or a rule to state.** Measuring the passes
against one ρ found: an ascription demanding ℤ (ADR 0079's consent, which ADR 0150 had withdrawn), now ADR 0208, so
`square(n) / 2^40` is two words on Go and the JVM and compiles on windows; D_A's copy of the double word's selection seeing an
ascription the pipeline's never sees; the rung's ascriptions read in the wrong numbering (finding 240, five loops counted proven on
⊥ facts); a statement's value given a row apart from its argument's (finding 241, a JVM `main` javac refused). Measurement found
them; reading the passes had not.

**2.2 A realization chosen by the facts is often shorter than the one chosen by the representation.** A natural's high digit is
0 (Go's double-word products lose their corrections), and the signed product of two words is `Math.multiplyHigh` alone, the
corrections cancelling whatever the signs (the JVM). ADR 0088's rule, read by the printers.

**2.3 What no check holds drifts.** The evaluator's size was held by nothing, and TinyRetroPad grew 8 KB for a day after a
change made for run time (7e59053e). Its cure was the algebra's again: a constant made where it is read, and a slot's leaf written
back only where it changed (GetPut). The size is now held (`gauntlet/check/evalsize.txt`).

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py`: overall **29.4 : 1** (29.3 at the last assessment), the compiler 152,480 lines, the language's programs
5,193; `eval/` 8,691 lines more, uncounted. `ir/` and `eval/` together +969 and −360 lines this round. The balance is not this plan's
measure, the deletion is, and nothing has been deleted yet: step 4 has so far added a constraint system beside the passes it is to
replace. That is the round's weakness.

### 3.2 Precision and performance

Proofs: operations 14,488 of 14,540 (six added with a differential case, all proven), loops 2,139 of 2,457 (five false proofs
removed). Compile times noted 1.15–1.6× the baseline across the round's sweeps, the machine's state, not judged. Run time: the double
word's products shorter on Go and the JVM, not measured; TinyRetroPad's window procedure no longer allocates 44 tables nor copies its
state at each message, not measured.

### 3.3 Soundness: the round's findings

- 240 (old compiler, JavaScript): a loop's facts made ⊥ by an ascription read in another numbering; five loops counted proven.
  Fixed, `PlantAscribeRenumbered`.
- 241 (old compiler, the JVM): a `main` printing a value past the word last returned a `BigInteger` as a `long`. Fixed,
  `PlantStmtValueApart`.
- ADR 0208's first rule ("the operand's fact lies in E") left an export's unstated result in a word, which the check refused before
  any commit; the rule is the selection's, not the fact's.
- Re-entrance asked of two programs (a window procedure's write while a send runs it again): both compilers right, now held.

### 3.4 Process failures

- A change made for run time (7e59053e) was not measured for size, and nothing held size; found a day later by hand.
- A commit on the evaluator's tests alone (6b01d4bd) was not gofmt-clean; a commit takes the full check.
- A heredoc ate a backslash four more times; the rule is in memory and was not followed. Long text goes through the Write tool.
- A planted fault was first written that changed nothing (restoring a slower correct form); a fault makes something false.

## 4. What is left

Step 4's ι (the rewrites, and the deletions that are step 4's measure); step 3's 16 KB; the windows `tree` 1.11×; step 5. The plan of
assessment-2026-12-01 waits for all of it, as agreed.

## 5. The next plan

In the algebra's order, each item's emission held or its change accepted with its reason:

1. **A table of constants as static data**: a closed table is a constant of the program, made never, released never, borrowed by
   every reader, a copy only where written (the IR's globals, spec §2.4, which nothing produces yet). Every target; measured on
   `trp.exe` and the gauntlet.
2. **Step 4's ι, the rewrite once**: §6's three rules over the chain S, U, ℤ applied by one rewrite with each row's signature a row
   of `intRows` (done for the table), the words' and the rung's statement rewrites its two instances; then the passes it replaces
   deleted. Each move byte-identical.
3. **Step 3's 16 KB**: what `trp.exe` holds now (the commands' 1,376 lines, `reuse_fit_raw` for the path's copy), each read by the
   algebra before it is cut.
4. **The windows `tree` 1.11×**, owed before step 5.
5. **Step 5**.

### Deliberately not next

The plan of assessment-2026-12-01 (it waits, as agreed); ADR 0208 where no double word exists (JavaScript, i686), until a program
asks; a comparison of a value of U with a possibly negative one raised to E (the one ρ would accept it; no program asks); the rung's
input facts kept across it (measured to move no row); any language feature.

## 6. The one sentence

The representations are one choice, measured, and the measuring found two old defects and a rule (ADR 0208); the rewrites that
apply them, and the deletions that are step 4's measure, are next after a closed table becomes static data.
