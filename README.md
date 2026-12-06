# Oroboros

Oroboros is a programming language whose programs become ordinary code for **Go, the browser,
Android and Windows**: Go source, a JavaScript module, Java source, or LLVM IR built into a Windows
executable. It has no runtime of its own. A program calls each platform's own libraries by their
own names, and what it cannot prove about itself (an index out of range, an integer that would
overflow, a claim about a value) is refused before it runs.

## The book

The language is taught in [a book](docs/book/), one idea at a time: each chapter uses only what came
before it, shows a program refused before it shows the one that works, and leans on examples, edge
cases included. Every example in it is compiled and run by `go run ./cmd/check`, 1,324 blocks
across 21 chapters, and a chapter that stops saying what the compiler gives fails the check.

| | chapter | the one idea |
|---|---|---|
| 0 | [From a file to a program](docs/book/00-compiling.md) | the tools, the stages of compiling, the targets, and trying it outside the repository |
| 1 | [A tour](docs/book/01-tour.md) | the whole language at a glance |
| | **I. How a program is reduced** | |
| 2 | [`fn`](docs/book/02-fn.md) | a function is a value, and applying one is compiling |
| 3 | [Definitions](docs/book/03-def.md) | a name is an abbreviation, unfolded where it is used |
| 4 | [Modules](docs/book/04-modules.md) | where a name lives, and when the platform supplies it |
| 5 | [Choice](docs/book/05-choice.md) | `if` and guards; a choice known at compile time keeps one branch |
| 6 | [Effects](docs/book/06-effects.md) | what the compiler may not drop, copy or move |
| | **II. What a program computes with** | |
| 7 | [Integers](docs/book/07-integers.md) | an integer is an integer: a range is a set, proven or refused, exact past the machine word |
| 8 | [Bits](docs/book/08-bits.md) | the bits belong to the integer; wrapping is `mod 2ⁿ`, written where it is meant |
| 9 | [Numbers with a point](docs/book/09-numbers.md) | exact decimals, `round` the one place precision is lost, and IEEE doubles |
| 10 | [Text](docs/book/10-text.md) | a string is a sequence of characters; the platform's strings are its own |
| 11 | [Tuples and variants](docs/book/11-data.md) | "and" and "or" of data, and `case` |
| 12 | [Records](docs/book/12-records.md) | a record is a function on its labels; `with`; the zero |
| | **III. Repetition and storage** | |
| 13 | [`loop`](docs/book/13-loop.md) | the one way to repeat, and knowing that it stops |
| 14 | [Tables](docs/book/14-tables.md) | a table is a function on `0..len-1`, and an index is proven |
| 15 | [State](docs/book/15-state.md) | `var`, buffers, cells lent with `inout` |
| 16 | [Maps](docs/book/16-maps.md) | a map of a stated capacity; a read is an option |
| 17 | [Failures](docs/book/17-failures.md) | a failure is a value: `try`, `expect`, and results that must be used |
| | **IV. Claims and hosts** | |
| 18 | [Claims](docs/book/18-claims.md) | how a header's claims are proven |
| 19 | [Proofs](docs/book/19-proofs.md) | `ensure`, formulas, assertions, a table's order proven, and where the method stops |
| 20 | [Targets](docs/book/20-targets.md) | declaring a platform's function, a function the platform calls, and portability computed |
| 21 | [Calling C](docs/book/21-c.md) | a C function by its prototype, structs as records, a window procedure |
| | **V. Whole programs** | |
| 22 | [A whole program](docs/book/22-whole.md) | one real program, read from its first line to its last |
| 23 | [Counting words](docs/book/23-words.md) | a second, with a map |
| 24 | [A text editor](docs/book/24-window.md) | a third, with a window |

## A first program

```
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
> is no package manager, no editor support and no promise of stability.

---

## What the language is

**It compiles by evaluating.** A program is reduced at compile time as far as it can be: functions,
abstractions and data structures known in advance disappear, and what reaches the platform is loops,
tables and calls to the platform's own functions. Generic code costs nothing, because each use is
specialised where it is written.

**A type is a set, and a claim is proven.** `0..255`, `Array(V)`, `record { x ∈ Int, y ∈ Int }` and
a variant `'ok(Int) ∪ 'err(E)` are sets of values. A function's header claims which sets its
arguments and result are in, and each claim is proven by the compiler or the program is refused:
by intervals over the integers, then by linear arithmetic over the facts a program states.
Nothing of this reaches the output, except in how each value is held.

**An integer is an integer.** Arithmetic is exact. Each platform declares the machine word it
computes in, an operation not proven to fit is refused on that platform, and which platforms accept
a program is computed and reported. A value claimed past the word is held exactly where it needs to
be, and nowhere else.

**Portability is computed, not promised.** The language's own words mean the same on every
platform. A platform's own functions are declared by hand, checked against the platform's own
source or prototypes, and carry no promise beyond that platform.

**The full language** is [docs/spec/state.md](docs/spec/state.md), read off the code, with its grammar
in [docs/spec/j.md](docs/spec/j.md) and every word the compiler knows in
[docs/spec/inventory.md](docs/spec/inventory.md); a test fails when either drifts from the code.
Every significant decision is an ADR in [docs/decisions/](docs/decisions/), with the alternatives
rejected and why.

---

## What is measured

| | how | the numbers |
|---|---|---|
| **as fast as hand-written code** | seven benchmark programs against hand-written Go, JavaScript, Java, and C on Windows compiled by the same compiler | generated over hand-written: **1.001** on Go, **0.965** on JavaScript, **1.012** on Java, **0.978** on Windows (geometric means, 45 comparisons from 0.85× to 1.18×, each above 1.05× explained) ([gauntlet-2026-11-16](gauntlet/results/gauntlet-2026-11-16.md)) |
| **no integer silently overflows** | an interval analysis against each platform's word; unproven means held as the integer itself, reported, or refused where a word is required | **15,533 of 15,535** integer operations in the corpus proven, each instance counted (2026-12-06: a codec's width static since ADR 0213); the two left are a host map's count |
| **loops stop** | size-change termination | **2,564 of 2,885** loops proven, each instance counted; the rest read input or the file system, count through numbers past the word (a halving, a bit cleared), or shrink a range from both ends (binary search), in a way the check does not see |
| **every platform agrees** | 91 test programs built and run on every platform that accepts them, each required to print the same, correct answer | 89 on all four (2026-11-22), every one on 32-bit Windows ([gauntlet/differential/](gauntlet/differential/)) |
| **each rule is tested broken** | a fault is planted in every rule that decides what is legal, and its test must fail | listed with each result in [gauntlet/results/](gauntlet/results/) |
| **nothing drifts by accident** | every emitted file, proof count and error message, on five platform targets, compared with a committed baseline | `go run ./cmd/check` |

**How much of each platform a program can reach**, measured by surveys that read each platform's own
list of functions:

| platform | declarable | callable today |
|---|---:|---:|
| Go's standard library | 87.8% | 60.5% |
| the JDK | 81.4% | 60.9% |
| Win32 | 91.2% | 36.2%, and 31.1% callable *and* linkable, by the arguments a program can pass today, a callback included; up to 47.6% as structs are declared ([survey-2026-11-19](gauntlet/results/survey-2026-11-19.md)) |

"Declarable" is not "supported". A Go package is supported when every function a program needs is
declared by hand, with its preconditions, and checked against the package's source: today
`unicode/utf8`, `encoding/hex`, `strconv`, `math/bits` and `encoding/binary`'s varints in full, and
`os`, `io`, `strings`, `fmt`, `bufio`, `errors`, `io/fs`, `path/filepath`, `time` and `bytes` in
part. On Windows, 81 declarations in 18 header modules are written as Microsoft's headers write
them and checked against the SDK's prototypes.

---

## What is not built yet

- **Most of each standard library** is not declared yet; each package comes in with a program that
  needs it.
- **No recursion**, by design: balanced divide and conquer is a loop over levels, and recursive data
  is a table with positions in it.
- **Callbacks of two kinds.** A window procedure, the function Windows calls with each message, and
  a function a platform calls only during a call (a search's predicate, forEach's action) are built,
  the second on every target, writing a variable of its caller's where the platform documents the
  order of its calls. A platform's calls on another thread, and a function a platform hands back,
  are not; there is no concurrency.
- **Strings are thin**: joining, and conversion at a boundary. Text programs so far work in bytes,
  and maps take integer keys only.
- **Windows** lacks a dictionary keyed by strings, the printing of floating-point numbers, handles as
  types of their own, text read back from a window, and the linking of a function whose stack frame
  passes a page.
- **The browser's own API** is not declared yet; the JavaScript output is tested under Node.
- **No packaging and no editor support.** Error messages are written for the compiler's authors.

---

## Current work

*Updated 2026-12-06.* The latest assessment is [docs/assessment-2026-12-06.md](docs/assessment-2026-12-06.md);
each earlier plan, and how it ended, is in the assessments in [docs/](docs/).

**The compiler is being rewritten** (agreed 2026-12-01): how a program is compiled becomes an evaluator of the language, as its own algebra states it, where it was a rewriting of terms
([why, measured, with the case against](docs/rewrite-research.md); [the specification](docs/spec/eval.md)). Six steps: the specification (done), the evaluator, the proofs moved onto what it
makes, functions, the machine representations as data, the old compiler deleted. The language's syntax does not change; what it accepts changes in four ways (ADR 0204 to 0206). Since 2026-12-05 the evaluator is the compiler that ships, and the old compiler's program path is
deleted; its reducer stays only for the book's normal forms and the theories' instances until the last step, and the plan
below waits for that. **Where it is** (2026-12-02): the evaluator and the proofs on what it makes stand beside the old compiler,
checked against it on every target by the check's `eval` step ([rewrite12](gauntlet/results/rewrite12-2026-12-02.md)); functions by shape are begun, and TinyRetroPad's
executable is half the size the evaluator first made it, now a little below the old compiler's, not yet the 16 KB aimed at ([shapes](gauntlet/results/shapes-2026-12-02.md),
[getput](gauntlet/results/getput-2026-12-02.md)). The machine representations of integers are measured to be one choice from one set of facts ([rhotrace](gauntlet/results/rhotrace-2026-12-02.md)),
which found two old defects and a rule (ADR 0208). A table of constants is now static data (ADR 0209), and on Go the double word is a theory written in the language, at the old code's
speed or better; following it found correct programs refused once the compiler had chosen a representation, now never (ADR 0210). Since (2026-12-03): the Go printer holds the double
word's kernel alone, 325 lines fewer; Java chooses `int` or `long` for each value by a minimum cut; Go's output writes a value read once where it is read, so Go
inlines small functions again; and the rules choosing an integer's representation are written once, with a theorem that the passes in their order make the one
choice ([rowsonce](gauntlet/results/rowsonce-2026-12-03.md)). Since: the Java output takes the double word's theory too, with its divisions by a constant twice as fast, and its own double-word
code deleted; 10,000 random programs compile by the evaluator, none refused, none answering wrong. Since (2026-12-04): JavaScript's 64-bit unsigned word is the same
theory at 32-bit digits, as fast or faster ([pairtheory](gauntlet/results/pairtheory-2026-12-04.md)), and on a quiet machine the evaluator's code is no slower than the old
compiler's on any of the four targets. The book's seven programs now state their parameters' sets, and the evaluator was tried as the default: what it met outside
the corpus it is checked against is closed, one wrong answer among it, caught before it shipped (a literal table a host wrote in place, now copied), and a rule
replacing four exceptions (ADR 0211). Since (2026-12-05): printing an unsigned 64-bit value works on every target; every test of the compiler's commands passes with
the evaluator as the default, and the evaluator **is now the default** ([stepfive](gauntlet/results/stepfive-2026-12-03.md)): every program the old compiler
compiled still compiles, and every one it refused is still refused but six of the book's, which compile now, rightly; fewer operations are left unproven (2 where there were 14);
the outputs were regenerated and accepted. Since (2026-12-06): the old compiler's program path is deleted; the theories' instances
are built by the evaluator; `oro` prints the evaluator's normal form, read back in J (ADR 0212), and the book's normal forms,
printed that way, taught the evaluator three laws of a choice and two correct programs it had refused. Next
([assessment-2026-12-06](docs/assessment-2026-12-06.md)): the realizations' last gap, the old compiler's tests moved onto the
evaluator, and the old compiler deleted.

**The plan of the latest assessment**, a wrong answer first, then what a program needs first:
1. **Done** ([tails](gauntlet/results/tails-2026-12-01.md), with a program that read before a table's first element and compiled): correct programs refused, found writing the book: a record handed from one function to another, an assumption that does not prove itself, and a choice
   (`case`, `if`) whose sides go round the loop.
2. Windows calls a program can still crash: a file search used after it is closed, a block of memory freed twice, a text searched with no
   zero at its end; and a dialog written as a value, where today it is bytes.
3. The rest of what the book found. 4. A cell's value after a call; one wrong bound on Windows. 5. The two of the gauntlet's seven programs Windows lacks for want
   of their C references. 6. The merge sort's own claim. 7. Further Go packages. 8. What the compiler's tests spend their time on.

**The plan before it** (2026-11-30) is done but what is above: a statement `if` compiled once with what follows it, every claim against what checks it, TinyRetroPad,
a Notepad in assembly, written in the language whole, on 32- and 64-bit Windows ([trpwindow](gauntlet/results/trpwindow-2026-12-01.md)), and forty
random programs, each checked against what it means, in every check; and, unplanned, what Windows reads of a number a program gives it
([lent](gauntlet/results/lent-2026-12-01.md), [winclass](gauntlet/results/winclass-2026-12-01.md)).

**The one before it** (agreed 2026-11-29) is done but what is above: what a call does to the memory it is given, two parts of
one buffer, structs the platform keeps, the browser's first page, functions' promises about what they fill, tables of integers
of any size, maps keyed by strings, Go's `json.Marshal`, errors at their place, numerals in a base.

**And the one before** (set 2026-11-28), in order:
1. The full check, **done** (2026-11-28, [targetleak](gauntlet/results/targetleak-2026-11-28.md)).
   **Next**: the operations a library takes from each platform, written as the platform's own checked
   declarations and not as copied text. On Go the files and the environment are done
   ([golibos](gauntlet/results/golibos-2026-11-28.md), [delta](gauntlet/results/delta-2026-11-28.md)); the JVM and JavaScript come after.
   **Numbers in any base** ([ADR 0188](docs/decisions/0188-the-numeric-sort-is-the-field-q.md)): every
   number is a fraction held exactly, so 1 ÷ 3 is one third, **done** (2026-11-29,
   [quotients](gauntlet/results/quotients-2026-11-29.md), [rational](gauntlet/results/rational-2026-11-29.md)):
   a fraction over a known integer is held as one integer, any other as two.
   **The order of everything open** is set by two things (hamza, 2026-11-28): what is stated over what,
   and what a program needs first.
1′. When the machine is quiet, since it is mostly measuring: one program's compile that holds 4.2 GB,
   a timed run of every compile, and what the day's work on the check and the compiler's speed left
   open (the assessment's Q1–Q8).
2. **The Go standard library, package by package**: each package's mathematics written first, its
   declarations by hand from Go's source, checked against Go itself, and a program per package
   whose output is compared with the same calls written in Go. Done the first night (2026-11-28,
   [golib](gauntlet/results/golib-2026-11-28.md) and the seventeen results after it): paths,
   checksums and digests, the text encodings, unicode, bytes and strings, io, bufio, os and io/fs,
   time, regexp, sort and random numbers, csv, url, json's byte level, mime, math, the
   compressors and log. The coverage tool now reads 52 packages, 1,649 of their 1,983 names
   declared, where it read 10 packages and 314 of 590. Go's iterators are called with the program's own
   function, and a Go function can be handed to another, **done** (2026-11-29,
   [golibseq](gauntlet/results/golibseq-2026-11-29.md)).
3. Seven questions the library raised that need a decision, for hamza (the assessment's §4).
4. Then the earlier plan's item 7 and the plan in force's items 5 and 6, and why a platform's own
   operation is faster than ours.

**How the next item is chosen** (hamza, 2026-11-24): from the plan below and from
[the list of decisions not yet built](docs/decisions/not-built.md) together, by what is easiest to do,
by what the mathematics points to, or by what a program needs. A wrong answer, or a check of the
compiler's own failing, goes first. Done under this rule: a parameter of a JavaScript entry point
that only a comparison reads, past 2⁵³, compiles (the book's finding 117,
[seed](gauntlet/results/seed-2026-11-24.md)); `x ∈ 0..9` in a computation is a test, the set's
characteristic function ([member](gauntlet/results/member-2026-11-24.md)).

**The plan before it** (set 2026-11-26), in order:
1. **A claim on a result above the machine's word, decided like any other**, **done**
   (2026-11-26, [claimabove](gauntlet/results/claimabove-2026-11-26.md)). `fn wide(n ∈ 0..2^40)
   (0..2^80) { n * n }` was checked when it ran, against a looser set than its claim, and a claim
   over every natural number was checked by nothing. Every claim is now proven when the program is
   compiled, or the program refused; the compiler's arithmetic on bounds is exact at any size, and
   it bounds a product built in a loop, so 50! is proven where it is claimed.
1′. **The check's own scheduling**, added 2026-11-26, **done**
   ([retest](gauntlet/results/retest-2026-11-26.md)): the compiler's tests run in groups sized by
   each test's measured time, and the times of new tests could not be recorded; now they are.
2. **A comparison's laws stated once, `Preorder(S)`, and the merge proven once**: a comparison that
   obeys the laws of an order is read through a ranking of the values by integers, which the
   compiler's own arithmetic decides, so the merge's proof no longer needs thousands of cases.
   The first part **done** (2026-11-26, [preorder](gauntlet/results/preorder-2026-11-26.md)):
   `order.Preorder(Int)` is a set a program names, and a chain of comparisons is proven at once.
   The merge **done** (2026-11-26, [merge](gauntlet/results/merge-2026-11-26.md)): proven once,
   in 15 seconds where it took 20 minutes, and run on every platform. Then the sort's promise that
   its result is sorted.
3. **`mod` defined in the language** from the platforms' remainder, so it prints as the code one
   would write and disappears where the value is known to be non-negative, **done** (2026-11-26,
   [mod](gauntlet/results/mod-2026-11-26.md)); then the other platform templates written as
   closures, Go's checked arithmetic first, **done** (2026-11-26,
   [templates](gauntlet/results/templates-2026-11-26.md)), which found two wrong answers: Go's checked
   product, fixed, and a misreading in the compiler's reasoning about `&&` and `||` that gave a
   wrong answer on windows and the JVM, **fixed** (2026-11-27,
   [disjuncts](gauntlet/results/disjuncts-2026-11-27.md)): a condition that can hold two ways is
   now read as either way, and a loop's stated invariant is used wherever the loop runs, which
   gives the twelve programs that had leaned on the misreading real proofs. The checks that a
   number past the machine's word stays inside its declared range, **done** (2026-11-27,
   [fits](gauntlet/results/fits-2026-11-27.md)): ordinary code on Go, the JVM and JavaScript, no
   slower on any; and JavaScript's checked arithmetic, **done** (2026-11-27,
   [jschecked](gauntlet/results/jschecked-2026-11-27.md)).
3′. **A program kept outside the project that uses two of its libraries**, added 2026-11-26,
   **done** (2026-11-27, [fragments](gauntlet/results/fragments-2026-11-27.md)): a copy of the
   libraries in a folder below the program was read as a second library; now a library's file is
   read only for its own modules.
4. **`^` at run time**, not only on constants, its range known to the compiler, **done**
   (2026-11-27, [powers](gauntlet/results/powers-2026-11-27.md)): `x ^ n` on every platform, in the
   machine's word where its result fits and exactly past it.
5. **`==` on every kind of value but functions**: strings, tables, records, variants, `Bool`, each
   by how the kind is built, **done** (2026-11-27, [eq](gauntlet/results/eq-2026-11-27.md)) on
   every platform, each one's own comparison where it is exact and a loop in the language where
   not; a function's `==` refused, since no procedure decides it. With it, **the order on strings
   and tables, done** (2026-11-27, [order](gauntlet/results/order-2026-11-27.md)): `utf8_encode`
   and `utf8_decode` name UTF-8's two directions, and `order.compare` and `order.compare_strings`
   say which of two comes first, by the characters' numbers, the same on every platform. The word
   counter's comparator is now one of them.
6. **The book's chapters 5, 6 and 7** brought up to date with these, **done** (2026-11-27,
   [chapters](gauntlet/results/chapters-2026-11-27.md)): every refusal and limit the three chapters
   state now names the decision behind it, or says it is not built yet.
7. Then the merge's run table, binary search after the sort, and the plan in force's items 5 and 6.
8. **Where a platform's own operation is faster than ours, and why** (added 2026-11-27): each gap
   measured and explained, since it may show what the language or the compiler lacks, teach something
   about the platform, or show the way to close it. The first: comparing strings, where C's `memcmp`
   and Go's `strings.Compare` compare many bytes a step and ours one.

**The plan before it** (approved 2026-11-24), **done**:
1. **Windows programs linked by LLVM's linker**, **done** (2026-11-24,
   [lldlink](gauntlet/results/lldlink-2026-11-24.md)): a build about ten times faster, and Visual
   Studio no longer needed to compile one.
2. **A timing run on a quiet machine**, which five results owe, **done** (2026-11-25,
   [timing](gauntlet/results/timing-2026-11-25.md)): no program compiles slower; what the ordinary
   checks had noted was the machine's load.
3. **TinyRetroPad's next module**, opening the file the dialog chose, **done** (2026-11-25,
   [trpload](gauntlet/results/trpload-2026-11-25.md)): Windows' promise that the path it wrote holds
   its 0, and the path handed back to Windows as it is. Taking it into the language's strings turned
   out to be unneeded: the bytes go from Windows to Windows, so a buffer holding a 0 is now passed
   wherever Windows takes a string.
4. **The copy a struct's buffer field makes, released** after the call, **done** (2026-11-25,
   [fieldfree](gauntlet/results/fieldfree-2026-11-25.md)): 100,000 calls used 772 MB and now 4–6 MB,
   and run 8 times faster.
5. **The import libraries made from the program's own declarations**, so compiling a Windows
   program needs only LLVM, **done** (2026-11-25, [implib](gauntlet/results/implib-2026-11-25.md)).
6. Then items 3, 4 and 6 of the plan below.

**The plan in force before it** (hamza, 2026-11-20), in order. Ahead of it, **the check shortened**, done
(2026-11-21, [checktime](gauntlet/results/checktime-2026-11-21.md)): the compiler's own tests
scheduled across processes by their measured times, and a change accepted from a passing run of the
same tree rather than a second run, a full run 62 → 14–15 minutes and an accept after it under 3.
Then **every integer computed as the integer it is** (decided 2026-11-21,
[the research note](docs/sets-are-claims-research.md)): the double word on Go and the JVM, so an
intermediate up to 2¹²⁷ needs no big integer on any target, and a value past it computed exactly
and reported rather than refused; then on JavaScript, whose 64-bit unsigned integer is two 32-bit
halves, a value kept in the halves only where they compute everything done to it and a `BigInt`
otherwise, so a program every other platform compiles compiles there too (done 2026-11-21,
[pairsel](gauntlet/results/pairsel-2026-11-21.md)):
1. **The logic, its first three stages** (decided, [ADR 0145](docs/decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)):
   claims with quantifiers, `∀ i ∈ 0..k-1 : b[i] != 0`, in a function's conditions and in `assert`,
   proven by the compiler's own procedures; a platform's documented promises believed with their
   sentence kept. **Done** (2026-11-20): the research note; the formulas with `assert` (the
   Gregorian leap year's rule proven of its computation, Bloch's midpoint); tables' properties
   ([logic3](gauntlet/results/logic3-2026-11-20.md): a sorted table's ends, a table's maximum by its
   loop's invariant, binary search, and a window's text read back from Windows as a C string by its
   documented promise, TinyRetroPad's window text).
2. **C structs' remaining kinds of field** (a buffer with its length, a record by pointer, an array
   inside the struct, a C string that may be NULL), TinyRetroPad's Open and Save As dialogs first: a
   buffer with its length **done** (2026-11-24, [tablefield](gauntlet/results/tablefield-2026-11-24.md):
   a menu item's text read back from Windows on 32- and 64-bit, the file dialogs' struct declared and
   checked against the C compiler); the dialog's filter, a list of strings each proven non-empty
   and free of 0, **done** (2026-11-24, [cstrings](gauntlet/results/cstrings-2026-11-24.md)); its
   optional strings and window, a value or none, **done** (2026-11-24,
   [optfield](gauntlet/results/optfield-2026-11-24.md)); the two dialogs written in the language,
   TinyRetroPad's first module, **done** (2026-11-24, [trpdialogs](gauntlet/results/trpdialogs-2026-11-24.md)).
   And **the
   memory model's decided parts**: a
   handle as a type of its own, compared with `==`, a failed call's handle an `Option`, **done**
   (2026-11-20, [handle](gauntlet/results/handle-2026-11-20.md): TinyRetroPad's file save and load);
   two parts of one buffer lent at once, where they are proven apart; memory Windows keeps past a
   call, the mode `kept` (TinyRetroPad's find and replace).
2′. **Windows programs built with LLVM alone** (added 2026-11-24): LLVM's linker for Microsoft's,
   a build about ten times faster (2.1 s to 0.2 s), **done** (2026-11-24,
   [lldlink](gauntlet/results/lldlink-2026-11-24.md)), and then, **done** (2026-11-25,
   [implib](gauntlet/results/implib-2026-11-25.md)), the import libraries made from the
   program's own declarations, so compiling a Windows program needs neither Visual Studio nor the
   Windows SDK. The SDK stays on the development machine, where the declarations are checked
   against it.
3. **A table written by a function a platform calls during a call** (counting sort through
   `forEach`), **done** (2026-11-25, [the research note](docs/callbacks-buffer-research.md) and its
   five steps): a table's declared set a claim on every element, checked at each call
   ([tableset](gauntlet/results/tableset-2026-11-25.md), [elemclaim](gauntlet/results/elemclaim-2026-11-25.md));
   counting sort through a function of the program's ([eachbuf](gauntlet/results/eachbuf-2026-11-25.md));
   a table only read, under any platform ([bufread](gauntlet/results/bufread-2026-11-25.md)); the
   table lent to the call and handed back, stored in place on every target
   ([lendbuf](gauntlet/results/lendbuf-2026-11-25.md)); and the platform's promise that it calls
   the function on each element of a table, so the histogram needs no guard and a count none
   either ([over](gauntlet/results/over-2026-11-25.md)). Writing it found a wrong answer, fixed: a
   count written by such a function was lost when the call's own result went unread.
4. **The logic, its last three stages**: a comparator's law through a platform's sort, one answer
   everywhere; definitions and lemmas by induction, a table's sum; `-checked` running a bounded
   claim as a loop. The first stage's research note is written, its decisions for hamza
   (2026-11-25, [sort-research.md](docs/sort-research.md)): the law turns out to need nothing new,
   and one answer everywhere comes from the sort, not the law. The language's own sort is the same
   on every platform for any comparator, and measured faster than each platform's own comparator
   sort. Its first step **done** (2026-11-25, [sortby](gauntlet/results/sortby-2026-11-25.md)):
   `sort.by` in the language's library, the same answer on all four platforms, and the word
   frequency tool's own sort replaced by it.
5. **[TinyRetroPad](https://github.com/plummersSoftwareLLC/TinyRetroPad)'s body in the language**, a
   Notepad-style editor in about 2.5 KB of hand-written assembly, module by module; then 128-bit
   integers written in the language itself.
6. **A table of integers of any size** (added 2026-11-22), a research note first: today a table's
   element is a machine word, so a table holding a value past it cannot be written; each element
   would be held as a single integer is, the word where it fits and the platform's big integer
   where not, and on Windows a table of the compiler's own big numbers. **Done** (2026-11-30,
   [ztable](gauntlet/results/ztable-2026-11-30.md), ADR 0189): narrow elements on Windows too, two
   words an element where that is enough, and the platform's big integers past it; on Windows a
   table past two words is refused by name.

**Done since it was set**: **`Int` is every integer at an entry point too**
([intboundary](gauntlet/results/intboundary-2026-11-21.md), ADR 0147): an exported function taking
`Int` takes the host's integer of any size where its header does not bound it, one rendering of an
integer, `decimal`, and `io.print_int` printing any integer on every target; the book's chapter 1, the tour,
rewritten from scratch, every function shown with its output and its code. **The midpoint of two
full words** ([midpoint](gauntlet/results/midpoint-2026-11-21.md), ADR 0148): a sum claimed `Int`
is computed exactly on every target, and `lo + (hi - lo) / 2` under `lo <= hi` is proven in the
machine's words, so binary search compiles as it is taught; the book's chapter 7 teaches the three
ways. The book's findings 100 and 101 (a map read while it is filled; a table of
tables or of tuples written out, read at any index), and Windows' enumerators read against their
documentation ([win32evidence](gauntlet/results/win32evidence-2026-11-20.md)).

**The plan before it** (2026-11-19) ended with the callback decisions and the capacity facts done,
and TinyRetroPad's body carried into the one after this.

**Built since the plan was set**, each with its program:
- **the bit operations on numbers past the word**, with Stein's binary gcd and Kernighan's popcount;
  popcount runs on Windows in 0.64× Go's time ([bigbits-2026-11-19](gauntlet/results/bigbits-2026-11-19.md));
- **a target that names its processor**, `windows-v3`: an integer dot product in 0.60–0.69× the
  baseline's time ([cpu-2026-11-19](gauntlet/results/cpu-2026-11-19.md));
- **Win32 re-measured** by what a program can pass today ([survey-2026-11-19](gauntlet/results/survey-2026-11-19.md));
- **the book brought up to date**: two new chapters, Records and Calling C, and seven defects found
  writing them, five fixed (the book's findings 95–101).

**To come back to, with hamza**:
- a block after a call, `f(a…) { x̄ -> b }`, for a resource taken at its start and given back at its
  end ([scopeforms-research.md](docs/scopeforms-research.md));
- a callback's remaining questions: the word for "each element once, in no order", the laws a
  comparator obeys, and a function a platform hands back;
- how a variadic of places is written;
- a stack frame larger than a page there.

**Researched, and built when a program asks for it**:
- formers, a data structure's literal `F { a, b, c }` as its algebra's
  ([formers-research.md](docs/formers-research.md));
- a callback a platform runs on another thread while the call waits (Go's `T.Run`), with
  concurrency, when concurrency is in the language.

**The standing goal** is Go's standard library, package by package, each with the program that needs
it. **The standing measure** is Windows faster than Go, the gap work owed.

---

## Try it

You need Go 1.26 or newer (checked with 1.27). For the other platforms:
- Node (checked with 26), which runs the JavaScript output in the tests;
- a JDK (checked with 17), and for Android the SDK's `d8` and an emulator or a device;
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
go run ./cmd/portable examples/io/wc.oro       # which platforms accept a program, and why the others refuse
go run ./cmd/oro -target=go examples/native/dot.oro   # what a program reduces to
go run docs/book/check.go docs/book/12-records.md     # re-run one chapter's examples
go run ./cmd/check                             # every check
```

---

## Where things are

| | |
|---|---|
| [docs/book/](docs/book/) | the book |
| [docs/spec/](docs/spec/) | the specifications: [state.md](docs/spec/state.md) first, then [j.md](docs/spec/j.md) |
| [docs/decisions/](docs/decisions/) | every significant decision, with what was rejected and why |
| [examples/](examples/) | programs: files and text ([io/](examples/io/), [os/](examples/os/)), big integers ([big/](examples/big/)), hashes ([hash/](examples/hash/)), the benchmarks' sources and Windows programs ([native/](examples/native/)) |
| [core/](core/) | the reader, the reducer, and the translation of state |
| [ir/](ir/) | the IR, the analyses that decide what is legal, the representation choices, and the four printers |
| [emit/](emit/) | the type checker, the refinement layer, the target loader, and the big-integer libraries written in the language |
| [targets/](targets/) | what each platform provides, as declarations and never as compiler code |
| [lib/](lib/) | portable modules such as `os` and `io`, and each platform's implementation of them |
| [gauntlet/](gauntlet/) | hand-written references, benchmarks, the differential suite, and [results/](gauntlet/results/) |

## How it is built

- **Derive, then build.** A construct starts from what it *is*, its algebra and its laws, with the
  literature that answered it; then it is specified for every platform, and only then written.
- **Programs first.** A construct or an analysis goes in when a program needs it, and the growth of
  the compiler against the code written in the language is measured every round.
- **Measure, don't assert.** Every performance claim is measured against hand-written code, with the
  form expected to lose measured too. Unmeasured claims here have been wrong about half the time.
- **One structure, read by everything.** After reduction a program is a structured SSA IR, which
  every analysis reads and every printer prints, and whose text is checked to reprint byte for byte.

## The name

The serpent eating its own tail: the intended end is a compiler written in its own language.
