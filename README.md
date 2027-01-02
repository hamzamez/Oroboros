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
example in it, 2,886 blocks across 83 files, is compiled and run by the check, and a chapter
that stops saying what the compiler gives fails it.

| | chapter | the one idea |
|---|---|---|
| 0 | [From a file to a program](docs/book/compiling.md) | the tools, the five commands, the seven stages as a list, the targets, working outside the repository |
| 1 | [A tour](docs/book/tour.md) | the map |
| | **1. Writing programs** | |
| 2 | [Functions and names](docs/book/functions.md) | a function, a call, a block, a definition; a file's definitions are a set; no function calls itself |
| 3 | [Doing things in order](docs/book/order.md) | an effect; a statement; once, where it is written, left to right, on every target |
| 4 | [Choice](docs/book/choice.md) | `Bool`, `if`, `&&` and `||` whose right side waits, `==`, `case` with its `else`; an `if` with no `else` is a statement |
| 5 | [Integers](docs/book/integers.md) | ℤ; `/`, `%` and `mod`; a range is a set; the machine's word, and a claim of it proven or refused |
| 6 | [Proven, or refused](docs/book/refusals.md) | a condition is a fact; division needs a divisor that is not 0; how to read a refusal; a header carries claims; three ways to clear a refusal |
| 7 | [Numbers with a point](docs/book/numbers.md) | exact fractions; `÷`; `round`, the one place precision is lost, and where it stands; a double in one page |
| 8 | [Text](docs/book/text.md) | a string is a sequence of characters; `string_of`, `++`; why there is no length and no index; `==` |
| 9 | [`loop`](docs/book/loop.md) | the one iteration: variables, arms, `again`; several ways out; a text that grows in a loop; loops inside loops |
| 10 | [A loop you can trust](docs/book/loop-trust.md) | where `again` may stand; a loop's arithmetic proven to fit; whether it stops, counted and shown |
| 11 | [Tuples and variants](docs/book/data.md) | "and" and "or" of data; `case`, which answers for every case; a tag that carries a value |
| 12 | [Something or nothing, and patterns](docs/book/option.md) | `Option`; a pattern is a set; a loop that answers a pair or an `Option`; products and sums |
| 13 | [Records](docs/book/records.md) | a record is a function on its labels; `with`; the zero |
| 14 | [Tables](docs/book/tables.md) | a table is a function on `0..len-1`; a position is proven; walking one; a rule; a segment |
| 15 | [Working with tables](docs/book/table-work.md) | functions over tables, and one for tables of any kind; bytes are a table |
| 16 | [Searching a table](docs/book/search.md) | thirty steps to search a billion: binary search, and what is proven of it |
| 17 | [Tables of records, and grids](docs/book/rows.md) | rows, lists and grids held as positions, with no pointer |
| 18 | [A cell](docs/book/state.md) | `var`, and what a cell really is: a name for each state; a function over a cell; a loop with no variable |
| 19 | [Buffers](docs/book/buffers.md) | a table written one position at a time; freezing; the sieve; a buffer and a count |
| 20 | [Lending a buffer](docs/book/lending.md) | one name that writes; `inout` |
| 21 | [Maps](docs/book/maps.md) | a table with keys you choose, integers or text; a capacity is a promise; a lookup that may miss |
| 22 | [A map as a value, and taking a key out](docs/book/map-values.md) | a map handed on; `remove(m, k)`; a loop on what may be missing |
| 23 | [Failures](docs/book/failures.md) | a failure is a value; `try`; failure in a loop |
| 24 | [Results that must be used, and giving up](docs/book/results.md) | `relevant`; `expect`; the world can say no; failures of your own |
| 25 | [Modules](docs/book/modules.md) | a file is a module; `use`, and a name that says where it came from; `pub`; the file you run and the files it uses |
| 26 | [A whole program](docs/book/whole.md) | one real program read line by line |
| 27 | [A second program: counting words](docs/book/words.md) | a program that collects: a map, a sort, and an argument from 1986 |
| | **2. Under the program** | |
| 28 | [Staging](docs/book/staging.md) | the seven stages, each with a program it stops; a function is a value, β, δ, what is computed and what waits, what reaches the host |
| 29 | [Names and their scope](docs/book/scope.md) | parameters; bound and free; shadowing; a name means what it meant where it was written; a block is a function applied |
| 30 | [Functions as values](docs/book/function-values.md) | functions as arguments and results; how often an argument is worked out; Ω; a λ's header; a function with an effect in it |
| 31 | [Everything from nothing](docs/book/church.md) | booleans, numbers and pairs made of functions alone |
| 32 | [Definitions](docs/book/def.md) | a file's definitions are a set; which meaning a name has; the target's own beats a definition; no definition mentions itself |
| 33 | [Modules, staged](docs/book/modules-staged.md) | where a name lives; the target can supply it |
| 34 | [What the compiler may move: effects](docs/book/effects.md) | what the compiler may not drop, copy or move; one word, `pure`, in the target's file |
| 35 | [A choice made while compiling](docs/book/choice-staged.md) | `if` is not a function; a choice moves to where it is needed; a choice made while compiling; staging in a loop |
| 36 | [The machine's word](docs/book/word.md) | intervals; what a test says of how a number is held; above the word; which word each target has |
| 37 | [The other half of the word](docs/book/unsigned.md) | the unsigned word, the double word and ℤ; the midpoint bug that cannot be written |
| 38 | [Bits](docs/book/bits.md) | the bits are the integer's: `&`, `|`, `⊕`, shifts, masks, sets of small numbers, packed fields |
| 39 | [Wrapping, on purpose](docs/book/wrap.md) | wrapping is `mod 2ⁿ`, written where it is meant; what the machine may do early; the same past the word |
| 40 | [Doubles](docs/book/doubles.md) | how a machine holds an exact number; a double is m × 2ᵉ; the processor's arithmetic as a rounding after every operation; what doubles may not do |
| 41 | [A double's text, and C's float](docs/book/double-text.md) | the shortest decimal that rounds back; `num.F32`, a set inside `F64` |
| 42 | [Text underneath](docs/book/text-under.md) | which numbers are characters; bytes to text and back; a property that survives joining; the host's own strings |
| 43 | [What data becomes](docs/book/becomes.md) | a tuple is not a thing; what a variant becomes; the program's edge |
| | **3. Proving** | |
| 44 | [Claims](docs/book/claims.md) | three ways of knowing; what gets proven; the first method, intervals |
| 45 | [Facts, and where they come from](docs/book/facts.md) | the second method, facts, and how they combine; where facts come from; an invariant you state; a claim on a binding |
| 46 | [`ensure`, `∀` and `assert`](docs/book/proofs.md) | `ensure`, `∀` and `∃`, `assert`; the set of what a function gives back; claims about a function |
| 47 | [Does it stop?](docs/book/stops.md) | what the compiler asks of a loop whose measure it does not see, and how an invariant or an `assert` answers |
| 48 | [Claims about tables](docs/book/table-claims.md) | a `∀` over a table's positions; the search, proven; a table a function fills, and what it leaves alone |
| 49 | [Sets of functions](docs/book/function-sets.md) | a set of functions by its arrow; a record of functions with its laws; a law said once |
| 50 | [The edge of the method](docs/book/edge.md) | what the methods cannot prove; sound and not complete; what a proof costs |
| 51 | [A type is a set](docs/book/type-set.md) | a type is a set; `∪`, `∩` and `∖` on sets; a set given to a call |
| 52 | [Theorems with names](docs/book/induction.md) | a theorem is a function that answers `()`; a function that calls itself is the logic's; saying what a thing is |
| 53 | [The sum of a table](docs/book/sums.md) | a loop and its meaning; a fact about every sum; any operation, once; a power, quickly |
| 54 | [A sort and a sieve, proven](docs/book/sorted.md) | what a sort promises; a sort that never compares; the sieve, with nothing to trust; what a proof may not do |
| 55 | [State machines](docs/book/machines.md) | a state and a step; the states are a set; a claim every step keeps; true and still not kept; not stuck |
| 56 | [Every run at once](docs/book/runs.md) | every run at once; one machine for another; every state searched, while compiling; it gets there |
| | **4. Many at once** | |
| 57 | [Processes](docs/book/processes.md) | a function running on its own; `start`, `send`, `receive`; a death that touches no one else; a supervisor |
| 58 | [Time](docs/book/time.md) | a message for later; to wait is to send yourself a message; what time it is; a message from outside |
| 59 | [What is proven of processes](docs/book/process-proofs.md) | what is proven of a process; one meaning, many runs |
| 60 | [Two programs of processes](docs/book/process-programs.md) | one process for each prime; a chat room read a function at a time, and run in thirty orders |
| | **5. Larger designs** | |
| 61 | [A function for every set](docs/book/every-set.md) | `case S`, an arm for each way a set is made; a function that calls itself at a part's set; the text of any value |
| 62 | [Other functions for every set](docs/book/every-set-more.md) | other functions for every set; a claim owed by each; what it costs, and what a set cannot say |
| 63 | [Notations](docs/book/notations.md) | a keyword and a block of text, computed while compiling; a notation of your own; a text that is wrong |
| 64 | [Grammars](docs/book/grammars.md) | a grammar is a notation that makes notations; JSON in nine lines; a block that holds the program's names |
| | **6. Hosts and targets** | |
| 65 | [Targets](docs/book/targets.md) | what `io.print_line` is; the anatomy of a declaration; writing one; one name on several hosts |
| 66 | [A declaration is believed](docs/book/declarations.md) | a declaration is believed, and what that has cost; `pure`; the four targets |
| 67 | [A function the host calls](docs/book/callbacks.md) | a function of the program's that a host calls during one call |
| 68 | [Functions the host keeps, and objects](docs/book/kept.md) | a function the host keeps; an object the host calls, a record of functions; Go's goroutines and channels |
| 69 | [What else a target says](docs/book/target-says.md) | a value whose type the host reads; a double that may be no number; a host that throws; options as a record |
| 70 | [A target of your own](docs/book/printer.md) | a target's file names its printer, a program in the language; the IR's text as words; one line of C for one value |
| 71 | [The printer, finished](docs/book/printer-more.md) | what is open; a loop; the target's own names; running it; a printer is believed |
| 72 | [Memory](docs/book/memory.md) | a value that changed; nothing changes under a name; the cheapest memory is none; lending two parts of one buffer |
| 73 | [Memory a host gives you](docs/book/host-memory.md) | a host's answer is a window; what a host does with what you give it; an answer that holds what it was given |
| 74 | [Reading `↦`](docs/book/points-to.md) | reading `↦` on a declaration and on your own function; when memory is given back; the three questions |
| 75 | [Calling C](docs/book/c.md) | a C function by its prototype; a string for C; a handle is a type of its own |
| 76 | [A struct is a record](docs/book/structs.md) | a struct is a record with C's layout; a buffer, an array, a struct, a list of strings, a pointer that may be `NULL` inside one |
| 77 | [Structs and tables that C writes](docs/book/c-tables.md) | a struct C answers; C's `float`; a table is C's array, of numbers or of structs |
| 78 | [Functions Windows calls](docs/book/windows-calls.md) | one function, many messages; a window procedure; a function Windows calls during one call; your own functions called from C |
| 79 | [Text from Windows](docs/book/windows-text.md) | text from Windows; the clipboard; a handle that has to be closed; UTF-16; a text the compiler frees |
| | **Reference** | |
| | [Coming from another language](docs/book/languages.md) | what other languages do about each chapter's subject |
| | [What is not built, and the decisions](docs/book/not-built.md) | for each chapter: what is not here, what is not built yet, and the decisions behind what is |
| | [Edges](docs/book/edges.md) | what tuples, variants, records and maps do not do, with the refusals |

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
| **no integer silently overflows** | an interval analysis against each platform's word; unproven means held as the integer itself, reported, or refused | **33,374 of 33,376** integer operations in the corpus proven, each counted once where the program writes it; the two left are a host map's count |
| **loops stop** | size-change termination, and then the prover | **11,285 of 11,478** loops proven; the rest read input until it is over, run a machine that may not stop (a grammar, a Prolog program), or step to a place that a function gives without saying that it is farther on |
| **every platform agrees** | 131 test programs built and run on every platform that accepts them, each required to print the same, correct answer | [gauntlet/differential/](gauntlet/differential/) |
| **each rule is tested broken** | a fault is planted in every rule that decides what is legal, and its test must fail | over 2,000 faults, each named in the result that planted it in [gauntlet/results/](gauntlet/results/) |
| **nothing drifts by accident** | every emitted file, proof count and error message, on five platform targets, compared with a committed baseline | `go run ./cmd/check` |

**How much of each platform a program can call today**, each declaration checked against the platform's own
source, headers or standard:

| platform | declared |
|---|---|
| Go's standard library | 9,307 of 9,439 names, **98.6%**, in 171 packages ([golib3](gauntlet/results/golib3-refl-2026-12-23.md)) |
| the browser | every name that two engines have: 1,721 names, 8,833 members ([browser](gauntlet/results/browser-2026-12-24.md)) |
| Windows | 8,399 functions and methods drafted from the SDK's headers, and 292 written by hand ([inlinearray](gauntlet/results/inlinearray-2027-01-01.md)) |
| Android | none yet: its programs are to be class files, and the plain JVM stands in until they run |

A declaration says more than the platform's signature does: what its arguments must be, what it may throw or
answer in place of a value, and whose a handle is, so a wrong call is refused while compiling.

## What is not built yet

- **The rest of Windows' libraries**, and a function that Windows runs on a thread of its own.
- **No recursion**, by design: balanced divide and conquer is a loop over levels, and recursive data
  is a table with positions in it.
- **Processes between threads.** A program is processes that send each other messages, on one thread; on Go, `go f()` and
  Go's channels run on as many as Go gives them.
- **Android's toolkit** is researched, not built.
- **No packaging**: nothing is versioned or released, and there is no package manager.

## Current work

*Updated 2027-01-02.* [docs/assessment-2027-01-02.md](docs/assessment-2027-01-02.md) scored the last round, and [an earlier one](docs/assessment-2026-12-28.md) set this plan. Each
earlier plan, and how it ended, is in the assessments in [docs/](docs/). The order is dependence's: a wrong answer first.

The plan is **the middle of the compiler, made one design, and the library on top of it**. A thing that changes has a new name at each change now, as
a variable has already, and the order of reads and writes, where a copy is needed and when memory is given back are being read off the names, one old
rule after another ([states](gauntlet/results/states-2026-12-25.md)).

1. **The check asks less** ([how it works](docs/architecture/check.md)): a change is merged on the tests it can reach, and the rest run at night ([short](gauntlet/results/short-2026-12-28.md)). A run that is stopped goes on where it was, and six tests
   that spent 1,772 seconds now spend 291 ([testroom](gauntlet/results/testroom-2026-12-28.md)).
2. **Who owns a thing** is asked in one place, for memory, an object and a C struct alike ([ownership](docs/ownership-research.md)). Built of it:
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
5. **Beside it**: the platforms' libraries, of which Go's is at 9,307 of 9,439 names, the browser's is done and Windows' has 8,399 functions drafted and 292 by hand, and of DirectX a triangle by Direct3D 11 ([d3d11](gauntlet/results/d3d11-2027-01-01.md)) and a line of text by Direct2D ([d2d](gauntlet/results/d2d-2027-01-01.md)), each drawn with no window and read back. A table of numbers or of points is given to a C function as it stands, and one C fills is checked once
   ([ctables](gauntlet/results/ctables-2026-12-31.md)); and the
   [book](docs/book/README.md)'s findings as they come.

The latest batch: a large program has one copy of a function that is lent its state, tables too, where each call wrote it out again ([lentonce](gauntlet/results/lentonce-2027-01-02.md), [ADR 0336](docs/decisions/0336-a-body-answers-what-it-leaves.md)). A loop's invariant that is false is refused where it is written, with the simplest values found at which it fails ([falseinvariant](gauntlet/results/falseinvariant-2027-01-02.md)). A set may have one case, so metres are no feet
([onecase](gauntlet/results/onecase-2027-01-02.md)). A printer written in the language makes class files, and nine programs answer from them as they do from Java's compiler ([classfile](gauntlet/results/classfile-2027-01-01.md)), the first step to Android. One wrong answer is closed: a table that a host writes in was still taken at the set of its header ([filledparam](gauntlet/results/filledparam-2027-01-02.md)).

Before it, a function that the host keeps may hold a table on every target, a count for each button or a list of names ([kepttable](gauntlet/results/kepttable-2027-01-01.md)). A table's length is known after a loop, so growth that cannot happen is not written out, and an index that is never reached is no error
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
