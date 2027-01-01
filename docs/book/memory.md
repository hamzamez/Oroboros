# 26. Memory

Every table in a program lies somewhere in the machine's memory, and three questions can be asked
of it. *Who may write it? Until when may I read it? When is it given back?* In most languages the
answers are in the programmer's head, or in a comment, or in nobody's head at all. Here they are
in the program, and the compiler checks them.

Chapters [15](state.md), [16](maps.md) and [24](targets.md) each answered a part. This chapter puts the answers side by side, adds
what those chapters left out, and teaches the one symbol that says the rest: `↦`. [Chapter 27](c.md), on
C, leans on it.

> **A table is a value. Once it has a name, nothing changes it.**
>
> **A buffer has one writer at a time, and what it lends it gets back.**
>
> **Memory a host gives you is yours only where its declaration says so.**

Every block below is checked: `go run docs/book/check.go docs/book/memory.md` re-runs it.
Checked 2026-12-23.

---

## 26.1 A value that changed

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

---

## 26.2 Nothing changes under a name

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

Now the program of [§26.1](#a-value-that-changed), in this language. A table cannot be written, so the thing to write must
be a buffer, a `var` ([chapter 15](state.md)):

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
`var` of [chapter 15](state.md) is that idea: one name writes, and when the writing is over the buffer is
frozen into a table that any number of names may read.

---

## 26.3 The cheapest memory is none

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

---

## 26.4 Lending, and two parts of one buffer

A buffer has one writer. [Chapter 15](state.md) showed how a function can be that writer for a while: its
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

([§27.2](c.md#the-declaration) meets the same refusal calling the function Windows has for moving bytes, and shows how
a test in the program can be the proof that two parts are apart.)

---

## 26.5 Memory a host gives you

Everything so far was the program's own memory. A host has memory too, and a call can answer a
table that lies in it. [Chapter 24](targets.md) gave the word: such an answer is a **window**. You may look
through it, and the host may change what is behind it.

Go's scanner is the standard example. Its documentation says that the bytes it answers may be
overwritten by the next call to `Scan`, and that it allocates nothing: that is the whole point
of it, a way to read a large file line by line without making a table for every line. [§24.5](targets.md#a-declaration-is-believed)
refused a program that read a window after its owner had been written. A window can go wrong in
three more ways, and each has its refusal.

### A window that leaves

<!-- file docs/book/code/memory/no-first-line.oro -->
```oro
use go
use go/bufio
use go/bufio/Scanner
use go/strings

export fn first_line(text ∈ go.bytestring) (Array(0..255)) {
    s = bufio.NewScanner(strings.NewReader(text))
    ignore(Scanner.Scan(s))
    Scanner.Bytes(s)
}
```

The function answers the scanner's own bytes. Its caller gets a table and has no way to know that
a scanner stands behind it, let alone which calls would write under it:

<!-- gen go docs/book/code/memory/no-first-line.oro -->
```
oro: first-line: `go/bufio/Scanner`.Bytes is a window into the host's memory, and it leaves the function: its caller would read it after a call that ends it. Answer a copy, or declare `ensure r ↦ _` where the host gives its memory (ADR 0191)
```

An export's answer must be memory the caller can keep. So answer a copy, and write it where it
is made:

<!-- file docs/book/code/memory/first-line.oro -->
```oro
use go
use go/bufio
use go/bufio/Scanner
use go/strings

export fn first_line(text ∈ go.bytestring) (Array(0..255)) {
    s = bufio.NewScanner(strings.NewReader(text))
    ignore(Scanner.Scan(s))
    line = Scanner.Bytes(s)
    alloc(array { line[i] : i ∈ 0..len(line) - 1 })
}
```

<!-- gen go docs/book/code/memory/first-line.oro -->
```go
    v4 := (v2.Bytes())
    v6 := append([]byte{}, v4...)
    return v6
```

One copy, written as a Go programmer writes it, and the answer is the caller's. The copy costs what it costs, and it is a
line of the program that a reader can find.

### Which call ends a window

A window ends when its owner may be written. It would be simple, and useless, to say that *any*
call ends every window: then a scanner's line could not even be printed before the next line is
read. The rule is narrower. **A window ends at a call that can reach its owner.**

<!-- file docs/book/code/memory/two.oro -->
```oro
use go
use go/bufio
use go/bufio/Scanner
use go/strings
use go/fmt

export fn main() {
    a = bufio.NewScanner(strings.NewReader("ada\nalan\n"))
    b = bufio.NewScanner(strings.NewReader("grace\nedsger\n"))
    ignore(Scanner.Scan(a))
    name = Scanner.Bytes(a)
    ignore(Scanner.Scan(b))
    fmt.Println(go.string_of_bytes(name))
    fmt.Println(go.string_of_bytes(Scanner.Bytes(b)))
}
```

<!-- run go docs/book/code/memory/two.oro -->
```
ada
grace
```

`name` is a window into scanner `a`. Between taking it and reading it the program scans `b`, and
that is fine: the two scanners were made apart and share nothing, so a call on `b` cannot write
`a`'s memory. Change that one line to scan `a` again:

<!-- file docs/book/code/memory/no-two.oro -->
```oro
use go
use go/bufio
use go/bufio/Scanner
use go/strings
use go/fmt

export fn main() {
    a = bufio.NewScanner(strings.NewReader("ada\nalan\n"))
    b = bufio.NewScanner(strings.NewReader("grace\nedsger\n"))
    ignore(Scanner.Scan(a))
    name = Scanner.Bytes(a)
    ignore(Scanner.Scan(a))
    fmt.Println(go.string_of_bytes(name))
    fmt.Println(go.string_of_bytes(Scanner.Bytes(b)))
}
```

<!-- gen go docs/book/code/memory/no-two.oro -->
```
oro: main: `go/bufio/Scanner`.Bytes is a window into the host's memory, and it is read after `go/bufio/Scanner`.Scan, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

How does the compiler know the two scanners are apart? Not by their type: two values of one type
may share memory, and two of different types may too. It goes by what the program did. Each
scanner was made by a call whose declaration says the scanner is new, and after that the two were
never given to one call together. Had the program passed both to some host function, that
function could have tied them, and from then on a call on either would end the other's windows.

### A window given back to its owner

<!-- file docs/book/code/memory/no-back.oro -->
```oro
use go
use go/bytes
use go/bytes/Buffer
use go/fmt

export fn main() {
    b = bytes.NewBufferString("again ")
    ignore(Buffer.Write(b, Buffer.Bytes(b)))
    fmt.Println(Buffer.String(b))
}
```

The program wants to double what the buffer holds: write its own bytes onto its end. But
`Buffer.Bytes(b)` is a window into `b`, and `Buffer.Write(b, …)` writes `b`. The call would be
reading the memory it is writing, the overlap of [§26.4](#lending-and-two-parts-of-one-buffer) with a host on both sides:

<!-- gen go docs/book/code/memory/no-back.oro -->
```
oro: main: `go/bytes/Buffer`.Bytes is a window into the host's memory, and it is given to `go/bytes/Buffer`.Write, which may write that memory while it reads it, or keep it. Copy it first (ADR 0191)
```

Copy it first, with the function Go has for that:

<!-- file docs/book/code/memory/back.oro -->
```oro
use go
use go/bytes
use go/bytes/Buffer
use go/fmt

export fn main() {
    b = bytes.NewBufferString("again ")
    mine = bytes.Clone(Buffer.Bytes(b))
    ignore(Buffer.Write(b, mine))
    fmt.Println(Buffer.String(b))
}
```

<!-- run go docs/book/code/memory/back.oro -->
```
again again 
```

### A window from a question

One more way to get a window is the least expected, because the call that gives it changes
nothing. Here is a small host module of our own over Go's `bytes.Buffer`, called a shelf:

<!-- file docs/book/code/memory/shelf/go.oro -->
```oro
provides go shelf {
    use go

    // a shelf of bytes: Go's bytes.Buffer, with four things to do to it
    pub set Shelf = host "*bytes.Buffer"

    // a new shelf, holding a text
    pub fn new(s ∈ go.bytestring) (b ∈ Shelf) ensure b ↦ _ { host expr "bytes.NewBufferString(${s})" import "bytes" }

    // look at what it holds: nothing is changed, so it is pure, and what it answers is the shelf's own memory
    pub fn look(b ∈ Shelf) (Array(0..255)) pure { host expr "${b}.Bytes()" import "bytes" }

    // take a copy of what it holds: pure too, and the copy is new
    pub fn copy(b ∈ Shelf) (r ∈ Array(0..255)) pure ensure r ↦ _ { host expr "bytes.Clone(${b}.Bytes())" import "bytes" }

    // empty it and put another text there
    pub fn refill(b ∈ Shelf, s ∈ go.bytestring) () { host stmt "${b}.Reset(); ${b}.WriteString(${s})" import "bytes" }
}
```

`look` is declared `pure`, and rightly: looking at a shelf changes nothing ([§24.5](targets.md#a-declaration-is-believed)). But *pure*
is a claim about what the call does, not about whose memory it answers. What `look` hands back
is the shelf's own bytes, and the next `refill` writes over them:

<!-- file docs/book/code/memory/no-look.oro -->
```oro
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    seen = shelf.look(a)
    shelf.refill(a, "SECOND")
    fmt.Println(go.string_of_bytes(seen))
}
```

<!-- gen go docs/book/code/memory/no-look.oro -->
```
oro: main: shelf.look is a window into the host's memory, and it is read after shelf.refill, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

So a table that a call answers out of a host's object is a window whether the call is pure or
not, unless the declaration says the table is new. The rule of [§26.5](#memory-a-host-gives-you) applies as it stands: the
window ends at a call that can reach its owner, and at no other.

<!-- file docs/book/code/memory/look.oro -->
```oro
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    b = shelf.new("first")
    seen = shelf.look(a)
    shelf.refill(b, "SECOND")                    // another shelf is changed: a's is as it was
    fmt.Println(go.string_of_bytes(seen))
}
```

<!-- run go docs/book/code/memory/look.oro -->
```
first
```

Two shelves, made by the same call with the same text, and they are still two. Each `new` says
its shelf is new memory, so refilling `b` cannot touch what `seen` looks at, and the program is
accepted.

And a pure call may say that what it makes is new, as `copy` does with `ensure r ↦ _`. Then its
answer is the program's to keep across anything:

<!-- file docs/book/code/memory/copied.oro -->
```oro
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    kept = shelf.copy(a)
    shelf.refill(a, "SECOND")                    // a is changed, and kept is a copy
    fmt.Println(go.string_of_bytes(kept))
    fmt.Println(go.string_of_bytes(shelf.look(a)))
}
```

<!-- run go docs/book/code/memory/copied.oro -->
```
first
SECOND
```

`kept` is a copy, taken before the refill, and still says `first`. The second line looks again,
after the refill, and sees what the shelf holds now. Asking again is always allowed: it is the
old answer that may not be read late.

### A window read by a rule

"After" has been easy to see so far: one line stood below another. A table's rule hides it.
[Chapter 14](tables.md) wrote a rule that does something, and said that its entries are made in order, one
after the other. So the body of a rule is not one place in the program. It is as many places as
the table has entries, and what the first entry does comes *before* what the second reads:

<!-- file docs/book/code/memory/no-entries.oro -->
```oro
use shelf
use go/fmt

fn first(t ∈ Array(0..255)) (0..255) { if len(t) > 0 { t[0] } else { 0 } }

export fn main() {
    a = shelf.new("a")
    seen = shelf.look(a)
    t = array { { c = first(seen); shelf.refill(a, "b"); c } : k ∈ 0..3 }
    fmt.Println(t[0])
    fmt.Println(t[3])
}
```

Read the body once and nothing is wrong with it: `seen` is read, and then the shelf is
refilled. Read it as four entries. The first reads `seen` and refills. The second reads `seen`
again, and the shelf it looks into was written by the entry before.

<!-- gen go docs/book/code/memory/no-entries.oro -->
```
oro: main: shelf.look is a window into the host's memory, and it is read after shelf.refill, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

A loop is read the same way, and for the same reason: a round comes after the round before it.
The mend is the one this section keeps giving. Ask again, where the answer is needed:

<!-- file docs/book/code/memory/entries.oro -->
```oro
use shelf
use go/fmt

fn first(t ∈ Array(0..255)) (0..255) { if len(t) > 0 { t[0] } else { 0 } }

export fn main() {
    a = shelf.new("a")
    t = array { { c = first(shelf.look(a)); shelf.refill(a, "b"); c } : k ∈ 0..3 }
    fmt.Println(t[0])
    fmt.Println(t[3])
}
```

<!-- run go docs/book/code/memory/entries.oro -->
```
97
98
```

Each entry looks at the shelf as it is when that entry is made: an `a`, which is 97, for the
first, and the `b` the first entry left there for the others. This program says what it
prints. The refused one, run as Go runs it, prints the same 97 and 98, from a text that reads
as four reads of one `seen` that never changes.

### A shelf under another name

"A call that can reach its owner" has been easy to read so far, because the owner had one name.
A host can give it a second. Here is one more function of Go's, three words long, that calls
your function with the shelf you gave it:

<!-- file docs/book/code/memory/desk/go.oro -->
```oro
provides go desk {
    use shelf

    // put a shelf in front of a function: f is called once, with b itself, and is not kept
    pub fn show(b ∈ shelf.Shelf, f ∈ fn(s ∈ shelf.Shelf) () ordered) () ensure f' ↦ _ { host stmt "${f}(${b})" }
}
```

<!-- file docs/book/code/memory/no-shown.oro -->
```oro
use desk
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    desk.show(a, fn(s) {
        seen = shelf.look(s)
        shelf.refill(a, "SECOND")                // a is refilled, and seen looks at s
        ignore(fmt.Println(go.string_of_bytes(seen)))
    })
}
```

Inside the λ there are two names, `s` and `a`. The window is into `s`. The call that follows
refills `a`. Read as the last program was read, they are two shelves, and `seen` is safe.

<!-- gen go docs/book/code/memory/no-shown.oro -->
```
oro: main: shelf.look is a window into the host's memory, and it is read after shelf.refill, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

They are one shelf, and the program would have printed `SECON`: the five bytes `seen` looks
at, after six others were written over them. Nothing in the λ says so. Only `show`'s Go does,
and the compiler does not read Go.

So it reads the declaration, and the declaration is silent. **What a host hands to your
function is anyone's.** It was not made by a call that says `↦ _`, so it is not new, and
anything the program already holds may be the same memory: `a` here, or a part of `a`, or
something reached through it. A window into it ends at *every* call that writes a host's
memory, since any of them may be writing this one. (Today that includes a refill of a shelf made
inside the λ itself, which cannot be `s`: the rule is cruder than it has to be, and errs on
the side of refusing.) The same is true of an object that a host
leaves in a variable you lent it, which is an answer by another door.

This is not a rare shape. A walk over a tree calls your function with each node, and the first
node of most walks is the root you passed in. A sort calls your comparison with two elements of
the table you are still holding. The fix is the one the message gives:

<!-- file docs/book/code/memory/shown.oro -->
```oro
use desk
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    desk.show(a, fn(s) {
        seen = shelf.look(s)
        ignore(fmt.Println(go.string_of_bytes(seen)))
        shelf.refill(a, "SECOND")
    })
    ignore(fmt.Println(go.string_of_bytes(shelf.look(a))))
}
```

<!-- run go docs/book/code/memory/shown.oro -->
```
first
SECOND
```

Read, then write. The window is used while it is still true, and the refill comes after.

### A function the host kept

One more call can reach a shelf, and it does not have the shelf among its arguments at all.
[§24.6](targets.md#a-function-the-host-calls) gave a browser a function to keep, to be called at every click. Go can keep one too. Here
is a list of things to do later, three functions over a slice of Go's:

<!-- file docs/book/code/memory/todo/go.oro -->
```oro
provides go todo {
    // a list of things to do later: Go's slice of functions
    pub set List = host "*[]func()"

    // a new list, with nothing on it
    pub fn list() (q ∈ List) ensure q ↦ _ { host expr "new([]func())" }

    // put f at the end of the list: Go keeps it, and nothing is called yet
    pub fn add(q ∈ List, f ∈ fn() () ordered) () ensure q' ↦ _ { host stmt "*${q} = append(*${q}, ${f})" }

    // call each function on the list, in the order they were put there
    pub fn do(q ∈ List) () ensure q' ↦ _ { host stmt "for _, f := range *${q} { f() }" }
}
```

`add` does not say `ensure f' ↦ _`, so the function is kept ([§24.6](targets.md#a-function-the-host-calls)). The program puts one
function on the list, looks at a shelf, and then has the list done:

<!-- file docs/book/code/memory/no-kept.oro -->
```oro
use todo
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    q = todo.list()
    todo.add(q, fn() { shelf.refill(a, "SECOND") })
    seen = shelf.look(a)
    todo.do(q)                                   // the function runs here, and refills a
    fmt.Println(go.string_of_bytes(seen))
}
```

<!-- gen go docs/book/code/memory/no-kept.oro -->
```
oro: main: shelf.look is a window into the host's memory, and it is read after todo.do, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

`todo.do(q)` is given a list, and the list is not the shelf. But on the list is a function of
this program's, and that function refills `a`. So the call reaches the shelf through the
program's own code. The refill is written on line 9 and happens at line 11, and the window was
taken between the two.

How does the compiler know that `do` is the call that runs it? It does not, and it does not
try to. `add`'s declaration says Go keeps the function. No declaration says when Go will call
it. So from the line where a function is given away to be kept, **any call that is not `pure`
may be the one that runs it**, and what the function writes may be written at each of them.
Printing a line is such a call:

<!-- file docs/book/code/memory/no-kept-line.oro -->
```oro
use todo
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    q = todo.list()
    todo.add(q, fn() { shelf.refill(a, "SECOND") })
    seen = shelf.look(a)
    fmt.Println("a line, and nothing to do with the list")
    fmt.Println(go.string_of_bytes(seen))
    todo.do(q)
}
```

<!-- gen go docs/book/code/memory/no-kept-line.oro -->
```
oro: main: shelf.look is a window into the host's memory, and it is read after `go/fmt`.Println, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

You know that `Println` does not go through somebody's list of functions. The compiler has
only the declarations, and a host that keeps a function is exactly a host that calls it when
it likes: at a click, at a timer, when a file has been read. This refusal errs on the side of
refusing, and it is the browser's ordinary day.

What ends the window is what the kept function *writes*. A function on the list that only
prints ends no window of the shelf. And the order that works is the old one, look and read in
one breath:

<!-- file docs/book/code/memory/kept.oro -->
```oro
use todo
use shelf
use go
use go/fmt

export fn main() {
    a = shelf.new("first")
    q = todo.list()
    todo.add(q, fn() { shelf.refill(a, "SECOND") })
    fmt.Println(go.string_of_bytes(shelf.look(a)))
    todo.do(q)
    fmt.Println(go.string_of_bytes(shelf.look(a)))
}
```

<!-- run go docs/book/code/memory/kept.oro -->
```
first
SECOND
```

Java programmers know this fault by a long name. A Java list that is changed while something
walks over it throws `ConcurrentModificationException`, and the name suggests two threads. Its
own documentation warns that one thread is enough, and a well-known way to meet it is this
section's: a list of listeners is being walked to call each one, and a listener, called, takes
itself off the list. Java finds it when the program runs, if it runs that way. Here the program
that reads its window after the call is not compiled.

---

## 26.6 What a host does with what you give it

The other direction. When a table goes *into* a host call, the host can do three things with it,
and the program must know which.

1. **Read it and forget it.** The table is as it was, and the host kept no address. Nothing to
   think about.
2. **Write it.** Then it must be a buffer, lent for the call ([chapter 15](state.md)'s `inout`).
3. **Keep it.** The host holds the address after the call returns. From then on the memory is
   not the program's any more.

Go has a function that does the third, and says so. `bytes.NewBuffer(buf)` makes a `Buffer` that
uses `buf` itself as its storage, and its documentation warns that "the caller should not use buf
after this call". Here is that function declared the way Go describes it, in a small host module
of our own ([§24.3](targets.md#writing-one) showed how to write one):

<!-- file docs/book/code/memory/held/go.oro -->
```oro
provides go held {
    use go
    use go/bytes

    // Go's NewBuffer as Go describes it: the Buffer takes the memory, and nothing is said of giving it back
    pub fn over(buf ∈ Array(0..255)) (b ∈ bytes.Buffer) ensure b ↦ _ { host expr "bytes.NewBuffer(${buf})" import "bytes" }

    // the same call, with two promises Go does not make: buf is left as it was, and no part of it is kept
    pub fn lie(buf ∈ Array(0..255)) (b ∈ bytes.Buffer) ensure buf' == buf && buf' ↦ _ && b ↦ _ { host expr "bytes.NewBuffer(${buf})" import "bytes" }
}
```

Leave `lie` for the next section. `over` says nothing about `buf` after the call. Saying nothing
is the weakest claim: the host may have written it, and may have kept it. So the program cannot
go on using it:

<!-- file docs/book/code/memory/no-held.oro -->
```oro
use held
use go/bytes/Buffer
use go/fmt

export fn main() {
    var line := utf8_encode("first")
    b = held.over(line)
    line[0] := 70
    fmt.Println(Buffer.String(b))
}
```

<!-- gen go docs/book/code/memory/no-held.oro -->
```
oro: main, line 8: the buffer line is used after it has already been handed on, to held.over, whose declaration does not give it back (`ensure buf' ↦ _`): the host may keep it (ADR 0191). Give the call a copy, or a table the program does not use after
```

The buffer was **handed on**. That is Go's warning, turned from a sentence in a manual into a
refusal at line 8. And a program that does what the manual asks is accepted, with no copy
anywhere:

<!-- file docs/book/code/memory/over.oro -->
```oro
use held
use go/bytes/Buffer
use go/fmt

export fn main() {
    var line := utf8_encode("first")
    line[0] := 70
    b = held.over(line)
    ignore(Buffer.WriteString(b, " and second"))
    fmt.Println(Buffer.String(b))
}
```

<!-- run go docs/book/code/memory/over.oro -->
```
First and second
```

The program built its bytes, changed one (70 is `F`), gave them away and never looked back. This
is the cheapest way to fill a Go buffer, and it is safe because the last use of `line` is the
call that takes it.

[Chapter 27](c.md) has the same thing for C: a struct whose address Windows keeps is taken by the call,
`where fr ↦ _`, and it must be a `var` that lives as long as the program does.

### An answer that holds what it was given

Handing on is final, and often it is more than the host needs. Many of a host's objects keep a
table only *for a while*: a reader over some bytes, a sound that is being played, a request
whose body is being sent. While the object lives the host reads the table. When the object is
let go, the table is nobody's but the program's again.

Go's `bytes.NewReader` is one of these. It copies nothing: the reader reads the very slice it
was made over. A declaration can say exactly that, with a name on the right of the arrow:

<!-- file docs/book/code/memory/lent/go.oro -->
```oro
provides go lent {
    // Go's Reader: it copies nothing, and reads the table it was made over
    pub set Reader = host "*bytes.Reader"

    // a reader over b. The answer holds b: Go reads b's own memory until the reader is let go
    pub fn over(b ∈ Array(0..255)) (k ∈ Reader) ensure k ↦ b && b' == b { host expr "bytes.NewReader(${b})" import "bytes" }

    // the next byte, or 0 where none is left
    pub fn next(k ∈ Reader) (0..255) ensure k' ↦ _ { host expr "func() int { c, _ := ${k}.ReadByte(); return int(c) }()" }

    // let the reader go: after it, the reader reads nothing, and the table is the program's again
    pub fn done(k ∈ Reader) () where k ↦ _ { host stmt "${k}.Reset(nil)" }
}
```

`ensure k ↦ b` reads: *the answer k holds b*. Until now the right of `↦` was always `_`,
"whatever is in it". A name there says whose memory the new object reads. `b' == b` says the
host does not write it. And `done` is the call that takes the reader, `where k ↦ _`, as [§26.7](#reading)
will read it.

So between `over` and `done` two parties have the line, the program and Go, and both only
read. A write by either would be seen by the other at a moment nobody chose:

<!-- file docs/book/code/memory/no-while.oro -->
```oro
use lent
use io

export fn main() {
    var line := utf8_encode("first")
    line[0] := 70                       // F
    k = lent.over(line)
    line[1] := 73                       // I, while the reader has the line
    io.print_int(lent.next(k))
    io.print_int(lent.next(k))
    lent.done(k)
    io.print_int(line[1])
}
```

<!-- gen go docs/book/code/memory/no-while.oro -->
```
oro: main: what lent.over gives holds the table it was given, `ensure k ↦ b`, and the table is written before lent.done ends that: the host reads it until then. Write it after, or give the call a copy (ADR 0292)
```

Would the second `next` have answered 105, the `i` that was there when the reader was made, or
73, the `I` written since? In Go it is 73, and in a language that copied at `over` it would be
105. The refusal means the question never has to be asked. Write after:

<!-- file docs/book/code/memory/after.oro -->
```oro
use lent
use io

export fn main() {
    var line := utf8_encode("first")
    line[0] := 70                       // F
    k = lent.over(line)
    io.print_int(lent.next(k))
    io.print_int(line[1])               // reading is allowed: nobody writes
    lent.done(k)
    line[1] := 73                       // I: the reader is let go, and the line is the program's
    io.print_int(line[1])
}
```

<!-- run go docs/book/code/memory/after.oro -->
```
70
105
73
```

No copy was made anywhere, and the line was never lost to the program, which is what handing
on would have cost. The price is that the reader must be let go, once, on every path, and not
used after. Forget it:

<!-- file docs/book/code/memory/no-forgot.oro -->
```oro
use lent
use io

export fn main() {
    var line := utf8_encode("first")
    k = lent.over(line)
    io.print_int(lent.next(k))
}
```

<!-- gen go docs/book/code/memory/no-forgot.oro -->
```
oro: main: what lent.over gives is not given up on every path: lent.done takes it, `where p ↦ _` (ADR 0261)
```

Or use it after it is gone:

<!-- file docs/book/code/memory/no-twice-done.oro -->
```oro
use lent
use io

export fn main() {
    var line := utf8_encode("first")
    k = lent.over(line)
    lent.done(k)
    io.print_int(lent.next(k))
}
```

<!-- gen go docs/book/code/memory/no-twice-done.oro -->
```
oro: main: what lent.over gives is read after lent.done, which takes it, `where p ↦ _`: it is read before that call, and given up once (ADR 0261)
```

On Go, forgetting `done` would cost nothing, since the collector takes the reader in the end.
The rule is the same on every target because on Windows it matters: there the compiler gives
the table's memory back ([§26.8](#when-memory-is-given-back)), and with this claim it knows not to do it before the object
that reads it has ended. Without it, a sound would be played out of memory that was already
given back. Windows' own functions
for playing a sound are declared this way, in `windows/wave`.

A function of yours that answers such an object says the same in its own header, `ensure
k ↦ line`, naming the parameter that is held. One that says only `k ↦ _` is refused: it would
tell its caller that the answer holds nothing.

---

## 26.7 Reading `↦`

The claims of the last two sections are all written with one symbol. Here are three declarations
from the module the targets give for Go's `bytes`, next to each other:

<!-- part targets/go/bytes.oro -->
```oro
    pub fn NewBuffer(buf ∈ Array(0..255)) (b ∈ Buffer) ensure buf' == buf && b ↦ _ { host expr "bytes.NewBuffer(bytes.Clone(${buf}))" import "bytes" }
    pub fn NewBufferString(s ∈ bytestring) (b ∈ Buffer) ensure b ↦ _ { host expr "bytes.NewBufferString(${s})" import "bytes" }
    pub fn NewReader(b ∈ Array(0..255)) (Reader) ensure b' == b { host expr "bytes.NewReader(${b})" import "bytes" }
```

Read `x ↦ _` as *the memory of x is given, whole, with whatever is in it*. Where it stands says
who gives and who gets:

| written in a declaration | read it as | without it |
|---|---|---|
| `r ↦ _`, r the result | the call gives you r's memory: it is new, and nobody writes it after | a table it answers is a window, and an object it answers may be tied to anything |
| `x' == x`, x a parameter | x after the call is x before it: the host did not write it | the host may have written it, so only a buffer may be given |
| `x' ↦ _`, x a parameter | the call gives x's memory back: the host kept no part of it | the host may have kept it, so a buffer given is handed on |
| `where x ↦ _`, x a parameter | the call *takes* x's memory, and it is not yours after | nothing is taken |
| `k ↦ x`, k the result, x a parameter | the answer holds x: the host reads x until a call takes k, and you may read it and not write it | a buffer given is handed on, for good |

The third row is said of a function too. `strings.Map`'s `ensure mapping' ↦ _` says that Go has let go
of the function it was given when the call ends, and a declaration without it may keep the function
and call it later ([§24.6](targets.md#a-function-the-host-calls)).

The fourth row is the one claim written in a `where`, before the call and not after it. It is
for memory that one call hands out and a later call takes back, and [§27.9](c.md#text-from-windows) has the pair of
Windows' functions that work this way. `x'` is x after the call ([§24.5](targets.md#a-declaration-is-believed)). So the first declaration says: `buf` is left as it was, and the
`Buffer` is new. Look at how it can promise that. Its Go is not `bytes.NewBuffer(buf)` but
`bytes.NewBuffer(bytes.Clone(buf))`: whoever wrote the declaration read Go's warning and chose to
pay for a copy, so that every program may use it without thinking. [§26.6](#what-a-host-does-with-what-you-give-it)'s `over` made the other
choice for the same function, no copy and a buffer that is gone. Both are true of what they call.
The third declaration, `NewReader`, says the reader does not write the table, and does not say
the reader is new or that the table is given back, because a `Reader` goes on reading `b`'s
memory for as long as it lives. So a buffer given to it is handed on. [§26.6](#what-a-host-does-with-what-you-give-it)'s `lent.over` is the
same Go function with the fifth row added, and a `done` to end it: the buffer comes back.

### A declaration is believed

[§24.5](targets.md#a-declaration-is-believed) said it of numbers, and it holds of memory. The compiler cannot read Go's source. A claim
written with `↦` is a promise *you* make on the host's behalf, and the compiler builds on it.
`lie` in [§26.6](#what-a-host-does-with-what-you-give-it) makes two promises that are false of `bytes.NewBuffer`:

<!-- file docs/book/code/memory/lie.oro -->
```oro
use held
use go
use go/bytes/Buffer
use go/fmt

export fn main() {
    var line := utf8_encode("first")
    b = held.lie(line)
    line[0] := 70
    fmt.Println(Buffer.String(b))
    fmt.Println(go.string_of_bytes(line))
}
```

<!-- run go docs/book/code/memory/lie.oro -->
```
First
First
```

The buffer was made from `first`, and nothing in the program writes to `b`. It prints `First`
all the same, because `b` kept `line`'s memory and the program, told that it had not, went on
writing there. This is [§26.1](#a-value-that-changed)'s Go program again, brought in through one false line of a
declaration. The first line printed is wrong, and no check anywhere said so.

That is the price of the symbol, and the reason the default is the weak side. Forget to write
`r ↦ _` on a function that does give new memory, and some correct program is refused, loudly,
with the claim to add named in the refusal. Write it on a function that does not, and a wrong
program is accepted in silence. When you declare a host function, read what its documentation
says about the memory before you write a `↦`, and leave it out when the documentation is silent.

### On your own functions it is proven

A function you write may make the same two claims, `r ↦ _` of its result and `x' ↦ _` of a
parameter. The difference is who answers for them. A host's declaration is believed, because
there is nothing to check it against. Your function has a body, and the compiler decides the
claim there. Start with one that is false:

<!-- file docs/book/code/memory/no-mine.oro -->
```oro
export fn same(t ∈ Array(0..9)) (r ∈ Array(0..9)) ensure r ↦ _ { t }
```

<!-- gen go docs/book/code/memory/no-mine.oro -->
```
oro: same, line 1: the body does not establish its `ensure`, r ↦ _: it may be a part of what the function is given (ADR 0261)
```

The function answers the table it was given, which is not new at all. This is `lie` of the last
section, written in the language and not in a declaration, and here it does not compile.

Now a claim that is true. The program reads lines and keeps the longest one while it goes on
reading, which is exactly what a scanner's window cannot be used for ([§26.5](#memory-a-host-gives-you)):

<!-- file docs/book/code/memory/keep.oro -->
```oro
use go
use go/bufio
use go/bufio/Scanner
use go/bytes
use go/strings
use go/fmt

// the line last read, in memory of its own
fn line(s ∈ bufio.Scanner) (r ∈ Array(0..255)) ensure r ↦ _ { bytes.Clone(Scanner.Bytes(s)) }

export fn main() {
    s = bufio.NewScanner(strings.NewReader("ada\nedsger\nalan\n"))
    longest = loop best = array {} {
        !Scanner.Scan(s) -> best
        len(Scanner.Bytes(s)) > len(best) -> again(line(s))
        else -> again(best)
    }
    fmt.Println(go.string_of_bytes(longest))
}
```

<!-- run go docs/book/code/memory/keep.oro -->
```
edsger
```

`line` answers a copy, made by `bytes.Clone`, whose own declaration says its result is new. So
the body establishes `r ↦ _`, and `main` may hold a line across any number of later `Scan`s.
Take the copy out, and the function claims what its body does not do:

<!-- file docs/book/code/memory/no-keep.oro -->
```oro
use go
use go/bufio
use go/bufio/Scanner
use go/bytes
use go/strings
use go/fmt

// the line last read, in memory of its own
fn line(s ∈ bufio.Scanner) (r ∈ Array(0..255)) ensure r ↦ _ { Scanner.Bytes(s) }

export fn main() {
    s = bufio.NewScanner(strings.NewReader("ada\nedsger\nalan\n"))
    longest = loop best = array {} {
        !Scanner.Scan(s) -> best
        len(Scanner.Bytes(s)) > len(best) -> again(line(s))
        else -> again(best)
    }
    fmt.Println(go.string_of_bytes(longest))
}
```

<!-- gen go docs/book/code/memory/no-keep.oro -->
```
oro: line, line 9: the body does not establish its `ensure`, r ↦ _: it may be a part of what `go/bufio/Scanner`.Bytes answers, a window into the host's memory. Answer a copy (ADR 0261)
```

Look at *where* that was refused: in `line`, at its header. Without the claim the same program is
refused too, but in `main`, as a window read after a `Scan`, three lines away from the function
that caused it. A claim on a function moves the refusal to the function. That matters most for
code other people call: the author of `line` learns of the mistake, once, and no caller has to.

The other claim, `x' ↦ _` of a parameter, is decided in the body too. It says that when the
function has answered, nothing holds the table it was given, so the caller may go on as if it
had never lent it. Here is a function that says so and does the opposite:

<!-- file docs/book/code/memory/no-first.oro -->
```oro
// put a line first in a table of lines, and say that the line is given back
export fn first(line ∈ Array(0..255), all ∈ Array(Array(0..255)) inout) () where len(all) > 0 ensure line' ↦ _ {
    all[0] := line
}
```

<!-- gen go docs/book/code/memory/no-first.oro -->
```
oro: first, line 3: the body does not establish its `ensure`, line' ↦ _: it is put in a table the caller has. Put a copy (ADR 0261)
```

After the call `all[0]` *is* `line`: the caller's table of lines holds it, which is the plainest
way there is of keeping something. The compiler looks for every keeper, and there are four. A
table the caller has, as here. An object of the host's made over it, as `bytes.NewBuffer` makes
one ([§26.6](#what-a-host-does-with-what-you-give-it)). A function the host keeps that reads it ([§26.5](#memory-a-host-gives-you)). And a process it is sent to, which
is [chapter 28](processes.md)'s. A body that does any of these with `x` has not given `x` back. What the
message asks for is one line:

<!-- file docs/book/code/memory/first.oro -->
```oro
use io

// put a copy of a line first in a table of lines: the line itself is given back
fn first(line ∈ Array(0..255), all ∈ Array(Array(0..255)) inout) () where len(all) > 0 ensure line' ↦ _ {
    all[0] := alloc(array { line[k] : k ∈ 0..len(line) - 1 })
}

export fn main() {
    var all := array { array { 0 } : _ ∈ 0..1 }
    var line := array { 5, 5 }
    first(line, all)
    line[0] := 7                                 // the line is still the caller's to write
    kept = all[0]
    io.print_int(if len(kept) > 0 { kept[0] } else { 0 })
    io.print_int(line[0])
}
```

<!-- run go docs/book/code/memory/first.oro -->
```
5
7
```

The table keeps a copy, made in the function, and the line is in nobody's hands when the
function has answered. So `main` goes on writing its buffer, and the table of lines still says
5. Whether to pay for the copy is the author's choice, and the claim is how a caller learns
which choice was made without reading the body.

So the one symbol has two readings, and it is worth keeping them apart:

| where `↦` is written | who answers for it | a false claim |
|---|---|---|
| a host's declaration | you, by reading the host's documentation | is accepted, and the program is wrong |
| a function of your own | the compiler, by reading the body | is refused |

A true claim on your own function may still be refused, where the compiler cannot see that the
memory is new. A false one is never taken.

**Where the symbol comes from.** In 1972 Rod Burstall showed how to prove programs that change
linked data, by describing the memory as separate pieces, each of which a change touches alone.
Around 2000, John Reynolds and Peter O'Hearn made a logic of it, *separation logic*; Reynolds's
paper of 2002 is the usual reference. Its basic sentence is `x ↦ v`: at address x there is the
value v, and *this sentence owns that cell*. Its basic connective, written ∗, joins two such
sentences and adds that they speak of different memory. "A call owns what it is lent separately"
in [§26.4](#lending-and-two-parts-of-one-buffer)'s refusal is that connective, and so is the rule that two scanners made apart cannot
write each other. The programs in this chapter were refused by a small piece of a logic that was
invented to prove C.

---

## 26.8 When memory is given back

The third question. The language has no `free`. You cannot give memory back too early, or twice,
because there is no word for giving it back at all. Something still has to, and who it is depends
on the target.

On Go, the browser and the JVM it is the host's **collector**: a part of the host that looks,
from time to time, for memory no name can reach, and takes it. John McCarthy invented it for Lisp
and described it in 1960, in the paper that introduced the language. Take [chapter 15](state.md)'s sieve,
shaped so that its buffer lives only inside one call:

<!-- file docs/book/code/memory/primes.oro -->
```oro
// how many primes are there up to n? The table of crossed numbers lives only inside the call.
export fn primes(n ∈ 2..10^6) (0..10^6) {
    var composite := array { false : _ ∈ 0..n }
    loop i = 2 {
        i * i <= n -> {
            if composite[i] { () } else {
                loop j = i * i {
                    j <= n -> { composite[j] := true; again(j + i) }
                    else -> ()
                }
            }
            again(i + 1)
        }
        else -> ()
    }
    loop k = 2, count = 0 {
        k > n -> count
        composite[k] -> again(k + 1, count)
        else -> again(k + 1, count + 1)
    }
}
```

On Go the buffer is one line, and there is no line that gives it back. Go's collector will:

<!-- gen go docs/book/code/memory/primes.oro -->
```go
    v3 := make([]bool, (v0 + 1))
```

On windows there is no collector. The program is machine code and Windows' own functions, and
nothing runs beside it looking for lost memory. So the compiler does what a careful C programmer
does. It asks Windows for the memory, and it gives it back after the buffer's last use:

<!-- gen windows docs/book/code/memory/primes.oro -->
```llvm
…
  %v4 = call ptr @term.lang.allocate(i64 %v2, i64 1)
…
  %v52 = call i1 @term.lang.release(ptr %v49, i64 %v50, i64 1)
…
```

The two functions are the Windows target's own, printed with the program: the first ends in Windows'
`HeapAlloc`, the second in its `HeapFree`. One of each is called, and both calls are written by the compiler. It could place the second because
of everything else in this chapter. `composite` is a `var`, so it has one name. It was lent to no
host that might keep it. It does not leave the function. So after the last loop reads it, nobody
can, and that is the place.

A table that does leave is not freed by the function that made it:

<!-- file docs/book/code/memory/table.oro -->
```oro
// the first n squares, as a table the caller gets
export fn squares(n ∈ 0..1000) (Array(0..10^6)) {
    alloc(array { k * k : k ∈ 0..n - 1 })
}
```

<!-- gen windows docs/book/code/memory/table.oro -->
```llvm
…
  %v2 = call ptr @term.lang.allocate_raw(i64 %v0, i64 4)
…
  ret ptr %v2
…
```

Asked for, filled, answered. There is no `release` in this function, because the memory is the
caller's now.

The rule the compiler follows is one-sided on purpose. It frees a table only where it can show
that the table has one owner and has been used for the last time, with no loop between its
making and that last use. Where it cannot show that, it does not free, and the memory stays
until the program ends. That can waste memory. It cannot
read memory that was given back, which is the fault [§26.1](#a-value-that-changed) counted.

A text is the one thing with a second rule. The same word may be put in a table twice, be a
map's key, and travel in a message, so it has no one owner to find. There the holders are
counted: each put that is not the only one adds a holder, each end takes one away, and the last
to let go gives the memory back. Nothing of it is written in a program. It is how a table of
words, a map of them and a message that holds one end on windows without their words staying
for ever.

**Some history.** Freeing memory by where a value dies, and not by a collector, was worked out
for the language ML by Mads Tofte and Jean-Pierre Talpin, whose paper "Region-Based Memory
Management" appeared in 1997. Their compiler put every value in a *region*, and the regions
formed a stack: when the part of the program that made a region ends, the whole region goes at
once. It was sound and it needed no collector. What it showed too is how much the compiler must
know about who can still reach a value, which is why this chapter came before this section.

### A host's object, ended for you

[§26.6](#what-a-host-does-with-what-you-give-it)'s reader had to be let go by a call the program wrote, and a program that forgot was
refused. That is safe, and it is a chore: the compiler knew where the call was missing, so it
knew where the call belongs. One word in the declaration hands it the chore:

<!-- part docs/book/code/memory/ended/go.oro -->
```oro
    // let the reader go. `implicit`: a program need not write this call, the compiler does
    pub fn done(k ∈ Reader) () implicit where k ↦ _ { host stmt "${k}.Reset(nil)" }
```

The module is [§26.6](#what-a-host-does-with-what-you-give-it)'s with that word added and nothing else changed. Now the program that
never mentions `done` is accepted:

<!-- file docs/book/code/memory/last-use.oro -->
```oro
use ended
use io

export fn main() {
    var line := utf8_encode("first")
    line[0] := 70                       // F
    k = ended.over(line)
    io.print_int(ended.next(k))
    io.print_int(ended.next(k))
    line[1] := 73                       // I: the reader was used for the last time a line ago
    io.print_int(line[1])
}
```

<!-- run go docs/book/code/memory/last-use.oro -->
```
70
105
73
```

And the call is in the Go, where the reader was used for the last time:

<!-- gen go docs/book/code/memory/last-use.oro -->
```go
    v23 := int(func() int { c, _ := v18.ReadByte(); return int(c) }())
    v18.Reset(nil)
```

*After its last use*, and not at the end of `main`. That is why the store two lines later is
allowed: by then the reader is gone and the line is the program's. C++ has ended objects for
its programmers since the 1980s, at the end of the block that made them, and Rust does the
same. The end of a block is easy to find and is often later than needed. Here the place is the
earliest one that is right.

Nothing else about the object changed. It is still held, so a store while it lives is still
refused, and the compiler's call counts as the end:

<!-- file docs/book/code/memory/no-between.oro -->
```oro
use ended
use io

export fn main() {
    var line := utf8_encode("first")
    line[0] := 70                       // F
    k = ended.over(line)
    io.print_int(ended.next(k))
    line[1] := 73                       // I, and the reader is used once more below
    io.print_int(ended.next(k))
    io.print_int(line[1])
}
```

<!-- gen go docs/book/code/memory/no-between.oro -->
```
oro: main: what ended.over gives holds the table it was given, `ensure k ↦ b`, and the table is written before ended.done ends that: the host reads it until then. Write it after, or give the call a copy (ADR 0292)
```

A program may still write `ended.done(k)` itself, to end the reader earlier than its last
mention would. Then that call is the end, and a use after it is refused as before.

`implicit` is the word of whoever declares the host, and only the module that owns a kind may
say how it ends. A value of such a kind may not be put in a table, where the compiler could not
follow each element. [§27.9](c.md#text-from-windows) has the kind it was built for, a text that Windows makes and a
program must free.

---

## 26.9 The three questions, answered

| what you hold | who may write it | until when may you read it | given back |
|---|---|---|---|
| a table (`array { … }`, a parameter, a frozen buffer) | nobody | as long as you hold a name | as [§26.8](#when-memory-is-given-back) says for the target |
| a table by a rule, never made | there is nothing to write | always: it is computed | never taken |
| a buffer, `var b := …` | the one scope that has it | while it is yours | at its last use |
| a buffer lent, `b ∈ … inout` | the call it is lent to | after the call, with what was stored | by its owner |
| a host's answer declared `r ↦ _` | nobody after the call | as long as you hold a name | as a table's |
| a window: a host's answer with no such claim | the host | until a call that can reach its owner | by the host |
| a buffer handed on to a host | the host | not after the call | by the host |

When a program about memory is refused, find its row. The refusal names the call, and the row
says what the call did to your right to read or write.

---

## 26.10 What other languages do

| language | who may write | reading too late | giving back |
|---|---|---|---|
| C | anyone with the address; `const` and `restrict` are promises nobody checks | possible, and the usual source of the faults [§26.1](#a-value-that-changed) counted | by hand: `free` |
| Go, Java, JavaScript | anyone with a reference | not possible for memory; possible for *contents*, as [§26.1](#a-value-that-changed) and a scanner's bytes show | a collector |
| Rust | one writer or many readers, checked; how long a borrow lasts is part of a function's type | refused by the compiler | where the owner goes out of scope |
| Haskell | nobody: values do not change | not possible | a collector |
| this language | nobody, for a table; one scope, for a buffer; the host, for a window | refused by the compiler, naming the call | a collector where the host has one; at the last use where it has none |

The row that is nearest is Rust's, and the difference is where the knowledge is written. Rust
puts it in the types of your own functions, and you write and read it there. This language reads
your functions' bodies and asks you to write it once, where it cannot read: on a host's
declaration.

---

## What to remember

- **A table is a value.** A second name is free and safe, because no name can write.
- **A `var` made from a table is a copy**, and the copy is a `make` you can find in the emitted
  code.
- **A table written as a rule may never be in memory at all.**
- **A buffer has one writer.** Lent to a call, it comes back. Two parts lent to one call must
  be apart.
- **A buffer's old contents are not kept for you.** Keep the value you need, or `alloc` a copy.
  A buffer put in a table and written after is the same case: put a copy.
- **A host's answer is a window unless its declaration says `r ↦ _`**, whether the call that
  gave it is pure or not. A window ends at a call that can reach its owner. It may not leave the
  function, and may not be given to its owner.
- **What a host hands to your function is anyone's**: it may be something you already hold
  under another name, so a window into it ends at any call that writes a host's memory.
- **A rule's entries come one after another, as a loop's rounds do**: a window read by every
  entry ends at what the entry before it wrote.
- **A function the host keeps may run at any call that is not `pure`**, and what it writes ends
  a window there.
- **A buffer given to a host that does not say `x' ↦ _` is handed on**, and is not yours after.
- **`ensure k ↦ x` says the answer holds x.** While k lives you read x and do not write it; k is
  let go once, on every path; then x is yours again.
- **On a host's declaration, `↦` is a promise you make for the host.** Left out, a correct
  program may be refused. Written falsely, a wrong program is accepted.
- **On a function of your own, `↦` is proven from its body**, and a false one is refused where
  the function is written. A parameter is not given back if a table of the caller's, a host's
  object, a kept function or a process still has it.
- **There is no `free`.** A host's collector gives memory back, or on windows the compiler does,
  at the last use, and only where it can show there is no other reader.
- **`implicit` on a host's ending call** has the compiler write that call, after the object's
  last use.

---

## Not built yet, and the decisions

Not built, each waiting for the step that brings it:

- **One statement of ownership for every kind of thing**: tables, buffers, handles, a host's
  objects and a callback's state are each ruled by what this chapter showed, and the rules were
  built one at a time. A single account, in which each operation says once what it does with
  what it is given, is designed and not built.
- **Telling the code generator what a host call does with a pointer it is given.**

One thing above is not on this list, because it is decided and not waiting: a window may not
leave its function, an export's or any other's. A result lent to the caller until its next call
would be a new kind of answer, and no program has asked for one.

The decisions behind the chapter, each with what was rejected: values do not change and a buffer
is linear ([ADR 0018](../decisions/0018-immutable-values-linear-buffers.md),
[0020](../decisions/0020-uniqueness-on-parameters.md)); a header is the caller's view of a borrow
([0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md)); an address is an offset
in a region and ownership is a view in the logic
([0084](../decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md), with
[pointers-research](../pointers-research.md)); what a call is lent, keeps and gives back is a
formula, and the default is the weakest
([0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md), with
[window-research](../window-research.md)); and storage is released at a value's death
([0096](../decisions/0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md)).
What is designed and not built is in [ownership-research](../ownership-research.md) and
[carried-research](../carried-research.md). That what a host hands to a function, and what it
leaves in a cell, is anyone's was two faults found in the compiler by naming each state of a
thing that changes ([states-2026-12-25](../../gauntlet/results/states-2026-12-25.md),
[ADR 0294](../decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md)): [§26.5](#memory-a-host-gives-you)'s
`no-shown.oro` printed `SECON` before it. That a rule's entries are rounds, and that a kept
function runs at any later call, came the same way
([epochs-2026-12-25](../../gauntlet/results/epochs-2026-12-25.md),
[oneowner-2026-12-25](../../gauntlet/results/oneowner-2026-12-25.md)): `no-entries.oro` was
accepted before them, and three false claims of `x' ↦ _` were believed. [§26.2](#nothing-changes-under-a-name)'s `no-put.oro`
was a wrong answer until 2026-12-26, finding 383 in the [index](README.md): it printed 7 where
it had put 5. What an answer holds, `k ↦ x`, is
[ADR 0292](../decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md),
built in [views-2026-12-26](../../gauntlet/results/views-2026-12-26.md) with `implicit`; the
reading of two parties who both only read is Bornat, Calcagno, O'Hearn and Parkinson's, and
writing the ending call at the last use is Reinking, Xie, de Moura and Leijen's Perceus (2021).

The sources of the chapter's history: J. McCarthy, "Recursive Functions of Symbolic Expressions
and Their Computation by Machine, Part I", *Communications of the ACM* 3(4), 1960; R. M. Burstall,
"Some Techniques for Proving Correctness of Programs which Alter Data Structures", *Machine
Intelligence* 7, 1972; P. Wadler, "Linear Types can Change the World!", in *Programming Concepts
and Methods*, North-Holland, 1990; M. Tofte and J.-P. Talpin, "Region-Based Memory Management",
*Information and Computation*, 1997; J. C. Reynolds, "Separation Logic: A Logic for Shared Mutable
Data Structures", *Proc. 17th IEEE Symposium on Logic in Computer Science*, 2002; R. Bornat,
C. Calcagno, P. O'Hearn and M. Parkinson, "Permission Accounting in Separation Logic", *POPL*,
2005; Red Hat Bugzilla
638477, "Strange sound on mp3 flash website", 2010, and Sourceware Bugzilla 12518, "memcpy acts
randomly (and differently) with overlapping areas", 2011; M. Miller's talk at BlueHat IL,
February 2019, and the Microsoft Security Response Center's "A proactive approach to more secure
code", July 2019; the Chromium project's page "Memory safety", 2020; Go's own documentation
of `append`, `bufio.Scanner.Bytes` and `bytes.NewBuffer`; and Java's documentation of
`java.util.ConcurrentModificationException`, for its note that one thread can cause it.

---

Next: [chapter 27](c.md), Calling C. The operating system's own functions, declared as C
declares them, and what this chapter's rules say of a pointer.
