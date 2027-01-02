# CLAUDE.md

Guidance for Claude Code working in this repository. **It states where the project is, not how it got there.** Each result has its document in
[gauntlet/results/](gauntlet/results/), each round an assessment in [docs/](docs/), each decision an ADR, indexed in [docs/decisions/README.md](docs/decisions/README.md). **Change this file
where the state changes; never add a "before", a finished item or a plan that is over.** The check's endings step refuses it past 8,000 words, or with struck-through text, or
with a second plan. The long versions are in git, the last at `cff90922` (32,500 words, before the 2026-12-13 rewrite).

## What this project is

Oroboros is a small language and build system that **parasitizes** target ecosystems rather than
abstracting over them ([ADR 0001](docs/decisions/0001-parasite-model.md)). Portability is a property a
program may or may not have, and the compiler computes it.
- **One mechanism, a capability graph**: modules declare what they require, targets what they provide,
  and building covers the first with the second ([ADR 0002](docs/decisions/0002-capability-graph.md)).
  **Emit at the highest layer the target natively provides**, and lower only as far as necessary.
- **General-purpose** ([general-purpose.md](docs/general-purpose.md)). **The targets are Go, Windows,
  Android and the browser** ([ADR 0039](docs/decisions/0039-the-targets-are-go-windows-android-and-the-browser.md)):
  the JavaScript backend's host is the browser (Node only tests it as an engine), the Java backend's is
  Android, ART its runtime of record.
- **The atom** ([the-atom.md](docs/the-atom.md)): λ-calculus whose normal form is a parameter. A target
  partitions names into primitive and defined, and reduction runs until only primitives remain.
- **Two levels** ([closures-direction.md](docs/closures-direction.md)): a static level, unrestricted and
  higher-order, erased by staging; a dynamic level of first-order tables and loops.
- **Two languages** ([ADR 0049](docs/decisions/0049-types-are-sets-and-the-logic-never-prints.md)): a
  computation that reduces and prints, and a logic whose types are sets and whose claims are formulas,
  which never prints. The one bridge is ρ, a representation chosen from proven sets.

## Working rules (hamza's)

- **Always be mathematical and algebraic, and reach for the literature.** Before building or declaring
  anything, say what it is: the set, the operation, the law, the theorem that makes the design sound,
  where the literature answered it. A host package is an algebra before it is a list of functions.
  Derive first, measure second, and never substitute a list of cases for a derivation.
- **Follow the derivation where it leads, even into a rewrite.** Propose the better design, whatever it
  costs to build; never present the cheaper option as the recommendation when the algebra says
  otherwise. When the algebra decides a question already in front of hamza, take it.
- **Spec first.** Nothing enters the language without a specification of how it behaves on every
  target; every primitive is classified in [primitives.md](docs/spec/primitives.md), and a Tier 1 name
  needs a conformance case ([gauntlet/conformance/](gauntlet/conformance/)). The test is not "is it
  useful": what does it mean independently of a target; what does each target do; if they disagree, is it
  observable (then Tier 2, no portability claim)?
- **An ADR per significant decision**, from the template in [docs/decisions/README.md](docs/decisions/README.md);
  its "Why not" is the point. A reversal is a new ADR. A rejected alternative raised later joins the
  "Why not".
- **A result document per step**, `gauntlet/results/NAME-YYYY-MM-DD.md`: what was measured, what failed
  first, what it cost, what was not built. **An assessment when a plan finishes**, not an ADR: it scores
  the plan, measures the balance the same way every time, names process failures, and sets the next plan
  with a "deliberately not next" list.
- **README.md's "Current work" is the plan for a reader**: updated when a plan is set and when an item
  finishes, dated, and saying no more than the plan.
- **Emission is byte-identical by default.** `cmd/check` compares every source × target's emitted code,
  outcome, proof counts and refusal text against [gauntlet/check/](gauntlet/check/). A difference is kept
  only when correct and no slower, with `-accept "reason"` (which needs the compiler and differential
  steps passing in the same run, and is logged in `ACCEPTED.md`); otherwise fix the code. **An accept
  that changes a count updates every document quoting it.**
- **Compile time is judged apart from correctness** (hamza, 2026-11-24, gauntlet/check/README.md): the
  plain `cmd/check` notes compile times and judges nothing; `cmd/check -timing`, on a machine its
  calibration shows quiet, judges them: 1.5× the baseline and 250 ms slower is a change for review,
  confirmed by a second sweep and a serial pair, pinned to one P-core, against `gen` built at the
  baseline's commit, the instance store off (hamza, 2026-12-10).
  To say how long one program compiles, time its binary serially and warm.
- **Every soundness rule gets a planted fault** that fails before its witness is trusted, the bug that
  shipped included; a refusal test states its reason, is checked for it, and computes its premise; a
  check refuses something false before it is trusted to pass something true.
- **As fast as the target written by a good programmer** (hamza, 2026-12-07): when a program is slower, ask what blocks
  it, the language or the compiler, and see where the algebra points. If the memory model is the cause, it is discussed
  again with hamza; if it is something not built yet, it waits for that to be built; if it is compiler optimization, more
  work reaches it. A gap is classified in its result document by one of the three, after a profile, never left "explained".
- **Every experiment gets a time limit.**
- **Every step keeps a ledger** (hamza, 2026-11-15: "if we are going to pay a cost, I would like we
  know what we paid, and what for"): a result document's **Paid and bought** names compile time, run
  time, code size, proofs, refusals changed, compiler and language lines, emitted text changed per
  target, and any rule made less general, each measured or named as owed. An unmeasured cost is not
  zero.
- **An assessment at least every ten days or 30 commits**, whichever comes first, even when a plan
  has grown rather than finished (assessment-2026-11-15 §3.4).
- **Keep documents current.** A stale status line is worse than none; fix it when the thing ships.
- **The book moves with the language** (hamza, 2026-11-20): a change to the language (a construct, a
  word, a meaning, a refusal a program can meet) updates the chapter that teaches it in the same step,
  its examples written, run and checked by `docs/book/check.go`, and [not-built.md](docs/book/not-built.md) made true
  again; where no chapter teaches it, write one or split one and renumber. Brick by brick: a chapter
  uses only what the chapters before it introduced, shows a refusal before the working form, and
  leans on examples and edge cases. Each defect writing it finds joins the findings index in
  `docs/book/README.md`.

## Primary documents

Read these before planning anything in their area. A document stays here until everything in it is built (hamza, 2026-10-10), and what is left of each is in [not-built.md](docs/decisions/not-built.md).

| document | decided by | what is left |
|---|---|---|
| [settypes-research.md](docs/settypes-research.md): types are sets; §5's map of what is decidable, by own procedures and no SMT | ADR 0049 | the algebra of sorts, when a program states a set it cannot write; sets of strings; a claim of a map's keys with their values |
| [spec/abstract.md](docs/spec/abstract.md): the language as the initial algebra of a binding signature, its meanings homomorphisms | ADR 0050 | erasure and obligations on the trees |
| [pointers-research.md](docs/pointers-research.md): an address is an offset in a region, ownership a view in the logic | ADR 0084, 0191 | what a host call does with a pointer, told to LLVM; memory lent until a later call; layouts as codecs; **the same views inside the compiler** |
| [rho-research.md](docs/rho-research.md): a representation is (H, d), chosen once by the least fixed point of its uses | ADR 0083, 0210 | the passes that choose it, each followed by the whole decision. Its §12 judged their merging needless, by the corpus: that has proved wrong |
| [carried-research.md](docs/carried-research.md): a value's fact, representation and owner are its type; a fact has a support and a place; a claim is counted | ADR 0239 | its step 7, now ADR 0294's step 7 |
| [ownership-research.md](docs/ownership-research.md): each operation says what it does with what it is given, once, and who owns, what is copied and what dies follow for every kind of object | ADR 0239, its step 7; ADR 0305 | its steps are built; their times on a quiet machine |
| [rewrite-research.md](docs/rewrite-research.md) §2–3: the compiler's faults by their algebra, and its design | ADR 0203 to 0207 | §3.6 and §3.7, one decision and one choice of representation |
| [bases-research.md](docs/bases-research.md): a number has no base; grids, formats, ℚ their union | ADR 0188, 0291 | a `float` past F64 |
| [modular-research.md](docs/modular-research.md): a definition decided once under its triple, a caller by the triple, the body opened where that is not enough | hamza, 2026-12-22 | §4's items 2 to 5 |
| [kept-research.md](docs/kept-research.md): a function the host keeps is run later on the program's thread, or elsewhere; a cell lent to steps is a process, a lock where it only answers | ADR 0267, built on Go | windows: a function run on another thread |
| [concurrency-research.md](docs/concurrency-research.md): a process is a Mealy machine, a crash an effect, a supervisor its handler | ADR 0081 | processes between threads |
| [messages-research.md](docs/messages-research.md): its meaning and surface, Erlang's model with messages first, nothing of the machine said: `start`, `send`, `receive M` in the header, `watch`; a death loses what it held | ADR 0270, 0272, 0273 | its §10 |
| [methods-research.md](docs/methods-research.md): the host calls methods on the program's value, a record of functions over one cell, each held to its header read from the other side | hamza, 2026-12-24 | all of it |
| [flexibility-research.md](docs/flexibility-research.md): Hanson and Sussman's flexibility moved to the static level: combinators with closure, codecs as pairs with a law, implementations chosen by proof, the compiler's facts as propagators with support | hamza, 2026-12-18, for guidance | §10: the propagator network, the library's rules, the leads |
| [middle-research.md](docs/middle-research.md): a thing that changes has a name for each state, and order, copies, ends and the reach of a fact follow; its §7 and §8 above the rest | ADR 0294 | its steps 5 to 8, the old rules first |

**Before changing one thing**, read what its soundness rests on: the logic, [logic-research.md](docs/logic-research.md) §3–4 and [sorted-research.md](docs/sorted-research.md); what a set means,
[sets-are-claims-research.md](docs/sets-are-claims-research.md); the surface, [fit-research.md](docs/fit-research.md) and [words-audit.md](docs/words-audit.md) §6; modules and targets, [theories.md](docs/theories.md);
callbacks, [callbacks-tier1-research.md](docs/callbacks-tier1-research.md) §3, [callbacks-buffer-research.md](docs/callbacks-buffer-research.md) and [callback-lent-research.md](docs/callback-lent-research.md); storage,
[containment-research.md](docs/containment-research.md) and [window-research.md](docs/window-research.md) §10; compile time, [compiletime-research.md](docs/compiletime-research.md) and
[factor-research.md](docs/factor-research.md).

## Where it stands

**Read first**: the primary documents, [README.md](README.md), [design-direction.md](docs/design-direction.md) (the founding argument), [spec/state.md](docs/spec/state.md), and the current assessment.
Measurements in [gauntlet/results/](gauntlet/results/) are the authority: every design claim not measured has been wrong about half the time.

**The language** is J on four targets: Go, the browser, windows (x86_64, its v3 level, and i686) and the plain JVM, which is kept until Android's first program runs. **The compiler** is the evaluator (`eval/`)
and the IR (`ir/`), rewritten in December 2026; nothing of the old one is left. The logic proves what a program claims, by its own procedures: the sieve of Eratosthenes, radix sort, binary search and a merge sort are
proven programs of the corpus (`examples/logic/`).

**The current assessment is [assessment-2027-01-02.md](docs/assessment-2027-01-02.md).** How the compiler and the check work is written in [docs/architecture/](docs/architecture/).

### The plan in force, set 2026-12-28: the check asks less, the middle carried on, and the library on top of it

**A thing that changes gets a new name at each change** ([ADR 0294](docs/decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md), [middle-research](docs/middle-research.md)): the [states](docs/spec/states.md) are named and read in every compile, a second judge runs each function against hosts that promise no more than their declarations say (`ir/hostrun.go`, `ORO_RUN`), and the first of the old rules are gone. By dependence:

1. **Android** by class files ([ADR 0330](docs/decisions/0330-android-gets-class-files-from-a-printer-in-the-language.md)): the prototype is built ([classfile](gauntlet/results/classfile-2027-01-01.md)); then ART, then an application, which asks for the objects whose methods the system calls. Of the redesign, who has a thing after a call is one row, `Prim.Left` ([fate](gauntlet/results/fate-2027-01-01.md)); what a header says of a value is one row too ([valuerow](gauntlet/results/valuerow-2027-01-02.md)), and a false `assert` is refused where written (ADR 0337). Left of the check: [check.md §8](docs/architecture/check.md).
2. **A definition is decided once** ([modular-research](docs/modular-research.md) §4, items 2 to 5): its header inferred and stored, a call closed, and opened where the header is not enough. Built of it: a long arithmetic question answered once a machine ([answers](gauntlet/results/answers-2026-12-26.md), [dearquestions](gauntlet/results/dearquestions-2026-12-28.md)), a claim run before its proof is sought, a false one refused with a run's values ([runfalse](gauntlet/results/runfalse-2026-12-29.md)), its invariants sought of the nearest loops first ([nearfirst](gauntlet/results/nearfirst-2026-12-27.md)), and, in an entry of 100 statements or more, each definition's body compiled once ([ADR 0325](docs/decisions/0325-one-way-of-sharing-a-body.md)), opened where it does not stand, two of one text one ([closed](gauntlet/results/closed-2026-12-27.md), [closedwin](gauntlet/results/closedwin-2026-12-27.md), [onebody](gauntlet/results/onebody-2026-12-28.md)). A loop's bounds are computed of its turn and guard, not guessed ([guardbounds](gauntlet/results/guardbounds-2026-12-30.md), [solve-research](docs/solve-research.md) §5). `-draft` runs or names what is not proven ([draft](gauntlet/results/draft-2026-12-30.md)). A loop's end is asked of the prover, once, where it is written ([ADR 0329](docs/decisions/0329-a-loops-end-is-a-claim.md)). Its verdicts are kept on disk ([verdicts](gauntlet/results/verdicts-2027-01-01.md)). A body lent a place answers what it leaves there ([ADR 0336](docs/decisions/0336-a-body-answers-what-it-leaves.md)). Left: the printed functions on disk.
3. **The library** ([ADR 0297](docs/decisions/0297-the-librarys-design.md)): the list by `cons`; each container one record; a value's text and JSON from its set ([0317](docs/decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md)); its names leave `next`, twenty-three gone ([0326](docs/decisions/0326-the-library-leaves-next.md)). A target is made outside, its printer a program ([ADR 0315](docs/decisions/0315-a-target-names-its-own-printer.md)); it is to be told which loops are folds ([0316](docs/decisions/0316-a-target-is-told-which-loops-are-folds.md)).
4. **Owed a quiet machine**: the gauntlet's run time, and whole programs with their bodies apart.
5. **Beside it**, in files of its own: one resolution of names; the hosts, by workers who touch no compiler; the book's findings as they come.

**Deliberately not next**: notations producing code (holes for the client's expressions, ADR 0251 item 5), a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar; MLIR as a host or as the compiler's infrastructure; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; deleting slow tests ([redundant](gauntlet/results/redundant-2026-12-20.md)); selection of tests by dependencies, a structural conversion memo, lazy congruence and `GOGC` (each measured, [checktrim](gauntlet/results/checktrim-2026-12-18.md)); the plain JVM; a union of two sorts; `float`; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two numerals (each measured); Karatsuba in place until a program reaches it; the unsigned word as a reading (measured, closed; demand-research §7); the two allocations of π's round (measured); the guards' equalities in the numbering and a shared procedure of equality (each measured); a memo of a library definition's proof across programs; a body opened for the proof alone (counted, [ends](gauntlet/results/ends-2027-01-01.md)); the propagator network, and a verdict kept by its support (counted, [edits](gauntlet/results/edits-2026-12-26.md)); the double word's refusal naming the program's operation; N's arithmetic in a claim as the logic's ℚ; a ∀'s instances by a pattern of a quotient.

**The order of everything open is the algebra's and the need's** (hamza, 2026-11-28): a linear extension of dependence, derived again as items end; a wrong answer, wherever found, ahead of it
([wrong-answers.md](docs/wrong-answers.md) records them, each with its cause); a program that an item needs is written for it.

**What is open**, each kept in one place:
- [not-built.md](docs/decisions/not-built.md): what a decision, a specification or a note left unbuilt, what blocks it, what is owed from finished steps, and what waits for a program;
- [gauntlet/notbuilt.txt](gauntlet/notbuilt.txt): those a program can show, each asked by the check;
- the book's findings, [docs/book/README.md](docs/book/README.md), read at each item's end.

**The standing goal** (hamza) is **the Go standard library, package by package, program first**: a program in the language that needs a package, its algebra, and exactly the declarations it calls, checked. When a package
hits a wall that needs language work, stop, research it, design it.

**The standing measure** (hamza, 2026-11-10): **the windows implementation is faster than the Go one**; while it is slower the gap is work owed. On integers of any size: π at 6,000 digits 0.88 times Go by hand, Catalan's numbers 0.84 to 0.91 ([tokenpath](gauntlet/results/tokenpath-2026-12-20.md)); what was postponed is in
[kernels-research.md](docs/kernels-research.md) §7.

### What is measured

- **The gauntlet** ([docs/gauntlet.md](docs/gauntlet.md)), the one fixed commitment: seven programs at parity with hand-written code of the same algorithm. Last full benchmark
  [gauntlet-2026-12-31](gauntlet/results/gauntlet-2026-12-31.md): geometric means Go 1.007, JavaScript 0.981, Java 1.004, windows 0.998. Windows runs all seven, G5
  since [f64text](gauntlet/results/f64text-2026-12-23.md). The files its harnesses call are listed in `gauntlet/regen.txt`, written by `bash gauntlet/regen.sh` and compared by the check.
- **Provability**, once a definition: **33,374 of 33,376** integer operations proven inside their target's word, the two left a host map's count; **11,285 of 11,478** loops proven to end, a representation's own loops counted at each place they serve. Pinned by the check; the loops left, by
  program, are in [percount](gauntlet/results/percount-2026-12-08.md) and the results since.
- **Host APIs**, declarable and usable: Go 88.2% / 61.0%, the JVM 81.6% / 61.0%, Win32 91.2% / 45.1%. Declared by hand and checked against the host: 9,307 of the 9,439 names of 171 Go packages
  (`go run gauntlet/stdlib/coverage.go`, the golib results), of Win32's 292, and 8,399 drafted from the SDK's headers.
- **What searches for faults**, in each check: random programs against their meaning (`cmd/gen/random_test.go`), random guards, bit terms and loops over integers of any size (`cmd/build`), random programs of host calls, none to reach the verifier (`cmd/gen/reach_test.go`, `ORO_REACH`), and random claims that are false,
  which must be refused (`cmd/gen/randomclaim_test.go`; `ORO_CLAIMS=20000` for a long run); proven claims changed, and what is still accepted run (`ir/changed_test.go`, `ORO_CHANGED`); and programs run, each value and each proof's premise asked of the run (`ir/factrun_test.go`, `ORO_FACTS=1000`).
- **The balance**, named in every assessment: `python gauntlet/balance.py [--nodes] [REV…]`, 7.4 : 1 in the latest. The largest program is `examples/lines/weblog.oro`, 308 lines. **Write programs, and let them demand the analysis.**

## The compiler

`go run ./cmd/check` passes every step (the compiler step's packages core, emit, ir, cmd, eval and presburger, every tested
package checked by `TestEveryTestedPackageIsChecked`): vet, endings, compiler, emission, gauntlet, ir, assemble,
differential, book, tooling, acceptance, compile time noted and not judged (`-timing` judges it, on a quiet machine);
emission first and alone under `-timing`, `-accept` or a budget under 8 GB, beside the rest otherwise. **It is a memoized function**
([check-research.md](docs/check-research.md), `cmd/check/keys.go`): each step's verdict is keyed on
the part of the tree it reads (prose, a Markdown file outside `docs/book/` and `docs/spec/` or a license, read by
none; each chapter by the book step alone; the base by the rest, a program by its tokens and directives where only the
compiler reads it, [checkkeys](gauntlet/results/checkkeys-2026-12-17.md)), and a step that passed under its key
is reused, so an unchanged tree checks in about 17 s, a prose commit likewise and a chapter's edit in
that chapter's time; Go's test cache answers the traced packages (`ir/...`, `cmd/gen`) and
the property tests draw a quarter of their cases from the code they read (`planted.Seed`), the same code the same cases; a target's instances (K(ℕ\*)'s, the
realizations', the storage terms') are stored on disk once a machine ([instcache](gauntlet/results/instcache-2026-12-09.md),
`%LocalAppData%\oroboros\instances`, `ORO_NOCACHE=1` off), and memoized by the target's value within a process ([natmemo](gauntlet/results/natmemo-2026-11-28.md): the planted
faults registered by `go run ./cmd/plants`, part of the key). A memo over a target keys on its
version (`emit/version.go`, every write by `SetPrim`), and what a compile records of a load is on the
target (`Target.Cache`, [targetleak](gauntlet/results/targetleak-2026-11-28.md)). The check has a memory budget and
prints it. **From scratch** (`-full`, and
any run when the last one from scratch is a day old) it reuses nothing, 26 minutes by day (2026-12-19), its steps
finishing together, so the machine's total work is the bound (the compiler step a schedule,
`cmd/check/groups.go`, a test that sets nothing of its process beside five others in one ([sideby](gauntlet/results/sideby-2026-12-23.md)): **a compile writes nothing of its process**, and a test says `t.Parallel()`, or `planted.Beside(t)` where it plants a fault, only as `planted.Setters` allows; each differential case timed, [checktime-2026-11-27](gauntlet/results/checktime-2026-11-27.md));
an `-accept` of a base whose last run passed reuses its verdicts, about 3½ minutes, and `-short -accept` or `-full -accept` none; plus four compiles
on a P-core for each suspect the compile-time gate pairs ([pinned](gauntlet/results/pinned-2026-11-23.md)). A test past five minutes and three
times its recorded weight is a review, kept with `-accept "why" -retest` (hamza, 2026-12-15). **The rule of the checks** (hamza, 2026-12-23: "not to introduce mistakes in the repo … the least amount of time and guarantee the result"; [resume](gauntlet/results/resume-2026-12-23.md)): **a commit enters main when every test it reaches has passed on it, and no test is run twice on the same.** So: while working, the tests a step affects, by name, and `check -only emission,ir` where the compiler or a program changed; steps batched on the branch; one `-short` before the merge, `-short -accept "why"` where emission changed, which leaves to the night the tests the change does not reach (hamza, 2026-12-29); **where it fails, mend and run the same command again: it continues**, running what did not pass and what reads the edit (a test is keyed on its own code and the target files it reaches, where a run was seen to read no other, [testreads](gauntlet/results/testreads-2026-12-25.md)). No plain check before or after it, no package's whole suite by hand, `-witnesses` only when the prover's rules change; where a `-night` has passed on that commit, `-accept "why"` alone. Nobody waits for one: it runs in its own worktree, and says a failure when it happens. It plants the faults the branch affects; `-night`, at night, every one, each random search whole where a merge draws a quarter (hamza, 2026-12-19, [slots](gauntlet/results/slots-2026-12-19.md), [nightly](gauntlet/results/nightly-2026-12-19.md)). **A plain check is the light tier** (ADR 0248): a
test of 2 s or more, 91% of the compiler step's time, runs from scratch, and in a plain run only where its file is edited; the
emission step runs beside the others there, alone only under `-timing` or `-accept`.

**The pipeline.** J's reader (`core/jlex.go`, `jparse.go`, `jreadtarget.go`) builds abstract Oroboros's
trees, and D (`core/desugar.go`) makes the core term; `LoadResolved` resolves modules and expands `case`,
`try` and `expect`. **The evaluator** (`eval/`, [spec/eval.md](docs/spec/eval.md), ADR 0203) stages each
entry point: ⟦·⟧ out of the trees into values and code, places static values (ADR 0205), claims statements,
and writes **the IR** (ADR 0032, [spec/ir.md](docs/spec/ir.md)), structured SSA with π-parameters, which
every analysis and every backend reads.

**On the IR**: `ir.Decide` proves each operation inside its set (intervals over ℤ̄, thresholds, trip
bounds, the relational difference) and refuses the program or, under `-checked`, traps; size-change
termination (`ir/sct.go`); the representations, the unsigned word (`ir/words.go`, ADR 0033), the rung
above the word as a least fixed point of supply and demand (`ir/big.go`, ADR 0034, 0079), fusion under
`mod 2ⁿ` (`ir/fuse.go`, ADR 0082), a table released at its death on the LLVM layer (`ir/release.go`,
ADR 0096, W11 its check), widening with each loop's own thresholds (Blanchet et al. 2003:
its constants, the ends of what it reads from outside, its guards' images; `ir/interval.go`,
llvm-render-2026-11-07), the unsigned word as a pair of digits on a narrower word (`ir/pairs.go`,
ADR 0083), fixed limbs as
instances of a theory checked once (`ir/limbs.go`, ADR 0035; signed, Z(V_n), ADR 0098; of any length,
K(ℕ\*), ADR 0099), N's decimals as scaled words
(`ir/numbers.go`) and its doubles, each rounding onto F64 the call of a target declaration whose
`ensure` states it and its obligations decided on a real interval domain (`ir/doubles.go`, ADR 0086);
postconditions and a definition's claim
(`ir.CheckClaim`, ADR 0072). Each rule is checked against a concrete interpreter over ℤ
(`ir/run.go`) and has a planted fault.

**The IR's text is the printers' whole input** (ADR 0038): `gen -ir` writes IR_P, and `cmd/check`
reprints every program from that text alone, byte for byte. Four printers, `ir/golang`, `ir/js`,
`ir/java` and `ir/llvm` (LLVM IR, ADR 0080, [llvm.md](docs/spec/llvm.md): a join a slot that mem2reg
makes a φ, and a flag only where the IR proved it), sharing `ir/plan`.

## The language today

**The surface is J** ([spec/j.md](docs/spec/j.md), ADR 0068; its status says what is built), and every
`.oro` file is J. [spec/state.md](docs/spec/state.md) is the language read off the code, checkable by
grep; [inventory.md](docs/spec/inventory.md) is every word the compiler knows, pinned by a test. A
parenthesized s-expression is a core term, which only the tests and the IR's text write. The other
specs' examples are in the notation J replaced, and each moves to J when it is next touched (hamza's
option (b), jswitch5b-2026-10-16).

### Core

- **Seven core term kinds**: name, integer, numeral (an exact rational in lowest terms, `core/num.go`, ADR 0086, 0188), string, boolean, `fn`, application,
  D's image of the trees and what the evaluator reads today (the trees themselves, plan item 2). A term's binders are named
  apart along the scope chain (ADR 0036), so a context keyed by name is sound.
- **A declaration is a header and one body** (ADR 0051, 0062, 0064): `fn f(x ∈ S) (R) where φ ensure ψ
  { e }`, D's `def` and `sig`; one that calls itself is the logic's, never run, and one that answers `()` with an `ensure`, over steps alone, a proof (ADR 0268). A constant is a value, `cap = 65536`. **A notation** `m.k { text }` or `m.k #{ text }#` is `m.k(text)` computed while compiling, k a `pub notation` of m, and bare where the file asks, `use m (k)` (ADR 0251, 0258). **A comment is `//`, a gap, never a
  token** (ADR 0024, 0067); a tool that rewrites source keeps every gap or refuses the edit.
- **A block binds sequentially**, `{ x = e; (a, b) = p; body }`, and a statement is a binding whose name
  is discarded (ADR 0054). `if c { a } else { b }`, `&&`, `||`, `!`, `!=` and `case { φ -> a; else -> b }`
  are D's (ADR 0017); a guard chain costs nothing ([cond-2026-09-19](gauntlet/results/cond-2026-09-19.md)).
- **Effects are evaluated in program order** (ADR 0010, [effects.md](docs/spec/effects.md), [eval.md](docs/spec/eval.md)):
  a purity bit per primitive, impure by default; the evaluator emits each impure call once, where it is written, and binds a
  value where the residual needs it, so **work stays where it was written** (ADR 0071).
- **Iteration is `loop x = z { φ -> again(…); else -> r }`** (ADR 0015); a loop whose state stays static is run by staging, its run its proof (ADR 0217). `again` is a jump in a tail: an
  arm's body, a block's end, a host call's continuation (ADR 0027), a `try` or `expect` success arm
  (ADR 0041), each arm of a `case` or an `if` in a tail (ADR 0076, 0202), the body of a tuple pattern over a loop in a
  tail (ADR 0139); never inside an expression. In the reader the rule is a sort. Every walker of a clause chain
  walks all four forms, a host call's continuation and a pattern over a loop being one (`continuation`),
  or it is unsound. **No recursion**
  (ADR 0014); a balanced recursion is a loop over levels.
- **Relevance** (ADR 0043): a value of a `relevant` variant is used on every path, `ignore(e)` the
  discard. **Failures are values of a marked sum** (ADR 0040): `lib/result`, `try`, `expect`, the host's
  encoding a niche of its error type.
- **A λ carries a definition's header** (ADR 0051, 0158): a claimed `fn(x ∈ S) (R) { e }` is lifted
  to a definition `f#λN` over its free variables, its claim a definition's. **A definition's
  parameter may be a function**, its set an arrow `fn(u ∈ S) (R) pure` (ADR 0178): the codomain a
  `where` sentence, a pure one a symbol of the logic, its argument owing purity.
- **Closures** may not survive staging. A λ at a host's callback parameter is second-class (ADR
  0143): an `fn` statement whose one use is the call (W16), decided under its claim, pure unless the
  host is `ordered`, a written cell threaded by a reference, the buffers it writes lent to the call (ADR
  0171, 0260); a host's arrow `f ∈ fn(x ∈ elems(a)) (…) calls 0..len(a)` gives the λ's parameters a's set
  and bounds its activations by len(a) (ADR 0172, its spelling ADR 0175's); a λ's latent effect is its call's; built on
  every target. A λ at a callback's field is the window procedure's (ADR 0133).
- **Modules**: a file is a theory named by its path (ADR 0064), a block in a library file its child P/X (ADR 0166); `use p as a`; **`pub` marks the
  interface, private the default, `export` an entry point** (ADR 0078); **no module defines a name of
  Σ_L**, the language's signature (`core.LanguageSignature`, defects-2026-10-26), **and no binder
  binds one** (ADR 0159: an operation symbol is no variable, bv(t) ∩ Σ_L = ∅); **a bare name two scopes of a target give, as two symbols, is refused where it is written** (ADR 0218), a program's module keeping nearest-wins.

### Data

- **Equality is the diagonal** (ADR 0186): `==` at every first-order sort by its construction, the
  host's where its representation is injective, the language's term where not; a function's refused.
- **Every data form is a function whose domain differs** ([data.md](docs/spec/data.md)). `Array(V)` on
  `[0, len)`, indexing `t[i]` application ([tables.md](docs/spec/tables.md)); a graph `array { 2, 3 }`
  and a rule `array { e : k ∈ 0..n-1 }`; `Map(Int, V)` with a declared capacity, a read an `Option`, its values a table's element class, of any size (on windows a map of indices into a table of numerals)
  ([maps.md](docs/spec/maps.md)); a map value or a table into a `var` its copy, made at the first store (ADR 0216).
- **State is a binder of a block** (ADR 0047, 0052, 0058): `var b := array {…}` a buffer, `var m :=
  map(cap)` a map buffer, anything else a cell, written in program order (`b[i] := v`, `x := v`) with
  R0–R4 decided on each scope; S gives the core's threaded `build`; a cell becomes loop variables. A host
  writes a cell through a reference to a fresh copy (ADR 0048). A buffer parameter is `b ∈ Array(V)
  inout`, borrowed by reference; a host header is the caller's view of a borrow (ADR 0070); a pure host
  call observes a live buffer (ADR 0069), a segment `b[lo:hi]` its function restricted (ADR 0074).
- **A scope's value may be a product** of frozen buffers and values (ADR 0031), taken apart at a join
  point; an `again` after it is a back edge of the enclosing loop (ADR 0139). Tuples `(a, b)` and the unit `()`; a table of tuples is
  flattened by currying ([products.md](docs/spec/products.md)).
- **Variants**: `set S = 'a ∪ 'c(T)`, closed, finite, non-recursive, with type arguments; at a boundary its
  tag and one slot per payload type (ADR 0042, 0059); a definition's parameter may be one, an entry
  point's not (ADR 0165).
- **Strings** are the free monoid over Unicode scalars, `++` and `string_of`; a host's string is the
  host's (`go.bytestring`), entered by one total decode, `go.text` (ADR 0030,
  [strings.md](docs/spec/strings.md)). **A C string is the kernel of ν** (ADR 0091, strings.md §9):
  `nulfree(s)` in Σ_L, a C-string parameter `where nulfree(s)`, decided by ν's homomorphism on the
  argument's term, and by a guard. **ι : (B₇)* ↪ Σ\*** (ADR 0095, strings.md §10): `ascii(b, lo, n)`,
  a table of scalars below 128 as text, total, one copy on every target, an observer of a live
  buffer by its meaning; what render ends in. **Not built**: symbols.
- **Records** (ADR 0128, data.md §4): `record { l ∈ S }` a set, `record { l : e }` a value, `r.l`,
  `r with { l.m : e }` an override along prefix-free paths, `p.l := e` in a cell, `zero(T)`. The
  evaluator holds one as its leaves in canonical label order (eval.md §1), a projection and an override the lens's get and
  put; at a C boundary its layout (ADR 0128).

### Integers

- **An `Int` is an integer** (ADR 0026), and a range `lo..hi` is a set; an end may be omitted, `lo..` and
  `..hi` (ADR 0077), and **`Nat`** is ↑0. Each target declares its word as data, `repr LO..HI word`:
  int64 on Go, the JVM and windows, ±(2⁵³−1) on JavaScript; Go realizes 0..2^64-1 as `uint64`, and windows as `i64` read unsigned.
  Legality is per (program, target), portability computed (`oro check -target=all`).
- **Bounded by default** (ADR 0019): an operation not proven inside the word is refused, cleared by
  narrowing a range, a claim above the word, or `-checked`.
- **A declared set is a claim, and the facts choose the representation** (ADR 0079,
  [integers.md §1a](docs/spec/integers.md)): ρ of a value is its proven fact's, the word, the unsigned
  word, or the rung above; a claim above the word is the consent to that rung, and the representation
  itself only at an entry point's parameter or result. Above the word a target chooses `repr big host`
  or `repr big limbs`, and the program's one set is enforced on both, by sign and bit length (ADR 0029);
  a signed set on limbs is Z(V_n), a sign entry over the magnitude, the group completion (ADR 0098); an
  unbounded set on a target with no bignum is K(ℕ\*), numerals of any length (ADR 0099, `emit/natnum.oro`).
- **Staging never changes an answer** (ADR 0009): integers fold exactly at every size, a literal
  being an element of ℤ (ADR 0156), a value past `int64` its numeral; never dividing by zero; floats
  fold through explicit `float64`.

### Types, claims and facts

- **Sorts are the evaluator's**, as it stages: Δ of two sorts refused (ADR 0186), a table's entries and a join's arms of
  one sort, a handle's kind (ADR 0146); every flow of the IR checked by the verifier (W5, `Target.Agrees`,
  [types.md](docs/spec/types.md)'s relation); the integer sort is ℤ, its realization the IR's (ADR 0033).
- **A header's sets are claims**: a parameter's set and `where` are obligations at every call a
  definition is inlined into, assumed at an export's boundary (ADR 0028); **a declared result is a claim
  decided at its definition**, exported or not (ADR 0072), by each end inside the word on ℤ's facts,
  whatever its representation (ADR 0087); every name used as a set must denote one
  (ADR 0073); a host `where`'s constant bounds are its parameter's range (ADR 0075). **A set has no
  representation**: a set operator in a computation or a claim's formula is refused saying what it is.
- **An obligation is a statement**, `require φ at L` (eval.md §5, ADR 0203, 0204), discharged on the IR or the program is
  refused: by the IR's intervals (`ir.Decide`), then the claims' prover (`ir/prove.go`: the Omega test and the simplex over
  ℤ, `presburger/`; a pure arrow and a quotient symbols of congruence; a table's ∀ instantiated over its index set).
- **Facts are derived on the IR, never declared**: Houdini's invariants (`ir/invariant.go`), a table's rows' affine hull
  (`ir/tablerows.go`), a loop whose state stays static run by staging (ADR 0217). A clamp in a program is a missing proof.

### Declarations and targets

- **Declarations are theories** (ADR 0021, [theories.md](docs/spec/theories.md)): a module a theory, a
  target a model, `use`, `pub`, `export` and `provides` morphisms. **A target is a chain of layers**,
  glue within, override between ([target-system.md](docs/spec/target-system.md)).
- **A host module's path is the host's** (`go/encoding/hex`, ADR 0025), and the file is the path; a
  companion is a child module; a bare type name resolves lexically.
- **∅ is a set, and a function into it never returns** (ADR 0090): 0 is initial, so k ∘ h = h for
  every declaration whose result is ∅, as for `abandon`; a host operation into a product is taken
  apart by its projections (LLVM's aggregate, `extractvalue`).
- **A target states its realization of each language name** (ADR 0088), `realize OP = A, B checked C`:
  an interpretation ι : Σ_L → T(Σ_H), the first a host operation or **a term over host operations**,
  a definition the target makes, substituted after the decision (ADR 0089, `ir/realize.go`); each later
  one a host operation chosen per instance where the facts prove its domain. A host operation is
  declared as it is, its domain its `where`. A later one is chosen where the operands' facts lie in its
  parameters' sets and the result's in its result's (ADR 0225). Built on every target but the plain JVM, whose are
  found by spelling until it is archived. Stated too are a residue's operation, `wrap W`, the shift and mask of a quotient by 2^k,
  `repr shift N by SHR, AND`, and each sort's equality (ADR 0226).
- **Host declarations are written by hand**, by someone who read the host's source, and checked against
  it by the generator, which never claims what it cannot justify (ADR 0022, 0023;
  `gauntlet/stdlib/tooling_test.go`). `fn f(x ∈ S) (R) pure { host expr "F(${x})" import "p" }`; a
  variadic is one declaration over a table (ADR 0046); a host's empty interface is a type (ADR 0045).

## Constraints that override normal instincts

- **Anything promoted to the language works on every target, and the compiler finds the
  implementation.** A target may neither decline nor declare a language construct; the capability graph
  is for target-native names, where "this target cannot do it" is a true answer.
- **Never lower further than the target requires**: no hand-rolled hash table into Go, which has `map`.
- **Never assert which host construct is fastest: measure it** (ADR 0008). Treat host compilers as black
  boxes; `go build -gcflags="-m -m"` and `-gcflags="-d=ssa/check_bce/debug=1"` have each been decisive.
- **LLVM IR is a host like any other, and its target offers every primitive it has** (hamza,
  2026-10-27; ADR 0080 item 7): Σ_LLVM declared by hand, each operation's undefined behaviour its
  `where`. **A primitive the language cannot state is a wall, brought to hamza** before anything is
  built for it, and each wall is a step: a research document first, hamza's decision after.
- **Never make the core a superset of one host.** JavaScript has no integers or structs; the JVM no
  unsigned types, `goto` or tail calls; Go restricts `goto`.
- **Never introduce boxing or hidden allocation into the core**: that killed the predecessor
  ([design-direction.md §2](docs/design-direction.md)).
- **Never add unstructured control flow.**
- **Performance claims are measured against hand-written code**, never on less than the ~15% noise floor
  of the hybrid P/E-core laptop; carry the form expected to lose as well as the one expected to win.
- **Primitives are declared in `targets/*.oro`, not in Go.** Only structural constructs live in code.
- **Prefer deriving a fact over clamping around it or declaring it.**
- **The core is deliberately unspecified** ([core-candidates.md](docs/core-candidates.md)); the
  predecessor stalled on a fixed language. Beware the minimality trap: the core is minimal subject to
  lowering natively to every target at zero cost. Candidates are killed by measurement, not argument,
  and the derivations are in [docs/derivations/](docs/derivations/).

## Lessons that recur

Each has bitten more than once; the instances are in the results named.
- **A path nothing runs is a path nothing checks** (a `; skip:`, a backend no target used, an escape
  taken everywhere, a kind nothing has, a file regenerated by hand; bounds-2026-09-24, bufio-2026-10-01,
  docs-2026-10-25).
- **A harness that cannot fail proves nothing**: plant the fault first; refusal-shaped properties need an
  anti-vacuity guard; random search cannot test what over-approximation makes sound. A fault no shipping code
  reads cannot be witnessed, and a helper can fail for its own reasons (readers-2026-12-10: 17 switches read by
  nothing since the reducer's deletion, a JavaScript build named `.exe` that `node --check` refused, every one, and a fault
  named without its package that `ORO_PLANTS` skipped, so "passes with it on" was measured with none on; owedsweep).
- **A relation relaxed for one check weakens every check that reads it** (W5 after ADR 0033). Audit
  every consumer.
- **"Not refused" is not "proven"**, and a check that runs only where a caller remembers to ask is no
  property of the program (noprop-2026-09-25, hazard-2026-10-02). State a precondition on the consumer.
- **An empty case read as "everything"**: an interface with no names showed every name (ADR 0078); a
  `where` over an unbound name was assumed at an entry point (defects-2026-10-26).
- **A comment stating what code does is not a review of whether it should**; a rule's comment can state
  a premise that is no longer true (`WiderThanWord`, claimset-2026-10-26; "an assume sits at the function's entry", holds-2026-12-14). Only a planted fault shows
  whether a rule's conclusions are true.
- **A context keyed by name is captured by the name alone**, and `Body()` and `openFresh` rebuild terms:
  a map keyed by a term pointer answers about a copy (bufio-2026-10-01, localtab-2026-10-14).
- **The emitter must be a function of its input**: run it twice; it is reprinted from the IR's text.
- **A survey's first number describes the measurer**, and a count is a measurement too
  (matchguard-2026-09-24). Read ten members of a figure before it becomes a plan item.
- **Benchmark-method errors have many species**: a closure in the reference, a fixed iteration count,
  shared processes, eliminated work, two things changed at once, a modified input, comparing against
  HEAD after a regression, timing among parallel jobs, a stopped run still running, one megamorphic call
  site, a baseline built from `git stash`, a process's age (about 3 s in, any code on this hybrid
  laptop runs about 3× slower, jsontok-2026-11-19), one process's gain measured alone (2.4× alone, none in
a check that fills the machine, qos-2026-11-23), an old binary on the new tree refusing early (105 against 161 ms, scope-2026-12-09), code placed by its neighbours (one harness links every object; the tokenizer 18% apart, byte-identical, record-2026-12-16). Time a baseline in a worktree, and compare forms
  measured in the same window. Make a suspicious result explain
  itself before recording it.
- **A refusal can hide a wrong answer**, and **a program finds what a construct suite cannot**.
- **A test can pin a stale text**: `TestScopeCheck` required "fold-range" (defects-2026-10-26). Read
  what a test asserts before trusting it to guard a change.

## Decisions already made

The index is [docs/decisions/README.md](docs/decisions/README.md), one line each: search it before proposing anything, then read the ADR and its "Why not" before relitigating one. A rejected alternative raised later joins
its "Why not"; a reversal is a new ADR.

## Build commands

Module path is `github.com/hamzamez/oroboros`, lowercase, as Go spells a module (2026-12-21). The check builds `cmd/oro` with `-tags tree`, which carries no library, and gives it `-root=.`.

```bash
go run ./cmd/check                 # every check (gauntlet/check/README.md)
go run ./cmd/check -skip tooling   # everything but the host surveys
go run ./cmd/check -accept "why"   # keep this run's emission as the baseline, and log why
go test -timeout 40m ./core/ ./emit/ ./ir/...   # the compiler (ir passes go test's default 10 minutes)
go install ./cmd/oro                # the one command, its library in it (ADR 0259); `go run ./cmd/oro …` is the same
oro run examples/hello.oro          # or build, for a binary; -target=T, -o=OUT, flags anywhere
oro stage examples/native/dot.oro                            # its normal form; -core for core terms
oro gen -ir=dot.ir -name=native -o=dot.go examples/native/dot.oro   # emit, and write the IR
oro check -v examples/table/sieve.oro                        # what the decision proves, and what not
oro check -target=all examples/io/wc.oro                     # which targets accept a program, and why
bash gauntlet/regen.sh                                          # regenerate the gauntlet's 34 files and the runtime
cd gauntlet/go && go test -bench='TreeGen|TreeFlat$' -benchtime=20000x -count=5   # generated vs hand-written
```

- `gauntlet/go`, `gauntlet/js`, `gauntlet/java` and `experiments/legibility` are separate modules: `cd`
  into them first. `gauntlet/fmt/*.go` are `//go:build ignore` scripts run with `go run`.
- LLVM 23.1.4, the official release, is installed at `%LOCALAPPDATA%\Programs\LLVM` (2026-10-27);
  it supplies `clang`, `lld-link` and `llvm-dlltool`, and a windows build reads nothing else: the
  import libraries are made from the program's own declarations (ADR 0167, 0169). The Windows SDK
  and MSVC 2022 Community are for the work, not a program's build: the layout checks, the
  declarations' prototypes, the surveys, and the gauntlet's C references (`gauntlet/windows/*.bat`).
- On Windows, Git Bash's `/tmp` is not visible to native tools: use the session scratchpad. A heredoc
  eats backslashes: write a script containing `\n` with the Write tool, not through bash.
- **An Oroboros block in Markdown is fenced ` ```oro `** (hamza, 2026-12-09), highlighted by the VS Code extension
  (`hamzamez.oroboros` on the marketplace); a core term's s-expression stays ` ```lisp `, Go's ` ```go `.
- **Line endings are LF** (`.gitattributes`); the four Windows scripts are CRLF and the emission baseline
  is `-text`, so `gofmt -l` means what it says.

## What exists

| | |
|---|---|
| `core/` | J's reader (`jlex`, `jparse`, `jreadtarget`), σ_J (`jspell`), J in messages (`jshow`), the raw reader of core terms and the IR's text (`raw`, `read`); the trees (`abs`, `decl`) and D (`desugar`); terms and module loading (`reduce`, the reducer itself deleted), variants (`sum`), hygiene, usage 𝒰 (`usage`), Σ_L |
| `eval/` | the evaluator, the compiler: staging (`eval`, `call`, `syn`), places, claims and the logic (`claim`, `logic`), joins, entry points (`entry`, `compile`), the theories' and realizations' staging (`theory`) |
| `ir/` | typing, the verifier (W1–W10), the printer and reader; the decision (`decide`, `interval`, `trip`, `sct`), the claims' prover (`prove`, `invariant`, `rank`; `ir/known` what it takes as known, and where), the representations (`words`, `big`, `limbs`, `shift`, `numbers`: N's scaled word, `doubles`: F64's realizations, `rho`), outlining (`outline`); `ir/plan` and the four printers `ir/golang`, `ir/js`, `ir/java`, `ir/llvm` |
| `presburger/` | the Omega test (Pugh 1991) and the simplex, complete over ℤ, the claims' prover's procedures |
| `emit/` | the target loader (`target`, `companion`, `alias`, `constend`), its declarations' checks, the layouts (`layout`), the limb library and the theories as sources (`bigrep`, `biglimb`, `natentry`, `doublefunc`, `bignum.oro`), the inventory's tests; the old type checker and refinement layer deleted at step 5's 4b (reducerdel-2026-12-06) |
| `targets/` | target declarations, data and not Go: `go/`, `js/`, `browser/` (glues `js`, ADR 0193; `node/` archived, ADR 0223), `java/` (to be archived for Android's), `llvm/` (the LLVM layer, T_LLVM[Σ_OS]: `instructions` Σ_LLVM, `lang` ι's terms, `os` Σ_OS's headers, `str`), `win32/` (the windows family's base, ADR 0122: glues `llvm`; `os` the view over kernel32; Win32 by header, ADR 0126: `minwindef`, `winnt`, `windef`, `basetsd` the type names, `fileapi`, `heapapi`, `winuser`, `wingdi` … the functions), `windows/` (the x86_64 member: glues `win32`; its triple, LLP64's four names in `model.oro`, its address space, `x64.oro` the ISA's operations), `windows32/` (the i686 member: ILP32's four, `x86.oro`'s `divl`, `runtime "rt/i686.ll"`), `windows-v3/` (the x86_64 member at x86-64-v3, `cpu`, ADR 0142); `blas` and the `tutorial*` targets parameterize the normal form for the book |
| `lib/` | library modules: `os`, `io` (portable names over each host), `result`, `int` (ℤ's functions by their path, ADR 0235), `num` (`num.oro`: a number's decimal numeral; `num/` 128 bits and the older vectors), `hamming` (a number's digits: weight, distance and its laws), `supervise` (who starts a dead process again), `time` (two clocks, and a message for later), `select` (Go's, over its channels), `base64` (the codec, its law in `examples/codec/`), `double` (a double's text, ADR 0274), `win` (`print`, in the language's operators), the library's modules that have left `next` (ADR 0326: `algebra`, `fold`, `heap`, `sequence`, `format`, `text`, `files`, …), `next/` (those with one program yet), `rt` (`i686.oro`: windows32's runtime, ADR 0123) |
| `cmd/` | `oro`, the language's one command (run, build, gen, check, stage, env), `build` and `gen` its packages; `check`, `plants`, `pubmark`, the repository's own |
| `library/` | `lib/` and `targets/` as the compiler carries them (`embed.go`), written once to the user's cache |
| `examples/` | the programs: `io/` (`wc`, `count`, `jsonfmt`, `roundtrip`, `freq`), `os/` (`du`, `ls`, `wc`), `lines/` (`lines`, `ages`, `shape`), `json/`, `big/`, `hash/` (FNV-1a, CRC-32, two generators modulo 2^128), `num/` (`ledger`, decimals), `int/` (meant to be refused), `kara/`, `tally/`, `u128/`, `report/`, `containers/`, `access/`, `graph/`, `files/` and `types/` (the library's), `native/` (the gauntlet's sources) |
| `gauntlet/` | hand-written references, `results/`, `check/` (the baseline), `differential/` (cases on four targets, proving their arithmetic unless `; checked:` says why), `conformance/`, `regen.txt`, `balance.py`, `surface/` (the surface's measurements) |
| `gauntlet/stdlib/` | the four host surveys (writing J through `jdecl`), `coverage.go`, `callbacks.go`, 24 acceptance programs, `tooling_test.go`, which checks every hand declaration against its host, and `win32hand_test.go`, Win32's against its prototypes |
