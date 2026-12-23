# 0272 — What a process takes is said on its arrow, `receive M`, and it has no inbox to hold

Date: 2026-12-23
Status: Accepted (hamza, 2026-12-23: "yes receive M it is"). Not built. Amends item 2 of [0270](0270-the-world-is-processes-and-a-death-loses-what-it-held.md): an inbox is no parameter.

## Context

0270 gave a process its inbox as a parameter, `in ∈ Inbox(Msg)`, since a header's clauses were claims and an inbox is where values come from. hamza: "why does erlang have no mail box just an address, and why do we need the mail box, this looks more like go channels". It did: a value of its own needs rules that it is never sent, stored, copied or shared, and what those rules leave is one inbox for each process, which only that process reads. Erlang has it and never names it. It needs no set, being untyped; ours must say one.

## Decision

1. **A header says the set of messages, after its result**: `fn member(next ∈ 0..999) () receive ToMember { … }`. The clause is on the arrow: a function from S to R that may take messages of M is S → T_M(R), and M is no parameter and no part of the result. A set of functions says it too, `child ∈ fn() () receive M`.
2. **`receive { p -> e; … }`** takes from the process's own messages, and answers an element of M. **`self`** is its address, `self ∈ Address(M)`, bound by the clause as a parameter is by the header, and no reserved word.
3. **One set for a process.** What it calls that receives, or names `self`, says the same set: what comes must have an arm there, M′ ⊆ M, and what is promised by its address must be taken, M ⊆ M′. A call of one from a function with no clause, or with another set, is refused.
4. **It is written, and not found.** From `'heard(text)` nobody can know the set `text` is in, so it is a claim as a parameter's set is, and no effect of [0269](0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md), which no program writes.
5. `Inbox` and `address(in)` go.

It is the rule of Fowler, Lindley and Wadler's calculus of actors (2017, figure 8), read: a function's arrow and the judgement carry the mailbox's set, `receive` answers it, `self` is an address of it, a started term's set is its address's and has nothing to do with its starter's, and an application is of a function with the caller's own.

## Why not

- **The set at each `receive`**, `receive ToMember { … }` or `receive m ∈ ToMember`: a process may receive in several places, whose sets would have to agree; and who starts it could not read what it takes.
- **`receives M`**: a second word, and the clauses are `where`, `ensure`, `pure`.
- **A set of processes in the result**, `(Process(M))`: a second kind of value, a thing not yet run, and a helper that receives and answers has nowhere to say its answer.
- **`where self ∈ Address(M)`**: half of item 3. A message could come that has no arm.
- **`process member(…) (M)`**: the parentheses after a name are what comes out; and nothing is said of a helper.
- **A second list, `(m ∈ M)`**: one step of a process. With several receives the program would keep by hand which it is at.
- **A sign, `? M`**, Hoare's for input: to be known before it is read.

## Consequences

- `start(member(3))` needs nothing missing from the call: what `start` is given is a call that is not made here.
- **A function that waits for one answer has a set of its own, and its caller has another**, so 0270's `call` cannot be written with these words: it made a second inbox. What is missing is one operation, a process run to its end and its answer given: [concurrency-programs](../concurrency-programs.md) §4, for hamza.
- A program that must hear two libraries, each with a set, starts a process for each, or says a set that has both, through `via`.
