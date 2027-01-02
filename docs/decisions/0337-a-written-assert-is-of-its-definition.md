# 0337 — A written `assert` is of its definition

Date: 2027-01-02
Status: Accepted (hamza, 2027-01-02).

## Context

[0333](0333-a-written-invariant-is-of-its-definition.md) made a loop's invariant a claim about its definition, and left the `assert`, the other sentence a body says of itself, to hamza.

```oro
fn mid(lo ∈ 0..1000, hi ∈ 0..1000) (Int) where lo <= hi {
    m = lo + (hi - lo) / 2
    assert 2 * m == lo + hi
    m
}
```

Called as `mid(2, 10)` alone this was accepted, and the sentence is false of half the values the header takes. The next caller, who writes `mid(1, 10)`, meets a refusal of a line that is not theirs.

## Decision

1. An `assert` is a claim about its definition at every value that its header takes, its `where` included.
2. It is run there, as an invariant is, and refused where a run is false at it, called or not. One that stands in an arm is asked of the runs that come to it.
3. One that no run shows false and that is not proven of every value stays each call's to prove.

What a body is sure of by its callers alone is said in its header, as a `where`, which each caller owes.

## Why not

- **To leave it a statement of the call.** It then documents today's callers and reads as if it documented the function.
- **To prove it at the definition or refuse it**, and **the same of every `where` a body's calls owe**: as in 0333, a right program would be refused for want of a proof.
