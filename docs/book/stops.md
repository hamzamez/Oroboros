# 47. Does it stop?

[Chapter 10](loop-trust.md) gave the one argument there is for a loop ending: a whole number that gets
smaller every time round and cannot go below a floor. Where the compiler sees that number by the
shape of the arithmetic, the loop is proven. This chapter is about the loops where it does not
see it, what it asks then, and what a program can say to answer: an invariant ([chapter 45](facts.md)) or
an `assert` ([chapter 46](proofs.md)).

The examples are in [code/loop/](code/loop/). `go run docs/book/check.go docs/book/stops.md`
re-runs every block.

## 47.1 A question asked of each number

And here is a loop in which no subtraction and no halving shows what shrinks. [Chapter 38](bits.md)'s `x & (x
- 1)` clears the lowest 1 of `x`, so counting how often it can be done before `x` is 0 counts the
ones (Peter Wegner, 1960):

<!-- file docs/book/code/loop/ones.oro -->
```oro
use io

fn ones(v ∈ Nat) (Nat) {
    loop x = v, c = 0 { x == 0 -> c; else -> again(x & (x - 1), c + 1) }
}

export fn main() {
    io.print_line(decimal(ones(255)))
    io.print_line(decimal(ones(3^1000)))
}
```

<!-- run go docs/book/code/loop/ones.oro -->
```
8
758
```

<!-- gen go docs/book/code/loop/ones.oro -->
```
note: main: 0 of 0 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

3¹⁰⁰⁰ is a number of 1585 bits, held exactly ([chapter 5](integers.md)), and 758 of them are ones. The measure
is `x` itself: a number with one of its ones cleared is a smaller number, and it cannot go below
0. Where the compiler sees nothing shrink by the shape of the arithmetic, it asks the question
outright of each of the loop's numbers, at each `again`: is the new value less than the old, and
is it never below 0? Here both are so, by what it knows of `&`. In this program it did not need
to ask. Both calls give `ones` a number the program wrote, so every value the loop takes is known
while compiling, and the compiler runs the loop itself ([§35.12](choice-staged.md#where-staging-stops-in-a-loop)): a run that ends is a proof that
the loop ends from that start, and the Go it prints is two `Println`s of 8 and 758. Given a number
read at run time, the same loop is code again, and is proven by the question.

The question is answered from what the program says, and a program may not have said enough. The
odd part of a number is what is left when every factor of two is taken out:

<!-- file docs/book/code/loop/odd-part.oro -->
```oro
export fn odd_part(n ∈ 1..10^9) (1..10^9) {
    loop x = n {
        x % 2 == 0 -> again(x / 2)
        else -> x
    }
}
```

<!-- gen go docs/book/code/loop/odd-part.oro -->
```
note: odd-part: 1 of 1 integer operations bounded; 0 of 1 loop(s) proven terminating
…
```

Half of `x` is less than `x`, for an `x` of at least 1. And `x` is at least 1 every time round: it
starts so, and an even number that is at least 1 is at least 2, whose half is at least 1 again.
That is a proof, and it is yours. Its middle step is a statement about the loop that nothing on the
page makes, so **0 of 1**: the loop is right, and the count is honest about who proved it, you.
[Chapter 46](proofs.md) has the word that says such a step ([§46.3](proofs.md#assert)), and with it the count is 1 of 1.

## 47.2 An invariant that is why a loop ends

[§44.3](claims.md#the-first-method-intervals) left Euclid's subtracting loop at *0 of 1
loop(s) proven terminating*. On one way back `p` becomes `p - q` and `q` stays; on the other `q`
becomes `q - p` and `p` stays. So one number falls and the other does not rise, whichever way is
taken, provided that what is subtracted is at least 1. The compiler asks exactly that of a loop
whose end it does not see, of each number and each `again`: does it fall, does it stay, is it never
below 0? And it answers from what the program has claimed there. The loop had claimed nothing.
With its invariant:

<!-- file docs/book/code/claims/subtract-ends.oro -->
```oro
export fn gcd(a ∈ 1..1000, b ∈ 1..1000) (1..1000) {
    loop p = a, q = b invariant 1 <= p && 1 <= q {
        p == q -> p
        p > q -> again(p - q, q)
        else -> again(p, q - p)
    }
}
```

<!-- gen go docs/book/code/claims/subtract-ends.oro -->
```
note: gcd: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

With `1 <= q`, `p - q` is less than `p`; with `1 <= p`, `q - p` is less than `q`. Two numbers of
which one falls at every step while the other stays cannot go on for ever, since neither goes
below 1. Write the invariant as `0 <= p && 0 <= q`, which is also true, and the count is 0 of 1
again: subtracting 0 makes nothing fall.

## 47.3 Saying what falls

An `assert` before an `again` can say why a loop stops. [Chapter 9](loop.md) left one at *0 of 1 loop(s)
proven terminating*, the odd part of a number ([§10.3](loop-trust.md#does-it-stop)): its author knew that half of `x` is less
than `x`, and the page did not say it. Say what falls, where it falls:

<!-- file docs/book/code/claims/odd-part.oro -->
```oro
export fn odd_part(n ∈ 1..10^9) (1..10^9) {
    loop x = n {
        x % 2 == 0 -> { assert x / 2 < x; again(x / 2) }
        else -> x
    }
}
```

<!-- gen go docs/book/code/claims/odd-part.oro -->
```
note: odd-part: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

The `assert` is proven where it stands, from what is known of `x` there, and then it is a fact at
the `again`, which is where the compiler asks whether the loop's number falls ([§45.2](facts.md#where-facts-come-from)). An
`assert` that is false is refused as any other, so a loop cannot be talked into ending.

## What to remember

- **Where nothing is seen to shrink, the compiler asks of each of a loop's numbers, at each
  `again`**: is the new value less than the old, and is it never below 0?
- **An invariant or an `assert` may be the answer**: what is claimed of the loop is known where the
  question is asked.
- **The question is answered from what the program says.** A loop may be right and not proven,
  because a step of your proof is nowhere on the page.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#loop).

Next: [chapter 48](table-claims.md), Claims about tables.
