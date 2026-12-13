# CLAUDE.md

Guidance for Claude Code working in this repository. **It states where the project is, not how it got
there.** Each result has its document in [gauntlet/results/](gauntlet/results/), each round an
assessment in [docs/](docs/), each decision an ADR in [docs/decisions/](docs/decisions/); follow the
links for history. Update this file where the state changes, and never append a narrative. The long
versions are in git: `73004de` (a 60,000-word changelog), `b22d553` (17,300 words, 2026-10-26) and
`f0b5a62` (14,200 words, before the 2026-11-16 rewrite).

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
  its examples written, run and checked by `docs/book/check.go`, and its "what is not here" made true
  again; where no chapter teaches it, write one or split one and renumber. Brick by brick: a chapter
  uses only what the chapters before it introduced, shows a refusal before the working form, and
  leans on examples and edge cases. Each defect writing it finds joins the findings index in
  `docs/book/README.md`.

## Primary documents

Read these before planning anything that touches types, claims or the surface. They stay here until
everything in them is built (hamza, 2026-10-10).

| document | decided by | built |
|---|---|---|
| [settypes-research.md](docs/settypes-research.md): types are sets, a Boolean algebra of static values; the decidability map (Presburger, regular strings, the array property fragment, BAPA, congruence closure), above it assertions and lemmas; own procedures, no SMT | ADR 0049 | the Omega test, `presburger/` ([presburger-2026-10-11](gauntlet/results/presburger-2026-10-11.md): refusals lack facts, not proof strength); types as static values, step 1 (ADR 0063); next: the algebra of sorts, when a program states a set it cannot write |
| [spec/abstract.md](docs/spec/abstract.md): the language as the initial algebra of a binding signature, its meanings homomorphisms (erasure ε, desugaring D, obligations 𝒪, usage 𝒰) | ADR 0050 | the trees and D (`core/abs.go`, `decl.go`, `desugar.go`); usage on trees; ε and 𝒪 wait for claims that carry sets |
| [fit-research.md](docs/fit-research.md): a syntax fits when its abstract syntax is the semantics' initial algebra; misfits are countable | ADR 0050, 0068 | J is the surface |
| [notation-research.md](docs/notation-research.md), [syntax-research.md](docs/syntax-research.md): the mathematical notation and six notations measured | ADR 0068 | J |
| [storeorder-research.md](docs/storeorder-research.md): program-order stores are the state-passing translation's image | ADR 0052, 0058 | built ([storeorder-2026-10-15](gauntlet/results/storeorder-2026-10-15.md)) |
| [arrow-research.md](docs/arrow-research.md): the arrow is a claim on a host's callback parameter | ADR 0053, 0133, 0143 | built at a host's callback parameter and field, on every target ([callbacks](gauntlet/results/callbacks-2026-11-20.md)); a function a host returns not |
| [concurrency-research.md](docs/concurrency-research.md): a process is a Mealy machine; a crash the exception effect, a link its propagation, a supervisor its handler; isolation a typing property, determinacy computed | ADR 0081 (the direction, C2 with C3 and C4 as fragments) | not built; §7's six questions and the surface answered when a program meets them |
| [bases-research.md](docs/bases-research.md): a number has no base; a grid is the lattice (1/d)ℤ, the grids the divisibility lattice and ℚ their union; a format F(b, p, E) locally uniform, its rounding one formula; the sort ℚ, ÷ exact, a static divisor's value a scaled word | ADR 0188 (amends 0086) | the sort ℚ, ÷ exact, `fixed` and the rational of any size ([quotients](gauntlet/results/quotients-2026-11-29.md), [rational](gauntlet/results/rational-2026-11-29.md)); and numerals in a base ([numbase](gauntlet/results/numbase-2026-11-30.md)); next `float`, at its trigger |

## Where it stands

**Read first**: the primary documents above, [README.md](README.md), [design-direction.md](docs/design-direction.md)
(the founding argument; its §8 records how its questions were settled, concurrency's by ADR 0081), the
ADRs, [spec/state.md](docs/spec/state.md), and the current assessment. Measurements in
[gauntlet/results/](gauntlet/results/) are the authority: every design claim here not measured has been
wrong about half the time.

**The compiler has been rewritten**, step 5 done 2026-12-06 ([reducerdel](gauntlet/results/reducerdel-2026-12-06.md): the old compiler deleted, 46,804 lines, emission byte-identical) (hamza, 2026-12-01: "I agree to everything, go ahead with the rewrite, follow the algebra where it leads"): staging is the evaluator of
[spec/eval.md](docs/spec/eval.md), ADR 0203 to 0207; why, what was measured, the case against and the plan, [rewrite-research.md](docs/rewrite-research.md), its §6 **the order in force**:
0. ~~the specification~~; 1. sets, trees resolved, the evaluator, every construct and host form, to IR_A; 2. the decision on the IR (the step that may stop the rest); 3. functions by shape;
4. ρ and ι as data; 5. the old compiler deleted. **Steps 1 and 2 stand** ([rewrite12](gauntlet/results/rewrite12-2026-12-02.md)): `eval/` beside the old compiler, `cmd/build -eval`, the
claims decided on the IR (`ir/prove.go`), every difference from the old compiler's verdicts listed with its reason and held by `cmd/check`'s `eval` step on
four targets until the list was empty (ADR 0207's gate, retired by readers-2026-12-10: the emission step compares every program), every proven claim run over ℤ (`eval/claimrun_test.go`, a host's call an oracle; since readers, the compiles' own functions, `gen -claims`); open of step 1: sets as data, resolution with lines, a callback writing two buffers.
**Step 3 begun** ([shapes](gauntlet/results/shapes-2026-12-02.md)): a definition's call a block, decided inlined and outlined after IR_P by anti-unification (`ir/outline.go`), on LLVM;
`trp.exe` 73,216 → 36,864 → 36,352 → 34,816 → 30,208 bytes ([cstringconst](gauntlet/results/cstringconst-2026-12-08.md): a literal list of C strings a constant) → 33,280 ([dialogvalue](gauntlet/results/dialogvalue-2026-12-08.md): the Go To dialog encoded at run time) ([getput](gauntlet/results/getput-2026-12-02.md): a regression of 7e59053e undone, a leaf written back only where it changed;
[consttables](gauntlet/results/consttables-2026-12-02.md): a table of constants static data, ADR 0209), held by `gauntlet/check/evalsize.txt`, the 16 KB bound not met and no longer step 3's exit (hamza, 2026-12-02, agreeing: kept as the
direction; step 3 closes when sharing is done, what remains being the program's own distinct code). **Step 4 begun** ([rhotrace](gauntlet/results/rhotrace-2026-12-02.md), [rho-research](docs/rho-research.md) §8–9): the
integer rows' choices rules of one system (`ir/rho.go`), measured to be one choice from one set of facts, one decision for the double word and the words; ADR 0208 (an ascription chooses
no representation), findings 240 and 241 fixed; ι as data begun ([iota-research](docs/iota-research.md), [iota](gauntlet/results/iota-2026-12-02.md)): E a theory in the language (`emit/double.oro`), its kernel a sum, difference or product of two digits read back as its two digits, inlined on Go where a function's E is its operations and quotients by any constant ([divisor](gauntlet/results/divisor-2026-12-02.md): the 2-by-1 division over the digits composed, `(h << 64) | l`), a table of E its stride and E's shifts and masks read back ([etables](gauntlet/results/etables-2026-12-02.md)), every function of the corpus holding E, and the Go printer holding E's kernel alone ([gokernel](gauntlet/results/gokernel-2026-12-03.md), [heldcopy](gauntlet/results/heldcopy-2026-12-03.md): an inlined callee's verdicts decided at the site), the theory at constant digits partially evaluated ([dspec](gauntlet/results/dspec-2026-12-03.md)), the JVM's `int` and `long` by a minimum cut ([jvmint](gauntlet/results/jvmint-2026-12-03.md)); the kernel's product of two words in their rows ([krow](gauntlet/results/krow-2026-12-03.md)), the JVM by the theory still 1.1–1.2× on its divisions; the Go printer's value read once written at its read, a closed value folded and a constant's conversion its residue (hamza, 2026-12-03, option (a); [readonce](gauntlet/results/readonce-2026-12-03.md), the book's 19 chapters regenerated, exchange L24–L25). Since 2026-12-05 the evaluator ships and the baseline is its emission (5(d), accepted by ADR 0207's gate: answers, proofs, time and size); the old compiler's program path deleted at 5(e1) (stepfive §(e1)), its reducer kept only for `cmd/oro`'s normal forms and the theories' instances until 5(e2); no language feature
before step 3. Open of the rewrite, each when a program asks: step 3's close (sharing), step 1's items, 5(c) (hamza's decision, assessment-2026-12-06b §6).

**The plan in force, set 2026-12-10** (hamza: "I agree… before we start this work, we should answer the question: what else
is still done the old way? put them on the plan", and "at the end of all these steps, and before resuming work in go's
modules, we should update all the declared targets to the new state of the language"), from
[oldway-2026-12-10](gauntlet/results/oldway-2026-12-10.md) and [targetlang-research](docs/targetlang-research.md), in the
order of dependence: 1. what describes deleted machinery made true (CLAUDE.md's "The language today", core/reduce.go's
header) and the dead path removed (`emit/fact.go` and `lang-facts.oro`, the refinement layer's); 2. the front end on the
trees (resolution there, built; lines, carried through D and `syn` as an attribute, hamza 2026-12-11 by the algebra,
set-aside-2026-12-10 §2, built: 280 of the corpus's 359 refusals say theirs, [lines](gauntlet/results/lines-2026-12-11.md);
the evaluator out of the trees only when the encodings are decided to change); 3. a target
file as the language's static level run as phase 0 (ADR 0220, replacing target-system.md §6.3's "a target may not declare";
then formers, begun: a target's former in any module, hkdf and pbkdf2 generic, [former](gauntlet/results/former-2026-12-11.md);
sets, declarations, the model's record, byte-identical; phase 0's meaning found computed once already, so the old notation's
datums removed form by form, [targetforms](gauntlet/results/targetforms-2026-12-11.md), hamza 2026-12-11); 3b. a library
fragment a module of the target's colimit, read by the module table, and calling its target's declared API, its 24 `host`
templates (the JVM's, Node's, the browser's) each replaced by a declaration of the target's, checked (ADR 0221, hamza
2026-12-11: "in a library it is preferable to call the target API already declared"; [fraghost-research](docs/fraghost-research.md):
five classes; the fragments read by the module table, built, [fragmodule](gauntlet/results/fragmodule-2026-12-11.md); the
JVM's declarations checked against the JDK, lib/io's print and Getenv over them, [jvmhand](gauntlet/results/jvmhand-2026-12-11.md);
a throwing call run by its target, ADR 0222, ReadFile and WriteFile over `java.nio.file`, [jvmthrows](gauntlet/results/jvmthrows-2026-12-11.md);
the error kinds by `java.is`, the characteristic function of a subset, [jvmis](gauntlet/results/jvmis-2026-12-11.md);
JavaScript's print over `js/console`, landed with chapter 20 §20.1's rewrite (the book's B22); the `node` target archived
(ADR 0223, hamza 2026-12-11: "a, archive node", and the plain JVM's to follow for Android's), its tests on the browser
target first ([nodearchive](gauntlet/results/nodearchive-2026-12-11.md)), then deleted once the book's four Node runs had
moved (exchange L79, the book's B22); left, the classes D and E (d and the order, realizations, with item 5),
ReadAt (P4), and Node's, archived with it; `js/console` checked against WebIDL, its results the unit,
[jsconsole](gauntlet/results/jsconsole-2026-12-11.md)); 4. ~~the embedded libraries (`emit/*.oro`) into the
targets as D_T~~ done, each a theory with a parameter and the targets its models ([theorylibs-research](docs/theorylibs-research.md):
fixed limbs and E in a layer of theories every target glues, K(ℕ\*) in the LLVM layer, each parameter the target's definitions;
[theorylimb](gauntlet/results/theorylimb-2026-12-11.md), [theorynat](gauntlet/results/theorynat-2026-12-11.md),
[theorydouble](gauntlet/results/theorydouble-2026-12-11.md); 0 of 1,080 compiles differing at each step); 5. every declared target brought to the new state, Go and the browser stating their realizations (ADR 0088's "until
restated"; not the JVM, to be archived, hamza 2026-12-11): measured, the search finds one declaration a name
([realize-research](docs/realize-research.md)); ~~Go's statements~~ done
([realizego](gauntlet/results/realizego-2026-12-11.md)), ~~the browser's~~ done ([realizejs](gauntlet/results/realizejs-2026-12-12.md), ADR 0225): no operation of the language found by spelling but on the plain JVM; 6. ~~ρ and ι as each target's data (ADR 0083 item 1)~~ done ([statedforms](gauntlet/results/statedforms-2026-12-12.md), ADR 0226: what was still read off a declaration's name, stated; the plain JVM's search left); 7. ~~the specification in J~~ done ([specj](gauntlet/results/specj-2026-12-12.md),
[sumclaims](gauntlet/results/sumclaims-2026-12-12.md)): 19 files records, saying so; the rest in J, their examples read and compiled by
`TestTheSpecificationsBlocksAreJ`; `-timing` judged, none slower, 0.76× the table, a suspect paired with the compiler its own line is of ([timing](gauntlet/results/timing-2026-12-12.md)), and again since, 0.62×, the table moved ([timing](gauntlet/results/timing-2026-12-13.md)). Then the Go packages, resumed (archive/tar, [golibtar](gauntlet/results/golibtar-2026-12-12.md): a word of entries encoded byte for byte; a table's twin in another arm, and a host's function in a claim, proven; [uuid](gauntlet/results/golibuuid-2026-12-12.md); [mime/multipart](gauntlet/results/golibmultipart-2026-12-12.md), a code by a delimiter; [image/color/palette](gauntlet/results/golibpalettes-2026-12-12.md); [crypto/mlkem](gauntlet/results/golibmlkem-2026-12-12.md), a result's declared length a fact of the intervals; [crypto/ecdsa and crypto/elliptic](gauntlet/results/golibecdsa-2026-12-12.md), the signature verified over the language's integers, a host's integer of any size ℤ to the logic; [crypto/rsa](gauntlet/results/golibrsa-2026-12-13.md), a permutation and its inverse, a call past a crash the crash; [math/big's Rat](gauntlet/results/golibrat-2026-12-13.md), ℚ in lowest terms, its zero a symbol only the host decides; [net/netip's IPv6](gauntlet/results/golibnetip6-2026-12-13.md), an address an integer below 2¹²⁸, `As4`'s panic now a condition; [image/jpeg](gauntlet/results/golibjpeg-2026-12-13.md), a projection, a flat grey's return computed; [go/version and two escapers](gauntlet/results/golibtext-2026-12-13.md)). The target-file decision: hamza, 2026-12-10, "I agree" (targetlang-research §7).

**The plan after it, set 2026-12-12** (hamza: "let the algebra decide what to build next, if a program is needed you come up with the
program"; "I agree, that is the plan"), a linear extension of dependence, each item's program written first: 1. ~~a separation inside a
former~~ done (ADR 0228, [lift](gauntlet/results/lift-2026-12-12.md), `examples/table/sudoku.oro`; 1b ~~a table inside a table~~ done, [nested](gauntlet/results/nested-2026-12-12.md): its cells' range and its rows' length known, and a wrong answer fixed); 2. ~~replacement `set { e : x ∈ S }`, and a
static set claimed by a definition's own binder~~ done (ADR 0229, [image](gauntlet/results/image-2026-12-12.md), `examples/num/cash.oro`; D(k, R) is its definition, F64's has its variable in an exponent); 3. ~~`spec` and recursive `lemma` (ADR 0145 L3, L4)~~ done (ADR 0230,
[lemma](gauntlet/results/lemma-2026-12-12.md), `examples/logic/sum.oro` and `horner.oro`; a spec of truth values not built); 4. ~~`sort.by`'s `ensure` (ADR 0181), `freq`'s law proven first~~ done (ADR 0231,
[preorderlaw](gauntlet/results/preorderlaw-2026-12-12.md), `examples/logic/lookup.oro`; a permutation promised since ADR 0233, and stability of the positions since 0236); 5. ~~`-checked`'s bounded
∀ as a loop (L6): the sudoku's checker~~ done (ADR 0232, [openclaim](gauntlet/results/openclaim-2026-12-12.md), `examples/table/certified.oro`); 6. ~~P4, the mode `kept`: TinyRetroPad's find and replace~~ found done, since 2026-11-30 (ADR 0191,
[trpfind](gauntlet/results/trpfind-2026-11-30.md), [keptstruct](gauntlet/results/keptstruct-2026-11-30.md)): the plan had it from a line no one had struck. **This plan is finished.** Go's packages between them, where they
exercise the item in hand. The plain JVM kept until Android's first program runs; a union of two sorts waits (set-aside-2026-12-12).

**Found and fixed 2026-12-11, ahead of the plan** ([p3bound](gauntlet/results/p3bound-2026-12-11.md)): a correct random
program refused by P3 (ADR 0205): two choices on one test fused, the second's arm reading a version only the first's other
arm wrote over; the fused arm's path its own, as its store already was.

**The current assessment is [assessment-2026-12-13.md](docs/assessment-2026-12-13.md)** (a plan finished, 13 commits; the balance 25.4 → 25.3 : 1; a fact belongs to a name that begins where it does; windows' texts freed; two accepts'
reasons wrong, the disk left to fill). Its plan: 1. the **sieve of Eratosthenes** ~~proven~~ done (ADR 0237, [sieve](gauntlet/results/sieve-2026-12-13.md), `examples/logic/eratosthenes.oro`; two false claims accepted until then, a spec's equation past its sets and an arm's claim lost), which needed neither a rule as a table in a claim nor a choice in a rule known, both ~~next~~ done ([rules](gauntlet/results/rules-2026-12-13.md)), with a third false claim accepted until then, and a search for such that found a fourth, 150 false claims a check (`cmd/gen/randomclaim_test.go`); 2. K(ℕ\*) on windows by the **digits of π** (Gibbons): Go first, 2.1× → 1.05× by hand ~~done~~ (ADR 0238, [pidigits](gauntlet/results/pidigits-2026-12-13.md), `examples/big/pidigits.oro`), windows 2.4×, a profile first;
3. a map's values of any size, by Catalan's numbers; 4. a refusal that finds its counterexample; 5. Go's packages. Small, when by: `build` reads `ORO_PLANTS`; a constant past the word nothing asks for; `compiletime.txt`'s
outcome. Deliberately not next: its list.
**The one before, [assessment-2026-12-12.md](docs/assessment-2026-12-12.md)** (two plans finished, 24 commits; the balance 25.6 → 25.4 : 1; a claim that
calls a function with no end refused, a wrong belief of ADR 0231's found by asking what it rests on; `not-built.md` and this file found stale in five entries; `-timing` owed). Its
plan: 1. ~~what is assumed of what is not run~~ done ([unrun](gauntlet/results/unrun-2026-12-12.md): a lemma with an endless loop, or one that stops, proved anything; a proof ends and does nothing); 2. ~~`not-built.md`'s entries asked by programs the check runs~~ done ([notbuilt](gauntlet/results/notbuilt-2026-12-12.md), `gauntlet/notbuilt.txt`: a new entry a program can show comes with its program); 3. ~~a
table inside a table on windows, by the numbers of partitions~~ done ([numerals](gauntlet/results/numerals-2026-12-12.md), `examples/big/partitions.oro`: `Array(Int)` on every target, a table of numerals owning each), and two wrong answers met on the way; 4. ~~a `spec` at a quantifier's variable, and a sort that promises a permutation, by anagrams~~ done (ADR 0233, [permutation](gauntlet/results/permutation-2026-12-13.md), `examples/logic/anagram.oro`); 5. ~~findings 315
and 316~~ done (the same result); 5b. (found by item 3) ~~a test narrows how a value is held~~ done (ADR 0234, [guards](gauntlet/results/guards-2026-12-13.md), `examples/map/hailstone.oro`), with random guards over ℤ in the check; 6. Go's packages; Q, `-timing`. Deliberately not next: its list.
**That plan is finished but Go's packages. The next, set 2026-12-13** (hamza: "let the algebra pick what is next, anything that needs a program you come up with one, recreate a famous program or a famous
algorithm"), by dependence: 1. ~~`decimal` by its path~~ done (ADR 0235, [intdecimal](gauntlet/results/intdecimal-2026-12-13.md)); 1b. (found there) ~~a text built in a loop, `s = d ++ s`, freed at its round on
windows~~ done ([textloop](gauntlet/results/textloop-2026-12-13.md): a constant joins texts made here as a copy); 2. ~~a sort that keeps equal elements in order, by its program: **radix sort**, Hollerith's, correct by that law alone~~ done (ADR 0236, [stablesort](gauntlet/results/stablesort-2026-12-13.md), `sort.places`, `examples/logic/cards.oro`); 3. ~~an assessment~~ done, whose plan holds the rest. Go's packages between. Waiting on hamza or a program: concurrency, `float`, Android, a union of two sorts.
**The one before, [assessment-2026-12-11b.md](docs/assessment-2026-12-11b.md)** (due by count, 28 commits; the
balance 25.4 → 25.6 : 1; no wrong answer found; the old notation's datums removed form by form, fragments modules of their
target calling its declared API (ADR 0221), a throwing call run by its target (ADR 0222), the JVM's and `js/console`'s
declarations checked, the four embedded theories the targets' own, Node archived (ADR 0223), a fused choice's arm on its own
path; `-timing` owed). Its plan: items 5 (not the JVM, to be archived), 6 and 7; beside, the datums' remainder, the four
kept-call faults, the check's key for a test that opens files; then Go's packages.
**The one before, [assessment-2026-12-11.md](docs/assessment-2026-12-11.md)** (due by count, 27 commits; the balance 25.3 → 25.4 : 1; no wrong answer found; the owed faults 40 → 8, resolution on the trees and every refusal's line, `build` deleted from the IR, ADR 0220 written and its first step built, the loader's 164 refusals censused, 111 reached by nothing; `-timing` of this round owed). Its plan: ADR 0220's steps 2–4 (the 56 checks of meaning witnessed first), then items 4–7; the eight faults beside; deliberately not next, Go's packages, the fused reader, a refusal's line on the IR.
**The one before, [assessment-2026-12-10.md](docs/assessment-2026-12-10.md)** (due by count, 30 commits; the balance 25.5 → 25.3 : 1, the compiler shrinking by deletion; no wrong answer found; the round Go's packages, 60 → 75, then the plan in force set and its item 1 begun: the planted faults' census, 17 read by nothing, a JavaScript test helper that could not fail, the dead linear fragment, ADR 0207's gate retired with each program compiled once by the check, the IR's strings a section of its reader; `-timing` owed). Its plan: the plan in force, item 1's remainder first (40 faults owed a witness), then items 2–7; deliberately not next, Go's packages until the targets are restated, and P2 relaxed (kept, hamza 2026-12-10: "agree, keep P2").
**The one before, [assessment-2026-12-09.md](docs/assessment-2026-12-09.md)** (due by count, 27 commits; the balance 25.1 → 25.5 : 1; `-timing` judged, none slower, the median 0.95×, and the instance store found to make a warm sweep read up to 20× faster and a cold one 1.31×, so the table not moved, [timing](gauntlet/results/timing-2026-12-09.md)). Its plan (hamza, 2026-12-09: "keep going with packages"; no wrong answer open): 1. further Go packages by golib's method, image's models and image/draw next by the algebra of compositing; 2. the gaps the packages find, each with its program (~~⊕'s law at a definition's parameter~~ done, golibdes; `sort.Ints` keeping its multiset, a narrowed element range at a host's table result, a guard on one read reaching another, maphash's `Hash ⊆ Hash64`); 3. Q, `-timing` with the instance store off (decided, hamza 2026-12-10, set-aside-2026-12-09 §3; built in `cmd/check`). §4 decided (hamza, 2026-12-10: "our promise is give full access to the host"): `go/math/big` declared ([golibmathbig](gauntlet/results/golibmathbig-2026-12-10.md), ADR 0219: its Int's methods the functions they compute on the language's ℤ, which on Go is already `*big.Int`); found there and fixed ([hostdiag](gauntlet/results/hostdiag-2026-12-10.md)): `==` at a host's set the target's stated diagonal (`eq_bytestring`) or refused with its reason, a pointer's `==` being identity; a word at a host's `big` parameter widened. crypto/des ([golibdes](gauntlet/results/golibdes-2026-12-10.md): a Feistel family's inverse, complementation and weak keys; ⊕'s law at a definition's parameter built, a bit operation in a claim the operation, ⊕ and | by a constant keeping [0, 2ⁿ)). mime/quotedprintable ([golibqp](gauntlet/results/golibqp-2026-12-10.md): a code, Decode ∘ E = id in binary mode, the CRLF normalization a retraction in text mode, Decode total). crypto/rc4 ([golibrc4](gauntlet/results/golibrc4-2026-12-10.md): a permutation's keystream, ⊕ by it an involution; one convention for a void method's value owed). image/gif ([golibgif](gauntlet/results/golibgif-2026-12-10.md): LZW over a palette's indices, lossless on a paletted image). crypto/pbkdf2 ([golibpbkdf2](gauntlet/results/golibpbkdf2-2026-12-10.md): HMAC iterated and folded by ⊕, written from HMAC, RFC 7914's vector). net/mail ([golibmail](gauntlet/results/golibmail-2026-12-10.md): String a section of ParseAddress, its normalization a retraction). Deliberately not next: settypes step 2 until a program states a set it cannot write, the parameters' conversions in templates (set-aside §2), Houdini's variable-grained cone, a target's claims checked by a test, TinyRetroPad's template as data, a kept definition returning a table, ARM/Linux/macOS, concurrency, `float`.
**The one before, [assessment-2026-12-08b.md](docs/assessment-2026-12-08b.md)** (the plan's end, nine commits; the
balance 25.0 → 25.1 : 1; `-timing` judged, none slower, the median 0.73×). Its plan (hamza, 2026-12-08: "agree. go ahead with
the plan of the assessment"; no wrong answer open): 1. the decision carried across a pass, the exact incremental decision (the
body memo's tabulation kept across the representation passes, its keys and records renumbered through each), a research note
first with slowcompiles' oracle; re-derived by measurement ([compiletime-research](docs/compiletime-research.md): a program's
decisions after the rung are 40 ms since ADR 0214; the costs are a target's instances, 14 s for `render`, once a process, and
freq's claims' prover, 44%): ~~first an instance stored once a machine~~ done ([instcache](gauntlet/results/instcache-2026-12-09.md):
a disk store keyed by the build ID, the target's digest, the faults and switches, each entry with the modules its build read;
the 3ⁿ program 26.9 → 2.4 s warm, the slowest tests 2.2×); Houdini's variable-grained cone set down, not exact
(compiletime-research §5: the candidates' language is not closed under projection; a net would keep verdicts for at most 12% of
freq); then the variable-grained cone of Houdini's candidates (at most 12% of freq); 2. further Go packages by golib's method (begun: [golibimage](gauntlet/results/golibimage-2026-12-09.md), image, image/color and image/png by a Mandelbrot PNG; then, hamza 2026-12-09, "research note then build": ~~a Go array `[N]T` at a host boundary~~ done ([fixedtable](gauntlet/results/fixedtable-2026-12-09.md): a result in Arrayₙ, the declaration's `ensure len(r) == n`, received and sliced by the printer from that set, the template the host's call, the 12 closures gone, `rand.NewChaCha8` declared, the survey spelling `[N]T` as a table; the parameters' conversions in templates, ~80, moved only when the printer needs a parameter's host type); `crypto/aes`, `crypto/cipher` and `crypto/rand` ([golibcipher](gauntlet/results/golibcipher-2026-12-09.md)), the image files checked against Go; found there and joined here, a target declaration's `where` and `ensure` sorted nowhere when loaded (`ensure len(s) >= 26` of a String loaded silently): its census of the silently dropped claims found ~~a wrong answer~~ fixed ([appendlen](gauntlet/results/appendlen-2026-12-09.md): after an append the prover kept the buffer's old length, `assert len(b) == 0` proven of a b of 2, since 12-01; every append's claim dropped), 6 drops left, a field read: ~~the dialog's~~ fixed ([namedset](gauntlet/results/namedset-2026-12-09.md): a target definition's named set an opaque unknown, so its claim fell back to each call and a false claim was accepted), the font's two a C struct at an entry point, kept; ~~each declaration's formulas sorted~~ done ([declclaims](gauntlet/results/declclaims-2026-12-09.md): each `where` and `ensure` of 438 decided at unknowns of its sets once a target, a refusal the declaration's defect, six pinned the IR's); ~~a host package's path giving it its parent's scope~~ decided by the algebra, not the host (hamza: "our solutions should be general"; [set-aside-2026-12-09](docs/set-aside-2026-12-09.md) §1a) and done ([scope](gauntlet/results/scope-2026-12-09.md), ADR 0218: a bare name two scopes give refused where it is written, the weakest rule keeping gluing and stability; Go's `image.RGBA` and `maphash.Hash` their own names again); `image`'s Gray by its luma ([golibgray](gauntlet/results/golibgray-2026-12-09.md): JFIF's functional fixes the grey axis, ours Go's on 18³ colours, a Gray PNG read back); NRGBA ([golibnrgba](gauntlet/results/golibnrgba-2026-12-09.md): x survives premultiplication by a iff 255·⌊257xa/255⌋ ≥ 256xa, 637 of 65,280 lost); the models and `x.(T)` ([golibmodel](gauntlet/results/golibmodel-2026-12-09.md): a static parameter's bound read under the earlier arguments, a telescope); CBC and CTR from the block cipher ([golibcbc](gauntlet/results/golibcbc-2026-12-09.md): a compile that did not end found and fixed, a decision's work one pool, a claim's closed hypotheses not decided with it, a remainder of unknowns a symbol of congruence, a pure call's `↦ _` giving its table back; ⊕ in a rule's claim at a host built, at a definition set down); lzw's Writer and Reader ([golibzw](gauntlet/results/golibzw-2026-12-09.md): Reset a constant map onto the initial state, reached by `go.as`); json's Token ([golibtoken](gauntlet/results/golibtoken-2026-12-09.md): a Dyck word's lexer, its kinds by `go.as`; then [langset](gauntlet/results/langset-2026-12-09.md): a language's set named in a term is that set, `go.as(json.Token, F64)`, step 1's and not step 2's); index/suffixarray ([golibsuffix](gauntlet/results/golibsuffix-2026-12-09.md): Lookup the occurrence set, decided by counting, L ⊆ N distinct and |L| = |N|); encoding/pem ([golibpem](gauntlet/results/golibpem-2026-12-09.md): Decode the free monoid's uncons; a pure call's `r ↦ _` answer no window, W18); image/draw's OVER ([golibdraw](gauntlet/results/golibdraw-2026-12-10.md): Porter–Duff in fixed point, within one of the ideal, a monoid up to 2; an axiom's subject checked); color.Palette ([golibpalette](gauntlet/results/golibpalette-2026-12-10.md): the nearest point, a retraction onto a finite set); crypto/hmac's New ([golibhmac](gauntlet/results/golibhmac-2026-12-10.md): HMAC a composition of its hash, written from Sum256, RFC 4231's vector); unicode's categories ([unipartition](gauntlet/results/unipartition-2026-12-10.md): General_Category a total partition of the code space); image.Paletted ([golibpaletted](gauntlet/results/golibpaletted-2026-12-10.md): Set the palette's retraction); a CRC affine over GF(2) ([crcaffine](gauntlet/results/crcaffine-2026-12-10.md)); container/ring ([golibring](gauntlet/results/golibring-2026-12-10.md): ℤ/n acting on itself); container/list ([goliblist](gauntlet/results/goliblist-2026-12-10.md): a word of the free monoid); net/netip's IPv4 half ([golibnetip](gauntlet/results/golibnetip-2026-12-10.md): addresses integers, prefixes aligned intervals, a tree); archive/zip ([golibzip](gauntlet/results/golibzip-2026-12-10.md): a map's encoding checked by its CRCs); crypto/ed25519 ([golibed25519](gauntlet/results/golibed25519-2026-12-10.md): a signature a relation, RFC 8032's vector; a named `[]T` a table since [namedtable](gauntlet/results/namedtable-2026-12-10.md), its sets checked against the manifest); crypto/ecdh ([golibecdh](gauntlet/results/golibecdh-2026-12-10.md): a key exchange the commutativity of a ℤ-module, RFC 7748's vector); crypto/hkdf ([golibhkdf](gauntlet/results/golibhkdf-2026-12-10.md): HMAC composed, written from HMAC and checked; found there and fixed, `a && b`'s second conjunct on a length dropped at the join, len a function of its table); 3. Q, `-timing`
before the next assessment. Deliberately not next: a target's claims checked by a test (13.5% of twosum's compile with the
realizations' staging, decided once a compile already, and per constant since keystride), TinyRetroPad's template as data, a
kept definition returning a table, `decimal` of a constant integer, K(ℕ\*)'s memo by plant, `sort.by`'s `ensure`, G3's two
passes fused, ARM/Linux/macOS, concurrency, `float`, formers and the dialog's form D, a set of tables of a fixed length.
**The one before, [assessment-2026-12-08.md](docs/assessment-2026-12-08.md)** (the plan finished but
item 9 and Q, 28 commits; the balance 25.1 → 25.0 : 1; `-timing` owed, the machine in use all day). Its plan (by the algebra,
need and walls, hamza 2026-12-08; a wrong answer first): 1. a buffer whose contents are static a static value (ADR 0217's
remainder), tried while staging and reverted ([staticbuf](gauntlet/results/staticbuf-2026-12-08.md): 21 tests of the memory model
and a crash), then as scalar replacement on the IR ([sroa](gauntlet/results/sroa-2026-12-08.md): byte-identical on the corpus, kept on the branch `sroa`; the template needs a loop of static control unrolled with its stores, the size dial off a static call and a buffer of constants static data), waiting for a program that asks; 2. ~~Q, `-timing` on a quiet machine~~ done ([timing](gauntlet/results/timing-2026-12-08.md): no compile slower, 86 faster, the median 0.73×, `big-stein` on windows 63 → 18 s); 3. ~~ybc7289's compile~~ done
by another route ([ratfold](gauntlet/results/ratfold-2026-12-08.md): its values all static, the evaluator had lost numbers.md
§4's fold of ℚ's constants; a constant of ℚ, a rounding of one and a string of constants their values while staging, ybc7289
five constant lines, its windows compile 1.0 s → 0.17 s), ADR 0214's owed item (a kept definition whose result is a table)
waiting for a program over numbers its input decides; 4. ~~G4 to its C~~ 1.11 → 1.04–1.08× ([keystride](gauntlet/results/keystride-2026-12-08.md): the probe's reads proven at the
stride the compiler passes, a realization staged at its static arguments; G3's tally 0.94–0.96×); 5. `cmd/build`'s test time by a profile of one build (begun: [keyonce](gauntlet/results/keyonce-2026-12-08.md), the body memo's key serialized once, the slowest test 227 → 124 s), then further Go packages; 6. ~~the book's 312~~ done
([known](gauntlet/results/known-2026-12-08.md): a "does not follow" says `known:` the facts in the program's names, connected to
the goal's variables, nearest first, at most eight). Deliberately not next: `sort.by`'s `ensure` (waits for `lemma`), G3's two passes fused, ARM/Linux/macOS,
concurrency, `float`, formers and the dialog's form D, a set of tables of a fixed length.
**The one before, [assessment-2026-12-07.md](docs/assessment-2026-12-07.md)** (due by count, 52 commits with the
book session's, late: §3.4; the balance 24.5 → 25.1 : 1; `-timing` 0.66× its baseline at 0977fea8, four compiles slower, every
one a map program on windows, 2× since ADR 0215's growth, d4e6966c). Its plan (hamza's rule, a wrong answer first, then what a
program needs; the gauntlet by his rule of the day, the same algorithm compared): 1. ~~a map program's compile on windows, by a
profile first~~ done ([storagecall](gauntlet/results/storagecall-2026-12-07.md): a storage term that iterates a function decided once, 0.40–0.80×); then G4 and G3 to parity: G3's tally ~~1.25×~~ at its C, **0.98–0.99×** ([zerofill](gauntlet/results/zerofill-2026-12-07.md): a store of "" into a zero table the identity); G4 1.08–1.13×, not the tuning (measured), its map's guarded cells a proof the decision does not fold and the slot count a quotient a cell could hold, compiler; 2. ~~a map as a value (hamza: "if passed linear you can modify it, if not you can't and it will be copied")~~ done
([mapvalue](gauntlet/results/mapvalue-2026-12-07.md), ADR 0216: a map value into a buffer its copy, the host's clone,
copy-on-write at the first store), then G3's tally written as Go's, which needs two things measured 2026-12-08 and not
built: a map carried by a loop as a value bounding its cells by the trips (its count `k + 1` is [1, +inf] there, where a map
buffer's is bounded by its loop), and the copy elided where the carried value dies at it (a fold's accumulator is used once a
round: functional but in place, FBIP), each round's copy O(n) else; and a correct program it found refused, a table `var`
adopting a fresh table its name still holds (P3), ~~fixed~~ (4bbbc4a1); 2b. (found then, [evaltests](gauntlet/results/evaltests-2026-12-07.md):
the check ran none of eval's own tests, now it does) **a join is not commutative**: `array { t, "c" }` of a byte table t refused,
`array { "c", t }` accepted and printing invalid Go, String and Array(0..255) two sorts; the host string's bytes beside a
literal and its witness, ahead of what a program needs; 3. ~~5(c), proofs counted per definition~~ done ([percount](gauntlet/results/percount-2026-12-08.md): the quotient of the staged instances by their syntax node, proven iff every instance is); 4. findings ~~305~~ done ([resultset](gauntlet/results/resultset-2026-12-08.md): an entry point's result ρ of its declared set, the JVM's `int`, LLVM's return `range`) and 306 (its refusal, lost with the evaluator, restored; a set of tables of a fixed length, ADR 0061's separation at a record's component, waits for a program); 5. the book's ~~310~~ done ([choicecase](gauntlet/results/choicecase-2026-12-08.md): L4–L6, a tag chosen by a test is the test, a φ under its test its arm, two choices on one test one; [hosttest](gauntlet/results/hosttest-2026-12-08.md): a host's result too, a join's guards in scope from its arms' mark), ~~313~~ done ([subjects](gauntlet/results/subjects-2026-12-08.md), [cstringconst](gauntlet/results/cstringconst-2026-12-08.md): chapter 21's filter, a literal list of C strings encoded while compiling, each piece decided on its entry), ~~314~~ done ([aroundjump](gauntlet/results/aroundjump-2026-12-08.md): ADR 0205 item 4, a `var` around a jump, built), and 312 when chosen (book.md B16); 6. ~~the merge's `ensure`, its run table~~ done ([runtable](gauntlet/results/runtable-2026-12-08.md): lib/sort's algorithm proven sorted once in `examples/logic/msort.oro` by run tables only the logic reads, erased with the assumptions that alone read them; `sort.by`'s own waits for freq's law by induction); 7. (measured, [keepnum](gauntlet/results/keepnum-2026-12-08.md): a constant argument, a table literal and a string result keep `num` inlined, not the class past the word; ordered by the algebra, need and walls, hamza 2026-12-08) ybc7289's compile, a kept function over numbers of N
(hamza, 2026-12-08, agreeing to [set-aside-2026-12-08](docs/set-aside-2026-12-08.md) §1): an ADR amending 0214, a definition's calls
factored when their facts' hull has one representation, whatever it is (the word, U, E or K(ℕ\*)'s numeral), legality still
per instance, so the rung and its re-analysis run once a definition; 8. ~~the dialog as a value~~ done ([dialogvalue](gauntlet/results/dialogvalue-2026-12-08.md): `windows/dialog`, DIALOG a record, its controls the library's functions', enc the target's J, `DialogBoxIndirectParamA` the target's own; TinyRetroPad's Go To a value, 33,280 bytes, the encoder at run time; a static loop run by staging set aside, set-aside-2026-12-08 §4); 9. further Go
packages, `cmd/build`'s test time; Q. `-timing` at the plan's end. Deliberately not next: G3's two passes fused (beyond
parity), ARM/Linux/macOS, concurrency, `float`. The branch `cell-prime` deleted (hamza, 2026-12-07).
**The one before, [assessment-2026-12-06b.md](docs/assessment-2026-12-06b.md)** (due because the rewrite's plan finished; the
balance 33.0 → 24.5 : 1 by deletion; `-timing` 0.73× with six compiles 2–4× slower than the old compiler, none this round's). Its plan,
hamza's rule (a wrong answer first, then what a program needs): 1. ~~∃ over a join~~ done ([joinexists](gauntlet/results/joinexists-2026-12-06.md): a join's
constant arm read at its indices, the index set the union over the arms); 2. the six slower compiles, each by a profile first (read: [slowcompiles](gauntlet/results/slowcompiles-2026-12-06.md), the program decided again whole after every pass, the target's claims per compile, tree's prover; the passes' fusion reopened, hamza 2026-12-06: "go ahead reopen it. follow the algebra where it leads"; two memo attempts measured and reverted, the analysis reading a statement's context; route 2 agreed, hamza: "go ahead. always mathematical and algebraic": [factor-research](docs/factor-research.md), legality per instance, representation per shape: built, ADR 0214, [factor](gauntlet/results/factor-2026-12-06.md), on LLVM a definition of two calls or more in one entry, their values the word's and no truth value read, kept as a function at the hull of its calls, the entry staged again deciding nothing; twosum 0.29×, find-win 0.42×, wndproc-win 0.55×, horner 0.59×, freq 0.72×, ybc7289 1.04× keeping nothing; then tree on the JVM 0.83× by Houdini asking each candidate's first state before its next, and a target's claims decided once on it, [claimsonce](gauntlet/results/claimsonce-2026-12-06.md)); 3. Win32's agreed four (three done, [winscope](gauntlet/results/winscope-2026-12-07.md): a file search `fileapi.search`, the
global heap and FindTextEx's text the target's own; the dialog as a value open); 4. the book's ~~300,
303, 309, 307~~ fixed (the book's README, 2026-12-07), 305 and 306 items 11 and 12; and the five it found rewriting for the evaluator:
310 (a variant made by a run-time `if` and taken apart at once keeps its tag), 311 (a lost proof: a table of pairs' length no
longer bounds a loop over it, so a sum is held past the word), 313 (messages that lost their subject), 314 (a kept callback's `var`
refused without its reason), and 312 (a refusal's facts in the program's own names, limited to the failed statement's variables
and capped; hamza 2026-12-07, "future improvements", when chosen here, book.md B16); 5. ~~a cell's `x'`, finding 137~~ done ([cellprime](gauntlet/results/cellprime-2026-12-07.md): the evaluator decides both, the rule given its fault); 6. ~~G4 and G3's tally on windows~~ done ([mapgrow](gauntlet/results/mapgrow-2026-12-07.md),
[g3tally](gauntlet/results/g3tally-2026-12-07.md)); 7. the run table, binary search, the merge's
`ensure`; 8. further packages by golib's method; 9. `cmd/build`'s test time; added (hamza, 2026-12-07, on set-aside-2026-12-07):
10. ~~`pub` for a target module's interface, one rule for every module (ADR 0078), its declarations marked by a script~~ done
([targetpub](gauntlet/results/targetpub-2026-12-07.md), target-files.md §1d; FindFirstFileA, FindNextFileA, FindClose, GlobalAlloc,
GlobalFree and FINDTEXTEXA's raw form to be left the target's own with item 3);
11. finding 305, an entry point's result typed by its declared set (the IR's text and windows32's export ABI); 12. finding 306,
a set of tables of a fixed length; 13. a map as a value, as a table is (hamza: "if passed linear you can modify it, if not you
can't and it will be copied"): read-only where passed plain, written where `linear`, copied into a `var`; 14. ~~a table of
Strings' drop glue (containment-research §7, G3's 7 MB a call)~~ done ([strtab](gauntlet/results/strtab-2026-12-07.md)); 15. (upsert-2026-12-07, by hamza's rule of the day) G3's tally at 1.25× (0.98× since zerofill) the C of
its own algorithm (hamza: "same algorithms are compared. if we can't write the same algorithm then that is something to
discuss"): the words' segments read back; G4's 1.08×, our map's realization against a person's tuning of the same algorithm
(a key's length in its slot, the load factor, the start), to be profiled; beyond parity, the two passes fused, a table written
once and read once in order by a fold being a hylomorphism (deforestation);
ADR 0215 kept (hamza: "keep it"); Q. 5(c), decided (hamza, 2026-12-06: "I agree to the recommendation, follow the algebra"): proofs counted
per definition, the quotient of the staged instances by their syntax node, an operation proven iff every instance is; the cube's
windows compile. `core/usage.go` kept as the evaluator's oracle (hamza, 2026-12-06: "I agree to the recommendation"),
eval's `TestTheEvaluatorsRelevanceIsUsages` holding the walk to 𝒰 on the corpus.
**The one before, [assessment-2026-12-06.md](docs/assessment-2026-12-06.md)** (due by count; its plan begun at once,
hamza: "Carry on, I'll review later"): 1. ~~the realizations' last gap, then their switch by ADR 0207's gate~~ done ([realgap](gauntlet/results/realgap-2026-12-06.md): a staged
realization's parameters' sets assumed inside, ADR 0028; the realizations by the evaluator the default, `ORO_REALREDUCER` the old); 2. ~~`ir`'s tests onto the
evaluator~~ done ([viagen](gauntlet/results/viagen-2026-12-06.md), [irtext](gauntlet/results/irtext-2026-12-06.md): every `ir` test reads `cmd/gen`
through the IR's text, IR_A's text whole, P4 on the evaluator's path, a λ's region converted by the words pass, a variableless
loop no longer counted as halting; owed, the census of faults the shipping path no longer reaches, a literal with a run-time
element built again at each read); 3. ~~`emit`'s 37 old-layer test files, each rule's witness moved first~~ done ([emitstaged](gauntlet/results/emitstaged-2026-12-06.md): every program the files compile or print asked of the compiler that ships, the old checker's 21 internal files' programs in `emit/refine_staged_test.go`; eight wrong programs emitted found and fixed on the way, among them a loop's candidate over a later loop's result that compiled a read of src[−1], a loop variable of two sorts, a double of no kind, an export's lent ℤ table; ADR 0073's check restored; owed, the record facts across a pair's components and per-index content facts, and the census of faults the old layer alone reached); 4. the reducer deleted (step 5's exit; [reducerdel](gauntlet/results/reducerdel-2026-12-06.md): 4a, the theories and the realizations by the evaluator alone, done; 4c, the old checker's internal tests retired, their programs asked of the compiler that ships, done, with a compile that did not end (a power's cap in int64) and two lost proofs found and built, a bit operation a term of its operands and a condition on a claim's way taken whatever it touches; 4b, the old pipeline and what nothing that ships reaches, done (24,110 lines of the compiler, a spread anywhere read as its table found and refused, the tests that could not fail made able to); 4d, core's reducer, deleted (`core` 35,140 → 19,184 lines; 4b and 4d together 46,707 lines));
5. ~~`balance.py` counts `eval/`~~ done (and `presburger/`, the prover's procedures; `--before-eval` the old definition; the balance after the deletion read at its commit); 6. 5(c); 7. (hamza, 2026-12-06: "put in the plan list, to be built when the algebra says") ~~the two proofs the old layer had and the evaluator lacked, a relation between a table of pairs' columns at one index (`sp[w] := (w, w + 1)` gives `sp[0][1] - sp[0][0] = 1`) and per-index content facts (`b[i] := i` gives `b[3] = 3`)~~ built ([rows](gauntlet/results/rows-2026-12-06.md), [rows-research](docs/rows-research.md): a row's affine hull, the left kernel of the stored row's map, over the rows written; no corpus program moved, compile time 0.99–1.01×), and ~~the evaluator's own sort check at a literal's entries~~ done (the same result: a table is a function [0, n) → S, its entries join); a store's value of another sort stays the verifier's W5, a table's element sort unknown while staged; Q. `-timing`. **The one before, [assessment-2026-12-04.md](docs/assessment-2026-12-04.md)** (due by count, 30 commits): step 5
under way, 5(a) done, 5(d) tried and its list closed ([stepfive](gauntlet/results/stepfive-2026-12-03.md) §(d): the IR's text, U
to the claims' prover, memory, the Go library's acceptance programs with one wrong answer found and fixed, a lent static table
copied, ADR 0048; the differential; [ADR 0211](docs/decisions/0211-a-closed-constant-in-u-is-the-unsigned-words-literal.md)).
Its §5: 1. 5(d)'s switch, (i) the compiler's tests by the evaluator, (ii) the switch, (iii) the gauntlet's files and the book's
listings regenerated, (iv) the baseline by ADR 0207's gate; 2. U ↪ ℤ, the inclusion, on every target holding U; 3. 5(e1);
4. 5(e2)'s remainder; 5. 5(c); 6. `balance.py` counts `eval/`; Q. `-timing` on this round's tree. Item 2 ~~done~~ (a6dc5b9c, `big-of-u64`), which unblocked `inz.oro` replacing `lib/num/u128.oro` and the u128 cases' skips (after item 1). Item 1(i) ~~done~~ (stepfive §(d)(i), 2026-12-05: every test of `cmd/gen` and `cmd/build` passes by the evaluator, 123 and 283; 38 rules with their faults, two wrong answers fixed, a map read's tag and a loop's exit read inside its body; the preorder's rank in the evaluator's prover, `ir/rank.go`; TinyRetroPad's dialog path proven; `render` by the evaluator; an ascription read through by relate, `ifjoin`'s cause); items 1(ii)–(iv) ~~done~~ (2026-12-05, hamza: "accept and commit"): **the evaluator is the compiler**, `cmd/gen` and `cmd/build` stage by it and `-reducer` keeps the old until 5(e1), the gauntlet's 23 files and the book's 247 blocks regenerated, the baseline accepted by ADR 0207's gate (outcomes identical, 561 texts, stepfive §(ii)–(iv)); item 3, 5(e1), ~~done~~ (2026-12-05, stepfive §(e1): the program path deleted, every test unpinned and judged; two wrong answers found and fixed, a cell's left value claimed and a kept callback's place one per run; 277 faults left unwitnessed, listed); next item 4, 5(e2)'s remainder; ~~a call that may keep a table (ADR 0191) and a store after it~~ refused (7f11b2f4, the mark on the storage handed on); ~~on windows, `io.print_int(a * a * a)` refused~~ printed (stepfive §(e1)'s second item: a one-pass `mul-small` left its other operand's widening unread), its compile 17 s against Go's 0.16, owed to K(ℕ\*) by the evaluator; owed, a table literal at a host cell's call.
**The one before, [assessment-2026-12-03b.md](docs/assessment-2026-12-03b.md)**: the plan of assessment-2026-12-03
(separate tasks in their place, hamza: "put separate tasks in the plan and do them in the appropriate order") done, settled or
measured: a Windows export's integers C's ([wideparam](gauntlet/results/wideparam-2026-12-03.md)), α in the check
([alpha](gauntlet/results/alpha-2026-12-03.md)), the passes commuting (rho-research §12), the printers' laws
([printerlaws](gauntlet/results/printerlaws-2026-12-03.md)), the windows tree's scan the old loop
([treeshape](gauntlet/results/treeshape-2026-12-03.md)), the reciprocal, the theory's orders, the JVM by the theory and its printer's
double word deleted to the kernel ([reciprocal](gauntlet/results/reciprocal-2026-12-03.md), [orderlaws](gauntlet/results/orderlaws-2026-12-03.md),
[jvmlaws](gauntlet/results/jvmlaws-2026-12-03.md), [jvmkernel](gauntlet/results/jvmkernel-2026-12-03.md)), the old reducer's step limit
named ([stepbound](gauntlet/results/stepbound-2026-12-03.md)), 10,000 random programs through the evaluator
([random10k](gauntlet/results/random10k-2026-12-03.md)), TinyRetroPad's size its own code ([trpsize](gauntlet/results/trpsize-2026-12-03.md)).
Its §5: 1. ~~step 4's exit~~ decided (hamza, 2026-12-03: "(a) for step 4, and go ahead with step 5, follow the algebra where it
leads": step 4 done as the algebra has it, the passes commuting, their fusion not built); 2. step 5, the evaluator the compiler,
(a) the 25 LOST programs state their sets, (b) the 10 GAINED in the book, (c) the 5 LESS, (d) the evaluator by default, (e) the old
reducer deleted; 3. ~~the printers' laws shared in `ir/plan`~~ done (`ir/plan/laws.go`, byte-identical); 4. ~~JavaScript's pair as a theory~~ done ([pairtheory](gauntlet/results/pairtheory-2026-12-04.md): E at a digit of 32 bits, its kernel
the schoolbook product, 0.94–0.99× the pass; the printers' laws on JavaScript); Q. ~~`-timing`, the windows tree's clock, the JVM tokenizer~~ measured
(stepfive-2026-12-03 §(d) by the clock: the evaluator no slower on any gauntlet but by layout, the tree 1.025×, the tokenizer 1.06×; `-timing`'s sweep loaded, its
pairs 1.00×). Step 5(d) waits on the book's seven LOST (exchange L29). **Step 5(e2) begun** ([theoryentry](gauntlet/results/theoryentry-2026-12-04.md)):
the double word's instances staged by the evaluator as entry points of `emit/double.oro` (`ir.StageEntry`, set by `eval`), with two laws on its IR,
a difference read only by comparisons with 0 compared by its terms (`ir/difference.go`) and a choice in a function's tail a branch (`ir/tailbranch.go`);
K(ℕ\*)'s and the fixed limbs' instances by the evaluator, **the default since 2026-12-05** (stepfive §(e2): ADR 0207's gate held, a
theory's instance taking its header as written, no host's interface; `ORO_THEORYREDUCER` for a comparison), found on the way: the empty
join on the evaluator's values (ADR 0090) and P3 of places only (ADR 0205); next the reducer's branches for the theories deleted, then
`cmd/oro`'s normal forms, the realizations. **The plan of [assessment-2026-12-01.md](docs/assessment-2026-12-01.md), §5, waits for the rewrite** (the rule hamza's, 2026-11-28: a wrong answer first, then what a
program needs, a linear extension of what is stated over what): 1. ~~the book's 308, 301, 302, then 304 (a tail under the guarded choice and
`if`)~~ done, with finding 224 ([tails](gauntlet/results/tails-2026-12-01.md), ADR 0202); 2. Win32's agreed four (a search as a scope, the global heap the target's, FindTextEx's zero; a dialog as a value, its surface first); 3. the book's
300, 303, 309, 307, 305, 306; 4. a cell's `x'` (branch `cell-prime`), finding 137; 5. the gauntlet's G4 and G3's tally on windows; 6. the run table, then
binary search and the merge's `ensure` (ADR 0177); 7. further packages by golib's method; 8. what `cmd/build`'s 1,382 s of tests time; Q. the quiet machine's list.
**The plan before it**, [assessment-2026-11-30](docs/assessment-2026-11-30.md) §5, is done but its items 4's remainders, 6, 7 and 8, which are items 4 to 7 above: a join
point (ADR 0198, [unitjoin](gauntlet/results/unitjoin-2026-11-30.md), [joins](gauntlet/results/joins-2026-11-30.md)), what decides each
claim ([setclaim](gauntlet/results/setclaim-2026-11-30.md), [ownvar](gauntlet/results/ownvar-2026-11-30.md)), TinyRetroPad
whole, on both triples (`examples/trp/`, [trpdocument](gauntlet/results/trpdocument-2026-12-01.md), ADR 0199, [trpwindow](gauntlet/results/trpwindow-2026-12-01.md)), finding 180
([prodelems](gauntlet/results/prodelems-2026-12-01.md)), the fault shapes as random programs with an oracle, 40 a run (`cmd/gen/random_test.go`, [loopcarry](gauntlet/results/loopcarry-2026-12-01.md)).
**The one before**, [assessment-2026-11-29](docs/assessment-2026-11-29.md) §5 (hamza, 2026-11-29: "I agree to the order"), done but
its items 7 and 13's remainders, which are items 4, 6 and 7 above. **The plan before that**,
[assessment-2026-11-28](docs/assessment-2026-11-28.md) §5 (set 2026-11-28, during hamza's night for the Go library: "what needs a
choice or a decision or a wall set it aside, everything else add it"), in order: 1. ~~the full check~~ done
(878518da);
**the order of everything open, here and in not-built.md, is the algebra's and the need's** (hamza,
2026-11-28: "let the algebra and need decide the order same with everything in the plan and the not
built"): a linear extension of dependence, what a program needs first, derived again as items end
(the assessment's table); **next, why a library's host
cells are still templates** (hamza, 2026-11-28: "we were working on why host implementations still use
templates, and we stopped at readAt"), the assessment's T1–T5: ~~`os.ReadAt` on Go~~ done
([delta](gauntlet/results/delta-2026-11-28.md): an unfolding tabulated, the template a wrong answer), its
findings T1a–T1d; the η-expanded cell and the lent segment; `io`'s print cells; `go.text`; the
JVM's cells, which wait on the class-file prototype (Q9), and JavaScript's, which go to a Node layer;
then **the browser's note** (~~written~~, [browser-research](docs/browser-research.md), its §8 for hamza) **and first program** (hamza, 2026-11-28: "I agree to both"); **numbers in any base** (ADR 0188; the sort ℚ ~~done~~,
[quotients](gauntlet/results/quotients-2026-11-29.md), [rational](gauntlet/results/rational-2026-11-29.md)); 1′. **for a quiet machine** (hamza, 2026-11-28: "to be resumed when the machine is quiter,
since measurments are part of the deal"), the assessment's Q1–Q9: what one `oro-build` holds 4.2 GB for,
a `-timing` run (Go's 2.20× unexplained), the analysis memo on or removed, the day's gains measured
again, the witnesses owed, what the passes rewrite, the check's leftovers, `Target.Defs` written in
place; 2. **the Go library, continued by golib's method**
([golib](gauntlet/results/golib-2026-11-28.md): the algebra first, the declarations by hand, the
check against the survey and the manifest, a program whose sections are the laws against
hand-written Go), package by package (time, math, sort and container, regexp, the digests,
encoding/csv and json, net/url, html, mime, text/tabwriter, …); done, 2026-11-28 (the golib
results): path, path/filepath, hash and its checksums, unicode/utf16, the base-N encodings, binary's
byte orders, unicode, bytes, strings, io, bufio, os, time, regexp, html, the crypto digests and
subtle, maphash, sort, math/rand/v2, encoding/csv, text/tabwriter, errors' Join, net/url, io/fs,
encoding/json's byte-level half, mime, math, the compressors and log: the coverage tool's packages
10 → 52 and its names 314 of 590 → 1,654 of 1,983 declared ([golibseq](gauntlet/results/golibseq-2026-11-29.md)); owed from them, besides §4's: the Go
printer's untyped constant past the word, a bare name in an axiom unqualified, the view check of a
statement's receiver result, a host's table of tables read twice over, a host constant's value for
the refinement layer, the spread check of a variadic method and of a module mixing variadics, the
survey qualifying types by path; and fixed on the way: a host's product cut to its first component
(a wrong answer) and a callback's claim unchecked at a call of several results; and the night's
compile time measured ([golibtime](gauntlet/results/golibtime-2026-11-28.md)): a Go compile 132 →
275 ms, `lib/result.oro` read 328 times a load, 135 ms with the load's reads memoized (windows
143 → 100), the timing check pairing a quiet calibration's high median, which it had read as load;
a library's Go cell the Go library's checked declaration where it declares one, and a term over
them where it is one ([golibos](gauntlet/results/golibos-2026-11-28.md): `strings.Compare`, os's
ReadFile, WriteFile and three predicates, the decodes `go.text` composed; the acceptance harness's chain `targets ▷ tg`, the hand
declarations nearer than a generated file, hamza: "generated shouldn't stop a handwritten from
working"), owed from it: an η-expanded cell `fn p(e) { q(e) }` over a pure host call leaving
`classify`'s case unlowered where `p = q` lowers, a segment
`b[lo:hi]` lent to a host inside a
definition that lends a buffer and answers a product (its tails do not splice), `go.text` itself a
template; a host library's program uses the host's operations (`go.==`), never a language
change in passing; 3. **the assessment's §4**, seven decisions the library met; hamza (2026-11-28): "I agree to 1. a,
2.a, 3.a 4.a can't decide the others yet", 1A and 2A ~~done~~ ([golibseq](gauntlet/results/golibseq-2026-11-29.md)), 3A and 4A to build: 1A, an iter.Seq
by uncurrying, S → ((V → Bool) → ()) ≅ S × (V → Bool) → (), a callback under ADR 0143, the Seq applied to
its yield; 2A, a named host function a constant of its host type (`ScanWords() (SplitFunc)`),
no λ the host keeps; 3A, a callback's result `Option(error)`, nil its niche; 4A, a precondition on a
table's elements a `where` the logic decides (distinct: ∀ i < j : a[i] ≠ a[j]); open: 5 (a host map
keyed by strings), 6 (reflection), 7 (a borrow a later call ends); 4. the 11-26
plan's item 7 and the plan in force's items 5 and 6; 5. item 8. **The plan before it**,
assessment-2026-11-26 §5 (set 2026-11-26, item 1 ~~done~~: ADR 0179,
[claimabove](gauntlet/results/claimabove-2026-11-26.md), every end of a result's set a claim,
decided at the definition, the decision exact at every size, ℤ's bit operators folded, a product
along a loop bounded (Theorem 3), a wrapped linear term refused; item 1′ ~~done~~ (hamza,
2026-11-26: "Put the separate task on the plan"; [retest](gauntlet/results/retest-2026-11-26.md)):
`-accept -retest` re-records the compiler step's test weights, which `-retime`, needing `-timing`,
never could; from hamza's four decisions on chapters 5 and 7: "agree",
"agree, the IR operation", "agree", "agree, the uniform rule"; and preorder-research's three: "Agreed
to all three"), in order: 1. **a claim above the word decided uniformly**, every end of a result's
set on the IR's ℤ̄ intervals then the logic, a proven claim's fit removed, an unproven one refused
and trapped under `-checked` at the claim's own set (today the fit checks the program's one set, 81
bits for `wide`'s 0..2⁸⁰: a soundness defect); 2. **`Preorder(S)`**: ~~a separation over an arrow,
`set F(x̄) = e`, the rank keyed on φ ⊨ T≲, `lib/order.oro`~~ done (ADR 0180,
[preorder](gauntlet/results/preorder-2026-11-26.md)); ~~the merge proven once~~ done
([merge](gauntlet/results/merge-2026-11-26.md), `examples/logic/merge.oro`): 1,221 s → 15 s, each of
the search's conjunctions decided by its factor, a loop's thresholds reading a table's length;
`sort.by`'s `ensure` (its note, [sortensure-research.md](docs/sortensure-research.md); ADR 0181,
hamza 2026-11-26: "(A) Law at parameter", "Both"): the law owed over t's element set, ~~the rank
guarded by membership~~ done ([rankrange](gauntlet/results/rankrange-2026-11-26.md)), the order on
strings with item 5 (freq's `wcmp` a pullback of it), then the `ensure` with the run table; 3. ~~**`mod` the language's definition** over `%`, a mod m = rem + m·[rem < 0], folding per
instance~~ done (ADR 0182, [mod](gauntlet/results/mod-2026-11-26.md)), then the 26 closure templates (12 Go, 10 JavaScript, 4 JVM, of 731) each a primitive or a
term ([templates-research.md](docs/templates-research.md): 38 in five classes, each decided by the
algebra; ~~a checked form found by spelling a term, Go's five~~ done,
[templates](gauntlet/results/templates-2026-11-26.md); ~~the traps and fits~~ done
([fits](gauntlet/results/fits-2026-11-27.md)): each the partial identity, its form the identity and
its checked form a term over the bignum's own sign, length or shift, on Go, the JVM and JavaScript;
~~JavaScript's checked forms~~ done ([jschecked](gauntlet/results/jschecked-2026-11-27.md)): by
Lemma S, word(t) where χ_W(t), t = fl(a ∘ b), over `fadd`/`fsub`/`fmul` and the partial inverse
W ← F64; ~~the coercions~~ done ([coercions](gauntlet/results/coercions-2026-11-27.md),
[hosttype](gauntlet/results/hosttype-2026-11-27.md)): every one declared as the host gives it, a host
integer type a representation, fixed by the declaration at the call and chosen by ρ inside (hamza,
2026-11-27: "aren't they the both at the same time: a boundary type and a representation?"), a
several-result call's components each converted after it, (c₁ × c₂) ∘ f; a table class whose hull
lies in U past S held in U (Theorem D′), Go's `[]uint64`; `_s53` a site's decision, no term
(jschecked-2026-11-27); ~~the decode and the recognizer~~ decided by measurement
([recognizer](gauntlet/results/recognizer-2026-11-27.md)): the hosts' decoders kept, χ_V's automaton
faster on JavaScript only below 512 bytes, so item 3's classes are each decided); 3′. ~~**a program outside the
repository using two library modules**~~ done (ADR 0184, [fragments](gauntlet/results/fragments-2026-11-27.md)):
the cause a copy of `lib/` under the program's directory, every root walked whole for fragments;
a fragment `provides T M` is read only in M's package (its path's first segment) under its root,
the nearer root owning a package, a misplaced one named where its module is unbound; tally's host
module moved to `examples/tally/tallyhost/`; 4. ~~**`^` an IR operation**~~ done (ADR 0185,
[powers](gauntlet/results/powers-2026-11-27.md)): the monoid homomorphism ℕ → (ℤ, ·), `where n >= 0`
the language's on every target, its interval rule exact on integer boxes, expanded by
square-and-multiply with each product bounded by the lemma |x^k| ≤ max(1, |xⁿ|); 5. ~~**equality the diagonal**~~ done (ADR 0186,
[eq](gauntlet/results/eq-2026-11-27.md)): Δ_S by each sort's construction, a product's in the
reducer (a sum's through its injective section, the zero in every unselected slot, JavaScript's
absent payload made it), a rule's pointwise, the rest the host's equality where its representation
is injective and `lib/eq.oro`'s term where not (LLVM's map, JavaScript's tables); a function's
refused, Rice's; ~~the order on strings~~ done (ADR 0187, [order](gauntlet/results/order-2026-11-27.md),
[order-research.md](docs/order-research.md)): UTF-8 an isomorphism Σ* ≅ V named `utf8_encode` and
`utf8_decode` (`utf8_text` renamed), the order on strings its pullback, the tables' lexicographic
`order.compare` in the language (`lib/order`, faster than Go's `slices.Compare`), `compare_strings`
a cell per host where measured faster and agreeing (Go's `strings.Compare`; a code-point term where
UTF-16's order is not Σ*'s), freq's `wcmp` κ of two rules, its text unchanged; a kept function given
a rule or a table at another width inlined (P4), a value fixed at two widths refused (Theorem D′);
`order/lex`'s laws a lemma owed until stage 5; 6.
~~chapters 5–7 up to date, every limit the book states citing its decision~~ done
([chapters](gauntlet/results/chapters-2026-11-27.md)): every refusal and limit in chapters 5–7 cites
its decision or says it is not built; a guard chain's dead arm not built (ADR 0162 decides it for a
case's patterns), a reversed range read as a slip with ∅ a set (ADR 0090); 7. the run table, binary
search, the plan in force's items 5 and 6; 8. **where a host is faster than ours, why** (hamza,
2026-11-27: "investigate why the hosts are faster than ours, it could reveal shortcomings of the
language or the compiler, teach us something about the host, or show a path for improvement"), each
measured gap read by the algebra first. Found so far (order-2026-11-27, chapters-2026-11-27): a
lexicographic comparison is a fold into the monoid ({−1, 0, 1}, x ⊕ y = x if x ≠ 0 else y),
associative, so it vectorizes (ADR 0085, not built), which is `memcmp`'s 6× over our byte loop on
windows and Go's `strings.Compare`'s 12×; `order/lex`'s three exits per position against C's one,
our term's shape, at C's speed (238 ns) written over min(len a, len b); the JVM's JIT at 161 ns on
tables where C's loop is 238; JavaScript's tables at 1,573. **The plan before it**, assessment-2026-11-24b §5, done. **How the next item is chosen** (hamza, 2026-11-24: "I suggest the plan to continue,
the not built and the items of the plan. choosing the easiest to do, or what the algebra points to, or
demand"): the items below and [not-built.md](docs/decisions/not-built.md) together, by ease, by the
algebra, or by demand; a wrong answer or a failing check of the compiler's own first. Done so:
~~finding 117~~ ([seed](gauntlet/results/seed-2026-11-24.md)): every value of U past the word is a
pair's seed, an entry point's parameters included; ~~membership as a test~~ (ADR 0061,
[member](gauntlet/results/member-2026-11-24.md)): `e ∈ S` is χ_S(e) on a set of integers; ~~a crash beside a
store~~ (ADR 0119's defect, [crashstore](gauntlet/results/crashstore-2026-11-24.md)): k ∘ h = h at an
application's head, a crash every component of an exit; ~~finding 128~~
([never](gauntlet/results/never-2026-11-24.md)): a statement that never completes has the fact ⊥, the
empty join. **The plan of [assessment-2026-11-24b](docs/assessment-2026-11-24b.md) §5** (hamza,
2026-11-24: "plan approved, go ahead"), in order: 1. ~~`lld-link`~~ done (ADR 0167,
[lldlink](gauntlet/results/lldlink-2026-11-24.md)); 2. ~~a `-timing` run on a quiet machine~~ done
([timing](gauntlet/results/timing-2026-11-25.md)): 1.08× the table, the calibration 718 ms against
734, the first sweep's 8 suspects none in the second, so no compile is slower and the plain checks'
1.15–1.27× was the machine's load; 3. ~~TinyRetroPad's LoadStartupFile~~ done (ADR 0168,
[trpload](gauntlet/results/trpload-2026-11-25.md)): the algebra's better form, a buffer holding a 0
is a C string, e_B(b) = b[0, μ(b)), taken at every C-string parameter by a derived variant, where the
plan's decode into a `String` is partial and no program needs it; GetOpenFileNameA's `ensure` on its
field, an ∃ decided by a witness; 4. ~~the table field's copy released~~ done
([fieldfree](gauntlet/results/fieldfree-2026-11-25.md)): moved into the cell and out at its one read,
100,000 calls 772 MB → 4–6 MB and 278 → 33 ms; 5. ~~the import libraries from the program's own
declarations~~ done (ADR 0169, [implib](gauntlet/results/implib-2026-11-25.md)): a `.def` per DLL
from the module's imports, `llvm-dlltool`, a windows build reading nothing but LLVM; 6. the plan in force's items 3, 4 and 6. **The plan in force** (hamza, 2026-11-20: "yes, reorder", the logic first, since
TinyRetroPad's text rests on it and nothing in "Build all 5" blocks it), in order:
0. ~~**the check, shortened**~~ done ([checktime](gauntlet/results/checktime-2026-11-21.md)): the
   compiler step a schedule, its 926 tests by measured weight onto `-testprocs` processes by Graham's
   LPT, each group its own fault switches, every test checked to report; an `-accept` of a tree whose
   last run passed reuses that run's verdicts (the hash of what it read), running the emission step
   alone. A full run 62 → 13.8–15.4 min, an accept after it 165 s;
0′. **a set is a claim, and ρ alone chooses** (hamza, 2026-11-21: "1. E on Go and the JVM, yes.
   2. A an intermediate outside E yes 3. report is enough, a flag (-words is just a bonus option for
   the compiler)", on [sets-are-claims-research.md](docs/sets-are-claims-research.md), findings 108,
   116, 118), after item 0:
   - ~~E, the double word, on Go and the JVM~~ done (ADR 0149,
     [doubleword](gauntlet/results/doubleword-2026-11-21.md)): two digits by `math/bits` and by the
     JVM's carries, `Math.multiplyHigh` and Knuth's division; a signed quotient by a constant the
     magnitude's (on LLVM its unsigned division, `__divti3` before); finding 118 closed;
   - ~~A~~ done (ADR 0150, [exact](gauntlet/results/exact-2026-11-21.md)): no declared set
     consents; an operation past S, U and E that reaches no sink is ℤ, reported; a value flowing
     into a sink stays a word (the taint, the rung's closure backward); `-words` refuses instead;
   - ~~the book~~ done with E and A: chapter 7 §7.9 on S, U, E, ℤ through the five programs,
     chapters 8, 9 and 21 (the book's numbers since 2026-12-01);
   - **A's three open items** (hamza, 2026-11-21: "why don't we close the 3 open: start with the
     javascript one"): ~~JavaScript's pairs~~ done (ADR 0151,
     [pairsel](gauntlet/results/pairsel-2026-11-21.md)): a value of U a pair only where the pair
     computes its uses, a BigInt the rest; the pair compares and reads a word signed; finding 114
     closed, four differential cases on JavaScript; options 2 and 3 recorded for another time
     (hamza: "record 2 and 3 as optimizations for another time"). Then **JavaScript's three gaps**
     (hamza, 2026-11-21: "I agree, go in that order: 2, then 1, then 3"), the programs meant for
     every target JavaScript refused or stopped: ~~2, and, or and xor past 32 bits~~ done
     ([split53](gauntlet/results/split53-2026-11-21.md)): the split x = h·2³² + l, 4.6× BigInt;
     the differential's `// opaque`; ~~1, an entry point's parameter in U as a pair~~ done
     ([pairentry](gauntlet/results/pairentry-2026-11-21.md)): the caller's BigInt split once by
     `pair_bigint`'s inverse; ~~3, the one set checked at its claims~~ done (ADR 0152,
     [oneset](gauntlet/results/oneset-2026-11-21.md)): a fit at each claim above the word and at
     each operation the decision does not bound, none at a finite fact; fixed limbs left where an
     intermediate passes their width. Then (hamza, 2026-11-22: "1A then 2A"): ~~the report
     listing every operation~~ done ([report](gauntlet/results/report-2026-11-22.md)): D_A whole,
     a derived statement named in its source (`Of`); ~~2A, the double word as a loop
     variable's representation~~ done (ADR 0153, [eloop](gauntlet/results/eloop-2026-11-22.md)):
     a loop's variable and result carried as E's residue, a yield into ℤ its digits'
     recombination by Euclid's identity in radix 2³²; ~~the windows IR_P and JVM map-literal
     tasks~~ done ([keptnum](gauntlet/results/keptnum-2026-11-22.md)): a kept definition's
     numeral an integer at its callers, one on fixed limbs not kept; a map literal's entries cast
     into the JVM's carrier; ~~the book's finding 110~~ done (ADR 0154, hamza 2026-11-22: "A now",
     [sortclaim](gauntlet/results/sortclaim-2026-11-22.md)): a parameter's set that is no range a
     claim at the call, a where-mark on its result the type checker decides there; an unread
     one's false claim and a discarded call's contract refused now; ~~the book's finding 112~~ done
     (ADR 0155, hamza 2026-11-22: "yes, fix 112 now", [keptsink](gauntlet/results/keptsink-2026-11-22.md)):
     a kept definition's parameter no sink of the taint, so windows computes `grow` under `-checked`
     as every target does; the finding's pass order changes no program, not built;
     ~~chapter 2 §2.3 and the book's finding 120~~ done (ADR 0156, hamza 2026-11-22: "do 1 and 2
     now", [intconst](gauntlet/results/intconst-2026-11-22.md)): an integer constant an element of
     ℤ, folded exactly at every size, a point its constant; ~~a constant the host's own~~ done
     (ADR 0157, hamza 2026-11-22: "go with a for windows and the hosts",
     [hostconst](gauntlet/results/hostconst-2026-11-23.md)): a loop over 2¹⁰⁰ 3.5× faster on windows;
     ~~the book's finding 121~~ done (ADR 0158, hamza 2026-11-23: "record it and build it now",
     [lamclaim](gauntlet/results/lamclaim-2026-11-23.md)): a claim on an anonymous λ, decided by
     ADR 0051 and j.md and refused by a stopgap since 2026-10-16, is a definition's, by λ-lifting;
     ~~a binder of `+`~~ done (ADR 0159, hamza 2026-11-23: "yes, build it now",
     [nobinder](gauntlet/results/nobinder-2026-11-23.md)): a binder of a symbol of Σ_L refused, the
     module rule's law for binders; `fn(`if`)` had compiled to `return 7`;
     ~~Σ_L audited~~ done (ADR 0160, hamza 2026-11-23: "yes, go ahead",
     [sigma](gauntlet/results/sigma-2026-11-23.md)): `and`, `or`, `not`, `cond` interpreted by
     nothing, removed; a kept call opaque to the refinement layer;
     ~~a square is one operand twice~~ done (ADR 0110, hamza 2026-11-23: "go ahead",
     [square](gauntlet/results/square-2026-11-23.md)): x·x on [lo, hi] is [m², M²] in the IR's
     intervals; the decisions' open items are listed in [not-built.md](docs/decisions/not-built.md);
     ~~a program's name kept from the target's realization~~ done (ADR 0161, hamza 2026-11-23: "Go
     ahead always mathematical and algebraic", [apart](gauntlet/results/apart-2026-11-23.md)): a
     program and its target are a colimit over Σ_L, a definition spelled like a representation
     operator a fresh symbol, a bare use of one not bound, `decimal` a prelude name;
     ~~a local named `fn`~~ done (ADR 0064, [localfn](gauntlet/results/localfn-2026-11-23.md)):
     the block's binding `f = fn(x̄) H { e }`, with f not free in it;
     ~~a case's patterns~~ done (ADR 0162, hamza 2026-11-23: "go ahead. always mathematical and
     algebraic", [patterns](gauntlet/results/patterns-2026-11-23.md)): a pattern a subset, the arms
     a partition, `_`, a literal, `x ∈ S`, a guard; the last arm no test, its coverage proven;
     ~~a tuple pattern~~ done (ADR 0162 item 7, [tuples](gauntlet/results/tuples-2026-11-24.md)): a
     product of patterns; ~~a tag in a tag's or a tuple's pattern~~ done (ADR 0162 item 8,
     [nested](gauntlet/results/nested-2026-11-24.md)): the arms decided by Maranget's usefulness, a value
     no arm matches named;
1. **the logic, stages 1–3** (ADR 0145, decided L1–L7), each stage a program first and its book
   chapter:
   - ~~a research note~~ done ([logic-research.md](docs/logic-research.md));
   - ~~formulas and `assert`~~ done ([logic2](gauntlet/results/logic2-2026-11-20.md)): `∀ x ∈ S : φ`,
     `∃`, `⇒`, `⇔` and `assert`, decided by polarity (Skolem constants, Cooper's elimination) and the
     Omega test, divisions by constants exact; a definition's `ensure` relating its result to its
     parameters decided (`clamp`); the Gregorian leap year and Bloch's midpoint;
   - ~~the array property fragment~~ done ([logic3](gauntlet/results/logic3-2026-11-20.md)): a ∀
     in Γ instantiated over the index set (Theorem A), reads congruent, DPLL's search over the
     Omega test with Pugh's parallel rows; a formula invariant by Hoare's rule; a sorted table's
     ends, a table's maximum, binary search; L5, a host's `ensure` a formula believed with its
     sentence (`host-ensures-evidence.txt`), GetWindowTextA's text a C string, strnlen proven its
     count, on both windows triples;
2. **ADR 0136's struct forms** (hamza, 2026-11-24: "go ahead", TinyRetroPad's Open and Save As
   dialogs first): ~~a buffer field `= len(m)`~~ done ([tablefield](gauntlet/results/tablefield-2026-11-24.md)):
   a table field the call's copy, typed by its field, its length claimed in the C type and read
   back with it, the table the copy whatever the host leaves in the pointer; MENUITEMINFOA run on
   both triples, OPENFILENAMEA and GetOpenFileNameA/GetSaveFileNameA declared; ~~the filter~~ done
   (ADR 0163, [cstrings](gauntlet/results/cstrings-2026-11-24.md)): a list of C strings is a prefix
   code's concatenation, the field holds the list (`Array((String, String))`), each part
   `nulfree ∧ nonempty`, λ the second homomorphism into (𝔹, ∨), SHFileOperationA's `pFrom` run on
   both triples; ~~`Option(String)`~~ done (ADR 0164, [optfield](gauntlet/results/optfield-2026-11-24.md)):
   an Option at a pointer field a niche at NULL, the section written and a handle's retraction read,
   r ∘ s = id, `cmd.exe /c exit 3` through ShellExecuteExA's Options on both triples; ~~the handle
   fields~~ swept ([optsweep](gauntlet/results/optsweep-2026-11-24.md)): every struct's handle field
   an `Option(K)`, an `_In_` copy's section too, the retraction one value with a computed tag
   (a conditional of sums cost 13× the reduction); ~~TinyRetroPad's PickOpenFile and
   PickSaveFile in J~~ done (ADR 0165, [trpdialogs](gauntlet/results/trpdialogs-2026-11-24.md)):
   `examples/trp/dialogs.oro`, each dialog a function into 1 + Path, a cancel keeping the name
   TinyRetroPad's clears; a definition may take a sum, an entry point not; ~~a nested record
   by pointer `&f`~~ done ([byaddress](gauntlet/results/byaddress-2026-11-29.md)); ~~an inline array `f[N]`~~ done ([inlinearray](gauntlet/results/inlinearray-2026-11-29.md)); and **the memory model's decided parts**
   ([views-finish-research.md](docs/views-finish-research.md)):
   - ~~P3, a handle a host type~~ done ([handle](gauntlet/results/handle-2026-11-20.md), ADR 0146):
     `set HWND = host "HWND__*"`, `==` within a kind, a failed call's handle the declaration's
     `niche` (−1, NULL) of an `Option`, an `_In_opt_` handle an `Option` (held to the SDK's SAL);
     TinyRetroPad's save and load on both triples; a block's components given the strongest
     postcondition of its spine (finding 105); struct fields wait on ADR 0136's optional field;
   - ~~two segments of one buffer lent at once when proven disjoint~~ done ([segments](gauntlet/results/segments-2026-11-29.md)), wc's tail on Go with ADR 0190 item 1;
   - ~~P4, a pointer the host keeps, the mode `kept`~~ done ([trpfind](gauntlet/results/trpfind-2026-11-30.md), [keptstruct](gauntlet/results/keptstruct-2026-11-30.md));
   with TinyRetroPad's modules;
2′. **the windows toolchain, LLVM's alone** (hamza, 2026-11-24: "I agree, to both the link and
   dropping the sdk library, so a user will not need to download the sdk to compile windows
   programs. we can still use for the work because we need to cover the entire windows api
   eventually, and having the sdk on the machine helps I suppose. add to the plan."), an ADR
   amending ADR 0122's toolchain, in two steps:
   - ~~**`lld-link` for MSVC's `link`**~~ done (ADR 0167,
     [lldlink](gauntlet/results/lldlink-2026-11-24.md)): the toolchain a function of the triple, no
     environment entered; a build's script 1.8–2.0 s → 0.12–0.25 s, every program's output the same,
     the manifest embedded; the SDK's `um\x64` or `um\x86` its library path until the next step;
   - ~~**the import libraries from the program's own declarations**~~ done (ADR 0169,
     [implib](gauntlet/results/implib-2026-11-25.md)): each declaration states its
     DLL and its symbol (stdcall's `@N` on i686), so a `.def` per DLL and `llvm-dlltool` make the
     import library the link reads, and compiling a windows program needs only LLVM. The SDK
     stays on the development machine for the work: the layout checks against clang, the
     declarations checked against their prototypes, and the surveys toward the whole Windows API.
     The gauntlet's hand-written C references keep MSVC's C runtime, the comparison's own;
3. **T1-4, a buffer written in a λ under an ordered host**: designed, a borrow through the call
   returning the buffer's next version (callbacks-written §"Not built"); a research note, then the
   build, the program counting sort. The note written
   ([callbacks-buffer-research.md](docs/callbacks-buffer-research.md), 2026-11-25): the state passed
   on the IR, the region's buffer parameter and the call's successor (Schmidt's single-threading, a
   buffer its own location); five steps, the first a finding (a table's element set at a parameter
   no fact at an index obligation); decisions 1–5 for hamza. Approved (hamza, 2026-11-25: "go
   ahead"), decisions 1–3 as recommended: ~~step 1, a table's set a formula~~ done
   ([tableset](gauntlet/results/tableset-2026-11-25.md)), with a dropped value keeping its marks;
   ~~finding 135, a table's set owed at a call~~ done (ADR 0170,
   [elemclaim](gauntlet/results/elemclaim-2026-11-25.md)); ~~step 2, ADR 0144 for a buffer~~ done
   ([eachbuf](gauntlet/results/eachbuf-2026-11-25.md)): `examples/callbacks/csort.oro`, finding 137
   on windows' `build` open; ~~step 3, a buffer only read under any host~~ done
   ([bufread](gauntlet/results/bufread-2026-11-25.md)); ~~step 4, B, a buffer written in a λ
   under an `ordered` host~~ done (ADR 0171, [lendbuf](gauntlet/results/lendbuf-2026-11-25.md)):
   the call a borrow of its lending variant F#lend, b′ the region's fixpoint, a host cell beside it
   the product state B × C, on every target; ~~step 5, the count and the domain~~ done (ADR 0172,
   [over](gauntlet/results/over-2026-11-25.md)): the algebra's one promise for the note's two
   markers, `f ∈ Q over a`, the host a fold over a prefix of a, so the λ's parameter has a's set
   and its activations are at most len(a), a count (a buffer's or a cell's) B − 1 when read; the
   histogram and EqualFunc's count without a guard; finding 139, a wrong answer, fixed with it;
4. **the logic, stages 4–6**: congruence closure and the combination, with a comparator's law
   through a host's sort, one answer on every target; `spec` and recursive `lemma` (L3, L4), with a
   table's sum proven by induction; `-checked` running a bounded ∀ as a loop (L6). Stage 4's note
   written ([sort-research.md](docs/sort-research.md), 2026-11-25, hamza: "Go ahead"): a
   comparator's law is a Presburger sentence over the λ's body, decided by what is built; a key
   comparator obeys it over atoms (the pullback of an order), so congruence closure has no program,
   Ackermann's reduction already on reads; one answer is the sort's (a total order factors through
   the bag, a preorder needs a stable sort; Go's `SortFunc` moved 34 of 40 ties), and the
   language's own stable merge sort is one function everywhere and the fastest stable comparator
   sort measured on all three hosts (1.7–2.9×), the law its `ensure`'s premise; decisions 1–5
   approved (hamza, 2026-11-25: "Agreed", ADR 0173). ~~step 1, `lib/sort.oro`~~ done
   ([sortby](gauntlet/results/sortby-2026-11-25.md)): `sort.by(t, c)` stable on every target, a
   table of any length, freq's own sort replaced; a guard's other side unfolded in `relate`, a
   difference compared with 0 its terms compared. The law owed at a call would refuse freq (its
   `wcmp` is a loop, its law needs induction), so the `ensure` comes next with the law its premise
   (hamza, 2026-11-25: "Go ahead"), then the plain sort by proof, then `Preorder(S)` named once the
   algebra of sorts is built. The `ensure`'s note written ([sorted-research.md](docs/sorted-research.md)):
   the theorem once in the theory of a total preorder, c uninterpreted, the law the interface a call
   owes; stage 4's procedure its program after all (congruence, the axioms instantiated at the
   ground terms where the extension is local, owed as a proof); a buffer's invariant through its
   stores (McCarthy); the runs at multiples of w outside Presburger, a ghost table erased by ε;
   decisions 1–4 for hamza. The words audit's second pass (hamza, 2026-11-25: "Agreed to all"),
   built: `cdecl`, `jump` withdrawn (ADR 0174, `underlying` in use); `over` reversed to j.md §2.4's
   arrow, `elems(a)` and `calls 0..len(a)` (ADR 0175); a rule at a host's argument its extension and
   a claim read modulo its folding (ADR 0176, pe on windows compiles); a table of ASCII valid UTF-8
   ([asciiv](gauntlet/results/asciiv-2026-11-25.md)), the word `ascii` kept until a host's table
   parameter takes a narrower element set and a segment reaches a pure host as a view; no `ghost`,
   dead-buffer elimination with the merge's run table; `set` aliases with typevalues' step 2. The
   `ensure`'s decisions approved (hamza, 2026-11-25: "I agree in principle", ADR 0177);
   ~~item 3, an invariant over a buffer the loop writes~~ done ([bufinv](gauntlet/results/bufinv-2026-11-25.md)):
   its version at the head, McCarthy's read over write, a product's congruence, a claim at the
   loop's exits through the buffer's scope; ~~the locality proof~~ (sorted-research §3.1: the laws
   instantiated at every triple of c's arguments, Ψ-local; at the terms present, not) and ~~the
   procedure~~ done (ADR 0178, [puresym](gauntlet/results/puresym-2026-11-25.md)): a parameter's set
   an arrow, `c ∈ fn(u ∈ S, v ∈ S) (R) pure`, its codomain a `where` sentence, a pure one a function
   symbol of the logic (congruence, instances at its arguments, its lets ground equations), a call
   owing its argument's purity; max3 proven once from (A) and (T); ~~a sorted copy proven once~~
   ([sortedcopy](gauntlet/results/sortedcopy-2026-11-26.md)): two sorts in the hierarchy's order,
   purification, Hoare's procedure rule (an instance owes the `where`, its body's claims proven);
   the merge refused (sorted-research §3.2): (T)'s instances pass the budget (|V|³ to 17,576), and
   a total preorder is ρ's pullback of ℤ's order, c(s, t) ⋈ 0 read as ρ(s) ⋈ ρ(t) with no law
   instantiated. hamza (2026-11-26): "Preorder(S) named"; the note written
   ([preorder-research.md](docs/preorder-research.md)): the rank keyed on the proof φ ⊨ T≲, the
   name the program's abbreviation; a separation over an arrow, `set F(x̄) = e` (j.md, specified),
   `lib/order.oro`; decisions 1–3 for hamza; then the run table (item 4), binary search. ~~finding 140, a valid assertion refused after a proven one~~ fixed on the way
   ([factors](gauntlet/results/factors-2026-11-25.md)): Γ ∧ ¬φ decided factor by factor;
5. **TinyRetroPad's body in J** (the 11-18 plan's item 1), module by module; then
   ~~`lib/num/u128.oro` in the language's own operations~~ done ([u128lang](gauntlet/results/u128lang-2026-12-13.md));
6. ~~**a table of integers of any size, a research note first**~~ done but on windows (ADR 0189, [ztable](gauntlet/results/ztable-2026-11-30.md)) (hamza, 2026-11-22: "put the
   research note on the plan", the book's finding 119): `Array(Int)` is [0, n) → ℤ, and
   integers.md §1a makes a table's element and a map's value words by storage, so a store is a sink
   whatever its set and the tour's `prefix_sums` is refused; by ADR 0150 an element's
   representation is ρ of the elements' facts, the word where proven, the host's array of big
   integers on Go, the JVM and JavaScript, and on windows a table of K(ℕ\*) numerals, a table
   inside a table (R1's storage, its release per element by W11), the decision for hamza; maps'
   values under the same rule; spec, conformance case and the tour's §1.8 with it.

Done of "Build all 5" (2026-11-20): findings 100 and 101
([findings](gauntlet/results/findings-2026-11-20.md)); Win32's enumerator pages
([win32evidence](gauntlet/results/win32evidence-2026-11-20.md): none promises an order, all the
middle strength).

Before it, **the 11-18 plan (assessment-2026-11-18 §5), approved** (hamza, 2026-11-19:
"assessment's plan approved"):
1. TinyRetroPad's body in J, module by module, the window procedure last;
2. the callback decisions: tier 2's taken and built (ADR 0133); tier 1's to discuss with hamza;
3. ~~the capacity facts~~ done: mapvalue's refusals prove on HEAD as reconstructed
   (probes-2026-11-19), and the refusing program, a map read and then stored to, builds
   ([findings-2026-11-20](gauntlet/results/findings-2026-11-20.md));
4. ~~a timeout on every program a build test runs~~ done ([timeouts](gauntlet/results/timeouts-2026-11-19.md));
5. CLAUDE.md as state again;
6. the words audit: first pass done ([words-audit.md](docs/words-audit.md)); `inout` kept and
   `cell(T)` to be refused (ADR 0135); `jump`, `underlying`, `cdecl` kept for now (hamza).

~~**Ahead of the list below, the book's findings 100 and 101**~~ done
([findings-2026-11-20](gauntlet/results/findings-2026-11-20.md)), on every target: a map read and
then stored to (Collatz memoized, Two Sum), the 11-18 plan's item 3's refusing program; a literal
table of tuples (the shoelace formula) and of tables (Lo Shu) read at an unknown index. A table of
tables made by a rule, received or built stays storage's "a table inside a table".

**`Int` is ℤ at an entry point too, built** (ADR 0147, hamza 2026-11-20: "1. yes 2. decimal",
[intboundary](gauntlet/results/intboundary-2026-11-21.md)): an export's `Int` ρ of its set and
`where` (bounds by constants, by a table's length, through another parameter), the host's integer
of any size where unbounded, windows refusing one; a result declared `Int` demands each yield
leaving S; a host's word its module's `Word`; one rendering, `decimal`, `io.print_int` over ℤ; a
table's element and a map's value words by storage. **The midpoint, finding 108, built** (ADR 0148,
hamza 2026-11-21: "yes, I agree", [midpoint](gauntlet/results/midpoint-2026-11-21.md)): a program
asks, and can on every target (`sum ∈ Int = lo + hi`; a helper by a set above the word); since
ADR 0150 nothing needs to ask, a helper's `(Int)` and the bare `(lo + hi) / 2` computed in the
double word on every target (finding 116, dissolved); Bloch's
`lo + (hi - lo) / 2` under `where lo <= hi` proven in the words, a `where` a zone entry and a
repeated atom decided by the Omega test (Moore: the box is exact on independent atoms); the note's
§7 whole, silent exactness, not taken there (ADR 0150 took it the same day, reported). Not built: a map read with a key of any size (finding 111,
waiting on a trigger).
A definition's claim reported inside its body (finding 110) is decided at the call since ADR 0154.

**Decided and to be built** (hamza, 2026-11-19; its items 1 and 3 are "Build all 5"'s 3 and 4), in this order (the first list's items 1–4, 6, 7 built:
ADR 0135, 0139, the pairs, windows32's tier, 0138, 0137; ADR 0140 and 0141 built since):
1. **the memory model finished** (ADR 0084, [views-finish-research.md](docs/views-finish-research.md)):
   - P5, SendMessageA's members, built (ADR 0141);
   - P3, handles, built (ADR 0146);
   - ~~two segments of one buffer lent at once when proven disjoint~~ done ([segments](gauntlet/results/segments-2026-11-29.md)), wc's tail on Go with ADR 0190 item 1;
   - ~~P4, a pointer the host keeps, the mode `kept`~~ done ([trpfind](gauntlet/results/trpfind-2026-11-30.md), [keptstruct](gauntlet/results/keptstruct-2026-11-30.md));
2. ~~**`lib/num/u128.oro` in the language's own operations**~~ done ([u128lang](gauntlet/results/u128lang-2026-12-13.md)): digit by digit, each intermediate the double word's, on
   every target; ℤ ⇀ U built, and the two-digit lemma at a remainder by the divisor;
3. **ADR 0136's struct forms**, with TinyRetroPad's modules (plan item 1).

**To discuss with hamza**: a dialog as a value (217, agreed, its surface first). Agreed and to be built ([set-aside-2026-12-01.md](docs/set-aside-2026-12-01.md)): a file search as a scope and the global heap the target's (219, 220), FindTextEx's zero the target's (218); not now, a window of any class (222). A message's lParam is built (ADR 0200), and the kinds of a window's class, a search and a block of memory (ADR 0201). Every earlier decision was answered on 2026-11-29, ADR 0189–0195 and the table at the
head of [set-aside-2026-11-28.md](docs/set-aside-2026-11-28.md); what waits for a program is "Waiting on a trigger". The
order of what they leave to build is the assessment's, derived again that day.

**Decided, nothing to build**: D6 stays at the symbols LLVM calls (ADR 0123), a per-site `divl`
where a divisor is proven below 2³² an optimization when a measurement asks (hamza, "agree");
ADR 0133's late message runs on the state the scope left, by derivation (the host keeps the code
until unregistered, pointers-research §2.4).

The 11-17 plan (its §5), approved by hamza 2026-11-17 ("Go with the proposed plan"), ended with
items 1–5 done and item 6 in progress:
1. ~~**a compile that does not end is a refusal**~~ done, its premise reversed
   ([noend](gauntlet/results/noend-2026-11-17.md)): every loop of the compile has a measure, so it
   ends; the 20 minutes were windows32's `div` undecided and inlined (P4, right for the program).
   ADR 0035's "checked once" is now a check: every called K(ℕ\*) instance decided on every target it
   serves (`TestTheLibraryIsDecidedOnEveryTargetItServes`); refusing the program and bounding the
   work join ADR 0102's "Why not";
2. ~~**φ's `!range` on a load**, then D4's `divl`~~ measured, not built
   ([rangeload](gauntlet/results/rangeload-2026-11-17.md)): LLVM 23's i686 backend ignores `!range`
   and `range` for an i64's high half and reads `zext`/`and`; the representation form (`load i32`,
   one `mull`, D5's) buys 4% on 20000!, whose product alone is 8.3× Go/386. The cause is outside the
   multiply, owed to a measurement (allocation per step the candidate); `divl` a few percent, waiting;
— *added at hamza's word, ahead of item 3* ("Measure the allocation first", then "Build both fixes
   first"): ~~the allocation measured~~ ([alloc](gauntlet/results/alloc-2026-11-17.md): 20,000
   zeroed allocations and 50,921 page faults on windows32's 20000!); ~~the written prefix with a
   tail~~ ([filltail](gauntlet/results/filltail-2026-11-17.md), ADR 0097's proof extended);
   ~~a dead region across a call~~ ([reusecall](gauntlet/results/reusecall-2026-11-17.md), ADR
   0125): 22 allocations where there were 20,000;
3. ~~**D1 by header (W1) with TinyRetroPad 6c**~~ done
   ([tinyretropad](gauntlet/results/tinyretropad-2026-11-17.md),
   [byheader](gauntlet/results/byheader-2026-11-17.md), ADR 0126): of the 67 imports 47 are
   reachable, declared by header (61 declarations in 14 headers with kernel32's), each checked
   against its prototype and 17 called by a program on both triples; a data model is basetsd.h's
   four pointer-width names, and a C integer's set its type's whole value set (SIZE_T U₆₄ on LLP64);
   the other 20 are 6d's walls;
4. ~~**D5, i32 scalars**~~ done ([d5](gauntlet/results/d5-2026-11-17.md), ADR 0127): on windows32 a
   value proven in S₃₂ is an i32, ρ₃₂ read off IR_P's range by the printer, an operation at 32 bits
   where exact; every program measured 0.59–0.88×, the loop at the hand form's speed; x86-64 measured
   and not declared (the gauntlet's JSON 1.04–1.06×);
5. ~~**φ's remaining kinds**~~ measured, not built ([phi5](gauntlet/results/phi5-2026-11-17.md)):
   `memory(…)` is the join LLVM's `function-attrs` computes itself (26 of the 27 functions our
   proofs could speak for), `willreturn` from SCT reaches only exports with no caller in their
   module, `noundef` changes 3 of 105 files, neutral; kernel32's effects stated, neutral too. Each
   kind's theorem is kept for its trigger (a module boundary, LTO, a freeze that costs);
6. **TinyRetroPad 6d**: its walls, spec first, an ADR each (the window procedure: callbacks tier 2;
   its structs: records laid out by the data layout). Records decided
   ([records-research.md](docs/records-research.md), ADR 0128, hamza: "the whole record, and yes to
   r with {}"), being built. Step 1, the record in the language, built
   ([records](gauntlet/results/records-2026-11-17.md)): five cases on four targets, nested records
   and an export's record parameter, a buffer of records or tuples written in program order, and a
   record or tuple as a map's value ([mapvalue](gauntlet/results/mapvalue-2026-11-18.md): Go a
   struct, the JVM a record, JavaScript an array, windows n cells of a slot of 2 + n). Step 2a, the host
   struct ([structs](gauntlet/results/structs-2026-11-17.md)): `set RECT = record { … }` and `repr RECT c(…)` in its
   header, the layout Theorem L's fold checked against clang on both triples, a struct a host's
   cell, GetClientRect and GetLocalTime run on both; 2b built: determined fields (`= size`, `= 0`),
   the model's `pack(ILP32 : 1)`, `_In_` structs and C string fields, GlobalMemoryStatusEx,
   PrintDlgA and RegisterClassA run on both; a scalar `var` cell at a host's cell of a range, claimed
   in it ([vcell](gauntlet/results/vcell-2026-11-18.md)); a struct by value, the bare set as its
   prototype writes it and the call's `ref(x)` its const T* (ADR 0129, 0130,
   [sbv](gauntlet/results/sbv-2026-11-18.md), [ref](gauntlet/results/ref-2026-11-18.md), PtInRect
   on both); an `_Out_` a result and a (pointer, count) one segment, every C call written as C
   writes it (ADR 0131, 0132, [ccall](gauntlet/results/ccall-2026-11-18.md)); a buffer field with
   `= len(m)` (the nested record by pointer built, byaddress-2026-11-29). **The window procedure built** (ADR 0133, hamza's
   decisions on [callbacks-sketches.md](docs/callbacks-sketches.md) Part 1): WNDPROC a named claim
   with its C signature, the λ at WNDCLASSA's field lifted behind a wrapper at that convention
   ([cbfield](gauntlet/results/cbfield-2026-11-19.md)); MSG and the message loop
   ([msgloop](gauntlet/results/msgloop-2026-11-19.md)); its state a `var` cell the λ captures and
   passes to a step's `s ∈ S inout`, the cell its static slot, Theorem T's global
   ([slot](gauntlet/results/slot-2026-11-19.md)), `examples/native/wndproc-win.oro` running a loop on
   both triples. A message after the cell's scope runs on the state it left, by derivation. Tier 1 researched ([callbacks-tier1-research.md](docs/callbacks-tier1-research.md)):
   a callback applied only during the call (105 of Go's 150) a region of the call, read as a loop
   whose trip count is the host's; its markers a usage in 𝕌 and an order, an unordered body pure
   (Theorem D); closure conversion into Win32's context word (291 of 349) or a slot; its 2.1 taken
   (L), the other five to be discussed. `wsprintfA` is no wall (two integer renderings, ADR 0095).

**Done in the 11-16 plan** (assessment-2026-11-17 §1): the book's wrong answers and faults
(ADR 0119–0121), j.md's two promises, two checks, the claims finding, CLAUDE.md as state; the
second triple to its arithmetic (ADR 0122–0124: [windows32](gauntlet/results/windows32-2026-11-17.md),
[d6](gauntlet/results/d6-2026-11-17.md), [d2](gauntlet/results/d2-2026-11-17.md); 72 of 74 on
i686); φ's four kinds (`range`, `samesign`, `nonnull`/`dereferenceable`/`align`, `noalias`),
neutral where measured. **Settled 2026-11-19**: windows32 second tier, D6 at the symbols, `urem` by a
constant as ADR 0138.

**A wrong answer, wherever found, goes ahead of the plan** (assessment-2026-11-16 §3.4), and the
book's findings index (`docs/book/README.md`) is read at each item's end. Found so:
~~80/81, a false claim accepted~~ done ([claims](gauntlet/results/claims-2026-11-16.md)).
~~93, `-checked` not trapping~~ done ([checked](gauntlet/results/checked-2026-11-18.md)): wider than
JavaScript (an unproven `<<` unchecked on Go and the JVM too); under `-checked` every operation is
proven, trapped or closed on the word (Lemma C), or the program is refused.
~~the JVM's `os.ReadAt` reporting a missing file as `other`~~ done, found by `cmp`
([cmpprog](gauntlet/results/cmpprog-2026-11-19.md)): it reads through `FileChannel`, whose `open`
throws `java.nio.file`'s exceptions, as the kinds read.
~~windows' `print_int` printing the low 20 digits of a value above the words~~ fail-stop
([print](gauntlet/results/print-2026-11-19.md)): 25! printed 10043330985984000000; the body's 20-digit
field now stops the program with its reason; total on ℤ since U₆₄ ↪ ℤ (2026-12-04).
~~a λ bound to a name writing a cell~~ refused
([callbacks-derivation](gauntlet/results/callbacks-derivation-2026-11-20.md)):
`add = fn(x) { n := n + x }; add(1); add(2)` printed n as 0, and `get = fn() { n }` a stale value;
the state translation's let kept a λ argument for β without local.md §3's check.
~~JavaScript printing a constant between its word and `int64` rounded~~ done
([intconst](gauntlet/results/intconst-2026-11-22.md), ADR 0156): `io.print_int(4611686018427387904)`
printed 4611686018427388000; a constant outside S is supply, held exactly where a call or the
result reads it. ~~JavaScript's literal table past its word read rounded~~ refused
([hostconst](gauntlet/results/hostconst-2026-11-23.md)): `[9223372036854775807, …]` was Numbers. ~~a binder of a language name capturing its construct~~ refused
([nobinder](gauntlet/results/nobinder-2026-11-23.md)): `fn(`if`) { if c { 1 } else { 2 } }(fn(x, a, b) { 7 })`
compiled to `return 7` whatever c was. ~~a kept definition read as the target's operation~~ fixed
([sigma](gauntlet/results/sigma-2026-11-23.md)): `fn lt(a, b) { a > b }` kept on windows was read as
`<`, and a table read it guarded compiled and read past the table's end. ~~a definition captured by
a representation operator~~ fixed ([apart](gauntlet/results/apart-2026-11-23.md), ADR 0161):
`fn big_of(x) { x + 1 }` then `decimal(big_of(5))` printed 5 on Go, and a kept `big_mod` crashed windows' limb pass.
~~a tag inside a tag's pattern read as a binder~~ refused ([patterns](gauntlet/results/patterns-2026-11-23.md), ADR 0162):
`'full('a)` matched `'full('b)`. ~~a dropped argument taking its marks~~ fixed ([tableset](gauntlet/results/tableset-2026-11-25.md)):
`fn g(x ∈ 0..15) { 0 }` accepted g(20), and `array { 0 : k ∈ 0..15 }` read at 20 compiled to 0.
~~a table's element set unowed at a call~~ fixed ([elemclaim](gauntlet/results/elemclaim-2026-11-25.md), ADR
0170): `fn g(t ∈ Array(0..9))` accepted `g(array { 3, 10 })`. ~~an unread call whose λ writes a cell
dropped~~ fixed ([over](gauntlet/results/over-2026-11-25.md), the book's finding 139): `same =
slices.EqualFunc(a, b, fn(x, y) { k := k + 1; x == y })`, `same` unread, printed k as 0 on Go and
JavaScript's `every` likewise, since callbacks-written; a λ's latent effect is its call's.
~~Go's checked product~~ fixed ([templates](gauntlet/results/templates-2026-11-26.md)): (−1)·(−2⁶³)
under `-checked` printed −2⁶³, the template's `t/a != b` blind at Go's −2⁶³ / −1. ~~a definition's false
claim on a rounding accepted~~ fixed ([numberclaim](gauntlet/results/numberclaim-2026-11-29.md)): `fn tax(cents ∈ 0..10^12)
(0..5) { round(Int, cents * 0.08) }` printed 800000000, the claim decided before the numbers are integers, where a
rounding had no rule and its fact was the unset [0, 0]. ~~the decision
reading `a ∧ (c ∨ y)` failing as ¬a~~ fixed (ADR 0183, [disjuncts](gauntlet/results/disjuncts-2026-11-27.md)):
`m > 0 && (x < 10 || x > 20) -> …; m == 1 -> { t[0] := 1000 }` printed 232 on windows and −24 on
the JVM; an arm's value is its yield, a condition the join of its disjuncts (the zone's
differences among them), the enclosing lossy conditions applied again (Granger), and a proven
invariant assumed at its loop's head, so the 12 programs that leaned on the misreading (`repair`,
Go's `os/wc`) are proven by their stated invariants. ~~a write through a mode lost~~
refused ([modes](gauntlet/results/modes-2026-11-29.md)): `both(n, n)` on two `inout` parameters kept one write, a definition
with a mode bound or handed on wrote to a copy, a λ writing a cell at a call that lends a place was dropped; a mode is
read at a call, by the name of what is called, and what a call is lent it owns. ~~a map keyed by strings~~ refused, then built (mapstrings-2026-11-30)
([mapkey](gauntlet/results/mapkey-2026-11-29.md)): JavaScript's `{}` answered for `toString`; `MapKeyOK` had said so and
nothing called it. ~~a variant read as another~~
refused (ADR 0196, [tagset](gauntlet/results/tagset-2026-11-29.md)): a tag was its place, so `f('x(5))` of a program's own
`'y ∪ 'x(Int)` at `f(o ∈ Option(Int))` printed 7, since variants were built. ~~a double of an integer a BigInt on JavaScript~~ fixed
([pastword](gauntlet/results/pastword-2026-11-29.md)): `js.fint`'s set passed the word by a point, so 1 ÷ 1 == 1 was false.
~~a read printed after the store that follows it~~ fixed ([readorder](gauntlet/results/readorder-2026-11-30.md)): on
JavaScript `x = t[0] + t[1]; t[0] := t[1]; t[1] := x` read `t[0]` after its store. ~~a map's length read after the inserts
that follow it~~ fixed (the same), on every target: W7 exempted every `len`, true of a table's. ~~a premise assumed and never owed~~ refused (ADR 0197,
[setclaims](gauntlet/results/setclaims-2026-11-30.md)): a parameter in the whole word, a lent buffer's and a map's set, unchecked
at the call, made an `ensure` a false fact, and a read past a table's end compiled. ~~a length taken from one
arm where the other's is unknown~~ fixed (the same): `if c { a } else { strings.Fields(s) }` had `len(a)`. ~~a record reading its
next version's field~~ fixed ([openapart](gauntlet/results/openapart-2026-12-01.md), found asking where else the law a random program broke was not kept): a rule opened a binder by its hint where its body
mentioned that name, and a block's `p.y` was the new `p.x` squared, since records were built. ~~two facts'
constants added and wrapped~~ fixed ([exactcomb](gauntlet/results/exactcomb-2026-12-01.md)): `t[k]` at a window message's answer compiled,
`k <= 2^63-1` beside `-32 <= 0` read as `k <= -2^63+31`. ~~a C struct's
field claimed by nothing~~ fixed ([structleaf](gauntlet/results/structleaf-2026-12-01.md)): 2^32 + 1 at a POINT's LONG was 1, since structs
were built. ~~what a value's own call wrote in a record lost~~ fixed ([putorder](gauntlet/results/putorder-2026-12-01.md)): `s.a := bump(s)` put
the old `s.b` back, `s.a, s.b := 1, 2` left `s.a`, `i, b[i] := 2, 8` wrote `b[2]`, on every target, since records and concurrent writes were built. ~~a table of products' elements owed at no call~~
refused ([prodelems](gauntlet/results/prodelems-2026-12-01.md)): `f(t ∈ Array((0..9, 0..9))) (r ∈ 0..9)` of a table of others was believed in 0..9, and a
read past a table's end compiled. ~~an address made by a program~~ refused
([noaddress](gauntlet/results/noaddress-2026-12-01.md)): `str.at(1234567)` was a String, `HeapFree` twice of a block corrupted the heap, a
window procedure read memory at its `lParam`, since the LLVM layer; the set `ptr` is abstract outside a target's own layers (ADR 0084 item 3).
~~a claim on what a body does not read, past the word~~ refused ([tails](gauntlet/results/tails-2026-12-01.md), finding 224): `f(n ∈ 0..2^64-1)
ensure r <= n`, n unread, owed nothing of x ∈ -5..5, and `t[x]` after `f(x)` compiled, since 11-16; a parameter only an invariant or a ∀ read owed nothing either.
~~an effect at a loop's exit dropped~~ fixed ([effects](gauntlet/results/effects-2026-12-01.md), finding 227): `{ o := 2; ignore(io.print_int(n)); () }` at an exit printed
nothing where o alone is read after. ~~both arms of a tuple pattern's conditional written~~ fixed (the same, 229): `(a, b) = if c { o := 2; (7, 2) } else { (1, 2) }` wrote o whatever c was,
on every target, since cells.
~~a call of a function not yet known dropped~~ fixed ([latent](gauntlet/results/latent-2026-12-01.md), finding 235): `rep(fn(w) { ignore(io.print_int(w)) })` printed nothing,
since effects. ~~a definition's local read for a cell~~ fixed (the same, 234): a definition applied to a λ that reads a cell of one of its locals' name.
~~an operation in a conditional's arm printed by its default form~~ fixed ([exprform](gauntlet/results/exprform-2026-12-12.md)):
on JavaScript `x = if a > b { a & b } else { 7 }; x + b` at (2^32 − 1, 2^32 − 2) answered 2^32 less, the chosen form read where a statement is
printed and not where an expression is, since 2026-10-27; a product fused under `mod 2^32` likewise rounded.
~~a variant's payload's set owed at no call~~ refused (ADR 0227, [sumclaims](gauntlet/results/sumclaims-2026-12-12.md)): `t[g(result.'ok(n))]` at
g(r ∈ result.Result(0..3, Int)) read past t's end, an `Option` alone owed. ~~a tag taken by a variable of its name~~ fixed (the same): `fn pick(blue ∈ C) (C)
{ 'blue }` gave back its argument, since the surface had tags.
~~a row of a table of tables read at another width than it was stored~~ fixed ([nested](gauntlet/results/nested-2026-12-12.md)): on windows
`t = alloc(array { array { b[3 * r + c] : c ∈ 0..2 } : r ∈ 0..2 })` of bytes was read eight bytes a cell, since a rule's table was a value; the verifier checks it now.
Random terms of ADR 0082's operations with an exact oracle since ([randombits](gauntlet/results/randombits-2026-12-12.md)): 2,516 terms on JavaScript, 1,008 on Go and windows, no wrong answer; a Go program that did not build and four refusals fixed.
~~a file beside a program read as the target's own module~~ fixed ([ownlib](gauntlet/results/ownlib-2026-12-12.md)): beside an `eq.oro` two tables that differ were `==` on windows, and on
Go past the word, since a realization could be a library's term (2026-11-27).
~~a table's words freed while another table held them~~ fixed ([ownfill](gauntlet/results/ownfill-2026-12-12.md)): on windows `if c { alloc(array { t[3 - i] : i ∈ 0..3 }) } else { v }`, v a table of
words written, freed t's words at its death, since 2026-12-07; every way into a table is read now, and random tables of words run against Go.
~~a quotient by 2^32 of a word below 2^31 its dividend~~ fixed ([guards](gauntlet/results/guards-2026-12-13.md)): on JavaScript `m / 2^32` was `m >> 32`, which is m, a shift's count read modulo 32, since 2026-09.
~~a map literal's run-time key its name~~ fixed (the same): on JavaScript `map { n : 20 }` was `{v0: 20}`, read nowhere, since 2026-09-25.
~~a spec's equation believed past its sets~~ fixed ([sieve](gauntlet/results/sieve-2026-12-13.md)): `many(n, k) = many(n - k, k) + 1` at k = 0 proved `10 / k`
never divides by zero, since 2026-12-12. ~~an arm's claim lost~~ fixed (the same): `if c { assert x >= 0; x } else { assert x > 5; x }` was one arm, the second's claim owed by nobody, since 2026-12-05.
~~two elements of a rule's table equal~~ fixed ([rules](gauntlet/results/rules-2026-12-13.md)): `h = alloc(array { if a[i] > 5 { 1 } else { 0 } : … }); assert h[0] == h[1]` was proven, since 2026-12-01. ~~a loop's invariant of what is made after it~~ fixed (the same), found by false claims drawn at random: a 5 and a 7 proven equal.
and what a message's lParam is the address of, with what a program sends, asked of the logic (ADR 0200,
[lent](gauntlet/results/lent-2026-12-01.md)).

**Owed from finished steps** (each named in its result document):
- noaddress (ADR 0084 item 3): an `&x` struct argument inside a target's own definition (`cell(S) is required here`); a host `ensure` naming
  another module's operation through its import;
- segments (ADR 0084 item 6, 0070, 0191): a host function that writes two tables; a kept definition's table
  parameter as a read (a definition lent two written segments, a statement lending two buffers and a buffer read in the bounds it is lent by
  were asked 2026-12-12 and are built);
- claimfacts ([claimfacts](gauntlet/results/claimfacts-2026-11-29.md)): a claim on a result that is a variant; a cell's read in a definition decided alone
  is its set (`s := n; s + n` in 0..20 refused as 0..1010);
- sigmart (ADR 0194): a large inline array copied by text, a load and a store a word (a loop past a size); an import
  library written by the compiler instead of by `llvm-dlltool`, 49 ms a library; the differential's printing, each host's
  own call, so no case holds ℤ beside a double (pastword);
- window, unwritten, modes (ADR 0191): a result and a parameter of one name refused (`FindReaderIndex(self, r ∈ …) (r ∈ …)`
  printed broken Go); the prototypes' check of `const`, which the survey strips; a call that lends a place expanded where
  its λ writes a cell (ADR 0144), refused until then; a lent object (`json.Decoder.Buffered`); the 32 pure declarations
  given an object and answering a table read from their sources; `TestANarrowedLoopInitialiserIsCast` skips itself, its
  program having no wide local left;
- chapters (item 6): a guard chain's dead arm, ADR 0162 item 4 for guards (Dᵢ = Gᵢ ∧ ¬G₁ ∧ … empty,
  the Omega test's validity);
  ADR 0067's hexadecimal premise gone since ADR 0082;
- order (ADR 0187): `order/lex`'s laws, a lemma owed until stage 5, and freq's sort law after it; the
  JVM's string cell on ASCII (140 ns where the language's form is 39);
- eq (ADR 0186): an option read
  inside its map buffer's own scope is no product an eliminator takes apart (`case` too, HEAD's); the
  conformance suite run by nothing in `cmd/check`; tables and maps of tables, Δ of Δ;
- powers (ADR 0185): a one-sided constant `where` (n ≥ 0, a shift's count) read by the IR as a
  half-line, so a count from a literal table is decided; a definition's parameter set, proven at
  the call, assumed for the operations inside its inlined body (`p(n ∈ 0..15)` and its `^` still
  owing `ns[i] >= 0`); windows' fixed-limb result at a kept export through `decimal` (plain
  products alike, `pow-big` skipped);
- fragments (ADR 0184): the library layer read from the program's packages alone, so the walk touches
  only their folders (41 s for a program in a folder holding seven worktrees); the target is read once
  through `Library()` before the program, so it needs the layer built lazily or the `use` closure first;
- disjuncts (ADR 0183): a region the decision proves dead printed as `unreachable`, not as its code with
  ⊥ facts (a `long` and a cast on the JVM, no flags on LLVM); a `-timing` judgement of its compile time
  (1.08–1.39× serial on the programs measured);
- split53: every differential case opaque (`// opaque`, inputs unknown at compile time): the
  windows and JVM failures fixed (keptnum-2026-11-22, the four big cases opaque and `map-built`
  new); quotient-corner, sum-slots, record-map and tuple-map prove only at their literal inputs
  (the last two a built map's value facts); the default stays literal until they are settled;
  the split at 26.7 ns against its eight operations; ir/final.go's bit refusal reached by no
  program on JavaScript;
- sortclaim (ADR 0154): a term a message quotes shown reduced (finding 110's other half); a claim's
  copy that does not reduce or shape alone left to the body (a record read through a table rule); a
  claim reduced to a literal after it was made kept to the checker; `normalizeStep`'s frame within 8
  bytes of Ω's stack at `MaxDepth` (HEAD's too); a range by an alias (`c ∈ error`) no argument mark;
- keptnum (hamza, 2026-11-22: "put them on the list, we will get to them in time"): record-map
  and tuple-map opaque, a map built in a loop carrying its values' facts to a read (`r.x * 3 +
  r.y` proven only at the literal inputs); a kept numeral's facts at its call, its post's
  interval (stein's `gcd` and popcount's `ones` still inlined by P4, the numeral ⊤ at the
  caller); a kept definition's parameter above the word; `TestAnIdentityCoercionMovesItsTable`
  failing once under load (`lang.cat`'s `utf8_valid`, the obligation `emit.PlantCatValid`
  turns off, which `TestATermsHostWhereIsDecided` sets in the same process), not reproduced;
- pairsel (ADR 0151): a residue divided by a non-power of two; the ascriptions on K(ℕ\*), where
  stein's compile did not end with them; a planted fault for SCT's reading of `the` as the identity;
  pairentry: the choice at an entry point by cost (≈ 25 ns a call at the boundary, a one-operation
  export 2–3× a BigInt's); oneset (ADR 0152): each claim at its own set's width, stricter than the one
  set, a candidate;
- handle (ADR 0146): a struct's handle field as `Option(K)` (ADR 0136's optional field); the
  results' niches no program has met (GetStdHandle's two sentinels a two-point niche); Windows'
  pseudo-handles (HWND_TOPMOST); an `Option` and a code crossing a join point together blew the
  reduction's step limit (lib/os's `open`, eliminated at its introduction instead); the book's
  finding 107, a wrong argument refused first by the facts;
- logic3: a C string from Win32 into a `String`, the code page's
  decode (since ADR 0168 needed by no program: a buffer holding a 0 goes back to Windows as one); ~~reads over writes under a ∀ (an invariant over a buffer written in the loop)~~ (ADR 0177); a
  quantifier with several binders; a read and a literal table printed as J writes them (finding 104);
- callbacks (ADR 0133): a slot's facts between two reads; the words audit's full pass ([words-audit.md](docs/words-audit.md): `inout`, `jump`,
  `underlying`, `cdecl` for hamza);
- ccall: a local buffer lent to a host in a scope that ends in further host statements is refused
  as a function term (R1), older than ADR 0131; a segment with no derived variant refused by
  the borrow's arity, not by a message naming the segment;
- invariant: ~~an invariant over a buffer's elements~~ (ADR 0177), a cell's value;
- checks: the plant audit done (probes §3: four baselines, `PlantResultUnproven` witnessed by a hand-built
  instance, `PlantRecordLetWhole` witnessed by a record loop variable);
- capacity: presence facts, a borrowed map's capacity, an O(1) windows `len`; maprealize: the
  windows map 1.22× Go's (mapvalue's three refusals prove on HEAD as reconstructed, probes-2026-11-19,
  so they wait on a refusing program);
- store: the builder, K(ℕ\*)'s carrier as a set, the `abandon` arm in a borrowed buffer's code;
- strings (ADR 0117): ι_V as the identity, large string terms called as functions;
- P8 (ADR 0113): ~~a segment at a kept boundary (`pe`)~~ (pe on windows compiles since ADR 0176, its
  rule at a host's argument), affine templates, instances for U, per-call fallback; a rule inside a
  record's field at a C call (ADR 0176);
- u128: a constant above the word, unclaimed, under `-checked` reached Go's printer as an `int`
  (Lemma C's gap, no wrong answer); print: ~~an exit into ∅ under a tuple pattern refused by
  `CheckJoins`' arity rule~~ built (crashstore-2026-11-24: the crash its own component, the joined
  facts kept, `sum`'s `(0..200)` proven; tried 2026-11-19: with the exit's
  projection itself, `CheckJoins` accepts it and the joined values' facts are lost, `a + b` ⊤
  where a tuple exit in its place proves it; not built);
- bigbits (ADR 0082 above the word, [bigbits](gauntlet/results/bigbits-2026-11-19.md)): a kept definition returning a numeral typed as its table
  at the caller, so `decimal` of it inlines the program whole; a loop's counter bounded by its trip
  count in the body (`ones(1)`); the seven on the fixed limbs; a word mask on a host bignum
  (`y & 1` as `Bit(0)`); Stein's loops' termination on numerals.

**The standing goal** (hamza) is **the Go standard library, package by package, program first**: a
program in the language that needs a package, its algebra, and exactly the declarations it calls,
checked. When a package hits a wall that needs language work, stop, research it, design it.

**The standing measure** (hamza, 2026-11-10): **the windows implementation is faster than the Go
one**; while it is slower the gap is work owed. It is slower on every K(ℕ\*) program but three (fact
1.31×, fib(10⁵) 1.14× `math/big`; the 2,000-quotient program 0.79×, a numeral by a word 0.94×;
[radix-2026-11-15](gauntlet/results/radix-2026-11-15.md); popcount over 3^4900 … 3^4999 0.64×,
[bigbits](gauntlet/results/bigbits-2026-11-19.md)). Per operation ours is 4.2× Go's product
and 3.3× its square at 10,400 words, the leaf row 1.6× Go's assembly ([kernels-research.md](docs/kernels-research.md)
§7). **Decided** (hamza 2026-11-15): a target may name its CPU and features
(built, ADR 0142: `windows-v3`, the integer dot product 0.60–0.69× the baseline,
[cpu](gauntlet/results/cpu-2026-11-19.md)); a kernel is written in
the language, through LLVM IR, assembly only if a measurement still asks. **Postponed**, in order:
subtractive in-place Karatsuba with the threshold re-measured, the leaf as LLVM's wide product,
Toom-3, a subquadratic division at a node (Newton and Barrett, or Burnikel and Ziegler), printing's
remaining 5–6× against Go's `String`.

**Open from the 10-24 plan** ([assessment-2026-10-24](docs/assessment-2026-10-24.md) §5, the rest done):
- ~~**an `again` after a nested loop's join point**~~ done (ADR 0139,
  [joinlet](gauntlet/results/joinlet-2026-11-19.md)): nested `wc` 1.013× nested Go, where flat was 16%
  ([wc-2026-10-24](gauntlet/results/wc-2026-10-24.md));
- ~~**the Go library, program first**: `cmp`, two files compared chunk by chunk~~ done
  ([cmpprog](gauntlet/results/cmpprog-2026-11-19.md)), one output on four hosts;
- **the analysis grows only for a refusal a program names**, each rule's planted fault with it;
- ~~**the JVM's generated JSON tokenizer slows from 8 to 22.5 µs mid-run**~~ found
  ([jsontok-2026-11-19](gauntlet/results/jsontok-2026-11-19.md)): the process's age, the
  hand-written tokenizer as slow at the same moment; whether the gauntlet's ratios were measured in
  one window is owed;

**Deliberately not next**: ARM, Linux and macOS targets themselves; loop-arm patterns and `try`'s
handlers; a result claim per instance; the clause chain's copying, `e2`, `lent`; optimizing the compile;
a join across representations; hoisting or CSE on the IR (it would reach two premises witnessed only on
hand-built IR); per-result enforcement above the word and signed limbs (ADR 0029); the higher-order
contract gap (ADR 0028); named views (records and `with` decided whole by ADR 0128).

**Waiting on a trigger** (researched, built when a program needs it):
- **numbers' exact interiors** (numbers.md §5), an optimization since the rational of any size holds one: a term of N held exactly and rounded once; trigger a
  correctly rounded sum or dot product, or an exact geometric predicate (floats-research §18);
- **numbers' loose ends** (doubles-2026-11-01, grids-2026-11-01): the host's double as its own type
  and `num.of_double`; N's subsets at the checker's boundaries; `F(p, emin, emax)` as a set a program
  names; `sqrt` and fma as realizations, the directed modes, `-checked` for a rounding; F and D's
  definitions in `lib/num.oro` (ADR 0061's replacement sets); each its trigger in its result;
- **Win32's strings, the rest of ADR 0091**: a C string from Win32 into a `String`, dec ∘ e_B,
  partial (trigger a program using Windows' text as text: ADR 0168 sends its bytes back as a C
  string, the trigger `GetWindowTextA` named met without it), a list of C strings read back from a
  host, the `W` functions' UTF-16 (trigger a `W` function);
- **one integer rendering on every target** (ADR 0095): since ADR 0147 a word is rendered by the
  host's own (`strconv.Itoa`, `Long.toString`, `String(n)`) and a value above it by its bignum, two
  renderings where the ADR has one; trigger printing's P3;
- **a set of tables of a fixed length** (finding 306's remainder; hamza, 2026-12-08, agreeing to set-aside-2026-12-08 §2:
  not now): {t ∈ Array(V) : len(t) = n} = [0, n) → V, ADR 0061's separation as a record component's set, a claim on that
  part, its zero pointwise, λk. zero(V), as a record's is componentwise; accepted today only as a binder's whole set; trigger a
  program with a fixed-size table inside a record (a page, a C struct's inline buffer);
- **printing an integer on Go** (intboundary-2026-11-21): `strconv.Itoa` then `fmt.Println(s)`
  where it was `fmt.Println(n)`, 52 ns against 36 into `io.Discard`, inside the noise into a file
  (the write's system call); trigger a program printing in a measured loop;
- **storage, the rest of R1** (ADR 0096, 0097, 0100): frame slots for a nested loop's first iteration, a token across a branch; trigger input-driven
  programs on windows, or a measurement naming one;
- **a 32-bit scalar on x86-64** (ADR 0127 item 5): built for i686 only; `wc`'s 64-bit lanes
  (files-2026-11-16, 1.43× C's work) are a vector's width (ADR 0085), and a scalar by use, never an
  address, is the measured candidate; trigger a program the gauntlet's JSON does not slow; a second
  candidate since, `idot`'s tables of 0..65535 in i64 elements: ours is C's at i64 and both lose
  to Go's scalar loop (SSE2 has no 64-bit lane product), and C at 16-bit elements is 0.74×. A table
  element by its set on LLVM changes llvm.md §4's layout: for hamza
  ([cpu](gauntlet/results/cpu-2026-11-19.md));
- **JavaScript's pair, the rest** (ADR 0151's "Why not", hamza 2026-11-21: "optimizations for
  another time"): short division by a constant below 2²¹ on the digits (4.3× BigInt on
  u64repr-2026-09-22's kernel, 1.6× on pairsel's digit sum), a variable shift, a build's region;
  and E on JavaScript as four 32-bit digits, BigInt today; trigger
  a program the selection sends to ℤ and a measurement that asks;
- **U₃₂ on i686** (ADR 0127's "Why not"): K(ℕ\*)'s digit in an i32 read unsigned; trigger the next
  measurement of windows32's big-integer gap;
- **integers' four old mechanisms as (H, d) data** (ADR 0083 item 1); trigger the next change to any
  of them, or a second string encoding;
- **refinement sorts for `strings` over V ⊂ B\*** (Freeman and Pfenning 1991); trigger a program
  paying for `go.text` right after a `strings` call;
- **formers** ([formers-research.md](docs/formers-research.md), hamza 2026-11-20: "let see the demand
  for it"): a data structure's literal `F { a, b, c }` as its free algebra's term, comprehensions by
  the Boom hierarchy's laws, block formers as handlers run in staging, the trailing block
  `f(a…) { x̄ -> b }` the first step; F1–F5 decided when a program asks;
- **an integer of any size at a Windows export** (the book's §21.10 and finding 113, hamza
  2026-11-21: "leave it this for now until there is demand"): a parameter refused, a result `Int`
  past the word refused, a result `Nat` returned as the program's own numeral; the boundary format,
  a C struct of digits and count or decimal text, decided both ways at once; trigger a library that
  hands such integers to C callers;
- **a callback on another thread while the call blocks** (Go's `T.Run`, the JVM's parallel streams:
  `t.Parallel` lets f outlive the call, `FailNow`'s exit into ∅ skips the cell's store), kept until
  concurrency is in the language (hamza, 2026-11-20);
- **concurrency's** six questions (ADR 0081), **Android's toolkit**'s six decisions
  ([android-research.md](docs/android-research.md)), **printing**'s three algebras
  ([printing-research.md](docs/printing-research.md)), a borrow a later call ends
  ([borrow-research.md](docs/borrow-research.md)), §1.4's reservation of J's words.

### What is measured

- **The gauntlet** ([docs/gauntlet.md](docs/gauntlet.md)), the one fixed commitment: seven programs at
  parity with hand-written code. Last full benchmark [gauntlet-2026-11-16](gauntlet/results/gauntlet-2026-11-16.md),
  on four targets: geometric means Go 1.001, JavaScript 0.965, Java 1.012, windows 0.978 (against
  hand-written C by the same clang), each residue above 1.05× explained. Windows runs six of the
  seven: G4 since [g4win](gauntlet/results/g4win-2026-12-07.md), the language's own map against a person's C, **1.04–1.08×** since
  [keystride](gauntlet/results/keystride-2026-12-08.md) (the probe's reads proven, no clamp); 1.08× since
  [upsert](gauntlet/results/upsert-2026-12-07.md) (a read and the insert after it of one key one probe; 1.32× since [mapgrow](gauntlet/results/mapgrow-2026-12-07.md), a map's table grown with its contents, ADR 0215; a word copied only where the map keeps it, [wordview](gauntlet/results/wordview-2026-12-07.md); its working set flat, [keysrelease](gauntlet/results/keysrelease-2026-12-07.md)), 12.9× at first; G3's tally since
  [g3tally](gauntlet/results/g3tally-2026-12-07.md), **0.94–0.96×** a person's C of the same algorithm since [keystride](gauntlet/results/keystride-2026-12-08.md), 0.98–0.99× since [zerofill](gauntlet/results/zerofill-2026-12-07.md), the words first then the table (hamza, 2026-12-07: "same algorithms are compared"); 1.25× since [upsert](gauntlet/results/upsert-2026-12-07.md);
  against the one-pass C 1.72× then, 1.96× since [segtab](gauntlet/results/segtab-2026-12-07.md) (a table of words of
  one text held as their segments; its working set flat since [strtab](gauntlet/results/strtab-2026-12-07.md), 4.30× at first); G5 on F64's rendering, a wall. The 34
  files its harnesses call are listed in `gauntlet/regen.txt`, with windows32's runtime
  (`lib/rt/i686.ll`, ADR 0123), written by `bash gauntlet/regen.sh` and regenerated and compared by
  `cmd/check`'s `gauntlet` step; windows' harness is `gauntlet/windows/`.
- **Provability**, by the evaluator, **counted once a definition** since 5(c) ([percount](gauntlet/results/percount-2026-12-08.md)):
  the count is the quotient of the staged instances by their syntax node, a node proven iff every instance of it is, an
  instance of no node (a theory's expansion, ι's terms, a storage term's loops) counted as it stands, what the representations add their terms' operations (owedsweep: windows32's runtime had read 10 of 5). **5,823 of 5,825**
  integer operations proven inside their target's word, the two left a host map's count (`wordcount` on Go and the JVM);
  **1,326 of 1,444** loops proven to terminate (size-change termination); 5,786 of 5,788 and 1,302 of 1,420 before `eratosthenes` joined (sieve-2026-12-13); 5,641 of 5,643 and 1,270 of 1,380 before `cards` and `sort-places` joined (stablesort-2026-12-13); 5,509 of 5,511 and 1,225 of 1,335 before `int-decimal` joined (intdecimal-2026-12-13); 5,796 of 5,798 and 1,329 of 1,441 before windows' `print_int` became the language's rendering and `inz` left the corpus (guards-2026-12-13); 5,735 of 5,737 and 1,317 of 1,421 before `anagram` joined (permutation-2026-12-13); 5,595 of 5,597 and 1,281 of 1,381 before `partitions` joined and `pascal` and `table-eq` compiled on windows (numerals-2026-12-12); 5,548 of 5,550 and 1,255 of 1,347 before `eq` and `table-eq` compiled (ownlib-2026-12-12); 5,456 of 5,458 and 1,252 of 1,332 before `lookup` joined and `sort.by` was proven (2026-12-12); 5,364 of 5,366 and 1,232 of 1,312 before `sum` and `horner` joined the corpus (2026-12-12); 5,034 of 5,036 and 1,178 of 1,258 before the sudoku joined the corpus (2026-12-12); 4,955 of 4,957 and 1,166 of 1,246 before `bits-arm`, `strpat` and `mod64` joined the corpus (2026-12-12); 5,290 of 5,292 and 1,212 of 1,296 before the
  `node` target's compiles left the corpus (ADR 0223, nodearchive-2026-12-11). Per instance, the count before 5(c), it was
  15,633 of 15,635 and 2,458 of 2,784, and before the switch to the evaluator (2026-12-05) the old compiler's 14,335 of
  14,349 and 2,128 of 2,446. The 118 left, each once a program and target (percount's table, and msort's since runtable-2026-12-08; three at literal inputs now run by staging, their run the proof, and the operations of every loop so run no target's, ADR 0217): 24 Stein's and popcount's loops over numerals, whose
  measures (a halving, a falling maximum, a bit cleared) size-change termination does not see; 10 `words`' scans and map; 7
  `freq`'s; 17 the probes of the language's map on windows (`twosum`, `collatz`, `hailstone`, `eq`, G3's and G4's); 10 windows `os` and `io`
  cell loops and 4 Go `os` reads, whose progress is a count the host returns; 5 binary search's (`bsearch`, `lookup`), whose measure hi − lo
  shrinks from both ends; 32 the merge sort's (`examples/logic/msort.oro`, `lookup`'s, `anagram`'s and `sort-places`', four targets), its width doubled to at most n and its
  run position moved to the next run's end, measures size-change termination does not see; 2 `pe`'s; TinyRetroPad's message loop, whose end is Windows'; `partitions`' counter times 10, on four targets; and 2 others (`shape`, `sieve-js`). A program refused counts the entry points decided before its refusal. Both counts are pinned by `cmd/check`.
- **Host APIs** (surveys, declarable / usable): Go 88.2% / 61.0% (87.8% / 60.5% before a Go array was a table of a fixed length, fixedtable-2026-12-09), the JVM 81.6% / 61.0% (81.4% / 60.9% before a variadic was its array, jvmthrows-2026-12-11), Win32 91.2%
  declarable and 30.4% callable and linkable by today's model, 35.4% callable, 46.2% if every struct were
  declared (12,444 entry points, hostpin-2026-12-01, a function pointer counted since callbacks-2026-11-20,
  a record under any of its typedef names since callbacks-written-2026-11-20, a handle a kind of its own
  since handle-2026-11-20 (an _Out_ pointer to one is no word's cell), a pointer no value of a program's since
  noaddress-2026-12-01, an upper bound; the old model's 32.0% counted UTF-16 strings); `go run gauntlet/stdlib/coverage.go` gives the declared
  share of the Go packages with a file ([gocoverage-2026-10-06](gauntlet/results/gocoverage-2026-10-06.md)).
  **Supported** (declared by hand, checked against the host, exercised by a program, ADR 0022):
  whole or but their set-aside names (assessment-2026-11-28 §4, each golib result's "not declared"):
  `unicode/utf8`, `unicode/utf16`, `unicode`, `encoding/hex`, `base64`, `base32`, `ascii85`,
  `binary`, `csv`, `strconv`, `math`, `math/bits`, `math/rand/v2`, `path`, `path/filepath`, `hash`
  and its checksums, `hash/maphash`, the crypto digests, `crypto/subtle`, `bytes`, `strings`, `io`,
  `io/fs`, `os`, `bufio`, `time`, `regexp`, `html`, `sort`, `text/tabwriter`, `net/url`, `mime`,
  the five compressors, `log`, `os/exec`, `os/user`; **partial and checked**: `fmt`, `errors`, `encoding/json`'s byte
  level, `image`, `image/color`, `image/png` begun by a program ([golibimage](gauntlet/results/golibimage-2026-12-09.md): a Mandelbrot set written as a PNG, checked against Go since golibcipher; Gray and its luma since [golibgray](gauntlet/results/golibgray-2026-12-09.md), NRGBA and the colours premultiplication loses since [golibnrgba](gauntlet/results/golibnrgba-2026-12-09.md), the models and Go's type assertion `go.as(I, T ⊆ I)`, the retraction of an inclusion, since [golibmodel](gauntlet/results/golibmodel-2026-12-09.md), 45 of their 274 names), and `crypto/aes`, `crypto/cipher`, `crypto/rand` ([golibcipher](gauntlet/results/golibcipher-2026-12-09.md), CBC and CTR's laws since [golibcbc](gauntlet/results/golibcbc-2026-12-09.md): FIPS 197's vector, GCM's `Open ∘ Seal = id`, a keystream twice the identity; a block's size, an AEAD's nonce length and overhead the host's `spec`s). A package variable and a constant are checked against Go's manifest
  (golib-tables, golib-time); 2,110 of the coverage tool's 3,041 names in 88 packages, 69.4% (1,662 of 1,983 in 52, 83.8%, before the image packages entered); Win32 by header, 126 declarations in 19
  headers checked against their prototypes, 10 exempt (ADR 0126, `TestWin32DeclarationsAreTheirPrototypes`,
  2026-12-01). The portable `os` (`lib/os.oro`) runs
  on Go, Java and windows with one output; a page has no files (ADR 0223).
- **The balance**, named in every assessment: the compiler grows faster than the code written in the
  language. `python gauntlet/balance.py [--nodes] [REV…]` reproduces every assessment's table; the
  latest is [assessment-2026-12-12](docs/assessment-2026-12-12.md) §3.1 (overall 25.4 : 1). The
  largest program is `trp/window.oro`, 224 lines. **Write programs, and let them demand the analysis.**

## The compiler

`go run ./cmd/check` passes every step (the compiler step's packages core, emit, ir, cmd, eval and presburger, every tested
package checked by `TestEveryTestedPackageIsChecked`): vet, endings, compiler, emission, gauntlet, ir, assemble,
differential, book, tooling, compile time noted and not judged (`-timing` judges it, on a quiet machine);
emission first and alone (its gate times compiles), the rest at once. **It is a memoized function**
([check-research.md](docs/check-research.md), `cmd/check/keys.go`): each step's verdict is keyed on
the part of the tree it reads (prose, a Markdown file outside `docs/book/` and `docs/spec/`, read by
none; each chapter by the book step alone; the base by the rest), and a step that passed under its key
is reused, so an unchanged tree checks in about 17 s, a prose commit likewise and a chapter's edit in
that chapter's time; Go's test cache answers the traced packages (`ir/...`, `cmd/gen`, `cmd/oro`) and
the property tests sample a quarter of their cases from a fresh seed; a target's instances (K(ℕ\*)'s, the
realizations', the storage terms') are stored on disk once a machine ([instcache](gauntlet/results/instcache-2026-12-09.md),
`%LocalAppData%\oroboros\instances`, `ORO_NOCACHE=1` off), and memoized by the target's value within a process ([natmemo](gauntlet/results/natmemo-2026-11-28.md): the planted
faults registered by `go run ./cmd/plants`, part of the key). A memo over a target keys on its
version (`emit/version.go`, every write by `SetPrim`), and what a compile records of a load is on the
target (`Target.Cache`, [targetleak](gauntlet/results/targetleak-2026-11-28.md)); the analysis memo is off,
turning it on a step with its own check
([analysismemofix](gauntlet/results/analysismemofix-2026-11-28.md)). The check has a memory budget and
prints it. **From scratch** (`-full`, and
any run when the last one from scratch is a day old) it reuses nothing, 22½ minutes under the memory budget (2026-11-28), its steps
finishing together, so the machine's total work is the bound (the compiler step a schedule,
`cmd/check/groups.go`; each differential case timed, [checktime-2026-11-27](gauntlet/results/checktime-2026-11-27.md));
an `-accept` of a base whose last run passed reuses its verdicts, about 3½ minutes; plus four compiles
on a P-core for each suspect the compile-time gate pairs ([pinned](gauntlet/results/pinned-2026-11-23.md)).

**The pipeline.** J's reader (`core/jlex.go`, `jparse.go`, `jreadtarget.go`) builds abstract Oroboros's
trees, and D (`core/desugar.go`) makes the core term; `LoadResolved` resolves modules and expands `case`,
`try` and `expect`. **The evaluator** (`eval/`, [spec/eval.md](docs/spec/eval.md), ADR 0203) stages each
entry point: ⟦·⟧ out of the trees into values and code, places static values (ADR 0205), claims statements,
and writes **the IR** (ADR 0032, [spec/ir.md](docs/spec/ir.md)), structured SSA with π-parameters, which
every analysis and every backend reads. The β/δ reducer, the old type checker and the refinement layer were
deleted at step 5's exit (reducerdel-2026-12-06); what below still names them is the old compiler's history.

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
(`ir/interp_test.go`) and has a planted fault.

**The IR's text is the printers' whole input** (ADR 0038): `gen -ir` writes IR_P, and `cmd/check`
reprints every program from that text alone, byte for byte. Four printers, `ir/golang`, `ir/js`,
`ir/java` and `ir/llvm` (LLVM IR, ADR 0080, [llvm.md](docs/spec/llvm.md): a join a slot that mem2reg
makes a φ, and a flag only where the IR proved it), sharing `ir/plan`. The term backends, the term
interval analysis and `ir/x86` (MASM) are deleted (irstep4a, irstep4j, mastretire-2026-11-03).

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
  { e }`, D's `def` and `sig`. A constant is a value, `cap = 65536`. **A comment is `//`, a gap, never a
  token** (ADR 0024, 0067); a tool that rewrites source keeps every gap or refuses the edit.
- **A block binds sequentially**, `{ x = e; (a, b) = p; body }`, and a statement is a binding whose name
  is discarded (ADR 0054). `if c { a } else { b }`, `&&`, `||`, `!`, `!=` and `case { φ -> a; else -> b }`
  are D's (ADR 0017); a guard chain costs nothing ([cond-2026-09-19](gauntlet/results/cond-2026-09-19.md)).
- **Effects are evaluated in program order** (ADR 0010, [effects.md](docs/spec/effects.md), [eval.md](docs/spec/eval.md)):
  a purity bit per primitive, impure by default; the evaluator emits each impure call once, where it is written, and binds a
  value where the residual needs it, so **work stays where it was written** (ADR 0071). ADR 0010's side condition on β was
  this for the deleted reducer.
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
  host is `ordered`, a written cell threaded by a reference, a written buffer lent to the call (ADR
  0171); a host's arrow `f ∈ fn(x ∈ elems(a)) (…) calls 0..len(a)` gives the λ's parameters a's set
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
  and a rule `array { e : k ∈ 0..n-1 }`; `Map(Int, V)` with a declared capacity, a read an `Option`
  ([maps.md](docs/spec/maps.md)); a map value into a `var` its copy, made at the first store (ADR 0216).
- **State is a binder of a block** (ADR 0047, 0052, 0058): `var b := array {…}` a buffer, `var m :=
  map(cap)` a map buffer, anything else a cell, written in program order (`b[i] := v`, `x := v`) with
  R0–R4 decided on each scope; S gives the core's threaded `build`; a cell becomes loop variables. A host
  writes a cell through a reference to a fresh copy (ADR 0048). A buffer parameter is `b ∈ Array(V)
  linear`, borrowed by reference; a host header is the caller's view of a borrow (ADR 0070); a pure host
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
  Legality is per (program, target), portability computed (`go run ./cmd/portable`).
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
  a premise that is no longer true (`WiderThanWord`, claimset-2026-10-26). Only a planted fault shows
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
a check that fills the machine, qos-2026-11-23), an old binary on the new tree refusing early (105 against 161 ms, scope-2026-12-09). Time a baseline in a worktree, and compare forms
  measured in the same window. Make a suspicious result explain
  itself before recording it.
- **A refusal can hide a wrong answer**, and **a program finds what a construct suite cannot**.
- **A test can pin a stale text**: `TestScopeCheck` required "fold-range" (defects-2026-10-26). Read
  what a test asserts before trusting it to guard a change.

## Decisions already made

Read the ADR, and its "Why not", before relitigating one.

| Decision | ADR |
|---|---|
| Targets are ecosystems; portability is a program property | [0001](docs/decisions/0001-parasite-model.md) |
| A capability graph, not a fixed layer tower | [0002](docs/decisions/0002-capability-graph.md) |
| Range-typed integers: mathematical semantics, machine representation | [0003](docs/decisions/0003-range-typed-integers.md) |
| ~~Go, JavaScript, Java first~~ (superseded by 0039) | [0004](docs/decisions/0004-first-targets.md) |
| The compiler is written in Go | [0005](docs/decisions/0005-implementation-language.md) |
| The backend interface is a file format | [0006](docs/decisions/0006-ir-file-format.md) |
| Explore candidates against a fixed test; do not specify the core first | [0007](docs/decisions/0007-exploration-over-specification.md) |
| Parasite decisions are per-target measurements | [0008](docs/decisions/0008-measurement-over-principle.md) |
| Staging must not change results | [0009](docs/decisions/0009-staging-preserves-results.md) |
| Effects are a side condition on β | [0010](docs/decisions/0010-effects-as-structural-rules.md) |
| Modules are resolution, not reduction | [0011](docs/decisions/0011-modules-add-nothing-to-the-reducer.md) |
| ~~`int` within ±(2⁵³−1)~~ (window superseded by 0026) | [0012](docs/decisions/0012-portable-integer-range.md) |
| ~~Accept the allocation price~~ (superseded by 0020) | [0013](docs/decisions/0013-accept-the-allocation-price.md) |
| Recursion is not in the language | [0014](docs/decisions/0014-recursion-is-not-in-the-language.md) |
| `loop`/`again`, guarded clauses over n variables | [0015](docs/decisions/0015-loop-and-again.md) |
| A target need not be an expression language | [0016](docs/decisions/0016-targets-need-not-have-expressions.md) |
| Booleans and control flow are in the language | [0017](docs/decisions/0017-booleans-are-in-the-language.md) |
| Immutable values, one scoped linear buffer | [0018](docs/decisions/0018-immutable-values-linear-buffers.md) |
| Precision by declaration, provisionally (items 3–4 amended by 0079) | [0019](docs/decisions/0019-precision-by-declaration.md) |
| A buffer is a nameable type: uniqueness on parameters | [0020](docs/decisions/0020-uniqueness-on-parameters.md) |
| Declarations are theories | [0021](docs/decisions/0021-declarations-are-theories.md) |
| Host declarations are written by hand; the generator checks them | [0022](docs/decisions/0022-host-declarations-are-written-by-hand.md) |
| A generator does not make a claim it cannot justify | [0023](docs/decisions/0023-a-generator-does-not-make-a-claim-it-cannot-justify.md) |
| A comment never carries meaning | [0024](docs/decisions/0024-comments-are-erased.md) |
| A module path is the host's, and the file is the path | [0025](docs/decisions/0025-a-module-path-is-the-hosts.md) |
| An `int` is an integer; each target realizes what it can; portability is reported | [0026](docs/decisions/0026-an-int-is-an-integer.md) |
| A host call's continuation is a tail | [0027](docs/decisions/0027-a-host-calls-continuation-is-a-tail.md) |
| A definition's parameter range and `where` are obligations at its calls | [0028](docs/decisions/0028-a-definitions-contract-is-checked-at-its-calls.md) |
| Above the word, one set decided by sign and bit length, enforced on every representation (decision 4 amended by 0098) | [0029](docs/decisions/0029-above-the-word-one-set-on-every-representation.md) |
| A host's string is the host's; ours is entered by one total decode | [0030](docs/decisions/0030-a-hosts-string-is-the-hosts.md) |
| A `build`'s result is a product of frozen buffers and values | [0031](docs/decisions/0031-a-builds-result-is-a-product.md) |
| The IR is structured SSA with π-parameters; every backend prints from it | [0032](docs/decisions/0032-the-ir-is-structured-ssa.md) |
| An integer's representation is chosen on the IR; the checker's sort is ℤ | [0033](docs/decisions/0033-an-integers-representation-is-chosen-on-the-ir.md) |
| The rung above the word is a least fixed point of supply and demand (supply amended by 0079) | [0034](docs/decisions/0034-the-rung-above-the-word-is-a-least-fixed-point-on-the-ir.md) |
| A compiler library is a theory checked once; a use is an inlined instance | [0035](docs/decisions/0035-a-compiler-library-is-a-theory-checked-once.md) |
| A residual's binders are named apart along the scope chain | [0036](docs/decisions/0036-a-residuals-binders-are-named-apart.md) |
| A program's obligations are in its residual, decided by one procedure | [0037](docs/decisions/0037-a-programs-obligations-are-in-its-residual.md) |
| The IR's text is the printers' whole input; read by others, written by nobody else | [0038](docs/decisions/0038-the-irs-text-is-read-not-written.md) |
| The targets are Go, Windows, Android and the browser | [0039](docs/decisions/0039-the-targets-are-go-windows-android-and-the-browser.md) |
| A failure is a value of a marked sum; `try` is bind, `expect` the one way to give up | [0040](docs/decisions/0040-a-failure-is-a-value-of-a-marked-sum.md) |
| A success arm is a tail; a loop yields a sum | [0041](docs/decisions/0041-a-success-arm-is-a-tail.md) |
| A variant's value is its tag and one slot per payload type | [0042](docs/decisions/0042-a-variants-value-is-its-tag-and-its-slots.md) |
| Relevance is checked at β on every path; `ignore` is !_A | [0043](docs/decisions/0043-relevance-is-checked-where-a-binder-meets-its-value.md) |
| A partial success's error is relevant | [0044](docs/decisions/0044-a-partial-successs-error-is-relevant.md) |
| A host's empty interface is a type | [0045](docs/decisions/0045-a-hosts-empty-interface-is-a-type.md) |
| A variadic is one declaration over a table | [0046](docs/decisions/0046-a-variadic-call-is-its-declaration-applied-to-a-word.md) |
| Local state is a scope; a cell is a loop variable | [0047](docs/decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md) |
| A host writes a cell through a reference to a fresh copy | [0048](docs/decisions/0048-a-host-writes-a-cell-through-a-reference.md) |
| Types are sets and the logic never prints; ρ from proven sets; own procedures | [0049](docs/decisions/0049-types-are-sets-and-the-logic-never-prints.md) |
| The abstract syntax is the semantics' initial algebra | [0050](docs/decisions/0050-the-abstract-syntax-fits-the-semantics.md) |
| A definition is a named λ carrying its claims | [0051](docs/decisions/0051-a-definition-is-a-named-lambda.md) |
| A buffer is a state binder holding a table, in program order; R0–R4 | [0052](docs/decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md) |
| The arrow is a claim on a host's callback parameter (built by 0133, 0143; a returned function not) | [0053](docs/decisions/0053-the-arrow-is-a-claim-on-a-host-parameter.md) |
| `let` and `local` are one scope | [0054](docs/decisions/0054-let-and-local-are-one-scope.md) |
| A loop variable is bound by application | [0055](docs/decisions/0055-a-loop-variable-is-bound-by-application.md) |
| One arm grammar for choice and iteration (the surface: 0068) | [0056](docs/decisions/0056-the-surface-is-d-or-j-and-its-choice-and-iteration.md) |
| The handled bind is a derived operator; its success arm a tail | [0057](docs/decisions/0057-the-handled-bind-and-its-tail.md) |
| A map buffer is a state binder holding a map | [0058](docs/decisions/0058-a-map-buffer-is-a-state-binder-holding-a-map.md) |
| A tag is a quoted symbol; collections have one former | [0059](docs/decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md) |
| Membership `∈`; an imported tag is qualified | [0060](docs/decisions/0060-j-set-operators-and-qualified-tags.md) |
| Separation and replacement by the binder's place (not built) | [0061](docs/decisions/0061-separation-and-replacement-by-the-binders-place.md) |
| A header is a membership statement; `fn`, `spec`, `lemma` (the logic not built) | [0062](docs/decisions/0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md) |
| A type is a static value; instantiation is application | [0063](docs/decisions/0063-a-type-is-a-static-value-and-instantiation-is-application.md) |
| A file is a theory; a declaration a header and one body (item 4 superseded by 0078) | [0064](docs/decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md) |
| J writes sets in TLA+'s symbols | [0065](docs/decisions/0065-j-writes-sets-in-tla-symbols.md) |
| A definition over sets is a λ returning a λ; named splices `${x}` | [0066](docs/decisions/0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) |
| The lexical level | [0067](docs/decisions/0067-the-lexical-level.md) |
| **J is the surface** | [0068](docs/decisions/0068-j-is-the-surface.md) |
| An observer at a host parameter | [0069](docs/decisions/0069-an-observer-at-a-host-parameter.md) |
| A host header is the caller's view of a borrow | [0070](docs/decisions/0070-a-header-is-the-callers-view-of-a-borrow.md) |
| Work stays where it was written: β counts evaluations | [0071](docs/decisions/0071-work-stays-where-it-was-written.md) |
| A declared result is a claim decided at its definition | [0072](docs/decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md) |
| A set's name denotes a set | [0073](docs/decisions/0073-a-sets-name-denotes-a-set.md) |
| A segment is its function restricted wherever its table is | [0074](docs/decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md) |
| A host `where`'s constant bounds are its parameter's range | [0075](docs/decisions/0075-a-wheres-constant-bounds-are-the-parameters-range.md) |
| A case in a tail is a tail when each arm is | [0076](docs/decisions/0076-a-case-in-a-tail-is-a-tail-when-its-arms-are.md) |
| An unbounded end is omitted, `lo..`; `Nat` is ↑0 | [0077](docs/decisions/0077-an-unbounded-end-is-omitted.md) |
| A module's interface is what it marks `pub`; `export` an entry point | [0078](docs/decisions/0078-a-modules-interface-is-what-it-marks-pub.md) |
| A declared set is a claim, and the facts choose the representation | [0079](docs/decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md) |
| The native targets print LLVM IR, stating the IR's proofs; every LLVM primitive offered, walls to hamza (MASM retired) | [0080](docs/decisions/0080-the-native-targets-print-llvm-ir.md) |
| Concurrency is typed processes: Mealy machines, failure an effect, supervisors its handlers (not built) | [0081](docs/decisions/0081-concurrency-is-typed-processes.md) |
| Wrapping is the residue map mod 2ⁿ on ℤ, not a sort; the bit operators are ℤ's; fusion | [0082](docs/decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md) |
| A representation is an abstraction function (H, d), chosen by place; the word S₆₄ on every triple | [0083](docs/decisions/0083-a-representation-is-an-abstraction-function-chosen-by-place.md) |
| An address is an integer offset in a region; ownership a linear view in the logic | [0084](docs/decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md) |
| A vector is a representation of a table; a fold vectorizes iff associative (not built) | [0085](docs/decisions/0085-a-vector-is-a-representation-of-a-table-and-a-fold-vectorizes-iff-it-is-a-homomorphism.md) |
| A number is in ℤ[1/10]; `round(S, e, mode)` its one lossy operation; no NaN or ∞ | [0086](docs/decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md) |
| A result's set is a claim by its ends inside the word, decided on ℤ's facts; amends 0029 | [0087](docs/decisions/0087-a-results-set-is-a-claim-by-its-ends-inside-the-word.md) |
| A target states its realization of each language name, chosen per instance by proof | [0088](docs/decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md) |
| A realization is a term over the host's operations, ι : Σ_L → T(Σ_H); amends 0088 | [0089](docs/decisions/0089-a-realization-is-a-term-over-the-hosts-operations.md) |
| ∅ is a set; a function into it never returns; a host's product taken apart by projections | [0090](docs/decisions/0090-a-function-into-the-empty-set-never-returns.md) |
| A C string is the kernel of ν, the NUL homomorphism; `nulfree` in Σ_L | [0091](docs/decisions/0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md) |
| A table's storage is an IR operation, `alloc(n, w)`; the allocator a term over the host's | [0092](docs/decisions/0092-a-tables-storage-is-an-operation-and-the-allocator-a-term.md) |
| The LLVM layer is a theory with a parameter Σ_OS; windows instantiates it by gluing | [0093](docs/decisions/0093-the-llvm-layer-is-a-theory-with-a-parameter-and-windows-instantiates-it.md) |
| A C function is declared by its prototype, its sets its C types; the call derived by the ABI | [0094](docs/decisions/0094-a-c-function-is-declared-by-its-prototype-and-the-c-abi-is-derived.md) |
| Text from ASCII is the inclusion ι, `ascii(b, lo, n)`; rendering is ℤ's at every sort | [0095](docs/decisions/0095-text-from-ascii-is-the-inclusion-and-rendering-is-integers-at-every-sort.md) |
| An owned table is released at its death; storage by size class; W11 checks every release | [0096](docs/decisions/0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md) |
| A table born full takes a region with no zero fill | [0097](docs/decisions/0097-a-table-born-full-takes-a-region-with-no-zero-fill.md) |
| Fixed limbs realize a signed set by the group completion Z(V_n); amends 0029 | [0098](docs/decisions/0098-fixed-limbs-realize-a-signed-set-by-the-group-completion.md) |
| An unbounded integer with no bignum is K(ℕ\*), a numeral of any length, signed size last | [0099](docs/decisions/0099-an-unbounded-integer-is-a-numeral-of-any-length-with-its-signed-size-last.md) |
| A dead region serves a request it fits, the token carrying its count; amends 0096 | [0100](docs/decisions/0100-a-dead-region-serves-a-request-it-fits.md) |
| A library instance is a function of the program, decided once under its parameters' sets | [0101](docs/decisions/0101-a-library-instance-is-a-function-of-the-program.md) |
| Factoring never changes an answer or a verdict; no folding by pattern; amends 0101 | [0102](docs/decisions/0102-factoring-never-changes-an-answer-or-a-verdict.md) |
| An intermediate above the word is computed in the double word i128 where proven in E | [0103](docs/decisions/0103-an-intermediate-above-the-word-is-computed-in-the-double-word.md) |
| K(ℕ\*) in base 2⁶³ (reversed by 0106); the two-digit lemma a transfer for `/` | [0104](docs/decisions/0104-k-n-star-is-in-base-2-63-the-largest-base-the-decision-proves.md) |
| The decision's ends are 192-bit; the double word has two readings; amends 0103 | [0105](docs/decisions/0105-the-decisions-ends-are-192-bit-and-the-double-word-has-two-readings.md) |
| K(ℕ\*) is in base 2⁶⁴, a digit in U₆₄, every step the double word's; reverses 0104 | [0106](docs/decisions/0106-k-n-star-is-in-base-2-64-the-machines-digit.md) |
| A region is answered by its capacity class, 2^⌈log₂ b⌉; amends 0100 | [0107](docs/decisions/0107-a-region-is-answered-by-its-capacity-class.md) |
| The full adder is the triple's `adc`/`sbb` where IR_P's types prove it | [0108](docs/decisions/0108-the-full-adder-is-the-triples-and-a-fold-over-a-split-domain-is-two-loops.md) |
| A product above 64 digits is Karatsuba's, its levels a tensor power | [0109](docs/decisions/0109-a-product-is-evaluation-and-interpolation-and-its-levels-are-a-tensor-power.md) |
| A square is the product's quadratic form, by polarization | [0110](docs/decisions/0110-a-square-is-the-products-quadratic-form-by-polarization.md) |
| Printing is a tree of divisions by β^(2^j), each node Algorithm D in place; extends 0095 | [0111](docs/decisions/0111-printing-is-a-tree-of-divisions-each-node-algorithm-d-in-place.md) |
| `os` on windows is J over kernel32; valid UTF-8 recognized by its monoid | [0112](docs/decisions/0112-os-on-windows-is-a-library-over-kernel32-and-valid-utf-8-is-recognized-by-its-monoid.md) |
| Definitions kept as functions where the target prints them; a kept one a Hoare triple | [0113](docs/decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md) |
| A fold is an equation between pure terms: the language's operators fold only where the primitive is pure | [0114](docs/decisions/0114-a-fold-is-an-equation-between-pure-terms.md) |
| A rule at an export's boundary is its extension, `alloc(rule)`; in the interior a rule fuses or the author writes `alloc` | [0115](docs/decisions/0115-a-rule-at-an-exports-boundary-is-its-extension.md) |
| A statement whose value is a function is refused; `ignore(f)` is the discard | [0116](docs/decisions/0116-a-statement-whose-value-is-a-function-is-refused.md) |
| A string is the table of its UTF-8 on the LLVM layer, its operations the language's | [0117](docs/decisions/0117-a-string-is-the-table-of-its-utf-8-and-its-operations-are-the-languages.md) |
| A C call's arguments are a linear term over its parameters; amends 0094 | [0118](docs/decisions/0118-a-c-calls-arguments-are-a-linear-term-over-its-parameters.md) |
| A store owes its table's domain, 0 <= i < len, as a read does | [0119](docs/decisions/0119-a-store-owes-its-tables-domain.md) |
| A map on the LLVM layer is the table of its cells, realized after the decision | [0120](docs/decisions/0120-a-map-on-the-llvm-layer-is-realized-after-the-decision.md) |
| A map of capacity c is in {m : len(m) ≤ c}, each insert marked len(m) < c | [0121](docs/decisions/0121-a-maps-capacity-is-a-claim-on-its-len.md) |
| The windows family is a fibration over Win32 (`win32` glued by each member); a triple is a model: data model, address space in bytes, ISA, toolchain | [0122](docs/decisions/0122-the-windows-family-is-a-fibration-and-a-triple-is-a-model.md) |
| A triple's runtime, what its code generator calls (i686's 64-bit division), is a library in the language linked into every program; a host result's set is a refinement fact | [0123](docs/decisions/0123-a-triples-runtime-is-a-library-in-the-language.md) |
| K(ℕ\*)'s base is the triple's native word, 2⁶⁴ on x86_64 and 2³² on i686, one parameter block; the two-digit lemma reads the unsigned word; amends 0106 | [0124](docs/decisions/0124-k-n-stars-base-is-the-triples-native-word.md) |
| A dead region crosses a call as the callee's token: release(p) ; f(x) = f′(x, p), an instance's variant `f~tok` storing its result by fit; W12 across the call | [0125](docs/decisions/0125-a-dead-region-crosses-a-call-as-the-callees-token.md) |
| Win32 is by header (`windows/H`, each declaration's `lib` its DLL); a C type name is its typedef, a set, and a data model interprets basetsd.h's four pointer-width names; a C integer's set is its type's whole value set, U₆₄ for a 64-bit unsigned type (amends 0094); the unsigned word chosen on ι's image | [0126](docs/decisions/0126-win32-is-by-header-and-a-c-type-name-is-its-whole-value-set.md) |
| A scalar proven in S₃₂ is an i32 where the triple prefers 32 bits (`repr scalar 32`, windows32): ρ₃₂ read off IR_P's range by the printer, an operation at 32 bits iff its operands, result and 32-bit domain are proven, every other statement the word's in a wide scope | [0127](docs/decisions/0127-a-scalar-in-s32-is-held-in-an-i32-where-the-triple-prefers-it.md) |
| A record is built whole: `record { l ∈ S }` a set, `record { l : e }` a value, `r.l`, `r with { p : e }` an override along prefix-free paths, `zero(T)`; wherever a tuple goes, three positions lifted; a host struct is its layout, derived (Theorem L, pack the data model's) and checked against clang; a determined field the declaration's (Theorem F) | [0128](docs/decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md) |
| A struct parameter is its prototype: the bare set is the value, passed by the triple's ABI (Win64 `iN` for 1, 2, 4 or 8 bytes, else the copy's address; i686 `byval`), and `in` marked `_In_`'s const T* (reversed by 0130); amends 0128 item 13 | [0129](docs/decisions/0129-a-struct-parameter-is-its-prototype.md) |
| `const T*` is the call's argument term `ref(x)`, &x of a fresh copy, not a mode of the header: a mode is what a program observes; reverses 0129 item 2 | [0130](docs/decisions/0130-const-t-star-is-the-calls-ref-x.md) |
| An `_Out_` parameter is a result of the declaration, its address the call's `&r`; a C call's arguments written as C writes them, `call F(x, &x, &r, &b[lo], NULL)`, read as ADR 0118's terms; `_Inout_` stays a cell, Go's `out τ` where the program chooses τ | [0131](docs/decisions/0131-an-out-parameter-is-a-result.md) |
| A C function's (pointer, count) to a byte region is one segment parameter, `call WriteFile(h, s, len(s), …)`; a program passes `b` or `b[lo:hi]`, the variant derived; amends 0118's linearity | [0132](docs/decisions/0132-a-c-functions-pointer-and-count-are-one-segment.md) |
| The window procedure is a λ at WNDCLASSA's field, its set the named claim WNDPROC (ADR 0053) with its C signature `repr WNDPROC c(h, m, w, l) stdcall`, lifted and printed behind a wrapper at that convention; its state a `var` cell the λ captures and passes to a step's `s ∈ S inout`, the cell its static slot (Theorem T's global): no word for the extent, no classification of dispatching calls | [0133](docs/decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md) |
| An `again` after a nested loop's join point is accepted in a tail (its representation superseded by 0139) | [0134](docs/decisions/0134-an-again-after-a-join-point-is-theorem-js-rewrite.md) |
| A cell parameter is the mode `x ∈ T inout`, not the set `cell(T)`: a set ranges over values and a cell is a place, as `Array(V) linear` and not `buffer(V)`; `cell(T)` at a J parameter refused naming `inout`; W7 lets `inout` stand on a program definition's parameter; reverses ADR 0133 item 6's spelling | [0135](docs/decisions/0135-a-cell-parameter-is-the-mode-inout-not-the-set-cell.md) |
| A struct's field is a value and a pointer in it the layout's, written as C writes it: a buffer in a struct a table field (`= len(m)`), a nested record by pointer `&f`, an inline array `f[N]`, an optional C string `Option(String)`, NULL its niche (not built) | [0136](docs/decisions/0136-a-struct-field-is-a-value-and-its-pointer-is-the-layouts.md) |
| An unread binder's typing claim is checked, by a typing mark in the residual first, measured | [0137](docs/decisions/0137-an-unread-binders-typing-claim-is-checked.md) |
| On ℕ ∩ S₆₄, `%` and `/` by a constant divisor are `srem`/`sdiv`, a variable divisor keeping `urem`/`udiv`; amends ADR 0088, measured on the corpus | [0138](docs/decisions/0138-a-remainder-by-a-constant-of-a-natural-is-srem.md) |
| A tuple pattern over a loop whose body jumps out is a `let` of several names, which every walker of a clause chain reads (`joinLet`); reverses 0134's B | [0139](docs/decisions/0139-a-tuple-pattern-over-a-loop-is-a-let-of-several-names.md) |
| A lent buffer handed back is a primed result, `(b' ∈ Array(V) linear)`; `buffer(V)` at a result refused | [0140](docs/decisions/0140-a-lent-buffer-handed-back-is-a-primed-result.md) |
| A family's member is its C function called at a constant, `call SendMessageA(w, 1076, 0, &cr)`, typed by the erased declaration; a pointer at an integer the integer carrying it (ADR 0084's P5) | [0141](docs/decisions/0141-a-family-member-is-its-c-function-at-a-constant.md) |
| A target's CPU is data of its triple's model, `cpu "x86-64-v3"`, printed as every function's `"target-cpu"`; a level a member (`windows-v3` glues `windows`); baseline the default | [0142](docs/decisions/0142-a-targets-cpu-is-data-of-its-triples-model.md) |
| A callback applied during the call is a region of the call, read as a loop of the host's count; `calls K` (K a range) and `ordered` after the arrow, the host's documented promises, default `calls 0..` unordered, their evidence in the tooling; an effect in the λ only under `ordered`, a cell or buffer threaded (the state monad's lift of a traversal); on C, closure conversion into the API's context word, `ctx`/`ctx(f)`, a slot where it has none (built on every target) | [0143](docs/decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) |
| A definition of the program's applied to a λ that writes a cell is expanded before the state translation: the strongest host, its body the order | [0144](docs/decisions/0144-a-definition-applied-to-a-lambda-is-expanded-before-the-state-translation.md) |
| The logic: `∀ x ∈ S : φ`, `∃`, `⇒`, `⇔`, every quantifier over a set; recursion in `spec` and `lemma` only, checked to terminate; a lemma proven by its steps, no axioms; a host's quantified `ensure` believed with evidence; `-checked` runs a bounded ∀ as a loop; Presburger with quantifiers, the array property fragment, congruence closure, their combination (not built) | [0145](docs/decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md) |
| A handle is a host type, C's `HWND__*`, its one operation `==` within its kind; a failed call's handle the niche of an `Option` on the declaration (`niche -1`, `niche NULL`); an `_In_opt_` handle an `Option`, none its NULL, held to the SDK's SAL | [0146](docs/decisions/0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md) |
| `Int` is ℤ at an entry point too, its parameter ρ of its set and `where` (the word, or the host's integer of any size; windows refuses an unbounded one); a host's word its module's `Word`; one rendering of ℤ, `decimal`, `io.print_int` over ℤ | [0147](docs/decisions/0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md) |
| Where an operation's box leaves the word and its term repeats an atom or relates two, the Omega test decides its word (Moore: the box is exact on independent atoms); a `where`'s comparison a zone entry; a range claim the intervals miss decided by the logic; Presburger's constants exact; `Int` at a binder ℤ, the consent | [0148](docs/decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md) |
| The double word E on every 64-bit host (Go by math/bits, the JVM by its carries, `Math.multiplyHigh` and Knuth's division); a signed quotient of E by a constant the magnitude's (LLVM's unsigned division; Go's and the JVM's 2-by-1 with Horner's rule for a remainder); a quotient by a word the 2-by-1 division, where the target has one | [0149](docs/decisions/0149-the-double-word-is-every-hosts.md) |
| A set is a claim and ρ alone chooses: an operation past S, U and E that reaches no sink is held in ℤ and reported; a refusal only at a sink; `-words` refuses it instead | [0150](docs/decisions/0150-a-set-is-a-claim-and-rho-alone-chooses.md) |
| A representation holds a value only where it computes the value's uses: on JavaScript a value of U is a pair where its operations are the pair's, ℤ (BigInt) whole otherwise, the greatest fixed point on the pair the rung's least; the pair compares lexicographically and reads a word signed; amends 0083 and 0150 | [0151](docs/decisions/0151-a-representation-holds-a-value-only-where-it-computes-its-uses.md) |
| The one set is checked where it claims: a fit at each value a declared set above the word is ascribed to and at each operation the decision does not bound, none at an operation with a finite fact; fixed limbs hold a program only within their width; amends 0029 | [0152](docs/decisions/0152-the-one-set-is-checked-where-it-claims.md) |
| The double word holds a loop's variable and result where their inputs are words or E's, marked by an `int` type past both words; a yield into ℤ of a value E can hold is its digits' recombination, Euclid's identity in radix 2³²; amends 0103 and 0149 | [0153](docs/decisions/0153-the-double-word-holds-a-loops-variable.md) |
| A parameter's set that is no range is a claim at the call: a where-mark `(#in "S" a "i")` on the call's result, decided by the type checker as a typing mark and refused as *in argument i of f*; a literal of the set's kind decided by the reducer; `ignore` keeps a pure value's obligations | [0154](docs/decisions/0154-a-calls-sort-claim-is-decided-at-the-call.md) |
| A kept definition's parameter is no sink: keeping is a factoring (ADR 0102), so the taint reads the program inlined and P4 inlines a call whose argument leaves its parameter's set; amends 0150 | [0155](docs/decisions/0155-a-kept-definitions-parameter-is-no-sink.md) |
| An integer constant is an element of ℤ: the reducer folds `+ − · / %` on closed integers exactly at every size (a value past `int64` its numeral, never a division by zero), and a point is its constant, never recombined; amends 0009 and 0153 | [0156](docs/decisions/0156-an-integer-constant-is-an-element-of-z.md) |
| A constant of ℤ is the host's own: Go's package-level `*big.Int` (moved as a copy), the JVM's static `BigInteger`, a BigInt literal, K(ℕ\*)'s numeral in read-only data where only borrowed (the frame rule); fixed limbs keep the spine and a closed term's structure | [0157](docs/decisions/0157-a-constant-of-z-is-the-hosts-own.md) |
| A claimed λ is a definition with a name of its own: an anonymous `fn` reads a definition's header, and D lifts a claimed one over its free variables (the enclosing definition's parameters keeping their sets), so its domain is an obligation at each application and its result is decided for every argument; at a host's callback the arrow's subsumption by composition; a mode, or a captured place, refused | [0158](docs/decisions/0158-a-claimed-lambda-is-a-definition-with-a-name-of-its-own.md) |
| No binder binds a symbol of Σ_L: `+` and `if` are operation symbols of the abstract syntax, not variables, so bv(t) ∩ Σ_L = ∅, decided on the reader's tree for every binding operator; defects-2026-10-26's module rule stated for binders, def.md §11 reopened by its own measurement (`fn(`if`)` compiled to `return 7`) | [0159](docs/decisions/0159-no-binder-binds-a-symbol-of-the-languages-signature.md) |
| Σ_L is the names the language interprets: `and`, `or`, `not`, `cond` removed (J's `&&`, `||`, `!` are D's `if`, no reader emits the names); a kept call is a fresh symbol, reaching the refinement layer as `#call:NAME`, an opaque atom (a kept `lt` had been read as `<`, a read past a table compiled) | [0160](docs/decisions/0160-the-language-signature-is-the-names-the-language-interprets.md) |
| A program and its target are a colimit over Σ_L: a definition spelled like a representation operator is a fresh symbol (`n#own`), a bare use of one is not bound, `decimal` a prelude name a module may shadow; the target's `▷` stands for what it offers | [0161](docs/decisions/0161-a-program-and-its-target-share-only-the-language.md) |
| A pattern is a subset of the scrutinee's set and the arms a partition, Dᵢ = Pᵢ ∖ (P₁ ∪ … ∪ Pᵢ₋₁): `_`, a name, a literal, `x ∈ S`, tags and tuples at any depth, a guard; decided by Maranget's usefulness, a dead arm refused, a missing value named; the last arm no test, Dₙ ⊆ Pₙ decided or proven | [0162](docs/decisions/0162-a-pattern-is-a-subset-and-the-arms-a-partition.md) |
| A list of C strings is a prefix code's concatenation, s₁ 0 ⋯ sₙ 0 0, injective because {s 0 : s ∈ (Σ∖0)⁺} is a prefix code, so each part is `nulfree(s) && nonempty(s)`; `nonempty` is λ, the homomorphism into (𝔹, ∨) true on every generator, decided as ν is (a read of a literal table by its entries); a struct field holds the list, `Array((String, String))` for the open dialog's filter, the empty list NULL's meaning, and a `const char *` field round-trips as the identity; amends 0091 | [0163](docs/decisions/0163-a-list-of-c-strings-is-a-prefix-codes-concatenation.md) |
| An Option at a pointer field is a niche at NULL: Option(X) = 1 + X with X's encoding never NULL (a string's bytes, a handle), the section s(none) = NULL written and the retraction r(NULL) = none read, r ∘ s = id; an Option(String) is `const char *`, not read back; a leaf the IR reads is its C value; a record's component may be a sum; builds 0136 item 4 and 0146's handle field | [0164](docs/decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md) |
| A sum at a definition's parameter is reduced away, its set a claim at each call (ADR 0154); only an entry point is a boundary, where its sum parameter stays refused, the tag and slots curried its representation, not built; `Option(X)` a set where X is | [0165](docs/decisions/0165-a-sum-at-a-definitions-parameter-is-reduced-away.md) |
| A block in a library file P is its child P/X, paths a tree and a file a node of it, reached by `use P/X` whatever else is loaded; a path names one module, a file P/X.oro beside a block X of P.oro refused; the entry file's blocks absolute | [0166](docs/decisions/0166-a-block-in-a-library-file-is-its-child.md) |
| The windows toolchain is a function of the triple: `clang --target=t` and LLVM's `lld-link`, the library path the SDK's `um\arch` for the ISA, no compiler's environment entered; amends 0122 | [0167](docs/decisions/0167-the-windows-toolchain-is-a-function-of-the-triple.md) |
| A buffer holding a C string is one: e_B(b) = b[0, μ(b)) at the address a string's bytes cross at, so a C-string parameter takes a byte table owing ∃ i ∈ 0..len(b)−1 : b[i] == 0, a derived variant chosen by the argument's sort; the logic Skolemizes a hypothesis's positive ∃ and proves an ∃ goal by a witness; a host `ensure` on an `inout` struct's field, assumed at its read; an impure C result in its C type's set; amends 0091 | [0168](docs/decisions/0168-a-buffer-holding-a-c-string-is-one.md) |
| An import library is a function of the program: one `.def` per DLL the module's `declare dllimport` lines name, each symbol's DLL its declaration's `lib`, decorated F@N on i686 by its parameters' stack bytes, made by `llvm-dlltool`; a windows build reads nothing installed but LLVM | [0169](docs/decisions/0169-an-import-library-is-a-function-of-the-program.md) |
| A table's set is a formula: t ∈ Array(lo..hi) is ∀ k ∈ 0..len(t) − 1 : lo <= t(k) <= hi, assumed at a definition's root (a literal's set its entries' hull) and owed at a call as a where-mark beside ADR 0154's typing mark, decided by the IR's element intervals (on the flattened residual where only that lowers), then by the logic; amends 0154 | [0170](docs/decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md) |
| A buffer written in an ordered host's λ is lent to the call: a derived lending variant F#lend (the buffer `buffer any`, its claim taking and handing back the buffer), S threading it as a borrow; on the IR the `fn`'s operand the buffer, its region's last parameter, b′ the call's own value, the region's fixpoint; printed closing over the caller's table; a host cell beside it the product state B × C | [0171](docs/decisions/0171-a-buffer-written-in-an-ordered-hosts-lambda-is-lent-to-the-call.md) |
| A callback over a table is a fold over a prefix of it: `f ∈ Q over a` (or `over (a, b)`) on the declaration's parameter, the host's j-th call on a(j); the λ's parameters take a's set, its activations at most B = len(a), a state it raises by Δ within (B − 1)·Δ when read and B·Δ after, a buffer's or a cell's; each `over` its host's sentence; replaces the note's `calls 0..len(a)` and `elems(a)`; amends 0143 | [0172](docs/decisions/0172-a-callback-over-a-table-is-a-fold-over-a-prefix-of-it.md) |
| A sort by a comparator is the language's, `lib/sort.oro`'s stable merge sort, one function on every target for every comparator; the law a separation `Preorder(S)` at its parameter; the host's plain sort its realization where c is proven ℤ's order; its `ensure` in stages; congruence closure deferred to a trigger, then Ackermann's reduction | [0173](docs/decisions/0173-a-sort-by-a-comparator-is-the-languages-and-stable.md) |
| `cdecl` and `jump` are withdrawn (C's default convention is no word; MASM retired); a callback claim's `repr Q c(…)` is its signature by Q's kind; `underlying` found in use | [0174](docs/decisions/0174-cdecl-and-jump-are-withdrawn.md) |
| A callback's tables are its arrow's sets: `f ∈ fn(x ∈ elems(a)) (…) ordered calls 0..len(a)` at a host parameter (j.md §2.4's telescope), the loader's `(over …)` and `(calls-len …)`; `over` refused; reverses 0172's spelling | [0175](docs/decisions/0175-a-callbacks-tables-are-its-arrows-sets.md) |
| A rule at a host's argument is its extension, `alloc(rule)`, ADR 0115 at the other boundary; a claim is read modulo its folding (∀ k ∈ 0..c over a literal of c + 1 entries is the element claim); `alloc` the author's in the interior | [0176](docs/decisions/0176-a-rule-at-a-hosts-argument-is-its-extension.md) |
| The sort's `ensure` is a theorem in the theory of a total preorder, proven once with c uninterpreted, a call owing c's laws; stage 4 as congruence and the axioms' instances at the ground terms (locality proven first); an invariant may read a buffer the loop writes, its version at the head, McCarthy's read over write; the run table an ordinary `var`, erased | [0177](docs/decisions/0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md) |
| A claim above the word is decided like any other: every finite end of a result's set a conjunct, proven at the definition or refused, the run-time fit at a claim removed; an interval's end exact at any size (∞ past 2^(2²⁰)); ℤ's bit operators and `mod` folded on closed integers; a product along a loop bounded, the exact product of an arithmetic progression for a counter factor (Theorem 3); a linear term whose arithmetic leaves int64 no linear term; amends 0029, 0087, 0105, 0152 | [0179](docs/decisions/0179-a-claim-above-the-word-is-decided-like-any-other.md) |
| A total preorder is read through its rank, c(s, t) ⋈ 0 as ρ(s) ⋈ ρ(t), licensed by a proof from c's quantified laws alone that they give (A′) and (T), over ℤ only; `set F(x̄) = e` an abbreviation unfolded by substitution, `pub` across modules; a separation over an arrow; `lib/order.oro`'s `Preorder(S)` | [0180](docs/decisions/0180-a-preorder-is-read-through-its-rank-licensed-by-a-proof.md) |
| A sort owes its comparator's law over its elements, `sort.by(t ∈ Array(S), c ∈ order.Preorder(S))`; the rank guarded by membership, (s ∈ S ∧ t ∈ S) ⇒ ρ(s) ⋈ ρ(t) assumed, s ∈ S ∧ t ∈ S ∧ ρ(s) ⋈ ρ(t) owed; the order on strings derived with equality, freq's `wcmp` a pullback of it (not built) | [0181](docs/decisions/0181-a-sort-owes-its-comparators-law-over-its-elements.md) |
| `mod` is the language's definition over `%`, a mod m = r + m·[r < 0], applied on the IR after the decision and fusion read it, per instance: the remainder alone where the dividend is proven ≥ 0; a stating target's realization with `%`'s alternatives on ℕ; `floorMod` measured no faster | [0182](docs/decisions/0182-mod-is-the-languages-definition-over-rem.md) |
| A function parameter's set is an arrow, `c ∈ fn(u ∈ S, …) (R) pure`, its codomain the `where` sentence ∀ ū ∈ S̄ : c(ū) ∈ R; a pure arrow's parameter is a function symbol of the logic, congruence over every arity, a ∀ over its arguments instantiated at the sequent's argument terms, a let of its application a ground equation; a call owes its argument's purity (no captured cell written, no effect) | [0178](docs/decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md) |
| An arm's value is its yield; a condition c ? A : B is refined as the join of (c ∧ A) and (¬c ∧ B), α preserving joins, a disjunct empty by its form free, a guard's difference a zone entry on the arm; an arm refines again by each enclosing lossy condition (Granger's local decreasing iteration); a proven invariant's linear conjuncts assumed at its loop's head; an `ensure`'s affine term read; a proven ascription in S ∩ U converts its operand | [0183](docs/decisions/0183-a-condition-is-refined-as-the-join-of-its-disjuncts.md) |
| A fragment is its package's: `provides T M` is read only from a file in M's package (the path's first segment) under its root, judged on its path and header lines before any parse; the nearest root with a fragment of a package owns it (▷); a misplaced fragment is named where its module is unbound | [0184](docs/decisions/0184-a-fragment-is-its-packages.md) |
| The power is the monoid homomorphism n ↦ xⁿ of (ℕ, +) into (ℤ, ·), `where n >= 0`, the language's on every target; one IR operation decided by its interval rule (the hull over k ∈ {c, c+1, d−1, d}), then square-and-multiply, each product carrying the lemma's bound max(1, |xⁿ|), spelled exactly, its ends its loop's thresholds | [0185](docs/decisions/0185-the-power-is-the-monoid-homomorphism-of-n-into-z.md) |
| Equality is the diagonal Δ_S of every first-order sort, by its construction: a product's componentwise in the reducer, a sum's through its injective section (the zero in every unselected slot, on every producer), a rule's pointwise; Bool, String, tables and maps by the host's equality where its representation is injective, the language's term (`lib/eq.oro`, LLVM's `lang.eq_string`) where not; a function's refused (Rice), two sorts' refused | [0186](docs/decisions/0186-equality-is-the-diagonal.md) |
| UTF-8 is an isomorphism Σ* ≅ V, `utf8_encode` and `utf8_decode` (`utf8_text` renamed), e of a literal folded; the order on strings is the tables' pulled back along it, monotone; `lib/order`'s `compare` on tables in the language and `compare_strings` with a cell per host where measured faster and agreeing; a kept function given a rule or a table at another width inlined (P4); a value fixed at two widths two representations (Theorem D′) | [0187](docs/decisions/0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md) |
| The numeric sort is the field ℚ, ÷ exact; a denominator the facts do not bound held exactly and reported, ADR 0150's rule; `fixed(d, R)` and `float(b, p, emin, emax)` library sets, `base(b, digits, places)` a library function, no based literal yet, decimal floats at a trigger; amends 0086 (built but `float`) | [0188](docs/decisions/0188-the-numeric-sort-is-the-field-q.md) |
| A table, and a map, is represented position by position: ρ([0, n) → S) = [0, n) → ρ(S), a boundary fixing the class; a map for every K with Δ_K; LLVM's i16 and i32 (items 1–6 built, and 7 for the integers and the strings) | [0189](docs/decisions/0189-a-table-is-represented-position-by-position.md) |
| A value reaches a host by a representation stated once: a segment, an Option's point (the zero), a string's bytes, `any` as Σ_T T (built, but a record by a host struct) | [0190](docs/decisions/0190-a-value-reaches-a-host-by-a-stated-representation.md) |
| What a call is lent, keeps and gives back is a formula, `b ↦ _`, and the default is the weakest (built but `GlobalLock`'s, items 4 and 6) | [0191](docs/decisions/0191-what-a-call-is-lent-is-a-formula.md) |
| A visitor's calls are its answer: `ordered` promises one after another; a cell whose every write is a natural is one (built) | [0192](docs/decisions/0192-a-visitors-calls-are-its-answer.md) |
| The browser is a layer over `js`, declared by the host's own names, checked against WebIDL, the browser and TypeScript's; first class, and Node not | [0193](docs/decisions/0193-the-browser-is-a-layer-over-js-declared-by-its-own-names.md) |
| A symbol the code generator leaves free may be a DLL's: `__chkstk` and `_fltused` are `ntdll`'s; Σ_RT(t) is computed, each generator compiled alone | [0194](docs/decisions/0194-a-symbol-the-code-generator-calls-may-be-a-dlls.md) |
| An argument's error is reported at its call, and a library's cell is a declared call | [0195](docs/decisions/0195-an-arguments-error-is-reported-at-its-call.md) |
| A tag is an element of its variant's set T_S, kept beside its integer; two sets' tags meet in no test, at β or, by unification, in the residual; a declared variant's result a claim on its tag; amends 0042 | [0196](docs/decisions/0196-a-tag-is-an-element-of-its-variants-set.md) |
| A conditional that writes m state binders is a join point, a φ of m names, what follows it once: the unit's component none, a record's its fields, a sum's or a function's pushed as before; what is known after it is what both arms know; a jump after a join is its arms' on IR_P, deciding nothing; a loop hands a record back by its fields | [0198](docs/decisions/0198-a-conditional-that-writes-is-a-join-point.md) |
| A window keeps what its scope could: an `Option` of a handle (NULL its none), a table of a constant length (a copy read, its length owed), each component read and written alone; a definition lent a slot is specialized to it, f(…, N, …) = f_N(…), and kept; a kept call is marked once, an argument with an effect bound | [0199](docs/decisions/0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md) |
| What a callback is lent is a fact only its host gives: a target's `spec f(…) (R)` with no body, a symbol of the logic in a `where`, an `ensure` or an `assert`; a callback's claim with a `where`; `winuser.message(m, w, l)`, asked by each reader of what lParam is the address of, `queued` by DispatchMessageA; raw sends in WM_APP's range, every other message a member; `size(r)` in a C call | [0200](docs/decisions/0200-what-a-callback-is-lent-is-a-fact-only-its-host-gives.md) |
| A handle is of the kind of what follows it: a window's class is a kind (`richedit.RICHEDIT`, made by its `Create`, `window` its HWND), a search and a block of memory too, an INIT_ONCE in `block`; a C call's argument may be a C string constant, a member indexed by a name; every kind has an Option | [0201](docs/decisions/0201-a-handle-of-what-follows-it-is-a-kind.md) |
| A choice in a tail is a tail when its arms are: `case`, the guarded choice and `if`, 𝔹 = 1 + 1 a sum; reverses 0015's "never under an `if`" and 0076's item 4 | [0202](docs/decisions/0202-a-choice-in-a-tail-is-a-tail-when-its-arms-are.md) |
| A header's set is a claim whatever it is of: the whole word, a target's name of a range, a lent buffer's elements and a map's values owed at the call, a table's, a map's and what is left in a lent buffer decided at the definition; a kept result in its header's set; amends 0028, 0072, 0170 | [0197](docs/decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md) |
| Staging is evaluation: ⟦·⟧ out of the trees into values and code, one join; claims are statements | [0203](docs/decisions/0203-staging-is-evaluation.md) |
| A line owes what it says, where it says it, read or not | [0204](docs/decisions/0204-a-line-owes-what-it-says-where-it-says-it.md) |
| A place is a static value, with three rules; a `var` may stand around a jump | [0205](docs/decisions/0205-a-place-is-a-static-value.md) |
| A compiled entry point states its sets | [0206](docs/decisions/0206-an-entry-point-states-its-sets.md) |
| The gate while the compiler is rewritten: answers, proofs and time, not bytes | [0207](docs/decisions/0207-the-gate-while-the-compiler-is-rewritten.md) |
| An ascription chooses no representation: a value the double word holds is E's (`square(n) / 2^40` in two words); completes 0150, amends 0034's (D) | [0208](docs/decisions/0208-an-ascription-chooses-no-representation.md) |
| A table of integer constants is static data: the program's one copy in read-only data, borrowed by every read, made never and released never, its facts its literal's; written once by each printer | [0209](docs/decisions/0209-a-table-of-constants-is-static-data.md) |
| Legality is decided before a representation is chosen: an operation the decision proved is Held through ρ (the double word, the unsigned word, the theory's expansion); an operation whose operand a residue changed is the ring's, `wrap`, ascribed its proven fact; a closed constant of U beside a residue or a value of U is U's literal; extends 0089 | [0210](docs/decisions/0210-legality-is-decided-before-a-representation-is-chosen.md) |
| A closed constant in U is the unsigned word's literal where the target realizes U: no supply to the rung, spelled exactly where an exact value demands it; the four exceptions beside the old rule removed; amends 0210 | [0211](docs/decisions/0211-a-closed-constant-in-u-is-the-unsigned-words-literal.md) |
| A normal form is the evaluator's residual, read back in J: `cmd/oro` stages each export by the evaluator to IR_A and reifies it into a core term printed by `core.ShowTerm` (NbE); a value bound where the residual needs it (ADR 0071 read backwards); built, normalform-2026-12-05, with the laws of a Boolean choice and its commuting conversions in the evaluator; the old reducer's deletion next | [0212](docs/decisions/0212-a-normal-form-is-the-evaluators-residual-read-back-in-j.md) |
| A range is a static set, `lo..hi` {k : lo ≤ k ≤ hi}, ∅ where lo > hi: erased by staging wherever it is (bound, passed, a loop's unchanging variable, a choice staging decides), refused where it would reach run time (a run-time choice of ranges, a run-time end) and ∅ has no `inf` or `sup`; Law S as erasure, sets as data (reflection) a maybe | [0213](docs/decisions/0213-a-range-is-a-static-set-and-erased-or-refused.md) |
| Legality per instance, representation per shape: legality decided on each entry inlined; on LLVM a definition of several calls of one class in one entry (the word's values, no truth value read) kept as one function at the hull of its calls' facts; the entry staged again deciding nothing, its claims believed, its operations held by their application's node, its kept calls owing nothing; P4's net and the first staging continued where anything fails | [0214](docs/decisions/0214-legality-per-instance-representation-per-shape.md) |
| A map's table grows with its contents, its capacity a bound: `map-grow` before each insert's claim, doubling past load ½ from at most 16 slots and never past `os.max_len`, a move to the release pass; a block whose fresh buffer result is stored into after it is not outlined | [0215](docs/decisions/0215-a-maps-table-grows-with-its-contents.md) |
| A map value into a buffer is its copy, the host's clone (Go `maps.Clone`, the JVM's copy constructor, a JavaScript `Map`; the LLVM layer's table and its keys copied), made at the first store into a cell holding it; a live map's table a buffer | [0216](docs/decisions/0216-a-map-value-into-a-buffer-is-its-copy.md) |
| A loop whose state stays static is run by staging, Fᵏ(s₀): the run, a finite trace to an exit, is the proof it ends from s₀; the fuel (4,096 rounds) the compile's budget, past it the loop is code; its invariant decided at each state, a refused round left to the loop as code; counted proven | [0217](docs/decisions/0217-a-loop-whose-state-stays-static-is-run-by-staging.md) |
| A bare name two scopes give, as two symbols, is refused where it is written, not where it is declared: the weakest rule keeping gluing and stability, in the open scopes (a target's modules and root); a program's module, one file under the language, keeps nearest-wins; amends theories.md §3.4 item 4 | [0218](docs/decisions/0218-a-bare-name-two-scopes-give-is-refused-where-it-is-written.md) |
| A host method that writes a value of the language is the function it computes, its receiver fresh: math/big's `z.Sqrt(x)` is `Sqrt(x ∈ big)`, `new(big.Int).Sqrt(…)`, an out parameter a result, a nil answer an Option by comma-ok, a `big` parameter taking any integer; not a handle, which would alias the language's shared `*big.Int` | [0219](docs/decisions/0219-a-host-method-that-writes-a-value-is-the-function-it-computes.md) |
| A target file is the language's static level, closed over the target, run as phase 0, its value the model: "a target may not declare" replaced by the phase distinction (Harper, Mitchell and Moggi 1990); a set former a static function from sets | [0220](docs/decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md) |
| A library fragment is a module of the target's colimit, its forms a module's, read by one dispatcher; it calls the target's declared API, a `host` template the exception | [0221](docs/decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md) |
| A throwing method is a Kleisli arrow of the exception monad: a declaration marked `throws` is its call alone, its result `result(B, error)`; the target states the run once, `repr throws host expr "try { ${r}0 = ${call}; … }"` | [0222](docs/decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md) |
| The `node` target is archived (hamza, 2026-12-11), amending 0193: Node.js runs the browser target's output as an engine; a program that reads files, or prints without a line break, is refused on JavaScript; the plain JVM target follows for Android's | [0223](docs/decisions/0223-node-is-archived-and-runs-the-browsers-output-as-an-engine.md) |
| A target may state a host's ≠, `realize `!=` = llvm.ne`, the one relation derived from a language operation, ¬ ∘ =, so a guard by it gives its arm the fact; amends 0088 | [0224](docs/decisions/0224-a-target-states-a-hosts-not-equal-the-one-derived-relation.md) |
| A host operation q : A → R realizes the language's where the operands' facts lie in A and the result's in R (JavaScript's `&` the and reduced into S₃₂), the narrowest chosen, one rule for every target; a first realization holds on the word and a constant outside it is refused; amends 0088 | [0225](docs/decisions/0225-a-realization-holds-where-its-result-is-in-its-codomain.md) |
| A target states its residues (`realize `*` = js.`*` wrap js.mul_wrap`, π ∘ op on every operand, its result's set the window of `repr wrap`), its shift and mask of x / 2^k (`repr shift 31 by …`), a word's rendering (a later `decimal`) and each sort's equality (`realize eq_string`), read off declarations' names until then; amends 0088 | [0226](docs/decisions/0226-a-target-states-its-residues-its-shift-and-its-equalities.md) |
| A variant's claim is its payloads', each under its tag, tag(v) ∈ C_j ⇒ slot_j(v) ∈ A_j, one formula at a call, a result, a binder and a component of any of them; a set read through its names wherever it is claimed; a finite union of ranges a set a program writes, a range or a separation of its hull; amends 0197 | [0227](docs/decisions/0227-a-variants-claim-is-its-payloads-each-under-its-tag.md) |
| A separation inside a former is its predicate lifted, F({x ∈ S : φ}) = {y ∈ F(S) : F̂(φ)(y)}: φ at a component, under its tag, ∀ over a table's elements; the base S is what a representation is chosen from, the claim a conjunct of the header's; a map's and a constructor's own refused; completes 0061 item 1 | [0228](docs/decisions/0228-a-separation-inside-a-former-is-its-predicate-lifted.md) |
| A replacement is a separation of the least set that holds its image, {e : x̄ ∈ S̄} = {y ∈ B : ∃ x̄ ∈ S̄ : y = e}: a shifted range its range, a·x + c its hull and a divisibility with no ∃, ÷ d its grid; a quantifier's set a set position; membership a test where the formula runs; builds 0061 item 2 | [0229](docs/decisions/0229-a-replacement-is-a-separation-of-the-least-set-that-holds-its-image.md) |
| A spec is a symbol of the logic with its defining equation, taken two deep, and a lemma a definition never run: proven once at unknowns, its conclusion owed at the end of each case, used by `assert L(ā)`, the rule of a call; each mention of itself owed at a smaller argument of one integer parameter; products expanded into monomials; builds 0145 L3 and L4 | [0230](docs/decisions/0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md) |
| A sort owes an order of its table's own elements, `c ∈ order.Preorder(elems(t))`, and promises them in it: `elems(t)` t's image, owed along t's indices and assumed as a predicate; a claim that calls a function with a loop proven at its elements, the call run in the proof's own region; a body that takes a function, or states an invariant under a promise, proven once and stored by its text; the prover's facts chosen by counterexample; completes 0177 and 0181 | [0231](docs/decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md) |
| Under `-checked` every claim is proven, run or refused: one not proven whose quantifiers range over finitely many integers is computed where it is stated, whatever states it, and is a fact after; a false one is refused, and one of every integer or of a `spec`; a claim known word for word is known; builds 0145 L6 | [0232](docs/decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md) |
| A spec that reads its table below its count is unchanged by a store at or past it, a frame read off its equation and no axiom; a ∀ is asked at what a spec is applied to; after a choice holds the arm taken's facts, whatever it answers; `sort.by` promises each x as often in its result as in its table; completes 0231 | [0233](docs/decisions/0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md) |
| A name a test gives a value is held by what the test shows, r(x) at the arm's head, and the taint of a use as a word stops there; a word against a constant past the words is decided, and its dead arm dropped; a rem −k is a rem k; a target renders the unsigned word by a later `decimal`, and windows' `io.print_int` is `decimal`; amends 0150, completes 0095 | [0234](docs/decisions/0234-a-test-narrows-how-a-value-is-held.md) |
| `decimal` is a library's function and ℤ's: `int.decimal`, a path no module shadows, the bare name its abbreviation; `num.decimal` written over it, at any size; no overloading: two functions of one name at overlapping sets glue to one or give an element two values, and a tag is what tells variants apart | [0235](docs/decisions/0235-decimal-is-the-integers-own-function-by-its-path.md) |
| A stable sort is a sort of the positions, by the comparison and then by themselves, a total order with no ties: `sort.places`, its promise `by`'s of another table; an `assert` stands before a jump, a statement; a claimed binder's computed end, `at ∈ 0..n - 1 = m`, is known to the intervals, as a new name's fact and never as the value's, which would prove itself | [0236](docs/decisions/0236-a-stable-sort-is-a-sort-of-the-positions.md) |
| A spec's equation is of its parameters' sets, x̄ ∈ S̄ ⇒ f(x̄) = e, and past them nothing is known of it; a lemma's choice may be by any claim, and a lemma used at a spec's value, each an unknown of the proof with its fact, refused in a loop's round; the sieve of Eratosthenes proven; corrects 0230 | [0237](docs/decisions/0237-a-specs-equation-is-of-its-sets-and-a-proof-may-be-by-cases.md) |
| A loop's integers live in objects that go round with it: on Go each result is written into an object no name owns, K spare ones carried as K more variables of the loop, K the most any path asks for at once, so a round makes none; a long product apart from its operands, a word's object Go's own; extends 0034, as 0100 on LLVM | [0238](docs/decisions/0238-a-loops-integers-live-in-objects-that-go-round-with-it.md) |

## Build commands

Module path is `oroboros` (local).

```bash
go run ./cmd/check                 # every check (gauntlet/check/README.md)
go run ./cmd/check -skip tooling   # everything but the host surveys
go run ./cmd/check -accept "why"   # keep this run's emission as the baseline, and log why
go test -timeout 40m ./core/ ./emit/ ./ir/...   # the compiler (ir passes go test's default 10 minutes)
go run ./cmd/build -target=go -o hello.exe examples/hello.oro   # a real binary
go run ./cmd/oro -target=go examples/native/dot.oro          # reduce to normal form
go run ./cmd/gen -ir dot.ir -name native examples/native/dot.oro go dot.go   # emit, and write the IR
go run ./cmd/intervals -v examples/table/sieve.oro go           # what the decision proves, and what not
go run ./cmd/portable examples/io/wc.oro                        # which targets accept a program, and why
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
| `ir/` | typing, the verifier (W1–W10), the printer and reader; the decision (`decide`, `interval`, `trip`, `sct`), the claims' prover (`prove`, `invariant`, `rank`), the representations (`words`, `big`, `limbs`, `shift`, `numbers`: N's scaled word, `doubles`: F64's realizations, `rho`), outlining (`outline`); `ir/plan` and the four printers `ir/golang`, `ir/js`, `ir/java`, `ir/llvm` |
| `presburger/` | the Omega test (Pugh 1991) and the simplex, complete over ℤ, the claims' prover's procedures |
| `emit/` | the target loader (`target`, `companion`, `alias`, `constend`, `hostdef`), its declarations' checks, the layouts (`layout`), the limb library and the theories as sources (`bigrep`, `biglimb`, `natentry`, `doublefunc`, `bignum.oro`), the inventory's tests; the old type checker and refinement layer deleted at step 5's 4b (reducerdel-2026-12-06) |
| `targets/` | target declarations, data and not Go: `go/`, `js/`, `browser/` (glues `js`, ADR 0193; `node/` archived, ADR 0223), `java/` (to be archived for Android's), `llvm/` (the LLVM layer, T_LLVM[Σ_OS]: `instructions` Σ_LLVM, `lang` ι's terms, `os` Σ_OS's headers, `str`), `win32/` (the windows family's base, ADR 0122: glues `llvm`; `os` the view over kernel32; Win32 by header, ADR 0126: `minwindef`, `winnt`, `windef`, `basetsd` the type names, `fileapi`, `heapapi`, `winuser`, `wingdi` … the functions), `windows/` (the x86_64 member: glues `win32`; its triple, LLP64's four names in `model.oro`, its address space, `x64.oro` the ISA's operations), `windows32/` (the i686 member: ILP32's four, `x86.oro`'s `divl`, `runtime "rt/i686.ll"`), `windows-v3/` (the x86_64 member at x86-64-v3, `cpu`, ADR 0142); `blas` and the `tutorial*` targets parameterize the normal form for the book |
| `lib/` | library modules: `os`, `io` (portable names over each host), `result`, `int` (ℤ's functions by their path, ADR 0235), `num` (`num.oro`: a number's decimal numeral; `num/` 128 bits and the older vectors), `win` (`print`, in the language's operators), `rt` (`i686.oro`: windows32's runtime, ADR 0123) |
| `cmd/` | `check`, `build`, `gen`, `oro`, `intervals`, `portable` |
| `examples/` | the programs: `io/` (`wc`, `count`, `jsonfmt`, `roundtrip`, `freq`), `os/` (`du`, `ls`, `wc`), `lines/` (`lines`, `ages`, `shape`), `json/`, `big/`, `hash/` (FNV-1a and CRC-32), `num/` (`ledger`, decimals), `int/` (meant to be refused), `kara/`, `tally/`, `u128/`, `native/` (the gauntlet's sources) |
| `gauntlet/` | hand-written references, `results/`, `check/` (the baseline), `differential/` (cases on four targets, proving their arithmetic unless `; checked:` says why), `conformance/`, `regen.txt`, `balance.py`, `surface/` (the surface's measurements) |
| `gauntlet/stdlib/` | the four host surveys (writing J through `jdecl`), `coverage.go`, `callbacks.go`, 24 acceptance programs, `tooling_test.go`, which checks every hand declaration against its host, and `win32hand_test.go`, Win32's against its prototypes |
