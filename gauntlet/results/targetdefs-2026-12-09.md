# Every target definition resolves, once a target, 2026-12-09

**What it was.** Found in scope-2026-12-09: a misspelled module in LLVM's `lang.discard` (`zzz.release`) compiled every
program that never staged a token's discard. A target's module is glued into a program only where the program reaches it,
because `core.LoadResolved` glues only the modules it wants. So a definition no program reaches was resolved by nothing. A
path nothing runs is a path nothing checks (CLAUDE.md's first recurring lesson). The cure is the declclaims pattern: once a
target, at test time, not once a compile.

**What it is.** `eval/targetdefs_test.go`, `TestEveryTargetDefinitionResolves`. For each of go, java, browser, windows and
windows32 it loads the target and writes a program that `use`s every module whose library holds a definition. Resolving
that program resolves every definition, since a module that is glued is resolved whole.

## Measured

| target | definitions | modules |
|---|---|---|
| go | 428 | 98 |
| windows | 176 | 16 |
| windows32 | 176 | 16 |
| browser | 10 | 3 |
| java | 8 | 3 |

No target has a definition at its root (path ""), checked by a probe, so the five rows are every target definition. All of
them resolve on today's tree: nothing was hiding.

**Planted.** The test writes a layer whose module `tq` has one definition naming an unimported module (`zzz.g`), and it is
refused. Separately, the real case was put back by hand: `zzz.release` in `lang.discard`. The test then failed on windows
and windows32, naming `lang.discard: zzz is not imported`, and passed again once the file was restored.

## Paid and bought

| | |
|---|---|
| compile time | none: the check is a test, not a compile's |
| test time | 0.5 s for the five targets (the loads are memoized by the process) |
| run time, code size, emission | none |
| proofs, refusals | none changed; a target's unresolved name now fails the compiler step |
| compiler, language lines | none (a test of 90 lines) |
| rule made less general | none |

## Not built

- **Resolution only.** Each definition's claims were tried too, under a time limit, by asking `Program.claim` of every target
  definition with a header after the same program, at unknowns of its sets.
  - Only 18 of Go's 428 definitions, 4 of the JVM's, 9 of the browser's and windows' `io`, `lang` and `os` cells carry a
    header in the program's signatures. The rest are templates and fallible declarations' retractions, whose `where` and
    `ensure` declclaims-2026-12-09 decides once a target.
  - The 18 are the print cells, the checked forms (`lang.add-exact` …) and `os/host`'s cells, staged by every program that
    prints, traps or reads a file.
  - Asked outside a staging, `claim` meets state only a staging sets up (a struct's layout, `eval/structs.go`), so the
    probe stopped there.
  - Deciding them once a target needs an entry point per definition, the realizations' way (`ir.StageEntry`). That is owed
    when a definition with a header is found that no program stages.
