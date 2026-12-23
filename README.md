# Oroboros

Oroboros is a programming language whose programs become ordinary code for **Go, the browser,
Android and Windows**: Go source, a JavaScript module, Java source, or LLVM IR built into a Windows
executable. It has no runtime of its own. A program calls each platform's own libraries by their
own names, and what it cannot prove about itself (an index out of range, an integer that would
overflow, a claim about a value) is refused before it runs.

## A first program

```oro
use io

fn fib(n ∈ 0..1000) (0..) {
    loop a = 0, b = 1, i = 0 { i >= n -> a; else -> again(b, a + b, i + 1) }
}

export fn main() { io.print_line(decimal(fib(100))) }
```

```
354224848179261915075          on Go, JavaScript, the JVM, and 64- and 32-bit Windows
```

`n ∈ 0..1000` is a claim, proven at every call. `(0..)`, a result with no upper end, asks for the
answer exactly, so it is held in `math/big` on Go, a `BigInt` in JavaScript, a `BigInteger` on the
JVM, and on Windows, which has none, in numbers written in this language.

> **Status: a working compiler, not a release.** Every claim on this page was measured or run, and
> each number links to the measurement. The language still changes; nothing is versioned, and there
> is no package manager. An editor highlights it (below).

Questions and ideas: [Discussions](https://github.com/hamzamez/Oroboros/discussions). A wrong answer or a crash:
[an issue](https://github.com/hamzamez/Oroboros/issues/new).

## The book

The language is taught in **[a book](https://hamzamez.github.io/Oroboros/)** (its sources are
[docs/book/](docs/book/)), one idea at a time: each chapter uses only what came before it, shows a
program refused before the one that works, and leans on examples, edge cases included. Every
example in it, 2,057 blocks across 28 chapters, is compiled and run by the check, and a chapter
that stops saying what the compiler gives fails it.

| | chapter | the one idea |
|---|---|---|
| 0 | [From a file to a program](docs/book/00-compiling.md) | the tools, the stages of compiling, the targets |
| 1 | [A tour](docs/book/01-tour.md) | the whole language at a glance |
| | **I. How a program is run before its inputs exist** | |
| 2 | [`fn`](docs/book/02-fn.md) | applying a function; staging is compilation |
| 3 | [Definitions](docs/book/03-def.md) | a name is an abbreviation |
| 4 | [Modules](docs/book/04-modules.md) | where a name lives; the target can supply it |
| 5 | [Choice](docs/book/05-choice.md) | `if` and guards; a known condition keeps one branch |
| 6 | [Effects](docs/book/06-effects.md) | what the compiler may not drop, copy or move |
| | **II. What a program computes with** | |
| 7 | [Integers](docs/book/07-integers.md) | an integer is an integer: a range is a set, proven or refused, exact past the machine word |
| 8 | [Bits](docs/book/08-bits.md) | the bits are the integer's; wrapping is `mod 2ⁿ`, written where it is meant |
| 9 | [Numbers with a point](docs/book/09-numbers.md) | exact fractions; `round` the one place precision is lost |
| 10 | [Text](docs/book/10-text.md) | a string is a sequence of characters; the platform's strings are its own |
| 11 | [Tuples and variants](docs/book/11-data.md) | "and" and "or" of data; `case` with patterns |
| 12 | [Records](docs/book/12-records.md) | a record is a function on its labels; `with`; the zero |
| | **III. Repetition and storage** | |
| 13 | [`loop`](docs/book/13-loop.md) | the one way to repeat, and knowing that it stops |
| 14 | [Tables](docs/book/14-tables.md) | a table is a function on `0..len-1`, and an index is proven |
| 15 | [State](docs/book/15-state.md) | `var`, buffers, cells lent with `inout` |
| 16 | [Maps](docs/book/16-maps.md) | a table with keys you choose, integers or text |
| 17 | [Failures](docs/book/17-failures.md) | a failure is a value: `try`, `expect`, results that must be used |
| | **IV. Claims and proofs** | |
| 18 | [Claims](docs/book/18-claims.md) | how a header's sets are proven |
| 19 | [Proofs](docs/book/19-proofs.md) | `ensure`, `assert`, `∀` and `∃`; sound and not complete |
| 20 | [Induction](docs/book/20-induction.md) | a function that calls itself and a proof by induction: a loop and what it means, a sort's promise, the sieve |
| | **V. Languages and machines** | |
| 21 | [Notations](docs/book/21-notations.md) | a keyword and a block of text, computed while compiling; `text`, a fault at its line and column, a grammar |
| 22 | [State machines](docs/book/22-machines.md) | a state and a step; a claim every step keeps; not stuck; one machine for another; every state searched, while compiling |
| | **VI. Hosts** | |
| 23 | [Targets](docs/book/23-targets.md) | host modules, writing a declaration, a function the host calls, portability computed |
| 24 | [Memory](docs/book/24-memory.md) | who may write a table, until when it may be read, when it is given back; a host's window, a buffer handed on, and reading `↦` |
| 25 | [Calling C](docs/book/25-c.md) | a C function by its prototype; structs are records; a window procedure; an export as a C function |
| | **VII. Whole programs** | |
| 26 | [A ledger](docs/book/26-whole.md) | one real program read line by line |
| 27 | [Counting words](docs/book/27-words.md) | a program that collects: a map, a sort, and an argument from 1986 |

A larger program, a text editor for Windows, has a repository and a tutorial of its own:
[Windows programming in Oroboros](https://hamzamez.github.io/tinyretropad/).

## In an editor

The **[Oroboros extension for Visual Studio Code](https://marketplace.visualstudio.com/items?itemName=hamzamez.oroboros)**
highlights `.oro` files and, in Markdown, blocks fenced ` ```oro `, as every block of Oroboros in this
repository is.

## What the language is

**It compiles by running the program.** The compiler is an evaluator: it runs each entry point
before its inputs exist, does everything that does not need them, and writes down the rest.
Functions, abstractions and data structures known in advance disappear, and what reaches the
platform is loops, tables and calls to the platform's own functions. Generic code costs nothing,
because each use is specialised where it is written.

**A type is a set, and a claim is proven.** `0..255`, `Array(V)`, `record { x ∈ Int, y ∈ Int }` and
a variant `'ok(Int) ∪ 'err(E)` are sets of values. A function's header claims which sets its
arguments and result are in, and each claim is proven by the compiler or the program is refused:
by intervals over the integers, then by Presburger arithmetic and the array property fragment over
the facts the program states. Nothing of this reaches the output, except in how each value is held.

**An integer is an integer.** Arithmetic is exact. Each platform declares the machine word it
computes in; an operation proven to fit is one instruction, and one that is not is held exactly,
reported, or refused where a word is required. Which platforms accept a program is computed and
reported.

**Portability is computed, not promised.** The language's own words mean the same on every
platform. A platform's own functions are declared by hand, checked against the platform's own
source or prototypes, and carry no promise beyond that platform.

**The full language** is [docs/spec/state.md](docs/spec/state.md), read off the code, with its grammar
in [docs/spec/j.md](docs/spec/j.md) and every word the compiler knows in
[docs/spec/inventory.md](docs/spec/inventory.md); a test fails when either drifts from the code.
Every significant decision is an ADR in [docs/decisions/](docs/decisions/), with the alternatives
rejected and why.

## What is measured

| | how | the numbers |
|---|---|---|
| **as fast as hand-written code** | seven benchmark programs against hand-written Go, JavaScript, Java, and C compiled by the same compiler, each the same algorithm | generated over hand-written: **1.001** on Go, **0.965** on JavaScript, **1.012** on Java, **0.978** on Windows ([gauntlet-2026-11-16](gauntlet/results/gauntlet-2026-11-16.md)); word frequency on Windows in the language's own map **1.08×**, the generic tally **0.98×** ([zerofill](gauntlet/results/zerofill-2026-12-07.md)) |
| **no integer silently overflows** | an interval analysis against each platform's word; unproven means held as the integer itself, reported, or refused | **8,478 of 8,480** integer operations in the corpus proven, each counted once where the program writes it; the two left are a host map's count |
| **loops stop** | size-change termination | **1,777 of 1,826** loops proven, each once; the rest read input, count through numbers past the word, or shrink a range from both ends, in ways the check does not see |
| **every platform agrees** | 112 test programs built and run on every platform that accepts them, each required to print the same, correct answer | [gauntlet/differential/](gauntlet/differential/) |
| **each rule is tested broken** | a fault is planted in every rule that decides what is legal, and its test must fail | over 600 faults, each named in the result that planted it in in [gauntlet/results/](gauntlet/results/) |
| **nothing drifts by accident** | every emitted file, proof count and error message, on five platform targets, compared with a committed baseline | `go run ./cmd/check` |

**How much of each platform a program can reach**, measured by surveys that read each platform's own
list of functions:

| platform | declarable | callable today |
|---|---:|---:|
| Go's standard library | 88.2% | 61.0% |
| the JDK | 81.6% | 61.0% |
| Win32 | 91.2% | 35.4%, and 30.4% callable *and* linkable; up to 46.2% as structs are declared ([hostpin](gauntlet/results/hostpin-2026-12-01.md)) |

"Declarable" is not "supported". A Go package is supported when every function a program needs is
declared by hand, with its preconditions, and checked against the package's source: 7,378 of the
9,134 names in 161 packages so far ([stdmerge](gauntlet/results/stdmerge-2026-12-22.md)). On Windows,
126 declarations in 19 header modules are written as Microsoft's headers write them and checked
against the SDK's prototypes.

## What is not built yet

- **Most of each standard library** is not declared yet; each package comes in with a program that
  needs it.
- **No recursion**, by design: balanced divide and conquer is a loop over levels, and recursive data
  is a table with positions in it.
- **No concurrency.** A function a platform calls during a call (a predicate, an action) and a window
  procedure are built; a platform's calls on another thread, and a function a platform hands back,
  are not.
- **Windows** cannot yet print floating-point numbers (the fifth benchmark waits on it).
- **The browser** is a target of its own (a page's elements and events by their own names), with
  most of its API still to declare; Android's toolkit is researched, not built.
- **No packaging**: nothing is versioned or released, and there is no package manager.

## Current work

*Updated 2026-12-23.* [docs/assessment-2026-12-22b.md](docs/assessment-2026-12-22b.md) scored the last round and set this plan. Each
earlier plan, and how it ended, is in the assessments in [docs/](docs/). The order is the algebra's dependence: a wrong answer first,
and a program first among the rest.

`lib/grammar`, a parsing expression grammar as a module a program calls, is built; how a notation could become a block of a program
is researched ([literals-research](docs/literals-research.md)); compile-time evaluation over tables, which it waited on, is
built ([closedloop](gauntlet/results/closedloop-2026-12-18.md)), and the form is decided and built: `m.k { text }`, a notation
([notation](gauntlet/results/notation-2026-12-19.md)), k of the module m, and `k { text }` where the file asks, `use m (k)`
([notationname](gauntlet/results/notationname-2026-12-20.md)). `grammar.peg { … }` says where a grammar's text is wrong ([pegplace](gauntlet/results/pegplace-2026-12-19.md)).

The compiler proves that a binary search ends, and a merge sort by widths, a heap's sift, a loop over a large number that halves it, and a
writer that stops when nothing more is written: 1,576 of the corpus's 1,608 loops ([goeson](gauntlet/results/goeson-2026-12-20.md)). The
rest read a file to its end, or wait for messages.

A constant past the machine word is held in the smallest form that holds it and its uses, so one comparison makes no value an integer
of any size ([constrow](gauntlet/results/constrow-2026-12-19.md)).

On Windows the inner loops over integers of any size use the machine's two carry chains where it has them: π's digits take 0.88 times what Go's
`math/big` takes ([rows](gauntlet/results/rows-2026-12-19.md)), and Catalan's numbers 0.91 ([tokenpath](gauntlet/results/tokenpath-2026-12-20.md)).

Go's packages had their program: `sha256sum`, by Go's `crypto/sha256`, equal to Go by hand
([golibsha](gauntlet/results/golibsha-2026-12-18.md)); and `grep`, by `regexp`, level with Go by hand and copying no line ([grep](gauntlet/results/grep-2026-12-20.md));
`shrink`, by `image`, a picture made smaller with every box of pixels proven inside it, which taught the prover that a product grows with its
factor ([shrink](gauntlet/results/shrink-2026-12-20.md)); and `unzip`, by `archive/zip`, which writes nothing outside its folder whatever an archive's names say, and which found two wrong answers of
the compiler, fixed ([unzip](gauntlet/results/unzip-2026-12-20.md)); `jget`, by `encoding/json`, the values a path leads to in a file of any depth, no tree made
([jget](gauntlet/results/jget-2026-12-20.md)); and `byhour`, by `time` and `text/tabwriter`, a log by the hour. Both are level with Go by hand, the second after
the compiler stopped copying a part of a table to make a text of it, and making a map's room for all it may hold ([byhour](gauntlet/results/byhour-2026-12-20.md)).

A number is held by how many of its low bits its readers need, so a generator read `mod 2^32` at its end runs in a machine word, as if cut
every round ([demand](gauntlet/results/demand-2026-12-20.md)); and a function is no longer decided from nothing after each pass, so ten large
programs compile for Windows from cold in 62 s where they took 143 ([heads](gauntlet/results/heads-2026-12-20.md)).

Two more programs on Go's packages: `dups`, the files of a tree that are the same, by `filepath.WalkDir` and `crypto/sha256`, whose walk
writes two tables, which the language now lends together ([dups](gauntlet/results/dups-2026-12-20.md)); and `feed`, each item of an RSS or
Atom feed by `encoding/xml`'s tokens, no tree made ([feed](gauntlet/results/feed-2026-12-21.md)). Both are level with Go by hand.

The analyses' equality is one relation, defined once: the least congruence that the guards over a point imply. Each analysis takes
its part of it, and the intervals' part is now exactly that, checked against the relation computed the plain way
([equality](gauntlet/results/equality-2026-12-21.md)).

A parse now promises what its events are: at most half its table, each at a place in the text, proven of the library once its
loop says so, so a program that reads them tests neither ([parsepromise](gauntlet/results/parsepromise-2026-12-21.md)).

A refusal and a note name a function as the program does: `main`, where they said `gen-main`
([programnames](gauntlet/results/programnames-2026-12-21.md)).

The survey of Go's packages said 27 names stood behind a wall of callbacks not built; read one at a time, 19 did not, and
seven of them are declared, which found four faults of the compiler and its checks ([surveywalls](gauntlet/results/surveywalls-2026-12-21.md)).

Two more programs on Go's packages, each level with Go by hand: `gz`, a stream compressed and expanded by `compress/gzip`, and `tarc`, a
tree written as an archive by `archive/tar` ([gztar](gauntlet/results/gztar-2026-12-21.md)).

A value a host made, given where another type is wanted, is refused where the program gives it, in its words, where the compiler's own
check had failed ([hostmade](gauntlet/results/hostmade-2026-12-21.md)); a function given to a host answers what a call may give, and a
count of one bounds what it writes ([lambdagives](gauntlet/results/lambdagives-2026-12-21.md)).

Go's `log` is declared, its variadic methods checked against Go's own lines, which no variadic method had been, and `flag`'s file
checked at last, which found two claims past Go's word; `urls` resolves references as RFC 3986 says and `lc` counts lines, each level
with Go by hand ([logurls](gauntlet/results/logurls-2026-12-21.md)).

Random programs of Go's calls, put together regardless of type, found three that reached the compiler's own last check unrefused, all
one kind, now refused where the program gives the value; the search is kept as a test ([reach](gauntlet/results/reach-2026-12-21.md)).

Bytes a Go object lends until its next call, `xml.CharData`'s, are read where they lie and refused after that call, the memory model's
windows; the compiler now knows which calls can reach the object they belong to ([conngraph](gauntlet/results/conngraph-2026-12-21.md)).

A wrong answer is fixed: a sum of two equal numbers past the machine word, one of them held only by its low bits, answered 2⁶⁴ more than it is
([residuerelate](gauntlet/results/residuerelate-2026-12-21.md)). A claim compares a decimal with constants exactly, so a loop's invariant over
a price is proven ([logicrat](gauntlet/results/logicrat-2026-12-21.md)).

Go's names: a duration flag, a process's CPU time, an archive written from a folder, `log.Fatal` and `log.Panic`, which never return
([surveyk](gauntlet/results/surveyk-2026-12-21.md), [logfatal](gauntlet/results/logfatal-2026-12-21.md)); and two programs, `mailhdr`, a
message's header in one form by `net/mail` ([mailhdr](gauntlet/results/mailhdr-2026-12-21.md)), and `b32`, base32 as a stream by
`encoding/base32` ([b32](gauntlet/results/b32-2026-12-21.md)).

Base32 is written in the language, and its law, that decoding undoes encoding, is proven of every alphabet; the prover learned three
laws for it, among them that a fact about every element is asked only where a read asks for it ([storechain](gauntlet/results/storechain-2026-12-21.md),
[base32law](gauntlet/results/base32law-2026-12-21.md)). Go's buffered readers lend their lines until the next read, as the language's windows say
([surveyc](gauntlet/results/surveyc-2026-12-21.md)); `totp` makes the code an authenticator shows, and `sig` signs and checks a message by Ed25519
([totp](gauntlet/results/totp-2026-12-21.md)).

The book's findings 342 to 344 are fixed, among them a choice whose unit came first
([unitjoin](gauntlet/results/unitjoin-2026-12-21.md)), and a hash's size is its declaration's claim, so `totp`'s check is a proof
([hashsize](gauntlet/results/hashsize-2026-12-21.md)). `qp` writes and reads quoted-printable by Go's package, and its laws found a
defect of Go's ([qp](gauntlet/results/qp-2026-12-21.md)).

What a call may do with the memory it is given is one signature, read off its declaration, where two parts of the compiler had answered
differently ([signature](gauntlet/results/signature-2026-12-21.md)). What a call or a loop cannot reach is after it
as it was: a packet's length is still known once its body is written after it, and an index outlives what is written beside it
([frame](gauntlet/results/frame-2026-12-22.md)). A function may claim that its answer is new memory, `ensure r ↦ _`, and is refused where its body
says otherwise ([given](gauntlet/results/given-2026-12-22.md)). A refusal names the write or the call that ended what it rested on
([ended](gauntlet/results/ended-2026-12-22.md)). An exported function's claims are always proven, where some false ones had compiled
([exportclaim](gauntlet/results/exportclaim-2026-12-22.md)).

`sort.Ints` now says what sorting is, the same numbers in order, so `postings` writes a sorted list as varints of its gaps with no gap checked
([postings](gauntlet/results/postings-2026-12-22.md)); and the distance between two numbers' digits is a metric of the library, so `near` finds near
duplicates, passing over half the pairs, and proves that it misses none ([nearbits](gauntlet/results/nearbits-2026-12-22.md)).

Next:

1. A large program's compile ([modular-research](docs/modular-research.md)): a function is proven once, and a proof is kept from one compile to the next ([verdict](gauntlet/results/verdict-2026-12-23.md)); a program of 2,709 lines from outside compiles in 700 MB where it took 2 GB ([ownkit](gauntlet/results/ownkit-2026-12-23.md)); left, its time, 24 s.
2. A function the host keeps after the call: a web server that counts its visits is built ([sharedcell](gauntlet/results/sharedcell-2026-12-23.md)), and `oro check` says where the order of the calls can change what a program answers ([orderreport](gauntlet/results/orderreport-2026-12-23.md)); then concurrency.
3. The slow tests that are left.

Then concurrency, whose meaning is decided and nothing of it built: a program is processes that send each other messages, one may die and the others go on, and a program says nothing of threads, sizes or copies ([ADR 0270](docs/decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md)).

Done in this plan: a definition proven once is believed at its calls, and what a statement does is found once, so `weblog`, a reader of web servers' logs and the largest program yet, 307 lines on 25 modules, compiles where its compile did not end
([sharedproof](gauntlet/results/sharedproof-2026-12-23.md)), and one that says nothing of its parameters is proven once too, over all that its calls give it, so `weblog` takes 7 s from cold where it took 12 ([callhull](gauntlet/results/callhull-2026-12-23.md));
the language has six words fewer: a proof is a function that answers `()`, and `inout` is the one mode of a place lent, a number or a table ([words](gauntlet/results/words-2026-12-23.md)); a table put in a `var` and written there is copied at the first write ([valuestore](gauntlet/results/valuestore-2026-12-23.md)); strings are in an order proven on every platform; a compile reads the part of Go's library its program names, so a small program takes 0.26 s where it took 0.42 ([loadpart](gauntlet/results/loadpart-2026-12-22.md)), and a long function's compile no longer grows with the square of its length
([bigcompile](gauntlet/results/bigcompile-2026-12-22.md)); three wrong answers, a table's rule or a call that read an object after it had changed ([ruleobject](gauntlet/results/ruleobject-2026-12-22.md)); a program with a window opens no console beside it, and `Timer`, `Ticker` and a context can be waited
for: `every` runs a command again and again without asking the time, `pace` copies lines at a rate ([waits](gauntlet/results/waits-2026-12-22.md)); and two types of a host in one choice, loop or table are held as what both are, so `enc` picks its encoder by name ([hostjoin](gauntlet/results/hostjoin-2026-12-22.md)); a function Go keeps and calls later, so `older` has a flag of its own kind, `-than 2w3d` ([gokept](gauntlet/results/gokept-2026-12-22.md)).

Done in the plan that ended: the slowest of the compiler's tests made shorter, each checking what it checked ([slowtests](gauntlet/results/slowtests-2026-12-22.md)); a table asked for in two forms, refused by saying who asks
for each ([twoways](gauntlet/results/twoways-2026-12-22.md)); what a definition promises, known where a claim applies it ([defpromise](gauntlet/results/defpromise-2026-12-22.md)); a failure kept in a variable, a pair or a table, which has to be looked at
([heldfailure](gauntlet/results/heldfailure-2026-12-22.md)); a table's rule that prints, once and in order ([ruleeffect](gauntlet/results/ruleeffect-2026-12-22.md)); and the clipboard on Windows: memory lent until a named call, built: `paste` prints the clipboard's text, and a lock read after it is given up, or never given up, is refused ([lock](gauntlet/results/lock-2026-12-22.md)). Sets
defined by induction, such as a list held in a table, were researched ([induction-research](docs/induction-research.md)) and are not taken up.

Most of Go's standard library is declared, 161 packages, by eight workers at once, each package with a program compared with the same program in Go: a TLS client and server, a certificate maker, Go's own
documentation and type checker, a web server, a reader of executables. It found six wrong answers of the compiler, all fixed, four of them one mistake: a fact about an object kept after the object changed
([stdmerge](gauntlet/results/stdmerge-2026-12-22.md)). What is not declared is mostly a function the host keeps after the call, which the language has no way to give yet.

## Try it

You need Go 1.26 or newer, and then one command installs the language:

```bash
go install github.com/hamzamez/oroboros/cmd/oro@latest
```

(In a clone, `go install ./cmd/oro` or `make install` installs yours. If `oro` is not found afterwards, Go's `bin` folder is not on
your `PATH`: it is `bin` under what `go env GOPATH` says.) It is one file, the library and the targets inside it, and works in any folder. Write this as `hello.oro`:

```oro
use io

export fn main() {
    io.print_line("hello from oroboros")
}
```

```bash
oro run hello.oro                              # build it and run it
oro build hello.oro                            # or keep the program
oro gen hello.oro                              # the Go it becomes; -target=browser, java or windows for another
oro check -target=all hello.oro                # which platforms accept it, why the others refuse, and what is proven
oro stage hello.oro                            # what is left once all that is known is computed, as the language
oro env                                        # which platforms' tools are found
oro help build                                 # what a command takes
```

Programs for Go need nothing more. For the others:
- **the browser**: nothing to build; Node, where `oro run` is to run one;
- **the JVM**: a JDK (17 or newer), and for Android the SDK's `d8` and an emulator or a device;
- **Windows**: LLVM alone (`clang`, `lld-link` and `llvm-dlltool`, checked with 23.1): the import
  libraries are made from the program's own declarations, so neither Visual Studio nor the Windows
  SDK is needed.

In a clone there is more to run:

```bash
oro run examples/hello.oro
oro run -target=windows examples/big/stein.oro               # Stein's gcd over Fibonacci numbers
oro build -target=browser -o counter.mjs examples/page/counter.oro   # then open examples/page/counter.html
oro stage examples/native/dot.oro                            # a dot product, staged to one loop
go run docs/book/check.go docs/book/12-records.md            # re-run one chapter's examples
go run ./cmd/check                                           # every check
```

## Where things are

| | |
|---|---|
| [docs/book/](docs/book/) | the book's sources ([the site](https://hamzamez.github.io/Oroboros/)) |
| [docs/spec/](docs/spec/) | the specifications: [state.md](docs/spec/state.md) first, then [j.md](docs/spec/j.md) and [eval.md](docs/spec/eval.md) |
| [docs/decisions/](docs/decisions/) | every significant decision, with what was rejected and why |
| [examples/](examples/) | programs: files and text ([io/](examples/io/), [os/](examples/os/)), big integers ([big/](examples/big/)), maps ([map/](examples/map/)), proofs ([logic/](examples/logic/)), the benchmarks' sources ([native/](examples/native/)) |
| [core/](core/) | the reader, the abstract syntax, desugaring and module loading |
| [eval/](eval/) | the evaluator, which is the compiler: staging, claims, places, entry points |
| [ir/](ir/) | the IR, the analyses that decide what is legal, the representation choices, and the four printers |
| [presburger/](presburger/) | the Omega test, the claims' decision procedure |
| [emit/](emit/) | the target loader and the libraries the compiler writes in the language |
| [targets/](targets/) | what each platform provides, as declarations and never as compiler code |
| [lib/](lib/) | portable modules such as `os` and `io`, and each platform's implementation of them |
| [gauntlet/](gauntlet/) | hand-written references, benchmarks, the differential suite, and [results/](gauntlet/results/) |

## How it is built

- **Derive, then build.** A construct starts from what it *is*, its algebra and its laws, with the
  literature that answered it; then it is specified for every platform, and only then written.
- **Programs first.** A construct or an analysis goes in when a program needs it, and the growth of
  the compiler against the code written in the language is measured every round.
- **Measure, don't assert.** Every performance claim is measured against hand-written code of the
  same algorithm, with the form expected to lose measured too. Unmeasured claims here have been
  wrong about half the time.
- **One structure, read by everything.** After staging a program is a structured SSA IR, which
  every analysis reads and every printer prints, and whose text is checked to reprint byte for byte.

## The name

The serpent eating its own tail: the intended end is a compiler written in its own language.

## License

The repository is under the [MIT license](LICENSE). What the compiler writes for your program is yours: code of
this repository that it places in a program's output may be used and distributed without the license's notice, by
[LICENSE-OUTPUT.md](LICENSE-OUTPUT.md). TinyRetroPad's translation, a text editor for Windows under the Apache License 2.0,
has [a repository of its own](https://github.com/hamzamez/tinyretropad).
