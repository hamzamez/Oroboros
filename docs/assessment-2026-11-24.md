# Assessment: sets became claims, the logic decided its first stages, six wrong answers were fixed, and the plan's last five items did not move

2026-11-24. Deliberately **not** an ADR. It follows [2026-11-20](assessment-2026-11-20.md).

Written under the rule (an assessment every ten days or 30 commits) at **four days and 54 commits**:
**24 past the rule**, the round's first process failure (§3.4). The round wrote **18 ADRs**
(0145–0162), **35 result documents**, **3 research documents** (logic, sets-are-claims,
integers-boundary) and [not-built.md](decisions/not-built.md), the list of every decision not built.

> **Short answer: the round settled what a set is (a claim, with ρ alone choosing the
> representation), built the logic's first three stages, and fixed six wrong answers. It wrote little
> Oroboros: the margin fell from 5.3 : 1 to 35.6 : 1 (§3.1). And the plan's items 2–6, the struct
> forms, the memory model, T1-4, the logic's later stages and TinyRetroPad's body, did not move.**
> - **Built**:
>   - **the logic, stages 1–3** (ADR 0145): formulas and `assert`, decided by polarity and the Omega
>     test; the array property fragment; a host's quantified `ensure`;
>   - **a set is a claim** (ADR 0147–0153): `Int` is ℤ at an entry point; the double word on every
>     host; an operation past the words held in ℤ and reported, not refused; JavaScript's pair where
>     it computes its uses; the one set checked where it claims;
>   - **the surface's open laws** (ADR 0154–0162): a call's sort claim at the call; integer
>     constants as elements of ℤ, held as each host's own; a claimed λ lifted; no binder of Σ_L; Σ_L as
>     what the language interprets; a program and its target sharing only Σ_L; a local named `fn`;
>     patterns as subsets, tuples as products;
>   - **the book**: chapter 0 written, chapters 1, 3 and 4 brought up to date, findings 103–127;
>   - **the check**: 62 → 14–17 minutes, its compile-time gate made to move only on evidence, its pair
>     pinned to one core.
> - **Six wrong answers found and fixed** (§3.3), every one by a book section or a program written
>   for the step, none by an existing test.

## 1. What the plans asked for, scored

**The plan in force** (hamza, 2026-11-20, "yes, reorder"; CLAUDE.md):

| # | item | outcome |
|---|---|---|
| 0 | the check, shortened | **Done** (checktime): 62 → 13.8–15.4 minutes, an accept after a pass 165 s |
| 0′ | a set is a claim, and ρ alone chooses | **Done**, with hamza's ten follow-ups: E on Go and the JVM, A, the book's §7.9, JavaScript's pairs and three gaps, the report, E as a loop variable, findings 110, 112, 120, 121, a constant the host's own, binders of Σ_L, Σ_L audited, the square |
| 1 | the logic, stages 1–3 | **Done** (logic2, logic3) |
| 2 | ADR 0136's struct forms and the memory model's decided parts | **P3 done** (ADR 0146, 2026-11-20). The struct forms, two segments lent at once and P4's `kept`: **not started** |
| 3 | T1-4, a buffer written in a λ | **Not started** |
| 4 | the logic, stages 4–6 | **Not started** |
| 5 | TinyRetroPad's body in J | **Not started, for the fourth round** |
| 6 | a table of integers of any size, a research note | **Not started** (on the plan since 2026-11-22) |

**Off the plan, each asked for by hamza** (2026-11-23 to 24): chapters 0, 1, 3 and 4; `gen -package`;
not-built.md and then its easiest items (ADR 0110's square, 0161, 0064, 0162 and its tuples); the gate's
rule and its pinned pair; the check's scheduling, measured and not built (qos).

The plan's items 0–1 were finished fast. Then hamza turned the work to closing the decisions'
open items one by one, easiest first, "a program is no longer a blocker". That was a deliberate
choice, and it found four of the six wrong answers. But nothing re-ordered items 2–6, which have been
next for four days.

## 2. What this round established

- **A set is a claim, and the representation follows from what is proven** (ADR 0150). A program
  states sets; ρ maps the proven facts to the word, the unsigned word, the double word or ℤ. A
  refusal belongs only at a sink, where a host demands a word. This made the old "consent" to the rung
  above unnecessary, and finding 116 dissolved.
- **A definition is a fresh symbol, in every reading**: to the refinement layer a kept call is
  `#call:f` (ADR 0160); against the target, a program and its target are the colimit of two theories
  over Σ_L, so a shared spelling identifies nothing (ADR 0161, Burstall and Goguen 1977); and no binder
  may bind an operation symbol (ADR 0159). Each was found as a wrong answer, and each is the same law.
- **The logic paid off beyond claims.** A `case` with no `else` has a last arm with no test because
  the logic proves Dₙ ⊆ Pₙ from the path's facts (ADR 0162). Built for `assert`, the same procedure
  decides exhaustiveness, so ℤ/7's seven arms emit six comparisons and the Chinese remainder theorem
  for 2 and 3 is a table the compiler proves complete.
- **Patterns are a Boolean algebra the types already were**: subsets, a partition, and for tuples
  finite unions of boxes, closed under difference.
- **A measurement on this machine has a factor for the kind of core.** `big-bits` costs 38.0 s pinned
  to a P-core and 73–75 s left to the scheduler. Pinning a pair cancels it by construction (pinned).
  Asking for full speed for every process shortens nothing when the check fills the machine (qos).

## 3. Are we on the right track

### 3.1 The balance of effort

| | 2026-11-19 | 2026-11-20 | **2026-11-24** |
|---|---:|---:|---:|
| **compiler** (`core`, `emit`, `ir`, tests included) | 103,782 | 106,603 | **116,205** |
| of which tests | 29,708 | 29,996 | **30,486** |
| `core` / `emit` / `ir` | 28,410 / 38,920 / 36,452 | 29,174 / 39,519 / 37,910 | **31,729 / 41,924 / 42,552** |
| Oroboros written (`examples/`, `lib/`, lines of code) | 2,884 | 3,419 | **3,689** |
| J outside that count: the book's programs (`docs/book/code`) | 3,254 | 3,778 | **4,399** |
| J outside that count: the LLVM layer (`targets/llvm/*.oro`) | 455 | 455 | **456** |
| **at the margin**, counted the usual way | 21.6 : 1 | 5.3 : 1 | **35.6 : 1** (9,602 : 270) |
| at the margin, with the J outside the count | 21.2 : 1 | 2.6 : 1 | **10.8 : 1** (9,602 : 892) |
| overall | 36.0 : 1 | 31.2 : 1 | **31.5 : 1** |
| (`emit` + `ir`) : `core` | 2.65 : 1 | 2.65 : 1 | **2.66 : 1** |
| hand declarations (`targets/*.oro`) | 5,952 | 6,203 | **6,299** |

`python gauntlet/balance.py a16f6652 HEAD` reproduces the compiler's rows and the language's; the
book's and the LLVM layer's are lines of code by the same rule, `.oro` files only.

**The margin is the worst since 11-19.** The round's work was the compiler's meaning of sets and the
logic, which is compiler code by nature, and the off-plan items were laws of the surface. Ten new
programs (the logic's seven, `closest`, `calendar`, `save-win`) and 621 lines of the book's programs
are the language written. TinyRetroPad's body, the program that would move this number, is
plan item 5.

**Where the compiler grew** (+9,602):
- `ir` +4,642: the double word and the taint (ADR 0149–0153), the square, the report;
- `core` +2,555: the logic's formers, the λ's lift, the binder and Σ_L laws, patterns and their boxes;
- `emit` +2,405: the logic's procedures (polarity, Cooper's elimination, the array property
  fragment), the sort claim at the call, the kept call as a fresh symbol.

The tests counted here grew by only 490 lines, because most of the round's tests are in `cmd/gen`
and `cmd/build`, which the script does not count.

### 3.2 Precision and performance

- **Provability**: **12,652 of 12,706** operations and **1,599 of 1,901** loops on the four targets,
  against 12,435 of 12,489 and 1,477 of 1,772. Every new operation is proven. Of 129 new loops 122 are:
  binary search's ten (a measure that shrinks from both ends) and `inz`'s `decimal` on JavaScript are new
  and unproven, and four older ones were proven (sieve-js's two, stein's two on JavaScript). Windows32 was **not measured** this round (no `-tier2` run).
- **Run time**: windows computes a loop over 2¹⁰⁰ 3.5× faster with its constant in read-only data
  (hostconst); JavaScript's and, or and xor past 32 bits 4.6× faster than through BigInt, by the split
  (split53). Nothing measured slower.
- **Compile time**: 1.00–1.07× the baseline in every run.
- **The check**: 14–17 minutes on an ordinary day. A 41-minute run was the gate pairing two compiles
  against low entries, which pinning removed, and a compiler step of 23 minutes, which did not recur and
  is not explained.

### 3.3 Soundness: the round's findings

**Six wrong answers**, each fixed with its planted fault:

1. JavaScript printed `4611686018427387904` as 4611686018427388000 (ADR 0156).
2. JavaScript read a literal table past its word rounded (hostconst).
3. `fn(`if`) { … }` captured the language's `if`, and a program compiled to `return 7` (ADR 0159).
4. A kept `fn lt(a, b) { a > b }` was read as `<`, and a guarded table read went past the table's end:
   **a memory-safety violation** (ADR 0160).
5. `fn big_of(x) { x + 1 }` was replaced by Go's inclusion, and `decimal(big_of(5))` printed 5
   (ADR 0161); on windows a kept `big_mod` crashed the limb pass.
6. A tag inside a tag's pattern was a binder: `'full('a)` matched `'full('b)` (ADR 0162).

Numbers 3–6 share one cause: **a name meant something by its spelling** where the algebra says it
was a fresh symbol. Each was found where a section of the book or a new program used a spelling an
existing test never had. No existing test found any of them.

**The book's findings 103–127**: 19 fixed, dissolved or built. Six open:
- 104, a read and a literal table printed as applications in a refusal;
- 107, a wrong argument refused first by the facts, *not investigated*;
- 111, a map read at a key of any size, waiting on a trigger;
- 113, an integer of any size at a windows export, waiting on demand (hamza);
- **117, a natural's division on JavaScript fails the IR verifier**, the compiler's own check failing,
  not fixed since 2026-11-21;
- 119, a table of integers of any size, plan item 6.

### 3.4 Process: six things

1. **The assessment came 24 commits late.** The rule's counter was not watched while the work ran
   item by item. It is cheap to check at every commit (`git rev-list --count`).
2. **Full checks started with known defects.** Three times a 15-minute check ran on a tree that a
   one-minute check would have refused: a test expectation still wrong (apart), a refused book example
   named `.oro` (localfn), and two book blocks quoting the wrong function prefix (patterns). The fix
   is an order: the new tests alone, then `docs/book/check.go` on each changed chapter, then the
   full check.
3. **Two planted faults were not witnesses.** Gauss's residues compiled with the square's fault
   planted (F12 proved the index), and dropping a whole box made the arms after it look dead, so the
   fault showed as a refusal. Both were caught because the witness test ran with the fault and was read.
   A witness must show the *wrong answer* the rule prevents, not just some failure.
4. **Statements to hamza ran ahead of the measurement.** I said `-retime` could not record a lucky
   value, and that an accept would stop the gate's re-timing; both were false, and both were
   corrected in the next message. The first comparison of the scheduling experiment was against the
   day's other runs. Only the control, run in the same window, could decide it, and it reversed
   the expected result.
5. **Three commits were verified by part of the check**: a one-test change after chapter 3's full
   check, the local `fn`'s rename (compiler and book steps), and the pinned pair (emission and the
   check's own tests). Each said so in its result, and a full check later passed on a tree containing
   each.
6. **The plan stopped being the order of work.** Each off-plan item was hamza's request, and closing
   not-built.md easiest first found four wrong answers. But TinyRetroPad's body has been deferred for
   four rounds, and the margin shows it.

## 4. What is left

- **The plan's items 2–6**, unchanged: the struct forms and the memory model's decided parts (two
  segments lent at once, P4's `kept`) with TinyRetroPad's modules; T1-4; the logic's stages 4–6;
  TinyRetroPad's body; the table of integers of any size.
- **Finding 117**, the verifier failing on JavaScript's natural division: the compiler's own
  invariant broken.
- **not-built.md**, 56 rows, most waiting on a trigger. The small ones the round's work brought near:
  - membership as a test in a computation, `if x ∈ 0..9 { … }` (ADR 0061): χ_S is built for patterns;
  - the defect ADR 0119 names, an `abandon` arm in a borrowed buffer's code;
  - a tag inside a tag's or a tuple's pattern.
- **Owed from this round's results**, each named in its result: `big-bits`' compile-time entry,
  corrected at the next accept that flags it; the compiler step's 23 minutes; a dense set of literals
  as a host `switch` (patterns).
- **Set aside for hamza**, as at 11-20: the middle strength's word, a law a callback obeys, a function
  a host returns, the variadic of places, a C string from Win32, a table's element by its set on LLVM,
  `__chkstk`.

## 5. The next plan (for hamza)

1. **Finding 117**, ahead of the rest: an IR verifier failure is a compiler defect, open three days.
2. **Membership as a test** (ADR 0061's χ_S in a computation), small, its algebra built this round.
3. **The plan's item 2, then 5: TinyRetroPad's body**, module by module, each module bringing the
   struct form or the memory-model piece it needs (ADR 0136, two segments, P4). This is the program the
   compiler work has been for since 11-17, and the round's balance is the cost of not writing it.
4. **The plan's items 3, 4 and 6** after it, as ordered.

### Deliberately not next

- **More of not-built.md by ease alone**, until TinyRetroPad's body has begun: the round showed the
  method finds defects, and also that it postpones the program.
- **Pattern forms past this round's**: a tag inside a tag's or a tuple's pattern, loop-arm patterns,
  `try`'s handlers, until a program needs them.
- **The check's scheduling**: measured, nothing to build (qos).
- **Anything in the earlier lists' "deliberately not next"**, which stands.

## 6. The one sentence

The round made the language's laws exact and found six wrong answers doing it, but wrote the
compiler ten lines for every line of Oroboros, so the next round should fix finding 117 and then start
TinyRetroPad's body.
