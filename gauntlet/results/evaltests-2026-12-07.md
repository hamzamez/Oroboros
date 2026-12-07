# evaltests: the evaluator's own tests in the check

Date: 2026-12-07. Found making the map copy (mapvalue-2026-12-07): four tests of `eval` fail on main, and the full check
passed. `cmd/check`'s compiler step ran `./planted/ ./core/ ./emit/ ./ir/... ./cmd/...`, and its eval step `TestGate` alone,
so the evaluator, the compiler since 2026-12-05, had its own tests run by nothing; `presburger`, the claims' prover, neither.
A path nothing runs is a path nothing checks (CLAUDE.md's first recurring lesson), here a whole package of them.

## The four

- `TestOneShapeIsOneFunction` read the outliner's names: `widen` is one function, `widen#kept`, made by the factoring pass
  (ADR 0214), which keeps the definition before the outliner sees it. The property held; the test asked the wrong pass. It
  now asks with factoring off (`eval.Factor`), where the outliner's anti-unification makes it, and its fault makes two.
- `TestAClaimInsideTheWordIsKeptByTheRung` and `TestTheFileIsItsTextsPrint` (the outliner's `PlantSameUnread` case): their
  planted faults reached their programs no more, because those programs now take the factoring path, which bypasses the
  rule each witnesses. With factoring off both pass, the rule and its fault as written: each now asks so.
- `TestATextBesideATableIsItsBytes`: no program of the corpus reaches the rule, `PlantTextNoTable` searched over the
  acceptance programs, the examples and the book's code on Go. And writing one found a defect: a join is not commutative.
  `array { t, "c" }` with t a byte table is refused ("a table and another a string literal"); `array { "c", t }` is
  accepted and prints `[]string{"c", v4}` of a `[]byte`, which Go does not compile. String and Array(0..255) are two sorts
  (Σ* and [0, n) → B, related by UTF-8 only explicitly, ADR 0187), and the rule that reads a literal beside a host's string
  as its bytes cannot tell a host string's bytes from a byte table of the language's. Skipped by name, its reason stated;
  to the plan ahead of what a program needs.

## What was built

- `compilerPackages` gains `./eval/` and `./presburger/`; `otherSteps` names the eval step's `TestGate`, left out of the
  listing, and a package holding such a test is run by its list, never whole.
- `TestEveryTestedPackageIsChecked`: each tested package of the module is the compiler step's by a pattern or another
  step's by name (`stepPackages`, the tooling's `gauntlet/stdlib`); a package neither names fails it.

## Paid and bought

- **Check time**: eval's suite, about 220 s of tests, scheduled by weight with the rest; presburger's 9 s.
- **Compile time, run time, proofs, emitted text**: none changed.
- **Lines**: `cmd/check` +25 and its test 55; three eval tests set `eval.Factor`.
- **Rule made less general**: none; one test skipped by name until its rule is decided.

## Not built

- The join's sorts and its commutativity, the host string's bytes beside a literal, and a witness for it.
- The rules the factoring path bypasses, asked with factoring on: whether that path needs its own (a claim kept by the rung,
  a shared parameter's uses) is owed a look.
