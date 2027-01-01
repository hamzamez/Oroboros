# 66. A function the host calls

So far the program called the host. Many hosts want it the other way round: sort these by your
rule, call this for each element, tell me when the button is pressed. This chapter is about a
function of the program's that a host calls while the call that was given it lasts.

The examples are in [code/hosts/](code/hosts/). `go run docs/book/check.go docs/book/callbacks.md` re-runs every block.

## 66.1 A function the host calls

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

The λ is written at the call, as [chapter 28](staging.md) wrote one. Its parameter takes the set Go's
declaration gives it:

```oro
pub set runeMap = fn(r ∈ int32) (m ∈ int32)
pub fn Map(mapping ∈ runeMap, s ∈ bytestring) (String) pure ensure mapping' ↦ _ {
    host expr "strings.Map(${mapping}, ${s})" import "strings"
}
```

`runeMap` is a *claim*, the set of functions of that shape ([chapter 46](proofs.md)). The host promises
`r ∈ int32`, so the λ's body is decided under that. The λ owes its result in `int32`, because
Go receives it as one; `fn(r) { r + 1 }` is refused, since `r + 1` can reach 2³¹. And the λ
is applied only during the call. `ensure mapping' ↦ _` is the declaration saying so: `mapping'`
is the function after the call, and nothing of Go's holds it then ([§65.1](declarations.md#a-declaration-is-believed) read the same arrow of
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

Reading is not doing. A λ may read a buffer of the program's ([chapter 18](state.md)) under any host, a table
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
cell through its iterations ([chapter 18](state.md)):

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
and so are the windows of [§77.3](windows-calls.md#a-function-windows-calls-during-one-call). Its declaration is `ordered` too, since the calls are a sequence,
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

`ordered` is a claim like `pure` ([§65.1](declarations.md#a-declaration-is-believed)): believed, not proven. The project keeps, beside each
one, the sentence of the host's documentation that promises it, and a tool checks that the
sentence is there: against `go doc` for Go, against the JDK's own source files for the JVM, and
for JavaScript and Windows the sentence and the page it came from are kept, read once by a person.

## What to remember

- **A function given to a host may be kept by it**, unless the declaration says it comes back,
  `ensure f' ↦ _`. A kept function's state is a `var` of `main`'s own block.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#targets).

Next: [chapter 67](kept.md), Functions the host keeps, and objects.
