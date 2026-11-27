# disjuncts: a condition is the join of its disjuncts, and a proven invariant is assumed at its head

2026-11-27. The wrong answer [templates-2026-11-26](templates-2026-11-26.md) found, fixed ahead of
the plan (hamza, 2026-11-26: "Split, then fix"). [ADR 0183](../../docs/decisions/0183-a-condition-is-refined-as-the-join-of-its-disjuncts.md).
Time limit: one working session, met.

## What was built

1. **An arm's value is its yield** (`ir/interval.go`'s `armCond`, `ir/restrict.go`'s `conjArm`,
   `armConst`). An arm ending in a branch is (c ∧ Y₁) ∨ (¬c ∧ Y₂), never its first yield.
2. **A condition refined as the join of its disjuncts** (`branchCond`, `joinDisjuncts`). α preserves
   joins, so each disjunct is refined alone. One refined to ⊥ drops out, one left is applied
   exactly, and two are joined value by value. A disjunct whose arm never yields the value, by
   its form, costs nothing, so `a ∧ b` holding is c ∧ b alone, as before.
3. **A guard's difference in the zone** (`condDiff`, `noteDiff`). x rel y, or (p − q) rel c,
   records the entry for x − y (or p − q), scoped to the arm, joined as values are. Only the
   pairs some subtraction reads are recorded.
4. **The enclosing conditions applied again** (`arm`, `pending`, Granger 1992). One step, for a
   condition whose refinement joined two live disjuncts, where its support meets the arm's own
   refinement.
5. **A proven invariant assumed at its loop's head** (`ir/lower.go`'s `awaitInvariant`,
   `tailLoop`, `assumeInvariant`). Its linear conjuncts become `assume`s on the loop's trailing
   variables. The loop is found through a build's or a let's body and matched by the λ's text.
   Only the mark labelled proven is assumed.
6. **A component `ensure`'s affine term** (`componentEnsures`): Read's n ≤ len(p′) − lo is the
   term's interval image.
7. **A proven ascription converts its operand** (`ir/words.go`): `the T x` with T ⊆ S ∩ U, the
   residue maps the identity there.
8. **The programs state their invariants**: `lib/os/windows.oro`'s `repair` `0 <= i && 0 <= s &&
   s <= i`, `examples/os/wc.oro` and `wc-nested.oro` `k <= n`, and `wc-nested`'s `runes` `kk <=
   n` under `where k <= n`.

## What was measured

- The witness (`m > 0 && (x < 10 || x > 20)`, then `m == 1`): f(1, 15) is 1000 on Go, JavaScript,
  the JVM and windows, where windows printed 232 and the JVM −24.
- `TestAnArmsValueIsItsYield` runs five executions on four targets. Every value each defines lies
  in its fact, and under the old reading f(1, 15)'s arm has m = 1 outside ⊥.
- `TestAFailedConjunctionIsTheJoinOfItsDisjuncts` checks wc's tail in miniature on four targets:
  the result is in [0, 3], 75 executions are contained, and each of its two faults leaves n − k
  unbounded.
- `TestAProvenInvariantIsAssumedAtTheLoopsHead`: i − s ∈ [0, 100] under 0 ≤ s ≤ i on four
  targets, [−100, 100] under the fault.
- `TestAnEnsuresAffineTermBoundsItsResult`: wc's Read count is in [0, 65536], and 2⁶³ − 1 under
  the fault.
- `TestAProvenAscriptionConvertsItsOperand`: `s ∈ 0..10 = a + b` compiles, and W5 under the fault.
- The emission sweep: 621 emitted and 263 refused, as the baseline. The twelve programs compile
  again on proofs that hold.
- Was HEAD's vacuous proof of `repair` also a wrong answer? A windows program printing
  `os.text_of` of `a E2 82 b C3 LF F0 9F 98 80 z ED A0 80 ! LF` prints the same maximal-subpart
  repair at HEAD and now (three U+FFFD for ED A0 80). The arms read as dead were still printed,
  so this input met no wrong answer, though nothing proved them.

## What failed first

- **The sound rule alone refused the twelve programs**: the misreading had been their proof, and
  repair needed its invariant assumed.
- **The invariant was not assumed.** Four separate causes:
  - the mark at lowering was labelled undecided;
  - the loop carries its written buffer first, so the arities differ (7 against 6);
  - `Closed()` rebuilds a term, so a pointer key answered about a copy;
  - and a proven invariant takes the proven-fact branch, where nothing awaited it.
- **wc's tail then met W5**: a sum held in U (Read's count unbounded) reached a signed loop
  variable through an ascription that `eraseThe` removed. Both premises were fixed (items 6, 7),
  and the sum is now a word.
- **wc's n − k ≤ 3 from a claim** (`t ∈ 0..3 = n - k`): the logic proved it, and the decision did
  not read it. The disjunct join and Granger's step give the decision the fact itself.
- **Compile time 6.4× on tokenize** at the first build. It had three causes:
  - every disjunct was probed, and the one live disjunct run twice;
  - every enclosing condition was re-applied at every arm;
  - and the per-disjunct maps cost garbage collection.

  The fixes were: a disjunct empty by its form is skipped, only lossy conditions whose support
  meets are re-applied, slices replace the maps, and only zone pairs that a subtraction reads
  are recorded.
- **The first planted faults saw nothing**: the logic decides a range claim the intervals miss
  (ADR 0148), so the witnesses read the decision's facts and run the interpreter.
- **The old reading under its fault** was not the old reading, since the new `armConst` is sound.
  The fault restores `oldFirstYield`.
- **Two older faults lost their witnesses**, both to finer proofs.
  - *ReadAt's component `ensure` ignored* (`TestCmpComparesOnEveryHost`) no longer refuses cmp on
    JavaScript. Its offset is held as the pair of digits there, the guard `off >= 2^50` failing
    is a disjunction on the digits, and its join bounds the high digit. So cmp no longer needs
    the `ensure`, and refusing it would be wrong. The witness is now the count scaled, `x ·
    2^40`, stored in a table: a word by n ≤ 4096, refused without it.
  - *A loop's table ends unread* (`TestALoopsThresholdsReadATablesLength`) still sends the
    merge's index past the word, with its lower end now 4, the arms' own. The test reads the
    upper end.

## Paid and bought

| | |
|---|---|
| compile time | serial and warm, HEAD's `gen` built in a worktree, alternated: `tokenize` windows 1.16–1.20 s against 1.03–1.05 (1.13×), `fnv` windows 2.24–2.35 against 2.01–2.22 (1.08×), `count` windows 2.15–2.20 against 1.98–2.26 (1.09×), `twosum` java 517–520 ms against 373–377 (1.39×, +145 ms), `power` windows 5.9–6.2 s against 4.9–5.2 (1.22×), `horner` go 287–303 ms against 249–259 (1.17×); the plain check's parallel sweep notes 2.18×, under load; owed: a `-timing` run on a quiet machine |
| run time | the benchmarked functions (`genTokens`, `genMeasure`, `tokenize_tokens`, `tree_measure`) unchanged; what changed in the gauntlet's files is `run`'s literal instance, whose regions are now proven dead |
| code size | the emitted corpus 15,167 lines added and 21,853 removed (`status-win`'s definitions kept as functions); dead regions printed with no flags (their facts ⊥) |
| proofs | 14,274 of 14,328 operations and 1,856 of 2,159 loops, against 14,287 of 14,341 and 1,861 of 2,165: `status-win`'s 20 operations and 8 loops, inlined, are now 7 and 2 in its two kept definitions, and `shortcircuit-win`'s loop is proven (303 left, one fewer) |
| refusals changed | none in the corpus (621 and 263); the book's ledger without `cap_in` accepted on JavaScript (20.7) |
| compiler lines | +566 −21 in `ir` (`interval.go` +369 −13, `lower.go` +114, `restrict.go` +65 −8, `words.go` +18), tests 249 (`ir/disjunct_test.go`) |
| language lines | three invariants and a `where` in `lib/os/windows.oro` and the two wc programs |
| emitted text changed | 37 files: Go 4, JavaScript 2, the JVM 5, windows 26 |
| rules made less general | none; an invariant's non-linear conjuncts are not assumed (as before, nothing was) |
| owed | the `-timing` judgement; a dead region printed as such (`unreachable`), not its code with ⊥ facts |

## What was not built

- **A dead region removed**: an arm the decision proves unreachable is printed with its values
  untyped (a `long` and a cast on the JVM, no flags on LLVM), never executed. Replacing it by
  `unreachable` (ADR 0090) is the algebra's consequence, and it changes many outputs.
- **A relational widening** (octagons) deriving wc's `k ≤ n` itself: the program states it.
- **An invariant's non-linear conjuncts** assumed at the head.
