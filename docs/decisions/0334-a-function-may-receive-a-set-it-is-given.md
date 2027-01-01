# 0334 — A function may receive a set that it is given

Date: 2027-01-02
Status: Accepted (hamza, 2027-01-02). **Built**: [receivegiven](../../gauntlet/results/receivegiven-2027-01-02.md).

## Context

A function over a set it is given is one definition for each set (type-algebra.md §6), and its header names the set wherever a set stands, but for one place:

```oro
fn newest(M, first ∈ M, n ∈ 1..100) (M) receive M {
    loop i = 0, x = first { i >= n -> x; else -> receive { m -> again(i + 1, m) } }
}
newest(Int, 0, 3)       // newest takes messages of M, and is called in main, which takes Int
```

So no library could hold a function that receives, and each program wrote its own.

## Decision

1. The set of `receive M` may be a parameter of the header that is a set. At a call it is the set given.
2. [0272](0272-what-a-process-takes-is-said-on-its-arrow.md)'s rule is unchanged, and asked at the call: the process that calls `newest(Int, …)` takes `Int`, the same set and no smaller one. `start(echo(Int, …))` begins a process that takes `Int`.

## Why not

- **The caller's set left out**, `newest(0, 3)` by what the caller takes. It is one way more of leaving a set out, which is found of the arguments today; asked for by nothing.
- **A call from a process that takes more**, `newest(0..5, 0, 3)` where the process takes `Int`. A message of 7 would come and have no arm (0272 item 3).
