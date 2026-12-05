# A normal form is the evaluator's residual, read back in J (2026-12-05)

ADR 0212 (hamza, 2026-12-05: "let's go with option 1"): `cmd/oro` prints the evaluator's residual, reified into a core term and
printed by `core.ShowTerm`, so the old reducer's last reader of a program goes. Normalization by evaluation (Berger and
Schwichtenberg 1991): evaluate with the parameters reflected as unknowns, then reify.

## What was built

- **The reading, `ir/reify.go`** (`ir.Reify`): a region's values a block's bindings, `branch` and `if` an `if`, `loop` a `loop`
  with `again`, `fn` a λ, a call its application, an integer operation its operator, a π the identity on its value, an
  ascription and a claim's obligation their operand. Where a value stands is ADR 0071 read backwards:
  - a value used once by a statement of its region is written at its use where the effects that term then does are the
    residual's own order of them, with no effect that stays bound falling inside (`effectsInOrder`): `a = shout(1);
    b = whisper(2); h(b, a)` stays bound, `h(shout(1), whisper(2))` is written in;
  - an effect the program bound stays bound (its binder is where the work was written);
  - a pure value used once in one arm is written in that arm (an arm runs at most once), never into a loop's body;
  - a value used twice, or under two statements, is bound under the program's name where the evaluator kept one
    (`Stmt.Binder`, `Region.Binders`, recorded at `apply` and at a loop's variables), else a fresh one.
- **The evaluator's normal form** (`eval.NormalForms`, `Program.normal`): each export staged with its parameters unknowns, the
  compile's load checks first (names, no recursion, addresses, spreads), no claim decided and no representation chosen
  (a constant past the word its literal); a function-valued result read back at its arrow by η (`eta`, a λ region, NbE's
  reify), an unknown applied a neutral term (`ir.ApplyName`).
- **`cmd/oro`** over it: an export's own refusal ends the forms after the ones before it, as before; the notes of a name the
  target provides over the program's.

## What failed first, and the laws it found

The book's 145 `oro` blocks (138 sources, 142 source-and-target pairs with the one `core` block) were the test: old `oro` (the
reducer) against new, each pair compared whole. First run: 91 the same. What differed was, in order of what it taught:

1. **The reading's own**: a π counted as a use; an effect written in out of order (`h(whisper(2), shout(1))`); an unused pure
   constant printed as a statement; a pure value used once in an arm bound before the choice; binders lost through a
   definition's call; loop variables `v1, v2`. Each fixed as the rule above.
2. **Two correct programs the evaluator refused, and so the compiler since 5(d)** (the book's 5.9 and 5.10):
   `(if c { f } else { g })(7)`, "which function a choice gives is not known", and `if c { shout(1) }; 7`, "one arm gives the
   unit () and another a value". Both are commuting conversions of a choice (Girard's case-of-case): an application
   distributes over it, by the tree where an arm does something (`(if c { shout(1); f } else { g })(7)`) and as a value of
   staging, `choice{c, f, g}`, where its arms only give functions (`hof.oro`'s `picked_later`, the choice made in one place and
   applied in another); and a discarded choice is its arms' effects joined at the unit, a relevant value in an arm still owed.
3. **What the evaluator decided less than the reducer, the laws of a Boolean choice (5.10)**, now the evaluator's: L1 a
   condition is known in its arms (`if c { if c { x } else { y } } else { z }` is `if c { x } else { z }`, `p && (q || !p)` is
   `p && q`); L2 `if c { true } else { false }` is c where the arms do nothing else; L3 `if c { a } else { a }` is a, the arms'
   residuals α-equivalent and leaving no place apart, effects and all since exactly one arm runs.
4. **A soundness rule the evaluator lacked, ADR 0114**: a fold is an equation between pure terms, and the evaluator folded a
   language operator at constants whatever its primitive's purity (`tutorial-sloppy`'s `3 * 4` printed 12). No compiled target
   declares an impure operator, so no compiled program changed; the rule is kept.
5. **What a normal form is not**: the compile's load checks (recursion refused, ADR 0014: the new `oro` had staged a recursion
   that ends, and printed its value); a claim decided (`digit_twice`'s claim, a compile's); a representation (`2^64` on a
   target with no bignum).

Last run: **131 of 142 the same**. The eleven others are the evaluator's answers, each read:
- four arity messages and two "does not end", worded as the evaluator words them;
- `if c { shout(1) }` as a function's value (§5.9's `alone`) refused: a number or nothing, no set holds both, the section's own
  point; `then_more` is accepted;
- three statements printed as J's statements, `shout(1); 2`, where the old printed `#_ = shout(1); 2`, no J;
- `a = { n = shout(5); f(n) }` read back as `n = shout(5)`: the pure `f(n)` nothing reads is gone;
- a statement whose value is a function, refused by ADR 0116 where the old `oro` printed it.
The book's 12 blocks are regenerated (11 `oro`, one `gen go` the law L2 made shorter, `return (v3 == 0)` for
`return ((v3 == 0) || false)`), and the book session told (exchange L38).

## Faults and witnesses

`TestANormalForm` (`cmd/oro/normal_test.go`): fourteen lines of the book's sources, each one rule's, and each rule's fault seen:
`ir.PlantBoundEffectWrittenIn`, `PlantEffectsReordered`, `PlantArmValueBound`; `eval.PlantChoiceAppliedWhole`,
`PlantChoiceOfFunctionsRefused`, `PlantDiscardedChoiceJoined`, `PlantConditionForgotten`, `PlantChoiceOfTruthKept`,
`PlantSameArmsKept`, `PlantFoldImpure`, `PlantNormalFormNoEta`. Two rules with no fault are said there: a neutral
application and a constant's literal. `TestARetractionIsOneValue` deleted: it pinned the old reducer's step count, a rule of the
code ADR 0212 deletes; its fault `core.PlantOptionRetractionBranches` goes with that code.

## A process failure, found by the check

`TestTheBitOperationsAboveTheWordRun` failed twice in the full check, stein on windows "context deadline exceeded", and passed
alone in 108 s. Its program runs in 9 ms. The test harness made the command, and with it the run's two-minute limit
(timeouts-2026-11-19), before the build, so a compile of 50 s on a loaded machine spent the run's limit before the program
began: the harness measured the compile against a limit meant for the run. The command is now made once the build is done
(`built`, `cmd/build`'s `runOn` and `runOnMayFail`); its fault `PlantLimitFromBuild` makes it before, and
`TestAProgramsLimitIsItsRun` sees it, a 500 ms build and a program that exits at once under a 300 ms limit.

## Paid and bought

- Lines: `ir/reify.go` new; `eval/` about 330 in (the normal form, the three laws, the two conversions, the choice value,
  binders, ADR 0114's fold); `cmd/oro/main.go` rewritten smaller (`-fuel` gone); the test 104.
- Emission: five texts change, each smaller and accepted. Four are L2: `((x == 0) || false)` is `(x == 0)` in `lines` and
  `ages` on Go and `eq` on Go and the JVM, the evaluator's `||` closing over a known `false`, as the old reducer's did. One is L1:
  TinyRetroPad's `document.answered` on windows, a second choice on a condition its arm knows decided, a join and its two slots
  gone. Every outcome is unchanged (732 emitted, 355 refused).
- Proofs: unchanged, 17,770 of 17,772 operations and 2,564 of 2,885 loops.
- Compile time: not judged (plain check).
- The book: 12 blocks regenerated, prose untouched (the book session's).

## Not built

- The old reducer's deletion, which this unblocks: six other readers first (`ir/keep.go`, `realize.go`, `callback.go`,
  `claimconst.go`, `emit/doublefunc.go`, `limbfunc.go`), and `env.CheckProgram`, which lives in `core/reduce.go`, moved.
- L3 over arms with π-parameters (a comparison's arms rename what they compared) or nested regions.
- A residual's `#apply` and a constant's literal past the word reach no compiled program; a normal form only.
