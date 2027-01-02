# 74. Reading `↦`

The last two chapters used one sign for who holds what: `↦`. This chapter reads it slowly, on a
host's declaration and on a function of the program's own, says when memory is given back, and
answers the three questions the part on memory began with.

The examples are in [code/memory/](code/memory/). `go run docs/book/check.go docs/book/points-to.md` re-runs every block.

## 74.1 Reading `↦`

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
and call it later ([§67.1](callbacks.md#a-function-the-host-calls)).

The fourth row is the one claim written in a `where`, before the call and not after it. It is
for memory that one call hands out and a later call takes back, and [§79.1](windows-text.md#text-from-windows) has the pair of
Windows' functions that work this way. `x'` is x after the call ([§66.1](declarations.md#a-declaration-is-believed)). So the first declaration says: `buf` is left as it was, and the
`Buffer` is new. Look at how it can promise that. Its Go is not `bytes.NewBuffer(buf)` but
`bytes.NewBuffer(bytes.Clone(buf))`: whoever wrote the declaration read Go's warning and chose to
pay for a copy, so that every program may use it without thinking. [§73.2](host-memory.md#what-a-host-does-with-what-you-give-it)'s `over` made the other
choice for the same function, no copy and a buffer that is gone. Both are true of what they call.
The third declaration, `NewReader`, says the reader does not write the table, and does not say
the reader is new or that the table is given back, because a `Reader` goes on reading `b`'s
memory for as long as it lives. So a buffer given to it is handed on. [§73.2](host-memory.md#what-a-host-does-with-what-you-give-it)'s `lent.over` is the
same Go function with the fifth row added, and a `done` to end it: the buffer comes back.

### A declaration is believed

[§66.1](declarations.md#a-declaration-is-believed) said it of numbers, and it holds of memory. The compiler cannot read Go's source. A claim
written with `↦` is a promise *you* make on the host's behalf, and the compiler builds on it.
`lie` in [§73.2](host-memory.md#what-a-host-does-with-what-you-give-it) makes two promises that are false of `bytes.NewBuffer`:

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
writing there. This is [§72.1](memory.md#a-value-that-changed)'s Go program again, brought in through one false line of a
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
reading, which is exactly what a scanner's window cannot be used for ([§73.1](host-memory.md#memory-a-host-gives-you)):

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
one ([§73.2](host-memory.md#what-a-host-does-with-what-you-give-it)). A function the host keeps that reads it ([§73.1](host-memory.md#memory-a-host-gives-you)). And a process it is sent to, which
is [chapter 57](processes.md)'s. A body that does any of these with `x` has not given `x` back. What the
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
in [§72.4](memory.md#lending-and-two-parts-of-one-buffer)'s refusal is that connective, and so is the rule that two scanners made apart cannot
write each other. The programs in this chapter were refused by a small piece of a logic that was
invented to prove C.

## 74.2 When memory is given back

The third question. The language has no `free`. You cannot give memory back too early, or twice,
because there is no word for giving it back at all. Something still has to, and who it is depends
on the target.

On Go, the browser and the JVM it is the host's **collector**: a part of the host that looks,
from time to time, for memory no name can reach, and takes it. John McCarthy invented it for Lisp
and described it in 1960, in the paper that introduced the language. Take [chapter 18](state.md)'s sieve,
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
read memory that was given back, which is the fault [§72.1](memory.md#a-value-that-changed) counted.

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

[§73.2](host-memory.md#what-a-host-does-with-what-you-give-it)'s reader had to be let go by a call the program wrote, and a program that forgot was
refused. That is safe, and it is a chore: the compiler knew where the call was missing, so it
knew where the call belongs. One word in the declaration hands it the chore:

<!-- part docs/book/code/memory/ended/go.oro -->
```oro
    // let the reader go. `implicit`: a program need not write this call, the compiler does
    pub fn done(k ∈ Reader) () implicit where k ↦ _ { host stmt "${k}.Reset(nil)" }
```

The module is [§73.2](host-memory.md#what-a-host-does-with-what-you-give-it)'s with that word added and nothing else changed. Now the program that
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
follow each element. [§79.1](windows-text.md#text-from-windows) has the kind it was built for, a text that Windows makes and a
program must free.

## 74.3 The three questions, answered

| what you hold | who may write it | until when may you read it | given back |
|---|---|---|---|
| a table (`array { … }`, a parameter, a frozen buffer) | nobody | as long as you hold a name | as [§74.2](#when-memory-is-given-back) says for the target |
| a table by a rule, never made | there is nothing to write | always: it is computed | never taken |
| a buffer, `var b := …` | the one scope that has it | while it is yours | at its last use |
| a buffer lent, `b ∈ … inout` | the call it is lent to | after the call, with what was stored | by its owner |
| a host's answer declared `r ↦ _` | nobody after the call | as long as you hold a name | as a table's |
| a window: a host's answer with no such claim | the host | until a call that can reach its owner | by the host |
| a buffer handed on to a host | the host | not after the call | by the host |

When a program about memory is refused, find its row. The refusal names the call, and the row
says what the call did to your right to read or write.

## What to remember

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

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#memory).

Next: [chapter 75](c.md), Calling C.
