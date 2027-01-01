# 30. Does it stop?

[Chapter 10](loop-trust.md) gave the one argument there is for a loop ending: a whole number that gets
smaller every time round and cannot go below a floor. Where the compiler sees that number by the
shape of the arithmetic, the loop is proven. This chapter is about the loops where it does not
see it, what it asks then, and what a program can say to answer.

The examples are in [code/loop/](code/loop/). `go run docs/book/check.go docs/book/stops.md`
re-runs every block.

## 30.1 A question asked of each number

And here is a loop in which no subtraction and no halving shows what shrinks. [Chapter 21](bits.md)'s `x & (x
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
while compiling, and the compiler runs the loop itself ([§17.12](choice-staged.md#where-staging-stops-in-a-loop)): a run that ends is a proof that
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
[Chapter 32](proofs.md) has the word that says such a step ([§32.3](proofs.md#assert)), and with it the count is 1 of 1.

## What to remember

- **Where nothing is seen to shrink, the compiler asks of each of a loop's numbers, at each
  `again`**: is the new value less than the old, and is it never below 0?
- **The question is answered from what the program says.** A loop may be right and not proven,
  because a step of your proof is nowhere on the page.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#loop).

Next: [chapter 31](claims.md), Claims.
