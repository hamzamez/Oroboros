# 0294 — A thing that changes has a name for each state

Date: 2026-12-25
Status: Accepted (hamza, 2026-12-25: "I agree to the recommendations, let's make the compiler smaller, faster and more correct"). Nothing of it is built. The derivation is [middle-research.md](../middle-research.md), §7 and §8 above the rest. Reverses two lines of [0256](0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)'s "Why not".

## Context

Of the 78 wrong answers since 2026-12-16, 33 are of one kind: something was read as it was before a change, or its storage was given back or reused while it was still read. The IR has a name for each state of a `var b`, and one name for a host's object, a window, a cell a host writes and the outside, however often they change. About 3,600 lines of rules stand where the names are missing, each written after a wrong answer of its own.

## Decision

1. **Each place has a value for each state.** The places are a function's own `var`s, tables and objects, H for what others may reach, O for what is seen outside, and N, the names not yet given, which whatever makes an object reads and writes. A statement reads the states it needs and makes the ones it changes. No printer writes a state.
2. **The evaluator gives the names**, and a static value is at the states it was made from.
3. **A function given to a host is the body of a loop**, whose parameters are the places that it, the call and the call's other functions write. What a function the host keeps has captured is in H.
4. **An order is right if the operands are respected and each reader of a state stands before the maker of the next.** What is lent is at a state, or at one of several after a join. A write of H writes O also, and a `receive` writes H.
5. **A fact is of a name, and says what it rests on**: the names, the guards, the claims. A fact of an object is of the object and its state. A pass that keeps a value keeps its fact; one that encodes it takes the fact through the encoding; the two are met only where the encoding is the identity.
6. **A rule is one row with its laws**: what the operation is, what the analysis says of it, each target's term. Each is tested at the corners of its sets, computed from them.
7. **Each fact has a second way to be checked.** While old and new rules both stand they check each other. Before an old one goes, the interpreter of the IR keeps each place's content with its state and stops at a read of one that is gone.

**The order**, by dependence and with right answers before speed:

| | step | ends when |
|---|---|---|
| 1 | an inner loop's analysis goes on from where it was | the emission is the same everywhere, and six loops deep compile in under a second |
| 2 | each target's row, and each rule of the analysis, tested at its corners | the ten wrong answers of that kind, planted again, are each found |
| 3 | claims numbered from the syntax | the twelve of that kind, planted again, are each told as a number with no instance |
| 4 | the states named, with one check beside the old ones that reads them | the check fails under each of the 75 planted faults of the eight files under which the old rule fails |
| 5 | a definition decided once ([modular-research](../modular-research.md) §4) | its own ends |
| 6 | the old rules go, one at a time, after the interpreter of 7 | each file is deleted, and the programs whose verdict changed are each read |
| 7 | ownership reads the spans ([ownership-research](../ownership-research.md) steps 3 to 5) | one function says who keeps what |
| 8 | facts carried with their support | a function is decided once |

Then, and not before, it is counted how many verdicts change where the prover's facts reach the intervals and the intervals' the prover. Near none, the propagator network of [flexibility-research](../flexibility-research.md) §5 is dropped for good; otherwise it is the next design.

**Step 4 decides.** The design is dropped, and this ADR superseded, if its check misses one of those faults for a reason that is not one of its own premises mended, or if the states cost more than 5% of the compile time summed over the corpus under `-timing`.

## Why not

- **As 0256 had it, a rule for each kind of change.** It has been that for five days: windows, tables given to hosts, rules by which a table is read, functions given to hosts. Each had its own rule and its own wrong answers.
- **0256: "it is every pass's change."** It is no more than what a pass does for any operand, once a state is one. What each pass has to know today is the rules.
- **0256: "ask which calls change which objects", declined since it would be the declarer's word.** [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) and [0269](0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md) have since given each call what it reads and writes. What a header does not say is still taken as reaching all it was given.
- **A pass after the evaluator that finds the states.** Four of the wrong answers were made before there was an IR.
- **A definition decided once, first**, as the book session proposed: it would make every later step cheaper. Counted, there are 1.4 copies of an operation in the median program on Go and 2.0 on Windows. It is speed, and a wrong answer goes first.
- **The whole at once.** The old middle is the only judge of the new one there is.
- **The propagator network now.** Its law is that knowledge only grows, which is false of anything that changes until its states are named; and the intervals' widening depends on the order in which it is done.
