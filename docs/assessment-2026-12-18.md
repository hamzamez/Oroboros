# Assessment: a grammar library, the check cut to its tiers, and what compile-time notation waits on (2026-12-18)

Taken at hamza's request ("we stopped at the assessment, so write it"), and due by the rule: 27 commits since 9f4f129e
([assessment-2026-12-17b](assessment-2026-12-17b.md)), the plan set 2026-12-17 (the third) half done and the round grown around it.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, Go's packages, a program needing each | **`head` and `flag`** (033f8755, [golibflag](../gauntlet/results/golibflag-2026-12-17.md)), before the plan was reset; **the next program: none** |
| the reset's 1, `lib/grammar` (ADR 0246) | **Done**: a JSON grammar written in J first, with no recursion needed (3238ec95); the graph read of a rule (4cc0a716); a payload's set as the variant's parameter (ADR 0247, 4ac2d049); `lib/grammar`, a PEG as a module a program calls, JSON at 53 MB/s (5fac830e) |
| 2, the row's code generation | **Not started** |
| 3, the run with storage, further | **Not started** (the refusal's values run by staging, the last plan's item 2, built: a22c0bc2, b0ab6440) |
| found: the check's cost | **Grew into the round's main work**, at hamza's asking: a license and a comment no longer rerun the compiler (0f84d05c); the target loaded once a process and written above, not copied (ceace6f6, 952a73c2); a host build read back when its inputs were built; the random tests sampled in a plain run; tooling split; **a plain check is the light tier** (ADR 0248, 2216f711) |
| found: faults the checks met | **Four, fixed**: the mask a `mod 2^64` became, re-rooted (fc184d40, made the round before, found by a seed); `false at:` naming values the refusal did not (finding 328, 1373eabb); a guard's π typed wider than its source's row (233d4760, seed 350342900); a guard's name read as an atom of its source's loose box, breaking a law (e1d0b215, seed 1061664131893). And the instance store's trim, which removed nothing inside the desktop app for nine days (16 GB) |
| found: research | **The tower** (tower-research, ADR 0246); **notation as a static function of a block of text** ([literals-research](literals-research.md)), its first step measured; MLIR read against both |

## 2. What this round established

- **A grammar needs no recursion.** JSON's grammar was written with rules called by number, the parse a machine loop with one
  stack, each semantics a fold over postorder events (tower-research §3.3, confirmed by a program).
- **Selection by dependencies does not select here.** Each of the 490 heavy tests was run alone with coverage and Go's test log,
  and sixty commits replayed against what each read: a compiler commit reruns 99% of their time at the median. Every test runs the
  compiler's whole path. And the tests do not repeat work: cmd/gen's 2,069 compiles were of 2,057 distinct inputs.
- **So a plain check is a tier, not a selection** (ADR 0248): the sweep of every program on every target, byte for byte, plus the
  light tests at each commit; the heavy tests before each merge.
- **An allocation profile is not a time profile.** Three designs built on where the bytes went bought nothing in time: the
  prover's conversions keyed by structure (3.5× fewer, CPU the same), a folder per compiled program (a load-time artefact), lazy
  congruence (sound, slower: 95 and 80 s against 72 and 62). Each was measured alternated and reverted.
- **Compile-time evaluation stops at buffers.** A static loop over plain values folds; the same loop writing a `var` table stays a
  run-time loop. So a text fully known while compiling is still parsed at run time (867 lines of Go, 24 loops, for a JSON constant),
  and CRC-32's table is built at every run. Every notation evaluated at compile time waits on this, and so do such tables.
- **A notation is a static function of a block of text** (literals-research): `f(args) { w }` is the application `f(args, w)`; a fixed
  extent rule makes any set of notations compose with no analysis; counted fences make quoting total; a code result is second-order
  abstract syntax. MLIR's custom assembly per operation is that discipline at scale.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 9f4f129e HEAD`: **26.4 → 25.8 : 1**. The compiler 155,185 → 156,468 lines (`emit` +511, `eval` +216,
`ir` +287, `core` +269), the tests +347. The language's programs **5,883 → 6,053**: `lib/grammar.oro` and the JSON grammar. The
largest is still `trp/window.oro`, 224 lines. The balance moved the right way because the round wrote its grammar in the language.

### 3.2 Precision and performance

- **Proofs**: 6,320 of 6,322 operations, 1,388 of 1,511 loops, the counts grammarlib set and nothing since changed.
- **Run time**: no step measured a program; the standing measure stands at π 1.06–1.07 and Catalan's numbers 1.28 times Go by hand.
- **Compile time**: noted at 1.30–1.53 times the baseline in the round's runs, every one on a machine in use; **owed**: `-timing` on a
  quiet machine. JSON's grammar compiles in 3.3 s (the rules' graphs and the intervals, grammarlib).
- **The check**: a plain run about 35 → 21½ minutes before the tier; with it, the compiler step's light tier 10m46s cold (19m50s for
  every test); **owed**: its time warm on a compiler commit. From scratch 22–26 minutes. A Go load 276 → 2.9 ms.

### 3.3 Soundness: the round's findings

No wrong answer was found. Four faults, each a refusal or a lost representation of a correct program, three found by random
search in runs from scratch that had nothing to do with them:
- **a mask re-rooted** (random residues): fixed where every mask Fuse writes is marked;
- **`false at:` naming values it did not speak of** (the book's finding 328);
- **a guard's π typed wider than its source's row** (random guards): the double word's expansion wrote x into a word's row and left
  the π beneath it the double word's interval;
- **a guard's name read as an atom** (the law of a value read where a test has named it): the sum's shape fixed; **the product's
  shape, at the older seed 175042622890, still fails**, a product of two unknowns being an atom of the relational term.

And a tool's: the instance store's trim called `os.RemoveAll`, which fails on every entry inside the desktop app's redirected
`%LocalAppData%`; nothing tested the trim.

### 3.4 Process failures

1. **The check ran on prose.** A license and comments ran the compiler step for 25 minutes before the check's keys were fixed; hamza
   said it twice.
2. **Designs recommended from an allocation profile.** The structural memo and lazy congruence were each argued from where the
   bytes went, and the first profile of a folder's cost was taken under load. Time first, alternated, then build.
3. **A test file overwritten.** A heredoc wrote two new tests over `emit/loadmemo_test.go`'s; the plant census caught it.
4. **The tree edited during a check.** A test was fixed while the book step still ran; that run was discarded.
5. **An oracle that did not do what it checked.** The load memo's emission test compiled without the sweep's `-checked`, and its
   first finding was its own mistake.
6. **A path nothing ran.** The instance store's trim had no test; it failed silently for nine days, found by a disk at 99%.

### 3.5 Direction

The round built the language's first library in its own notation's direction (`lib/grammar`) and made the check fit a working day.
Go's packages, the standing goal, had one program (`head`, `flag`) and then none for the fourth round running; the standing measure
did not move. The next plan puts a program first, as the rule says, and the step every notation waits on second.

## 4. The decisions

- **ADR 0246**: a grammar is a module a program calls; J's syntax stays J's (hamza: "yes, library first, no user syntax").
- **ADR 0247**: a payload's set is the variant's parameter, applied (hamza: "yes, accept the shorthand").
- **ADR 0248**: a plain check is the light tier (hamza: "Yes to both").
- The license: MIT, with a permission for what the compiler writes; TinyRetroPad stays Apache 2.0.
- **The literal form is not decided**: hamza, 2026-12-18, "we may discuss the syntax later, when that time come let me know". Its
  research is [literals-research.md](literals-research.md); its first step, compile-time buffers, is in the plan, and the
  discussion is due when that step is built.

## 5. The next plan

By dependence, a wrong answer first (none known), a program first among the rest:

1. **Go's packages, the next program.** A program the corpus does not have, written in J first, what fails named before anything is
   built. Proposed: a base64 encoder and decoder of standard input, Go's `encoding/base64` declared for it, its claim
   `decode(encode(s)) == s` proven where the logic can (a codec is a pair of homomorphisms whose composite is the identity). hamza
   may name another.
2. **A guard by `&&` read as branches.** `if a && b { e } else { f }` is `if a { if b { e } else { f } } else { f }`, a Boolean
   algebra's law, so each conjunct names its value on the arm as a guard alone does. Today the arm tests a boolean join and no π of
   either value stands there: the judge's gap under `if a && b` (record-2026-12-16) and a guard `x > 2⁶² && x < 2¹²⁵` held in ℤ
   (checktrim) are the two findings that ask.
3. **Compile-time buffers.** A loop over a table the program makes, run by staging where every index and value is static: a buffer is
   linear (R0–R4), so its stores are functional updates of its one copy. Measured on CRC-32's table (built at every run today) and on a
   JSON text parsed at compile time to a constant. **When built, the literal form is hamza's to discuss** (§4).
4. **The row's code generation**: the leaf as LLVM's own wide product over a zero-padded slot (kernels-research §7 item 2), measured
   on Catalan's sizes and π's. The standing measure stands on it.
5. **The run with storage, further**: a host's own storage (a table a host hands back), and the interpreter's table bound.
6. **The law's product shape** (seed 175042622890): a guard on a product of two unknowns, the relational term's atom.

And when by: the light tier's time warm on the next compiler commit; the book's findings 325 (a sort's count of a static table), 326
(a refused induction printing `…`) and 327 (termination not reading a callee's `ensure`), each at its chapter's turn; the kernel's
pools (9.6 GB before a restart), watched, the stores moved out of `%LocalAppData%` if they grow again.

### Deliberately not next

The literal form and any user syntax until compile-time buffers are built and hamza has discussed it; reader macros, a replaceable
reader, productions added to J's grammar; MLIR as a host or as the compiler's infrastructure; J's reader, the IR's text and the passes
as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a structural conversion memo, lazy congruence
and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS;
overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two numerals (measured); Karatsuba in place until
a program reaches it.

## 6. For hamza

1. **The next program for Go's packages** (plan item 1): base64, or one you name.
2. **The literal syntax**: not now, by your word; I will bring it when compile-time buffers are built (plan item 3).
3. **The instructions' flag**: its default (an x86-64-v3 member by default, or v1 with a run-time test), waiting since 2026-12-17.
4. **A quiet machine for `check -timing`**: compile time read 1.3–1.5 times its baseline in every run this round, all under load.
5. **Push**: main is at e1d0b215, which passed the check from scratch.
