# Assessment: the book's findings, a hash's size, and quoted-printable (2026-12-21, night)

Taken as the plan set by [assessment-2026-12-21e](assessment-2026-12-21e.md) ends: 30 commits since b4a82eed, the book's three merged among them, its three items done, the
third with one program in the corpus and the other stopped at a wall.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, the book's findings | **Done** ([unitjoin](../gauntlet/results/unitjoin-2026-12-21.md)): 342 and 343 said in the program's words; 344 a choice whose unit came first, a wrong acceptance, fixed with a host call declared `()` that was no unit; B37's list of what is not built answered (L171); the eval gate reads chapters 22 and 24, 98 compiles |
| 2, a hash's size | **Done** ([hashsize](../gauntlet/results/hashsize-2026-12-21.md)): a `spec` of the Hash (ADR 0256 item 4), stated by each digest's constructor; totp's check is a proof |
| 3, two programs | **One, and a wall** ([qp](../gauntlet/results/qp-2026-12-21.md)): `qp`, whose laws found a defect of Go's Writer; the suffix array's interval needs the frame of a host object, the memory model, hamza's |

## 2. What this round established

- **A check of one element is no check of a set.** The join took a choice's shape from its first arm, and with `()` first never asked
  the others: a join is commutative, and a rule over its arms is a rule over all of them. The book met it through a host's Option,
  whose `'none` comes first; the corpus held one program it had let through (`certified`).
  The random search of host calls found the same fault in `==` the same night: a String beside a host's text was refused when the
  String was the program's and let through to the verifier when a host call had made it, `args[0] == strings.ToLower(s)`. Both rules
  now state the relation of the two sides.
- **A value has one representation per sort, or two checks disagree.** The unit was the empty product and, from a host call declared
  `()`, a value of no sort. The claim of `()` read the first, so `fn s() () { flag.Parse() }` was refused; the printer read the second,
  so two browser entry points returned the line they printed. One rule at the source, a call declared `()` answers `()`, fixed both.
- **What never changes of an object is a spec, and what changes is an epoch.** A hash's size is a function of the object's name, so it
  survives every Write and Sum; an Index's text changes by `Read`, so it cannot be a spec, and as an epoch's it does not survive an
  unrelated call. The difference between the two is the frame rule, and the frame rule needs to know what a call reaches.
- **A law run against the host is a test of the host.** `qp`'s text-mode law failed on Go's side: go1.27.4's Writer drops a line end
  after a CR and an escaped byte. The law is stated with its exception, pinned so a fixed Go says so; a report is drafted.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py b4a82eed HEAD`: **20.3 → 22.4 : 1**. The compiler 164,849 to 164,944 lines; the language's programs 8,128 to
7,348, TinyRetroPad's having left for its own repository (`C:/d/tinyretropad`). The largest is `examples/codec/base32law.oro`, 209 lines.

### 3.2 Precision and performance

- **Proofs**: 7,973 of 7,975 operations, 1,597 of 1,628 loops, TinyRetroPad's gone and qp's in; totp's two checks gone with its check.
- **Host APIs**: no names added; claims on 15 of Go's (`Sum`, `Size`, `hmac.New`, and twelve constructors and factories of digests).
- **Compile time**: totp, sha256sum and dups unchanged (171 → 170, 157 → 159, 4,194 → 4,192 ms); qp 157 ms.

### 3.3 Soundness

One wrong answer found and fixed ([wrong-answers](wrong-answers.md)): two browser entry points declared `()` returned a value. One wrong
acceptance (344), one refusal of a correct program (a `()` body of a host call), and one program that reached the verifier (`==`, found
by the reach search's seed 1797882840996383200, its shape now drawn first every run). Each found by a program, two by the book.

### 3.4 Process failures

1. **A plan item named a wall its own list put off.** Item 3 chose the suffix array's interval, which needs "what a call leaves as it
   was of a host's object", on the same assessment's deliberately-not-next list. An item is read against that list before it is set.
2. **A reason written before it was read.** The first draft of unitjoin said `sieve-js` returned a value because "the printing function
   answers its argument"; it calls `console.log` directly. Caught by reading the program before committing; a result's cause is read
   off the code, not inferred from the diff.
3. **A claim dropped without a word.** `Size(self)` bare in `Sum`'s ensure was dropped as unbound, and only `ORO_DEF` said so. A
   declaration's claim the loader cannot bind is a refusal of the declaration, not a silence; noted as not built.

### 3.5 Direction

The round was the book's findings and a host's laws. The book's session, writing a tutorial of a large program, found a wrong
acceptance the corpus held; a construct suite had not. The memory model is the next wall of the standing goal: the frame of a host
object, set aside for hamza.

## 4. The decisions

None new. ADR 0256 item 4 used as decided (a hash's size).

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **The memory model: what is decided, and what of it is built** (hamza, 2026-12-21: "let see what we have before we add anything"). The
   frame of a host object looks decided: the modes are sugar for the logic underneath. Read every document and decision of it, and
   list what each decided and what is built, before anything is proposed. Read: [memory-state.md](memory-state.md). The frame is ADR 0191 item 3,
   built for windows (conngraph) and not for ADR 0256's epochs.
2. **What sorting means, met by a program**: encoding/binary's varint with deltas, a posting list (`postings`): the deltas of a sorted
   set are the inverse of its prefix sums, and each a prefix code, so decode ∘ encode is the sorted set. It needs `sort.Ints` to say
   that its result is ordered and that it permutes, `∀ k : x'[k] ∈ elems(x)`.
3. **math/bits by its algebra**: F₂⁶⁴, the Hamming distance a metric, `OnesCount` additive on disjoint words; a program that needs it.
4. **The book's findings** as they come.

### Deliberately not next

As before, less what this round did: notations producing code, a regular-expression notation; reader macros, a replaceable reader,
productions added to J's grammar; MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses;
selection of tests by dependencies, a structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of
two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the
multiply-accumulate of two numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests; the frame of a
host object until item 1 has read what is decided, and the two allocations of π's round; the guards' equalities in the numbering and a shared procedure
of equality (each measured); a memo of a library definition's proof across programs; the propagator network; a function the host keeps
beyond the call; the double word's refusal naming the program's operation; N's arithmetic in a claim as the logic's ℚ; the retained
shape (ADR 0084's P4) until a program needs FindTextA; a ∀'s instances by a pattern of several variables or of a quotient; a pure call's
table and its term, and a bare name in a declaration's claim, until a program needs them; `p[i]` for a table's read in a claim.

## 6. For hamza

1. **The merge into main** waits for a quiet machine: the check from scratch with `-accept`, about 26 minutes. No push soon (hamza).
2. **Go's quoted-printable defect**: checked again after Go's update, before any report.
3. **The compile-time accept**: `check -timing -accept`, when the machine is quiet.
