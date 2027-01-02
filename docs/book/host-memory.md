# 73. Memory a host gives you

Inside a program nothing changes under a name ([chapter 72](memory.md)). A host makes no such promise:
what it hands over may be its own, and may change or go away. This chapter is about memory that
comes from a host, and what a host does with what the program gives it.

The examples are in [code/memory/](code/memory/). `go run docs/book/check.go docs/book/host-memory.md` re-runs every block.

## 73.1 Memory a host gives you

Everything so far was the program's own memory. A host has memory too, and a call can answer a
table that lies in it. [Chapter 65](targets.md) gave the word: such an answer is a **window**. You may look
through it, and the host may change what is behind it.

Go's scanner is the standard example. Its documentation says that the bytes it answers may be
overwritten by the next call to `Scan`, and that it allocates nothing: that is the whole point
of it, a way to read a large file line by line without making a table for every line. [§66.1](declarations.md#a-declaration-is-believed)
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
reading the memory it is writing, the overlap of [§72.4](memory.md#lending-and-two-parts-of-one-buffer) with a host on both sides:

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

`look` is declared `pure`, and rightly: looking at a shelf changes nothing ([§66.1](declarations.md#a-declaration-is-believed)). But *pure*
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
not, unless the declaration says the table is new. The rule of [§73.1](#memory-a-host-gives-you) applies as it stands: the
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
[§67.1](callbacks.md#a-function-the-host-calls) gave a browser a function to keep, to be called at every click. Go can keep one too. Here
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

`add` does not say `ensure f' ↦ _`, so the function is kept ([§67.1](callbacks.md#a-function-the-host-calls)). The program puts one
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

## 73.2 What a host does with what you give it

The other direction. When a table goes *into* a host call, the host can do three things with it,
and the program must know which.

1. **Read it and forget it.** The table is as it was, and the host kept no address. Nothing to
   think about.
2. **Write it.** Then it must be a buffer, lent for the call ([chapter 18](state.md)'s `inout`).
3. **Keep it.** The host holds the address after the call returns. From then on the memory is
   not the program's any more.

Go has a function that does the third, and says so. `bytes.NewBuffer(buf)` makes a `Buffer` that
uses `buf` itself as its storage, and its documentation warns that "the caller should not use buf
after this call". Here is that function declared the way Go describes it, in a small host module
of our own ([§65.3](targets.md#writing-one) showed how to write one):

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

[Chapter 75](c.md) has the same thing for C: a struct whose address Windows keeps is taken by the call,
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
host does not write it. And `done` is the call that takes the reader, `where k ↦ _`, as [§74.1](points-to.md#reading)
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
the table's memory back ([§74.2](points-to.md#when-memory-is-given-back)), and with this claim it knows not to do it before the object
that reads it has ended. Without it, a sound would be played out of memory that was already
given back. Windows' own functions
for playing a sound are declared this way, in `windows/wave`.

A function of yours that answers such an object says the same in its own header, `ensure
k ↦ line`, naming the parameter that is held. One that says only `k ↦ _` is refused: it would
tell its caller that the answer holds nothing.

## What to remember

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

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#memory).

Next: [chapter 74](points-to.md), Reading `↦`.
