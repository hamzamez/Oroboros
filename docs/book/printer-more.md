# 71. The printer, finished

[Chapter 70](printer.md) printed one line of C for one value. This chapter finishes the printer: what is
open and must be closed, a loop, the target's own names, running what it wrote, and what it means
that a printer is believed.

The examples are in [code/printer/](code/printer/). `go run docs/book/check.go docs/book/printer-more.md` re-runs every block.

## 71.1 What is open

An `if` is where one line for one `val` stops being enough. Here is what the printer is handed
for `larger`:

<!-- gen seen docs/book/code/printer/larger.oro -->
```
      (val (%2 bool) (lt %0 %1))
      (branch %2
        (region
          (pi %3 (int 0 99) (%0 lt %1))
          (pi %4 (int 1 100) (%1 gt %3))
          (yield %4))
        (region
          (pi %5 (int 0 100) (%0 ge %1))
          (pi %6 (int 0 100) (%1 le %5))
          (val (%7 (int 1 1)) (const 1))
          (val (%8 (int 1 101)) (add exact %5 %7))
          (yield %8))))))
```

A `branch` holds two regions, and a region holds lines, and among them there may be another
`branch`. In C that is `if (v2) { … } else { … }`. The opening parts are easy to write when they
are met. The trouble is the closing ones. When the loop comes to a `)`, which bracket has just
closed? A region wants a `}`. A `val` wants nothing. And the second region of a branch wants an
`else` in front, which the first does not.

(`pi` is new as well. `(pi %3 (int 0 99) (%0 lt %1))` says: *in here, `%0` is known to be less
than `%1`, so call it `%3`, and it lies in 0..99*. It is how what an `if` has learnt reaches the
lines under it ([§6.1](refusals.md#a-condition-is-a-fact)). For C it is a new name for an old value, `long long v3 = v0;`.)

**The answer is sixty-five years old.** In the 1950s Friedrich Bauer and Klaus Samelson, in
Munich, were working out how a machine could read a formula such as `a * (b + c)` from left to
right, once, and compute it. The difficulty was the same one: on reaching `)`, the machine must
remember what was left unfinished when the matching `(` went by. Their answer was to keep the
unfinished things in a pile, and to put each new one on top. Whatever closes next is then always
the top one. They called the pile a *Keller*, a cellar, since what goes in last comes out first,
and they published it in 1959 as *sequential formula translation*. In English the cellar became
the **stack**. Bauer was given the Computer Pioneer Award for it in 1988.

So the whole printer keeps a few tables with one entry for each bracket that is open now, and a
number `d`, how deep it stands. The first table holds what to write when that bracket closes:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
    var closing := array { "" : _ ∈ 0..DEEP }                     // what is written when the bracket at this depth closes
```

Opening a region puts `}` there, and writes the brace that opens it, with `else` in front where it
is the second region its parent has had:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
                h == "region" -> {
                    n = regions[d]
                    regions[d] := n + 1
                    closing[d + 1] := "}\n"
                    again(k + 2, d + 1, ind + 1, out ++ (if n == 0 { "{\n" } else { ctext.pad(ind) ++ "else {\n" }), "")
                }
                h == "branch" -> { closing[d + 1] := ""; again(k + 3, d + 1, ind, out ++ ctext.pad(ind) ++ "if (" ++ ctext.name(ctext.w(t, k + 2)) ++ ") ", "") }
```

And a `)` writes what was put there, and goes one up:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
        t[k] == ")"   -> {
            c = closing[d]
            yields[d] := ""; gives[d] := ""; params[d] := 0; regions[d] := 0
            back = if ind > 0 { ind - 1 } else { 0 }
            case {
                d == 0  -> again(k, d, ind, out, "a bracket closes that was not opened")
                c == "" -> again(k + 1, d - 1, ind, out, "")
                else    -> again(k + 1, d - 1, back, out ++ ctext.pad(back) ++ c, "")
            }
        }
```

`ind` is how far the C is indented, which is only there to make it readable. These tables are
`var`s of the printer's own ([§19.1](buffers.md#building-a-table-in-place)): it makes them, fills them, and they are gone when it has
answered.

The printer with the stack is `toc.oro`, and the target that names it is `c`. Its file is
`step1`'s with the `printer` line on top:

<!-- part docs/book/code/printer/c/c.oro -->
```oro
// C, as a target that somebody makes without the compiler. The next line names the program that writes its code.
printer "../print/toc.oro"
artifact "main.c"
```

<!-- gen c docs/book/code/printer/larger.oro -->
```c
long long printer_larger(long long v0, long long v1) {
    int v2 = v0 < v1;
    if (v2) {
        long long v3 = v0;
        long long v4 = v1;
        return v4;
    }
    else {
        long long v5 = v0;
        long long v6 = v1;
        long long v7 = 1;
        long long v8 = v5 + v7;
        return v8;
    }
}
```

**An `if` that has a value** needs one more table. In `x = if a < b { b } else { a }; x * 2` the
`if` does not end the function. It makes a value that the next line reads. In the text that is a
`val` whose operation is an `if`, and each of its regions ends in a `yield`. C's `if` has no
value, so the printer declares the variable first and has each `yield` assign to it. What a
`yield` does therefore depends on what it is inside: under a function it is `return`, and under
such a `val` it is an assignment. The table `yields` holds which, by depth, and a `yield` looks
down the stack for the nearest entry:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
                        op == "if" -> {
                            closing[d + 1] := ""; closing[d + 2] := ""
                            yields[d + 2] := if v == "" { "-" } else { ctext.name(v) ++ " = " }
                            again(q + 3, d + 2, ind, out ++ named ++ ctext.pad(ind) ++ "if (" ++ ctext.name(ctext.w(t, q + 2)) ++ ") ", "")
                        }
```

<!-- file docs/book/code/printer/twice.oro -->
```oro
export fn twice_larger(a ∈ 0..100, b ∈ 0..100) (Int) { x = if a < b { b } else { a }; x * 2 }
```

<!-- gen c docs/book/code/printer/twice.oro -->
```c
long long printer_twice_larger(long long v0, long long v1) {
    int v2 = v0 < v1;
    long long v3;
    if (v2) {
        long long v4 = v0;
        long long v5 = v1;
        v3 = v5;
    }
    else {
        long long v6 = v0;
        long long v7 = v1;
        v3 = v6;
    }
    long long v8 = 2;
    long long v9 = v3 * v8;
    return v9;
}
```

## 71.2 A loop, and two values that change places

A loop in the text is a `val` too. It says what it begins with, names the values that change
from one round to the next, and inside it a `break` leaves with the answer and a `continue` goes
round again with new values:

<!-- file docs/book/code/printer/swapped.oro -->
```oro
export fn swapped(x ∈ 0..100, y ∈ 0..100, n ∈ 0..10) (Int) { loop i = 0, a = x, b = y { i >= n -> a; else -> again(i + 1, b, a) } }
```

<!-- gen seen docs/book/code/printer/swapped.oro -->
```
      (val (%4 (int 0 100))
        (loop ends (init %3 %0 %1)
          (region
            (params (%5 (int 0 10)) (%6 (int 0 100)) (%7 (int 0 100)))
            (val (%8 bool) (ge %5 %2))
            (branch %8
              (region
                (pi %9 (int 0 10) (%5 ge %2))
                (pi %10 (int 0 10) (%2 le %9))
                (break %6))
              (region
                (pi %11 (int 0 9) (%5 lt %2))
                (pi %12 (int 1 10) (%2 gt %11))
                (val (%13 (int 1 1)) (const 1))
                (val (%14 (int 1 10)) (add exact %11 %13))
                (continue %14 %7 %6))))))
```

`%5`, `%6` and `%7` are `i`, `a` and `b`. They begin as `%3`, `%0` and `%1`. `ends` says the
loop was proven to end ([§10.3](loop-trust.md#does-it-stop)). In C: three variables set before a `for (;;)`, a `break` that
first stores the answer, and a `continue` that first stores the new values. Two more tables on
the stack say which loop a `break` or a `continue` belongs to: `gives`, the value the loop makes,
and `params`, where its three names stand.

Now look at the last line, `(continue %14 %7 %6)`. The new `a` is the old `b`, and the new `b` is
the old `a`. Written the obvious way, one assignment after another, that is

```c
v5 = v14; v6 = v7; v7 = v6;
```

and it is wrong. By the time `v7 = v6` runs, `v6` has already been overwritten. Both end up
holding the old `b`. I compiled exactly that by hand, beside what the printer really writes, and
called both with 3 and 8, for `n` from 0 to 4:

```
3 8 3 8 3
3 8 8 8 8
```

The first row is right: the two values change places at every round. The second row is the
obvious way. It is right twice, and a test with `n` at most 1 would have passed it.

In the IR a `continue` hands over all its values at once. Go can say that, `v5, v6, v7 = v14, v7,
v6`, which is why the compiler's own Go printer never met this. C cannot. So the printer reads
every new value into a temporary before it writes any of them:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
// the loop goes round with the values that stand from a on: every one is read before any parameter is written
fn turned(t ∈ Words, p ∈ Nat, a ∈ Nat) (String) {
    held = loop q = p + 2, j = a, s = "" invariant q >= 0 && j >= a {
        ctext.w(t, q) != "(" -> s
        else -> again(ctext.past(t, q), j + 1, s ++ ctext.kind(t, q + 2) ++ " t" ++ decimal(j - a) ++ " = " ++ ctext.name(ctext.w(t, j)) ++ "; ")
    }
    loop q = p + 2, j = 0, s = held invariant q >= 0 && j >= 0 {
        ctext.w(t, q) != "(" -> s
        else -> again(ctext.past(t, q), j + 1, s ++ ctext.name(ctext.w(t, q + 1)) ++ " = t" ++ decimal(j) ++ "; ")
    }
}
```

<!-- gen c docs/book/code/printer/swapped.oro -->
```c
long long printer_swapped(long long v0, long long v1, long long v2) {
    long long v3 = 0;
    long long v4;
    long long v5 = v3;
    long long v6 = v0;
    long long v7 = v1;
    for (;;) {
        int v8 = v5 >= v2;
        if (v8) {
            long long v9 = v5;
            long long v10 = v2;
            v4 = v6; break;
        }
        else {
            long long v11 = v5;
            long long v12 = v2;
            long long v13 = 1;
            long long v14 = v11 + v13;
            { long long t0 = v14; long long t1 = v7; long long t2 = v6; v5 = t0; v6 = t1; v7 = t2; }
            continue;
        }
    }
    return v4;
}
```

Keep this section in mind for [§71.5](#a-printer-is-a-function-and-it-is-believed). The compiler had proven `swapped`. The proof was about the
program, and said nothing of a printer that would have written the second row.

## 71.3 The target's own names

`io.print_int` is no operation of the language. It is a name this target declared, with the C to
write for it. The printer is told, after the program:

<!-- file docs/book/code/printer/hello.oro -->
```oro
use io

export fn main() {
    io.print_int(6 * 7)
    io.print_int(2^40)
}
```

<!-- gen seen docs/book/code/printer/hello.oro -->
```
  (func printer-main (params) (results)
    (region
      (val (%0 (int 42 42)) (const 42))
      (val (%1 (int 42 42)) (call io.print-int %0))
      (val (%2 (int 1099511627776 1099511627776)) (const 1099511627776))
      (val (%3 (int 1099511627776 1099511627776)) (call io.print-int %2))
      (yield))))
(hosts
  (io.print-int "printf(\"%lld\\n\", %0)"))
```

`(hosts …)` has one entry for each name of the target's that the program calls: the name, and
its spelling as the target's file gave it, with `%0`, `%1` where the operands go. So `host stmt
"printf(…)"` is written once, in the target's file, and the printer need not know that `printf`
exists. It looks the name up and puts the operands in their places. That is `spelled` and `filled`
in [ctext.oro](code/printer/print/ctext.oro), and one more arm of `line`:

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
        op == "call" && spelled(t, w(t, q + 2)) > 0
                      -> (if read?(t, e, v) { c ++ " " ++ name(v) ++ " = " } else { "" }) ++ filled(t, spelled(t, w(t, q + 2)), q + 3) ++ ";"
```

A target may have sets of its own too, beside the language's `Int` and `Bool`. One for a language
of shaders, in its module `glsl`, might say `pub set Picture = host "sampler2D"`. Where a value of
the program is in such a set, how the target spells it stands after `(hosts …)`, as
`(types (glsl.Picture "sampler2D"))`. Our C has no set of its own, so nothing is there.

A call whose value nothing reads is written as a statement, and one whose value is read gets a
variable.

<!-- gen c docs/book/code/printer/hello.oro -->
```c
#include <stdio.h>

void printer_main(void) {
    long long v0 = 42;
    printf("%lld\n", v0);
    long long v2 = 1099511627776;
    printf("%lld\n", v2);
    return;
}

int main(void) { printer_main(); return 0; }
```

The last line is the printer's doing: C starts at a function called `main`, so where the program
exports one, the printer writes C's `main` to call it. `6 * 7` and `2^40` were computed while
compiling, as on any target ([chapter 28](staging.md)).

## 71.4 Running it

`oro gen` writes the code. `oro build` writes it too, into the file the target calls its
`artifact`, or wherever `-o` says. Running is another matter:

<!-- norun c docs/book/code/printer/hello.oro -->
```
oro: target "c" has a printer of its own, and nothing here runs what it writes: `oro gen` writes it
```

The compiler knows how to run Go and how to run a Windows program. It has no idea what to do
with a file it did not write. So, by hand:

```bash
oro build -target=c -o=hello.c hello.oro
clang -o hello.exe hello.c
hello.exe
```

```
42
1099511627776
```

That is a program in this language running through a C compiler, and it is the first block of
this book that the compiler could not have produced alone.

**The same program, twice.** Because this target's `io.print_int` has the name that Go's has,
one source file runs on both. Here is one that uses everything the printer knows: a loop in a
loop, the swap, an `if` with a value, an `if` without one, a negative number.

<!-- file docs/book/code/printer/same.oro -->
```oro
use io

fn swapped(x ∈ 0..100, y ∈ 0..100, n ∈ 0..10) (Int) { loop i = 0, a = x, b = y { i >= n -> a; else -> again(i + 1, b, a) } }
fn gap(a ∈ 0..100, b ∈ 0..100) (Int) { if a == b { 0 } else { if a > b { a - b } else { b - a } } }
fn sum(n ∈ 0..100) (Int) { loop i = 0, s = 0 invariant 0 <= s && s <= i * 100 && i <= n { i >= n -> s; else -> again(i + 1, s + i) } }

export fn main() {
    loop k = 0 {
        k > 4 -> ()
        else  -> {
            io.print_int(swapped(3, 8, k))
            io.print_int(gap(k * 20, 50))
            io.print_int(sum(k * 25))
            if k == 2 { io.print_int(-1) } else { () }
            again(k + 1)
        }
    }
}
```

<!-- run go docs/book/code/printer/same.oro -->
```
3
50
0
8
30
300
3
10
1225
-1
8
10
2775
3
30
4950
```

Built for `c`, compiled with clang and run by hand, it printed the same sixteen lines. That
comparison is the only test a printer has, and [§71.5](#a-printer-is-a-function-and-it-is-believed) says why it is worth keeping.

## 71.5 A printer is a function, and it is believed

**It is a function.** The compiler does not merely hope that a printer answers the same code for
the same text. It asks for it, the way [§46.5](proofs.md#claims-about-a-function) asked it of a function handed to another. A printer
that does anything else is refused:

<!-- file docs/book/code/printer/print/loud.oro -->
```oro
use result
use io

pub fn print(ir ∈ String) (result.Result(String, String)) {
    io.print_line("printing")
    result.'ok(ir)
}
```

<!-- gen loud docs/book/code/printer/area.oro -->
```
oro: the printer of target "loud", docs\book\code\printer\print\loud.oro: main, line 19: argument 1 of printed, at its pure arrow f, runs an effect: a pure arrow's argument is a function, which writes no place it captures and runs no effect (ADR 0178)
```

Read it from *runs an effect*. A pure arrow is [§46.5](proofs.md#claims-about-a-function)'s: the compiler takes `print` as a function
that may be relied on to be one.

So a printer cannot read a file, ask the clock, or reach the network. This is not fussiness.
Compiling a program runs whatever printer its target's folder names, and a folder may have been
downloaded from anywhere. A function of a text can do nothing to the machine it runs on. It may
still keep tables of its own, as `toc` keeps its stack: storage that is made, used and dropped
inside the function is nobody else's to see.

It also means the code can be kept. The printer is compiled the first time the target is used,
which took about ten seconds for `toc` here, and after that a `gen` took half a second. It is
compiled again when it changes.

**It is believed.** Everything this book has said about proof stops at the IR. The compiler
proved that `swapped` stays in its ranges, that its loop ends, that every `exact` is exact. Then
it handed the text to fewer than three hundred lines that nobody proved. Had `turned` written its assignments
one after another, the C would have compiled, and `swapped` would have answered 8 where the
program means 3. No refusal, no warning.

This is not a new weakness. The compiler's own four printers are believed in the same way. What
holds them to account is that there are four: the same programs are run on every target, and
their answers compared, at every change to the compiler. A target made outside has that test to
write for itself, and [§71.4](#running-it) was its first line: one source, two targets, the same output.

Three habits follow from being believed, and `toc` keeps them:

- **Refuse what you were not taught.** The last `else` answers `'err`. `flat` did the same.
- **Read the words that carry a proof.** `exact` is permission. Without it, write nothing.
- **Do not improve the program.** `long long v3 = 1;` followed by `v2 + v3` is clumsy, and it is
  plainly the text it came from. A C compiler removes the clumsiness for nothing. Every clever
  thing a printer does is one more thing that is believed.

## 71.6 What is not here

- **Most of the IR.** `toc` knows integers, truth values, `if`, loops and the target's own
  calls. Tables, texts, records, integers past the word and numbers with a point all have forms
  in the text that it refuses. `ir.md`, in the compiler's `docs/spec`, has the whole notation.
- **Two results.** C answers one value:

<!-- gen c docs/book/code/printer/both.oro -->
```
oro: target "c" has no code for this program: a function of two results: C has one
```

- **Division**, left out in [§70.2](printer.md#what-c-has):

<!-- gen c docs/book/code/printer/half.oro -->
```
oro: half, line 1: `/` is not bound: it is the language's, which a claim may say anywhere, and this target has no realization of it for what is computed (`realize`, ADR 0088)
```

  Writing it is a declaration with a `where` that keeps the divisor from 0, and a `realize`.
- **A call from one function of the program to another.** Small programs come to the printer as
  one function for each export, with everything else written out inside it. In large ones a
  definition may be kept as a function of its own ([chapter 1](tour.md)), and the text then has a `call` of a
  name that is not the target's. `toc` refuses it.
- **A `build` line.** Go's target says `build "go build -o %s %s"`, and `oro build` runs it. A
  target of your own may say one for its own compiler.
- **Running.** `oro run` has nothing to run it with.

## What to remember

- **A text in brackets is read with a stack**: what is open, and what to write when it closes.
- **Values handed over together are read before any is written.**
- **It is a function**: no file, no clock, no printing. Its own tables are its own.
- **It is believed.** Refuse what you were not taught, read the words that carry a proof, and
  compare your target's answers with another's.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#a-target-of-your-own).

Next: [chapter 72](memory.md), Memory.
