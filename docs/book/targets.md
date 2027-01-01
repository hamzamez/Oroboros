# 65. Targets

One line has been in nearly every program since [chapter 1](tour.md), and it has never been explained:

```oro
use io
```

`io.print_line` is not part of the language. Neither is `io.print_int`, nor `os.ReadFile`,
nor `num.decimal`. [Chapter 28](staging.md) said the compiler runs a program until only names the target provides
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
implementations, what happens when a declaration lies, and where the "word" of [chapter 5](integers.md)
and the `[]byte` of [chapter 14](tables.md) were actually decided.

The examples are in [code/hosts/](code/hosts/). `go run docs/book/check.go
docs/book/targets.md` re-runs every block.


## 65.1 What `io.print_line` is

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
- **`pub fn log(data ∈ Array(Any)) ()`**: an ordinary header, `pub` so that other files may name it ([chapter 25](modules.md)'s
  rule). It takes a list of values of any kind and gives back nothing, `()`: the standard's `log` returns `undefined`.
- **`variadic`**: a call writes the list as its arguments, `console.log("at", n)`, as many as it likes.
- **`ensure data' == data`**: `log` leaves what it is given as it was.
- **`{ host stmt "console.log(...${data})" }`**: where a body would be, there is host
  text. `${data}` is where the arguments go, and the three dots are JavaScript's own way to give a list as arguments.

A function whose body is `host …` is a **declaration**. It does not say how to print. It
says: *the host can do this; here is how to ask, and here is what I claim about it.*
The compiler stops at a declared name and writes the call down, because there is no body to run. That is the precise
meaning of [chapter 28](staging.md)'s "until only what the target provides is left".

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

Print the integer's `decimal` text, [chapter 5](integers.md)'s rendering of any integer, and answer nothing. `decimal`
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

## 65.2 The anatomy of a declaration

Go's own library is declared the same way, a file per package, under `targets/go/`. Three
declarations from `go/strings`, which [chapter 8](text.md) used:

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

**`pure`, or its absence.** [Chapter 34](effects.md): an effect may not be dropped, copied or moved, and a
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
[chapter 44](claims.md)'s obligation. Every call must prove `count >= 0`, and a program that could pass −1
does not compile.

**The result's set.** `(-1..2^63-1)` for `Index`: Go's documentation says it returns −1 for
"not found" and otherwise a position. That range is what the compiler knows about the
result. And `ToUpper` gives a `String` where `Repeat` gives a `bytestring`: [chapter 8](text.md)'s
distinction, and the comment above those lines in the file records how it was established,
by running Go's `ToUpper` on a million inputs to see whether it could ever return invalid
text.

So a host function with a precondition, a failure mode and a range of results is written
down as a header, in the same notation as your own functions, and from then on the compiler
treats a call of it exactly as it treats a call of yours.

## 65.3 Writing one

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
  answers. It is the effect of [chapter 34](effects.md) that was called "reading the world".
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
short names with `as` ([chapter 25](modules.md)). Go makes it easy to want the same short name twice: its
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
the one around it as well as its own. (A program's own `module` blocks do not: [chapter 25](modules.md).) So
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

## 65.4 One name, several hosts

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

[Chapter 5](integers.md) introduced this tool for word sizes. Here is its other half. A program reaches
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

## What to remember

- **Nothing a program does to the outside world is in the language.** `io`, `os`, `num` are
  libraries.
- **A declaration is a header with `host` text for a body**: `fn f(x ∈ S) (R) { host expr
  "F(${x})" import "pkg" }`. The compiler writes its call down and goes no further.
- **`host expr`** is text with a value; **`host stmt`** is text done for its effect.
- **`provides TARGET MODULE { … }`** gives a module's members on one target. A library is a
  folder with a file per target.
- **A program is portable to the targets that provide every name it reaches.** `oro check
  -target=all FILE` reports it.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#targets). What other languages do about it is in [Coming from another language](languages.md#targets).

Next: [chapter 66](declarations.md), A declaration is believed.
