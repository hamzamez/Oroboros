# 0238 — A loop's integers live in objects that go round with it

Date: 2026-12-13
Status: Accepted (hamza, 2026-12-13: "carry on, follow the algebra where it leads"; 2026-12-07: "as fast as the target written by a good programmer"). Extends
[ADR 0034](0034-the-rung-above-the-word-is-a-least-fixed-point-on-the-ir.md)'s destination forms on Go, and is ADR 0100's reuse for a host's objects. **Extended to the LLVM layer's regions by [ADR 0242](0242-a-loops-numerals-go-round-with-it-on-the-llvm-layer.md).**

## Context

On Go an integer past the words is a `*big.Int`, and `math/big` writes its answer into an object it is given. The compiler used that where an operand is a loop's variable that dies: `acc = acc.Mul(acc, k)`. What a round computes on the way was a
new object each time. The digits of π, whose every digit is decided by `4q + r − t < ⌊(3q + r)/t⌋ · t`, took 2.1 times as long as by hand, with the same calls; giving the hand-written one a new object for each result made it as slow as ours.

## Decision

1. **Register allocation over objects, the registers carried by the loop.** Each object is owned by one name at a time. A round begins with the objects of the loop's owned variables and K spare ones; an operation takes a spare one; a name that
   dies gives its own back; a continue hands them all to the next round. No step makes an object or loses one, so on every path to a continue K are spare again, where K is the most any path asks for at once. The spare ones are K more variables of the
   loop, whose value nothing reads.
2. **What may go round is the greatest set** whose objects nothing else holds: not one stored in a table, yielded by a conditional, given to another loop, or given to a host that has an effect or answers an object.
3. **The host's costs decide two things, each measured.** A product or a quotient of two long integers takes an object that is neither operand, since `math/big` leaves an operand's storage and makes new. And a word's object, `big.NewInt(k)`, is left to
   Go, which keeps it on the stack; in an object of the heap it made 200! 1.2 times as long.
4. **Where K is 0 the old rule stands**, and on a target whose integers are immutable (the JVM, JavaScript) nothing is done.

## Why not

- **A pool asked at run time** (`sync.Pool`, a free list). It is decided while compiling, so nothing is asked.
- **The objects declared outside the function**, shared by its calls. Two calls at once would write one object.
- **A conditional's result going round.** Its object is one arm's or the other's, so the arms would hand over what they did not use by a permutation of their own. No program has asked.

## Consequences

- An object written while something still reads it is a wrong answer no type sees. The check compiles 60 random loops over integers a run and compares them with integers that are never written
  (`cmd/build/randombig_test.go`); with a name's object given back one operation early 10 of 20 are wrong, and with one stored in a table going round, 6.
