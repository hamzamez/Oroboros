# Research: a loop whose state stays static, run by staging

2026-12-08. hamza, on [set-aside-2026-12-08](set-aside-2026-12-08.md) §4: "B, measure it first, and maybe we make the rule only
for loops that are proven to terminate (let's research the options, see what the algebra and literature say)".

## 1. What it is

Staging is evaluation ([eval.md](spec/eval.md), ADR 0203): a closed term evaluates to its value, and only what depends on the
run is code. A loop is the one construct the evaluator never runs: §4 finds the least state X ⊒ s₀ by widening, an atom a
back edge changes becoming a variable of the loop, so every loop is residual code, and that is what makes the evaluator end.
For a loop whose state is static at entry and whose rounds keep it static, the widening throws away what it knows: the loop
is a closed term, `loop` is the fixed point μF of its round F, and its value at s₀ is Fᵏ(s₀) at the first k where an exit is
taken. Running the rounds is β-reduction of the unfolded fixed point, the evaluator's own rule applied k times. ADR 0009 is
the soundness: staging never changes an answer, and the run is the answer.

What it would fold, on the corpus as it stands: `sum(array { 1, 2, 3 })` to 6; a literal list of C strings, a rule of its own
since cstringconst-2026-12-08 (`eval.cstringsAt`), which becomes this rule's instance; a target library's work on literals.

## 2. The question is the evaluator's termination

The run of a static loop ends exactly when the program's run of it ends: the rounds are the program's. A loop that does not
end turns the compile into the program's hang; one that ends after 10⁹ rounds turns it into a second of the program's run spent
at every compile. So the rule is not whether to run a static loop (its value is its run's, ADR 0009) but how the evaluator
knows to stop. The literature has four answers.

1. **Fuel**: a bound on the rounds, past which the loop is staged as today. C++'s `constexpr` (clang's `-fconstexpr-steps`,
   1,048,576 by default) and Zig's `comptime` (`@setEvalBranchQuota`, 1,000 by default) are this. Total by construction; a
   loop that ends at round fuel + 1 is code, a fact about the fuel and not the loop.
2. **Offline termination, before running**: a binding-time analysis marks a loop static only where its unfolding is proven to
   end (Glenstrup and Jones, *Termination analysis and specialization-point insertion in offline partial evaluation*, TOPLAS
   27(6), 2005; Jones, Gomard and Sestoft, *Partial Evaluation and Automatic Program Generation*, 1993, ch. 14), its proof
   size-change termination (Lee, Jones and Ben-Amram, POPL 2001), which `ir/sct.go` decides on the IR.
3. **Online termination, while running**: a whistle that stops unfolding where a state embeds an earlier one (the homeomorphic
   embedding, a well-quasi-order: Sørensen and Glück, *An algorithm of generalization in positive supercompilation*, 1995;
   Leuschel 1998). It is about a state that grows symbolically; with every state static the states are values, and a static
   loop's states repeat only in a loop that never ends.
4. **A bound by the decision**: the IR's trip bounds (`ir/trip.go`) give a loop's rounds as a function of its entry; at a static
   entry that is a number, so a loop whose trip bound at s₀ is below the fuel ends within it, by a proof.

## 3. What the algebra says of hamza's proposal

"Only loops proven to terminate" is answer 2. **Termination proven does not bound the rounds**: SCT proves a loop ends for
every entry, by a well-founded order, and says nothing of how many rounds: `loop i = 0 { i < 2^62 -> again(i + 1); … }` is
proven to end and is not to be run at compile time. So termination alone needs fuel beside it, and what it buys is a loop that
would spend its fuel and end in code anyway is never started: the fuel spent on a loop that does not end is saved. With static
state the question "does this loop end on s₀" is decided by running it, and a proof is wanted only to know in advance whether
running is worth trying.

**Answer 4 is the exact one**: the rounds of a static loop are its trip count at s₀, and the decision bounds trip counts; where
the bound at s₀ is finite and below the fuel, the loop is run, its end and its length proven before the first round. Where it
is not, the loop is code, as today. Answers 1 and 4 combine: the fuel is a compile-time budget, the trip bound the proof it
holds. The obstacle: the decision runs on the IR after staging, and a static loop is decided while staging; its trip bound is
the IR's analysis of the loop staged as code once, then run if the bound allows, at most twice the work of today for a loop
that is not run.

## 4. Measured

A prototype (in a worktree, not committed): at a loop whose initial state and every place in scope are static and that has
no invariant, the evaluator runs a round in a scratch region; where the round makes no statement (a claim decided true is
none), takes exactly one edge and leaves the state static, it runs the next, up to a fuel of 4,096 rounds, and the loop's
value is its exit's; anything else, or the fuel spent, and the loop is staged as today. `sum(array { 1, 2, 3 })` prints 6.

| measured on the corpus | |
|---|---|
| emitted files changed | 34, in 9 programs: `popcount`, `stein`, `horner`, `calendar`, `ybc7289`, `magic`, `shoelace`, and the differential's `big-divmod`, `big-popcount`, `big-stein` |
| book blocks changed | 3 (chapter 1 §1 `552`, chapter 13 `1043`, chapter 14 `squares`): each now prints a constant before the loop it teaches |
| gauntlet | its 35 files byte-identical: its inputs are read at run time |
| differential | 2 of its cases failed: `fnv64` on the JVM printed two of five lines, **a wrong answer of the shipping compiler** the folding exposed (a call aliased to a closed argument skipped, fixed first, foldeffect-2026-12-08); `render` on the browser refused, a constant past the word as a loop's initial value no pair computes |
| proof counts | 5,427 of 5,429 operations and 1,191 of 1,272 loops, against 5,613 of 5,615 and 1,221 of 1,308: a folded loop and its operations are no longer staged, so no longer counted |
| compile time | 0.51× the baseline over the sweep against 0.55× the same day: no cost seen at a fuel of 4,096 |

What did not fold: TinyRetroPad's dialog (its encoder writes a buffer, and a buffer is a place whose value is not static), and
most of ybc7289 (its numbers of N pass through the host's big integers, whose results are dynamic).

## 5. Options

1. **Fuel alone** (C++, Zig): run a static loop up to n rounds. Total, simple; a loop longer than n is code.
2. **Fuel and SCT** (hamza's): run a static loop only where size-change termination proves it ends for every entry. SCT is
   decided on the IR after staging, so the loop is staged as code first, decided, and then run if proven: twice the work for
   every static loop. And SCT proves more than is asked: the question is whether this loop ends from s₀, and a loop SCT does not
   see (Stein's halving, popcount's cleared bit, the 24 such in the corpus) ends from every s₀ the corpus gives it.
3. **Fuel and the trip bound at s₀**: run where the decision's trip bound at the static entry is below the fuel. Exact where
   the bound is, and the same two stagings as 2.
4. **The run as its own proof**: a run that reaches an exit after k rounds is a finite trace from s₀ to that exit, a
   certificate that the loop ends from s₀ in k rounds, which is what termination at s₀ is. Run up to the fuel; a run that ends
   is the proof, one that does not is code. 1 is this, read as a proof.

## 6. Recommendation

**4, with the fuel as the compile's budget**, because for a loop whose state is static the run decides its own termination: the
finite trace is the proof, at s₀, of exactly what hamza's rule asks, and SCT (2) would prove it for every entry, refuse the loops
it cannot see, and cost a second staging. A loop that does not end within the fuel is code, as today, and nothing it would
have printed is lost. Built with it:

- a static loop's claims decided by its run (the prototype admits no invariant; an invariant checked at each static state is
  the same rule);
- a buffer as a static value where its contents are (TinyRetroPad's dialog, the reason this began);
- the counts: a loop run by staging counted as proven to end, its run the proof (5(c) counts the program's text);
- the differential's cases with literal inputs made `// opaque`, so they keep testing the targets, and the three book
  blocks' programs given inputs at run time or their text saying they fold;
- `render` on the browser: a constant past the word entering a loop on the pair, a gap of its own (ir/pairs.go).

An ADR amending eval.md §4: "a loop whose every round's state is static is run, up to the fuel".
