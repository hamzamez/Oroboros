# Research: a definition decided once, a program in parts

Date: 2026-12-22. hamza, the same day, of a tool of 156 KB rewritten from Go: "our compiler eats a lot of memory, why is that? and what can we do about it?" It takes 4.4 GB and 2 min 38 s to rebuild after a small change, where Go takes 0.3 GB and 0.7 s.
**For hamza: §6.** Its source is not here yet, so what is said of it is a hypothesis until it is measured (§5, M1).

## 1. The cause, measured on programs made for it

The evaluator stages every call of a definition as its body, and the program is decided whole: its claims, its operations, its loops, its representations. Work follows the inlined program, which is a sum over call paths and not over definitions
([specialization-research.md](specialization-research.md), Proposition 2: |f| · π(f), π(f) the paths from the entry to f).

| program | source | IR | peak memory | time |
|---|---:|---:|---:|---:|
| 400 definitions, one call each | 2,007 lines | 19,620 lines | 389 MB | 2.0 s |
| 7 layers, each calling the one below twice | 36 lines | 7,943 | 165 MB | 1.3 s |
| 10 layers | 48 lines | 63,495 | 381 MB | 5.6 s |

A layer costs four lines and doubles the work. The largest program of the corpus is 209 lines, so nothing here had shown it. Two parts, to be told apart:
- **the copies**, π(f), which only keeping a definition removes;
- **the constant**, some 10 KB held for a line of IR in the first program, which has no copies. It is a fault of its own, asked by a heap profile (§5, M3).

**The second part is gone since** ([bigcompile](../gauntlet/results/bigcompile-2026-12-22.md)): the 400 definitions take 248 MB and the 10 layers 2.2 s, and a function of 1,600 statements 178 MB where it took 1.5 GB. The 10 layers still take 393 MB: what is left is the copies.

Nothing is kept between two builds, so a change of one line is a whole build.

## 2. What is decided and built already

- **[ADR 0102](decisions/0102-factoring-never-changes-an-answer-or-a-verdict.md)**: a function proven under its contract is right at every call that meets the contract (Hoare's rule of procedures), and one its contract does not prove is inlined, so no program is refused for it.
- **[ADR 0113](decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md)** built it for windows in the compiler deleted in December. On Go, JavaScript and the JVM every definition stayed inlined "until a measurement names a definition". This is that measurement.
- **[ADR 0214](decisions/0214-legality-per-instance-representation-per-shape.md)** is what stands: legality is decided on every copy, and after it the representations once a shape, on windows alone.
- **A definition's claim is decided once** (`eval/define.go`, `claim`), and **a definition's whole body can be** (`proveWhole`, `ir.Theorem`, [ADR 0231](decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md)). Its callers stage and decide it again all the same.
- **How often a header is enough** ([factoring-2026-11-11](../gauntlet/results/factoring-2026-11-11.md)): of the definitions with a header in accepted programs, 55 of 63 on Go and 33 of 47 on windows, by the compiler of that day.

## 3. The algebra

Write P, φ for a definition's sets and `where`, R, ψ for its result's set and `ensure`, and {P ∧ φ} f {R ∧ ψ} for its triple.

**The rule of procedures.** If the triple is proven of f's body once, a call f(ā) owes P(ā) ∧ φ(ā), and gives R ∧ ψ of its result and nothing more. A caller is then decided against the triple, and f's body is no part of it.

**What is lost, exactly.** At a call the body says sp(body, facts of ā), the strongest postcondition, and the triple says ψ, which is weaker. A caller that needs the difference is refused by the triple and accepted by the copy. So the choice is by call, and has a net:

    decide the caller with f opaque; where a claim or an operation stays open, open the calls it depends on, and decide again.

Opening everything is today's compiler, so **every program accepted today is accepted**. This is counterexample-guided refinement (Clarke et al. 2000) with one step of refinement, the inlining of a call. Its worst case costs one failed decision more than today.

**Objects and effects.** A call's effect on memory is a triple already ([ADR 0261](decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md)): what is given back, new, taken, or may be kept. A definition of the program is given the same signature a host's call has, **computed from its body** and not written. The rules of windows, epochs and laws
then read a call of the program as a host's. Most of the wrong answers of 2026-12-22 were in the readers of such signatures, which is why the plan asked each of them first.

**What stays static.** A definition that takes a function, a type or a set, or gives one, is staged where it is called, as ever ([ADR 0113](decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md), item 3).

**A proof is a function of what it reads**: the body, the triples of what it calls, the target's declarations it names, the compiler. So a proof stored under the hash of those is right as long as the hash is. A changed body whose triple is the same leaves every caller's proof standing. That is what makes a small change cheap,
and it is what Go does with a package's export data.

## 4. The design

1. **The constant first** (M3), done: what a statement of the IR holds, and what is kept past the pass that needed it.
2. **K, the definitions decided apart**: first-order in every parameter and result, their triple proven whole. No annotation: a program does not say which.
3. **The caller decided with K's calls opaque**, and opened by need, as above.
4. **Each of K taken through the passes once, and printed as a function**, on every target. LLVM's printer does; Go's, JavaScript's and the JVM's learn it. A definition called once, or smaller than a call, is inlined as today.
5. **The verdicts and the printed functions on disk**, in the cache the instances have, keyed as §3 says.

Each is a step with its own result, and 3 is of use without 4: the decision is smaller where the text is not.

## 5. What is measured first

- **M1**: hamza's brother's program: its inlined size, π of its definitions, how many have a header, the phase its memory peaks in.
- **M2**: over the corpus, today's `proveWhole` asked of every first-order definition: how many hold, and which obligation the others leave.
- **M3**: a heap profile of the 400 definitions: bytes a statement, by what holds them.
- **M4**: on Go, seven gauntlet programs with K printed as functions, against today's: whether the host's inliner gives back what the copies gave.

**What kills it**: M2 finding that few definitions hold under their headers, as programs write them; or M4 finding a slower program that inlining small definitions does not cure.

## 6. For hamza

1. **The Go, JavaScript and Java we emit would contain your program's functions**, where today everything is copied into one. It would be closer to what a person writes, and every emitted file with a kept definition changes once. *Recommended.*
2. **A definition whose header is too weak is still copied, and costs what it costs today.** Should the compiler say so? *Recommended*: silent in a build, named by `oro check -v` with the obligation it left, so whoever asks why a build is slow is told which header to strengthen.
3. **Order**: the constant, then the decision, then the printers, then the disk. *Recommended*, each measured before the next.

## 7. Not here

- **Requiring a header**, as Dafny does: a program without one is accepted today and stays so.
- **Inferring a triple for a definition without a header**: its representation's sets for its parameters (ADR 0113's Proposition D) cover the simple ones. More waits for M2.
- **Deciding definitions side by side on several processors**: possible once they are apart, and it divides the time and not the memory.
