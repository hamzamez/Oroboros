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
example in it, 2,222 blocks across 29 chapters, is compiled and run by the check, and a chapter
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
| | **VII. Many at once** | |
| 26 | [Processes](docs/book/26-processes.md) | many things at once: each with what is its own, talking by messages; a crash that others are told of |
| | **VIII. Whole programs** | |
| 27 | [A ledger](docs/book/27-whole.md) | one real program read line by line |
| 28 | [Counting words](docs/book/28-words.md) | a program that collects: a map, a sort, and an argument from 1986 |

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
| **no integer silently overflows** | an interval analysis against each platform's word; unproven means held as the integer itself, reported, or refused | **12,100 of 12,102** integer operations in the corpus proven, each counted once where the program writes it; the two left are a host map's count |
| **loops stop** | size-change termination | **2,948 of 3,030** loops proven, each once; the rest read input, count through numbers past the word, or shrink a range from both ends, in ways the check does not see |
| **every platform agrees** | 127 test programs built and run on every platform that accepts them, each required to print the same, correct answer | [gauntlet/differential/](gauntlet/differential/) |
| **each rule is tested broken** | a fault is planted in every rule that decides what is legal, and its test must fail | over 600 faults, each named in the result that planted it in in [gauntlet/results/](gauntlet/results/) |
| **nothing drifts by accident** | every emitted file, proof count and error message, on five platform targets, compared with a committed baseline | `go run ./cmd/check` |

**How much of each platform a program can reach**, measured by surveys that read each platform's own
list of functions:

| platform | declarable | callable today |
|---|---:|---:|
| Go's standard library | 88.2% | 61.0% |
| the JDK | 81.6% | 61.0% |
| Win32 | 91.2% | 43.3%, and 37.5% callable *and* linkable; up to 47.9% as structs are declared ([hostpin](gauntlet/results/hostpin-2026-12-01.md)) |

"Declarable" is not "supported". A Go package is supported when every function a program needs is
declared by hand, with its preconditions, and checked against the package's source: 9,305 of the
9,439 names in 171 packages so far ([golib3](gauntlet/results/golib3-refl-2026-12-23.md)). On Windows,
131 declarations are written by hand and 6,447 drafted from the SDK's headers, each checked
against its prototype ([winthree](gauntlet/results/winthree-2026-12-24.md)).

## What is not built yet

- **The rest of Windows' libraries**: what takes a COM object, a function Windows keeps, or text in UTF-16.
- **No recursion**, by design: balanced divide and conquer is a loop over levels, and recursive data
  is a table with positions in it.
- **Processes between threads.** A program is processes that send each other messages, on one thread; on Go, `go f()` and
  Go's channels run on as many as Go gives them.
- **Android's toolkit** is researched, not built.
- **No packaging**: nothing is versioned or released, and there is no package manager.

## Current work

*Updated 2026-12-24.* [docs/assessment-2026-12-24b.md](docs/assessment-2026-12-24b.md) scored the last round and kept this plan. Each
earlier plan, and how it ended, is in the assessments in [docs/](docs/). The order is dependence's: a wrong answer first.

The plan is **concurrency**, and it runs: a program is processes that send each other messages; one may die and the others go on; and a
program says nothing of threads, sizes or copies ([ADR 0270](docs/decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md)).

1. **Processes** are built on every platform ([processes](gauntlet/results/processes-2026-12-24.md)): `start`, `send`, `receive`, an address and
   `watch`; a supervisor and a clock in the library; and Go's own `go f()`, channels and `select` in Go's layer. Left: measuring them against
   programs written by hand, Erlang and [Tokio](gauntlet/results/conc-tokio-2026-12-23.md).
2. **The browser as its readers want it**, from a review by the book's author: one declaration where the web's standard has one function,
   its options written as a record ([dictionaries](gauntlet/results/dictionaries-2026-12-24.md)). Left: saying of each function whether it may throw.
3. **The Go target's review**, by the same reader, is answered ([gostyle](gauntlet/results/gostyle-2026-12-24.md)), and what 6,052 declarations
   say of Go's functions is asked of those functions in each check ([ensured](gauntlet/results/ensured-2026-12-24.md)).
4. **Methods a platform calls on the program's own value**: a reader, a writer, a flag, or something Go sorts or keeps as a heap, may be yours
   ([objects](gauntlet/results/objects-2026-12-24.md)). Left: a logger's handler, and Windows' COM.
5. **A platform's own files read as the language's trees** ([targettrees](gauntlet/results/targettrees-2026-12-24.md)). Left: names resolved in one way.
6. **The platforms' libraries whole**. Go's is at 9,305 of 9,439 names, the browser's is done, and Windows' has 6,447 functions of the SDK's headers.
7. **The book's findings** as they come. A program's mistakes are told all at once ([others](gauntlet/results/others-2026-12-23.md)).

One item is done: a value of the wrong set is refused wherever a program puts it, asked of 1,501 programs, every place by every
kind of value. The search found a wrong answer and a compile without end ([onekind](gauntlet/results/onekind-2026-12-23.md)).

The round that ended made large programs compile: a tool of 2,709 lines in 18 to 20 s where it took 31
([ownkit](gauntlet/results/ownkit-2026-12-23.md)), and `weblog`, a reader of web servers' logs and the largest program here, in 7
where it did not end ([callhull](gauntlet/results/callhull-2026-12-23.md)). A function Go keeps and calls later is built, so a web
server counts its visits in a variable its handlers share ([sharedcell](gauntlet/results/sharedcell-2026-12-23.md)); the language has
six words fewer ([words](gauntlet/results/words-2026-12-23.md)); every refusal says its line
([refusalline](gauntlet/results/refusalline-2026-12-23.md)); and a loop may go on with a part of its table, nothing copied
([arms](gauntlet/results/arms-2026-12-23.md)).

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
