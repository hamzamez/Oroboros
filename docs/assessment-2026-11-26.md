# Assessment: the windows toolchain finished, a callback's buffer, the sort, and the logic's first theory

2026-11-26. Deliberately **not** an ADR. It follows [assessment-2026-11-24b](assessment-2026-11-24b.md).

Written at hamza's request ("now, plan, do the assessment"), at **27 commits in two days**, inside
the rule. The round wrote **12 ADRs** (0167–0178), **20 result documents** and **four research
notes** (callbacks-buffer, sort, sorted, preorder).

> **Short answer: every item of the last plan is done, and the plan in force moved two items: T1-4
> (a buffer written in a λ under an ordered host) is built, and the logic's stage 4 is half built.
> The windows toolchain is LLVM's alone, and a windows build reads nothing else. TinyRetroPad's
> LoadStartupFile is in J. The sort is the language's, one function on every target. Its proof
> stopped at the merge: transitivity's instances pass the budget, and the way out, a total preorder
> read through an integer rank, is a research note hamza approved. Two wrong answers shipped earlier
> were found and fixed (the book's 134 and 139), and two more were introduced and caught before a
> commit. hamza's questions on chapters 5 and 7 found four rules the book states as principles that
> were never decided: each is now a decision (§2.3).**
> - **Built**:
>   - **the windows toolchain**: `lld-link` (ADR 0167) and the import libraries from the program's
>     own declarations (ADR 0169); a build 1.8–2.0 s → 0.12–0.25 s;
>   - **TinyRetroPad's LoadStartupFile** (ADR 0168): a buffer holding a 0 is a C string, the ∃ of
>     its NUL decided by a witness;
>   - **the table field's copy released** (fieldfree): 100,000 calls 772 MB → 4–6 MB;
>   - **T1-4** (ADR 0170–0172): a table's set a formula owed at a call; a buffer lent to an ordered
>     host's λ; a callback over a table a fold over a prefix of it; counting sort and a histogram;
>   - **the sort** (ADR 0173): `lib/sort.oro`'s stable merge sort, `freq` on it;
>   - **the words audit's second pass** (ADR 0174–0176): `cdecl`, `jump` withdrawn, `over` reversed
>     to the arrow, a rule at a host's argument its extension;
>   - **the logic's stage 4, first half** (ADR 0177, 0178): an invariant over a buffer the loop
>     writes (McCarthy's read over write), a function parameter's set an arrow and a pure one a
>     symbol of the logic, congruence and Ψ-local instances (proven, sorted-research §3.1),
>     Hoare's procedure rule, a sorted copy proven once.
> - **Not built**: the merge (§4), and the plan in force's items 5 and 6.

## 1. What the last plan asked for, scored

| # | item | outcome |
|---|---|---|
| 1 | `lld-link` | **Done** (ADR 0167, [lldlink](../gauntlet/results/lldlink-2026-11-24.md)) |
| 2 | a `-timing` run on a quiet machine | **Done** ([timing](../gauntlet/results/timing-2026-11-25.md)): 1.08× the table, the first sweep's 8 suspects none in the second |
| 3 | TinyRetroPad's LoadStartupFile | **Done** (ADR 0168, [trpload](../gauntlet/results/trpload-2026-11-25.md)), by the algebra's better form: a buffer holding a 0 goes back to Windows as a C string, where the plan's decode into a `String` is partial and no program needs it |
| 4 | the table field's copy released | **Done** ([fieldfree](../gauntlet/results/fieldfree-2026-11-25.md)) |
| 5 | import libraries from the declarations | **Done** (ADR 0169, [implib](../gauntlet/results/implib-2026-11-25.md)) |
| 6 | the plan in force's items 3, 4 and 6 | **3 done** (T1-4: ADR 0170–0172); **4 half done** (the sort, its theory, the arrow, the copy; the merge refused, §4); **6 not started** |

**Off the plan**, each at hamza's word: the words audit's second pass (ADR 0174–0176), ASCII as
valid UTF-8, finding 140, and today's four questions on chapters 5 and 7 (§2.3).

## 2. What this round established

### 2.1 A theory is proven once, and a call owes its interface

- **A callback is a region of the call, and a fold over a prefix of its table** (ADR 0172). The
  host's j-th call is on a(j), so the λ's parameters take a's set and its activations number at most
  len(a): a count, a bound and a set, all from one promise.
- **A comparator's law is the interface between a theorem and its uses** (ADR 0177): proven per
  call, the law never helps (an arithmetic comparator proves its facts directly, an opaque one cannot
  prove its law), and every call proves the sort again. Proven once, in the theory of a total
  preorder, c uninterpreted, a call owes the three laws and gains the theorem. That is ADR 0035's
  "a library is a theory checked once", for a theorem.
- **A table is a function symbol of arity one** (ADR 0178), so a pure comparator is the same algebra
  at arity two: congruence over its applications, a ∀ over its arguments instantiated at the
  sequent's terms. `pure` is the license, since congruence is false of a λ that writes a cell.
- **The instantiation is complete over every triple of the arguments, not the terms present**
  (sorted-research §3.1): the three-point cycle is its counterexample and now its test.

### 2.2 The cost of a theory is its instances, and the algebra has a cheaper reading

The merge's steps need transitivity at |V|³ = 4,913 to 17,576 triples, past the budget in 44
sequents. A total preorder is the pullback of ℤ's order along a rank, so where c is only compared
with 0, c(s, t) ⋈ 0 is ρ(s) ⋈ ρ(t), and transitivity is ℤ's own (preorder-research §1). The license
for that reading is a theorem, φ ⊨ T≲, which the logic proves once, so soundness rests on a proof,
and `Preorder(S)` is the program's abbreviation (hamza, 2026-11-26: "Agreed to all three").

### 2.3 Four rules the book stated as principles were never decided

hamza read chapters 5 and 7 and asked why each holds. Each answer was that nothing had decided it:

| the book | what was there | what the algebra says | hamza |
|---|---|---|---|
| §5.7 "`==` compares integers, and nothing else", since "the hosts do not agree" | a deferral (strings.md §4: equality "could be Tier 1 … nothing needs it"), restated as a principle; `Bool` refused for no reason given | equality is the diagonal Δ_S, derived for every first-order sort by its construction (Σ\*, products, sums, tables, maps, ℤ[1/10]); refused only on functions, where it is undecidable | "agree" |
| §7.1 "both sides must be known when the program is compiled" | ADR 0067's lexical notation, `(pow 2 k)` generalized; no "Why not" against a run-time power | b^n is the monoid homomorphism (ℕ, +, 0) → (ℤ, ·, 1) sending 1 ↦ b, n ≥ 0 its domain, square-and-multiply its computation, an exact interval | "agree, the IR operation" |
| §7.2 `mod` printed as an immediately applied closure on Go and JavaScript | a host template: realizations on Go, JavaScript and the JVM "found by spelling until restated" | a mod m = rem(a, m) + m·[rem(a, m) < 0], one term over `%` on all four hosts: `mod` is defined, not primitive, and folds per instance (a ≥ 0: `%`; m = 2ᵏ: a mask) | "agree" |
| §7.10 "checked when the program runs, where the compiler could not prove it" | the compiler can prove `wide`; a result end past the word never reached the decision, and the fit checks the program's one set (sign and 81 bits) rather than the claim (0..2⁸⁰) | a claim is decided where decidable, as ADR 0072 decides every other: proven, its check is dead; unproven, refused, and trapped under `-checked` at the claim's own set | "agree, the uniform rule" |

The fourth is a soundness defect: a value in (2⁸⁰, 2⁸¹) passes the check of a claim it violates.

## 3. Are we on the right track

### 3.1 The balance of effort

| | 2026-11-24 | 2026-11-24b | **2026-11-26** |
|---|---:|---:|---:|
| **compiler** (`core`, `emit`, `ir`, tests included) | 116,205 | 117,852 | **122,210** |
| of which tests | 30,486 | 30,574 | **30,892** |
| `core` / `emit` / `ir` | 31,729 / 41,924 / 42,552 | 32,701 / 42,416 / 42,735 | **33,789 / 44,458 / 43,963** |
| Oroboros written (`examples/`, `lib/`, lines of code) | 3,689 | 3,721 | **3,809** |
| J outside that count: the book's programs (`docs/book/code`) | 4,399 | 4,560 | **4,843** |
| J outside that count: the LLVM layer (`targets/llvm/*.oro`) | 456 | 458 | **458** |
| **at the margin**, counted the usual way | 35.6 : 1 | 51.5 : 1 | **49.5 : 1** (4,358 : 88) |
| at the margin, with the J outside the count | 10.8 : 1 | 8.4 : 1 | **11.7 : 1** (4,358 : 371) |
| overall | 31.5 : 1 | 31.7 : 1 | **32.1 : 1** |
| (`emit` + `ir`) : `core` | 2.66 : 1 | 2.60 : 1 | **2.62 : 1** |
| hand declarations (`targets/*.oro`) | 6,299 | 6,417 | **6,439** |

`python gauntlet/balance.py 6ca018a4 HEAD` reproduces the compiler's rows and the language's.

**The 88 lines are the sort, TinyRetroPad's file module and two callback programs**; `freq` shrank
from 202 to 171 lines, its hand-written sort replaced by the library's. The margin is the round's
fact: the logic's first theory cost `emit` +2,042 and the callbacks' buffers `core` +1,088 for programs
of a few dozen lines each. The prediction of the last assessment, that TinyRetroPad's next module
would cost less, held: LoadStartupFile needed one form (ADR 0168), and the round's cost went to the
logic, which no module asked for but the sort's proof did.

### 3.2 Precision and performance

- **Provability**: **13,033 of 13,087** operations and **1,672 of 1,976** loops, against 12,660 of
  12,714 and 1,600 of 1,902: every new operation proven, 72 of the 74 new loops.
- **Run time**: the windows build 1.8–2.0 s → 0.12–0.25 s; the table field's copy 278 → 33 ms over
  100,000 calls; the language's sort 1.7–2.9× the hosts' stable sorts (sort-research §5).
- **Compile time**: judged once, on a quiet machine, 1.08× the table, no compile slower. Noted since:
  1.08–1.16×. **The logic's sequents are the new cost**: the sorted copy compiles in 28 s, the
  merge's refusal in 39 s, and the copy's test is the compiler step's heaviest, about 14 min; the
  longest group 19 → 23 min.
- **Emission**: byte-identical except five accepts, each a new program or the sort replacing
  `freq`'s (ACCEPTED.md).

### 3.3 Soundness: the round's findings

- **Two wrong answers shipped earlier, found and fixed**:
  - 134, a dropped argument took its marks: `fn g(x ∈ 0..15) { 0 }` accepted g(20)
    ([tableset](../gauntlet/results/tableset-2026-11-25.md));
  - 139, an unread call whose λ writes a cell was dropped, printing k as 0
    ([over](../gauntlet/results/over-2026-11-25.md)).
- **Two introduced in this round and caught before a commit**:
  - congruence over every application of a free function, unsound for a λ writing a cell; the
    license is `pure` (puresym);
  - a pure arrow's constant-bound `ensure` decided by nothing: `ensure r > 0` compiled and printed −8,
    caught by the full check (sortedcopy).
- **A true invariant refused**: `invariant b[0] == 0` over a zero fill, pinned refused by an old test
  (bufinv).
- **One found by reading, not yet fixed**: a claim above the word checked at the program's one set
  (§2.3, the fourth row).

### 3.4 Process: seven things

1. **A reason in the book is a claim, and four were not.** §5.7, §7.1, §7.2's printing and §7.10
   each gave a reason that no decision held: a deferral became a principle, a notation a limit, a
   template the meaning, an approximation a necessity. The rule to keep: **a refusal or a limit the
   book states cites the decision that makes it, or says it is not built.** Chapters 5–7 are
   rechecked against that rule as they are brought up to date.
2. **A rewrite that reroutes claims must carry every kind the old route decided.** The pure-arrow
   route took a definition's claims from the interval route and dropped the constant bounds the
   interval route had decided (§3.3). It is the dual of "a relation relaxed for one check weakens
   every check that reads it": **a route moved loses what the old route decided unless each kind is
   named.**
3. **A license before a generalization.** The first build of n-ary congruence widened every free
   function's application, and only then asked what made it sound. The algebra said `pure` before
   the code did.
4. **A witness that proves nothing is no witness.** Purification's small witness was proven with the
   fault on, so it was removed; the fault's witness is the copy, and the merge's entry failure
   before purification is recorded as not isolated.
5. **Fourteen watchers on one background job**: each Monitor's expiry re-armed, none stopped, until
   hamza showed the pane. The job notifies on exit; the rule is in memory.
6. **The ADR index stopped at 0171**: six decisions unindexed until 0178 was written. A list's
   coverage is a claim (the last assessment's lesson, again).
7. **A heredoc ate `\n` twice more**, despite the memory: a script with escapes is written with the
   Write tool, never through bash.

What went right: every plan item done in order, a `-timing` run made at last, each step's new tests
then its chapters then the full check, and every refusal of the merge measured before a way out was
proposed.

## 4. What is left

- **The merge**, and with it `sort.by`'s `ensure` (ADR 0177 item 1), the run table (item 4), and
  binary search after the sort.
- **The plan in force**: item 5, TinyRetroPad's body (find and replace with P4's `kept`, the nested
  record, the inline array, two segments lent at once); item 6, a table of integers of any size.
- **Today's four decisions** (§2.3), each an ADR, its build, its conformance cases and its chapter.
- **The 26 host templates that are closures** (12 on Go, 10 on JavaScript, 4 on the JVM, of 731):
  each a host primitive taken as is, or a term over the host's operations the IR should see.
- **Owed from this round's results**: an `assert` with a ∀ over a buffer its scope later writes
  (refused as a closure, sortedcopy); the copy's 28 s (the index sort's instances at every pair);
  `elems(a)` at a program's arrow read as no bound; a call reading an inlined definition's result
  length (bufinv).

## 5. The next plan (for hamza)

In order, a wrong answer first, then the work in flight, then the operations by size:

1. **A claim above the word, decided uniformly** (§2.3, the fourth row): every end of a result's set
   decided on the IR's ℤ̄ intervals then the logic; a proven claim's fit removed; an unproven one
   refused, and trapped under `-checked` at the claim's own set; `big-sign`'s expectation moves to
   `-checked`. ADR, chapter 7 §7.10.
2. **`Preorder(S)`** (preorder-research, decisions 1–3): a separation over an arrow; `set F(x̄) = e`
   built as j.md specifies; the rank keyed on φ ⊨ T≲, with its two faults; `lib/order.oro`; **the
   merge proven once**, then `sort.by`'s `ensure`. Chapter 17, and the chapter that teaches sets.
3. **`mod` as the language's definition** over `%`, its per-instance folds, the JVM's `floorMod`
   kept only if measured faster; then the other closure templates, each a primitive or a term.
   Chapter 7 §7.2.
4. **`^` as an IR operation**: its interval rule in the decision, `where n >= 0`, the host's exact
   power or square-and-multiply. ADR, chapter 7 §7.1.
5. **Equality as the diagonal**: derived for every first-order sort, realized by each host's equality
   where it computes the diagonal; refused on functions with that reason. ADR, conformance cases on
   four targets, chapter 5 §5.7.
6. **Chapters 5, 6 and 7 brought up to date** with items 1, 3, 4 and 5, and read against §3.4.1's rule.
7. **Then** the run table and binary search, and the plan in force's items 5 and 6.

### Deliberately not next

- **Hashing and maps keyed by strings**, the gauntlet's windows walls: equality first (item 5), then
  the hash as a function respecting it, with the program that asks.
- **Order on strings** (lexicographic) and the ℕ-action of other monoids (repetition, modular power,
  matrix power): each with its program.
- **The algebra of sorts' operators** (∪ ∩ ∖ on separations): no program asks.
- **The logic's stages 5 and 6** (`spec`, recursive `lemma`, `-checked` running a bounded ∀): after
  the merge.
- **Anything in the earlier lists' "deliberately not next"**, which stands.

## 6. The one sentence

The round finished the toolchain and the callbacks' buffers and gave the logic its first theory,
proven once and owed at a call; it stopped where the theory's instances outgrew their budget, and
the way past is the algebra's own, a preorder read through a rank. hamza's reading of the book found
four limits nobody had decided, and the next round decides them.
