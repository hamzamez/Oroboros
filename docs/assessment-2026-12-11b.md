# Assessment: the old notation's datums, fragments and theories the targets' own, and Node archived (2026-12-11, second)

The plan in force is the one set 2026-12-10, scored by [assessment-2026-12-11](assessment-2026-12-11.md), the plan of its
§5. hamza, 2026-12-11: "If that is what the algebra says, go ahead, follow it" (the old notation removed, after phase 0's
meaning was found computed once already); "I agree with A, and add more, in a library it is preferable to call the target
API already declared instead of using the host keyword"; "a, archive node. And because the other target is android, we are
going to archive java as well, keep that in mind". Due by count, 28 commits since c7cf1e07, taken at the plan item 4's end.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 3. a target file as phase 0 | ADR 0220 steps 2–4: the loader's 56 checks of meaning witnessed, then sets, declarations, the model's record | **The checks: 36 witnessed, 13 dead and deleted, 4 wrappers, 3 owed.** Phase 0's meaning was found computed once already (phase0-sets §2b), so the work became the old notation's datums, removed form by form: the carrier, the module, the set, the claim, the host declaration and the program definition are nodes read once into their trees ([targetforms](../gauntlet/results/targetforms-2026-12-11.md)); the declaration's second phase and the model's own words remain, small |
| 3b (added by hamza) | a fragment a module of the target's colimit, calling its target's declared API | **ADR 0221**: fragments read by the module table. The JVM's declarations checked against the JDK for the first time (`TestJVMHandDeclarationsAreTheHosts`), its print, `Getenv`, ReadFile, WriteFile and error kinds over them; a throwing call run by its target (**ADR 0222**); JavaScript's print over `js/console`, checked against WebIDL |
| 4. the embedded libraries into the targets | | **Done**: four theories, each with its parameter the target's definitions, none embedded ([theorylibs-research](theorylibs-research.md)) |
| Node (hamza) | archived | **ADR 0223, done**: Node.js an engine, 23 baseline rows gone |
| 5–7, the owed faults, Q | | Faults 8 → 4 (two deleted, two witnessed, one joining the kept-call law). `-timing` judged on a quiet machine: 0.47×, none slower, the table re-recorded |

## 2. What this round established

- **A check that compares by name fails where the host overloads.** Java's `write`, `write2`, `write3` are the survey's
  numbering; a method's identity is its descriptor, so a hand declaration is matched by the member it calls and its arity.
  The first check of the JVM's declarations found no wrong one; the first check of `js/console` found every member declared
  to return a value where the standard returns `undefined`.
- **A theory with a parameter is the target's to instantiate.** Four theories were instantiated by editing a copy of their
  text; each parameter turned out to be a fact of the target alone (the digit's width, whether the host multiplies two
  digits into two), and each constant derived from it folds to the literal the copy wrote.
- **A fused choice's arm is on its own path** (p3bound): the join after a choice marks gone what either arm wrote over, and a
  second choice on the same test re-enters each arm with that arm's store, where the other arm's overwrites never happened.
  A correct program was refused since the fusion was built, found by the random test.
- **A module exists by its definitions as much as by its primitives**: a fragment that calls declared API defines no
  primitive, and a hint said its module was none.
- **An expression statement is a host's restricted form**: an unread host value that is no call printed as a statement Go
  and javac refuse; now `_ = e` and `{ var oroD = e; }`.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py c7cf1e07 HEAD`: **25.4 → 25.6 : 1**.
- The compiler 135,101 → 135,991 lines: `core` +555 (the targets' trees), `ir` +254, `emit` +49 (the theories left, the
  checks and the target's forms came), `eval` +32.
- Its tests 30,308 → 30,506.
- The targets 12,535 → 14,997: the four theories, now counted where they live, and the JVM's declarations.
- The language's own programs 5,322 → 5,317; the acceptance programs unchanged.

Another round of the compiler's own state, as the plan asked: no program grew.

### 3.2 Precision and performance

- **Proofs**: 4,955 of 4,957 operations and 1,166 of 1,246 loops, the corpus without Node's compiles (5,290 of 5,292 and
  1,212 of 1,296 before; every one of Node's operations had been proven).
- **Run time**: the JVM's 400,000 prints 0.98×; 3,000 file reads no slower; every other emission byte-identical but the
  JVM's and Node's accepted texts.
- **Compile time**: judged at 0.47× before this round's later steps, which are owed a judgement on a quiet machine.

### 3.3 Soundness: the round's findings

**Wrong answers**: none found. **Correct programs refused**: the fused arm (fixed). **Invalid programs emitted**: the unread
host value on Go and the JVM (fixed), since the host declaration was built. **False texts**: the hint that a module of
definitions is none (fixed); a misplaced fragment named twice once a target glued a second layer (fixed).

### 3.4 Process failures

1. **A comparison with the base reading this tree's targets**, twice planned and once run: `gen` reads the target files
   where it runs, so a base compiler must run in a worktree at its commit; the run that did not refused every JVM program.
2. **Seven changes described from one**: an accept's reason called seven renumberings, read from a single diff; four were a
   false refusal text, caught reading the accept's list. Read several members before naming a change.
3. **A commit before its check** (a prose note), then a check run through a pipe and a `timeout`, whose verdict could not be
   read; then the file's CRLF, and a fix that staged its deletion. Each was undone; the rule, a check to a file, read whole,
   before every commit, stands.
4. **A corpus byte-identical and a book changed**: the misplaced fragment named twice shows in no corpus compile, only in
   chapter 20. The book step belongs to every step that changes a refusal's text.
5. **A verdict reused where its inputs had gone**: the alpha test read a deleted Node file, and a full check passed because
   its verdict was reused. The check's key for that test does not read the files it opens.

## 4. What is left

- **ADR 0220 step 4's remainder**: the host declaration's second phase (the reader building the tree, its datum D's image)
  and the model's own words. Small; done where the code reaches them.
- **The four kept-call faults** (TableInvariant, NumeralOnFixedLimbs, WidthAtKeptCall, WidthConflictUnseen), one law of
  ADR 0214's: a proof or a program each. **Three loader checks** owed.
- **The JavaScript printer's paths Node alone reached** (ADR 0223): a fallible host call's run, a lent segment's read, a
  failure's null niche, checked by nothing until a browser API needs them.
- **ECMAScript's declarations** (`js/Math`, `js/Number`, …): checked by nothing; their typed source is TypeScript's
  `lib.es*.d.ts`, not on the machine.
- **The check's key for a test that opens files** (§3.4, 5).

## 5. The next plan

1. **Plan item 5**: every declared target brought to the new state, Go, the browser and windows stating their realizations
   (ADR 0088's "until restated"), the language's names no longer found by spelling. **Not the JVM**, which is to be archived
   (hamza, 2026-12-11).
2. **Plan item 6**: ρ and ι as each target's data (ADR 0083 item 1), by what item 5 states.
3. **Plan item 7**: the specification in J (38 of 51 files).
4. Beside, where the code reaches them: the datums' remainder, the four kept-call faults, the check's key.
5. Then Go's packages resume.

Q, on a quiet machine: `-timing` of this round's tree.

### Deliberately not next

The JVM's three remaining templates and its restatement, and Node's (archived); a typed source for ECMAScript (a download,
hamza's); Go's packages until the targets are restated; and the last assessment's list.

## 6. For hamza

1. **Java**: you said it will be archived for Android. When, and does Android's target come first? Until you say, the JVM
   stays as it is and gets no new work; item 5 skips it.
2. **Q** needs a quiet machine: `-timing` of this round's tree.
3. **Push**: main passes the full check at its last commit.
4. **The book session** has L76–L80; its B22 is merged (the Node runs moved, §20.1 taught from `js/console`).
