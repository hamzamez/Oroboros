# Where a compile's time goes today, and what the algebra says of each part (2026-12-08)

Assessment-2026-12-08b's item 1 was "the decision carried across a pass": the exact incremental decision, set on
slowcompiles-2026-12-06's finding that the program is decided whole again after every representation pass. Its premise was
measured again on the tree it was set on (7b882704), and it no longer holds for programs. This note says what the compile
spends today, and orders the levers by the algebra and by what they buy.

## 1. What was measured

CPU profiles of single compiles for windows, the machine quiet (`gen -cpuprofile`), and a trace of each decision after the
rung (`afterRung`, temporary, in the experiment worktree):

| program | compile | where it goes |
|---|---|---|
| twosum | 0.50–0.94 s | the target's realizations staged for this process (`stagedRealizationSig`, `InstanceAt`, `buildTermCallee`) about 0.2 s; the 12 decisions after the rung **about 40 ms together** (0–11 ms each) |
| wordcount-win, generic-win | 0.76, 1.1 s | the realizations' staging 0.2–0.26 s |
| words | 2.7 s | the realizations 0.3 s; the rest the program's own decision and claims |
| TinyRetroPad | 3.9 s | the realizations under 0.1 s |
| freq | 7.9 s | **the claims' prover 44%** (`Prove`, Houdini's search 40%, the Omega test's quick check 27%); the decision 14%; everything after the rung 11% |
| a program printing 3ⁿ (render) | 16 s | **K(ℕ\*)'s `render` instance 14 s**: of it, the rung's analysis and the decision after (`LowerLimbs → SelectRung → theRung`) 10.5 s |

**What changed since slowcompiles**: ADR 0214's factoring keeps a definition of several calls as one function decided once,
so the program decided again after each pass is now small. twosum's ten whole decisions of 2026-12-06 cost 40 ms today. The
decisions taken again after each pass are still the cost of **an instance's** build: `render`'s, and each K(ℕ\*) and double
word instance's, each a large function taken through the same passes.

## 2. The three costs, by their algebra

**(A) An instance is a function of its target, its definition and its static arguments.** It is not a function of the
program (ADR 0035: a library is a theory checked once; ADR 0101: an instance is decided once under its parameters' sets).
The compiler computes it once a process, through `Target.Cache` and `natInstances`, so every compile, and every test process,
pays for it again. `render` is 14 s of every windows program that prints an integer past the word, built once a test
process and once more under each of its own planted faults. Two ways to pay once:
- **A1, faster to build**: the decision carried across a pass inside the instance's build (the plan's item 1, now aimed where
  its premise holds). slowcompiles' second attempt, kept as a patch, found that the analysis reads a statement's context, so
  the exact form is the body memo's tabulation carried across a pass with its keys renumbered. It is a design of some size,
  and it buys a first build's time.
- **A2, built once a machine**: an instance stored by the hash of everything it is a function of (the compiler's own binary,
  the target's files, the definition, its static arguments, the planted faults on), read back through the IR's text,
  whose round trip is exact for every program (`cmd/check`'s `ir` step). This is "checked once" made literal, as Go's build
  cache is: no compile after the first on a machine pays. What the IR's text does not carry an instance needs (`Src`, `FromTerm`, the
  facts, the statements' nodes) is restored by the reader or recomputed, a list to establish first. It buys every compile
  after the first, the check's tests above all: half of `cmd/build`'s slowest tests is instances (keyonce-2026-12-08).

**(B) Houdini's candidates outside the claims' cone of influence.** The search keeps the greatest inductive subset of each
needed loop's candidates. The loops are already sliced by the claims' data dependence (`sliced`), but a needed loop
contributes candidates over all its variables. A candidate over variables outside the cone, closed under the loop's
transitions and the conditions guarding them, cannot make one inside it inductive or not (Clarke, Grumberg and Peled's cone
of influence), so dropping it leaves the answer on the claims exactly. Measured on freq: one search, 32 loops, 82 variables,
794 candidates, of which at most 224 (28%) are over variables the claims do not reach directly. So the lever is at most
about 12% of freq's compile, less once the cone is closed over transitions.

**(C) The target's realizations' claims**, checked by a test and believed by a compile: set down in the assessment (13.5% of
twosum's compile with their staging, decided once a compile already, per constant since keystride). (A2) subsumes it: a
stored instance is a decided one.

## 3. What follows, ordered

1. **A2, the instance stored once a machine**, a research step first. The list of what an instance carries beyond the IR's
   text, and a check that an instance read back is the one built (the oracle: build, store, read, compare the program's
   emission and verdicts for the corpus, with a fault that drops one carried field). It buys the most (14 s of every
   numeral-printing windows compile, a quarter of a small program's, and the test time), and it is exact by construction once
   the oracle holds. It places a cache on the user's disk, like Go's, keyed so that any change to the compiler or the target
   misses. **That choice is hamza's** (§4).
2. **B, the variable-grained cone**: ~~exact by the cone of influence~~ not exact (§5); at most 12% of freq. Set down.
3. **A1, the decision across a pass inside an instance's build**: once A2 holds, a first build's time only. Kept for when a
   measurement asks.

The plan's item 2 (further Go packages) and item 3 (Q) stand.

## 4. For hamza

**Decided** (hamza, 2026-12-09: "I agree to the recommendations"): A2, the disk cache, first; then B; A1 kept for a measurement.

**A compile cache on disk** (A2): a directory under the user's cache (`%LocalAppData%\oroboros`, as Go's `go-build`), holding
each target instance the compiler has built, keyed by a hash of the compiler's binary, the target's files, the definition, its
static arguments and the planted faults on. A compile reads an instance there or builds and stores it. Removing the directory is
always safe. The alternatives are A1 alone, which makes a first build faster, slowly, by a design with an oracle of its own;
or nothing, where every compile pays each instance once.

## 5. B is not exact (2026-12-09, before building it)

The cone of influence is exact for a model checker, whose reachable set projects exactly onto the cone's variables: the
transitions of the variables in the cone are a function of them alone. Houdini does not keep the reachable set. It keeps the
greatest inductive subset of a fixed language of linear candidates, and that language is not closed under projection: the
projection of an inductive conjunction over the cone's variables and others onto the cone's need not be a conjunction of
candidates over the cone alone. A candidate relating a variable in the cone to one outside it, x ≤ y, can make one inside it
inductive, and one entirely outside it, y ≤ 10, can make the mixed one inductive. Dropping either can lose a proof, and a
proof lost refuses a program accepted today. The sound form is a net, as P4's: search the reduced candidates, and search them
all where a claim stays open. It is worth at most 12% of freq's compile, on the claims the reduced search proves. **Set down**
until a profile names the prover again; A1 likewise. The plan goes on to further Go packages (assessment-2026-12-08b §5 item 2).
