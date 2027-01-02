# 0333 — A written invariant is of its definition

Date: 2027-01-02
Status: Accepted (hamza, 2027-01-02). **Built**: [falseinvariant](../../gauntlet/results/falseinvariant-2027-01-02.md).

## Context

```oro
fn f(n ∈ 0..10) (Int) { loop i = 0, s = 0 invariant s <= 20 { i >= n -> s; else -> again(i + 1, s + i) } }
```

s is 45 at n = 10. What a body owes is owed at each call ([0204](0204-a-line-owes-what-it-says-where-it-says-it.md)), of the values the call gives, so a program that calls `f(3)` was accepted and the sentence in it was false. A reader takes it for true, and the next caller meets a refusal of a line that is not theirs.

## Decision

1. A loop's invariant is a claim about its definition at every value that its header takes, its `where` included.
2. It is **run** there, as a claim is run before its proof is sought, and refused where a run is false at it, called or not.
3. One that no run shows false and that is not proven of every value stays each call's to prove.

## Why not

- **To prove it at the definition or refuse it.** Many a body needs what its caller knows, and an invariant that is right would be refused for want of a proof. A run says no only of what is false.
- **The same of every `where` a body's calls owe**: `t[n]` in a function that is called with n < len(t) alone. It is a duty of the call and no sentence the body says of itself. Opened in its caller it is right.
- **The same of an `assert`.** It is such a sentence too. It was not asked of hamza. Counted on 2027-01-02: of the 111 definitions with one that the corpus' programs stage, none is false at a value its header allows, so no program would be refused. hamza said yes to it the same day: [0337](0337-a-written-assert-is-of-its-definition.md).
