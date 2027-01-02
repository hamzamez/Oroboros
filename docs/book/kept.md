# 68. Functions the host keeps, and objects

[Chapter 67](callbacks.md) gave a host a function for the length of one call. This chapter gives it one to
keep and call later, a record of functions that a host takes as an object, and meets Go's own
goroutines and channels.

The examples are in [code/hosts/](code/hosts/). `go run docs/book/check.go docs/book/kept.md` re-runs every block.

## 68.1 A function the host keeps

Every function so far was called during the call it was given to. A page in a browser is the other
kind. A button is told once what to do when it is clicked, `addEventListener` returns, the program's
`main` ends, and the function is called at every click after that, for as long as the page is open.
The declaration says so by what it leaves out:

<!-- part targets/browser/dom.oro -->
```oro
    pub fn addEventListener(self ∈ browser.EventTarget, type ∈ js.DOMString, callback ∈ browser.EventListener, options ∈ browser.AddEventListenerOptions optional) () { host stmt "${self}.addEventListener(${type}, ${callback}, ${options})" }
```

`js.DOMString` is JavaScript's own set of texts, of which every `String` is one ([chapter 8](text.md)), and an `optional` argument may be left out by a call. There is no `ensure callback' ↦ _` here, as `strings.Map` had. A declaration that does not say the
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

Four more things, three of which the counter shows.

- **The number's set is a claim, and it is proven.** `up` is lent `n ∈ 0..1000 inout` and must leave it
  in that set whatever it was. That is why the test is there: take `if k < 1000` out, and the program is
  refused. It is an invariant, true before every click because it was true after the last.
- **`k = n` reads once.** Between two reads of a cell the host shares, something may have run if the
  host was called between them. Then two reads are two values, and what was tested of one says nothing
  of the other. With no call between, they are one.
- **What is kept may be a table**, of a length known while compiling. With `var words := array { "" : _ ∈ 0..31 }`
  in `main`, a kept function may write `words[n] := s`, and that one entry is written where it stands.
  `examples/os/without.oro` gathers the words of a flag given several times in this way. A table whose
  length only the run knows is refused, as the cell made in a loop is: what the program lays down before
  it starts has one size.
- **What else a kept function names is a value**, the one it had when the function was given away. A
  function made in a loop with the loop's `i` in it keeps that `i`.

Nothing here is concurrency. A browser runs one function to its end before it starts the next, and the
declaration says that too: the set of a listener is `fn(event ∈ Event) () ordered`. So a page
is a machine with one state and a step for each event, and what it shows depends on the order of the
clicks and on nothing else.

`EventTarget`, `Node` and `document` are the browser's own names, as the standards write them, and each
declaration is checked against the standard's interface file, against TypeScript's account of the same
interface, and by asking a browser.

A function the host keeps may do one thing more, and it needs [chapter 57](processes.md)'s processes: `send` a
message to one. That is how a click, or a timer of Go's, reaches a program made of processes, and
[chapter 58](time.md) has it.

## 68.2 An object the host calls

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
recursion this language does not have ([chapter 9](loop.md)). The message says where the name may stand:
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

## 68.3 Go's own goroutines and channels

[Chapter 57](processes.md) is how this language does many things at once, on every target.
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

The danger of `go f()` in Go is the one [chapter 57](processes.md) opened with: two goroutines that write one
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
word, `comma_ok`, as [§69.1](target-says.md#what-else-a-target-says) will say it of a nil.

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
names all three ways it can end. It is [chapter 57](processes.md)'s `late.oro`, said in Go's words.

**Which should a program use?** [Chapter 57](processes.md)'s processes, unless it is a program of Go alone
that wants Go's. The compiler says what the choice costs:

<!-- portable docs/book/code/hosts/squares.oro -->
```
portable to go — not browser, java, windows
```

And two things nothing checks, here as in Go: a send that nobody ever receives waits for
good, and a send on a closed channel is Go's panic. A process's `send` can do neither.

## What to remember

- **A record of functions is an object** where the host takes an interface, on Go: one function
  for each method, each owing the method's header read from the other side. What the header gives
  the method, `i < places(self)`, the function may use.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#targets).

Next: [chapter 69](target-says.md), What else a target says.
