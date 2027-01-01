# 24. Targets

One line has been in nearly every program since [chapter 1](tour.md), and it has never been explained:

```oro
use io
```

`io.print_line` is not part of the language. Neither is `io.print_int`, nor `os.ReadFile`,
nor `num.decimal`. [Chapter 2](fn.md) said the compiler runs a program until only names the target provides
are left to write down, and stopped there. Fifteen chapters later it is time to look at the other side of
that sentence. So the question of this chapter is: **where do the names at the bottom come
from, and how does one program come out as Go, JavaScript, Java and a Windows executable?**

The answer is three sentences.

> **A target is a set of declarations**: for each thing a host can do, a header saying what
> it takes and gives, and the host's own text to emit.
>
> **A declaration is a claim about the host that the compiler cannot check.** It is believed.
> Everything proven in a program rests on those claims being true.
>
> **A program runs on a target when every name it reaches is provided there.** That is
> computed, and reported.

Along the way: the two hard problems of calling someone else's code, how one name gets four
implementations, what happens when a declaration lies, and where the "word" of [chapter 7](integers.md)
and the `[]byte` of [chapter 14](tables.md) were actually decided.

The examples are in [code/hosts/](code/hosts/). `go run docs/book/check.go
docs/book/targets.md` re-runs every block. Checked 2026-12-23.

---

## 24.1 What `io.print_line` is

<!-- file docs/book/code/hosts/hello.oro -->
```oro
use io

export fn main() {
    io.print_line("hello")
    io.print_int(6 * 7)
}
```

<!-- gen go docs/book/code/hosts/hello.oro -->
```go
import "fmt"

func HostsMain() {
    fmt.Println("hello")
    fmt.Println("42")
    return
}
```

<!-- gen browser docs/book/code/hosts/hello.oro -->
```js
export function hostsMain() {
    console.log("hello");
    console.log("42");
    return;
}
```

The same two lines became `fmt.Println` on Go and `console.log` on JavaScript, and Go got an
`import "fmt"` at the top. Nothing in the compiler knows the words `fmt` or `console`. They
come from small files that describe each host. Here is the one for JavaScript's
console:

<!-- part targets/js/namespaces.oro -->
```oro
module js/console {
    pub fn log(data ∈ Array(Any)) () variadic ensure data' == data { host stmt "console.log(...${data})" }
```

Read it a piece at a time.

- **`module js/console { … }`**: a module of the target `js`, named after the thing in the host it describes.
- **`pub fn log(data ∈ Array(Any)) ()`**: an ordinary header, `pub` so that other files may name it ([chapter 4](modules.md)'s
  rule). It takes a list of values of any kind and gives back nothing, `()`: the standard's `log` returns `undefined`.
- **`variadic`**: a call writes the list as its arguments, `console.log("at", n)`, as many as it likes.
- **`ensure data' == data`**: `log` leaves what it is given as it was.
- **`{ host stmt "console.log(...${data})" }`**: where a body would be, there is host
  text. `${data}` is where the arguments go, and the three dots are JavaScript's own way to give a list as arguments.

A function whose body is `host …` is a **declaration**. It does not say how to print. It
says: *the host can do this; here is how to ask, and here is what I claim about it.*
The compiler stops at a declared name and writes the call down, because there is no body to run. That is the precise
meaning of [chapter 2](fn.md)'s "until only what the target provides is left".

`io` itself declares nothing. It is a library written over declarations like that one, a small file for each
target. Here is Go's:

<!-- part lib/io/go.oro -->
```oro
provides go io {
    use io
…
    use go/fmt
    // fmt's own calls, declared and checked in targets/go (ADR 0195 item 3). What is said answers nothing (ADR 0297).
    pub fn print_line(s ∈ String) () { fmt.Println(s); () }
```

**`provides go io { … }`** says: on the target `go`, the module `io` has these members. And `print_line` there is an
ordinary definition: call `fmt.Println`, and answer nothing, `()`. JavaScript's file says the same of `console.log`. The
text `fmt.Println(…)` is written once, in the file that declares Go's `fmt`:

<!-- part targets/go/fmt.oro -->
```oro
    pub fn Println(a ∈ Array(go.Value)) () variadic ensure a' == a && a' ↦ _ { host stmt "fmt.Println(${a}...)" import "fmt" }
```

`import "fmt"` is what the emitted file must import for that text to mean anything. A program that never prints never
imports it.

`print_int` is a definition too, and the same one in every target's file. JavaScript's:

<!-- part lib/io/js.oro -->
```oro
provides js io {
    use io
…
    pub fn print_int(n ∈ Int) () { io.print_line(decimal(n)) }
}
```

Print the integer's `decimal` text, [chapter 7](integers.md)'s rendering of any integer, and answer nothing. `decimal`
is the target's in turn: on a value its facts keep in the word it is the host's own formatting,
`strconv.Itoa` and `String`, and on a value above the word the host's big integer's. One name,
`n ∈ Int`, prints every integer. The 42 above was known while compiling, so its text was too. A number
that arrives with the call is turned into text by the host:

<!-- file docs/book/code/hosts/count-of.oro -->
```oro
use io

export fn show(n ∈ 0..1000) { io.print_int(n) }
```

<!-- gen go docs/book/code/hosts/count-of.oro -->
```go
func HostsShow(v0 int) {
    fmt.Println((strconv.Itoa(v0)))
    return
}
```

<!-- gen browser docs/book/code/hosts/count-of.oro -->
```js
export function hostsShow(v0) {
    console.log((String(v0)));
    return;
}
```

---

## 24.2 The anatomy of a declaration

Go's own library is declared the same way, a file per package, under `targets/go/`. Three
declarations from `go/strings`, which [chapter 10](text.md) used:

<!-- part targets/go/strings.oro -->
```oro
    pub fn Index(s ∈ bytestring, substr ∈ bytestring) (-1..2^63-1) pure {
        host expr "strings.Index(${s}, ${substr})" import "strings"
    }
…
    pub fn ToUpper(s ∈ bytestring) (String) pure { host expr "strings.ToUpper(${s})" import "strings" }
…
    pub fn Repeat(s ∈ bytestring, count ∈ Word) (bytestring) pure
        where count >= 0 && (count < 2^15 || len(bytes_of_string(s)) * count <= 2^63 - 1) {
        host expr "strings.Repeat(${s}, ${count})" import "strings"
    }
```

Every part of a header that this book has taught appears, and each one now means *a fact
about Go that somebody looked up*.

**`host expr` or `host stmt`.** An *expression* has a value and can sit inside a larger
expression: `strings.Index(a, b) + 1`. A *statement* is done for its effect and stands on a
line of its own: `fmt.Println(s)`. The declaration says which the host text is, because the
emitter has to know where it may be put.

**`pure`, or its absence.** [Chapter 6](effects.md): an effect may not be dropped, copied or moved, and a
pure computation may. `strings.Index` only looks, so it is `pure`. `print_line` is not
marked, so it is taken to have an effect. The default is the safe one. A declaration with no
`pure` is never reordered or removed, and the worst a forgotten `pure` costs is a missed
optimization.

**The parameters' sets.** `count ∈ Word`: Go's `int`, the word, which the Go module names once,
`set Word = -2^63..2^63-1`. Not `Int`, which is every integer and which no Go function takes.
Nor `Nat`: it has no upper end, and a declaration that gives a host's integer a set with one end
is refused, *"which has no end on one side, and a host's integer is held in a word"*. A count of
Go's is `0..2^63-1`. A
call must prove its count is a word, as a table's store must prove its value is. And `where
count >= 0`: Go's `strings.Repeat` panics on a negative count. Declared this way, that panic is
[chapter 18](claims.md)'s obligation. Every call must prove `count >= 0`, and a program that could pass −1
does not compile.

**The result's set.** `(-1..2^63-1)` for `Index`: Go's documentation says it returns −1 for
"not found" and otherwise a position. That range is what the compiler knows about the
result. And `ToUpper` gives a `String` where `Repeat` gives a `bytestring`: [chapter 10](text.md)'s
distinction, and the comment above those lines in the file records how it was established,
by running Go's `ToUpper` on a million inputs to see whether it could ever return invalid
text.

So a host function with a precondition, a failure mode and a range of results is written
down as a header, in the same notation as your own functions, and from then on the compiler
treats a call of it exactly as it treats a call of yours.

---

## 24.3 Writing one

Declarations are not reserved for the people who wrote the compiler. Go has a clock, and
nothing in the library reaches it. Make a folder named for the module, and in it a file
named for the target:

<!-- file docs/book/code/hosts/clock/go.oro -->
```oro
provides go clock {
    pub fn seconds() (0..2^62) { host expr "time.Now().Unix()" import "time" }
    pub fn year_of(s ∈ 0..2^62) (1970..9999) pure { host expr "time.Unix(${s}, 0).UTC().Year()" import "time" }
}
```

Two declarations.

- **`seconds`** reads the clock: seconds since the start of 1970, the way nearly every
  computer counts time. It has no `pure`, and must not: two calls give two different
  answers. It is the effect of [chapter 6](effects.md) that was called "reading the world".
- **`year_of`** computes the calendar year of such a count. Same input, same output, no
  effect: `pure`.

The folder is the rule, not a habit. A module's path starts with its package, `clock` here,
and a fragment is read only inside its package's folder. Put a fragment for a module
`daytime` in a folder named `dates`:

<!-- file docs/book/code/hosts/dates/go.oro -->
```oro
provides go daytime {
    pub fn seconds() (0..2^62) { host expr "time.Now().Unix()" import "time" }
}
```

<!-- file docs/book/code/hosts/when.oro -->
```oro
use io
use daytime

export fn main() { io.print_int(daytime.seconds()) }
```

<!-- gen go docs/book/code/hosts/when.oro -->
```
oro: docs/book/code/hosts/when.oro: in main, line 4: daytime.seconds is not bound — it is not a parameter, not a definition, and not a primitive on this target
  `use daytime` matched no file on the search path and this target provides no module daytime either. docs/book/code/hosts/dates/go.oro provides it, but a fragment is read only in its module's package (ADR 0184): move it into daytime/, beside the program or in lib/.
```

A library says what its own modules are on a host, and no other library's. If any file could
speak for any module, then a copy of the library left in a folder under the program, or a
second library that also mentions `io`, would give `io` two meanings, and the program would be
refused for a file it never named. Between two folders on the search path the nearer one owns
a package, as it does for a module's file.

A program uses the module by name, like any other:

<!-- file docs/book/code/hosts/year.oro -->
```oro
use io
use clock

export fn main() {
    io.print_int(clock.year_of(0))
    io.print_int(clock.year_of(1000000000))
    io.print_int(clock.year_of(1700000000))
}
```

<!-- run go docs/book/code/hosts/year.oro -->
```
1970
2001
2023
```

The billionth second was in 2001. Now watch the two declarations being treated differently,
exactly as their headers ask:

<!-- file docs/book/code/hosts/now.oro -->
```oro
use clock

export fn stamp() (Int) { clock.seconds() }

export fn elapsed() (Int) {
    start = clock.seconds()
    finish = clock.seconds()
    finish - start
}

export fn unused() (Int) {
    clock.seconds()
    clock.year_of(0)
    7
}
```

<!-- gen go docs/book/code/hosts/now.oro -->
```go
import "time"

func HostsElapsed() int {
    v0 := int(time.Now().Unix())
    v1 := int(time.Now().Unix())
    v2 := (v1 - v0)
    return v2
}

func HostsStamp() int {
    v0 := int(time.Now().Unix())
    return v0
}

func HostsUnused() int {
    time.Now().Unix()
    return 7
}
```

- `elapsed` reads the clock twice, in order, and subtracts. The two calls are the same
  text, and a compiler that thought them pure would compute one and reuse it, and `elapsed`
  would always be 0. They were kept apart because `seconds` is not `pure`.
- `unused` calls both and uses neither. `clock.seconds()` is still there in the Go: an
  effect may not be dropped. `clock.year_of(0)` is gone: a pure computation nobody reads is
  nothing.

And `v1 - v0` was proven to fit the word, from the claimed `(0..2^62)`. The header you wrote
is where that fact came from.

### A short name means one path

A fragment has `use` lines of its own between its braces, as any module has, and they may give
short names with `as` ([chapter 4](modules.md)). Go makes it easy to want the same short name twice: its
`strings` package has a `Reader`, and its `bytes` package has another.

<!-- file docs/book/code/hosts/alias/twice/go.oro -->
```oro
provides go twice {
    use go/strings as r
    use go/bytes as r

    // how many bytes a reader has left to give
    pub fn left(x ∈ r.Reader) (0..2^62) { host expr "${x}.Len()" }
}
```

<!-- file docs/book/code/hosts/alias/no-twice.oro -->
```oro
use io
use twice
use go/strings

export fn main() { io.print_int(twice.left(strings.NewReader("tea"))) }
```

Which `Reader` does `left` take? Whichever `use` the compiler read last, if it were allowed
to choose, and then moving a line would change what a declaration means:

<!-- gen go docs/book/code/hosts/alias/no-twice.oro -->
```
oro: docs/book/code/hosts/alias/no-twice.oro: module twice, which the program uses, binds r to both go/strings and go/bytes: in the target's file of it, give one of them a different alias, `use … as …`
```

Only a program that uses `twice` is told; another in the same folder has nothing to do with it.
And the two lines may be further apart than here. In a host's files a module may be written
inside another, as `Buffer`'s functions are inside `go/bytes`, and it reads the `use` lines of
the one around it as well as its own. (A program's own `module` blocks do not: [chapter 4](modules.md).) So
the two lines need not stand side by side to collide. One short name, one path:

<!-- file docs/book/code/hosts/named/once/go.oro -->
```oro
provides go once {
    use go/strings as r
    use go/bytes as b

    // how many bytes a reader has left to give
    pub fn left(x ∈ r.Reader) (0..2^62) { host expr "${x}.Len()" }
}
```

<!-- file docs/book/code/hosts/named/left.oro -->
```oro
use io
use once
use go/strings

export fn main() { io.print_int(once.left(strings.NewReader("tea"))) }
```

<!-- run go docs/book/code/hosts/named/left.oro -->
```
3
```

---

## 24.4 One name, several hosts

The program above says `clock.year_of`. It does not say Go. Give JavaScript a file of its
own:

<!-- file docs/book/code/hosts/clock/js.oro -->
```oro
provides js clock {
    pub fn seconds() (0..2^52) { host expr "Math.floor(Date.now() / 1000)" }
    pub fn year_of(s ∈ 0..2^52) (1970..9999) pure { host expr "new Date(${s} * 1000).getUTCFullYear()" }
}
```

The same two names, the same meaning, entirely different host text. JavaScript's clock
counts in thousandths of a second and its dates are built from those, so the declarations
divide and multiply by 1000 to present the same interface. (The range is `0..2^52` here,
because that is what a JavaScript number holds exactly.)

<!-- run browser docs/book/code/hosts/year.oro -->
```
1970
2001
2023
```

`year.oro` did not change. It ran on a second host because the name it uses is now provided
there. This is how `io` works, and `os`, and every library in this book that ran "on three
targets": a folder with one file per target, each providing the same names in that host's
own terms.

What about a host with no file?

<!-- portable docs/book/code/hosts/year.oro -->
```
  go       accepted
  browser  accepted
  java     refused   docs/book/code/hosts/year.oro: in main, line 7: clock.year_of is not bound — it is not a parameter, not a definition, and not a primitive on this target
  windows  refused   docs/book/code/hosts/year.oro: in main, line 7: clock.year_of is not bound — it is not a parameter, not a definition, and not a primitive on this target
portable to go, browser — not java, windows
```

[Chapter 7](integers.md) introduced this tool for word sizes. Here is its other half. A program reaches
some set of names, and each target provides some set of names. **The program is portable to
exactly the targets that provide all it reaches** (and whose word holds its arithmetic).
There is no list of "portable features" to memorize, and no promise that everything runs
everywhere. There is a computation, and it tells you the answer for the program in front of
you.

To make `year.oro` run on Windows, write `clock/windows.oro`. Nothing else would need to
change.

### A library need not be host text

Windows has no `fmt.Println`. What is `io.print_line` there?

<!-- part lib/io/windows.oro -->
```oro
    pub fn print_line(s ∈ String) () { ignore(print.print_str(s)) }
```

An ordinary function, written in this language, which calls another module written in this
language, which in the end calls `WriteFile`, a function Windows itself exports. On a host
that offers a high-level operation the declaration is one line of host text. On a host that
offers only a low-level one, the same name is a small program over it. The rule is to use
the highest thing the host really has, and build only the rest: a Go programmer would be
right to object to a hand-written print routine in a language that has `fmt`.

---

## 24.5 A declaration is believed

Here is the uncomfortable part. Nothing checks a declaration against the host. The compiler
cannot read Go's source, or JavaScript's engine, or Windows. It takes your header as true.

So lie to it.

<!-- file docs/book/code/hosts/liar/go.oro -->
```oro
provides go liar {
    pub fn say(s ∈ String) (String) pure { host stmt "fmt.Println(${s})" import "fmt" }
    pub fn small() (0..9) pure { host expr "1000" }
}
```

Two false claims. `say` prints and is declared `pure`. `small` is declared to be at most 9
and is in fact 1000.

<!-- file docs/book/code/hosts/lies-run.oro -->
```oro
use io
use liar

export fn main() {
    liar.say("this line is never printed")
    io.print_int(liar.small() * 10^18)
}
```

<!-- run go docs/book/code/hosts/lies-run.oro -->
```
3875820019684212736
```

Both lies were acted on, faithfully.

The first line of `main` printed nothing. `say` was declared pure, its result was not used,
and a pure computation nobody reads is dropped. The compiler did what [chapter 6](effects.md) says it may.

The second line printed nonsense. `small() * 10^18` was "proven" to fit the word, since 9 ×
10¹⁸ does. The true value, 1000 × 10¹⁸, does not, and Go's multiplication wrapped round:
the number printed is what is left of 10²¹ after the high bits fell off. That is the silent
wrong answer [chapter 7](integers.md) said could not happen in this language. It can happen in exactly one
way, and this is it:

<!-- file docs/book/code/hosts/lies.oro -->
```oro
use liar

export fn quiet() (Int) {
    liar.say("this line is never printed")
    7
}

export fn overflow() (Int) {
    liar.small() * 10^18
}
```

<!-- gen go docs/book/code/hosts/lies.oro -->
```go
note: overflow: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func HostsOverflow() int {
    v0 := int(1000)
    v2 := (v0 * 1000000000000000000)
    return v2
}

func HostsQuiet() int {
    return 7
}
```

"1 of 1 integer operations bounded." The proof is valid. Its premise was false.

Every proof in this book has the same shape: *if the declarations are true, then …*. The
declarations are the **trusted base**: the part that is assumed and not proven. Every
system that proves anything has one. A C compiler trusts the processor's manual. A Java
program trusts the JVM. What matters is that the trusted part be small, be written down in
one place, and be readable by a person. Here it is a set of headers, in the language's own
notation, in files you can open.

This is why the project's host declarations are written by hand, by someone who read the
host's source or documentation, with the evidence in a comment beside each ([§24.2](#the-anatomy-of-a-declaration)'s million
inputs). A tool then compares each one with the host's actual signature and reports any
that disagree. A declaration that claims less than the truth is safe and merely weak:
`(Int)` where `(0..9)` would do loses you a proof and nothing else. A declaration that
claims more than the truth is how a wrong answer gets in. When in doubt, claim less.

And a declaration that says *nothing* should claim the least. Say nothing of a table the function is
given:

<!-- file docs/book/code/hosts/silent/go.oro -->
```oro
provides go silent {
    use go
    pub fn fill(b ∈ Array(0..255), s ∈ go.bytestring) (0..2^63-1) { host expr "copy(${b}, ${s})" }
}
```

Go's `copy(b, s)` writes into `b`. The declaration forgot to say so; `inout` is the word ([chapter 15](state.md)).
It did not say the opposite either, and the opposite is what a program needs to hand over a table it
goes on using:

<!-- file docs/book/code/hosts/no-silent.oro -->
```oro
use silent

export fn first() (0..255) {
    t = utf8_encode("....")
    n = silent.fill(t, "abcd")
    t[0]
}
```

<!-- gen go docs/book/code/hosts/no-silent.oro -->
```
oro: first, line 5: argument 1 of silent.fill is a table the call may write: it is not pure, and its declaration does not say it is left as it was (ADR 0191). A table is immutable, and every other name of it would see the write: declare it `ensure x' == x` where the host says so, or lend it, `inout`; or give it a buffer, or a copy
```

`b'` is `b` after the call, so
`ensure b' == b` says the call leaves it as it was. Go's `io.Writer`
promises that in words ("Write must not modify the slice data, even temporarily"), and its
declaration says it once, for every type the targets declare to be a writer. A function declared
`pure` says it already. What a silent declaration still takes is a buffer, or a table made right there
for the call, which no other name has.

The same silence about what a call *answers* claims the least too. Go's `Buffer.Bytes` does not give you
bytes of your own. It gives a **window** into the buffer, and the next write to the buffer writes under
it. Read after that, it is something else's bytes:

<!-- file docs/book/code/hosts/no-window.oro -->
```oro
use go
use go/bytes
use go/bytes/Buffer
use go/fmt

export fn main() {
    b = bytes.NewBufferString("first")
    v = Buffer.Bytes(b)
    ignore(Buffer.Reset(b))
    ignore(Buffer.WriteString(b, "SECOND"))
    fmt.Println(go.string_of_bytes(v))
}
```

<!-- gen go docs/book/code/hosts/no-window.oro -->
```
oro: main: `go/bytes/Buffer`.Bytes is a window into the host's memory, and it is read after `go/bytes/Buffer`.Reset, which may write that memory. Copy it before that call, or read it before (ADR 0191)
```

(Without that refusal the program prints `SECON`: five bytes, and not its own.) `go.string_of_bytes(v)`
written before the `Reset` is the copy, and the program prints `first`. Read in time, no copy is made at
all, which is what the function is for:

<!-- file docs/book/code/hosts/window.oro -->
```oro
use go/bufio
use go/bufio/Scanner
use go/bytes
use go/fmt
use go/strings

export fn main() {
    s = bufio.NewScanner(strings.NewReader("one two\nthree\nfour o\n"))
    n = loop n = 0 {
        n < 1000 && Scanner.Scan(s) -> again(n + (bytes.Count(Scanner.Bytes(s), utf8_encode("o")) % 100))
        else -> n
    }
    fmt.Println(n)
}
```

<!-- run go docs/book/code/hosts/window.oro -->
```
4
```

Each line is counted where it lies, in the scanner's own buffer, and the next `Scan` is free to write
over it. A declaration whose call gives you memory of your own says `ensure r ↦ _`, read *r's memory is
yours*, as `io.ReadAll`'s does. And `bufio.NewScanner` says it of the scanner, so the compiler knows that
only calls on *this* scanner can end its window: a line may be written to a file, or compared with another
scanner's, before the next `Scan` of its own.

**A claim on a host's string is a claim on its bytes.** Go's `base64.NewEncoding` takes the 64
characters to write with, and panics if one is there twice. A Go string is a table of bytes by
another name: `bytes_of_string` and `string_of_bytes` go between the two and lose nothing, and their
declarations say so. So the domain is written as any table's is, each byte different from every
earlier one:

<!-- part targets/go/encoding/base64.oro -->
```oro
                (∀ i ∈ 0..63 : ∀ j ∈ 0..i-1 : bytes_of_string(encoder)[j] != bytes_of_string(encoder)[i]) {
```

<!-- file docs/book/code/hosts/no-alphabet.oro -->
```oro
use io
use go/encoding/base64
use go/encoding/base64/Encoding

export fn main() {
    e = base64.NewEncoding("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyzA123456789+/")
    io.print_line(Encoding.EncodeToString(e, alloc(array { 1, 2, 3 })))
}
```

<!-- build go docs/book/code/hosts/no-alphabet.oro -->
```
oro: main, line 6: `go/encoding/base64`.NewEncoding's `where` is false at a call: `go/encoding/base64`.NewEncoding requires bytes_of_string(encoder)(0) != bytes_of_string(encoder)(52), which is false, with encoder = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyzA123456789+/"
```

Positions 0 and 52 are both `A`. The compiler has the literal, so it does what a person would: it
tries every pair, and says which one fails. A string it knows nothing of is refused too, for want of a
proof. With 64 different characters:

<!-- file docs/book/code/hosts/alphabet.oro -->
```oro
use io
use go/encoding/base64
use go/encoding/base64/Encoding

export fn main() {
    e = base64.NewEncoding("./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789")
    io.print_line(Encoding.EncodeToString(e, alloc(array { 1, 2, 3 })))
}
```

<!-- run go docs/book/code/hosts/alphabet.oro -->
```
.OGB
```

---

### What a believed interface has cost

On 23 September 1999 the Mars Climate Orbiter arrived at Mars after nine months of flight, fired
its engine to enter orbit, passed behind the planet and was never heard from again. It had come
in at 57 kilometres above the surface where 150 or so was intended, and at that height the
atmosphere tore it apart. Throughout the flight a program on the ground, written by the
spacecraft's builder, had reported how much each small thruster firing had pushed the craft. The
written interface between that program and the navigators' said the figures were in newton
seconds. The program wrote them in pound-force seconds, 4.45 times smaller. Both teams' software
worked. The file format matched. The declaration between them was false, and nothing compared it
with what was on the other side until the spacecraft did.

That is this section's `small`, at a cost of 125 million dollars. It is why the declarations in
this project are compared with the host by a tool, and why the tool's limits are stated.

### `pure`, of a thing that changes

`strings.Index` is given two texts and answers a number, and a text never changes, so its answer
never does. Some pure functions look at something that *can* change. JavaScript's `Set` is a
collection you add to, and asking whether it has a member is declared `pure`, rightly: asking
changes nothing.

<!-- part targets/js/methods.oro -->
```oro
module js/Set {
    pub fn new() (Any) { host expr "new Set()" }
    pub fn add(self ∈ Any, value ∈ Any) (Any) { host stmt "${self}.add(${value})" }
    pub fn has(self ∈ Any, value ∈ Any) (Bool) pure { host expr "${self}.has(${value})" }
```

So what does `pure` promise there? Ask twice, with an `add` between:

<!-- file docs/book/code/hosts/seen.oro -->
```oro
use io
use js/Set as S

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    s = S.new()
    before = S.has(s, 7)
    ignore(S.add(s, 7))
    after = S.has(s, 7)
    io.print_int(bit(before))
    io.print_int(bit(after))
}
```

<!-- run browser docs/book/code/hosts/seen.oro -->
```
0
1
```

Two calls with the same name and the same arguments, and two answers. **A pure call of an object
is a reading of the object as it is at that moment.** The compiler may drop it if nobody reads it,
and may reuse it, but only up to the next call that is not pure, because that call may have
changed what the object holds. `before` is asked before the `add` in the JavaScript, as it was
written, and stays what it was.

The logic keeps the same line. A claim that the two readings agree is refused, because it is
false:

<!-- file docs/book/code/hosts/no-seen.oro -->
```oro
use js/Set as S

export fn main() (Bool) {
    s = S.new()
    before = S.has(s, 7)
    ignore(S.add(s, 7))
    after = S.has(s, 7)
    assert before == after
    after
}
```

<!-- gen browser docs/book/code/hosts/no-seen.oro -->
```
oro: main, line 8: an `assert` does not follow at its point: before == after
```

So a fact learned by asking an object is good until the object is next touched, and no longer.
`if S.has(s, 7) { … }` knows the set has a 7 on its first line, and has stopped knowing it after
the first call in the block that is not pure, whichever object that call was about. (That last
part is the cautious reading, for an object like this one whose declaration does not say where
it came from. Where a declaration says an object is new, only calls that can reach that object
end what is known of it, and [chapter 26](memory.md) shows how that is written.)

When the answer is a table and not a yes or no, the same rule has teeth: the table may be the
object's own memory, and it must be read before the object is changed, or copied. That is a
*window*, as above, and [§26.5](memory.md#memory-a-host-gives-you) takes it up for pure calls.

## 24.6 A function the host calls

Some host functions take a function. Go's `strings.Map` takes one from scalars to scalars and
applies it to every scalar of a string:

<!-- file docs/book/code/hosts/rot13.oro -->
```oro
use io
use go/strings

fn rot(r ∈ -2^31..2^31-1) (-2^31..2^31-1) {
    case {
        97 <= r && r <= 122 -> 97 + (r - 97 + 13) % 26
        65 <= r && r <= 90 -> 65 + (r - 65 + 13) % 26
        else -> r
    }
}

export fn main() {
    s = "Hello, World"
    t = strings.Map(fn(r) { rot(r) }, s)
    io.print_line(t)
    io.print_line(strings.Map(fn(r) { rot(r) }, t))
}
```

<!-- run go docs/book/code/hosts/rot13.oro -->
```
Uryyb, Jbeyq
Hello, World
```

ROT13 twice is the identity: a rotation by 13 in a cycle of 26, done twice, is a rotation by 26.
And `Map` keeps that, because it maps each scalar and nothing else, so mapping by f and then
by g is mapping by g ∘ f.

The λ is written at the call, as [chapter 2](fn.md) wrote one. Its parameter takes the set Go's
declaration gives it:

```oro
pub set runeMap = fn(r ∈ int32) (m ∈ int32)
pub fn Map(mapping ∈ runeMap, s ∈ bytestring) (String) pure ensure mapping' ↦ _ {
    host expr "strings.Map(${mapping}, ${s})" import "strings"
}
```

`runeMap` is a *claim*, the set of functions of that shape ([chapter 19](proofs.md)). The host promises
`r ∈ int32`, so the λ's body is decided under that. The λ owes its result in `int32`, because
Go receives it as one; `fn(r) { r + 1 }` is refused, since `r + 1` can reach 2³¹. And the λ
is applied only during the call. `ensure mapping' ↦ _` is the declaration saying so: `mapping'`
is the function after the call, and nothing of Go's holds it then ([§24.5](#a-declaration-is-believed) read the same arrow of
memory). So the λ may read the values around it, here none, in place.

Look at the two names' first letters. `Map` is Go's: look it up in the documentation of `strings`
and it is there. `runeMap` is not. Go writes that type out, `func(rune) rune`, and gives it no
name, and a declaration needs one. **In a module of Go's, a name with a capital is Go's own, and a
name that begins small was made here.** Go itself reads the letter the same way, since a small
name is one its package does not export: no small name can be mistaken for something to look up.
The names made here are of a few kinds, all operations Go has and does not name: a conversion
(`slog.levelOf(3)` for Go's `slog.Level(3)`), a field's store (`Client.setTimeout(c, d)` for
`c.Timeout = d`), a zero value (`sync.newMutex()` for `sync.Mutex{}`), and the type of a function.

What Go does *not* promise is the order or the number of its calls. Its documentation says what
`Map` returns, not how it gets there. So a λ that does something, rather than computes
something, is refused:

<!-- file docs/book/code/hosts/no-print.oro -->
```oro
use io
use go/strings

export fn comma(s ∈ go.bytestring) (Int) {
    strings.IndexFunc(s, fn(r) { io.print_int(r); r == 44 })
}
```

<!-- gen go docs/book/code/hosts/no-print.oro -->
```
oro: comma: the λ calls `go/fmt`.Println, an effect, and its host does not promise the order or the number of its calls (`go/strings`.runePred is not `ordered`): the effect's history would be the host's, which may differ between releases (Theorem D, ADR 0143). Make the λ pure, or pass it to a host whose declaration is `ordered`
```

The message names `Println` and not `io.print_int`, because that is where the effect is: the library's
definition has been unfolded down to the host's call. And a count is refused too, since writing a
cell is an effect:

<!-- file docs/book/code/hosts/no-count.oro -->
```oro
use io
use go/strings

export fn letters(s ∈ go.bytestring) (Int) {
    var n := 0
    t = strings.Map(fn(r) { if n < 1000000 { n := n + 1 }; r }, s)
    n
}
```

<!-- gen go docs/book/code/hosts/no-count.oro -->
```
oro: letters, line 6: the function given to `go/strings`.`Map` writes a place, and the host does not promise the order of its calls (ADR 0143)
```

This is not caution for its own sake. Go's `strings.FieldsFunc` once called its function twice
for every scalar, and now calls it once, and its documentation never promised either. A count
written in it would give one answer on one Go release and another on the next. A pure λ cannot
tell: whatever order and however many calls, `Map` sees the same answers.

Engineers at Google have a name for what happens otherwise, Hyrum's law: *with enough users of an
interface, it does not matter what you promise; every behaviour that can be observed will be
depended on by somebody.* Go's own authors met it early. The order in which a Go program walks a
map was never specified, but in early versions it was the same from run to run, and programs
came to rely on it. Changing the hash would break them. So since Go 1.0 the runtime starts each
walk at a random place, on purpose, so that nobody can depend on an order that was never
promised. Here the dependence is refused instead, at the one place it can enter: an effect
inside a function the host calls.

Reading is not doing. A λ may read a buffer of the program's ([chapter 15](state.md)) under any host, a table
built by stores before the call:

<!-- file docs/book/code/hosts/delim.oro -->
```oro
use io
use go
use go/strings

fn first_delim(s ∈ go.bytestring) (Int) {
    var class := array { 0 : _ ∈ 0..255 }
    class[44] := 1
    class[59] := 1
    class[58] := 1
    strings.IndexFunc(s, fn(r) { 0 <= r && r < 256 && class[r] == 1 })
}

export fn main() {
    io.print_int(first_delim("abc;de,f"))
    io.print_int(first_delim("no delimiter"))
}
```

<!-- run go docs/book/code/hosts/delim.oro -->
```
3
-1
```

While `IndexFunc` runs nothing writes `class`: the λ writes nothing, and Go holds nothing of
the program's. So every call reads the table as it was at the call, in whatever order Go
chooses, and the λ is as pure as `rot` is. The emitted Go closure reads the table itself; nothing
is copied. A λ that wrote `class` here would be refused, as the count above is.

A host that does promise its order says so in its declaration. `slices.EqualFunc`'s
documentation says "the elements are compared in increasing index order, and the comparison
stops at the first index for which eq returns false", and its declaration's function is:

```oro
eq ∈ fn(x ∈ elems(a), y ∈ elems(b)) (r ∈ Bool) ordered calls 0..len(a)
```

The parameter's set is an arrow, a function's header without its body, as `runeMap` is above,
written where the parameter is, and `ordered` is the promise. Under `ordered` the cell is threaded through the calls in that order, as a loop threads a
cell through its iterations ([chapter 15](state.md)):

<!-- file docs/book/code/hosts/compared.oro -->
```oro
use io
use go/slices

export fn main() {
    var k := 0
    same = slices.EqualFunc(array { 3, 1, 4, 1, 5 }, array { 3, 1, 4, 2, 5 }, fn(x, y) {
        k := k + 1
        x == y
    })
    io.print_line(if same { "equal" } else { "different" })
    io.print_int(k)
}
```

<!-- run go docs/book/code/hosts/compared.oro -->
```
different
4
```

Four comparisons: the three equal pairs, then (1, 2), where it stopped. And `k + 1` needs no
guard, because the arrow says two more things. `x ∈ elems(a)` says each call's `x` is an
element of `a`: `elems(a)` is the set of `a`'s values, and the arrow may name `a` because it
comes after it, as a header's set may name the parameters before it (`i ∈ 0..len(a)-1`).
And `calls 0..len(a)` says there are at most as many calls as `a` has elements, here five.
The j-th call reads `k` after j − 1 of them, so `k` is at most 4 when read, and `k + 1` at most
5. Each is the documentation's "on each pair of elements" and "in increasing index order",
kept beside the declaration as `ordered`'s sentence is. A host whose count is `0..` promises
no bound, and its count needs the guard a loop of unknown length needs.

A buffer is threaded the same way. JavaScript's `forEach` calls its function on each element
"in ascending order", and it is declared so:

```oro
fn forEach(a ∈ Array(Int), f ∈ fn(x ∈ elems(a)) () ordered calls 0..len(a)) (Any) ensure f' ↦ _ && a' == a
```

So the function may count into a table of the program's, and its `x` is an element of `t`.
What is known of `t`'s elements is then known of `x`, and here nothing is:

<!-- file docs/book/code/hosts/no-histogram-any.oro -->
```oro
use js/Array

export fn ones(t ∈ Array(Int)) (Int) {
    var h := array { 0 : _ ∈ 0..15 }
    Array.forEach(t, fn(x) { h[x] := h[x] + 1 })
    h[1]
}
```

<!-- gen browser docs/book/code/hosts/no-histogram-any.oro -->
```
oro: ones, line 5: h[x] is an indexing, and 0 <= x does not follow
  false at: x = -1
```

`t`'s elements are any integers, so `x` may be −1 or 16. Say in the header which they are:

<!-- file docs/book/code/hosts/histogram-js.oro -->
```oro
use io
use js/Array

fn histogram(t ∈ Array(0..15)) {
    var h := array { 0 : _ ∈ 0..15 }
    Array.forEach(t, fn(x) { h[x] := h[x] + 1 })
    h
}

export fn main() {
    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })
    io.print_int(h[1])
    io.print_int(h[5])
    io.print_int(h[7])
}
```

<!-- run browser docs/book/code/hosts/histogram-js.oro -->
```
2
3
0
```

No guard: `x` is in 0..15 because `t`'s elements are, and each count is at most the number of
calls, at most `len(t)` by `calls 0..len(a)`, so `h[x] + 1` stays inside the word whatever the
table's length. The compiler reads the call as a loop
over the host's calls, with the table as its variable: each call takes the table as the last one
left it and hands it on. So what is known after `forEach` is what every call keeps, here each
count in 0 to 11, the literal's length, and that is how the table is stored, a `Uint8Array`. The
emitted function closes over the table and writes it in place, as a person would write it;
nothing is copied.

The same λ is written for any host that takes one. JavaScript's `every` and the JVM's `allMatch`
are both ∀ over a table, each declared with its own claim, and each prints the λ as its host's own
function value, an arrow function and a lambda:

<!-- file docs/book/code/hosts/every-js.oro -->
```oro
use io
use js/Array

export fn main() {
    a = array { 3, 1, 4, 1, 5 }
    c = len(a)
    io.print_line(if Array.every(a, fn(x) { x <= c }) { "every element is at most the length" } else { "not every" })
}
```

<!-- run browser docs/book/code/hosts/every-js.oro -->
```
every element is at most the length
```

<!-- file docs/book/code/hosts/every-java.oro -->
```oro
use io
use java/Arrays

export fn main() {
    a = array { 3, 1, 4, 1, 5 }
    c = len(a)
    io.print_line(if Arrays.allMatch(a, fn(x) { x <= c }) { "every element is at most the length" } else { "not every" })
}
```

<!-- run java docs/book/code/hosts/every-java.oro -->
```
every element is at most the length
```

JavaScript's `every` is declared `ordered`: ECMAScript says it calls the function "once for each
element present in the array, in ascending order". The JVM's `allMatch` is not, since the
streams' documentation promises no order for it. So a function given to `every` may write a
variable of the program's, and one given to `allMatch` may not.

A third kind of host promises its calls one after another and no order for them: it hands over a
list one element at a time, and the list is its answer. A directory's listing is such an answer,
and so are the windows of [§27.8](c.md#a-function-windows-calls-during-one-call). Its declaration is `ordered` too, since the calls are a sequence,
and a count or a collection of what it visits is as good as a loop's over that list. What is not
`ordered` is a host whose calls are only how it computes something else, as `allMatch`'s are.

Go's `filepath.WalkDir` is of that kind, and it passes something new. It visits every file and
directory below one, and its function takes three things: the path, the entry, and an error, where
either of the last two may be missing. Go says "missing" with `nil`. Here that is [chapter 11](data.md)'s
`Option`, and so is the function's answer, where `nil` means *go on*:

<!-- part targets/go/io/fs.oro -->
```oro
    pub set WalkDirFunc = fn(path ∈ bytestring, d ∈ Option(DirEntry), err ∈ Option(error)) (r ∈ Option(error)) ordered
```

<!-- file docs/book/code/hosts/walk.oro -->
```oro
use io
use go/os
use go/path/filepath
use go/io/fs/DirEntry
use result

fn walk(dir) {
    var dirs := 0
    var files := 0
    r = filepath.WalkDir(dir, fn(path, d, err) {
        case d {
            'some(e) -> {
                if DirEntry.IsDir(e) { if dirs < 1000 { dirs := dirs + 1 } } else { if files < 1000 { files := files + 1 } }
                'none
            }
            'none -> err
        }
    })
    io.print_int(dirs)
    io.print_int(files)
    case r { result.'ok(u) -> io.print_line("walked"); result.'err(e) -> { ignore(e); io.print_line("stopped") } }
}

export fn main() {
    case os.MkdirTemp("", "walk") {
        result.'ok(dir) -> {
            ignore(os.MkdirAll(filepath.Join(dir, "a", "b"), 448))
            ignore(os.WriteFile(filepath.Join(dir, "a", "x"), utf8_encode("one"), 384))
            ignore(os.WriteFile(filepath.Join(dir, "a", "b", "y"), utf8_encode("two"), 384))
            walk(dir)
            walk(filepath.Join(dir, "nowhere"))
            ignore(os.RemoveAll(dir))
        }
        result.'err(e) -> { ignore(e); io.print_line("no directory") }
    }
}
```

<!-- run go docs/book/code/hosts/walk.oro -->
```
3
2
walked
0
0
stopped
```

The first walk meets the directory itself, `a` and `a/b`, and two files. The second starts where
nothing is: Go calls the function once, with no entry and an error, and the function hands the error
back, which stops the walk. Between Go and the `fn` the compiler puts two small conversions. Going
in, a `nil` becomes `'none` and anything else `'some` of it. Coming out, `'some(e)` is `e` and `'none`
is the *zero* of Go's type, `error(nil)`. They are exact because the test that reads a missing value
(`== nil`) holds of the zero that writes one, and a type of which that is not so is refused.

`ordered` is a claim like `pure` ([§24.5](#a-declaration-is-believed)): believed, not proven. The project keeps, beside each
one, the sentence of the host's documentation that promises it, and a tool checks that the
sentence is there: against `go doc` for Go, against the JDK's own source files for the JVM, and
for JavaScript and Windows the sentence and the page it came from are kept, read once by a person.

### A function the host keeps

Every function so far was called during the call it was given to. A page in a browser is the other
kind. A button is told once what to do when it is clicked, `addEventListener` returns, the program's
`main` ends, and the function is called at every click after that, for as long as the page is open.
The declaration says so by what it leaves out:

<!-- part targets/browser/dom.oro -->
```oro
    pub fn addEventListener(self ∈ browser.EventTarget, type ∈ js.DOMString, callback ∈ browser.EventListener, options ∈ browser.AddEventListenerOptions optional) () { host stmt "${self}.addEventListener(${type}, ${callback}, ${options})" }
```

`js.DOMString` is JavaScript's own set of texts, of which every `String` is one ([chapter 10](text.md)), and an `optional` argument may be left out by a call. There is no `ensure callback' ↦ _` here, as `strings.Map` had. A declaration that does not say the
function comes back leaves the host free to keep it, and the compiler assumes it does. That is the safe
way round: a declaration that forgets the sentence costs a program a refusal, and never a function
called after its state is gone. A counter, two buttons over one number:

<!-- file docs/book/code/hosts/counter.oro -->
```oro
// docs/book/targets.md, "A function the host calls": a function the browser keeps.
use browser
use browser/document
use browser/Node
use browser/EventTarget

fn up(n ∈ 0..1000 inout) () {
    k = n
    if k < 1000 { n := k + 1 } else { () }
}

fn down(n ∈ 0..1000 inout) () {
    k = n
    if k > 0 { n := k - 1 } else { () }
}

fn show(n ∈ 0..1000) () {
    case document.getElementById("count") {
        'none -> ()
        'some(e) -> Node.set_textContent(e, decimal(n))
    }
}

fn on(id ∈ String, f ∈ fn(e ∈ browser.Event) ()) () {
    case document.getElementById(id) {
        'none -> ()
        'some(e) -> EventTarget.addEventListener(e, "click", f)
    }
}

export fn main() {
    var n := 0
    on("up", fn(e) { up(n); show(n) })
    on("down", fn(e) { down(n); show(n) })
    show(n)
}
```

Two functions are kept, and both name `n`. Where does `n` live? Not in `main`, which has ended when
the first click comes. The compiler's answer is in what it emits:

<!-- gen browser docs/book/code/hosts/counter.oro -->
```js
let hostsMain_slot1_0 = 0;
…
        const v8 = (v9) => {
            const v10 = (hostsMain_slot1_0);
            if ((v10 < 1000)) {
                hostsMain_slot1_0 = (v10 + 1);
```

One variable of the module, which lasts as long as the page, and both functions read and write it.
A cell in a definition that is called twice is two cells, and gets two variables. The compiler
runs each call of `button` below, so it knows there are exactly two:

<!-- file docs/book/code/hosts/pages.oro -->
```oro
// docs/book/targets.md, "A function the host calls": a definition called twice, each call with a cell of its own.
use browser
use browser/document
use browser/EventTarget

fn up(n ∈ 0..1000 inout) () {
    k = n
    if k < 1000 { n := k + 1 } else { () }
}

fn button(id ∈ String) () {
    var n := 0
    case document.getElementById(id) {
        'none -> ()
        'some(e) -> EventTarget.addEventListener(e, "click", fn(v) { up(n) })
    }
}

export fn main() {
    button("left")
    button("right")
}
```

<!-- gen browser docs/book/code/hosts/pages.oro -->
```js
let hostsMain_slot1_0 = 0;
let hostsMain_slot2_0 = 0;
```

One counter for the left button and one for the right. What cannot be done is a cell whose
number of copies only the run would know, one made on each trip of a loop, since no fixed set of
variables could hold them.

Three more things the counter shows.

- **The number's set is a claim, and it is proven.** `up` is lent `n ∈ 0..1000 inout` and must leave it
  in that set whatever it was. That is why the test is there: take `if k < 1000` out, and the program is
  refused. It is an invariant, true before every click because it was true after the last.
- **`k = n` reads once.** Between two reads of a cell the host shares, something may have run, so two
  reads are two values, and what was tested of one says nothing of the other.
- **What else a kept function names is a value**, the one it had when the function was given away. A
  function made in a loop with the loop's `i` in it keeps that `i`.

Nothing here is concurrency. A browser runs one function to its end before it starts the next, and the
declaration says that too: the set of a listener is `fn(event ∈ Event) () ordered`. So a page
is a machine with one state and a step for each event, and what it shows depends on the order of the
clicks and on nothing else.

`EventTarget`, `Node` and `document` are the browser's own names, as the standards write them, and each
declaration is checked against the standard's interface file, against TypeScript's account of the same
interface, and by asking a browser.

A function the host keeps may do one thing more, and it needs [chapter 28](processes.md)'s processes: `send` a
message to one. That is how a click, or a timer of Go's, reaches a program made of processes, and
[§28.8](processes.md#time) has it.

### An object the host calls

Some of a host's functions ask for more than one function. Go's `sort.Sort` sorts anything at all,
and to do it asks three questions of what it is given: how many places have you, is the one at
`i` before the one at `j`, and swap those two. Go calls three such questions an *interface*, and a
Go programmer answers with a type that has three methods, `Len`, `Less` and `Swap`.

Here the three are three functions, and a function is something a program can already give a
host. So **a record of functions, given where the host takes an interface, is an object of it**:
one function for each method, by the method's name. All of them, since Go will call any:

<!-- file docs/book/code/hosts/no-swap.oro -->
```oro
use io
use go/sort

export fn main() {
    var age := array { 31, 42, 17, 26 }
    sort.Sort(record {
        Len  : fn() { len(age) },
        Less : fn(i, j) { age[i] < age[j] }
    })
    io.print_int(age[0])
}
```

<!-- gen go docs/book/code/hosts/no-swap.oro -->
```
oro: main, line 6: `go/sort`.Sort is given a record with no Swap, and `go/sort`.Interface has one: a program's own is a record of all its methods, Len, Less, Swap
```

With the third:

<!-- file docs/book/code/hosts/sorted.oro -->
```oro
use io
use go/sort

export fn main() {
    var age := array { 31, 42, 17, 26 }
    sort.Sort(record {
        Len  : fn() { len(age) },
        Less : fn(i, j) { age[i] < age[j] },
        Swap : fn(i, j) { t = age[i]; age[i] := age[j]; age[j] := t }
    })
    loop i = 0 { i < len(age) -> { io.print_int(age[i]); again(i + 1) }; else -> () }
}
```

<!-- run go docs/book/code/hosts/sorted.oro -->
```
17
26
31
42
```

Three λs over one table. `Less` reads `age`, `Swap` writes it, and `Sort` calls them in whatever
order it likes, any of them next. So the three are decided together: each reads the table as the
stores of all three may have left it.

What Go receives is what a Go programmer would have written by hand:

<!-- gen go docs/book/code/hosts/sorted.oro -->
```go
	sort.Sort(&v14o)
…
type oroHostsMainSortInterface struct {
	v1 []byte
}
…
func (o *oroHostsMainSortInterface) Less(v18 int, v19 int) bool {
	return (int(o.v1[v18]) < int(o.v1[v19]))
}
```

A type whose one field is the table, and methods whose bodies are the functions' own text. No
function is stored and none is called through another: Go's sort compares two bytes. (Bytes,
because every age in the table is below 256, as [chapter 14](tables.md) found.)

**What each function owes is its method's header, read from the other side.** Here are two of the
three, in Go's file:

<!-- part targets/go/sort.oro -->
```oro
        pub fn Len(self ∈ `go/sort`.Interface) (n ∈ 0..2^63-1) pure ensure n == `go/sort`.places(self) && `go/sort`.places(self') == `go/sort`.places(self) { host expr "${self}.Len()" }
        pub fn Less(self ∈ `go/sort`.Interface, i ∈ Word, j ∈ Word) (Bool) where 0 <= i && i < `go/sort`.places(self) && 0 <= j && j < `go/sort`.places(self) ensure `go/sort`.places(self') == `go/sort`.places(self) { host expr "${self}.Less(${i}, ${j})" }
```

When a program calls a host's function, it owes the parameters' sets and the `where`, and is
given the result's set and the `ensure`. When the host calls the program's function, the two
change sides. `Less` is *given* `0 <= i && i < places(self)`: Go promises never to ask about a
place that is not there. And `places(self)` is whatever the record's own `Len` answers, by `Len`'s
`ensure`. So inside `Less` it is known that `i < len(age)`, and `age[i]` is proven in range with
no test written.

Which means a `Len` that is wrong is found, in the functions that believed it:

<!-- file docs/book/code/hosts/no-len.oro -->
```oro
use io
use go/sort

export fn main() {
    var age := array { 31, 42, 17, 26 }
    sort.Sort(record {
        Len  : fn() { len(age) + 1 },
        Less : fn(i, j) { age[i] < age[j] },
        Swap : fn(i, j) { t = age[i]; age[i] := age[j]; age[j] := t }
    })
    io.print_int(age[0])
}
```

<!-- gen go docs/book/code/hosts/no-len.oro -->
```
oro: main, line 8: age[i] is an indexing, and i < len(age) does not follow
  known: 0 <= i, i <= 4, 0 <= j, j <= 4
  false at: i = 4, j = 0
…
```

Three more lines like it follow, one for each indexing. Written in Go, this program compiles,
and stops when it runs with *index out of range [4] with length 4*. Here the place is found
before anything runs: `Len` said five, so Go may ask about place 4, and the table has no place 4.

Many of Go's interfaces have one method. `io.Reader` is the best known, one function `Read` that
fills a table of bytes and says how many it wrote; a file is one, a network connection is one, a
text in memory is one. Go's own tour sets this as an exercise: make a reader that reads from
another and turns every letter thirteen places. This section began with that rotation as a
function given to `strings.Map`. Here it is an object given to `io.Copy`:

<!-- file docs/book/code/hosts/reader.oro -->
```oro
use go/io
use go/io/Reader
use go/os
use go/strings

fn turned(b ∈ 0..255) (0..255) {
    case {
        97 <= b && b <= 122 -> 97 + (b - 97 + 13) % 26
        65 <= b && b <= 90 -> 65 + (b - 65 + 13) % 26
        else -> b
    }
}

export fn main() {
    source = strings.NewReader("Lbh penpxrq gur pbqr!\n")
    ignore(io.Copy(os.Stdout(), record { Read : fn(p) {
        (n, r) = Reader.Read(source, p)
        loop i = 0 { i < n -> { p[i] := turned(p[i]); again(i + 1) }; else -> () }
        (n, r)
    } }))
}
```

<!-- run go docs/book/code/hosts/reader.oro -->
```
You cracked the code!
```

`Read`'s header lends the function `p ∈ Array(0..255) inout` for the length of one call, so it
is written in place. The function owes `n <= len(p)`: it may not claim more bytes than the table
holds. Here `n` is what the source's own `Read` answered, of which the same header says the same,
so it follows and nothing is tested.

**When the methods are called is said where the object is given**, with the words a function
had. `sort.Sort` and `io.Copy` take their object `ordered` and say `ensure data' ↦ _`: its
methods are called one after another, and Go has let go of it when the call returns. That is why
these functions may write, where `strings.Map`'s could not count. A writer that counts what
passes through it:

<!-- file docs/book/code/hosts/writer.oro -->
```oro
use io
use go/fmt
use result

export fn main() {
    var bytes := 0
    var lines := 0
    w = record { Write : fn(p) {
        loop i = 0 { i < len(p) -> { if p[i] == 10 && lines < 1000 { lines := lines + 1 }; again(i + 1) }; else -> () }
        if bytes + len(p) <= 100000 { bytes := bytes + len(p) }
        (len(p), result.'ok(()))
    } }
    ignore(fmt.Fprintln(w, "one line"))
    ignore(fmt.Fprintf(w, "%d and %d\n", 3, 4))
    io.print_int(bytes)
    io.print_int(lines)
}
```

<!-- run go docs/book/code/hosts/writer.oro -->
```
17
2
```

`Fprintln` and `Fprintf` format into whatever `Writer` they are given, and this one keeps nothing
but two numbers. The record has a name, `w`, and is given twice. The two cells are read after the
calls, as a cell written by any `ordered` function is.

A header may say more than sets, and what it says is owed too. Go's documentation of `Writer`
has this rule: "Write must return a non-nil error if it returns n < len(p)." A writer that takes
nothing and reports no error makes its caller believe everything was written. The declaration
states the rule as a sentence about the two answers together, `ensure n <= len(p) && (r ==
result.'ok(()) ⇒ n == len(p))`, and a function that breaks it is refused:

<!-- file docs/book/code/hosts/no-short-write.oro -->
```oro
use io
use go/fmt
use result

export fn main() {
    var bytes := 0
    w = record { Write : fn(p) {
        if bytes + len(p) <= 100000 { bytes := bytes + len(p) }
        (0, result.'ok(()))
    } }
    ignore(fmt.Fprintln(w, "one line"))
    io.print_int(bytes)
}
```

<!-- gen go docs/book/code/hosts/no-short-write.oro -->
```
oro: main, line 11: the function given as Writer's Write does not establish Write's `ensure`, n <= len(p) && (r == result.'ok(()) ⇒ n == len(p))
```

An `ensure` may name an answer that is a variant, here a result that may be a failure, and say
what follows where it is `'ok`. Go states the rule in prose and trusts every implementer to
have read it.

And an object the declaration does not say comes back is kept, as the button's function was.
Go's `flag` package reads a command line. A flag of the program's own kind is an object of two
methods, `Set` to take what the user typed and `String` to show it, and `flag.Var` keeps it for
as long as the program runs:

<!-- file docs/book/code/hosts/every.oro -->
```oro
use io
use go/errors
use go/flag
use go/strconv
use result

export fn main() {
    var every := 5
    flag.Var(record {
        String : fn() { strconv.Itoa(every) },
        Set : fn(s) {
            (n, r) = strconv.Atoi(s)
            case r {
                result.'ok(_) if n >= 1 && n <= 3600 -> { every := n; result.'ok(()) }
                else -> result.'err(errors.New("want 1 to 3600 seconds"))
            }
        }
    }, "every", "seconds between two runs")
    io.print_int(every)
    case flag.Set("every", "60") { result.'ok(_) -> io.print_line("taken"); result.'err(_) -> io.print_line("refused") }
    io.print_int(every)
    case flag.Set("every", "0") { result.'ok(_) -> io.print_line("taken"); result.'err(_) -> io.print_line("refused") }
    io.print_int(every)
}
```

<!-- run go docs/book/code/hosts/every.oro -->
```
5
taken
60
refused
60
```

`flag.Set` is what Go does for `-every 60` on a command line: it finds the flag by its name and
calls the object's `Set`. The second asks for 0, the function answers an error, and `every` stays
60. Where does `every` live, with two functions over it that Go holds? Where the counter's `n`
did: in a variable that lasts as long as the program.

There is an old exchange about all this. In June 2003, on a mailing list about lightweight languages,
Anton van Straaten posted a story in the manner of a Zen koan. A student, proud of his studies,
tells his master that he now understands that objects are a poor man's closures, a saying
attributed to Norman Adams. The master strikes him with his stick and says the opposite, that
closures are a poor man's objects, which is what Christian Queinnec had argued; and at that
moment the student is enlightened. A function that holds on to the values around it and a
record of such functions over one of them are the same thing, seen from two sides. Go spells it
as a type with methods and this language as a record of `fn`s, and the compiler writes the one
from the other.

**An object that answers objects.** Some methods answer another object of their own kind. Go's
logger is the usual example. `log.With("who", "ann")` is a logger that says `who=ann` on every
line, and the logger makes it by asking its *handler*, the object that writes the lines, for a
handler that has the attribute too: `WithAttrs`. So a handler must be able to make handlers. The
function that makes one is right there, and it is the one being written. Can it name itself?

<!-- file docs/book/code/hosts/no-who.oro -->
```oro
use go
use go/log/slog
use go/log/slog/Logger
use go/log/slog/Record
use io
use result

fn handler(before ∈ String) (slog.Handler) {
    louder = handler(before ++ "!")
    record {
        Enabled : fn(ctx, level) { true },
        Handle : fn(ctx, r) { io.print_line(go.text(Record.Message(r)) ++ before); result.'ok(()) },
        WithAttrs : fn(as) { louder },
        WithGroup : fn(name) { louder }
    }
}

export fn main() {
    Logger.Info(slog.New(handler("")), "started")
}
```

<!-- gen go docs/book/code/hosts/no-who.oro -->
```
oro: docs/book/code/hosts/no-who.oro: handler answers an object, and names itself where it runs, which has no end: it may name itself inside a function of the record it answers, which the host calls later (ADR 0289)
```

Not there. `louder` is made while `handler` runs, and making it makes another, without end: the
recursion this language does not have ([chapter 13](loop.md)). The message says where the name may stand:
*inside* a function of the record. There nothing runs when the handler is made. The call waits
until Go asks, and Go asks once for each `With`:

<!-- file docs/book/code/hosts/who.oro -->
```oro
use go
use go/log/slog
use go/log/slog/Attr
use go/log/slog/Logger
use go/log/slog/Record
use go/log/slog/Value
use io
use result

fn shown(a) { " " ++ go.text(Attr.Key(a)) ++ "=" ++ go.text(Value.String(Attr.Value(a))) }

// before is what every line of this handler says after its message
fn handler(before ∈ String) (slog.Handler) {
    record {
        Enabled : fn(ctx, level) { true },
        Handle : fn(ctx, r) { io.print_line(go.text(Record.Message(r)) ++ before); result.'ok(()) },
        WithAttrs : fn(as) {
            handler(loop i = 0, t = before { i == len(as) -> t; else -> again(i + 1, t ++ shown(as[i])) })
        },
        WithGroup : fn(name) { handler(before) }
    }
}

export fn main() {
    log = slog.New(handler(""))
    Logger.Info(log, "started")
    ann = Logger.With(log, slog.String("who", "ann"))
    Logger.Info(ann, "taken")
    Logger.Info(Logger.With(ann, slog.Int("count", 3)), "paid")
    Logger.Info(log, "done")
}
```

<!-- run go docs/book/code/hosts/who.oro -->
```
started
taken who=ann
paid who=ann count=3
done
```

A handler here is its `before`, the text its lines end with, and nothing else. `WithAttrs` answers
the handler whose `before` is longer. The first logger is untouched by the second, as the last
line shows: nothing was changed, a new object was made from an old one. That is why this needs no
`var`. What an object of this kind holds is what it was made with.

Why is this not the recursion that was refused? Because the program never calls what `WithAttrs`
answers. The host does, later, one step at a time, and each step ends. A definition like this is
a rule for *unfolding*: given a state, here is an object, and here is the state of each object
it can lead to. Mathematics calls the thing so defined a coinductive one and the condition, that
the name stands under something only the other side opens, a *guard*; a stream, which is its
first element and a rule for the rest, is the standard example.

What is not here: this is built on Go alone. An object that names itself has no `var` of its
own, so one that must change as it is used, a file that knows how far it was read, is not
written this way yet; and an object that is kept may write a cell and not yet a table.
`container/heap` asks five methods and gets them in `examples/lines/merge.oro`, which merges
sorted files.

### Go's own goroutines and channels

[Chapter 28](processes.md) is how this language does many things at once, on every target.
Go has its own way, older than this language and known to every Go programmer: `go f()` runs a
function beside everything else, and a *channel* carries values between such functions. A
target's layer offers what the target has, so a program that says it is Go's may use them, by
Go's names:

| Go | here | |
|---|---|---|
| `make(chan T, n)` | `go.chan(T)(n)` | a channel of T that holds n waiting values |
| `c <- v` | `go.send(T)(c, v)` | send, waiting until there is room |
| `v, ok := <-c` | `go.receive(T)(c)` | receive, waiting until there is one: `'some(v)`, or `'none` once the channel is closed and empty |
| `close(c)` | `go.close(T)(c)` | no more will be sent |
| `go f()` | `go.go(f)` | run `f` beside everything |

The danger of `go f()` in Go is the one [chapter 28](processes.md) opened with: two goroutines that write one
variable. Go finds that while the program runs, if a tool is asked to look. Here it is
refused while compiling:

<!-- file docs/book/code/hosts/no-go-var.oro -->
```oro
use go
use io

export fn main() () {
    var total := 0
    go.go(fn() { total := total + 1 })
    go.go(fn() { total := total + 1 })
    io.print_int(total)
}
```

<!-- gen go docs/book/code/hosts/no-go-var.oro -->
```
oro: main, line 6: total is read here, and a function given to a host that may run two calls of it at once touches it too: between this and what comes next another call may change it (ADR 0267). Lend it to a definition, `fn step(total ∈ … inout) (…) { … }`, whose call is one step
```

What a goroutine may hold is what a process may be sent: numbers, texts, finished tables. And
a channel, which is the thing made for being held by two.

<!-- file docs/book/code/hosts/squares.oro -->
```oro
use go
use io

export fn main() () {
    c = go.chan(0..100)(0)
    go.go(fn() {
        loop i = 1 { if i <= 5 { go.send(0..100)(c, i * i); again(i + 1) } else { go.close(0..100)(c) } }
    })
    loop {
        case go.receive(0..100)(c) {
            'some(n) -> { io.print_int(n); again() }
            'none    -> ()
        }
    }
}
```

<!-- run go docs/book/code/hosts/squares.oro -->
```
1
4
9
16
25
```

One goroutine sends five squares and closes the channel. `main` receives until the answer is
`'none`. The channel's set is `0..100`, so `go.send(0..100)(c, i * i)` owes that `i * i` is in
it, and it is, since `i <= 5`. What Go is given is what a Go programmer would write:

<!-- gen go docs/book/code/hosts/squares.oro -->
```go
	v1 := (make(chan int, 0))
…
				v1 <- (v4 * v4)
…
			close(v1)
…
	go v2()
```

Go's `v, ok := <-c` is the `Option`: `ok` false is `'none`. The declaration says so with one
word, `comma_ok`, as [§24.7](#what-else-a-target-says) will say it of a nil.

Go's `select` waits for whichever of several channels is ready first. The library's `select`
module has it for two, as a variant that says which side it was:

<!-- file docs/book/code/hosts/patience.oro -->
```oro
use go
use go/time
use io
use select

// a millisecond, in Go's nanoseconds
ms = 1000000

fn ask(takes ∈ 0..10000) (String) {
    answer = go.chan(String)(1)
    go.go(fn() {
        ignore(time.Sleep(takes * ms))
        go.send(String)(answer, "a page")
    })
    case select.either(String, time.Time)(answer, time.After(200 * ms)) {
        select.'left('some(page)) -> page
        select.'left('none)       -> "closed"
        select.'right(_)          -> "too slow"
    }
}

export fn main() () {
    io.print_line(ask(20))
    io.print_line(ask(900))
}
```

<!-- run go docs/book/code/hosts/patience.oro -->
```
a page
too slow
```

`time.After(d)` is Go's: a channel on which the time arrives after `d`. `select.either`
answers `'left` with what the first channel gave, or `'right` with the second's, and the `case`
names all three ways it can end. It is [chapter 28](processes.md)'s `late.oro`, said in Go's words.

**Which should a program use?** [Chapter 28](processes.md)'s processes, unless it is a program of Go alone
that wants Go's. The compiler says what the choice costs:

<!-- portable docs/book/code/hosts/squares.oro -->
```
portable to go — not browser, java, windows
```

And two things nothing checks, here as in Go: a send that nobody ever receives waits for
good, and a send on a closed channel is Go's panic. A process's `send` can do neither.

---

## 24.7 What else a target says

Declarations of functions are most of a target. The rest is a short list of facts about the
host, and several things earlier chapters stated as given were read from it.

<!-- part targets/go/go.oro -->
```oro
repr 0..255 host "byte"
repr -128..127 host "int8"
…
repr -2^63..2^63-1 word
…
set Array(A) = host "[]${A}"
set Map(K, V) = host "map[${K}]${V}"
```

- **`repr -2^63..2^63-1 word`** is [chapter 7](integers.md)'s *word*: the range in which Go's native
  arithmetic is exact. Every "proven to fit the word" was a comparison against this line.
- **`repr 0..255 host "byte"`** is why [chapter 14](tables.md)'s `Array(0..255)` came out as `[]byte` and
  `Array(0..1000)` as `[]uint16`: a list of the host's storage sizes, narrowest first, and
  the compiler takes the first that holds the element's set.
- **`set Array(A) = host "[]${A}"`** is how a table is spelled on Go at all.

A target may write formers of its own, in any module: a function from sets to a host set, which a header applies like the
language's.

<!-- part targets/go/hash.oro -->
```oro
    pub set constructor(H) = host "func() ${H}"
…
    pub set factory = constructor(Hash)
```

`constructor(H)` is Go's `func() H`, and `factory` its instance at `Hash`. Go's HKDF is generic in its hash, and so is its
declaration: `hkdf.Key(H ⊆ Hash)` is a function from a set to the operation over `constructor(H)`, so a program names the
hash at the call, `hkdf.Key(hash.Hash)(sha256.newFunc(), …)` or `hkdf.Key(sha3.SHA3)(sha3.new256Func(), …)`.

One more line of Go's file says how a *part* of a table is written:

<!-- part targets/go/go.oro -->
```oro
repr segment host "${b}[${lo}:${hi}:${hi}]"
```

[Chapter 15](state.md) lent a part of a buffer to a function of the program. This line lends one to Go's:

<!-- file docs/book/code/hosts/part.oro -->
```oro
use go
use go/encoding/hex
use io

fn framed(src ∈ Array(0..255)) where len(src) == 3 {
    var b := array { 45 : _ ∈ 0..9 }
    n = hex.Encode(b[2:8], src)
    (b, n)
}

export fn main() {
    (b, n) = framed(array { 1, 171, 255 })
    io.print_int(n)
    io.print_line(go.text(go.string_of_bytes(b)))
}
```

<!-- run go docs/book/code/hosts/part.oro -->
```
6
--01abff--
```

<!-- gen go docs/book/code/hosts/part.oro -->
```go
	v17 := int(hex.Encode(v5[2:8:8], v16))
```

Nobody declared a `hex.Encode` that takes a part. It is the declared one with `b[2:8]` written as Go writes it, and
everything the declaration says of its buffer read of the part: the six bytes Encode needs are asked of `8 - 2`, and
what it wrote is at 2 to 7. (Go's third number is how far the slice may grow. It is the end, so an append inside the
host cannot write past the part.) An append is another matter, since it may hand back storage of its own:

<!-- file docs/book/code/hosts/no-part.oro -->
```oro
use go/strconv

export fn f(b ∈ Bool) (Int) {
    var s := array { 45 : _ ∈ 0..9 }
    len(strconv.AppendBool(s[2:8], b))
}
```

<!-- gen go docs/book/code/hosts/no-part.oro -->
```
oro: f, line 5: a part of a buffer is written by its elements, and here by a value
```

A function that only reads takes a part the same way, and it is no copy where the function is done with it when it
returns: `bytes.Count(b[2:8], sep)` is `bytes.Count(b[2:8], sep)` in Go. `bytes.TrimSpace` hands back a part of what it was
given, so it is given a table of its own, and what it answered stays what it was when you store into `b`.

On the JVM a part of an array is no value at all: Java's own methods take the array and two numbers. So Java's file has
no such line, and a declaration says it, beside its whole call, `segment` naming the ends `${b.lo}` and `${b.hi}`:
`read(${b})` and `segment "read(${b}, ${b.lo}, ${b.hi} - ${b.lo})"`. One that says nothing refuses a part, because the
alternative is a copy, and what the host wrote into a copy would be lost.

JavaScript's file makes different statements, and the same programs come out differently:

<!-- part targets/js/js.oro -->
```oro
repr -9007199254740991..2^53-1 word
…
repr 0..255 host "Uint8Array"
```

A word of ±(2⁵³ − 1): that one line is why [chapter 7](integers.md)'s `n * n` over `0..2^31` was accepted
on Go and refused on JavaScript, and why [chapter 8](bits.md) went to such lengths over 32-bit
operations there.

The word, the storage sizes, the spelling of a table, the spelling of each operation: none
of it is in the compiler's code. It is data, in files a person can read and change. A new
host is, in principle, a new directory of such files and a printer for its syntax. [Chapter 25](printer.md) makes
one.

---

### A value whose type the host reads

Some of Go's functions take `any`: a value of any type at all, packed with a note of which type it is. `fmt.Println` takes
them, and so does `encoding/json`'s `Marshal`, which turns a value into JSON text *by looking at the note*. A `[]int`
becomes `[97,98,99]`. A `[]byte` with the same three numbers becomes `"YWJj"`, because bytes are usually not numbers to
whoever wrote them.

Your table is a set of numbers, and which Go slice it is held in is the compiler's business, until a function asks. So a
table of integers does not go into an `any` as it is:

<!-- file docs/book/code/hosts/no-box.oro -->
```oro
use go/fmt

export fn main() {
    t = array { 97, 98, 99 }
    fmt.Println(t)
}
```

<!-- build go docs/book/code/hosts/no-box.oro -->
```
oro: main, line 5: in argument 1 of `go/fmt`.Println: in the entry at index 0 of a table: array { 97, 98, 99 } is a table, but go.Value is required here
```

You say which, and then it is not the compiler's business:

<!-- file docs/book/code/hosts/boxed.oro -->
```oro
use go
use go/encoding/json
use io
use result

fn text(r) {
    case r {
        result.'ok(b) -> go.text(go.string_of_bytes(b))
        result.'err(e) -> "not encoded"
    }
}

export fn main() {
    t = array { 97, 98, 99 }
    io.print_line(text(json.Marshal(go.ints(t))))
    io.print_line(text(json.Marshal(go.bytes(array { 97, 98, 99 }))))
    var n := 0
    r = json.Unmarshal(utf8_encode("42"), n)
    case r {
        result.'ok(u) -> io.print_int(n)
        result.'err(e) -> io.print_int(0)
    }
}
```

<!-- run go docs/book/code/hosts/boxed.oro -->
```
[97,98,99]
"YWJj"
42
```

`go.ints` and `go.bytes` do nothing at all when the program runs: each is the table, at a stated Go type. A number, a
string, a Boolean or a double has one Go type and needs no saying. `Unmarshal` goes the other way. It is given a *place*,
the cell `n`, and reads from the note that it holds an integer.

### A double that may be no number

[Chapter 9](numbers.md) made `F64` a set of numbers: no NaN, no infinity, one zero. Go's `float64` has all three, and Go's functions
answer in it. The declaration of `math.Sqrt` says whose set it is:

<!-- part targets/go/math.oro -->
```oro
    pub fn Sqrt(x ∈ float64) (float64) pure { host expr "math.Sqrt(${x})" import "math" }
```

`float64` there is Go's own set, and it is not `F64`. So what `Sqrt` answers is not a number yet, and the language's
`==` is refused of it:

<!-- file docs/book/code/hosts/no-sqrt.oro -->
```oro
use go/fmt
use go/math

export fn main() {
    x = math.Sqrt(2)
    if x == 2 { fmt.Println("two") } else { fmt.Println("not two") }
}
```

<!-- build go docs/book/code/hosts/no-sqrt.oro -->
```
oro: main, line 6: `go/math`.Sqrt(`…`) is the host's go.float64, which may be NaN or an infinity and is no number until it is read as one: `case num.of_double(`go/math`.Sqrt(`…`)) { 'some(x) -> …; 'none -> … }`, or the host's own operations
```

It would have been easy to compare and say nothing. But NaN is not equal to itself, so with it in the set `x == x` can
be false, and every law of [chapter 5](choice.md) that a proof leans on goes with it. The refusal writes the way through.
**`num.of_double`** reads a host's double and answers `'some` of a number, or `'none`:

<!-- file docs/book/code/hosts/sqrt.oro -->
```oro
use double
use go/math
use io
use num

fn show(x) {
    case num.of_double(x) {
        'some(d) -> io.print_line(double.decimal(d))
        'none    -> io.print_line("no number")
    }
}

export fn main() {
    show(math.Sqrt(2))
    show(math.Sqrt(0 - 1))
    show(math.Inf(1))
    show(math.Copysign(0, 0 - 1))
    show(math.Floor(2.5))
    io.print_line(double.decimal(math.Pi()))
}
```

<!-- run go docs/book/code/hosts/sqrt.oro -->
```
1.4142135623730951
no number
no number
0
2
3.141592653589793
```

- The root of 2 is a number, and `d` in its arm is an `F64`, which `double.decimal` prints ([§9.11](numbers.md#doubles)).
- The root of −1 is Go's NaN, and `math.Inf(1)` its infinity. Each is `'none`, and the program had to say what it does
  then: there is no arm to forget, since a `case` covers every tag ([chapter 11](data.md)).
- `math.Copysign(0, 0 - 1)` is Go's zero with a minus sign. It is read as 0, the one zero `F64` has.
- `math.Floor(2.5)` is the double 2, and its text has no point.
- `math.Pi()` needed no reading. Its declaration answers `F64`, because a constant cannot be NaN:

<!-- part targets/go/math.oro -->
```oro
    pub fn Pi() (F64) pure { host expr "math.Pi" import "math" }
```

What `num.of_double` does in Go is one comparison, `math.Abs(x) <= math.MaxFloat64`, which NaN and both infinities
fail. After it the value is a double of [chapter 9](numbers.md), with every obligation and every guarantee that chapter gave one.

### The host's text, in a table

[Chapter 10](text.md) said a host's string is the host's, `go.bytestring`, and that `go.text` brings one into `String`. The same
holds of each entry of a table of them. `strings.Fields` cuts a text at its spaces and answers a table of Go's strings:

<!-- file docs/book/code/hosts/no-fields.oro -->
```oro
use go/strings
use io

export fn main() {
    words = strings.Fields("one two  three")
    if len(words) > 1 { io.print_line(words[1] ++ "!") } else { io.print_line("too few") }
}
```

<!-- build go docs/book/code/hosts/no-fields.oro -->
```
oro: main, line 6: in argument 1 of `++`: `go/strings`.Fields("one two  three")[1] is the host's go.bytestring, but String is required here: go.text(…) is a host's text as one
```

Reading it out of the table did not change whose it is. With `go.text`:

<!-- file docs/book/code/hosts/fields.oro -->
```oro
use go
use go/strings
use io

export fn main() {
    words = strings.Fields("one two  three")
    if len(words) > 1 { io.print_line(go.text(words[1]) ++ "!") } else { io.print_line("too few") }
}
```

<!-- run go docs/book/code/hosts/fields.oro -->
```
two!
```

The `if` is not decoration. How many words `Fields` finds is Go's to say, so `words[1]` owes the proof that there is a
second one, as every read of a table does ([chapter 14](tables.md)), and without the test the program is refused for that instead.

### A host that fails by throwing

Go hands a failure back as a value, and [chapter 17](failures.md)'s `result` is read straight off it. Java does not: a method that
cannot open a file *throws*, and control leaves the call. A declaration says so with one word after its header:

<!-- part targets/java/java/nio/file.oro -->
```oro
    pub fn readAllBytes(p ∈ file.Path) (r ∈ result.Result(Array(0..255), error)) throws ensure r ↦ _ {
        host expr "java.nio.file.Files.readAllBytes(${p})"
    }
```

The host text is the call and nothing else. The result is a `result`: the bytes, or the error that was thrown. What
turns one into the other is the same at every method that throws, so the target says it once:

<!-- part targets/java/java.oro -->
```oro
repr throws host expr "try { ${r}0 = ${call}; ${r}1 = null; } catch (Exception $oroE) { ${r}0 = null; ${r}1 = $oroE; }"
```

Run the call; if it returns, the error is `null`; if it throws, catch what was thrown and make *it* the error. That
`try` is written around every call of a declaration marked `throws`, and after it the program has an ordinary value to
take apart with `case`, as on Go. A target with no such line refuses the word, and so does a declaration whose result
is not a `result`.

### A cell that is the host's

A command-line tool takes options: `head -n 3` prints three lines of its input where `head` prints ten. Go's package
`flag` reads them, in a way that looks odd at first. You ask for an option *before* the command line has been
read, and what you get is not its value. It is a pointer, the address of a place where the value is going to be:

<!-- part targets/go/flag.oro -->
```oro
    pub set intPtr = host "*int"
…
    pub fn Int(name ∈ bytestring, value ∈ Word, usage ∈ bytestring) (intPtr) { host expr "flag.Int(${name}, ${value}, ${usage})" import "flag" }
…
    pub fn Parse() () { host stmt "flag.Parse()" import "flag" }
…
    pub fn intValue(p ∈ intPtr) (Word) { host expr "*${p}" }
```

This language has no pointers, and needs none here. `intPtr` is a set whose elements are Go's and whose inside is
nobody's business but Go's: a program can hold one and hand it back, and can do nothing else with it. `intValue` is the
handing back. Its host text is `*p`, Go's way of looking in the place.

Now see what is *not* written: none of the three says `pure`. That is the whole of the declaration's care.
`intValue(p)` before `Parse()` and after it are two different numbers, so the call must stay where the program put it
([chapter 6](effects.md)), and a declaration that said `pure` would let the compiler move it. The tool's `main` is in the order it
must happen:

<!-- part examples/lines/head.oro -->
```oro
export fn main() {
    p = flag.Int("n", 10, "how many lines")
    flag.Parse()
    n = flag.intValue(p)
    gos.Exit(if n >= 0 && n <= cap_n { run(n) } else { fail("usage: head [-n N] < FILE    (N is 0 to 16777216)") })
}
```

<!-- gen go examples/lines/head.oro -->
```go
…
    v3 := (flag.Int("n", 10, "how many lines"))
    flag.Parse()
    v5 := int(*v3)
```

What the user types is known to nobody when the program is compiled, so `n` is any word, and the test is where a promise
about it begins. The rest, reading lines and printing them, is [head.oro](../../examples/lines/head.oro).

### An argument left out, and options written as a record

Two habits of hosts remain, and JavaScript has both in one line: `new Response("no such page", {
status: 404, statusText: "Not Found" })`. The second argument may be left out altogether, and
when it is there it is a handful of named options, any of which may be left out too.

**An argument left out.** The declaration marks it:

<!-- part targets/browser/fetch.oro -->
```oro
    pub fn new_String(body ∈ js.DOMString, init ∈ browser.ResponseInit optional) (result.Result(browser.Response, js.Error)) throws { host expr "new Response(${body}, ${init})" }
```

`optional` after a parameter's set says a call may stop before it. Only last arguments can be
left out, so every parameter after an `optional` one is `optional` too, and the call that is
emitted is the host's call with the arguments that were written and no others. It is not
`'none`: JavaScript tells `f(x, null)` from `f(x)`, and a parameter that may be null is an
`Option`, which is given. This is a word for host declarations. A function of the program's own
takes all it declares.

The constructor throws at a status outside 200 to 599 and at a text of a status that has a line's
end in it. No set of the declaration's says so, the two being inside the options, so it is marked
`throws` like the reader of a file above, and its answer is a `Result`.

**Options.** The standard calls `ResponseInit` a *dictionary*: a set of members, each with a name
and a type, some of which must be there. That is a record whose labels are some of the
dictionary's names, so it is written as one. A member still has its set:

<!-- file docs/book/code/hosts/no-status.oro -->
```oro
use browser
use browser/Response
use io
use js
use result

fn tell(made ∈ result.Result(browser.Response, js.Error)) () {
    case made {
        result.'err(_) -> io.print_line("no response")
        result.'ok(r) -> {
            io.print_int(Response.status(r))
            io.print_line(Response.statusText(r))
            io.print_line(if Response.ok(r) { "ok" } else { "not ok" })
        }
    }
}

export fn main() {
    tell(Response.new_String("no such page", record { status : "404", statusText : "Not Found" }))
    tell(Response.new_String("here it is"))
}
```

<!-- gen browser docs/book/code/hosts/no-status.oro -->
```
oro: main, line 19: in argument 1 of tell: in status of browser.ResponseInit: a string literal is String, but 0..65535 is required here
```

<!-- file docs/book/code/hosts/status.oro -->
```oro
use browser
use browser/Response
use io
use js
use result

fn tell(made ∈ result.Result(browser.Response, js.Error)) () {
    case made {
        result.'err(_) -> io.print_line("no response")
        result.'ok(r) -> {
            io.print_int(Response.status(r))
            io.print_line(Response.statusText(r))
            io.print_line(if Response.ok(r) { "ok" } else { "not ok" })
        }
    }
}

export fn main() {
    tell(Response.new_String("no such page", record { status : 404, statusText : "Not Found" }))
    tell(Response.new_String("here it is"))
}
```

<!-- run browser docs/book/code/hosts/status.oro -->
```
404
Not Found
not ok
200

ok
```

The last three lines are the response made with one argument: the browser's own default, 200, and
no text.
Nothing new was declared for the record. The target's file says one line, `repr
browser.ResponseInit record`, and the record is made by the dictionary's own declarations, its
`new` and a `set_status` and a `set_statusText` that were there already:

<!-- gen browser docs/book/code/hosts/status.oro -->
```js
	v0.status = 404;
	v0.statusText = "Not Found";
	let v6, v7;
	try { v6 = new Response("no such page", v0); v7 = null; } catch ($oroE) { v6 = null; v7 = $oroE; }
…
	try { v30 = new Response("here it is"); v31 = null; } catch ($oroE) { v30 = null; v31 = $oroE; }
```

So what each member owes is what its setter says, a status in `0..65535` here, and a label the
dictionary does not have is refused. The browser has 466 such dictionaries.

Go has the same thing as a struct of options, and it is written the same way. This line is from
`examples/lines/tail.oro`, which logs at a level given on its command line:

<!-- part examples/lines/tail.oro -->
```oro
    log = slog.New(slog.NewTextHandler(gos.Stderr(), record { Level : level }))
```

`NewTextHandler` takes its options as an `Option`, since Go lets a caller pass `nil`. The record
is the options, and a plain value given where an `Option` is taken is `'some` of it
([chapter 11](data.md)): the same rule let the counter above write
`Node.set_textContent(e, decimal(n))` where the browser takes a text or `null`.

## 24.8 The four targets

| target | the host | a program becomes |
|---|---|---|
| `go` | the Go toolchain | Go source |
| `browser` | a browser: a JavaScript engine and a page's document ([§24.6](#a-function-the-host-calls)) | an ES module |
| `java` | the Java virtual machine: Android | Java source |
| `windows` | Windows on x86-64, through LLVM | LLVM IR, then a native executable |

Windows is a family, and each member is a file that glues the shared Win32 layer and states what
it changes: `windows32` the 32-bit processor, and `windows-v3` the 64-bit one with its newer
vector instructions named,

<!-- part targets/windows-v3/windows-v3.oro -->
```oro
glue windows
…
cpu "x86-64-v3"
```

one line, and a program built for it runs only on a machine that has them. On the integer dot
product of [`examples/table/idot.oro`](../../examples/table/idot.oro) that buys 0.60–0.69× the
time. Naming more of the machine makes a program faster and less portable, and the choice is
the target's data, as everything in this section is. `windows` names none, and runs on any
64-bit Windows.

JavaScript is a layer: `js` is the language and what every place that runs it has, and `browser` glues it, as
`windows` glues Win32. A page has no files and no process, so a program that reads a file is refused for the
browser, and so is one that prints without ending the line (`io.print`): a page's console writes whole lines.
Node.js is used here only as an engine, to run the browser's module where no page is open.

The first three are languages with large libraries of their own, and a program for them is
mostly calls into what is already there. The last is different in kind. There is no
runtime underneath and no library: the "host functions" are LLVM's instructions and the
operating system's exported calls, and things such as printing an integer or joining two
strings are written in this language on top of those. [Chapter 10](text.md)'s string of bytes with its
length in front, [chapter 15](state.md)'s block of memory for a buffer: on Windows somebody had to
decide those, and it is all in `targets/llvm/`, `targets/win32/` and each member's directory.
Calling the operating system from a program, as C does, is [chapter 27](c.md).

That the same source means the same thing on all of them is the claim the whole design is
built to keep. It is why an integer is an integer and not a machine word ([chapter 7](integers.md)), why a
string has no visible storage ([chapter 10](text.md)), and why the things on which hosts differ are
either hidden behind a library that makes them agree or left as target names that carry no
promise.

That last distinction is worth stating exactly.

| a name is | provided by | does it mean the same everywhere? |
|---|---|---|
| in the language: `+`, `loop`, `case`, `++`, `len`, … | the compiler, on every target | yes: that is what being in the language means |
| in a portable library: `io.print_line`, `os.ReadFile` | one file per target | yes, where provided: the files are written to agree |
| a host's own: `go/strings.Index`, `clock.seconds` on Go | that target only | no claim. It is Go's, with Go's meaning |

A program built only from the first two rows is portable to every target that has its
libraries. A program that reaches into the third row has chosen a host, and `oro check -target=all`
says which.

---

## 24.9 What other languages do

Calling code written in another language is called a **foreign function interface**, and
every language has to have one, because the operating system is foreign to all of them.

| | how a host function is described | who checks the description | one source, several hosts? |
|---|---|---|---|
| Oroboros | a header with sets, `where` and `pure`, and host text | nobody: it is the trusted base | per-target files providing one name |
| C | a prototype in a header file | the linker, loosely | `#ifdef` |
| Java (JNI), Python (ctypes), Go (cgo) | a signature and glue code | nobody; a mistake is a crash | separate glue per platform |
| Rust | an `extern` block; every call is `unsafe` | nobody; `unsafe` marks the spot | `#[cfg(...)]` |
| TypeScript | a `.d.ts` declaration file | nobody: it is believed | n/a: one host |
| Kotlin Multiplatform | `expect` in common code, `actual` per platform | the compiler checks they match | yes: exactly this |
| Java, C# | not needed: one virtual machine | the VM vendor | by having only one host |

Two of those rows are close relatives.

TypeScript's declaration files are this chapter's [§24.5](#a-declaration-is-believed). A `.d.ts` file states the types of
a JavaScript library that was written without any, the compiler believes it, and a wrong
one makes the type checker confidently wrong. The TypeScript community's answer is the
same as this project's: write them carefully, keep them in one known place, and test them
against the real library.

Kotlin Multiplatform's `expect` and `actual` are [§24.4](#one-name-several-hosts): declare a name once, provide it
per platform. The difference here is that the provided thing may be one line of host text,
with no wrapper function left at run time. `io.print_line("hello")` on Go *is*
`fmt.Println("hello")`, and nothing stands between them.

Java took the opposite road, and it is the famous one: define one virtual machine, run it
everywhere, and let every program be portable by having only one host to be portable to.
It works, and the price is that a Java program is a guest on every system it runs on. It
cannot be a Go library, or a browser module, or a Windows executable with no runtime. This
language's bet is the other way round: be a native of each host, and compute, program by
program, which hosts a given program is native to.

---

## What to remember

- **Nothing a program does to the outside world is in the language.** `io`, `os`, `num` are
  libraries.
- **A declaration is a header with `host` text for a body**: `fn f(x ∈ S) (R) { host expr
  "F(${x})" import "pkg" }`. The compiler writes its call down and goes no further.
- **`host expr`** is text with a value; **`host stmt`** is text done for its effect.
- **`pure`** says the host function only computes. Unmarked means it has an effect, and it
  is then never dropped, copied or reordered.
- **A pure call of an object reads it as it is then.** The answer, and any fact learned from it,
  holds until the next call that is not pure.
- **Its sets and `where` are claims about the host**: a `where` becomes an obligation on
  every caller, a result's set becomes a fact.
- **`provides TARGET MODULE { … }`** gives a module's members on one target. A library is a
  folder with a file per target.
- **A program is portable to the targets that provide every name it reaches.** `oro check
  -target=all FILE` reports it.
- **A declaration is believed, not checked.** It is the trusted base. A false `pure` loses
  an effect, and a result claimed too narrow lets a wrong answer through.
- **Claim less when in doubt.** Too weak costs a proof; too strong costs correctness.
- **A target also states** its word, its storage sizes and how it spells a table. Those are
  data files, not compiler code.
- **Language names mean the same everywhere. A host's own names carry no such claim.**
- **A function given to a host may be kept by it**, unless the declaration says it comes back,
  `ensure f' ↦ _`. A kept function's state is a `var` of `main`'s own block.
- **A record of functions is an object** where the host takes an interface, on Go: one function
  for each method, each owing the method's header read from the other side. What the header gives
  the method, `i < places(self)`, the function may use.
- **`optional`** on a host's last parameters lets a call leave them out. **A host's options are a
  record** of the members a call wants to say. A plain value given where an `Option` is taken is
  `'some` of it.
- **A host's double is no number until it is read**: `num.of_double(x)` is `'some` of an `F64`, or `'none`
  at NaN and the infinities. A host's text stays the host's when it is read out of a table, and `go.text` brings it in.
- **A target may name its machine**: `windows-v3` is `windows` with `cpu "x86-64-v3"`, faster
  and runnable on fewer machines.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **An object the host calls, on another target than Go**; a method that answers an object; a
  kept object that writes a table.
- **A function the host gives back**, to be called later, as Go's `bufio.ScanWords` is handed to
  a scanner. A named host function passed along as a value works; one the program applies does
  not.
- **A function called on another thread while the call waits**, as Go's `testing` and Java's
  parallel streams do: it waits for concurrency.
- **Android's own toolkit.** The Java target reaches the Java library; the classes an Android
  app is made of (an activity, a view) need decisions that are written down and not taken
  ([android-research.md](../android-research.md)).
- **A chapter on the browser's page.** The browser target is built and checked against the browser's
  own interface descriptions, and [§24.6](#a-function-the-host-calls) uses an element and its events; a chapter of their own is
  owed.
- **Linux, macOS and ARM** have no targets.
- **A host's reflection** is set aside.

The decisions behind the chapter, each with what was rejected: a language that lives on its
hosts ([ADR 0001](../decisions/0001-parasite-model.md)), by a graph of what is required and
provided ([0002](../decisions/0002-capability-graph.md)); declarations as theories and a target
as a chain of layers ([0021](../decisions/0021-declarations-are-theories.md),
[spec/target-system.md](../spec/target-system.md)); host declarations written by hand and
checked by a tool that claims nothing it cannot justify
([0022](../decisions/0022-host-declarations-are-written-by-hand.md),
[0023](../decisions/0023-a-generator-does-not-make-a-claim-it-cannot-justify.md)); a host
module keeps the host's path ([0025](../decisions/0025-a-module-path-is-the-hosts.md)) and a
library's part for one target lives in its own package
([0184](../decisions/0184-a-fragment-is-its-packages.md),
[0195](../decisions/0195-an-arguments-error-is-reported-at-its-call.md)), where it calls what its
target already declares ([0221](../decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md)); a name
that two scopes give is refused where it is written, and a `use` is its module's and that of
the modules inside it ([0218](../decisions/0218-a-bare-name-two-scopes-give-is-refused-where-it-is-written.md),
[names-2026-12-25](../../gauntlet/results/names-2026-12-25.md)); a host
that fails by throwing ([0222](../decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md)); a function the host
calls during the call, and its promises
([0143](../decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md),
[0171](../decisions/0171-a-buffer-written-in-an-ordered-hosts-lambda-is-lent-to-the-call.md),
[0175](../decisions/0175-a-callbacks-tables-are-its-arrows-sets.md),
[0192](../decisions/0192-a-visitors-calls-are-its-answer.md)); what a call is lent, keeps and
gives back ([0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md),
[0190](../decisions/0190-a-value-reaches-a-host-by-a-stated-representation.md)); the targets
([0039](../decisions/0039-the-targets-are-go-windows-android-and-the-browser.md)) and the browser
as a layer over JavaScript ([0193](../decisions/0193-the-browser-is-a-layer-over-js-declared-by-its-own-names.md));
a target states how it realizes each of the language's names
([0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md),
[0089](../decisions/0089-a-realization-is-a-term-over-the-hosts-operations.md)); a pure call of
an object is of the object as it is
([0256](../decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)); an argument
left out ([0280](../decisions/0280-a-hosts-function-may-be-given-fewer-arguments.md)),
JavaScript's strings ([0281](../decisions/0281-javascripts-string-is-javascripts.md)), a plain
value where an `Option` is taken
([0282](../decisions/0282-a-plain-value-given-where-an-option-is-taken-is-some-of-it.md)), an
object the host calls
([0284](../decisions/0284-an-object-the-host-calls-is-a-record-of-functions.md), measured in
[objects-2026-12-24](../../gauntlet/results/objects-2026-12-24.md)), a host's options as a
record ([0285](../decisions/0285-a-hosts-product-is-written-as-a-record.md)), an object that
names itself in the functions of the object it answers
([0289](../decisions/0289-a-definition-may-name-itself-in-the-object-it-answers.md), where the
guard is T. Coquand's, "Infinite Objects in Type Theory", 1993), and whose a name is in a
module of Go's ([0290](../decisions/0290-in-gos-modules-a-capital-is-gos-name.md)).

The koan is A. van Straaten's, on the ll1-discuss list, June 2003, in the thread "What's so cool
about Scheme?".

---

Next: [chapter 25](printer.md), A target of your own. The directory of files and the printer, for a host the
compiler has never heard of.
