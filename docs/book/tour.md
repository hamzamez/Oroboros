# 1. A tour

This chapter is the whole language in eleven programs, for someone who already programs in Go,
Python, JavaScript, Java, C or Rust. Most of what you will see looks like what you know: braces,
`fn`, `f(x)`, `t[i]`, infix arithmetic, `//` comments, `if` and `else`. The chapter's job is to
point at the places where it only *looks* that way. It explains little. Each program is taken from
the chapter that explains it, and says which.

**Everything printed below is real.** Each program is a file; each output and each refusal is what
the compiler gave, and `go run docs/book/check.go docs/book/tour.md` re-runs all of it and compares.
A line `…` stands for lines left out.

## 1.1 Hello

<!-- file docs/book/code/tour/hello.oro -->
```oro
use io

export fn main() {
    io.print_line("hello, " ++ "world")
}
```

```bash
oro run hello.oro
```

<!-- run go docs/book/code/tour/hello.oro -->
```
hello, world
```

The same file builds for the browser with `-target=browser`, where the line goes to the page's console. Node
runs the same module, and prints it:

<!-- run browser docs/book/code/tour/hello.oro -->
```
hello, world
```

**Like:** a file of declarations; `fn`; a call is `f(x)`; a member of a module is `io.print_line`;
strings are in double quotes; a comment is `//` to the end of the line; a newline ends a statement,
and there are no semicolons to forget.

**Unlike:**

- **There is no runtime.** No prelude, no support library, no garbage collector of ours. The
  emitted Go is a `package main` holding your functions, and the binary is what `go build` makes of
  it. The language is a **parasite**: it lives on
  a host's ecosystem and brings nothing of its own.
- **A file is a module**, named by its path. It has no `package` line and no header.
- **`export` marks what the host can call.** `export fn main()` is the program's entry.
- **`++` joins strings**, and `+` is only ever arithmetic.

## 1.2 One function, four hosts

<!-- file docs/book/code/tour/sum.oro -->
```oro
use io

export fn sum_to(n ∈ 0..65536) (Int) {
    loop acc = 0, i = 0 {
        i < n -> again(acc + i, i + 1)
        else  -> acc
    }
}

export fn main() {
    io.print_int(sum_to(10))
    io.print_int(sum_to(65536))
}
```

Read the header aloud: *sum_to takes an n in the set 0 to 65536 and gives an integer.* The body is
one loop with two variables. `main` uses it twice:

<!-- run go docs/book/code/tour/sum.oro -->
```
45
2147450880
```

Now compile it without building, to see what a host receives:

```bash
oro gen -name=tour sum.oro
```

<!-- gen go docs/book/code/tour/sum.oro -->
```go
note: sum-to: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func TourSumTo(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v5 = (v5 + 1) {
        if (v5 < v0) {
            v4 = (v4 + v5)
            continue
        }
        break
    }
    return v4
}
```

That is a Go `for` loop over two `int`s, which is what you would have written. The same source on
the other three targets:

<!-- gen browser docs/book/code/tour/sum.oro -->
```javascript
export function tourSumTo(v0) {
    let v4 = 0;
    let v5 = 0;
    for (;; v5 = (v5 + 1)) {
        if ((v5 < v0)) {
            v4 = (v4 + v5);
            continue;
        }
        return v4;
    }
}
```

<!-- gen java docs/book/code/tour/sum.oro -->
```java
    public static long tourSumTo(int v0) {
        long v4 = 0;
        int v5 = 0;
```

<!-- gen windows docs/book/code/tour/sum.oro -->
```llvm
define i64 @tour_sum_to(i64 range(i64 0, 65537) %v0) #0 {
…
  %v9 = add nuw nsw i64 %v4, %v5
  %v11 = add nuw nsw i64 %v5, 1
```

**Like:** the output. Each host gets its own idiom: Go's three-clause `for`, JavaScript's `let`,
Java's primitives, and on Windows LLVM IR that links against `kernel32` alone.

**Unlike**, and these three are most of the book:

- **`n ∈ 0..65536` is the parameter's type, and it is a set.** Java's signature shows it being
  used: the parameter is an `int` and the sum a `long`, chosen from what the ranges prove, not from
  anything the source said about widths ([chapter 5](integers.md)).
- **The compiler printed a proof count.** *2 of 2 integer operations bounded* means both additions
  were proven to stay inside every target's machine word, so each is one machine instruction and
  nothing is checked at run time. LLVM's `nuw nsw` flags are that proof, handed to the optimizer
  ([chapter 6](refusals.md)).
- **There is no `for`.** `loop` with `again` is the only iteration, and it was *proven
  terminating* ([chapter 9](loop.md)).

The targets are Go, Windows, Android and the browser; Java is how
Android is reached, and JavaScript the browser.

## 1.3 A choice is an expression

<!-- file docs/book/code/if/leap.oro -->
```oro
use io

fn leap(year) {
    case {
        year % 400 == 0 -> true
        year % 100 == 0 -> false
        year % 4 == 0 -> true
        else -> false
    }
}

fn says(year) { if leap(year) { "a leap year" } else { "not a leap year" } }

export fn main() {
    io.print_line(says(2024))
    io.print_line(says(2023))
    io.print_line(says(1900))
    io.print_line(says(2000))
}
```

<!-- run go docs/book/code/if/leap.oro -->
```
a leap year
not a leap year
not a leap year
a leap year
```

`case` tries its conditions from the top and must end in `else`, so it has a value whatever
happens. `if` is an expression too: there is no `return`, and a function's value is the value of
its body. A number is not a condition; only `true` and `false` choose. [Chapter 4](choice.md).

## 1.4 A claim is proven, or the program is refused

<!-- file docs/book/code/integers/ex-no-die.oro -->
```oro
use io

set Die = 1..6

fn next(d ∈ Die) (Die) { d + 1 }

export fn main() {
    io.print_int(next(2))
}
```

<!-- gen go docs/book/code/integers/ex-no-die.oro -->
```
oro: next, line 5: the body does not establish 1 <= result && result <= 6; its result is [2, 7]
  known: 0 < d, d <= 6
  false at: d = 6
```

`set Die = 1..6` names a set, and `(Die)` after the parameters claims that the result is in it. The
program only ever asks for the throw after 2, and it is refused all the same: a claim is about
every value its set allows, and the compiler found the one that breaks it. There is no overflow
and no index out of range at run time, because what is not proven does not compile. Chapters
[5](integers.md) and [6](refusals.md).

## 1.5 A loop, and a text

<!-- file docs/book/code/loop/ex-ruler.oro -->
```oro
use io

fn ruler(n ∈ 1..20) (String) {
    loop i = 2, s = "1" {
        i <= n -> again(i + 1, s ++ " " ++ decimal(i))
        else -> s
    }
}

export fn main() {
    io.print_line(ruler(5))
    io.print_line(ruler(12))
}
```

<!-- run go docs/book/code/loop/ex-ruler.oro -->
```
1 2 3 4 5
1 2 3 4 5 6 7 8 9 10 11 12
```

`loop` names its variables and their first values; an arm either gives the answer or says
`again` with the next values. Nothing changes: each time round the names are bound afresh. A text
is joined with `++`, and a number is not turned into text for you: `decimal(i)` does it. Chapters
[8](text.md) and [9](loop.md).

## 1.6 A table, and a position that is proven

<!-- file docs/book/code/tables/ex-largest.oro -->
```oro
use io

fn largest(t ∈ Array(0..1000)) (0..1000) where 1 <= len(t) {
    loop i = 1, m = t[0] {
        i < len(t) -> again(i + 1, if t[i] > m { t[i] } else { m })
        else -> m
    }
}

export fn main() {
    io.print_int(largest(array { 3, 9, 4 }))
    io.print_int(largest(array { 7 }))
}
```

<!-- run go docs/book/code/tables/ex-largest.oro -->
```
9
7
```

`t[i]` compiles only where `i` is proven to be a position of `t`. Here the loop's own test,
`i < len(t)`, is the proof, and `t[0]` rests on the `where` in the header, which every caller
owes. [Chapter 14](tables.md).

## 1.7 Something, or nothing

<!-- file docs/book/code/tables/ex-position.oro -->
```oro
use io

fn position(t ∈ Array(0..1000), x ∈ 0..1000) {
    loop i = 0 {
        i >= len(t) -> 'none
        t[i] == x -> 'some(i)
        else -> again(i + 1)
    }
}

fn show(p) {
    case p {
        'some(i) -> io.print_int(i)
        'none -> io.print_line("not there")
    }
}

export fn main() {
    show(position(array { 30, 10, 20 }, 20))
    show(position(array { 30, 10, 20 }, 5))
}
```

<!-- run go docs/book/code/tables/ex-position.oro -->
```
2
not there
```

There is no `null`. A search that may find nothing answers `'some(i)` or `'none`, and the only
way to the `i` is a `case` with an arm for each. A tag such as `'none` is a piece of data that is
its own name. Chapters [11](data.md) and [12](option.md).

## 1.8 State is local, and a table never changes under you

<!-- file docs/book/code/state/ex-doubled.oro -->
```oro
use io

fn doubled(t ∈ Array(0..1000)) (Array(Int)) {
    var b := array { 0 : _ ∈ 0..len(t)-1 }
    loop i = 0 {
        i < len(t) -> { b[i] := 2 * t[i]; again(i + 1) }
        else -> b
    }
}

export fn main() {
    d = doubled(array { 3, 9, 4 })
    io.print_int(d[0])
    io.print_int(d[1])
    io.print_int(d[2])
}
```

<!-- run go docs/book/code/state/ex-doubled.oro -->
```
6
18
8
```

`var` makes something that can be written, and a `var` that holds a table is a buffer, written one
position at a time. When its block ends it is an ordinary table, and no name can write it again.
Chapters [18](state.md) and [19](buffers.md).

## 1.9 A failure is a value

<!-- file docs/book/code/fail/ex-digit.oro -->
```oro
use io
use result

fn digit(c ∈ 0..255) { if 48 <= c && c <= 57 { result.'ok(c - 48) } else { result.'err(c) } }

fn sum(a ∈ 0..255, b ∈ 0..255) {
    try result.'ok(x) = digit(a),
        result.'ok(y) = digit(b) {
        result.'ok(x + y)
    }
}

fn show(r) {
    case r {
        result.'ok(v) -> io.print_int(v)
        result.'err(c) -> io.print_line("not a digit: " ++ decimal(c))
    }
}

export fn main() {
    show(sum(51, 52))
    show(sum(51, 120))
}
```

<!-- run go docs/book/code/fail/ex-digit.oro -->
```
7
not a digit: 120
```

There are no exceptions. A function that can fail answers `'ok` or `'err`, and `try` passes a
failure on: its steps run from left to right, and the first that is not `'ok` is the answer. Each
place a function can leave early says so. [Chapter 23](failures.md).

## 1.10 Many at once

<!-- file docs/book/code/processes/count.oro -->
```oro
use io

set ToCount = 'add(0..100) ∪ 'ask(Address(Int))

fn count() () receive ToCount {
    loop n = 0 {
        receive {
            'add(k)    -> again((n + k) % 1000)
            'ask(from) -> { send(from, n); again(n) }
        }
    }
}

export fn main() () receive Int {
    c = start(count())
    send(c, 'add(3))
    send(c, 'add(4))
    send(c, 'ask(self))
    receive { n -> io.print_int(n) }
}
```

<!-- run go docs/book/code/processes/count.oro -->
```
7
```

A process is a function running on its own. Nothing else can read or write what it holds, and the
only way to it is a message: `start` begins one and answers its address, `send` never waits, and
`receive` takes a message that one of its patterns matches. The header says which messages a
process takes, and a `send` of anything else does not compile. [Chapter 57](processes.md).

## 1.11 Two files

<!-- file docs/book/code/mods/geometry.oro -->
```oro
pub fn area(w, h) { w * h }

pub fn perimeter(w, h) { twice(w + h) }

fn twice(n) { 2 * n }
```

<!-- file docs/book/code/mods/room.oro -->
```oro
use geometry
use io

export fn main() {
    io.print_int(geometry.area(3, 4))
    io.print_int(geometry.perimeter(3, 4))
}
```

<!-- run go docs/book/code/mods/room.oro -->
```
12
14
```

A file is a module, named by its path. `pub` lets another file name a definition, and a name from
another module is always written with the module in front. [Chapter 25](modules.md).

## 1.12 Where the book goes from here

Part 1 teaches what most of these programs used, one brick at a time, and ends with two whole
programs. Part 2 looks under a program: what the compiler makes of it, and how a machine holds its
values. Part 3 is about proving: what the compiler proves, how to say more, and where the method
ends. Part 4 is many things at once: processes, messages, time. Part 5 has larger designs: a
function for every set, and notations. Part 6 is about hosts: declaring one, making a target,
memory, C and Windows.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#a-tour). What other languages do about it is in [Coming from another language](languages.md#a-tour).

Next: [chapter 2](functions.md), Functions and names. From there the book goes one brick at a
time, each chapter using only what the ones before it introduced; [the book's README](README.md)
lists the chapters.
