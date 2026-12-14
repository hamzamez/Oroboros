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

## The book

The language is taught in **[a book](https://hamzamez.github.io/Oroboros/)** (its sources are
[docs/book/](docs/book/)), one idea at a time: each chapter uses only what came before it, shows a
program refused before the one that works, and leans on examples, edge cases included. Every
example in it, 1,713 blocks across 25 chapters, is compiled and run by the check, and a chapter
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
| | **V. Hosts** | |
| 20 | [Targets](docs/book/20-targets.md) | declaring a platform's function, a function the platform calls, portability computed |
| 21 | [Calling C](docs/book/21-c.md) | a C function by its prototype; structs are records; a window procedure |
| | **VI. Whole programs** | |
| 22 | [A whole program](docs/book/22-whole.md) | one real program, read from its first line to its last |
| 23 | [Counting words](docs/book/23-words.md) | a program that collects: a map and a sort |
| 24 | [A text editor](docs/book/24-window.md) | a program that waits: a window, its messages and what it remembers |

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
| **no integer silently overflows** | an interval analysis against each platform's word; unproven means held as the integer itself, reported, or refused | **5,034 of 5,036** integer operations in the corpus proven, each counted once where the program writes it; the two left are a host map's count |
| **loops stop** | size-change termination | **1,178 of 1,258** loops proven, each once; the rest read input, count through numbers past the word, or shrink a range from both ends, in ways the check does not see |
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
declared by hand, with its preconditions, and checked against the package's source: 1,654 of the
1,983 names in 52 packages so far ([golibseq](gauntlet/results/golibseq-2026-11-29.md)). On Windows,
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
- **Windows** cannot yet print floating-point numbers (the fifth benchmark waits on it), and a
  dialog is written as bytes; a dialog as a value is decided and next.
- **The browser** is a target of its own (a page's elements and events by their own names), with
  most of its API still to declare; Android's toolkit is researched, not built.
- **No packaging and no editor support.**

## Current work

*Updated 2026-12-12.* The plan set after
[gauntlet/results/oldway-2026-12-10.md](gauntlet/results/oldway-2026-12-10.md), which asked what is still done the old way,
and [docs/targetlang-research.md](docs/targetlang-research.md), which asked what part of the language runs in a target file
(hamza, 2026-12-10); scored at [docs/assessment-2026-12-12.md](docs/assessment-2026-12-12.md). Each earlier plan, and how it
ended, is in the assessments in [docs/](docs/). The order is the algebra's dependence: a wrong answer would go first.

1. ~~What describes deleted machinery, made true or removed; a path no compile reaches deleted.~~ Done but four planted faults,
   one law of a kept call's class, owed a program or a proof each.
2. ~~The front end on the trees~~: resolution there, and every refusal of the evaluator with its line, done; the evaluator
   reads the trees only when the encodings are decided to change.
3. A target file as the language's static level, run as phase 0, its value the model ([ADR 0220](docs/decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md)):
   formers, the loader's checks of meaning witnessed, and the old notation's datums read once into their trees, form by form; a
   little remains (the host declaration's second half, the model's own words), done where the code reaches it.
   A library fragment is a module of its target and calls its target's declared API
   ([ADR 0221](docs/decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md)), checked against the host: done for the
   JVM's print, files and errors and JavaScript's console. Node, no target a program ships to, is archived
   ([ADR 0223](docs/decisions/0223-node-is-archived-and-runs-the-browsers-output-as-an-engine.md)); plain Java follows for Android's.
4. ~~The compiler's embedded libraries moved into the targets that use them~~ done 2026-12-11: fixed limbs and the double
   word in a layer of theories every target glues, K(ℕ\*) in the LLVM layer, each one's parameter the target's own definitions.
5. ~~Every declared target brought to the new state of the language~~ done 2026-12-12: Go, the browser and Windows state which of
   their operations realizes each of the language's, and one rule chooses among several (the JVM's target is to be archived for
   Android's). On the way, a wrong answer on JavaScript, found and fixed, and random programs of the integers' operations since,
   checked against exact integers.
6. ~~The integer representations stated as each target's data~~ done 2026-12-12 ([ADR 0226](docs/decisions/0226-a-target-states-its-residues-its-shift-and-its-equalities.md)):
   nothing a target computes with is found by the spelling of its name.
7. ~~The specification in J~~ done 2026-12-12: every example of `docs/spec`'s live documents read by the compiler, and compiled where it is a
   program. Writing them found two wrong programs, fixed ([sumclaims](gauntlet/results/sumclaims-2026-12-12.md)).

Next, set 2026-12-12, in the order each rests on the one before, each with the program that needs it written first:

1. ~~A set described by a condition (`set { x ∈ S : φ }`) inside a tuple, a record, a variant or a table~~ done 2026-12-12
   ([ADR 0228](docs/decisions/0228-a-separation-inside-a-former-is-its-predicate-lifted.md)): `examples/table/sudoku.oro`, a board of 81 cells or none.
2. ~~A set made by a formula, `set { e : x ∈ S }`~~ done 2026-12-12 ([ADR 0229](docs/decisions/0229-a-replacement-is-a-separation-of-the-least-set-that-holds-its-image.md)):
   `examples/num/cash.oro`, a total paid in coins with nothing left over, proven.
3. ~~`spec` and `lemma`, proofs by induction~~ done 2026-12-12 ([ADR 0230](docs/decisions/0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md)):
   `examples/logic/sum.oro`, and `examples/logic/horner.oro`, Horner's rule proven the value of the polynomial's powers.
4. ~~The sort's guarantee, its comparison's laws proven~~ done 2026-12-12 ([ADR 0231](docs/decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md)):
   `sort.by` promises its result in order and asks that the comparison be one, `freq`'s words included; `examples/logic/lookup.oro`.
5. ~~Claims the compiler cannot prove, checked while the program runs, with `-checked`~~ done 2026-12-12
   ([ADR 0232](docs/decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)): `examples/table/certified.oro`, a sudoku whose answer is checked where it is given.
6. ~~A pointer Windows keeps: TinyRetroPad's find and replace~~ was already done, 2026-11-30.

The Go packages go on between them, each by a program that states the package's algebra as laws against Go.

**Finished 2026-12-12**, and scored in the same assessment. Next, from its §5:

1. ~~What the compiler believes of code that is never run~~ done 2026-12-12 ([result](gauntlet/results/unrun-2026-12-12.md)): a proof with an endless loop proved anything, and is refused.
2. ~~The list of what is not built, checked by programs, so that it cannot go stale~~ done 2026-12-12 ([result](gauntlet/results/notbuilt-2026-12-12.md)).
3. ~~On Windows, a table of integers of any size, as on the other targets~~ done 2026-12-12 ([result](gauntlet/results/numerals-2026-12-12.md)): the numbers of partitions, `examples/big/partitions.oro`.
4. ~~A sort that promises its result holds the same elements~~ done 2026-12-13 ([ADR 0233](docs/decisions/0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md)): `examples/logic/anagram.oro`.
5. ~~Clearer facts in a refusal~~ done 2026-12-12.
6. ~~A test of an integer of any size makes it a machine word in the arm it guards~~ done 2026-12-13 ([ADR 0234](docs/decisions/0234-a-test-narrows-how-a-value-is-held.md)): `examples/map/hailstone.oro`.
7. More Go packages.

**Next, set 2026-12-13**, each by a famous program:

1. ~~An integer's text by a name of its own, `int.decimal`, and prices of any size~~ done 2026-12-13 ([ADR 0235](docs/decisions/0235-decimal-is-the-integers-own-function-by-its-path.md)).
2. ~~On Windows, a text built piece by piece in a loop is freed as it goes~~ done 2026-12-13 ([result](gauntlet/results/textloop-2026-12-13.md)).
3. ~~A sort that keeps equal elements in order: radix sort, as punched-card machines did it~~ done 2026-12-13 ([ADR 0236](docs/decisions/0236-a-stable-sort-is-a-sort-of-the-positions.md)): `examples/logic/cards.oro`.
4. ~~An assessment~~ done 2026-12-13 ([assessment](docs/assessment-2026-12-13.md)), from which the rest:
5. ~~The sieve of Eratosthenes, proven: what is left is prime, and no prime is missing~~ done 2026-12-13 ([result](gauntlet/results/sieve-2026-12-13.md)).
   With it, tables made by a rule are fully known to the prover, and the check now asks it 150 random false claims a run ([result](gauntlet/results/rules-2026-12-13.md)).
6. ~~On Go, loops over integers of any size as fast as by hand: the digits of π~~ done 2026-12-13 ([ADR 0238](docs/decisions/0238-a-loops-integers-live-in-objects-that-go-round-with-it.md)): `examples/big/pidigits.oro`.

**Now, set 2026-12-13.** Five false claims were found accepted in two days, and a few correct programs refused, all for one reason: something the compiler knows is thrown away and worked out again elsewhere. So:

1. What the compiler knows is carried in place of being worked out again, decided 2026-12-14 ([ADR 0239](docs/decisions/0239-what-is-known-is-carried-and-a-fit-is-owed-where-a-value-is-read.md)) after a study, in seven steps. Six are done 2026-12-14
   ([law](gauntlet/results/law-2026-12-14.md), [fits](gauntlet/results/fits-2026-12-14.md), [names](gauntlet/results/names-2026-12-14.md)): tests that rewriting a program without changing its meaning does not change whether it is accepted; the prover asked whether an operation fits its word; and the proof owed where a value is used, so
   `x * y - x * y + 1` is four machine operations. They found a memory fault on Windows, false claims the compiler accepted and a wrong answer ([reached](gauntlet/results/reached-2026-12-14.md), [holds](gauntlet/results/holds-2026-12-14.md), [laws](gauntlet/results/laws-2026-12-14.md), [claims](gauntlet/results/claims-2026-12-14.md)), all fixed, and made one wrong answer of their own ([modes](gauntlet/results/modes-2026-12-14.md)), fixed the same day. And the prover has a small core, in which a fact cannot be written without saying where it holds ([core](gauntlet/results/core-2026-12-14.md)). Next, the evidence for each proof in the compiler's own text, read by a checker of its own.
2. The digits of π on Windows, where integers of any size are still slower than Go's.
3. A map holding integers of any size: Catalan's numbers.
4. A refusal that says no sooner, by finding the case that breaks the claim.
5. More Go packages, between.

## Try it

You need Go 1.26 or newer. For the other platforms:
- Node, which runs the JavaScript output in the tests;
- a JDK (17 or newer), and for Android the SDK's `d8` and an emulator or a device;
- for Windows, LLVM alone (`clang`, `lld-link` and `llvm-dlltool`, checked with 23.1): the import
  libraries are made from the program's own declarations, so neither Visual Studio nor the Windows
  SDK is needed.

Commands are one per line and a built program is named `.exe`, so they run unchanged in bash, zsh
and PowerShell. (Windows runs nothing without the extension; Linux and macOS do not mind it.)

```bash
go run ./cmd/build -target=go -o hello.exe examples/hello.oro
./hello.exe
```

```
hello from oroboros
42
```

```bash
go run ./cmd/build -target=windows -o stein.exe examples/big/stein.oro   # Stein's gcd over Fibonacci numbers
go run ./cmd/build -target=browser -o counter.mjs examples/page/counter.oro   # then open examples/page/counter.html
go run ./cmd/portable examples/io/wc.oro       # which platforms accept a program, and why the others refuse
go run ./cmd/oro -target=go examples/native/dot.oro   # what a program is staged to, read back as the language
go run docs/book/check.go docs/book/12-records.md     # re-run one chapter's examples
go run ./cmd/check                             # every check
```

## Where things are

| | |
|---|---|
| [docs/book/](docs/book/) | the book's sources ([the site](https://hamzamez.github.io/Oroboros/)) |
| [docs/spec/](docs/spec/) | the specifications: [state.md](docs/spec/state.md) first, then [j.md](docs/spec/j.md) and [eval.md](docs/spec/eval.md) |
| [docs/decisions/](docs/decisions/) | every significant decision, with what was rejected and why |
| [examples/](examples/) | programs: files and text ([io/](examples/io/), [os/](examples/os/)), big integers ([big/](examples/big/)), maps ([map/](examples/map/)), proofs ([logic/](examples/logic/)), a text editor ([trp/](examples/trp/)), the benchmarks' sources ([native/](examples/native/)) |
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
