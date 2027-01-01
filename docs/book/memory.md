# 71. Memory

Every table in a program lies somewhere in the machine's memory, and three questions can be asked
of it. *Who may write it? Until when may I read it? When is it given back?* In most languages the
answers are in the programmer's head, or in a comment, or in nobody's head at all. Here they are
in the program, and the compiler checks them.

Chapters [18](state.md), [21](maps.md) and [64](targets.md) each answered a part. This chapter puts the answers side by side, adds
what those chapters left out, and teaches the one symbol that says the rest: `↦`. [Chapter 74](c.md), on
C, leans on it.

> **A table is a value. Once it has a name, nothing changes it.**
>
> **A buffer has one writer at a time, and what it lends it gets back.**
>
> **Memory a host gives you is yours only where its declaration says so.**

Every block below is checked: `go run docs/book/check.go docs/book/memory.md` re-runs it.
Checked 2026-12-23.


## 71.1 A value that changed

Here is a Go program. Read it and say what it prints before you look.

```go
package main

import "fmt"

func main() {
    week := []int{3, 1, 4, 1, 5}
    start := week[:2]
    start = append(start, 99)
    fmt.Println(week)
}
```

```
[3 1 99 1 5]
```

Nobody wrote to `week`. The program took the first two numbers, called them `start`, and added a
number to `start`. But `start` was never a table of its own. It was a second name for the front
of `week`'s memory, and there was room after it, so `append` wrote the 99 where `week` keeps its
third number.

Every Go programmer meets this once. It is not a bug in Go: the rule is in the documentation.
What it shows is that Go's answer to *who may write it?* is "anyone who holds a name for it", and
the names are not written anywhere you can see.

The harmless version changes a number. The harmful version is the same thing with the third
question. A name outlives its memory, the memory is given back and handed to someone else, and
the old name now reads, or writes, what belongs to another part of the program. It has a name of
its own, *use after free*, and it is not rare. In February 2019 Matt Miller of Microsoft told a
conference that over twelve years about 70 percent of the security fixes Microsoft shipped were
for faults of memory. The Chromium project counted its own serious security faults the next year
and found about 70 percent again, and about half of those were uses after free.

So the three questions are not housekeeping. A language answers them somehow:

| | who may write it? | until when may I read it? | when is it given back? |
|---|---|---|---|
| C | whoever has the address | until someone frees it, and you must know who | when the program says `free` |
| Go, Java, JavaScript | whoever has a name for it | for as long as you hold the name | when a collector finds no name left |
| this language | the one name that is building it, and then nobody | for as long as you hold the name, or until a call you can point to | where its last use is, or by the host's collector |

The rest of the chapter is the last row, one cell at a time, with the program that is refused in
each.

## 71.2 Nothing changes under a name

[Chapter 14](tables.md) said a table is a function on its positions, and a function does not change. That has
a consequence for memory that is easy to miss: **a second name costs nothing.**

<!-- file docs/book/code/memory/names.oro -->
```oro
fn total(t ∈ Array(0..100)) (Int) {
    loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }
}

fn longest(t ∈ Array(0..100)) (Int) {
    loop i = 0, m = 0 { i >= len(t) -> m; t[i] > m -> again(i + 1, t[i]); else -> again(i + 1, m) }
}

// minutes walked each day: the total, and the longest walk
export fn report(walks ∈ Array(0..100)) (Int, Int) where len(walks) <= 1000 {
    same = walks
    (total(walks), longest(same))
}
```

The table has three names here: `walks`, `same`, and `t` inside each function. What Go is given
has one:

<!-- gen go docs/book/code/memory/names.oro -->
```go
func MemoryReport(v0 []byte) (int, int) {
    var v7 int = 0
    var v8 int = 0
    for ; ; v7 = (v7 + 1) {
        if (v7 >= len(v0)) {
            break
        }
        v8 = (v8 + int(v0[v7]))
        continue
    }
    var v22 int = 0
    var v23 int = 0
    for ; ; v22 = (v22 + 1) {
        if (v22 >= len(v0)) {
            break
        }
        if (int(v0[v22]) > v23) {
            v23 = int(v0[v22])
            continue
        }
        continue
    }
    return v8, v23
}
```

Both loops read `v0`. No copy was made, and none was needed, because no name can write. Giving a
table to a function, naming it again, putting it in a tuple: all free, and all safe, for the same
reason.

Now the program of [§71.1](#a-value-that-changed), in this language. A table cannot be written, so the thing to write must
be a buffer, a `var` ([chapter 18](state.md)):

<!-- file docs/book/code/memory/draft.oro -->
```oro
use io

export fn main() {
    week = array { 3, 1, 4, 1, 5 }
    var draft := week
    draft[2] := 99
    io.print_int(week[2])
    io.print_int(draft[2])
}
```

<!-- run go docs/book/code/memory/draft.oro -->
```
4
99
```

`week` still says 4. `var draft := week` did not give `week` a second name. It made a buffer
*holding what `week` holds*, and that is a copy, which you can see in what Go is given:

<!-- gen go docs/book/code/memory/draft.oro -->
```go
    v1 := make([]byte, 5)
```

So there are exactly two things, and they never blur. A name for a table shares memory and cannot
write. A `var` can write and has memory of its own. The Go program's trouble was a thing that did
both.

### The old contents of a buffer

What about a name taken for a buffer *while it is being written*?

<!-- file docs/book/code/memory/no-old.oro -->
```oro
use io

export fn main() {
    var draft := array { 3, 1, 4, 1, 5 }
    old = draft
    draft[2] := 99
    io.print_int(old[2])
}
```

`old` is meant to be the table as it was before the store: 4. To give that answer the compiler
would have to keep the old contents somewhere, which is a hidden copy of the whole buffer for one
number. It will not make one behind your back:

<!-- gen go docs/book/code/memory/no-old.oro -->
```
oro: main, line 7: a buffer's contents are read here as they were before a store: keep what is needed of them first, or copy it with alloc (ADR 0205, P3)
```

The refusal names the two ways out. Keep the number you wanted, which costs one number:

<!-- file docs/book/code/memory/old.oro -->
```oro
use io

export fn main() {
    var draft := array { 3, 1, 4, 1, 5 }
    old = draft[2]
    draft[2] := 99
    io.print_int(old)
    io.print_int(draft[2])
}
```

<!-- run go docs/book/code/memory/old.oro -->
```
4
99
```

Or, if you do want the whole table as it was, say so with `alloc`, and the copy is in your
program where a reader can see what it costs.

### A buffer put in a table

The same question comes back wearing other clothes when a table holds tables. A program keeps
its pages in a table, puts the line it is working on in the first of them, and goes on writing
the line:

<!-- file docs/book/code/memory/no-put.oro -->
```oro
use io

export fn main() {
    var pages := array { array { 0 } : _ ∈ 0..1 }
    var line := array { 5, 5 }
    pages[0] := line
    line[0] := 7
    kept = pages[0]
    io.print_int(if len(kept) > 0 { kept[0] } else { 0 })
    io.print_int(line[0])
}
```

What is in `pages[0]`? In most languages the answer is 7. The table holds the line itself and
not its contents, so a write to one is seen through the other, and a whole family of mistakes
lives there: the list of rows that turns out to be one row many times, the saved state that
changes after it was saved. Here a table holds *values*, so `pages[0]` is the line as it was
when it was put there, which is 5. To make that true the compiler would again have to copy
behind your back, and again it will not:

<!-- gen go docs/book/code/memory/no-put.oro -->
```
oro: main, line 7: a table was put in another before this store into it, and the other is read after: what it holds would change with the store. Put a copy in it, `alloc(…)` of the table (ADR 0205, P3)
```

Line 7 is the store, and that is where the choice is. Either the line is finished before it is
put away, and then no store comes after. Or it is not, and the table gets a copy:

<!-- file docs/book/code/memory/put.oro -->
```oro
use io

export fn main() {
    var pages := array { array { 0 } : _ ∈ 0..1 }
    var line := array { 5, 5 }
    pages[0] := alloc(line)
    line[0] := 7
    kept = pages[0]
    io.print_int(if len(kept) > 0 { kept[0] } else { 0 })
    io.print_int(line[0])
}
```

<!-- run go docs/book/code/memory/put.oro -->
```
5
7
```

**Some history.** The idea that a value which may be written should have exactly one name is
older than any language that enforced it. Philip Wadler's paper of 1990 has the best title in the
subject, "Linear types can change the world!". Its point was that if the type system counts the
uses of a value, a program can update in place and still be read as if nothing ever changed. The
`var` of [chapter 18](state.md) is that idea: one name writes, and when the writing is over the buffer is
frozen into a table that any number of names may read.

## 71.3 The cheapest memory is none

Before asking who owns a table, ask whether it is there at all.

<!-- file docs/book/code/memory/squares.oro -->
```oro
// the sum of the first n squares, by a table of them
export fn squares(n ∈ 0..1000) (0..10^10) {
    t = array { k * k : k ∈ 0..n - 1 }
    loop i = 0, s = 0 {
        i >= n -> s
        else -> again(i + 1, s + t[i])
    }
}
```

The program makes a table of `n` squares and then adds them up. Read what Go is given:

<!-- gen go docs/book/code/memory/squares.oro -->
```go
func MemorySquares(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 >= v0) {
            break
        }
        v5 = (v5 + (v4 * v4))
        continue
    }
    return v5
}
```

There is no table. `t` was given by a rule, a rule is a function ([chapter 14](tables.md)), and `t[i]` applied
it: `v4 * v4`. Nothing was allocated, so nothing is owned, nothing can be read too late, and
nothing has to be given back.

This is the first thing to remember about memory here. A table written as a rule is in memory
only if something makes it be: `alloc`, a `var`, or someone outside the program who needs it
there. When you want to know which, read the emitted code and look for the word `make`.

## 71.4 Lending, and two parts of one buffer

A buffer has one writer. [Chapter 18](state.md) showed how a function can be that writer for a while: its
parameter is marked `inout`, the buffer is *lent* to the call, and when the call returns the
caller has it again with whatever was stored. A part of a buffer, `b[lo:hi]`, can be lent the
same way, and nothing is copied: a part is where it begins and how long it is.

So can one call be lent two parts?

<!-- file docs/book/code/memory/shift.oro -->
```oro
use io

// copy s over d, from the front
fn copy(d ∈ Array(0..255) inout, s ∈ Array(0..255) inout) where len(s) == len(d) {
    loop i = 0 { i >= len(d) -> (); else -> { d[i] := s[i]; again(i + 1) } }
}

export fn main() {
    var b := array { 97, 98, 99, 100, 101, 102 }      // abcdef
    copy(b[3:6], b[0:3])
    io.print_line(ascii(b, 0, 6))
}
```

<!-- run go docs/book/code/memory/shift.oro -->
```
abcabc
```

The first half was copied over the second. The two parts do not touch, so inside `copy` the names
`d` and `s` are two buffers, as its author assumed. Now move the first four letters two places
along, so that the parts overlap:

<!-- file docs/book/code/memory/no-shift.oro -->
```oro
use io

// copy s over d, from the front
fn copy(d ∈ Array(0..255) inout, s ∈ Array(0..255) inout) where len(s) == len(d) {
    loop i = 0 { i >= len(d) -> (); else -> { d[i] := s[i]; again(i + 1) } }
}

export fn main() {
    var b := array { 97, 98, 99, 100, 101, 102 }      // abcdef
    copy(b[2:6], b[0:4])
    io.print_line(ascii(b, 0, 6))
}
```

<!-- gen go docs/book/code/memory/no-shift.oro -->
```
oro: main, line 10: copy is lent two parts of one buffer, b[2:6] and b[0:4], and a call owns what it is lent separately, so they must be apart: 6 <= 0 or 4 <= 2, which is false
```

**A call owns what it is lent separately.** Inside `copy`, a store into `d` must not change what
`s` reads. With these two parts it would: by the time the loop reads `s[2]`, it has already
written there, as `d[0]`. The answer would be `ababab`, and it would be `ababcd` if the loop ran
from the back. The function's author never chose between those, because the function was written
for two buffers. So the compiler asks for the proof that there are two, and here there is none.

### The story of `memcpy`

C has this function, and the same rule, written in the standard and checked by nobody.
`memcpy(d, s, n)` copies `n` bytes, and the standard says that if the two areas overlap the
behaviour is undefined. A second function, `memmove`, is the one that allows it.

For years the `memcpy` of the GNU C library on Linux copied from the front, and a program that
called it on overlapping areas could get what it wanted by luck. In 2010 the library got a
faster `memcpy` for some processors, which copied from the back. Programs that had been wrong all
along began to fail. The best known was Adobe's Flash player: on Fedora 14 the sound of some
sites came out as noise, and the report in Red Hat's tracker is titled "Strange sound on mp3
flash website". The library's side said that the fault was Flash's, which by the standard it
was. In February 2011 Linus Torvalds filed a report with the library, noting how many people the
change had hit and asking whether `memmove` could not simply be made as fast as `memcpy`. That is
the trouble with a rule nobody checks: the function, its caller and the standard had different
ideas of what was allowed, and for years they all seemed to work.

Here the rule is what lending means, and the call that breaks it does not compile. And when the
parts must overlap, there is no second function to remember. Write the loop on the buffer itself,
where it has one name and the direction is yours to choose:

<!-- file docs/book/code/memory/slide.oro -->
```oro
use io

export fn main() {
    var b := array { 97, 98, 99, 100, 101, 102 }      // abcdef
    // move the first four two places along, from the back, so nothing is read after it was written
    loop i = 3 {
        i >= 0 -> { b[i + 2] := b[i]; again(i - 1) }
        else -> ()
    }
    io.print_line(ascii(b, 0, 6))
}
```

<!-- run go docs/book/code/memory/slide.oro -->
```
ababcd
```

([§74.2](c.md#the-declaration) meets the same refusal calling the function Windows has for moving bytes, and shows how
a test in the program can be the proof that two parts are apart.)

## What to remember

- **A table is a value.** A second name is free and safe, because no name can write.
- **A `var` made from a table is a copy**, and the copy is a `make` you can find in the emitted
  code.
- **A table written as a rule may never be in memory at all.**
- **A buffer has one writer.** Lent to a call, it comes back. Two parts lent to one call must
  be apart.
- **A buffer's old contents are not kept for you.** Keep the value you need, or `alloc` a copy.
  A buffer put in a table and written after is the same case: put a copy.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#memory). What other languages do about it is in [Coming from another language](languages.md#memory).

Next: [chapter 72](host-memory.md), Memory a host gives you.
