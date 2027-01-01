# 68. What else a target says

A target's files declare the host's functions. They also say a few things about the host itself,
and about values that are the host's and not the language's. This chapter goes through them.

The examples are in [code/hosts/](code/hosts/). `go run docs/book/check.go docs/book/target-says.md` re-runs every block.

## 68.1 What else a target says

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

- **`repr -2^63..2^63-1 word`** is [chapter 5](integers.md)'s *word*: the range in which Go's native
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

[Chapter 18](state.md) lent a part of a buffer to a function of the program. This line lends one to Go's:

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

A word of ±(2⁵³ − 1): that one line is why [chapter 5](integers.md)'s `n * n` over `0..2^31` was accepted
on Go and refused on JavaScript, and why [chapter 38](bits.md) went to such lengths over 32-bit
operations there.

The word, the storage sizes, the spelling of a table, the spelling of each operation: none
of it is in the compiler's code. It is data, in files a person can read and change. A new
host is, in principle, a new directory of such files and a printer for its syntax. [Chapter 69](printer.md) makes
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

[Chapter 7](numbers.md) made `F64` a set of numbers: no NaN, no infinity, one zero. Go's `float64` has all three, and Go's functions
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
be false, and every law of [chapter 4](choice.md) that a proof leans on goes with it. The refusal writes the way through.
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

- The root of 2 is a number, and `d` in its arm is an `F64`, which `double.decimal` prints ([§40.2](doubles.md#doubles)).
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
fail. After it the value is a double of [chapter 7](numbers.md), with every obligation and every guarantee that chapter gave one.

### The host's text, in a table

[Chapter 8](text.md) said a host's string is the host's, `go.bytestring`, and that `go.text` brings one into `String`. The same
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

Go hands a failure back as a value, and [chapter 23](failures.md)'s `result` is read straight off it. Java does not: a method that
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
([chapter 34](effects.md)), and a declaration that said `pure` would let the compiler move it. The tool's `main` is in the order it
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

## What to remember

- **A target also states** its word, its storage sizes and how it spells a table. Those are
  data files, not compiler code.
- **`optional`** on a host's last parameters lets a call leave them out. **A host's options are a
  record** of the members a call wants to say. A plain value given where an `Option` is taken is
  `'some` of it.
- **A host's double is no number until it is read**: `num.of_double(x)` is `'some` of an `F64`, or `'none`
  at NaN and the infinities. A host's text stays the host's when it is read out of a table, and `go.text` brings it in.
- **A target may name its machine**: `windows-v3` is `windows` with `cpu "x86-64-v3"`, faster
  and runnable on fewer machines.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#targets).

Next: [chapter 69](printer.md), A target of your own.
