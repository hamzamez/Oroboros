# Assessment: notations, constants in their least row, and the suites that ran folded programs (2026-12-19)

Taken as the plan set 2026-12-18 ends: 24 commits since ac546063 ([assessment-2026-12-18](assessment-2026-12-18.md)), every item done.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, Go's packages, a program needing one | **Done**: `sha256sum`, Go's `crypto/sha256`, `hash` and `encoding/hex`, equal to Go by hand (08178e81, [golibsha](../gauntlet/results/golibsha-2026-12-18.md)) |
| 2, a guard by `&&` | **Was already read as branches**; what held the quotient in ℤ was the constant 2^125. Became ADR 0252, a constant the literal of the least row that holds it and its uses (hamza's choice, f862e6fd): 26 times on Go, 37 on windows on the program that asked |
| 3, compile-time buffers | **Done, in another place**: built in the evaluator, reverted, then run on the IR after the decision (ADR 0250). The literal form then discussed and built: a notation (ADR 0251), `text` and `peg` |
| 4, the row's code generation | **Done**: every row of the numerals is `d = a*y + w`, two carry chains where the machine has them (cb41e28b, 9873820e) |
| 5, the run with storage, further | **Done**: 207 programs run on their own IR with their storage, 11 leaks to 0 ([tablecopy](../gauntlet/results/tablecopy-2026-12-19.md)) |
| 6, the law's product shape | **Done**: not the prover's, a question never asked; 0 of 880 random programs break a law ([lawint](../gauntlet/results/lawint-2026-12-19.md)) |
| found | ADR 0253, a table by a rule is of the state it is bound in (a wrong answer); an export stopped on a correct answer; the differential folded ([hidden](../gauntlet/results/hidden-2026-12-19.md)) |

## 2. What this round established

- **A test whose program the compiler computes tests the compiler's arithmetic.** Each improvement to compile-time evaluation makes it truer and the suites
  weaker, silently. Three oracles were added that read no folded program: the examples' output compared on three targets, the corpus's entry points run
  on their IR with storage, and the differential at hidden inputs. Each found a fault in its first run.
- **A rule that chooses a representation asks two things, whether it holds the value and whether it has the operation.** Three faults of the round were
  one asked for the other: the limbs asked of what was demanded and not of what they hold, the pair of what it holds and not of what it computes, the
  signed word of nothing where the unsigned one held the value. This is the carried-research's subject (a value's fact, representation and owner as its
  type), and its evidence grows.
- **A choice's cost can be its place.** Two kernels picked once a program or once a call looked slower than one picked a row; what differed was the
  alignment of a loop's head.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py ac546063 HEAD`: **25.8 → 25.1 : 1**. The compiler 156,468 → 158,861 lines (`ir` +1,714, `eval` +394, `core` +253), the
tests −345. The language's programs 6,053 → 6,324. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,225 of 6,227 operations, 1,406 of 1,531 loops; fewer operations counted, closed loops being constant data.
- **Run time on windows, against Go by hand**: π at 6,000 digits 1.06 → **0.88**; Catalan's numbers at C(3000) 1.28 → **0.96**, at C(1500) still about 1.17.
- **Compile time**: the median 0.75 times the baseline under `-timing`. `lib/grammar` alone is past its limit, carrying the grammar of grammars; the accept
  is owed on a quiet machine. `pegjson`, a grammar written as a notation, compiles in 10.6 s.
- **The check**: adding a program 31 s; a plain check about 20 minutes on a compiler commit.

### 3.3 Soundness: the round's findings

Two wrong answers, both shipped, each found by asking what a thing rests on and not by a program: a table by a rule that changed with its cell, and an export
that stopped where its answer was right. A third was written and caught before its commit: a literal past 2^63 printed signed, which passed every suite that
runs programs and was seen by running an example by hand; the examples have been compared since. Leaks of two kinds, on windows. Five correct shapes refused
on the browser.

### 3.4 Process failures

1. **The first check from scratch failed on two witnesses of my own**, stale since the constant's rule changed: the named tests' faults had been run and not
   those that read the same rule.
2. **A measurement judged before it was read**: both the two-world and the per-call choice were called slow from one build each; an aligned head settled it.
3. **A compile-time accept taken on a machine in use**, and discarded.
4. **A type's fact built and read by nothing** (a function's table of texts saying it owns them), found by asking who reads it.
5. **Patching again**: three attempts at the pair's remainder before the rule that decides it was read.
6. **The tree edited under a check**, once more: a regression it had found was fixed while it ran, and that run was discarded.

### 3.5 Direction

The plan was finished whole, for the first time in several rounds. Go's packages, the standing goal, moved by one program in the round, as in each before it:
that is the pace to change, and the next plan has two.

## 4. The decisions

ADR 0249, windows at v1 and a machine's fact at run time; 0250, a closed loop run on the IR; 0251, a notation is a keyword applied to a block of text
(hamza); 0252, a constant in its least row (hamza, "I will take B"); 0253, a table by a rule is of its state. The lessons of Hanson and Sussman's book are
[flexibility-research](flexibility-research.md), a primary document.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **An order between an unsigned word and what may be negative, on Go and windows**: refused by ADR 0033 where each is in a word and no one word holds both. It is
   the order rule's upper row, two words or ℤ. Or cheaper than either: for k signed and u unsigned, `u < k` is `0 <= k && u < k`, each in a word. The browser
   accepts these programs since this round, so a portable program is refused on two targets for how its values are held.
2. **Go's packages, two programs.** `base64`, a coder and a decoder of standard input by Go's `encoding/base64`, and beside it the pair written in the language with
   its law, `decode(encode(s)) == s`, claimed and proven where the logic can, the first codec of flexibility-research §2. Then `csvcut`, the columns of a
   CSV by Go's `encoding/csv`, whose reader is a host value with state and a fallible step.
3. **A notation's faults and its price**: a notation nobody calls has its block unchecked; a fault inside `peg`'s block names no line and column; `pegjson`
   compiles in 10.6 s.
4. **The book's findings 325, 326 and 327**: a sort's count of a static table, a refused induction printing `…`, termination not reading a callee's `ensure`.
5. **Catalan at C(1500)**, 1.17 times Go: a profile first, the numerals there being 47 digits and the row's entry no longer cheap.

### Deliberately not next

Notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar; MLIR; J's reader, the IR's text
and the passes as grammars or deltas, and Datalog for the analyses; the propagator network (flexibility-research §10) until a second client asks; selection of
tests by dependencies, a structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency;
Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two numerals (each measured);
Karatsuba in place until a program reaches it.

## 6. For hamza

1. **Push**: main is ahead of origin by more than 43 commits.
2. **The compile-time accept**: `check -timing -accept` on a machine not in use.
