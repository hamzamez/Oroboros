# Research: a definition decided once, a program in parts

Date: 2026-12-22. hamza, the same day, of a tool of 156 KB rewritten from Go: "our compiler eats a lot of memory, why is that? and what can we do about it?" It takes 4.4 GB and 2 min 38 s to rebuild after a small change, where Go takes 0.3 GB and 0.7 s.
**Decided, §6** (hamza, 2026-12-22). Its source is not here yet, so what is said of it is a hypothesis until it is measured (§5, M1).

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
   **Then belief** ([sharedproof](../gauntlet/results/sharedproof-2026-12-23.md)), done: a definition that stands alone is proven once and its copies' claims are taken. The caller sees the copy, so nothing is opened again. What follows is for what does not stand alone, for want of a set, and for what is printed.
   **Then the hull** ([callhull](../gauntlet/results/callhull-2026-12-23.md)), done: a definition that states no sets is proven once at the join of its calls' facts, which the intervals have found before a claim is asked. It is the descent below's first half, used by belief too.
2. **K, the definitions decided apart**: first-order in every parameter and result, at the static arguments they are called with. No annotation: a program does not say which.
   **Its header is inferred** ([measured, 2026-12-23](../gauntlet/results/opened-2026-12-23.md): stated headers would remove a tenth of the copies, and callers told only the kind of a result compile for 86% of definitions, the rest wanting a range).
   Each step is sound if the one before is, so the descent may stop anywhere:
   - results start as their kind's top, met with what is stated;
   - a caller's intervals under that give each parameter the hull of its calls' facts, met with its stated set;
   - the body's intervals under those give the result's, and the callers are read again. The calls have no cycle, so two rounds, from the entry down and back up.
   What the body may do is its effect, computed once ([ADR 0269](decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md)), which this step rests on.
3. **The caller decided with K's calls opaque**, and opened by need, as above.
4. **Each of K taken through the passes once, and printed as a function**, on every target. LLVM's printer does; Go's, JavaScript's and the JVM's learn it. A definition called once, or smaller than a call, is inlined as today.
5. **The verdicts and the printed functions on disk**, in the cache the instances have, keyed as §3 says. The verdicts are ([verdicts](../gauntlet/results/verdicts-2027-01-01.md)): that a header is proven of its body, read by a later compile of the same text. The printed functions are not.

Each is a step with its own result, and 3 is of use without 4: the decision is smaller where the text is not.

**Items 2 to 4 are built on every target for an entry of 300 statements or more** ([closed](../gauntlet/results/closed-2026-12-27.md), [closedwin](../gauntlet/results/closedwin-2026-12-27.md)), where a body's own relation of its answer to what it is given is sought where a caller's claim wants it. Who owns a handle a body answers or is given is found as its sets are ([bodyowner](../gauntlet/results/bodyowner-2026-12-27.md), [handleowner](../gauntlet/results/handleowner-2026-12-29.md)). Left are the factoring of what is small on windows, an opened body's call kept in the text, and item 5.

## 5. What is measured first

- **M1**: hamza's brother's program: its inlined size, π of its definitions, how many have a header, the phase its memory peaks in.
- **M2** ([done](../gauntlet/results/opened-2026-12-23.md): 105 of 119 by the header as written, 914 of 1,066 by none): over the corpus, today's `proveWhole` asked of every first-order definition: how many hold, and which obligation the others leave.
- **M3**: a heap profile of the 400 definitions: bytes a statement, by what holds them.
- **M4**: on Go, seven gauntlet programs with K printed as functions, against today's: whether the host's inliner gives back what the copies gave.

- **M5** ([decidedonce](../gauntlet/results/decidedonce-2026-12-26.md), 2026-12-26): what is left of the search once a loop's invariant is carried. No record of an answer wins more: a copy's loop has its twin's text and facts in 0.4% of the evaluations, since staging makes each copy its own text, and a loop in a climbing one is asked again what it was asked before in 6%.
  The rest is one loop of `main` with ninety inlined ones in it, each climbing again at each of its rounds. So only a smaller text is left: a call that stays closed.

**What kills it**: M2 finding that few definitions hold under their headers, as programs write them; or M4 finding a slower program that inlining small definitions does not cure.

## 6. For hamza

1. **Functions in the emitted code, on every target**: *decided, hamza, 2026-12-22.* It is ADR 0113's rule extended and no new one: the compiler chooses, a program marks nothing, and a target joins when its printer writes functions and its gauntlet timings hold. The size worth keeping is measured for each target.
   Asked the same day: opened for Go in a scratch build, ADR 0214's choice picks the functions already, and only the text of a function and of its call is missing. It does not make Go's compile shorter (11 layers: 27.9 s and 28.6), whose time is the proofs of the copies. One of three programs timed by hand was slower called than copied,
   a loop over 1,000 bytes, 4.02 µs against 3.56, its cause not found: it is owed before Go joins.
   **Measured, 2026-12-23** ([gofunctions](../gauntlet/results/gofunctions-2026-12-23.md)): Go does not join. Ten programs timed, none faster called and one 1.94 times slower; compiling a fifth slower; the text 5% shorter. The cause is the hull: a call knows less there, answers in a wider number, and what staging had run is run by the program.
2. **A header too weak for a call**: *decided, hamza, 2026-12-22.* The header first; where a proof fails, the calls it depends on are opened, for the proof and never for the emitted code; a loop-free body's equation is given beside its header; `oro check -v` names what was proven again and what that cost, and a build says nothing.
   **How often a caller needs the inside is measured over the corpus before anything is built**, and stops the design if it is most calls.
3. **Order**: the decision, then the printers, then the disk: *decided, hamza, 2026-12-22.*

**What opening costs.** With n calls of f, k of them opened: |f| for the triple, k·|f| for the opened, against n·|f| today. So it is less where k < n − 1, and where every call is opened it is |f| and the failed attempts more than today. A call is opened one level: what f calls stays closed in the copy, and is opened by the same rule.
The obligation that failed is asked again and no other. An attempt has a budget of work, which no verdict depends on, since what is past it is opened.

**A body with no loop is its own summary**: r == (lo + hi) / 2 is the strongest postcondition of `mid`, an equation and no copy of code. Given to a caller beside the header, it leaves nothing to open for such a function. Decided with item 2, not built.

## 7. Not here

- **Requiring a header**, as Dafny does: a program without one is accepted today and stays so.
- **Inferring a relation** between a result and what was given, `r <= len(b)`: the inferred header is of intervals (§4), a loop-free body gives its equation, and what needs more is opened.
- **Deciding definitions side by side on several processors**: possible once they are apart, and it divides the time and not the memory.
