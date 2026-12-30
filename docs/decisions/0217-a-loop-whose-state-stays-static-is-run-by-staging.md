# ADR 0217: A loop whose state stays static is run by staging, its run its proof

Status: Accepted (hamza, 2026-12-08: "4, the run as its own proof, go ahead and build it", on
[staticloop-research.md](../staticloop-research.md) §5's fourth option). Amends [eval.md](../spec/eval.md) §4 and
[ADR 0203](0203-staging-is-evaluation.md).

## Context

Staging is evaluation (ADR 0203), and a loop was the one construct it never ran: eval.md §4 widens a loop's state to its least
fixed point, an atom a back edge changes becoming a variable, so every loop was code. A loop whose state is static at entry and
stays static is a closed term, and its value was computed at run time: `sum(array { 1, 2, 3 })`, a literal list of C strings
(a rule of its own, cstringconst-2026-12-08), TinyRetroPad's dialog template (dialogvalue-2026-12-08), ybc7289's numbers.
hamza asked that it be measured and that termination be researched (staticloop-research §2–4).

## Decision

1. **A loop whose state is static is run.** Where a loop's initial state and every place in scope are static, each round is
   evaluated at the state it reaches; where the round makes no statement (a claim decided true is none), takes one edge, and
   leaves its state static, the next round is evaluated, and the loop's value is the value of the exit its run reaches. `loop`
   is the fixed point μF of its round F, and this is Fᵏ(s₀), the evaluator's own β applied k times.
   *In a claim too, and there of a loop whose guards are not known* (2026-12-30, [comparing](../../gauntlet/results/comparing-2026-12-30.md)): where each round's state is known, the loop is its rounds one inside another, `if t[0] != 0 { t[0] } else if t[1] != 0 { t[1] } else { 0 }`, up to 64 of them. The code keeps its loop, for a claim is never printed.
2. **The run is its own proof.** A run that reaches an exit after k rounds is a finite trace from s₀ to that exit: a proof that
   the loop ends from s₀, the termination this needs. No termination analysis is asked first: size-change termination proves
   it for every entry, refuses loops it cannot see that end from every s₀ a program gives them, and is decided on the IR after
   staging.
3. **The fuel is the compile's budget**, not a proof: 4,096 rounds a loop. A loop whose run does not reach an exit within it,
   or whose round makes a statement, takes two edges or leaves its state dynamic, is staged as §4 stages it, as before; nothing
   it computes is lost, only not computed at compile time.
4. **A loop's claims are decided on its run**: its invariant at each static state it reaches (a false one is the program's
   refusal, as it would be decided dynamically), and every claim in its body at each round.
5. **The count**: a loop run by staging is counted proven to end, its run the proof (5(c) counts the program's text); its
   operations are computed exactly and are no target's, so they are not counted.
6. ADR 0009 is the soundness: staging never changes an answer, and the run is the answer.
7. **Under `-checked` a loop is code.** An operation the decision does not prove traps where its run leaves the word (ADR
   0019, Lemma C); a run by staging computes in ℤ, so a value that would trap reached its word's sink whole, and a program that
   compiled and stopped at run time was refused. The trap is the run's.
8. **A refusal in a round is the loop's to make as code**: the same claim, decided on the loop written down, in the decision's
   words.

## Why not

- **Termination proven by SCT first** (hamza's first proposal): a proof for every entry where one for s₀ is asked, decided after
  staging so every static loop staged twice, and the loops SCT does not see (Stein's halving, popcount's cleared bit, 24 in the
  corpus) refused though they end (staticloop-research §3).
- **The trip bound at s₀ first**: exact where it holds, and the same second staging.
- **Fuel read as a rule of its own** (C++'s `constexpr` steps, Zig's branch quota): the same mechanism, but a limit without a
  meaning; read as a budget for a proof, it says what a loop longer than it is: code, the run not tried.
- **A word asking for it** (`constexpr`, `comptime`): a construct whose only effect is a representation, against ADR 0079.
- **A rule per construct** (the C-string list's, cstringconst): a list of cases where one derivation covers them.

## Consequences

- Programs whose loops read only literals print constants: of the corpus, 9 programs and 34 files at the prototype's
  measurement; the gauntlet's inputs are read at run time and are unchanged.
- The differential's cases with literal inputs whose loops fold are `// opaque`, so they keep testing the targets.
- The book's listings of loops over literals print constants; their text says so, or their inputs come at run time.
- A test whose subject is the decision on a loop over literals stages every loop as code (`eval.StaticLoopFuel = 0`), eight of
  them; `-checked`'s tests keep their traps by item 7.
