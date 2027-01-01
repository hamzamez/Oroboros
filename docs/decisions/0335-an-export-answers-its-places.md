# 0335 — An export answers its places

Date: 2027-01-02
Status: Accepted (hamza, 2027-01-02). **Built**: [exportplace](../../gauntlet/results/exportplace-2027-01-02.md).

## Context

`x ∈ T inout` is a place lent to a function, and its meaning is a function of what the place held, T → T × R ([0047](0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md)). An entry point's caller is a host, which has no place of the language to lend. A table was answered so, and the parts of a record. An integer was refused in words that no program wrote:

```oro
export fn Bump(n ∈ 0..9 inout) () { if n < 9 { n := n + 1 } }
// its header declares result cell(0..9), and the body yields Int
```

## Decision

An exported function answers what is left in each place it is lent, in the order of its header, and then its own answer: `func Bump(n int) int`. What is answered is of the place's set.

## Why not

- **A pointer, `func Bump(n *int)`.** Go and C have one, JavaScript and the JVM have none, and a caller's pointer may be another's too, which `inout` says it is not.
- **To refuse it.** Then a record with one integer is answered and the integer is not.
- **A variant as a parameter** is not built for an entry point, `inout` or not ([0165](0165-a-sum-at-a-definitions-parameter-is-reduced-away.md)), and is refused by name.
