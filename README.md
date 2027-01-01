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
| | **V. Sets, languages and machines** | |
| 21 | [A function for every set](docs/book/21-every-set.md) | `case S`, an arm for each way a set is made; a text of any value, written once |
| 22 | [Notations](docs/book/22-notations.md) | a keyword and a block of text, computed while compiling; `text`, a fault at its line and column, a grammar |
| 23 | [State machines](docs/book/23-machines.md) | a state and a step; a claim every step keeps; not stuck; one machine for another; every state searched, while compiling |
| | **VI. Hosts** | |
| 24 | [Targets](docs/book/24-targets.md) | host modules, writing a declaration, a function the host calls, portability computed |
| 25 | [A target of your own](docs/book/25-printer.md) | a target's file names its printer, a program in the language |
| 26 | [Memory](docs/book/26-memory.md) | who may write a table, until when it may be read, when it is given back; a host's window, a buffer handed on, and reading `↦` |
| 27 | [Calling C](docs/book/27-c.md) | a C function by its prototype; structs are records; a window procedure; an export as a C function |
| | **VII. Many at once** | |
| 28 | [Processes](docs/book/28-processes.md) | many things at once: each with what is its own, talking by messages; a crash that others are told of |
| | **VIII. Whole programs** | |
| 29 | [A ledger](docs/book/29-whole.md) | one real program read line by line |
| 30 | [Counting words](docs/book/30-words.md) | a program that collects: a map, a sort, and an argument from 1986 |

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
| **as fast as hand-written code** | seven benchmark programs against hand-written Go, JavaScript, Java, and C compiled by the same compiler, each the same algorithm | generated over hand-written: **1.007** on Go, **0.981** on JavaScript, **1.004** on Java, **0.998** on Windows ([gauntlet-2026-12-31](gauntlet/results/gauntlet-2026-12-31.md)); word frequency on Windows in the language's own map **1.08×**, the generic tally **0.98×** ([zerofill](gauntlet/results/zerofill-2026-12-07.md)) |
| **no integer silently overflows** | an interval analysis against each platform's word; unproven means held as the integer itself, reported, or refused | **33,268 of 33,270** integer operations in the corpus proven, each counted once where the program writes it; the two left are a host map's count |
| **loops stop** | size-change termination, and then the prover | **11,061 of 11,253** loops proven; the rest read input until it is over, run a machine that may not stop (a grammar, a Prolog program), or step to a place that a function gives without saying that it is farther on |
| **every platform agrees** | 131 test programs built and run on every platform that accepts them, each required to print the same, correct answer | [gauntlet/differential/](gauntlet/differential/) |
| **each rule is tested broken** | a fault is planted in every rule that decides what is legal, and its test must fail | over 2,000 faults, each named in the result that planted it in [gauntlet/results/](gauntlet/results/) |
| **nothing drifts by accident** | every emitted file, proof count and error message, on five platform targets, compared with a committed baseline | `go run ./cmd/check` |

**How much of each platform a program can reach**, measured by surveys that read each platform's own
list of functions:

| platform | declarable | callable today |
|---|---:|---:|
| Go's standard library | 88.2% | 61.0% |
| the JDK | 81.6% | 61.0% |
| Win32 | 91.2% | 45.1%, and 39.1% callable *and* linkable; up to 48.5% as structs are declared ([hostpin](gauntlet/results/hostpin-2026-12-01.md)) |

"Declarable" is not "supported". A Go package is supported when every function a program needs is
declared by hand, with its preconditions, and checked against the package's source: 9,307 of the
9,439 names in 171 packages so far ([golib3](gauntlet/results/golib3-refl-2026-12-23.md)). On Windows,
292 declarations are written by hand and 8,388 drafted from the SDK's headers, each checked
against its prototype ([winfive](gauntlet/results/winfive-2026-12-26.md)).

## What is not built yet

- **The rest of Windows' libraries**, and a function that Windows runs on a thread of its own.
- **No recursion**, by design: balanced divide and conquer is a loop over levels, and recursive data
  is a table with positions in it.
- **Processes between threads.** A program is processes that send each other messages, on one thread; on Go, `go f()` and
  Go's channels run on as many as Go gives them.
- **Android's toolkit** is researched, not built.
- **No packaging**: nothing is versioned or released, and there is no package manager.

## Current work

*Updated 2027-01-01.* [docs/assessment-2027-01-01b.md](docs/assessment-2027-01-01b.md) scored the last round, and [an earlier one](docs/assessment-2026-12-28.md) set this plan. Each
earlier plan, and how it ended, is in the assessments in [docs/](docs/). The order is dependence's: a wrong answer first.

The plan is **the middle of the compiler, made one design, and the library on top of it**. A thing that changes has a new name at each change now, as
a variable has already, and the order of reads and writes, where a copy is needed and when memory is given back are being read off the names, one old
rule after another ([states](gauntlet/results/states-2026-12-25.md)).

1. **The check asks less** ([how it works](docs/architecture/check.md)): a change is merged on the tests it can reach, and the rest run at night ([short](gauntlet/results/short-2026-12-28.md)). A run that is stopped goes on where it was, and six tests
   that spent 1,772 seconds now spend 291 ([testroom](gauntlet/results/testroom-2026-12-28.md)).
2. **Who owns a thing** is to be asked in one place, for memory, an object and a C struct alike ([ownership](docs/ownership-research.md)). Built of it:
   Windows' objects, COM's, which the compiler gives back when their last use is over, and a picture's struct that owns what its number names.
3. **A definition is decided once**, however often it is used, which is the speed of compiling a large program
   ([modular](docs/modular-research.md)). Its first parts are built: `freq` compiles after an edit in 4 seconds and not 12, and a program over the library's Prolog in 25 and not 103;
   and a large program has each definition's body once, so a tool of 2,700 lines is 272 KB of Go and not 941, which Go builds in 0.8 seconds and not 4.6
   ([closed](gauntlet/results/closed-2026-12-27.md)), and the same on Windows ([closedwin](gauntlet/results/closedwin-2026-12-27.md)).
   And a claim is run before its proof is sought: a wrong century in the calendar is refused in 4 seconds, with a moment it is wrong at, where it took 77 ([runfalse](gauntlet/results/runfalse-2026-12-29.md)).
   What a loop does is worked out from one of its turns and its guard, where the compiler tried each number beside it, so a loop may step by three ([guardbounds](gauntlet/results/guardbounds-2026-12-30.md)).
   With `-draft` a program still being written is run before all of it is proven: what is not proven is checked while it runs, and what no run can check is named ([draft](gauntlet/results/draft-2026-12-30.md)).
4. **The standard library** ([ADR 0297](docs/decisions/0297-the-librarys-design.md)), each module with a program that needed it: a module has a bare name, `use fold`, once two programs have used it, and stands in `lib/next` until then. Sums, heaps, relations, graphs, grammars, Prolog, files, servers, matrices. A list or a
   sort takes any set now and proves its claims for it ([setfamily](gauntlet/results/setfamily-2026-12-29.md)). There is a list made by `cons`, as Lisp has it, with no memory asked of the machine for each pair ([conslist](gauntlet/results/conslist-2026-12-29.md)). A function may be written by the ways a set is made, so any value has a text, and any set, variants too, is read from JSON and written to it, from the library alone ([setcase](gauntlet/results/setcase-2026-12-29.md), [jsonvariants](gauntlet/results/jsonvariants-2026-12-30.md)).
   A table may hold numbers with a point, so a sheet of prices is read as records and added up exactly ([numbertable](gauntlet/results/numbertable-2026-12-29.md)).
   **A target can be made without touching the compiler**: a file that says what the host has, and a printer written in the language ([ADR 0315](docs/decisions/0315-a-target-names-its-own-printer.md)).
5. **Beside it**: the platforms' libraries, of which Go's is at 9,307 of 9,439 names, the browser's is done and Windows' has 8,388 functions drafted and 292 by hand, and of DirectX a triangle by Direct3D 11 ([d3d11](gauntlet/results/d3d11-2027-01-01.md)) and a line of text by Direct2D ([d2d](gauntlet/results/d2d-2027-01-01.md)), each drawn with no window and read back. A table of numbers or of points is given to a C function as it stands, and one C fills is checked once
   ([ctables](gauntlet/results/ctables-2026-12-31.md)); and the
   [book](docs/book/README.md)'s findings as they come.

The latest batch: a function that the host keeps may hold a table on every target, a count for each button or a list of names ([kepttable](gauntlet/results/kepttable-2027-01-01.md)). A table's length is known after a loop, so growth that cannot happen is not written out, and an index that is never reached is no error
([storedlen](gauntlet/results/storedlen-2027-01-01.md)). Three wrong answers are closed: a store whose right side changes the table it stores into ([storeplace](gauntlet/results/storeplace-2027-01-01.md)), a table inside a record given to C ([fieldtable](gauntlet/results/fieldtable-2027-01-01.md)), and a proof taken from another library of the same name ([libroots](gauntlet/results/libroots-2027-01-01.md)).

Before it, a grammar looks one byte ahead, so reading records from JSON takes 2.8 ms where it took 3.6, on Go, where `encoding/json` takes 1.8 ([ahead](gauntlet/results/ahead-2027-01-01.md)); and whether a loop ends is tried in a run before it is proven, which halves the first compile of some programs
([runends](gauntlet/results/runends-2027-01-01.md)). Who still has a thing once a call is over is one rule now, which found two programs accepted that were wrong ([fate](gauntlet/results/fate-2027-01-01.md)). The library's `web` is named `http`. Android is to get its class files from a printer written in the language ([ADR 0330](docs/decisions/0330-android-gets-class-files-from-a-printer-in-the-language.md)).

Before it, a loop is proven to end by what the program says of it and not by its bounds alone: Euclid's gcd, the inverse modulo n, the whole root and Stein's gcd ([ends](gauntlet/results/ends-2027-01-01.md), [ADR 0329](docs/decisions/0329-a-loops-end-is-a-claim.md)).

And Windows. A pen, a brush or a font that a program makes is deleted by it, once, or the program is refused, as a file left open is ([drawdelete](gauntlet/results/drawdelete-2027-01-01.md)). A C function may fill a table of records, points or colors, which the program then reads as its own, and 19 functions of Windows are declared so
([crows](gauntlet/results/crows-2027-01-01.md)). Two wrong answers on Windows are closed: a length read of a table already given back ([outlinedlen](gauntlet/results/outlinedlen-2027-01-01.md)), and a number cut to C's `float` in silence. A loop that has just answered its own first question goes straight to the answer, a tenth off the time of the library's parser
([thread](gauntlet/results/thread-2027-01-01.md)); and on Go a copy of a table is one operation, by which the library's count of ways is faster than by hand ([copyfree](gauntlet/results/copyfree-2027-01-01.md)).

Before it, the library's twenty-three measured modules were brought to 0.956 of the time of the same algorithms by hand on Go, and 0.936 of C's on Windows, by the geometric mean ([library-byhand](gauntlet/results/library-byhand-2026-12-31.md)). The braces of a rounding may hold a loop's jump, `round(F64) { again(i + 1, s * 0.5 + 1) }`
([ADR 0328](docs/decisions/0328-a-roundings-braces-in-a-tail-may-jump.md)).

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
