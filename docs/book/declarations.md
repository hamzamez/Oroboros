# 66. A declaration is believed

A declaration says what a host's function takes and gives ([chapter 65](targets.md)), and the compiler has
no way to look inside the host. This chapter is about what follows: a declaration is believed, so
what it says must be true, and the four targets each have their own.

The examples are in [code/hosts/](code/hosts/). `go run docs/book/check.go docs/book/declarations.md` re-runs every block.

## 66.1 A declaration is believed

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
and a pure computation nobody reads is dropped. The compiler did what [chapter 34](effects.md) says it may.

The second line printed nonsense. `small() * 10^18` was "proven" to fit the word, since 9 ×
10¹⁸ does. The true value, 1000 × 10¹⁸, does not, and Go's multiplication wrapped round:
the number printed is what is left of 10²¹ after the high bits fell off. That is the silent
wrong answer [chapter 5](integers.md) said could not happen in this language. It can happen in exactly one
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
host's source or documentation, with the evidence in a comment beside each ([§65.2](targets.md#the-anatomy-of-a-declaration)'s million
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

Go's `copy(b, s)` writes into `b`. The declaration forgot to say so; `inout` is the word ([chapter 18](state.md)).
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
end what is known of it, and [chapter 72](memory.md) shows how that is written.)

When the answer is a table and not a yes or no, the same rule has teeth: the table may be the
object's own memory, and it must be read before the object is changed, or copied. That is a
*window*, as above, and [§73.1](host-memory.md#memory-a-host-gives-you) takes it up for pure calls.

## 66.2 The four targets

| target | the host | a program becomes |
|---|---|---|
| `go` | the Go toolchain | Go source |
| `browser` | a browser: a JavaScript engine and a page's document ([§67.1](callbacks.md#a-function-the-host-calls)) | an ES module |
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
strings are written in this language on top of those. [Chapter 8](text.md)'s string of bytes with its
length in front, [chapter 18](state.md)'s block of memory for a buffer: on Windows somebody had to
decide those, and it is all in `targets/llvm/`, `targets/win32/` and each member's directory.
Calling the operating system from a program, as C does, is [chapter 75](c.md).

That the same source means the same thing on all of them is the claim the whole design is
built to keep. It is why an integer is an integer and not a machine word ([chapter 5](integers.md)), why a
string has no visible storage ([chapter 8](text.md)), and why the things on which hosts differ are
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

## What to remember

- **`pure`** says the host function only computes. Unmarked means it has an effect, and it
  is then never dropped, copied or reordered.
- **A pure call of an object reads it as it is then.** The answer, and any fact learned from it,
  holds until the next call that is not pure.
- **Its sets and `where` are claims about the host**: a `where` becomes an obligation on
  every caller, a result's set becomes a fact.
- **A declaration is believed, not checked.** It is the trusted base. A false `pure` loses
  an effect, and a result claimed too narrow lets a wrong answer through.
- **Claim less when in doubt.** Too weak costs a proof; too strong costs correctness.
- **Language names mean the same everywhere. A host's own names carry no such claim.**

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#targets).

Next: [chapter 67](callbacks.md), A function the host calls.
