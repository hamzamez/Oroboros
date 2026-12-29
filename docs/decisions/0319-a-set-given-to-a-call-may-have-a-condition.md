# 0319 — A set given to a call may have a condition

Date: 2026-12-29
Status: Accepted
Follows: [ADR 0311](0311-a-definition-over-sets-is-a-family.md), [0213](0213-a-range-is-a-static-set-and-erased-or-refused.md), [0228](0228-a-separation-inside-a-former-is-its-predicate-lifted.md)

## Context

A definition may be of any set (ADR 0311), and the set is a static value (ADR 0213): it is erased, so nothing of it may wait for the run. `largest(0..len(jobs) - 1, t)` was refused for that, its end being known to the run alone,
and `largest(Even, t)` because a set with a condition has no text that a member could be named by. A heap of places in a table, a sort of row numbers and a list of the ports in use each want exactly such a set.

A set {x ∈ B : φ(x)} is two things: B, which is static, and φ, a function to truth values, which holds the numbers it names as any function does and is erased as any is. The language had both, and a program could write it so:

```oro
fn largest(S, is ∈ fn(x ∈ S) (Bool) pure, t ∈ Array(set { x ∈ S : is(x) })) (r ∈ set { x ∈ S : is(x) }) where len(t) > 0 { … }
j = largest(Nat, fn(x) { x <= len(jobs) - 1 }, t)
```

## Decision

1. **A definition over sets has a second one**, written by D, over a set and a condition on it: S is {x ∈ S : φ(x)} everywhere the header or the body names it. It is a definition as any other, proven for every φ at once.
   **Its proof is the first one's, at texts** (Reynolds 1983; Wadler 1989): a body that is of texts, as the proof asks (ADR 0313 item 5), keeps every set its elements are in, a condition's as a range's. Where the body asks something of its set, two of its sets are of one sort, its header says how many elements there are, or its elements are rows, it is proven by itself.
2. **An argument that is a set may be `{ x ∈ B : φ }` or a range with an end of the run's.** It is then B with φ, a static value of the evaluator, and the call is of the second definition at B. Anywhere else in a computation such a set
   is refused as before: Law S stands, nothing of a set reaching the run.
3. **Where the first at B says as much, the first is called** (Hoare's rule of consequence): the second definition's header is asked of `{ f(B, …) }`, a proof of two headers and of no body. `sort.by` says each element of its answer is
   one of the table's, so the answer's are in whatever set the table's are. No second code is made, and the body is proven once, whatever the condition.
4. **A function of the logic is taken at B where it asks nothing of its set**, by its body, and a theorem where its `where` asks nothing of it: its value at an element is then the same in every set that has the element.
5. **A function a definition is given is a symbol of its proof whether it answers a number or a truth value**, and of the set the definition is given as of any other; that it holds of an element is said of that element.

## Why not

- **A set that is a value of the run**, its ends carried as numbers: a set would have a representation, and each definition over sets two calling forms. The condition is a function, which the language erases already.
- **The definition proven at each call with the condition written in.** It is what a member at a plain set is not (ADR 0311), and a sort's proof was asked again at each condition.
- **The second definition alone, without the rule of consequence.** The merge sort's proof took 157 s with the condition in its invariants, against 3.5 s without; by the rule it takes 1.4 s, and its code is not made twice.
- **The first definition everywhere, the condition forgotten.** `{ t[0] + 1 }` answers a natural number of natural numbers, and not one of 0..n.
- **The free theorem taken of every body.** `t[0] + 1` at S = ℤ is a body like another; it is the typing at texts that refuses it, and without that question the theorem has no premise. It was so for a day.

## Consequences

- Refused, saying so: at such a set, a definition that goes by the cases of its set (ADR 0317), one whose body claims a value to be in it, and a function of the logic that calls itself and asks of its whole set.
- A message names the set by the header's name, `first requires t ∈ Array(S)`, since the condition is the call's.
- Built: [setgiven](../../gauntlet/results/setgiven-2026-12-29.md).
