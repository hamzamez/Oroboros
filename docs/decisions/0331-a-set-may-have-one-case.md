# 0331 — A set may have one case

Date: 2027-01-02
Status: Accepted (hamza, 2027-01-02). **Built**: [onecase](../../gauntlet/results/onecase-2027-01-02.md).

## Context

`set ToCounter = 'add(Int)` was refused: "a variant has two constructors or more: one alone says nothing its payload does not". A process that takes one kind of message, and is to take a second next week, had to take bare integers and be rewritten, or to invent a second message.

The sentence is false. S = {add} × ℤ and ℤ are in bijection, and they are two sets. `3 ∈ ℤ` and `3 ∉ S`. What the name says is which of the two is meant, and a program that gives the one for the other is refused. It is what a unit says of a number.

## Decision

1. `set S = 'c(T)` and `set S = 'c` are sets, of one case. Everything a variant has, they have: `relevant`, `success`, messages, tables, records, patterns.
2. **Its one arm is total.** `case x { 'c(k) -> … }` needs no other, and an `else` beside it is dead code, as after the last case of any set.
3. **A case of one arm asks whose value it takes apart.** [0196](0196-a-tag-is-an-element-of-its-variants-set.md) item 2 rests on "every case has a test, a variant having two constructors or more". Here the last arm is the only one and had none, so a value of another set was taken apart by it. Its tag is compared as a first arm's is. Two tags of a set of one case are one, so the test is decided while compiling and prints nothing.
4. **Inside a program the name costs nothing**, and at an exported function it is what any variant's is: a tag and a slot. A case added later leaves the function's signature as it was.

## Why not

- **Refuse it, as before**: the reason given was wrong.
- **Print an exported result as its payload alone**, there being one tag. The signature would change on the day a second case is added, and a caller written in Go would break for a reason its author did not see.
- **Represent a set of one case differently inside** (Haskell's `newtype`): the evaluator already leaves the payload alone. Nothing was to be gained.

## Not built

- `'add(k) = e` as a binding. A `case` of one arm says it today.
- A message of a set of one case still carries its constant tag.
