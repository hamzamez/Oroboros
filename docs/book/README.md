# The book

Chapters, in order. Each is written for someone learning the language — human or model — and
leans on examples rather than explanation.

A question about a chapter, or a refusal you cannot read:
[Discussions](https://github.com/hamzamez/Oroboros/discussions).

**Where the book stands, 2026-12-20.** The surface is J ([spec/j.md](../spec/j.md), ADR 0068). The
book introduces the language **one brick at a time**: a chapter uses only what the chapters before
it introduced, opens with the question the last one left, and shows a thing refused before it
shows it working (hamza, 2026-11-15: the order of Feynman's lectures, where nothing is used before
it is explained). Chapters 0 and 1 are the exceptions, two maps that may show everything: how a
file becomes a program, and a tour of the language.

**The book moves with the language** (hamza, 2026-11-20). A change to the language, a construct, a
word, a meaning, a refusal that a program can meet, updates the chapter that teaches it in the same
step: its examples written, run and checked, and its "what is not here" made true again. Where no
chapter teaches it yet, one is written or split, and the chapters renumbered. `cmd/check`'s book step
runs every chapter, so a chapter that no longer says what the compiler gives fails the check.

**A chapter's file is its name, and its number is written by a tool** (2027-01-01). A chapter's
number is its place in [site/contents.json](site/contents.json), counting from 0. The
number stands in three places only: the chapter's title, its numbered sections, and the text of a
link to it, `[chapter 13](loop.md)` or `[§13.8](loop.md#does-it-stop)`. A reference is always such a
link: where it points is the reference, and its text is written from the order. So to move a
chapter, move its name in `contents.json`; to move a section, move its text; then, in `site/`,

```
node renumber.mjs          write every number again
node renumber.mjs --link   and first turn a bare "chapter 13" or "§13.8" into a link
node renumber.mjs --check  change nothing; fail on a wrong number, a link to nothing, a reference that is no link
```

A section's address is its title without its number (`#does-it-stop`), so it survives the move.
The site is built from the same file ([site/build.mjs](site/build.mjs)), and a chapter's address of
before 2027-01-01, `13-loop`, still answers and sends its reader on. The findings below are a log,
written against the numbers of their day, and the tool leaves them alone.

**The reorganization** (hamza, 2027-01-01; the outline is `exchange/book-outline-2027-01-01.md`). The book
is 82 short chapters in six parts: writing programs, under the program, proving, many at once, larger
designs, hosts and targets. It was done on the branch `book-part1`. Part 1 teaches with programs that run and print, each
chapter ending with exercises whose answers the checker runs; four of its chapters were written new
(Functions and names, Doing things in order, Choice, Modules) and the rest divided from the old chapters.
Parts 2 to 5 were made by dividing the old chapters, with no text rewritten but openings, "Next:" lines and
the stories that Part 1 now tells. The tour is eleven programs taken from the chapters. Processes have a part of their own (hamza, 2027-01-01), which ends with two
whole programs read closely. **Finished on 2027-01-01**: the seven stages left "From a file to a program" for the chapter on staging,
with a list of them kept; the two reference pages say under each heading which chapters it serves; a
third, [edges.md](edges.md), holds what tuples, variants, records and maps do not do, with the refusals.
Part 1 is about 68,000 words of prose, under the outline's 94,000, so nothing more was cut from it. In
Part 2 some chapters show by staging what Part 1 shows by running: that is what the part is for.

**The example files under `code/` are listed in `gauntlet/check/book-outcomes.txt`**, which the repository's
check compiles and holds to its outcomes. So an example file that a chapter no longer quotes is not
deleted here: it is left, and named to the compiler's session, whose list it is.

**After L238** (2027-01-02, main `2e5a8efb0`). The compiler session wrote six passages into the
chapters with its batch, each run, and the book took them from there. A set of one case left the page of
what variants do not do for a section of its own in the chapter on tuples and variants, "One case, and a
number gets a unit", with the Gimli Glider, two refusals, the program, and the Go that shows nothing is
kept for the name; `time.md`'s waits take a set of one message. `2^-3` is in the chapter on numbers. A
printer that answers bytes is in "The smallest printer", beside what a printer may rely on. The other
four passages (an invariant false at an allowed input, a number lent at an export, a helper that
receives, the negative exponent among integers) stand as the compiler session wrote them. Not taught
yet: a host that writes past the set a table is lent at (L238 item 8).

**A chapter no longer ends with what is not built** (2027-01-01). Each chapter's "What other languages
do", "Not built yet, and the decisions" and "What is not here" are its part of the reference's two
pages, under the chapter's name: [languages.md](languages.md) and [not-built.md](not-built.md). So a
change to the language that makes a "not built" untrue is mended there. The two sections that hold
examples stay in their chapters for now, "What is not here" of Tuples and variants and of Maps.

| | chapter | the one idea |
|---|---|---|
| 0 | [From a file to a program](compiling.md) | the tools, the five commands, the seven stages as a list, the targets, working outside the repository |
| 1 | [A tour](tour.md) | the map |
| | **1. Writing programs** | |
| 2 | [Functions and names](functions.md) | a function, a call, a block, a definition; a file's definitions are a set; no function calls itself |
| 3 | [Doing things in order](order.md) | an effect; a statement; once, where it is written, left to right, on every target |
| 4 | [Choice](choice.md) | `Bool`, `if`, `&&` and `||` whose right side waits, `==`, `case` with its `else`; an `if` with no `else` is a statement |
| 5 | [Integers](integers.md) | ℤ; `/`, `%` and `mod`; a range is a set; the machine's word, and a claim of it proven or refused |
| 6 | [Proven, or refused](refusals.md) | a condition is a fact; division needs a divisor that is not 0; how to read a refusal; a header carries claims; three ways to clear a refusal |
| 7 | [Numbers with a point](numbers.md) | exact fractions; `÷`; `round`, the one place precision is lost, and where it stands; a double in one page |
| 8 | [Text](text.md) | a string is a sequence of characters; `string_of`, `++`; why there is no length and no index; `==` |
| 9 | [`loop`](loop.md) | the one iteration: variables, arms, `again`; several ways out; a text that grows in a loop; loops inside loops |
| 10 | [A loop you can trust](loop-trust.md) | where `again` may stand; a loop's arithmetic proven to fit; whether it stops, counted and shown |
| 11 | [Tuples and variants](data.md) | "and" and "or" of data; `case`, which answers for every case; a tag that carries a value |
| 12 | [Something or nothing, and patterns](option.md) | `Option`; a pattern is a set; a loop that answers a pair or an `Option`; products and sums |
| 13 | [Records](records.md) | a record is a function on its labels; `with`; the zero |
| 14 | [Tables](tables.md) | a table is a function on `0..len-1`; a position is proven; walking one; a rule; a segment |
| 15 | [Working with tables](table-work.md) | functions over tables, and one for tables of any kind; bytes are a table |
| 16 | [Searching a table](search.md) | thirty steps to search a billion: binary search, and what is proven of it |
| 17 | [Tables of records, and grids](rows.md) | rows, lists and grids held as positions, with no pointer |
| 18 | [A cell](state.md) | `var`, and what a cell really is: a name for each state; a function over a cell; a loop with no variable |
| 19 | [Buffers](buffers.md) | a table written one position at a time; freezing; the sieve; a buffer and a count |
| 20 | [Lending a buffer](lending.md) | one name that writes; `inout` |
| 21 | [Maps](maps.md) | a table with keys you choose, integers or text; a capacity is a promise; a lookup that may miss |
| 22 | [A map as a value, and taking a key out](map-values.md) | a map handed on; `remove(m, k)`; a loop on what may be missing |
| 23 | [Failures](failures.md) | a failure is a value; `try`; failure in a loop |
| 24 | [Results that must be used, and giving up](results.md) | `relevant`; `expect`; the world can say no; failures of your own |
| 25 | [Modules](modules.md) | a file is a module; `use`, and a name that says where it came from; `pub`; the file you run and the files it uses |
| 26 | [A whole program](whole.md) | one real program read line by line |
| 27 | [A second program: counting words](words.md) | a program that collects: a map, a sort, and an argument from 1986 |
| | **2. Under the program** | |
| 28 | [Staging](staging.md) | the seven stages, each with a program it stops; a function is a value, β, δ, what is computed and what waits, what reaches the host |
| 29 | [Names and their scope](scope.md) | parameters; bound and free; shadowing; a name means what it meant where it was written; a block is a function applied |
| 30 | [Functions as values](function-values.md) | functions as arguments and results; how often an argument is worked out; Ω; a λ's header; a function with an effect in it |
| 31 | [Everything from nothing](church.md) | booleans, numbers and pairs made of functions alone |
| 32 | [Definitions](def.md) | a file's definitions are a set; which meaning a name has; the target's own beats a definition; no definition mentions itself |
| 33 | [Modules, staged](modules-staged.md) | where a name lives; the target can supply it |
| 34 | [What the compiler may move: effects](effects.md) | what the compiler may not drop, copy or move; one word, `pure`, in the target's file |
| 35 | [A choice made while compiling](choice-staged.md) | `if` is not a function; a choice moves to where it is needed; a choice made while compiling; staging in a loop |
| 36 | [The machine's word](word.md) | intervals; what a test says of how a number is held; above the word; which word each target has |
| 37 | [The other half of the word](unsigned.md) | the unsigned word, the double word and ℤ; the midpoint bug that cannot be written |
| 38 | [Bits](bits.md) | the bits are the integer's: `&`, `|`, `⊕`, shifts, masks, sets of small numbers, packed fields |
| 39 | [Wrapping, on purpose](wrap.md) | wrapping is `mod 2ⁿ`, written where it is meant; what the machine may do early; the same past the word |
| 40 | [Doubles](doubles.md) | how a machine holds an exact number; a double is m × 2ᵉ; the processor's arithmetic as a rounding after every operation; what doubles may not do |
| 41 | [A double's text, and C's float](double-text.md) | the shortest decimal that rounds back; `num.F32`, a set inside `F64` |
| 42 | [Text underneath](text-under.md) | which numbers are characters; bytes to text and back; a property that survives joining; the host's own strings |
| 43 | [What data becomes](becomes.md) | a tuple is not a thing; what a variant becomes; the program's edge |
| | **3. Proving** | |
| 44 | [Claims](claims.md) | three ways of knowing; what gets proven; the first method, intervals |
| 45 | [Facts, and where they come from](facts.md) | the second method, facts, and how they combine; where facts come from; an invariant you state; a claim on a binding |
| 46 | [`ensure`, `∀` and `assert`](proofs.md) | `ensure`, `∀` and `∃`, `assert`; the set of what a function gives back; claims about a function |
| 47 | [Does it stop?](stops.md) | what the compiler asks of a loop whose measure it does not see, and how an invariant or an `assert` answers |
| 48 | [Claims about tables](table-claims.md) | a `∀` over a table's positions; the search, proven; a table a function fills, and what it leaves alone |
| 49 | [Sets of functions](function-sets.md) | a set of functions by its arrow; a record of functions with its laws; a law said once |
| 50 | [The edge of the method](edge.md) | what the methods cannot prove; sound and not complete; what a proof costs |
| 51 | [A type is a set](type-set.md) | a type is a set; `∪`, `∩` and `∖` on sets; a set given to a call |
| 52 | [Theorems with names](induction.md) | a theorem is a function that answers `()`; a function that calls itself is the logic's; saying what a thing is |
| 53 | [The sum of a table](sums.md) | a loop and its meaning; a fact about every sum; any operation, once; a power, quickly |
| 54 | [A sort and a sieve, proven](sorted.md) | what a sort promises; a sort that never compares; the sieve, with nothing to trust; what a proof may not do |
| 55 | [State machines](machines.md) | a state and a step; the states are a set; a claim every step keeps; true and still not kept; not stuck |
| 56 | [Every run at once](runs.md) | every run at once; one machine for another; every state searched, while compiling; it gets there |
| | **4. Many at once** | |
| 57 | [Processes](processes.md) | a function running on its own; `start`, `send`, `receive`; a death that touches no one else; a supervisor |
| 58 | [Time](time.md) | a message for later; to wait is to send yourself a message; what time it is; a message from outside |
| 59 | [What is proven of processes](process-proofs.md) | what is proven of a process; one meaning, many runs |
| 60 | [Two programs of processes](process-programs.md) | one process for each prime; a chat room read a function at a time, and run in thirty orders |
| | **5. Larger designs** | |
| 61 | [A function for every set](every-set.md) | `case S`, an arm for each way a set is made; a function that calls itself at a part's set; the text of any value |
| 62 | [Other functions for every set](every-set-more.md) | other functions for every set; a claim owed by each; what it costs, and what a set cannot say |
| 63 | [Notations](notations.md) | a keyword and a block of text, computed while compiling; a notation of your own; a text that is wrong |
| 64 | [Grammars](grammars.md) | a grammar is a notation that makes notations; JSON in nine lines; a block that holds the program's names |
| | **6. Hosts and targets** | |
| 65 | [Targets](targets.md) | what `io.print_line` is; the anatomy of a declaration; writing one; one name on several hosts |
| 66 | [A declaration is believed](declarations.md) | a declaration is believed, and what that has cost; `pure`; the four targets |
| 67 | [A function the host calls](callbacks.md) | a function of the program's that a host calls during one call |
| 68 | [Functions the host keeps, and objects](kept.md) | a function the host keeps; an object the host calls, a record of functions; Go's goroutines and channels |
| 69 | [What else a target says](target-says.md) | a value whose type the host reads; a double that may be no number; a host that throws; options as a record |
| 70 | [A target of your own](printer.md) | a target's file names its printer, a program in the language; the IR's text as words; one line of C for one value |
| 71 | [The printer, finished](printer-more.md) | what is open; a loop; the target's own names; running it; a printer is believed |
| 72 | [Memory](memory.md) | a value that changed; nothing changes under a name; the cheapest memory is none; lending two parts of one buffer |
| 73 | [Memory a host gives you](host-memory.md) | a host's answer is a window; what a host does with what you give it; an answer that holds what it was given |
| 74 | [Reading `↦`](points-to.md) | reading `↦` on a declaration and on your own function; when memory is given back; the three questions |
| 75 | [Calling C](c.md) | a C function by its prototype; a string for C; a handle is a type of its own |
| 76 | [A struct is a record](structs.md) | a struct is a record with C's layout; a buffer, an array, a struct, a list of strings, a pointer that may be `NULL` inside one |
| 77 | [Structs and tables that C writes](c-tables.md) | a struct C answers; C's `float`; a table is C's array, of numbers or of structs |
| 78 | [Functions Windows calls](windows-calls.md) | one function, many messages; a window procedure; a function Windows calls during one call; your own functions called from C |
| 79 | [Text from Windows](windows-text.md) | text from Windows; the clipboard; a handle that has to be closed; UTF-16; a text the compiler frees |
| | **Reference** | |
| | [Coming from another language](languages.md) | what other languages do about each chapter's subject |
| | [What is not built, and the decisions](not-built.md) | for each chapter: what is not here, what is not built yet, and the decisions behind what is |
| | [Edges](edges.md) | what tuples, variants, records and maps do not do, with the refusals |

**A larger program has a tutorial of its own**: [Windows programming in Oroboros](https://hamzamez.github.io/tinyretropad/) reads a whole text editor,
TinyRetroPad's translation ([its repository](https://github.com/hamzamez/tinyretropad)), in twelve lessons. It was this book's chapter "A text editor" until 2026-12-21.


The book was rewritten for the evaluator on 2026-12-07 (hamza: "a lot has change in the language,
it is a time for a rewrite of the book"): where chapters 2 to 6 said *reduction*, they now say
what the compiler does, which is run the program before its inputs exist and write down what it
could not do ([spec/eval.md](../spec/eval.md)). Every chapter was checked on 2026-12-07; `go run docs/book/check.go FILE` says how many blocks
each has.

**How a chapter is written** (hamza, 2026-12-01). The explanation and the stories go together: a
chapter tells where an idea came from and what went wrong without it, with programs that are
famous or historic where one fits, and many examples. A chapter's body links to no decision
record, finding or result document. Each chapter ends with **"Not built yet, and the
decisions"**: what is specified and not built, and the decisions behind the chapter, with their
links. A story is told only where its facts are known, and an example only where it was run.

**Renumbered six times.** On 2026-11-20 two chapters were added, Records and Calling C, and the
chapters after each moved up. On 2026-11-23 "From a file to a program" became chapter 0 and every
chapter after it moved up by one. On 2026-12-01 Maps was split from State and Proofs from Claims,
and two whole programs were added:

| the numbers of 2026-11-23 | the numbers of 2026-12-01 |
|---|---|
| 15 State §15.1–15.8, §15.10, §15.11 | 15 State §15.1–15.8, §15.9, §15.10 |
| 15 State §15.9 Maps | 16 Maps |
| 16 Failures | 17 Failures |
| 17 Claims §17.1–17.6 | 18 Claims |
| 17 Claims §17.7, then §17.8–17.12 | 19 Proofs §19.1–19.8, then §19.9–19.13 |
| 18 Targets | 20 Targets |
| 19 Calling C | 21 Calling C |
| 20 A whole program | 22 A ledger |
| | 23 Counting words, 24 A text editor |

On 2026-12-15 Induction was added as chapter 20, when the language had `spec` and `lemma`, and the chapters
after it moved up by one: Targets is 21, Calling C 22, A ledger 23, Counting words 24, A text editor 25. A
finding below that names one of those five by number names it by the number it had on the finding's day.

On 2026-12-20 Notations was added as chapter 23, when the language had them, and the three whole programs
moved up by one: A ledger is 24, Counting words 25, A text editor 26. A finding keeps its day's number here too.
The same day State machines was added as chapter 27, at the end, since it uses the proofs of chapters 18 to 20 and chapter 23's notations: nothing was renumbered.
On 2026-12-21 §9.9 got the program of its own story (hamza: the Vancouver index was told and a bank was shown): an index that drops its fourth digit beside one that rounds it, over a market that goes nowhere. The bank's interest example after it was removed (hamza: §9.6 says the same of ties, and better).
The same day Memory was added as chapter 28, at the end (hamza: "the one thing I was hoping to see but didn't is the memory model and how to reason about it"): it gathers what chapters 15, 16, 21 and 22 each say of memory, and adds a window that leaves, the call that ends a window, a buffer handed on, reading `↦`, and when memory is given back on each target. Chapter 27's last paragraph moved to it.

On 2026-12-21, later, the chapters after Induction were put in the order of what each leans on (hamza: notations and state machines
before targets), and A text editor left the book with TinyRetroPad, which has a repository and a tutorial of its own. Memory goes
after Targets, whose declarations half of it reads, and before Calling C, which leans on it. A finding below keeps its day's number.

| the numbers until 2026-12-21 | the numbers since |
|---|---|
| 21 Targets | 23 Targets |
| 22 Calling C | 25 Calling C |
| 23 Notations | 21 Notations |
| 24 A ledger | 26 A ledger |
| 25 Counting words | 27 Counting words |
| 26 A text editor | gone: TinyRetroPad's own tutorial |
| 27 State machines | 22 State machines |
| 28 Memory | 24 Memory |

On 2026-12-22 the book followed the compiler's step on memory (ADR 0261): §24.7's "Not on your own functions" became "On your own functions it is
proven", since `ensure r ↦ _` and `ensure x' ↦ _` now stand on any function and its body decides them (`code/memory/keep.oro`, the longest line kept
while the rest is read, and `no-keep.oro`, refused at the function and not at its caller); §19.5 gained "What a function leaves alone"
(`code/claims/packet.oro`: a length written first is still there after the body is written behind it, because the body was lent only its part);
§25.9's quote of `GetWindowTextA` has `b'` for the buffer the call left; and §18.4 names a third answer of a refusal's last line,
*not decided there either*.
Later the same day, with the compiler's batch whole: §17.5 gained "A failure put somewhere" (a result kept in a `var`, a record, a pair or a table
is owed, ADR 0262; `code/fail/first.oro` keeps the first failure of a list); §14.5 "A rule that does something" (a rule with an effect happens once
at each position, where it is written); and §25.9 "Text that Windows lends: the clipboard", `GlobalLock` and `GlobalUnlock` by `ensure p ↦ _` and
`where p ↦ _`, with a read after the unlock, a path that forgets it and a second unlock each refused, so §24's list of what is not built lost that
item and §24.7's table gained the `where` row. §19.10 shows a run that does not decide (`no-ones.oro`).
With Go's library joined (the same day, main's b6b40dd3): §24.5 gained "A window from a question", a table a pure call answers out of a host's object
(`code/memory/shelf/go.oro`, `no-look.oro` refused, `look.oro` and `copied.oro`); §23.5's last paragraph says when only an object's own calls end what
is known of it; and §17.5 shows a table of results made by a rule and never read (`no-table.oro`).

On 2026-12-23 six words left the language (ADR 0268) and the book's prose followed the code, which the compiler's session had respelled:
chapter 20 teaches a theorem as a function that answers `()` and has an `ensure`, where it taught `lemma`, and a function that calls itself
as a function of the logic, where it taught `spec`, and says how each is told by its shape; §15.6 has one mode, `inout`, for a buffer and
for a cell, where a buffer had `linear`, and says what a table's place lent may be used for; §23.6 says a function given to a host may be
kept unless the declaration says it comes back, `ensure f' ↦ _`, where it taught `kept`; chapters 3, 16, 22, 24 and 25 name the new
words. A reader of the earlier chapters 15, 20 and 23 reads those three sections again.
The same day a refusal decided after staging began to say its line (L199), `clamp, line 1: the body does not establish …` where it
said `clamp: …`: 146 quoted refusals in 23 chapters gained it and nothing else of them changed. Chapter 0's fourth step and §2's
reading of a refusal say that it opens with where it is; §15.6 writes a lent table handed back `(dst' ∈ S)`, with no mode.
Later that day (L200) what a table or a map holds began to be asked, and a part of a table became a value a choice or a loop may
carry. §11.1 refuses a choice between a pair and a number, and §11.12 two sets that carry each other; §14.8 has a part's own bounds
and a part that is chosen, and §14.10 the binary search that goes on with the half, with what it is in Go; §15.3 says what a buffer
is made of, a table made of `0` being of numbers; §16.1 says a map has one kind of key and one of value, and §16.6 that a header
claims no range of its keys; §22.5's lock loop lost its `invariant` line, which the compiler now finds in the step's header.
Then (L201) a constructor came to carry a pair, a record, a table or a map, and nine refusals were reworded. §11.6 has a pair in a
tag, §11.8 its pattern and §11.10 its slots at the edge; §12.8 a record in a tag and §12.9 what is left of one; §14.9 bytes in a tag,
with the Go that copies none; §16.5 a map in one. §12.10 lost "a variant cannot carry a record", and §14.11's rectangles in tables
are a choice now and no longer a debt. A constructor of several arguments, `'say(n, "a")`, and another module's `pub` set were
built with it and waited for their decision (ADR 0271).
After it (L202) seven quoted refusals became more exact: a table refused for an element says which entry (§14.9, §15.3), and a
refusal decided inside a `case` says the line of the `case` or of its arm (chapter 22's four, §25.6's one).
Then (L203) a refused program is told all its mistakes in one run. §0.3 shows three at once, and the one that is
not told because it only follows from another; no quoted refusal changed.
Last of that day (L204), ADR 0271 was accepted and its three items are taught. §11.6's rectangle is `'rect(Int, Int)`, made as
`'rect(3, 4)` and matched as `'rect(w, h)`, with the pair given whole and a circle given two numbers as its edges; §11.8 and §11.10
write it so too. §11.12 names another module's set, `shapes.Shape`, after the bare name is refused. §4.6 shows that what a block
defines ends at its brace, and that its own name hides its file's.
On 2026-12-24 (L206) a double got a text and a host's double a way in. §9.11 ends with "A double's text": `num.decimal` of a
double refused, the rule of the shortest decimal with Steele and White, Python and Java for its history, `double.decimal` on
three targets, and the text read back by an exact comparison; its closing "nothing prints a double yet" is gone. §23.7 has "A
double that may be no number", Go's `math.Sqrt` refused under `==` and read by `num.of_double`, and "The host's text, in a table".
The compiler's session had changed nine quoted refusals to name the function their line is in (L205), and chapter 23's browser
declarations; the sentences beside them needed nothing.
On 2026-12-24 (L207) Processes was added as chapter 26, the day they ran on Go, the browser and windows, and the two whole programs moved up by one: A ledger is 27, Counting words 28. A finding keeps its day's number. Chapter 26 is `start`, `send`, `receive`, `self`, `watch`, `Address(M)`, `supervise.keep`, `clock`, a sieve of one process for each prime and a room; §16.6 is `remove m[k]`; §13.5 has a loop's body that is not arms; chapter 17 what is known after an `abandon`; §23.6 Go's own goroutines, channels and `select`; chapters 1, 15, 17 and 22 no longer say that processes are not built.

On 2026-12-25 (L212) the book followed two batches of the compiler. §9.11 ends with "A narrower grid: C's `float`": `float(2, p, emin, emax)` is a format and a set, `F64` its instance at 53 and `num.F32` C's (`code/floats/`: three formats, a tenth as a float and as a double, the first whole number that is no float, a mean on three targets, and a product of two doubles whose two roundings are written); the Patriot's paragraph, told twice, is told once. §23.6 says whose a name is in a module of Go's, a capital Go's and a small letter ours, and "An object the host calls" ends with an object that answers objects of its kind, a handler of `slog`'s (`code/hosts/who.oro`, and `no-who.oro`, which names itself where it runs). §25.5 gained "A struct C answers", C's `div` and `lldiv` out of the C library of Windows, one answered in a register and one through a hidden pointer, and "C's `float`", `sqrtf`; §25.9 gained "Windows' other text: UTF-16", a function with no `A` form called through `stringapiset.wide`. §26.3 sends a number of sixty-one digits, and §26.8 waits on the one message `()`. Chapter 23 points at §26.8 for a function the host keeps that sends.

On 2026-12-25 (L213) the book followed the fourth batch, which mended its findings 375 to 379. §9.11's float says which formats are refused, a quadruple and a decimal one, in the compiler's new words (`no-quad.oro`, `no-decimal.oro`); that a result declared in `num.F32` is a claim like a range (`no-third.oro`, `third.oro`); and that the negative of a float is a float with nothing to round. §17.3 shows `try a = half(n)` refused before the working form (`no-bare.oro`). §24.5 ends with "A shelf under another name": what a host hands to your function is anyone's, with a program of four lines that the compiler before the batch answered `SECON` (`code/memory/desk/`, `no-shown.oro`, `shown.oro`). §25.5's `div` and `lldiv` say `pure` again.

On 2026-12-26 (L214) the book followed the fifth batch, which mended its findings 380 to 382 and wrote those mends into chapter 9 itself. §13.4 says what `s ++ "*"` in a loop costs, with Shlemiel the painter and the growing bytes the compiler now writes (`many-stars.oro`); §13.10 has the second limit of a loop run while compiling, a number past 2¹⁸ bits (`long.oro`). §23.3 ends with "A short name means one path", an alias given to two paths in a fragment (`code/hosts/alias/`, `code/hosts/named/`). §24.5 gained "A window read by a rule", whose entries are rounds (`no-entries.oro`, `entries.oro`), and "A function the host kept", which may run at any call that is not pure (`code/memory/todo/`, `no-kept.oro`, `no-kept-line.oro`, `kept.oro`); §24.7 shows `x' ↦ _` on a function of one's own refused where a table of the caller's keeps x, and proven with a copy (`no-first.oro`, `first.oro`). Writing them found 383 to 388, the first a wrong answer.

On 2026-12-26 (L215) the book followed the sixth batch, which mended findings 383 to 388 and wrote into chapters 18 to 20 and 25 what its own steps made untrue (a monoid as a parameter's set, a function of the logic that takes a function, six of Windows' functions that answer an `Option`). §26.12 gained "Asking for another run", `oro run -orders=30` and `-order=N`, with a program of two answers (`as-they-come.oro`), one of one (`summed.oro`), and the chapter's own room, which has two: the chapter had said that every run of its programs prints the same, and the tool showed otherwise. §26.8 says what is promised of two messages for later, and what is not (`in-order.oro` under `-order=1`, `by-due.oro`). §24.2 has finding 383 as the refusal it became, "A buffer put in a table" (`no-put.oro`, `put.oro`). §24.6 gained "An answer that holds what it was given", `ensure k ↦ x` over Go's `bytes.NewReader` (`code/memory/lent/`, four programs), and §24.8 "A host's object, ended for you", `implicit` (`code/memory/ended/`), which L215 placed in chapter 23: it needs `↦`, which chapter 24 teaches. §25.9 gained "What a program owes when it ends" (`no-dc.oro`, `dc.oro`, `dc-stop.oro`) and "A text that Windows makes and the compiler frees", a BSTR (`bstr.oro`, `no-freed.oro`). The checker has a directive more, `orders TARGET PATH N`, which runs `oro run -orders=N` with a limit of a minute and asks once more where it came to no end. Chapters 24 (94 blocks), 25 (141) and 26 (91) were run; findings 389 to 391 came of it.

On 2026-12-27 (L216) the book followed batches seven and eight, which made `io.print_line` answer `()` and took the `ignore` off 359 lines, mended finding 389, and wrote two sections in draft: a notation whose text holds the program's expressions, and a handle that has to be closed. Both are reworded here with their stories and more programs. §21.9 opens on the form that fails (`plain.oro`: a name in a block is letters), shows the Go that `say` leaves, one line of `+`, the two sets of names that never meet (`names.oro`), and "Who decides what goes in a hole": the *Phrack* article of 1998 and xkcd's boy of 2007, the school's query broken with `say` (`tables.oro`) and whole with a notation that quotes each hole (`quoted.oro`). The draft's sentence that a guard on the program's value is refused was not true of four programs and is out (finding 394). §25.9's section is "A handle that has to be closed", with Task Manager's column and Russinovich's seventeen million, and a third program, closing in both arms, refused (`no-both-arms.oro`); "What another function ends" follows it, on `FindClose` and the 114 kinds, with a heap closed as a file (`no-heap.oro`), destroyed (`heap.oro`), and the process's own, which is not the program's to destroy (`no-own-heap.oro`). The passages of L215 in chapters 19 and 20 have their stories: Haskell's laws on a page, the largest of a table, which is no monoid over the integers and is one over `Nat` (`no-largest.oro`, `largest.oro`), a subtraction given a unit and caught by the second law (`no-minus.oro`); and in §20.3 MapReduce and Steele's talk, with a table folded in two halves and the claim proven by calling `split` at the cut (`halves.oro`, `no-halves.oro`). §6.1 points at §2.4 for `()`, and `walk.oro` lost a `; ()`. Finding 391 has its cause, off a dump of the process that was still waiting: `-orders` read standard input to its end, and a pipe nobody closes has none. Chapters 6 (40 blocks), 19 (124), 20 (74), 21 (59), 23 (141) and 25 (155) were run with the compiler of 898c3067e, none failed. Writing them found 392 to 394.

**The findings below name chapters and sections by the numbers of 2026-11-23**; the result
documents and the ADRs keep the numbers of their day. Nothing specified and not built gets a
chapter (concurrency); each is named in the last section of the chapter it
would belong to.

```bash
go run docs/book/check.go docs/book/choice.md      # from the repository's root; any written chapter
```

[check.go](check.go) pairs each fenced block with the directive on the line before it (an HTML
comment naming a file, a `gen`, an `oro`, a `core`, an `ir`, an `intervals`, a `build`, a `run` or a
`portable`), runs it, and compares; a block with no directive is counted and reported, not passed. **A
block of Oroboros is fenced as ```` ```oro ````** (2026-12-09; the VS Code extension highlights it, in Markdown
too, and the site's highlighter reads the same tag); emitted Go, JavaScript, Java and LLVM IR keep their own tags, and
what a tool prints has none. The checker does not read the tag. It
was trusted after planted faults failed: three in chapter 0 (a false core term, IR line and proof
count, one per directive added for it, 2026-11-23), seven in chapter 1, six in chapter 2, six in chapter 3, seven in chapter 4, seven in chapter 5, nine in chapter 6, ten in chapter 7, eleven in chapter 8, fifteen in chapter 9, fourteen in chapter 10, twelve in chapter 11, thirteen in chapter 13, sixteen in chapter 14, fifteen in chapter 15, thirteen in chapter 16, thirteen in chapter 17, ten in chapter 18 and ten in chapter 20, covering each kind of directive; and a block with no line to compare, empty or `…` alone, which passed whatever was printed until 2026-12-25 and fails now (no chapter had one). `cmd/check`'s
book step runs it over every chapter.

**What staging leaves is printed in J**: `oro stage` writes each export's normal form in the surface's
notation (`core.ShowTerm`, [spec/j.md §6.1](../spec/j.md)), where `oro stage -core` writes the core term.
**A source the reader refuses is not `.oro`**: `core`'s `TestEveryCorpusFileReadsInJ` requires every
`.oro` file in the repository to read, so an example whose refusal is the reader's ends in
`.oro.txt`. A `no-….oro` reads, and is refused by a later stage.

**Chapters 2–6 teach staging**, and their examples run against
[`targets/tutorial.oro`](../../targets/tutorial.oro), a target that exists to teach: it spells
arithmetic `+ - * /` so a chapter need not also be about module paths, and it declares `f`, `g`,
`h`, `x`, `y`, `z` as primitives so staging has to write a call down exactly where a lesson wants it to.

```bash
oro stage -target=tutorial FILE.oro
```

That a teaching target is *possible* is the thesis in miniature: the normal form is a parameter, so
choosing where staging stops is choosing a target.

Chapter 1 uses the real targets, not the teaching one: its sources are in [code/tour/](code/tour/),
compiled with `oro gen`, built and run with `oro run`, and asked of every target with `oro check -target=all`. A file
named `no-…` is meant to be refused, and the chapter prints the refusal. The chapter it replaced was
about s-expressions, the notation before J, and is in git at `a50bd47`.

Chapters 18 to 20 use `oro gen` and `oro run` rather than `oro stage`, because the checker lives at the
emission boundary and the teaching target emits nothing. That is the lesson, not a workaround.

Chapter 4's library files are real and live in [code/](code/). Its examples run against two
targets — `tutorial` and `tutorial-native`, which is the same file plus one capability — because
the four cells cannot be shown with only one.

## The 2026-10-06 verification pass

A harness re-ran every paired source/output block in the book against the compiler. **Chapters 2–5
had drifted in 38 places**, and the drift had one dominant cause and three others:

| cause | what changed | where |
|---|---|---|
| **integer folding** | `(* 7 7)` now reduces to `49`. A fold is a promise that compile time and run time agree bit for bit ([ADR 0009](../decisions/0009-staging-preserves-results.md)), and the teaching targets declare a word, so they fold | 31 outputs across chapters 2–5 |
| **hygiene** | the residual's binders are named apart, so a shadowed `n` comes back `n1` and a second `_` comes back `_1` ([ADR 0036](../decisions/0036-a-residuals-binders-are-named-apart.md)) | chapter 2 §2.5, chapter 5 §5.9 |
| **booleans became literals** | `true` and `false` are term kinds, not names ([ADR 0017](../decisions/0017-booleans-are-in-the-language.md)), so chapter 3's Church-boolean section was **refused outright**, not merely different | chapter 3 §3.11 |
| **the portable layer was deleted** | `num/f64` and `num/int` are gone ([portable-2026-09-29](../../gauntlet/results/portable-2026-09-29.md)), so chapter 3's two-target showcase on `-target=go` and **all of chapter 6** stopped running | chapter 3 §3.7, chapter 6 |

What the repair taught, and it is the reusable part:

> **Folding hides exactly the lessons this book is about.** δ duplicating a definition, β sharing an
> argument, one source specialising to two residuals — each is a claim about the *shape* of what
> reduction leaves, and each is invisible when the shape is a number. The teaching targets supply
> `h`, `x`, `y` and `z` precisely so a lesson can show a shape, and the repaired chapters use them
> wherever the shape is the point. Chapter 3's `(def one 1) (def two (+ one one)) …` reduced to `4`
> and taught nothing; with `h` it reduces to `(h (h 1 1) (h 1 1))` and `two` is visibly there twice.

Five more findings, from running things rather than reading them:

1. **`targets/tutorial-native.oro` was mojibake.** Three comment lines held `â€¦`, `â€”` and `Î²` —
   UTF-8 bytes re-encoded as if Latin-1. Repaired. A comment carries no meaning
   ([ADR 0024](../decisions/0024-comments-are-erased.md)), which is exactly why nothing had noticed.
2. **Chapter 4's `noisy-lib.oro` did not exist.** The chapter showed a library file inline and the
   README claimed its files were real; it was the one that was not. Now
   [code/noisy-lib.oro](code/noisy-lib.oro) and [code/noisy-prog.oro](code/noisy-prog.oro).
3. **An impure primitive's application is folded anyway.** On
   [targets/tutorial-sloppy.oro](../../targets/tutorial-sloppy.oro), where `*` is declared impure,
   `(* 1 2)` reduces to `2` and `((fn (n) 7) (* 3 4))` to `(let 12 (fn (n) 7))` — the binding kept
   because the primitive is impure, the call itself evaluated away because the fold is a property of
   the language's integer operators and does not consult the purity bit. The `let` left behind binds
   a constant. Recorded in chapter 5 §5.10 as a question, not fixed: nothing in the corpus declares
   arithmetic impure, and which of the two decisions should give way is a design call. **Answered
   2026-11-15** ([ADR 0114](../decisions/0114-a-fold-is-an-equation-between-pure-terms.md)): a fold
   is an equation between pure terms, so `(* 1 2)` stays a call there, and the rewritten chapter
   (now 5, §6.13) shows it.
4. **The closure refusal prints `#1.0`.** `gen: clo-mk: lowering: a λ in value position is a closure
   (callbacks.md): (fn (v) (* v #1.0))` — an internal bound-variable spelling in a user-facing
   diagnostic. Two of chapter 3's diagnostics had the same bug and were fixed when it was written;
   this one is in the IR's lowering and is still there.
5. **`core-0.md §2` says "six term kinds".** There are seven — `true`/`false` is the one it predates,
   and its grammar's `literal` production omits them. [state.md §1](../spec/state.md), which is read
   off the code, says seven. Not edited here, because core-0 is a spec with its own conventions.

The harness itself is three dozen lines and worth keeping: it pairs each ```` ```lisp ```` source
block with the following block that begins `⟶`, runs the source, and diffs. It would have caught
all 38 at any point in the last fortnight, which is the argument for running it when a chapter is
touched.

## For the writer

The specifications are in [docs/spec/](../spec/) and are the authority. A chapter must not
contradict one, and where a chapter simplifies it should say so. Writing chapter 2 found two real
bugs — a parameter list could repeat a name, and could bind a qualified one. Chapter 3 found four
more: `(def a.b …)` was accepted and unreachable, an `export` or a `sig` naming nothing was
silently dropped, and two diagnostics printed `#1.0` instead of the names the source used. That is
six bugs from two chapters. Reviewing the finished chapter then produced a seventh finding and an
ADR: recursion reduced but could not build, which is a promise the language does not keep, so it
is now rejected outright (ADR 0014).

Chapter 4 found four more: a library file's extra modules were visible only after something else
imported it — load-order-dependent meaning, which is the one thing a module system exists to
prevent — and three diagnostics named the wrong half of a qualified name. Chapter 5 found one
more, and a good one: the emitter recomputed a statement's value instead of binding it, so
`fmt.Println((strings.Fields(s)))` was followed by `return (strings.Fields(s))` — the exact
duplication the chapter is about, one layer below the chapter.

Chapter 6 found two. A `sig` was checked in both directions and then **thrown away**, so a program
whose claim had just been verified was refused for want of a type the claim stated. And an
assumption outside the decidable fragment was dropped rather than propagated, so the diagnostic
reported `known: nothing` about a program that plainly declared a `where`. Thirteen bugs from five
chapters.

The tour (chapter 1, 2027-13-11) found seven, by writing each example the way a newcomer would
first. None is fixed here; each is a defect or a question for its own step. **Planned 2026-11-15**
(README.md's "Current work"): the wrong answers, 1, 2, 10, 15, 17, 19, 20 and the 10-06 pass's 3,
were its item 3, and are **fixed 2026-11-15** ([bookfix-2026-11-15](../../gauntlet/results/bookfix-2026-11-15.md),
each with a planted fault); the surface's promises and the diagnostics, 3–7, 9, 11–14, 16, 21 and
the 10-06 pass's 4–5, were its item 4, and are **fixed 2026-11-15**
([surface-2026-11-15](../../gauntlet/results/surface-2026-11-15.md)), except 7's range payload, refused
now in J until a constructor has a contract. 8 and 18 were fixed with their chapters.

1. **`len(s)` of a `String` compiles, to three different answers**: Go's `len` (bytes), and `.length`
   on JavaScript and Java (UTF-16 units). [state.md §3](../spec/state.md) says string length is not in
   the language because the hosts disagree. `s[0]` is likewise taken as an indexing with an
   obligation, not refused as text.
2. **A dropped `relevant` value is accepted when a definition of the program made it**:
   `half(n); 0` and `r = half(n); 0` compile, with `half` returning a `result.Result`. A host call's
   result dropped the same way is refused (`examples/errors/discard.oro`).
3. **A big value passed to `io.print_int` is refused by the IR's verifier in its own words**:
   `IR_P does not verify: W5: %14 is big and flows into io.print-int's argument 1, which is int`.
4. **`x := e` on a name bound with `=` is refused as a store into a table**: *a store writes into 1,
   which is a frozen table*, where the fault is that `x` is not a `var`.
5. **`-n` on a variable is refused** (`` `-` takes 2 argument(s), given 1 ``), though j.md §3 lists
   prefix `-`; only a literal's sign reads.
6. **A table by a rule as an export's result is refused in the IR's words**, *a table rule that was
   never allocated*, with `#0.0` in the term it quotes; bound with `var` it compiles.
7. **Three diagnostics quote the notation J replaced or an internal name**: a variant's payload that
   is a range (`` `(ok int)`; got (circle (int 0 1000)) ``), the closure refusal's `#1.0` (finding 4
   of the list above, still there), and the word-overflow hint's `acc + t(i)` for `t[i]`.

Chapter 2 in J (2026-11-10) found one in the reducer, fixed with the chapter, and three more left
as they are:

8. **β dropped a binding that was read, and left its variable unbound** (fixed). In
   `fn(n) { fn(m) { fn(n) { h(m, n) } }(n) }(x())`, the chapter's capture example, the residual was
   `fn(n1) { h(n, n1) }` with no binding of `n`. `occurrences` opened each λ by its hints and read a
   parameter spelled like the name as shadowing it, so β's recount counted no use and dropped the
   binding as pure and unread. It now reads the closed body, as `subst` does
   (`TestABindingIsKeptUnderABinderOfItsSpelling`); emission is byte-identical. The lesson is
   CLAUDE.md's own, *a context keyed by name is captured by the name alone*.
9. **A telescope in a program's header is refused**, `fn at(a ∈ Array(Int), i ∈ 0..len(a)-1)`:
   *sig at: (int 0 (- (len a) 1)) is not a type*, in the notation J replaced. j.md's status lists a
   telescope as built.
10. **A result declared `()` accepts a body that yields a value**: `export fn nothing(n ∈ 0..9) () { n }`
    compiles and returns `n`.
11. **The step limit's message quotes a core term**: *last term head: (fn () (fn (k) k))*. Shown in J
    since surface-2026-11-15, and still a term the program never had, the identity for Ω: the
    innermost subterm re-wrapped by its binders. **Fixed** 2026-11-23 (chapter 2's audit): the
    message quotes the outermost application it was reducing, Ω itself, and `Y(f)` for chapter 3's.

Chapter 3 in J (2026-11-15) found three, none fixed:

12. **A pure binding nothing reads is left in the residual.** With `fn pair(a, b) { fn(sel) { sel(a, b) } }`
    and `fn snd(p) { p(fn(a, b) { b }) }`, `snd(pair(x(), y()))` reduces to `{ a = x(); y() }`: the
    argument was bound because its use stood under a λ, and the binding is kept after the use
    reduced away. The same before and after item 8's fix.
13. **A constant in a header's range is refused**, `export fn small(n ∈ 0..1000) (0..cap)` with
    `cap = 100`: *sig small: (int 0 cap) is not a type*. The same refusal as item 9's telescope: a
    range's end in a program's header takes literals only.
14. **A top-level value with a claim is refused by the reader**, `cap ∈ 0..100 = 64`: *"cap" begins
    no declaration*. j.md §2.2 gives `value_decl ::= binder "=" …`; only a target file's host
    constant reads so.

Chapter 4 in J (2026-11-15) found three, none fixed:

15. **A declaration outside the `module` blocks of a file that has them is read into the last
    block.** `module inner { … }` followed by `export fn run(u) { inner.k(u) }` names the export
    `inner.run` and refuses it, *inner is not imported*; written before the blocks, it is refused as
    *module inner exports run, which it does not define*. A block's `{ }` closes its scope in J's
    grammar (j.md §2.1), and the core's `(module X)`, which D makes of it, runs to the next one.
16. **A module file with `_` in its name cannot be used.** `use zz_b7` looks for `zz-b7` (σ_J⁻¹), so
    `zz_b7.oro` is unreachable, and the refusal suggests the `use` that fails.
17. **`use Geometry` finds `geometry.oro` on Windows**, whose file system ignores case; the same
    program is refused where it does not.

Chapter 5, Choice (2026-11-15), found one in the reader, fixed with the chapter, and three left:

18. **A guarded choice with no `else` read its last guard as one, and an arm after `else` crashed
    the reader** (fixed). `case { c -> 1; d -> 2 }` answered 2 where neither guard held, and
    `case { else -> 2; c -> 1 }` was a nil dereference in D's chain. The reader checked W4 for a
    loop's arms and not a `case { … }`'s; it now does (`TestAGuardedChoicesLastArmIsElse`);
    emission is byte-identical, so no corpus program relied on it.
19. **A one-armed `if`'s unit passes as an integer.** `export fn f(c ∈ Bool) (Int) { if c { 1 } }`
    compiles, and returns 0 where `c` is false. The same family as item 10.
20. **`true = 1` at a file's top level is accepted and ignored.** The literal stays `true`.
21. **The equality refusal names a deleted host operation**: *name it: go.`==`, js.`===`,
    java.`==`, x64.sete*, and `x64` went with MASM.

Chapter 6, Effects (2026-11-15), found none in the compiler and leaves one question, **decided and
built 2026-11-15** ([ADR 0116](../decisions/0116-a-statement-whose-value-is-a-function-is-refused.md),
[chapters56-2026-11-15](../../gauntlet/results/chapters56-2026-11-15.md)): the statement is refused,
`ignore(f)` its discard:

22. **A function named with no parentheses, on a line of its own, vanishes without a word.**
    `io.print_line` between two prints compiles and prints two lines; `shout; 7` reduces to `7`.
    It follows from the rules (a function is a value, a pure statement is dropped), and it is the
    likeliest mistake a newcomer from C makes. A question, not a defect: should a statement whose
    value is a function be refused, as Go refuses *f evaluated but not used*? Chapter 6 §6.11
    teaches it as a trap.

Chapter 7, Integers (2026-11-15), found seven, none fixed; the chapter avoids each. **Planned
2026-11-15** with chapter 6's (README.md's "Current work", item 5), and **fixed 2026-11-15**
([chapters56-2026-11-15](../../gauntlet/results/chapters56-2026-11-15.md), each with a planted
fault): 23–28 build or are refused for their true reason, and 29 is deferred until a program needs
it. Read against the decisions, 27
and 28 are defects, not questions: ADR 0033 refuses Go's version of 27, and ADR 0079 item 4 decides
28 (a value above the word reaches the word where its fact is inside it):

23. **A product of naturals is not proven a natural.** With `fn square(n ∈ Nat) (Nat) { n * n }`,
    `square(square(10^20))` is refused: *square requires 0 <= { n1 = 100000000000000000000;
    the("int 0 +inf", n1 * n1) } at a call, which does not follow*. The obligation is nonlinear,
    the fact (a square is not negative) is not derived, and the message prints a core term.
24. **An export with no declared result may not yield a tuple of computed values.**
    `export fn ops(a ∈ 0..100, b ∈ 1..100) { (a + b, a - b) }` is refused, *declares 1 result(s)
    and does not produce them: the body yields 2*, while a tuple of literals with no declared
    result is accepted and returns several values.
25. **An empty range's refusal is in the notation J replaced**: `n ∈ 9..0` gives *sig emp: (int 9
    0) is not a type*. The same family as items 4, 7, 11 and 21.
26. **Two of JavaScript's refusals say the wrong thing.** `export fn third(n ∈ 0..2^60) (Int)
    { n / 3 }`: *an operand of div, [0, 1152921504606846976], may be negative*, of an interval
    that starts at 0. And `(lo + hi) / 2` over `0..2^63-1`: *the result of `>>` lies in [0,
    2147483647]*, an interval the program does not have. Both refusals may be right; their
    reasons are not the ones printed.
27. **On JavaScript a declared `Int` result can be a `BigInt`.** `export fn medium(n ∈ 0..2^31)
    (Int) { n * n }` is accepted there, computed as a pair of 32-bit digits and returned as a
    `BigInt`; `(n ∈ 0..2^53-1) (Int) { n + 1 }` likewise. On Go the analogous program, a result in
    the unsigned word declared `Int`, is refused (*held in the UNSIGNED word, not an `Int`*). A
    question: which of the two is the rule at an entry point? **Answered** 2026-11-21 (ADR 0147
    item 3): a result declared `Int` is ℤ, held as its values are, so `medium` returns a `BigInt`
    on JavaScript and the word on Go, whose 2⁶² fits. A result in the unsigned word from an
    unsigned parameter, `(n ∈ 0..2^64-2) (Int) { n + 1 }`, is still refused on Go and the JVM:
    U₆₄ ↪ ℤ is not built (u128-2026-11-19).
28. **A value above the word cannot come back into it.** `square(n) / 2^40` with `n ∈ 0..2^40`
    and a result declared `0..2^40` is refused as *WIDER than the word*, though its value fits.
    The message spells `decimal` (it is `decimal` in J) and cites `docs/unbounded-rung.md`. A
    question for the plan: a narrowing a claim could consent to, as a claim consents to the
    widening.
29. **No digit separator, and no binary literal**: `1_000_000` and `0b101` are refused by the
    reader as two tokens. A question, not a defect; j.md does not promise either.

Chapter 8 (2026-11-16) found seven, none fixed, each avoided in the chapter:

30. **A file named after a target, beside the source, is read as that target.** With a `js.oro`
    in the program's directory, every build of a neighbour for `js` fails: *js.oro: line 1:
    "export" begins no form of a target file*. The program's directory is searched for the target
    before `targets/`. The chapter's file is `narrow.oro` for that reason.
31. **JavaScript's refusal of a bit operation on an unbounded operand gives a reason that is
    false.** `export fn low(n ∈ Int) (0..255) { n & 255 }`: *the result of `&` lies in [0, 255],
    and target js computes `&` only where the result is proven in one of -2147483648..2147483647,
    0..4294967295*. [0, 255] is inside both. With `n ∈ -2^63..2^63-1` the message is the true one,
    *an operand of and is held in arbitrary precision*. The family of item 26.
32. **An unsigned 64-bit value at a JavaScript export is refused for a `>>` the program does not
    have.** `export fn mix(a ∈ 0..2^64-1, b ∈ 0..2^64-1) (0..2^64-1) { a ⊕ b }`: *the result of
    `>>` lies in [0, 4294967295], and target js computes `>>` only where …*. The refusal may be
    right (JavaScript has no such number to pass); the reason is the pair expansion's, not the
    program's. Inside a program the same value works, and chapter 8's `hash64.oro` runs there.
33. **A value in the unsigned word cannot be printed whole.** `io.print_int(h)` with
    `h ∈ 0..2^64-1` prints on windows, and on Go is refused by the verifier in its own words,
    *IR_P does not verify: W5: %13 is u64 and flows into io.print-int's argument 1, which is int*
    (item 3 fixed this for a big value, not for U). `decimal(h)` is refused on all three as
    *WIDER than the word*. The chapter prints `h >> 32` and `h & 0xFFFFFFFF`.
34. **`mod` of a value in the unsigned word is refused where `%` compiles**, on Go:
    `(a * b) mod 7` with `a, b ∈ 0..2^32-1` is *held in the UNSIGNED word, not an `Int`*, and
    `(a * b) % 7` is accepted. And `(a * b / 3) mod 2^64` over `0..2^64-1` is refused with the
    advice *reduce it with `mod 2^64`*, which the program does. **Fixed** (2026-12-12, the compiler's
    session, exchange L85).
35. **A shift count declared `Nat` is refused**, *an operand of shr is held in arbitrary
    precision*, though integers.md §0b gives `>>`'s count no upper bound; `k ∈ 0..1000` compiles.
    A question: a count past the word is decided by saturation, so the count's representation
    need not matter.
36. **Two small ones.** There is no way to print a `Bool` (`io` has no `print_bool`; the chapter
    defines `bit`). And `export fn f(k ∈ 0..64) (0..2^64) { 1 << k }` is refused with `big-of` in
    the message, a core name (it is the family of item 28's `decimal`).

Chapter 9 (2026-11-16) found eight, none fixed, each avoided in the chapter:

37. **`÷` on exact numbers does not compile for Go or windows.** `round(Int, c ÷ 3, 'down)` with
    `c ∈ 0..10^9`, and `round(D(2, 0..100), 100 ÷ 3)`, are refused by the printers: *the target
    has no spelling for neg* (Go), *for (neg exact)* (windows). JavaScript and the JVM compile
    them. So the chapter's two `÷` programs on decimals, `split.oro` and `quotient.oro`, run on
    JavaScript only, and the chapter says so. `÷` under a rounding onto `F64` is unaffected. **Fixed** 2026-11-29 ([quotients-2026-11-29](../../gauntlet/results/quotients-2026-11-29.md)): the pass wrote a negation of its own, where the language's −x is 0 − x; a constant divisor's sign is decided when compiling.
38. **JavaScript prints `--7` for a rounded quotient of a negative literal.**
    `round(Int, -7 ÷ 2, 'zero)`, or the same through a function called with `0 - 7`, emits
    `v = (--7);`, which is not JavaScript; `build` catches it only because it runs `node --check`.
    The chapter divides positive literals. **Fixed** 2026-11-29, with item 37.
39. **Three comparisons of one folded double do not verify.** `x = round(F64, 0.1)` followed by
    `x > 0.1`, `x < 0.1` and `x == 0.1` in one `main` is refused with *IR_P does not verify: W6: π
    … which its arm's guard %6 = false does not imply (Theorem E)*. Any one of the three alone
    compiles and answers correctly. **Fixed** 2026-11-16 ([bookfaults-2026-11-16](../../gauntlet/results/bookfaults-2026-11-16.md)): one constant, ⌈q⌉, for all four relations, so a branch's π is its guard's literal.
40. **A double compared with a rounded decimal crashes the compiler.**
    `round(F64, 1 ÷ 3) < round(D(18, 0..1), 1 ÷ 3)` on JavaScript: a nil dereference in
    `core.showAt`. numbers.md §6.2 says this comparison is refused. **Fixed** 2026-11-16 ([bookfaults-2026-11-16](../../gauntlet/results/bookfaults-2026-11-16.md)): refused for its reason, the message no longer showing an absent term.
41. **`round` onto `Nat` or `0..`.** `round(Int, 5.5)` and `round(0..10, 5.5)` are integers.
    `io.print_int(round(Nat, 5.5))` is refused with *a rounding is N, but Int is required here*,
    and `x = round(0.., 5.5)` with *round onto Nat: a rounding's set is a grid restricted to an
    interval, D(k, lo..hi) or a range*, though `Nat` is a range.
42. **`num.decimal` on JavaScript, and a numerator past 2⁵³.** `num.decimal(x, 18)` is refused
    there: *mod of a value held in the unsigned word as a pair, by 10, not a power of two: not
    built*; small `k` works, so `sum.oro` and `ring.oro` run on Go and windows. And a decimal
    whose numerator passes 2⁵³ (`n * 0.01 + 0.005 < 3`, `n ∈ 0..10^15`) is refused on JavaScript
    as *a comparison of a value held in the unsigned word as a pair is not built*, not as an
    operation outside the word, so `portable` reports a wall where the reader expects a width. **Fixed** (2026-12-12, the compiler's session, exchange L85).
43. **A double cannot be printed.** `num.decimal(round(F64, 0.1), 3)` is refused with
    `num.digits`'s internal obligations (*requires 0 <= a / 1000 …*), and no library renders a
    double (the gauntlet's wall G5). The chapter compares doubles with exact numerals instead.
44. **Messages.** `3.5 / 2` and `2.0 << 1` say *a float literal is F64, but Int is required
    here*: a literal is an exact number (numbers.md §1), and the same refusal on `7 * 0.5` says
    N. The doubles' refusals name parameters `#0.0` and `#0.1` (item 7's closure names). A bare
    `1 ÷ 3` passed to `num.decimal` is refused with `num.digits`'s obligation instead of the `÷`
    rule. `0.5 + 0.5` at `io.print_int` on windows is refused inside the printer's own loop: *in
    again's argument 1: in a store's value: … m is N*. And `round(F64, 1e400)` prints all 401
    digits of the literal.

One thing compiles that the specification says is not built: `export fn f(p ∈ D(2, 0..1000))`
takes `p` as its numerator, an `int`, on Go (numbers.md §9: "D at an entry point's boundary"
is not in step 1). The chapter's exports take integers and doubles only.

**The chapters after the fixes (2026-11-16).** With items 1–28 fixed, every chapter was re-run
(all nine pass) and the passages that worked around a fixed item were rewritten, seven planted
faults caught in the new blocks:
- 5: the tour's `abs` and chapter 7's `magnitude` write `-n`, and the two notes saying a name
  cannot be negated are gone;
- 13, 14, 25: chapter 7 §7.3 shows the empty range's refusal, a constant as a range's end, and
  a constant carrying its own claim (`limit.oro`, `no-limit.oro`, `no-empty.oro.txt`);
- 15: chapter 4 §4.6 says a block's scope ends at its brace and shows the `use` a declaration
  after the blocks needs (`after-blocks.oro`, `no-after-blocks.oro`), in place of the defect's
  note;
- 19: chapter 5 §5.9 shows a one-armed `if` refused at an `Int` (`no-one-arm.oro`);
- 22: chapter 6 states the refusal in the present tense.

Doing that found three more, none fixed:

45. **A claimed constant is checked only where it is read.** With `half ∈ 0..cap = cap * 2`,
    a program that never reads `half` compiles; one that reads it is refused under the reader's
    name, *integers-near-half: the claim half ∈ 0..100 is false*. ADR 0072 decides a declared
    result at its definition; a constant's claim is the same kind of statement. **Fixed**
    2026-11-18 ([deadclaims-2026-11-18](../../gauntlet/results/deadclaims-2026-11-18.md)): a claimed
    constant is a definition of no parameters, decided at its definition, read or not, and refused
    under its own name, *half: the claim half ∈ 0..100 is false: its value is 200*.
46. **A claimed constant is not folded.** `half - 5 <= n` with `half ∈ 0..cap = cap / 2` emits
    `v11 := (50 - 5)` on Go, where the unclaimed constant gives `45`.
47. **A refusal names a definition in the core's spelling**: `export fn one_or_nothing` is
    refused as *gen: one-or-nothing: the unit () is (), but Int is required here*. The family
    of items 4, 7 and 21.

Chapter 10, Text (2026-11-16), found five, none fixed, each avoided in the chapter:

48. **windows does not check `string_of`'s precondition.** `export fn any(n ∈ Int) (String)
    { string_of(n) }` and `wide(n ∈ 0..70000)` are refused on Go and JavaScript (*string_of's
    parameter c, declared in 0..1114111 …*, *requires n <= 55295 || n >= 57344*) and compile on
    windows, to a call of `@oro.string_of` on any i64. A soundness hole: a surrogate or a
    negative number reaches the encoder. The chapter's two refusals are shown on Go. **Fixed**
    2026-11-16 ([strings-2026-11-16](../../gauntlet/results/strings-2026-11-16.md), ADR 0117):
    windows' `string_of` is now a definition stating the scalars' domain, so both are refused there.
49. **A disjunction does not prove the hole.** `if n < 0xD800 || n > 0xDFFF { string_of(n) }`
    is refused, *requires n <= 55295 || n >= 57344 … known: … assumed (if (< n 55296) true
    (> n 57343))*: the assumption is the obligation, held as a core term and not matched. Two
    `case` arms, one per side, prove it, and the chapter's `hole.oro` is written so.
50. **`s[0]` on a string bound in a block is refused in the lowering's words**: with
    `s = "abc"`, *lowering: an application of "abc"*. On a `String` parameter it is item 1's
    message.
51. **Messages.** `++` was named `concat` (*in argument 2 of concat*) until ADR 0296. `utf8_decode` of bytes that
    are not valid says *requires utf8_valid(`array`(230, 151)), which is outside the decided
    fragment*, where the literal was decided and is false. `ascii(array { 72, 200 }, 0, 2)`:
    *a literal table's element 200 lies outside its declared element 0..127, which decides at a
    boundary (literal-elements.md)*. `'single'` in place of a string: *`single'` is not bound*.
    One failing `string_of` call reports *(2 obligations at calls fail …)* or 3.
52. **A join of two literals is not folded**: `"report" ++ ".txt"` reaches Go as
    `("report" + ".txt")`, and `string_of(99)` as `string(rune(99))`. Go folds the first itself;
    on windows each is a heap allocation at run time.

Teaching, not defects: nothing in the language takes a `String` apart (no length, index or
equality; strings.md §4, state.md), so chapter 10 says so plainly, and its only counting and
searching is `go/strings` in §10.12, marked Go-only by `portable`. §10.10 uses `array { … }`
three chapters early, as a way to write bytes down, and says so.

Chapter 11, Tuples and variants (2026-11-16), found one wrong answer and five smaller, none
fixed, each avoided in the chapter:

53. **Two payloads in scope are one name: a wrong answer.** With `set Maybe(T) = 'just(T) ∪
    'nothing` and `fn digit_of(c ∈ 0..127) { if c >= 48 && c <= 57 { 'just(c - 48) } else
    { 'nothing } }`,

        case digit_of(a) {
            'nothing -> -1
            'just(x) -> case digit_of(b) { 'nothing -> -1; 'just(y) -> 10 * x + y }
        }

    computes `10 * (b - 48) + (b - 48)`: for the characters `4` and `2` it prints 22 on Go,
    JavaScript and windows, where 42 is right. `oro -j` shows the residual:
    `#p = … b - 48; 10 * #p + #p`. Each constructor's payload is let-bound under the one
    spelling `#p`, and the inner binding captures the outer use; binding the two results to
    names first (`p = digit_of(a); q = digit_of(b)`) changes nothing. The same program with
    tuples for the results is right. It is CLAUDE.md's *a context keyed by name is captured by
    the name alone*, in sums.md §5's recount. **Fixed** 2026-11-16 ([capture-2026-11-16](../../gauntlet/results/capture-2026-11-16.md)):
    a `case`'s binders are fresh for its clauses (Barendregt's convention, ADR 0036), so 42; item
    76's `try` chain gives 22. Chapter 11 uses one payload at a time; chapter 16
    (`try` chains two results) cannot be written around it.
54. **A variant's name is no set at a parameter.** `fn warm(c ∈ Colour)` is refused, exported or
    not: *its header's parameter c names colour, which is no set: not one of the language's and
    not declared by target go (ADR 0073)*. `(Colour)` as a result's set compiles. A tuple at a
    parameter, `p ∈ Int × Int`, is refused in the notation J replaced: *sig take: prod(int, int)
    is a product, and a product is an ELEMENT type — a TABLE of them is `(array (tuple int
    int))`*. The chapter's functions over variants take a parameter with no set.
    **Fixed**: a variant's name (ADR 0165), and a product (ADR 0300, 2026-12-26).
55. **A `case` with a scrutinee needs `=`, which the tutorial target lacks.** `oro -j
    -target=tutorial` on `case s { 'circle(r) -> … }` with `s` unknown: *in area: `=` is not
    bound*. So the chapter shows a variant's reduction on Go's emitted code, not as a residual.
56. **A constructor's payload takes a set's name only**, by design (item 7), but a second
    payload is a reader's error with no reason: `'rect(Int, Int)` gives *line 1: "," where ")"
    was expected*.
57. **Unchecked shapes.** A pattern may omit a payload's binder, `'circle -> 1` for
    `'circle(Int)`, and compiles. `s = 'circle; 0` (a constructor never applied) compiles. A
    non-variant in an arm of a function whose result is declared a variant, `n == 1 -> 5` under
    `(Colour)`, is *lowering: an application of 5*; `case n { 'red -> … }` on an integer is the
    closure refusal with `fn(#t, #p)` in it.
58. **Messages.** A variant's name is printed in lower case (*case on light*, *variant list*).
    `set A = 'x ∪ 'y` and `set B = 'x ∪ 'z` in one module: *x is defined twice — sum b declares a
    variant of that name*. A pattern with two binders: *a clause pattern is a constructor, a
    constructor and one binding — `(ok v)` — or `else`; got (circle a b)*. `'circle(n, n)` and
    `(x, y, z) = (a, 1)`: *arity: expects 1 argument(s), given 2, in: fn(n) { fn(#p) { (0, #p)
    } }*. `p[0]` on a tuple: *lowering: an application of 0*. `(a, b) == (b, a)` and `'red ==
    'red`: *(#1.0, #1.1) is 2 values where one is wanted*. `'circle("big")` under a declared
    `(Shape)`: *p_f: its header declares result Int, and the body yields String*.

Also: `export fn unit(a ∈ 0..9) () { () }` emits a Go function returning `int`, `return 0`.

Chapter 13, `loop` (2026-11-16), found five, none fixed, each avoided in the chapter:

59. **On windows a `main` whose value is a loop's `()` does not lower.** `export fn main() {
    loop i = 1 { i <= 3 -> { io.print_int(i); again(i + 1) }; else -> () } }` builds on Go and
    JavaScript and on windows is refused: *lowering: an application whose operator is an
    application, and not an eliminator: loop row = 1 { … }(fn() { `windows/kernel32`.
    ExitProcess(0) })*. The run's continuation, exit(0) ∘ main, is applied to the loop. With a
    statement after the loop (`count.oro` ends in a `print_line` arm) it builds.
60. **`invariant` is not read.** j.md §2.8's grammar has `loop … invariant I { … }` and its
    status lists the loop as built; `loop i = 1, p = 1 invariant p <= N {` is *"invariant"
    where "{" was expected*. So a bound the interval analysis cannot find is stated as a guard
    that runs (§13.7's `p <= 4 * 10^17`), which is CLAUDE.md's "a clamp in a program is a
    missing proof", taught as the tool there is. **Fixed** 2026-11-16
    ([invariant-2026-11-16](../../gauntlet/results/invariant-2026-11-16.md)): `invariant I` is read
    and decided by Hoare's rule. §13.7's bound stayed a guard, because p · i ≤ N does not follow
    from p ≤ N: the invariant that carries it is p = (i − 1)!, outside the linear fragment;
    since ADR 0179 the product is bounded without it (item 63).
61. **A `case` on a loop's variant result must have arms of one type**, where the same `case`
    on a function's variant result need not: `'some(r) -> io.print_int(r); 'none ->
    io.print_line("no")` is accepted after `digit_of` (chapter 11's `maybe.oro`, where
    case-of-case removes it) and refused after a loop, *the branches of a conditional are Int
    and String*. Both are statements whose value nobody reads.
62. **`fib` and `fact` to the word's edge are refused on JavaScript for the wrong reason**:
    `b <= 4 * 10^18` there is *a comparison of a value held in the unsigned word as a pair is
    not built*, and an exported `fact` *a result is held in the unsigned word … declared Int*
    (item 42's family). The chapter runs them on Go and names no other target.
63. **The compiler's method for a product is the product of the bounds**, 20²⁰ for `fact(20)`,
    so `p * i` over `n ∈ 0..20` is refused though 20! fits. Not a defect (the result is a claim
    the analysis cannot make), and the chapter says so; recorded because the natural first
    loop after a sum is a product, and the reader meets the refusal on page two. **Fixed**
    2026-11-26 (ADR 0179, [claimabove](../../gauntlet/results/claimabove-2026-11-26.md)): a
    product along a loop is bounded by Theorem 3, the exact product of an arithmetic progression
    where the factor is a counter, so `fact(n ∈ 0..20)` in the word is proven and 0..21 refused
    with 21! as its bound; §13.7 rewritten, its guard gone.

Teaching: termination is reported and not required (*n of m loop(s) proven terminating*), and
the chapter shows a stuck loop compiling with *0 of 1* beside the halting problem. A loop of
static trip count is not unrolled (`three()` emits a loop), which the chapter uses to say what
the dynamic level is.

Chapter 14, Tables (2026-11-16), found six, none fixed, each avoided in the chapter:

64. **A tuple pattern on a table's element emits code that is not Go.** `export fn width(p ∈
    Array(0..100 × 0..100)) … { (x, y) = p[i]; again(i + 1, s + x * y) }` emits
    `v15, ok14 := v0[v7]` followed by `v14 := 1; if ok14 { v14 = 0 }`: a map's comma-ok read of
    a slice, and `x` taken as its success flag. With `Array(Int × Int)` it is refused, *cannot
    determine a type for the value of (read …), of type any*. `p[i][0]` and `p[i][1]` are
    right, and the chapter reads pairs that way. **Fixed** 2026-11-16 ([bookfaults-2026-11-16](../../gauntlet/results/bookfaults-2026-11-16.md)): the product's eliminator is its projections, k·i + j.
65. **Two `each` composed are refused.** With `fn each(f, t) { array { f(t[i]) : i ∈
    0..len(t)-1 } }`, `total(each(f, each(g, t)))` is *an index into a table given by a rule
    requires #req("an index into a table given by a rule", "index", "int 0
    9223372036854775807", i) < len(t) at a call, which does not follow*, with `i < len(t)`
    among the facts it lists. One `each` fuses, and the same two rules bound to names in one
    body fuse (`chain.oro`). So the chapter's library section composes nothing.
66. **A table of tuples cannot be written, and a table of tables not at all.** `array { (1, 2),
    (3, 4) }` is *lowering: (1, 2) is 2 values where one is wanted*; `Array(Array(Int))` and
    `array { array { 1, 2 }, … }[i][j]` are *lowering: an application whose operator is an
    application, and not an eliminator*. So chapter 11's promised rectangle and list are two
    parallel tables, which the chapter presents as the struct-of-arrays layout it is.
67. **Division has no sign fact, so binary search cannot be written as it is taught.** With
    `0 <= lo`, `lo < hi` and `hi <= len(t)` all among the known facts, `t[lo + (hi - lo) / 2]`
    is refused, *0 <= lo + (hi - lo) / 2 does not follow*: x ≥ 0 ⇒ x / k ≥ 0 is not derived
    (products.md §6 added k·(x/k) ≤ x and no more). **The midpoint is proven** 2026-11-16 (store-2026-11-16): div_floor's guard
    holds only under the loop's guards, and lang's facts are now instantiated where an obligation
    is, so both `lo + (hi - lo) / 2` bounds follow; chapter 14's `no-search.oro` was refused then for
    its arithmetic in the word. **Its arithmetic proven** 2026-11-21 (midpoint-2026-11-21, ADR
    0148): lo + ⌊(hi − lo)/2⌋ repeats lo, and the Omega test decides it in the word, so the search
    written as it is taught compiles (`search-plain.oro`, run on Go and windows), and the passage
    says so. `(lo + hi) / 2`, `>> 1` and a length-based
    form fail alike. The chapter carries the midpoint as a third loop variable under a guard;
    its termination is then *0 of 1 proven* (a measure of two variables), which the chapter
    argues by hand. The same gap refuses `grid[r * w + c]` at `0 <= r * w + c`.
68. **Segments and `alloc` at a boundary.** `t[lo:hi]` as an export's result with `where lo <=
    hi && hi <= len(t)`: *1 table allocation(s) cannot be proven to have a size in [0, …]:
    tabulate size [-1000000, 1000000]: below 0*, the `where` unused. With `lo ∈ Int`: *`a
    segment b[lo:hi]`'s parameter lo, declared in 0..2^63-1, requires lo <= 9223372036854775807*.
    And `sq = alloc(array { i * i : i ∈ 0..99 }); sq[n]` with `n ∈ 0..99`: *n < len(sq) does not
    follow*. The chapter uses a segment inside a body and does not teach `alloc`.
69. **Messages.** An out-of-range literal index prints the core's table, *`array`(2, 3, 5, 7,
    11)[5] is an indexing*; a rule's fact prints as *i < (len t)*. `map` and `table` are names
    of Σ_L, so the two natural names for this chapter's helpers are refused (*the program
    defines `map`, which is the language's own*); the chapter's is `each`. A guard `steps >=
    len(next)` is not taken as a trip bound where `steps >= 1000` is.

Teaching: chapter 10's and chapter 11's debts are paid here (bytes as a table; a variant
carrying a position), and chapter 13's guard-as-stated-bound returns twice (`len(t) <= 10^6`
in a header, binary search's second arm).

Chapter 15, State (2026-11-16), found a soundness hole and five smaller, none fixed:

70. **A store's position is not checked.** Each of these compiles, on Go, JavaScript and
    windows:

        var b := array { 0 : _ ∈ 0..n-1 };  b[n] := 1                       // one past the end
        var b := array { 0 : _ ∈ 0..n-1 };  b[i] := 1                       // i ∈ Int
        loop i = 0 { i <= n -> { b[i] := i; again(i + 1) }; else -> b }      // the off-by-one

    Go emits `v10[v0] = 1` and panics at run time (*index out of range [5] with length 5*);
    JavaScript's array grows; windows writes past the block. The same index in a *read* is
    refused (chapter 14). tables.md §6 says the obligation was needed "in three places", `build`
    among them, and maps.md §6 cites `(set stk sp …)` carrying `sp < cap`; nothing enforces it
    now. Chapter 15 §15.3 tells the reader of the gap in so many words, and every store in its
    examples is under a guard that would prove it. **Fixed** 2026-11-16 ([store-2026-11-16](../../gauntlet/results/store-2026-11-16.md),
    ADR 0119): a store owes 0 <= i < len as a read does, so all three are refused, on every target;
    §15.3 now shows the refusal.
71. **A map's declared capacity is not enforced, and `len` of a map is wrong on windows.**
    `var m := map(2)` with three stores gives `len(m)` 3 on Go and JavaScript (maps.md §6
    chose a declared capacity so that all targets agree) and **12** on windows. **`len` fixed**
    2026-11-16 ([bookfaults-2026-11-16](../../gauntlet/results/bookfaults-2026-11-16.md)): 3 on
    windows, a map handed on through a tuple now tracked; **the capacity fixed** 2026-11-16
    ([capacity-2026-11-16](../../gauntlet/results/capacity-2026-11-16.md), ADR 0121): a map of
    capacity c is in {m : len(m) <= c}, so the three stores into `map(2)` are refused on every target.
72. **A map read does not build on windows.** A program that reads a map built in a block:
    *(read …) is not printed on LLVM*; one that reads it in a loop: *1 of 97 integer
    operation(s) cannot be proven … llvm.sdiv [0, +inf] in llvm.sdiv(a, b)*, an operation of
    the map library's and not the program's. The chapter's map blocks run on Go and JavaScript. **Fixed** 2026-11-16 ([maprealize-2026-11-16](../../gauntlet/results/maprealize-2026-11-16.md),
    ADR 0120): the map is realized after the decision, so a read in a block or a function builds on
    windows; chapter 15's `tally` runs there now.
73. **A loop that answers `()` freezes the buffer it wrote.** `var b := …; loop i = 0 { i < 5 ->
    { b[i] := 5 - i; again(i + 1) }; else -> () }; b[0] := 100` is *a store writes into #nl2,
    which is a frozen table*. The same loop inside a function that takes `b` `linear`, called
    from that place, is accepted, and so are straight-line stores. So two passes over one
    buffer need two borrowed functions (the chapter's `sort` and `sieve` are written so).
74. **A map's value has no set, and a read of a live map is fragile.** `m[k] := look(m, k) + 1`
    is refused as unbounded, and a guard written as its own arm (`look(m, k) >= 1000 ->`) does
    not help, since two reads of one key are two terms; binding the read first and storing
    `if 0 <= c && c < N { c + 1 } else { c }` works (`tally.oro`). `case m[42] { 'some(v) ->
    io.print_int(v); … }` as a statement is *lowering: … is 2 values where one is wanted*, and
    with `seen = case m[t[i]] { … }` inside the building loop, *a tuple pattern of 2 names
    takes apart a `build` or a `loop`*.
75. **Messages.** The alias refusal prints the core's term, *R1: the buffer b is bound to
    another name …: { d = b; b := store(b, 0, 7); d(0) }*. A `fn` inside a block that writes
    the block's cell: *`:=` writes a `var`, and the place written here, 0, is none*, which is
    the refusal for a name bound with `=`. `var b := t`, with `t` a parameter, compiles to a
    copy, where ADR 0052's R0 says "the copy is explicit"; the chapter writes the rule.

A flaky test, seen twice (chapters 9 and 15): `go test ./core/` reports FAIL once and then
passes three times running, with no change between. Identified in chapter 16: item 78.

Teaching: cells are taught as a notation for new names (static single assignment said as the
meaning, not as an optimization), and the chapter's question, "why a value you hold never
changes", is answered by R1 before `linear` is introduced.

Chapter 16, Failures (2026-11-16), confirmed item 53 where it matters most and found three
more, none fixed:

76. **Item 53 is a wrong answer in the plainest `try` chain.** With `half` returning
    `result.'ok(n / 2)` or `result.'err(n)`,

        try result.'ok(x) = half(a) { try result.'ok(y) = half(b) { result.'ok(x + y) } }

    gives 4 for a = 40, b = 4 (Go: `v32 := (v1 >> 1); v33 := (v32 + v32)`), where 22 is right.
    A chain where each step feeds the next (`try 'ok(a) = half(n) { try 'ok(b) = half(a)
    { half(b) } }`) is right, and so is the two-answer form when the first answer is passed to
    a function as a parameter (`fn add_half(x, b) { try 'ok(y) = half(b) { 'ok(x + y) } }`):
    22. The chapter's §16.4 is written that way and carries a boxed warning to the reader.
77. **`try` with several binds is not read.** j.md §2.8: `try_expr ::= "try" t_bind,+ block`.
    `try result.'ok(x) = half(a), result.'ok(y) = half(b) { … }` is *"," where "{" was
    expected*. The handler, `else`, is listed as not built. **Fixed** 2026-11-16
    ([invariant-2026-11-16](../../gauntlet/results/invariant-2026-11-16.md)): the binds nest,
    `try b₁, …, bₙ { e }` = `try b₁ { try b₂, …, bₙ { e } }`.
78. **The flaky test is a race between two packages.** `go test ./core/ ./cmd/gen/` fails about
    one run in five with *TestEveryCorpusFileReadsInJ: open ..\cmd\gen\booktest3866318782\
    p.oro: The system cannot find the path specified*: `core`'s corpus walk lists a temporary
    directory that `cmd/gen`'s tests make under their own package and remove while the walk is
    reading. Either test alone passes every time. (This is the failure noted under chapters 9
    and 15.) **Fixed** 2026-11-16 ([bookfaults-2026-11-16](../../gauntlet/results/bookfaults-2026-11-16.md)): the corpus is read from git's index.
79. **Messages.** *try: variant light declares no (success …) constructor, so it is not a model
    of the exception monad* is in the notation J replaced and names the variant in lower case.
    The relevance refusals name no function they occur in (*gen: the result of half is a value
    of a relevant type …*, with no `f:`).

Teaching: `expect`'s crash is shown on windows, where the output is the reason alone; Go's and
JavaScript's carry a stack trace with temporary paths, so they are shown as emitted code.
`examples/errors/` already held `discard`, `ignore` and `expect`; the chapter's are its own.

Chapter 17, Claims (2026-11-16), rewritten in J from nothing (the old chapter, in the notation
J replaced and with no running example, is in git at `98ff798`). It found five, none fixed:

80. **A binder's claim with a variable end is not checked.** `k ∈ 0..n = i` with `i ∈ Int`
    compiles and returns `i`. `where lo <= hi { m ∈ lo..hi-1 = lo + (hi - lo) / 2; m }` compiles,
    and the claim is false at `lo == hi`. With constant ends the same construct is checked and
    refused properly (*the claim s ∈ 0..150 is not proven: n + m <= 150 does not follow*). The
    dropped claim is not used as a fact either (`t[k]` after `k ∈ 0..len(t)-1 = i` is still
    refused), so no access is wrongly proven; what is lost is that a false statement in the
    source is accepted without a word. In a function with no header sets the same claim is
    *build: not in normal form for target "go": int*. **Fixed** 2026-11-16
    ([claims-2026-11-16](../../gauntlet/results/claims-2026-11-16.md)): x ∈ lo..hi with a term
    at an end is the formula lo <= x && x <= hi, decided as any claim.
81. **A binder's claim on a name nothing reads is not checked**: `k ∈ 0..5 = n; 0` and
    `s ∈ String = n; 0` compile, with `n ∈ 0..100`. The family of item 45. **Half fixed** 2026-11-16
    ([claims-2026-11-16](../../gauntlet/results/claims-2026-11-16.md)): an unread binding's range
    claims stay, moved onto the scope's body, so `k ∈ 0..5 = n; 0` is refused; `s ∈ String = n; 0`
    still compiles, a typing claim the checker decides on a residual that no longer holds it. Item
    45, a top-level constant nothing reads, fixed 2026-11-18 (deadclaims-2026-11-18).
82. **A result's claim and a binder's claim are decided by different procedures.**
    `(0..100) where a <= b { b - a }` is refused, *its result is [-100, 100]* (intervals alone;
    `(Nat)` likewise), and `d ∈ 0..100 = b - a; d` under the same header is proven by the
    refinement layer and then satisfies the same result claim. The chapter teaches the binder
    as the way to carry a relational fact to a result, which is a workaround presented as a
    technique. **Fixed** 2026-11-21 (midpoint-2026-11-21, ADR 0148): a `where`'s comparison is
    a zone entry the intervals keep, so `b - a` is 0..100, and a result claim the intervals do
    not establish goes to the facts before it is refused (`where a <= c && c <= b` too). §17.3
    shows both; §17.4's binder stays as the way to name a fact.
83. **Three facts the layer does not have**, each shown refused in §17.8: `n mod 2 >= 0`
    (`mod` is defined as never negative, integers.md; `n % 2` on a non-negative `n` is
    proven); `a - b != 0` from `where a != b`, with *assumed ne(a,b)* printed among the known
    facts (refinements.md §3c covers a disequality beside an order); `n * n >= 0`. The third
    **fixed** 2026-11-21 (midpoint-2026-11-21): F12's square fact, `0 <= x·x`, was the layer's
    and a result claim was the intervals' alone; the claim now reaches the facts.
84. **Messages.** A union of ranges at a parameter, `n ∈ 0..9 ∪ 20..29`: *sets takes a ∪(int 0
    9, int 20 29). A variant type crosses a boundary as a RESULT today; as a parameter it is
    not built*. An index through a claimed binder prints the core's `the`: *t[the("int 0
    999999", r * w)] is an indexing*. The `known:` line prints `+ +1` and `+ -100`; the chapter
    teaches the reader to read it as it is.

Teaching: `cmd/intervals` is named in one sentence and not shown, since `check.go` has no
directive for it and it prints only what it could not bound. The chapter has no run block:
every example is a `gen`, because its subject is what the compiler decides, and a proven
claim leaves nothing to run.

Chapter 18, Targets (2026-11-16), found three, none fixed:

85. **A host declaration's result set is a fact for the intervals and not for the refinement
    layer.** With `fn small() (0..9) pure { host expr "1000" }`, `small() * 10^18` is *1 of 1
    integer operations bounded*, and `array { 0, …, 9 }[small()]` is refused, *0 <= liar.small()
    does not follow; known: nothing*. The same split as item 82, at the trusted base: one
    procedure believes the header and the other has not been told.
86. **Any directory named `targets` is read as target files by the corpus test.** The chapter's
    examples were first in `docs/book/code/targets/`, and `TestEveryCorpusFileReadsInJ` failed
    on each program there, *line 3: "export" begins no form of a target file*. They are in
    `code/hosts/`. The family of item 30 (a file named after a target).
87. **Java's emitted class is named after the output file**: `gen … java g.out` writes `public
    final class g.out`, which is not Java. `-name` prefixes the functions and not the class.

Teaching: §18.5 lies to the compiler on purpose, with a `pure` on a print and a result claimed
`0..9` that is 1000, and shows the dropped line and the wrapped product (3875820019684212736)
as the one way a silent wrong answer enters a program whose proofs are all valid. Five blocks
are `part`s of the repository's own target and library files (`lib/io/go.oro`, `lib/io/js.oro`,
`lib/io/windows.oro`, `targets/go/strings.oro`, `targets/go/go.oro`, `targets/js/js.oro`), so
a change to those lines fails this chapter's check, which is intended: the chapter quotes them.

Chapter 20, A whole program (2026-11-16), reads a 74-line ledger (adapted from
`examples/num/ledger.oro`) line by line, runs it on three targets, and removes five of its
guards to show each refusal. It found four, none fixed:

88. **Three calls of one 40-line function exceed the reducer's step limit.** A `main` that
    called the ledger on three files was *reduction did not terminate within the step limit*,
    on every target (windows, which keeps definitions as functions, included). One call
    builds. The chapter's three cases are three entry programs over one module.
89. **74 lines of source emit 1,553 lines of Go** (595 of JavaScript): the chain of arms is
    copied where a cell's write is specialized. The chapter says so in §20.8.
90. **In a whole program a refusal names the compiler's binder and lists every fact.**
    `src[i]` unguarded is *#nl15[i] is an indexing, and i < len(#nl15) does not follow*, and
    its `known:` line runs to some forty facts, most of them `num.decimal`'s. A bound removed
    from the parser (`digits < 10^6`, `qty < 100`) is refused inside `num.digits`, *requires a
    / 100 <= 9223372036854775807*, the first place the unbounded value fails to fit. The
    chapter shows the first line of two such messages and says what the names are.
91. **Without the file-size test the program is refused on JavaScript for the pair again**:
    *a comparison of a value held in the unsigned word as a pair is not built* (item 42), where
    the cause is that the subtotal's numerator may pass 2⁵³. `portable` gives the right
    verdict, and the chapter shows that line.

Teaching: the chapter introduces nothing. Its sections follow the file, each `part` block a
run of the program's own lines, each paragraph naming the chapter that taught the construct.

**The chapters after the second round of fixes (2026-11-16).** With items 39, 40, 48, 53/76, 60,
64, 67, 70, 71, 72, 77, 78, 80 and half of 81 fixed, every chapter was re-run against the
compiler at `f0b5a62` (all eighteen pass) and the passages that worked around a
fixed item were rewritten, sixteen planted faults caught in the new blocks:
- 53/76, 77: chapter 16 §16.4 is one `try` inside another, then `try a, b, c { … }` with a later
  step reading an earlier name (`both.oro` rewritten, `several.oro`); the boxed warning and its
  line in "What to remember" are gone;
- 70: chapter 15 §15.3 shows a store one past the end refused (`no-past.oro`) in place of the
  warning about the gap;
- 71, 72: chapter 15 §15.9 has a section on the capacity as a claim (`no-full.oro`,
  `distinct.oro` proven from `len(t) <= 16`, `no-distinct.oro` at 17, `distinct-guard.oro` under
  `len(m) < 16`), `tally` runs on windows, and the two lines of "what maps do not do" are gone;
- 60: chapter 17 §17.5 has "Stating an invariant yourself" (`no-walk.oro`, `walk.oro`,
  `no-kept.oro`, `no-entry.oro`): s <= 2 * i, a coefficient no template guesses; chapter 13 §13.7
  points at it and says why the factorial's bound stays a guard; chapter 20's "not built" list
  no longer names it;
- 80, 81: chapter 17 §17.6 shows a claim with terms at its ends and a claim on a name nothing
  reads, each refused (`no-between.oro`, `no-idle.oro`), in place of "two limits today";
- 64: chapter 14 §14.11 takes a pair apart by pattern (`pairs-named.oro`), the same two reads;
- 67: chapter 17 §17.8's table loses the quotient's row (chapter 14 was updated with the fix).

Chapters 9 (39, 40) and 12 (67) had been updated with their fixes. Chapter 10 shows 48's two
refusals on Go and needed nothing; chapter 11 never worked around 53 in its text. Probed and
still open, so their passages stay: 37, 49, 54, 66, 73.

Doing that found one more, not fixed:

92. **A map's capacity refusal names the compiler's version of the map and lists every insert.**
    Three stores into `map(2)`: *a map's capacity requires len(#vm1) < 2 at a call, which does
    not follow*, where the source's name is `m`, and "at a call" where the source has a store;
    its `known:` line has fourteen facts over `#vm`, `#vm1`, `#vm2` and `(insert m 1 10)` in the
    core's notation, then ADR 0028's advice about a definition's parameter range. The chapter
    shows the first line and says what `#vm1` is. The family of item 90.

**Chapter 1 after hamza's reading (2026-11-17).** Four questions on §1.5 and §1.6, each answered
in the chapter, ten planted faults caught in the new blocks:
- all of ℤ: a section showing `Int` inside a program computed exactly (`any-size.oro`, run on Go
  and windows), a half-open set at an export as the host's bignum, and `Int` at an export as the
  word;
- the trap: the `-checked` command lines for `gen` and `build`, and a program that overflows
  when it runs (`no-grow.oro`), refused without the flag and stopped with it. The checker's `run`
  takes `-checked`, and a `run` block may elide lines, for a trap's trace;
- `wide` on JavaScript: the refusal itself, why it is the parameter and not the product, that the
  file's other export is not emitted either, and the narrowed file portable to four
  (`square53.oro`);
- "Functions vanish": ADR 0113 said. `kept.oro` on Go is two copies of a loop; on windows the
  library's `print_int` is one function called three times. The four rules of what is kept.

Doing that found two, not fixed:

93. **`-checked` does not trap on JavaScript.** `no-grow.oro`, 3 squared seven times: `build
    -checked -target=js` says *1 of 2 integer operation(s) are traps, not proofs*, emits
    `v4 = (v4 * v4)` with no test, and the program prints `1.1790184577738583e+61`. Go panics
    and windows stops on an illegal instruction. A wrong answer under the flag that promises a
    stop. The chapter says not to rely on `-checked` for that target. **Fixed** 2026-11-18
    ([checked-2026-11-18](../../gauntlet/results/checked-2026-11-18.md)): wider than JavaScript,
    since an unproven `<<` was unchecked on Go and the JVM too (3 << 69 printed 0 on Go). Under
    `-checked` every operation is now proven, trapped or closed on the word, or refused; JavaScript
    traps `+ − ×`, `<<` and `~`, and Go and the JVM `<<`.
94. **All of ℤ has no spelling at an entry point.** `n ∈ ..` is refused: *`..` with neither end
    is ℤ, which is `Int`*; and `Int` at an export is the host's word (§7.8), its arithmetic
    refused. `Nat` and `..0` are each taken as a bignum, so a host can pass either half and not
    both. A result has the same gap: `fn diff(a ∈ Nat, b ∈ Nat) (Int) { a - b }` is refused as
    wider than the word. Inside a program `Int` is ℤ and is computed exactly where a claim asks.
    Item 27's question from the other side: what is `Int` at an entry point? **Fixed** 2026-11-21
    (ADR 0147): `Int` is ℤ at an entry point too, a `*big.Int`, `BigInt` or `BigInteger` where its
    header does not bound it inside the word; Windows refuses an unbounded one, its callers C's.
    `diff(a ∈ Nat, b ∈ Nat) (Int) { a - b }` compiles.

Writing chapter 12 (Records) and bringing chapters 8, 13, 14 and 15 up to date (2026-11-20) found
seven more. 95–99 are fixed with the chapter
([recordclaim_test](../../cmd/build/recordclaim_test.go), each with its planted fault); 100 and
101 are not:

95. **A claim on a record hid it, and did not reach its parts.** `p ∈ Point = record { x : 2, y :
    3 }` then `p.x` was refused, *the projection x reads a term whose record labels are not
    known*: the claim's ascription stood between the record and the projection. And
    `p ∈ Pen = record { ink : 300, … }` with `ink ∈ 0..255` compiled and printed 300, the part's
    set never decided. A claim on a record is now a claim on each part (e ∈ Π S_l iff e.l ∈ S_l),
    refused naming the part.
96. **A missing label was refused in the core's notation**: `p ∈ Point = record { x : 2 }` said
    *the projection x reads … the("record{x: int; y: int}", #rec("x", 2))*. Now X2, naming `y`,
    and an extra label X3, and a record set is printed as J writes it.
97. **A record or a tuple as a variant's payload was refused as "a range"**: `'rect(Rect)` said
    *gives a range, which a payload does not take*. A payload of several parts is not built (a
    variant is its tag and one slot per payload set), and the refusal now says so. **Built**
    (2026-12-23, L201, payloadparts): a payload is the variant's parameter, and may be a pair, a
    record, a table, a map, `()` or another variant. §11.6, §12.8, §14.9 and §16.5 teach it.
98. **`==` on two records was refused in the lowering's words**, *(1, 2) is 2 values where one is
    wanted*. Then: a tuple or a record is several values, and `==` is integer equality only.
    Since ADR 0186, equality is the diagonal: two records are compared part by part, and a record
    against one value is refused as two sorts (eq-2026-11-27).
99. **A set that mentions itself was accepted unused** and refused at its first use as
    *`n#next` names Node, which is no set*. `set Node = record { value ∈ Int, next ∈ Node }` is
    now refused where it is defined, as a variant containing itself is.
100. **Reading a map while it is still being filled is refused in internal words**: `var m :=
     map(4); m[9] := 50; case m[9] { … }` says *{ (#t, #p) = #0.0(9); … } is 2 values where one
     is wanted*. Narrowed 2026-11-20: a read in an argument works, `io.print_int(case m[9] { … })`
     printing 50; what fails is a `case` on the read in the scope's tail whose arms print (refused
     as a closure), and a read followed by a store (the map's capacity no longer follows). Fixed
     2026-11-20 ([findings-2026-11-20](../../gauntlet/results/findings-2026-11-20.md)): an
     elimination whose arms mention no cell is a value of the state, not a step of it; the lowering
     reads a map read only off a variable; a read's eliminator is a continuation to every walker.
     §15.9 shows a memo filled and read in one loop.
101. **A table of tables, or a table of tuples written as a list, read at an index not known when
     compiling**, is refused in the lowering's words, the first quoting `#0.0`:
     `array { array { 1, 2 }, array { 3, 4 } }[k][0]` and `array { (3, 4), (10, 2) }[k]`.
     Finding 66's limitation, still there: read at a constant index the table folds away, which
     is how it hides. Fixed 2026-11-20 (findings-2026-11-20): a literal table of tuples is
     flattened by currying where it is written, and a table of tables given by its graph, read at
     an unknown index, is the n-way choice among its rows, its domain still an obligation. §14.11
     shows both (the shoelace formula, Lo Shu); a table of tables made by a rule, received or
     built is still not here.
102. **A function bound to a name wrote a cell and the write was lost** (found 2026-11-20 probing
     tier 1's callbacks, not writing a chapter; fixed). `var n := 0; add = fn(x) { n := n + x };
     add(1); add(2)` printed n as 0, and `get = fn() { n }` read the cell's first value. A λ
     passed as an argument was refused, and one bound by a name was not checked. Now both are
     refused, and §15.2 shows the refusal and the working form
     ([callbacks-derivation-2026-11-20](../../gauntlet/results/callbacks-derivation-2026-11-20.md)).

Writing §17.7's claims about a table and §19.9 (then §19.8), text from Windows (2026-11-20,
[logic3-2026-11-20](../../gauntlet/results/logic3-2026-11-20.md)), found three; 103 is fixed,
104 and 105 are not:

103. **A formula in a refusal was printed in the core's notation**: *#implies(1 <= y …,
     #iff(…, #exists(`Int`, fn(k) { … })))*. Now as J writes it, `∀ x ∈ S : φ`, `⇒`, `⇔` and
     `lo..hi`; §7.10's and §17.7's refusals changed with it.
104. **A table's read and a literal table print as applications in a refusal**: `a(i)` for
     `a[i]`, and `` `array`(3, 1, 2) `` for `array { 3, 1, 2 }` (§17.7, §19.8). A read is the
     table applied, so the message is not wrong, only not as J writes it; `(array n)` is also an
     allocation of n cells in the residual, so the printer cannot tell a literal of one element
     from it by the term alone. **A literal table is now said as J writes it** (2026-12-08, subjects-2026-12-08): where a message knows
     the value is a literal, `array { 3, 1, 2 }`; a read stays `a(i)`.
105. **What a block knows about the values it hands out does not cross it.** `(b, r) = { var t
     := …; n = GetWindowTextA(w, t); (t, n) }` binds b and r with none of the host's promise about
     t and n, not even 0 ≤ n: a projection of the block's value carries a loop's and a table's
     facts (ADR 0031 §3) and not a host call's `ensure`. §19.8's program uses the promise inside
     the block and tests `r <= len(b)` after it, a clamp standing for the missing proof. Fixed
     2026-11-20 ([handle-2026-11-20](../../gauntlet/results/handle-2026-11-20.md)): a block that
     runs straight to its tail gives its components the strongest postcondition of its spine,
     sp(let ȳ = v in P, Γ) = sp(P, Γ ∧ ȳ ≐ v), and §19.9's program writes `b[0:r]` with no test.

Writing §19.4, a handle a type of its own (2026-11-20,
[handle-2026-11-20](../../gauntlet/results/handle-2026-11-20.md)), found two; 106 is fixed, 107 is
not:

106. **A `case` on a value that is no variant was refused in the lowering's words**: `case n {
     'some(h) -> 1; 'none -> 0 }` with n an Int said *an application of 3*, and `x.null()` where an
     `Option` is wanted *a producer of 1 values bound to 2 names*. A sum is its own eliminator, so
     the expansion applied the scalar to the clauses, which the checker let through. Now: *a `case`
     reads a variant's tag and its payload, and n is Int, which is no variant* (§19.4).
107. **An argument of the wrong set can be refused first by the facts**: `status(h ∈ HWND)` given
     CreateWindowExA's `Option(HWND)` was refused as *LineIndex's parameter … is not proven*, the
     refinement layer having run on the inlined body before the checker saw the argument. The
     program was wrong and refused, and the message named the wrong thing. Not investigated: it may
     predate this step.

Rewriting chapter 1 and bringing chapters 4–20 to ADR 0147 (2026-11-21), `Int` ℤ at an entry
point too, found eleven, four fixed:

108. **An intermediate above the word is computed exactly only where something asks.** `mid(lo ∈
     -2^63..2^63-1, hi ∈ -2^63..2^63-1) (-2^63..2^63-1) { (lo + hi) / 2 }` is refused: the sum is
     in neither word, and only the result's claim speaks, of the word, though the average of two
     words is one. **Fixed in its two parts** (midpoint-2026-11-21, hamza 2026-11-21: "yes, I
     agree"): the program must still ask, and now it can on every target, `sum ∈ Int = lo + hi`,
     `Int` ascribed as ℤ (the consent), where Go and the JVM refused it and windows accepted (a
     helper asks by a set above the word, finding 116); and Bloch's form `lo + (hi - lo) / 2` under
     `where lo <= hi` needs no consent at all, proven in the words: hi − lo ∈ [0, 2⁶⁴ − 1] by
     the `where`'s difference, and lo + ⌊d/2⌋ ∈ [lo, hi] by Presburger arithmetic where an atom
     repeats (`ir/relate.go`). Chapter 7 §7.9 teaches the three. The silent rule
     (integers-boundary-research §7 whole) stays unbuilt: an accumulator unbounded only through a
     table's length is still refused (chapter 14's `no-prefix`).
109. **`export fn any(n ∈ Int) (Int) { n }` emitted `*big.Int` without `import "math/big"`**, a Go
     file that does not compile, since no operation on the value named the package. **Fixed** with
     the chapter: a big integer in a function's type registers the inclusion's import
     (`ir/golang`).
110. **A definition's parameter claim, read in its body, is reported inside the body.**
     `io.print_int(0.5 + 0.5)` is refused as *in argument 1 of io.print_line: in argument 1 of
     decimal: n is N*, since `io.print_int` became a definition over ℤ; it read *in argument 1 of
     io.print_int* while it was a host statement. The verdict is right and the message names the
     library's inside. ADR 0137's typing mark checks an unread binder's claim at its binder; a read
     one's is checked where it is used. **Fixed** (ADR 0154, sortclaim-2026-11-22, hamza
     2026-11-22: "A now"): a set that is no range is a claim at the call, a where-mark on its result
     the type checker decides there, *in argument 1 of io.print_int: 0.5 + 0.5 is N*; writing it
     found two more, `fn f(s ∈ String) (Int) { 0 }` applied to 3 accepted (the claim unread) and
     `ignore(g(30))` dropping g's range and `where` (the discard keeping nothing), both refused now.
     Chapter 9 §9.3 and chapter 17 §17.2 teach it. Not fixed: a term a message quotes is shown reduced, `io.print_int(r)`
     as `io.print_line(decimal(r))` in chapter 18's no-print.
111. **A map read with a key of any size is refused.** `lookup(k ∈ Int)` over `map { 1 : 10, …
     }` is refused as *an operand of read is held in arbitrary precision*: the key is a
     `*big.Int` since ADR 0147, and a map's keys are words. Its answer is known, `'none` for a key
     outside the word, which no map holds, so the refusal is of a correct program. **Fixed**
     (2026-12-13, guards-2026-12-13, ADR 0234 item 8): the read is the key's test and the read of
     what the test shows a word, `k ∈ S ? m[ρ(k)] : 'none`. Chapter 15's `lookup` takes
     `k ∈ 0..1000` and says so, which it may stop doing.
112. **`-checked` traps on windows what the other targets compute.** The tour's `grow.oro`, 3
     squared seven times and printed, prints 3¹²⁸ on Go, JavaScript and the JVM under `-checked`
     and stops on windows: there the unproven product is marked a trap before the rung, which on
     Go takes it to `*big.Int`, and K(ℕ\*) never does. A stop, not a wrong answer; without the flag
     windows prints 3¹²⁸. **Fixed** (ADR 0155, keptsink-2026-11-22, hamza 2026-11-22: "yes, fix 112
     now"), and the diagnosis above was wrong: the traps' order changes no program. Windows keeps
     `print_int` as a function whose parameter is a word, and the taint read it as the program's
     sink, so p stayed a word and its product trapped; keeping is a factoring, which never changes an
     answer (ADR 0102), so a kept definition's parameter is no sink, and windows prints 3¹²⁸.
113. **A Windows export's integers above the word are three cases.** A parameter of any size is
     refused (its callers are C's, which have no such type); a result declared `Int` that may leave
     the word is refused as an unproven operation; a result declared `Nat` or a range past the word
     is returned as a pointer to the program's own numeral, a layout no C header states. Since ADR
     0150 the second is the third: `acc * i` past the words is held exactly, and a result declared
     `Int` is the same pointer. The book's
     §19.10 says which is which. Left until a program asks (hamza, 2026-11-21): the boundary
     format, a C struct of digits and count or decimal text, decided both ways at once.
114. **On JavaScript a pair added to a negative word is refused.** The midpoint at S₆₄'s ends,
     inlined at constant arguments (`gauntlet/differential/cases/bloch-midpoint.oro`), holds
     hi − lo = 2⁶⁴ − 1 − 2n as the unsigned word's two digits (ADR 0083), and lo + q adds that pair
     to lo = −2⁶³ + n, a word: *an operand of add, −9223372036854775808, is outside the unsigned
     word it would be held in*. The sum is in S₆₄, so its residue mod 2⁶⁴ read signed is the
     answer; `ir/pairs.go` has no signed reading of a pair. The export itself compiles on
     JavaScript, over BigInt. **The program compiles** since ADR 0150 (exact-2026-11-21): the
     operations the pairs could not take are held exactly, over BigInt, and the case runs on
     JavaScript. **Fixed** (pairsel-2026-11-21, ADR 0151): the pairs read a result in the word
     signed, h − 2³²·[h ≥ 2³¹], and compare, lexicographically on (h, l); a value of U leaves the
     pair for a `BigInt` exactly where an operation on it is one the pair does not compute (§7.11),
     and the five differential cases that skipped JavaScript run on it.
115. **An obligation whose constants pass int64 was refused.** `first(bot + n, top - n)` with
     `where lo <= hi` at S₆₄'s ends is −2⁶³ − (2⁶³ − 1) + 2n ≤ 0, no linear term of the
     refinement layer, whose constants are int64. **Fixed** (midpoint-2026-11-21): an arithmetic
     obligation the linear fragment fails goes to the logic, whose constants are exact since this
     step; and a claim's message shows the term as written, without the compiler's `the(…)`.
116. **A helper's `(Int)` asks for nothing, and its `(-2^64..2^64)` asks.** Inlined, a
     definition's result claim of ℤ is satisfied by every value, so `add(lo, hi) / 2` with
     `fn add(a ∈ Int, b ∈ Int) (Int)` is refused on Go and the JVM, while a bounded set above the
     word is the consent there; on JavaScript and windows `(Int)` is read as above their word and
     asks. Making `(Int)` a request everywhere was built and taken back (midpoint-2026-11-21): it
     asked for every library helper returning `Int`, sent values in the unsigned word to the big
     integer (`strconv.FormatUint`'s argument, an index, a tuple's components) and slowed five
     windows compiles 1.5–1.7×. **Dissolved** by ADR 0150 (exact-2026-11-21) with the double word
     on Go and the JVM (ADR 0149): a set is a claim and ρ alone chooses, so nothing needs to ask.
     Measured 2026-11-22: `add(lo, hi) / 2` through `fn add(a ∈ Int, b ∈ Int) (Int)`, and the bare
     `(lo + hi) / 2`, compile and print 9223372036854775806 and −9223372036854775807 at S₆₄'s ends
     on all four targets, Go's in `bits.Add64` with no big integer; the request preferring U is
     not needed.
117. **On JavaScript a natural's division and comparisons past its word fail the verifier.**
     `fits(w ∈ 0..2^63-1, h ∈ 0..2^63-1) (Bool) { h == 0 || w <= 1000000 / h }` is refused as
     *IR_P does not verify: W5: %1 is int 0 9223372036854775807 and flows into (eq …), which is
     int*, and the same for `/` and `<=`: a parameter past ±(2⁵³ − 1) reaches a word's operator
     with no widening. A refusal by the compiler's own check, not a wrong answer; Go, the JVM and
     windows compile it. Found comparing the designs of sets-are-claims-research (2026-11-21).
     **Fixed** (2026-11-24, [seed](../../gauntlet/results/seed-2026-11-24.md)): the pair pass seeded
     the values of U past the word that statements and loops produce, and not the function's own
     parameters, so a parameter only compared was typed the caller's BigInt and never split, and one
     divided by 10⁶ never left for ℤ. Every such value is now a seed.
128. **The code after a loop that always crashes is refused, its facts ⊥ read as ⊤.**
     `loop i = 0, s = 0 { i < 4 && i <= 2 -> again(…); i < 4 -> abandon("past two"); else -> s }`
     then `n + n`: the decision proves the loop never exits, so `n` is ⊥, and on windows the unsigned
     word's selection refuses *a lt of [-inf, +inf]*. Go compiles it. A refusal with a false reason, not
     a wrong answer; found building ADR 0119's crash arm (2026-11-24,
     [crashstore](../../gauntlet/results/crashstore-2026-11-24.md)). **Fixed** (2026-11-24,
     [never](../../gauntlet/results/never-2026-11-24.md)): a statement that never completes, a loop
     with no reachable exit or an `if` whose arms never yield, has the fact ⊥, the join of no exits,
     where a missing fact read as ⊤; on Go `n + n` is now in the word too.
118. **Go and the JVM refuse what windows computes in the double word.** An intermediate past
     every word and inside E = [−2¹²⁷, 2¹²⁷) is computed exactly on windows as LLVM's `i128`
     (ADR 0103): `(lo + hi) / 2` over S₆₄, a comparator `a - b`, `x * 3 / 4`, `w * h <= N`,
     `a + b > 2^63 - 1` all compile there with no allocation, and JavaScript compiles them over
     BigInt; Go and the JVM refuse each (*cannot be proven to stay inside the word*). One program,
     two verdicts, the difference not a word size but a representation built on one host only. Go
     has the double word's operations (`math/bits`: `Add64`, `Sub64`, `Mul64`, `Div64`), and the
     JVM `Math.multiplyHigh`. Measured on Go by hand: the midpoint in E 1.70 ns, Bloch's form
     1.79, the big integer 39. No corpus program meets it (its 13 Go-against-windows splits are
     windows' own APIs). **Fixed** (doubleword-2026-11-21, ADR 0149): E on Go (math/bits) and the
     JVM, all five compiling there, the case `double-word.oro` agreeing on four hosts; and
     windows' signed quotient of E by 7, LLVM's `__divti3` until then, the magnitude's unsigned
     division.
119. **A table whose elements pass the word cannot be written.** `Array(Int)` is the functions
     [0, n) → ℤ, and a result declared `(Array(Int))` is ADR 0147's consent, yet the tour's own
     `prefix_sums` is refused (*+ [0, 2351959869397967831040] in acc + t[i]*): integers.md §1a
     makes a table's element and a map's value words by storage, so a store is a sink whatever its
     set. Measured on Go, JavaScript and windows: a literal table holding 2⁷⁰ builds only where
     every read folds at compile time, read at an index known at run time it is refused (*an
     operand of array is held in arbitrary precision*), and a computed value past the word stored
     into a table is refused on every target; the one way to write it is the program holding its
     own limbs. A correct program refused, no wrong answer. The tour's §1.8 said it as a fact about
     tables; it now says it is the compiler's limit. **Fixed**
     (ADR 0189, [ztable](../../gauntlet/results/ztable-2026-11-30.md)): an element is held as a single
     integer is, the word, two digits a position, or the host's integers; on Windows a table whose
     elements pass the double word is refused by name, a table inside a table not built.
120. **A constant past the word returned as `Int` is refused.** Chapter 2's `too_big`, `2^62 *
     4`, compiled as `export fn too_big() (Int)`, and `export fn lit() (Int) {
     18446744073709551616 }` itself, were refused on Go, the JVM and windows (*mul [−inf, +inf] in
     18446744073709551616*; windows *the result of shr … is not built*), JavaScript compiling them,
     though `io.print_int(2^62 * 4)` printed 2⁶⁴ everywhere. The literal's numeral sums inside the
     double word, so its yield into ℤ was recombined from its digits (ADR 0153) as if E computed
     it, and the rung then held the sum in ℤ, leaving the recombination's word operations over it
     unbounded. Found by chapter 2 §2.3, whose text also said `7 / 0` is "left for run time to
     fail" (it is refused when compiled, §7.7) and that folding `2^62 * 4` "would give a different
     integer from the one the target would" (false since ADR 0026). **Fixed** (ADR 0156,
     intconst-2026-11-22, hamza 2026-11-22: "do 1 and 2 now"): a point is its constant, never
     recombined, and the reducer folds integers exactly at every size, `too_big` reducing to
     `18446744073709551616`; chapter 2 §2.3 says both.
121. **A claim on an anonymous λ is refused, and the book says the language means it.** Chapter 2
     §2.4 showed `fn(n ∈ Int) { n }(1)` refused at the `∈` (*"∈" in a λ's parameters, which are
     names separated by ","*) and said "an anonymous one takes what it is given". ADR 0051 had made
     a λ carry its claims and a definition the name bound to one; j.md's grammar gives `fn` the
     whole header, and its status table listed it as not built. The refusal was jswitch5b's
     stopgap of 2026-10-16, against a reader that read `fn(m ∈ 0..9)` as five parameters. Found by
     hamza reading §2.4. **Built** (ADR 0158, lamclaim-2026-11-23, hamza 2026-11-23: "record it and
     build it now"): a claimed λ is lifted to a definition of its own, its domain an obligation at
     each application, its result decided for every argument; §2.4 shows it working, §7.12 its
     claims, and §14's `inout` section the refusal of one writing a cell.
122. **A binder of `+` captures addition, and the book calls it legal.** Chapter 2 §2.6 showed
     `fn(`+`) { 1 + 2 }`, "legal, and never what you meant". `` `+` `` is the name `+` (J's quoted
     name), the one `1 + 2` is written with, and a binder of it captured the construct:
     `fn(`if`) { if c { 1 } else { 2 } }(fn(x, a, b) { 7 })` compiled on Go to `return 7` whatever
     `c` was, the wrong answer defects-2026-10-26 refused for a module's `if`, reached through a
     binder. Found by hamza reading §2.6. **Fixed** (ADR 0159, nobinder-2026-11-23, hamza
     2026-11-23: "yes, build it now"): a symbol of Σ_L is an operation of the abstract syntax, not
     a variable, so no binder binds one, bv(t) ∩ Σ_L = ∅; §2.6 shows the refusal, then a parameter
     of its own name.
123. **Church's connectives could not be named `not`, `and`, `or`.** §3.10 spelled them `inv`,
     `conj`, `disj`, `excl`, since the three were in Σ_L, though J writes the language's connectives
     `!`, `&&`, `||`, which D makes `if` with no name between. Found by hamza reading §3.10. **Fixed**
     (ADR 0160, sigma-2026-11-23, hamza 2026-11-23: "yes, go ahead"): `and`, `or`, `not`, `cond` are
     interpreted by nothing and left Σ_L; §3.10 and chapter 5 use the names. The audit found a wrong
     answer on the way: a kept definition was read as the target's operation of its spelling.
124. **The arity refusal quotes a term the program never had.** Chapter 3's exponentiation, `exp(two,
     two)(g, 0)`, was refused *in: fn() { fn(s, z) { s(s(z)) } }*: the function alone, closed under the
     export's binder as if it were the export's body, and without the application that failed; §2.8's
     the same. The species of finding 11. Found auditing chapter 3 (hamza, 2026-11-23: "make sure
     chapter 3 is up to date"). **Fixed**: the message quotes the application, opened back through its
     binders so its variables keep the source's names, `(fn(s, z) { s(s(z)) })(two)`.
125. **A library holding a `module` block was told to write a header ADR 0064 forbids.** *a library
     file is the module its path names, `module libmod { … }` (ADR 0064 item 1), and holds nothing
     outside it*, for a library with a block and definitions after it, where item 1 says a file has
     no header; with only a block, a message about load order. Found auditing chapter 4 (hamza,
     2026-11-23: "make sure it is up to date"). **Fixed**: one refusal, by the block, naming the
     repair (*put inner in a file of its own, inner.oro, and `use` it*); §4.6 shows it, and
     chapter 0 §0.6 says a module path is from the entry file's directory. **Superseded** (2026-11-24,
     ADR 0166, [childmod](../../gauntlet/results/childmod-2026-11-24.md)): a library's block is the
     file's child, `use holder/inner`, the refusal's load-order hazard removed by the path.
126. **A program's definition was captured by the target's representation operator: a wrong
     answer.** `fn big_of(x) { x + 1 }` then `decimal(big_of(5))` printed 5 on Go, the target's
     inclusion used in place of the definition, with only a note; on windows a kept `big_mod` crashed
     the limb pass. Found closing ADR 0160's owed message (hamza, 2026-11-23: "go ahead"). **Fixed**
     (ADR 0161, [apart](../../gauntlet/results/apart-2026-11-23.md)): a program and its target share
     only Σ_L, so a definition spelled like a representation operator is a fresh symbol, and a bare
     use of one is not bound; §3.7 teaches it.
127. **A tag inside a tag's pattern was a binder: a wrong answer.** `'full('a)` matched `'full('b)`
     and took the arm, because D spells a tag and a name alike. Found building ADR 0056's patterns
     (hamza, 2026-11-23: "go ahead"). **Fixed** (ADR 0162,
     [patterns](../../gauntlet/results/patterns-2026-11-23.md)): refused, naming the second `case`
     that does it; §11.8 teaches patterns as subsets, the arms a partition.
129. **A determined length's refusal names a binder the program never wrote.** A table field whose
     length may pass its C type (§19.5, `dwTypeData : alloc(array { 0 : k ∈ 0..n })` with `n` twice a
     DWORD) is refused as *the claim `len(dwTypeData)` ∈ 0..2^32-1 is not proven: len(#rc8#a) <=
     4294967295 does not follow*, `#rc8#a` the record literal's component bound by a β-redex no
     program can name (core/jrecord.go), and its advice is a binder's claim, `b ∈ S = e`, where the
     claim is the layout's. The verdict is right; the message is finding 110's other half, a term a
     message quotes shown as the reducer left it. Found writing §19.5's buffer field (2026-11-24,
     [tablefield](../../gauntlet/results/tablefield-2026-11-24.md)). Met again writing §19.5's filter:
     a list part's binder, `#s4`, became `#s8` when the Options took fresh names, and the chapter's
     text broke. **Settled for a list's parts** ([optfield](../../gauntlet/results/optfield-2026-11-24.md)):
     a binder no program wrote is said as "part"; the record literal's `#rc8#a` **open**.

130. **Two modules whose paths differ by `-` and `_` were one symbol on windows: a wrong answer.**
     `mod-1.oro` and `mod_1.oro` in one folder are two modules, and `use mod-1 as dash`, `use mod_1 as
     under` names each (without `as` the two aliases collide, refused, which is right). Where each
     `k` was big enough to be kept as a function (ADR 0113), the LLVM printer spelled the path by
     σ_J, `-` as `_`: clang refused the second `define @mod_1.k`; and a program function's call
     template had its own copy of that spelling, so once the `define` was fixed every call went to
     one module, `dash.k` answering `under.k`'s 1924954 for Go's 2042667. Found answering hamza's
     question on §4.2 (2026-11-24: "what if there are two files in the same folder mod_1.oro and
     mod-1.oro?"). **Fixed** (2026-11-24, [twopaths](../../gauntlet/results/twopaths-2026-11-24.md)):
     a symbol is the path as written and the member in J's spelling, injective because σ_J is a
     bijection on J's identifiers and the path is the file's name; one map, read by the `define`
     and the calls alike. Messages were already injective: σ_J quotes a segment it cannot spell,
     `` `mod_1`.k `` beside `mod_1.k`.
131. **A C function's result had no set where the call was impure.** TinyRetroPad's LoadStartupFile
     reads a file of GetFileSize's count into `t[0:size]`, and the segment was refused, *ReadFile#seg
     requires -size <= 0*: the C result's set, DWORD's 0..2³²−1 by its type (ADR 0126), reached the
     refinement layer only for a pure operation, and an impure call's result is let-bound. A correct
     program refused. Found writing `examples/trp/file.oro` (2026-11-25,
     [trpload](../../gauntlet/results/trpload-2026-11-25.md)). **Fixed**: an impure C call's
     let-bound result is in its C type's set, a theorem of the prototype.
132. **A path through `alloc` does not show its 0 at a definition's `where`.** `load_file(w,
     alloc(array { 116, …, 0 }))` is refused (*requires ∃ i ∈ 0..len(path) - 1 : path(i) == 0 at a
     call*), where `load_file(w, array { 116, …, 0 })` is proven: the facts at the call have neither
     the allocated literal's length nor its entries. A correct program refused, no wrong answer.
     Found writing trpload's test (2026-11-25). **Fixed**: `alloc`'s value is its
     argument's, extensionally (ADR 0115), so its reads and length are the literal's
     ([unprovided](../../gauntlet/results/unprovided-2026-11-30.md)).
133. **A table's set is no fact at a read's or a store's position.** `export fn run(t ∈
     Array(0..15))` storing `h[t[i]] := …` into 16 elements, and a let-bound literal's elements
     indexing a store, were refused (*0 <= t(i) does not follow*) on every target, while the IR's
     intervals proved `s + t[i]`. The book's histogram carried a guard arm for it. **Fixed**
     2026-11-25 ([tableset](../../gauntlet/results/tableset-2026-11-25.md)): t ∈ Array(lo..hi) is
     ∀ k ∈ 0..len(t) − 1 : lo <= t(k) <= hi, assumed where a `where` is, and a literal's set is
     its entries' hull; §15.3 shows the header's set.
134. **A dropped argument took its marks with it: a false claim accepted, and a read past a
     table.** `fn g(x ∈ 0..15) { 0 }` accepted g(20), and `array { 0 : k ∈ 0..15 }` read at an
     index up to 20 compiled to 0: β's weakening of an unread argument dropped the range marks
     it carried. And `array { 0 : _ ∈ 0..15 }` read at a computed index failed to lower (*an
     application of 0*). **Fixed** 2026-11-25 (tableset): a mark is logic, kept when its value
     is dropped (the IR's L7), and a fill is the constant rule.
135. **A table's element set is not decided at a call whose argument's elements are computed.**
     `fn g(t ∈ Array(0..9))` accepts `g(array { 3, 10 })`, `g(alloc(array { 3, 10 }))` and
     `g(alloc(array { k + 10 : k ∈ 0..n - 1 }))`, where an argument declared `Array(0..20)` is
     refused: the type checker compares sorts, and a literal's or a rule's elements are an
     unranged `int` to it. A false claim accepted. Found writing §15.3 (2026-11-25). **Fixed**
     2026-11-25 ([elemclaim](../../gauntlet/results/elemclaim-2026-11-25.md)): the claim at a call
     is the same ∀, a where-mark beside the typing mark, decided on the IR by the argument's
     element intervals (on the flattened residual where only that lowers), then by the logic; no
     copy at run time and no rule's fusion blocked. §15.3 shows the refusal at the call.
136. **JavaScript has no `max_len`**, so a count bounded by a table's length is unbounded there:
     `h[3] := h[3] + 1` in a loop over `t` is refused on JavaScript alone. ECMA-262 keeps an
     `Array`'s length below 2³², but the fact is about every table, a host's typed arrays
     included. **Through a host, fixed** 2026-11-25 ([over](../../gauntlet/results/over-2026-11-25.md),
     ADR 0172): a count a λ increments under a host `over` its table is at most len(t) − 1 when
     read, so its + 1 stays in the word without `max_len`; §18.6's histogram has no guard.
     **Open for a loop**: `h[3] := h[3] + 1` in `loop i = 0 { i < len(t) -> … }` is still refused
     on JavaScript, measured 2026-11-25 (two operations past the word in the pair's `mul` and
     `add`).
137. **windows' `build` refuses a definition kept as a function whose result is a table of
     counts**: *a table takes the declared element 0..max_len, but its elements are only known to
     lie in [0, max_len + 1]*, for §15.3's `histogram` through `each` and the same histogram as a
     loop. Each count is at most the trip count, at most len(t) ≤ max_len; the intervals reach one
     more. `gen` compiles it; `cmd/build`, which keeps the definition (ADR 0113), refuses it. A
     correct program refused, found 2026-11-25 ([eachbuf](../../gauntlet/results/eachbuf-2026-11-25.md)).
     **Fixed** by the evaluator (found 2026-12-07): `csort.oro`, `histogram.oro` and `each-hist.oro` build on windows;
     cmd/build's `TestADefinitionIsABuffersHost` runs csort there too.
138. **A guard chain with a Boolean arm beside an `again` is shown as J that does not read
     back.** `loop i = 1 { i >= len(o) -> true; o[i - 1] > o[i] -> false; else -> again(i + 1) }`
     reduces to `i >= len(o) || (if o(i - 1) > o(i) { false } else { again(i + 1) })`, an `again`
     under an `if` (ADR 0015), which `TestShowTermReadsBackToItsTerm` refuses for every definition
     of the corpus. The program compiles; only its display is wrong. Found writing csort
     (2026-11-25), which folds a Boolean instead. **Closed**: it is printed as the chain
     it is, read again 2026-11-30.
139. **An unread call whose λ writes a cell was dropped: a wrong answer.** `same =
     slices.EqualFunc(a, b, fn(x, y) { k := k + 1; x == y })` with `same` never read printed `k`
     as 0, and JavaScript's `Array.every` likewise: both are declared pure, and the printers
     dropped an unread pure call without counting the λ it applies. Shipped with
     callbacks-written-2026-11-20; found writing §18.6's count without its guard (2026-11-25).
     **Fixed** 2026-11-25 ([over](../../gauntlet/results/over-2026-11-25.md)): a λ's latent effect
     is its call's (Lucassen and Gifford), so the call is kept and never moved.
140. **A valid assertion was refused after a proven one.** A comparator's laws over 0..999, each
     proven alone, were refused in sequence: an `assert` joins Γ after its point, and the first
     law's closed ∀ was one more quantifier block beside the second's goal, past the procedure's
     budget. Weakening broken: a true hypothesis lost a proof. Found probing stage 4
     (2026-11-25). **Fixed** 2026-11-25 ([factors](../../gauntlet/results/factors-2026-11-25.md)):
     Γ ∧ ¬φ decided factor by factor, the classes of shared symbols, a closed factor by its
     negation.
141. **A literal handed through a definition to a host lost its elements' set.** `histogram(array
     { 3, 1, 4, … })`, its `where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15`, was refused at
     the λ's store (*known: nothing*) unless the literal was `alloc`ed: β and δ fold the claim's
     `len(t) - 1` to 10, and the recognizer read only the unfolded form. Found by the words audit's
     second pass (2026-11-25). **Fixed** 2026-11-25 ([hostarg](../../gauntlet/results/hostarg-2026-11-25.md),
     ADR 0176): a claim is read modulo its folding; §18.6's histogram has no `alloc`.
142. **A write through a mode was lost: wrong answers.** `both(n, n)` with two `inout` parameters kept
     one of the two writes; `fmt.Sscan("1 2", a, a)` left 1 in `a`, where Go's own leaves 2; a
     definition with a mode bound to a name or handed to another definition wrote to a copy nobody
     read (`k = inc; k(n)` left n 0, and a buffer's read printed `<nil>`). Found deriving the
     variadic of places (2026-11-29). **Fixed** ([modes](../../gauntlet/results/modes-2026-11-29.md)):
     each refused where the call is written. So, the same day, are a λ over a cell the same
     call is lent, and a λ writing any cell at a call that lends a place (`inc(n, fn() { m := 5 })`
     left m 0).
143. **A map keyed by strings compiled: wrong answers on JavaScript.** Chapter 15 said keys are integers
     and nothing checked it. An absent `toString` was found, and a store under `__proto__` was lost.
     Found deriving the Go library's host maps (2026-11-29). **Fixed**
     ([mapkey](../../gauntlet/results/mapkey-2026-11-29.md)): refused on every target until a map is a
     partial function over any key with equality (ADR 0189).
144. **A store at an index a λ counts was refused, the program correct.** `kept[k] := v; k := k + 1` in
     a λ given to an `ordered` host owed `0 <= k`, and only a clamp `0 <= k` satisfied it: the host's
     calls are a loop the program does not see, and no invariant was asked of its cell. Found writing
     §19.8's visitor (2026-11-29). **Fixed** ([ordered](../../gauntlet/results/ordered-2026-11-29.md)):
     a cell whose first value and every write are naturals is a natural.
145. **A constant under a definition's Boolean claim was refused.** `few = 3; fn show(b ∈ Bool) {
     io.print_int(if b { 1 } else { 0 }) }`, `show(k == few)`: "not in normal form: few", on Go,
     JavaScript and the JVM, the program correct; so was `inc(k + few)`. Found there too
     (2026-11-29). **Fixed** ([constclaim](../../gauntlet/results/constclaim-2026-11-29.md)): a claim's
     condition is reduced while a definition's name is left in it.
146. **A variant was read as another: wrong answers on every target.** A tag was its place in its
     declaration and nothing else, so §11.5's `seconds('on)` of a switch was the light's second,
     25; `f('x(5))` of a program's own `'y ∪ 'x(Int)` at `f(o ∈ Option(Int))` printed 7; a map's
     read was taken apart by anybody's two constructors. Since variants were built. Found deriving
     a host callback's `Option` (2026-11-29). **Fixed** ([tagset](../../gauntlet/results/tagset-2026-11-29.md),
     ADR 0196): a tag is an element of its variant's set, and two sets' tags meet in no test.
147. **A double of an integer was a BigInt: wrong answers on JavaScript.** `round(F64, a ÷ x)` of an
     integer a divided BigInts, so 1 ÷ 1 == 1 was false, and a sum threw. The conversion was declared
     over −2⁵³..2⁵³, a point past JavaScript's word at each end. Found writing the first corpus program
     on doubles (2026-11-29). **Fixed** ([pastword](../../gauntlet/results/pastword-2026-11-29.md)): a
     declaration's integer set past every word of its target is refused.
148. **A double compared with a variable integer was refused in the compiler's words**, `round(F64, n)
     == n`: "IR_P does not verify: W6", on every target (2026-11-29). **Fixed** ([doubleint](../../gauntlet/results/doubleint-2026-11-30.md)).
149. **`round(Int, x)` of a double known at run time, printed, was refused in the compiler's words**:
     "IR_P does not verify: W5", on every target (2026-11-29). **Said**: an exact interior is numbers.md's
     step 2, not built, and the refusal says so ([doubleint](../../gauntlet/results/doubleint-2026-11-30.md)).
150. **A component named in a definition's `ensure` was read as the whole result**: `fn f(n ∈ 0..10)
     (a ∈ 0..10, b ∈ 0..10) ensure a <= b { (0, n) }` was refused as `a <= (0, n)` (2026-11-29, writing
     `tail-win.oro`). A true claim refused. **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)).
151. **A stated `invariant` took a loop's value its facts**: `k = loop i = 0, from = 0 { i >= n -> i; … }`
     gives `k <= n`, and with the true `invariant from <= i` added, `assert k <= n` was refused
     (2026-11-29). **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)): a mark is the identity on its value.
152. **Printing a nested loop's variable refused a program proven without it**: `tail-win.oro` with
     `print.print_int(from)` in its scan holds the read's position in arbitrary precision (2026-11-29).
     **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)): a proven claim was erased where the program holds an integer exactly.
153. **A host statement handed back its first argument**, whatever the header said, so a writer whose buffer
     came second gave back its source: `b[3]` was read past the source's end (2026-11-29). **Fixed**
     ([segments](../../gauntlet/results/segments-2026-11-29.md)): the value is the buffer lent.
154. **A definition lent a cell could declare no number it returns**: `fn f(s ∈ 0..1000 inout, n ∈ 0..10)
     (0..10)` was refused as "#setref is not a primitive" (2026-11-29). **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)).
155. **A record beside another result was refused**: `(p ∈ P, a ∈ 0..10)`, "declares 2 result(s) and does not
     produce them: the body yields 3" (2026-11-29). **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)), and an `ensure` over a record's
     leaves with it.
156. **A definition lent a place could not answer a record**, or take one and answer a number, and one lent a cell
     could not answer several results, or be lent a buffer too (2026-11-29). **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)).
157. **A component's declared set was decided by the intervals alone**: `(n / 2, n - n / 2)` in 0..1000 twice
     was refused (2026-11-29). **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)): by the logic too.
158. **A name a conditional defines had no value in a formula**: `lo <= hi` of a minimum and a maximum was proven,
     and refused as `φ ⇒ lo <= hi`, which is how a definition's claim is decided (2026-11-29). **Fixed** ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)).
159. **A definition's `ensure` is not a fact of its caller** where the body, in the call's place, does not show it
     again: `(x, y) = f(n)` with f's proven `ensure a <= b` over a loop, then `assert x <= y`, is refused
     (2026-11-29). **Fixed** ([ensured](../../gauntlet/results/ensured-2026-11-30.md)).
160. **An arm's binder could not shadow a name in scope**: `b = 3; case f(b) { 'some(b) -> … }` was refused as
     "a clause pattern is a constructor … got (some #0.0)", found testing `kept` (2026-11-30). **Fixed**
     ([kept](../../gauntlet/results/kept-2026-11-30.md)): the binder is named apart.
161. **An axiom's bare name was of no set**: `axiom Element ⊆ Node` in a module left `Node` unqualified, so an
     Element was refused where a Node was wanted, and no one was told (2026-11-30). **Fixed**
     ([kept](../../gauntlet/results/kept-2026-11-30.md)), and a name that is no set's is refused.
162. **A named claim is no set at a definition's parameter**: `f ∈ browser.EventListener` is refused where the arrow
     it names, `f ∈ fn(e ∈ browser.Event) ()`, is taken (2026-11-30). **Said**, with the arrow to write ([unprovided](../../gauntlet/results/unprovided-2026-11-30.md)).
163. **A program of a host a target has not is refused for another reason**: the counter on Go is told about its
     cell, not that Go has no `browser/document` (2026-11-30). **Fixed** ([unprovided](../../gauntlet/results/unprovided-2026-11-30.md)).
169. **A page was given files.** Every program compiled for `js` compiled for `browser`, `os.ReadFile` among them, since
     Node's declarations were in the layer below both; in a page it fails at its first line (2026-11-30). **Fixed**
     ([firstclass](../../gauntlet/results/firstclass-2026-11-30.md)): they are `node`'s, and the browser refuses them.
164. **One result beside a lent buffer could claim no set**: `fn take(b ∈ Array(0..9) linear) (r ∈ 0..9)` was refused,
     "declares 1 result(s) and does not produce them", and an `ensure` on it was read of the pair (2026-11-30).
     **Fixed** ([ensured](../../gauntlet/results/ensured-2026-11-30.md)).
165. **A store after a call that filled the buffer in a loop** and answered something was "a store into a frozen
     table" (2026-11-30). **Fixed** ([ensured](../../gauntlet/results/ensured-2026-11-30.md)): a loop's tuple is taken apart by its projections.
166. **An assertion with a `∀` over a buffer the program still writes** was refused as a function that mentions a
     cell, and one before a write as a name nothing defines (2026-11-30). **Fixed** ([ensured](../../gauntlet/results/ensured-2026-11-30.md)).
167. **An assertion was run**: `assert w(n) == 5` did w's write to `n`, and the assertion's erasure is the language's
     claim (chapter 17, ADR 0049) (2026-11-30). **Fixed** ([ensured](../../gauntlet/results/ensured-2026-11-30.md)): refused, its condition writes a place.
168. **An index did not know an assertion before it** (2026-11-30): only the claims after it did. **Fixed** ([ensured](../../gauntlet/results/ensured-2026-11-30.md)).
170. **A read was printed after the store that follows it**, on JavaScript: `x = (t[0] mod 100) + (t[1] mod 100);
     t[0] := t[1]; t[1] := x` read `t[0]` after it was stored over (2026-11-30). **Fixed** ([readorder](../../gauntlet/results/readorder-2026-11-30.md)).
171. **A map's length was read after the inserts that follow it**, on every target: `n = len(m)`, an insert, then `n`
     (2026-11-30). **Fixed** ([readorder](../../gauntlet/results/readorder-2026-11-30.md)).
172. **A table chosen by an `if` had one arm's length where the other's was unknown** (2026-11-30): a read past its end
     compiled. **Fixed** ([readorder](../../gauntlet/results/readorder-2026-11-30.md)).
173. **A value computed from a buffer by a loop or a rule was refused when a store follows**: `s = sum(t); t[0] := 1; s`
     (2026-11-30). **Fixed** ([mapstrings](../../gauntlet/results/mapstrings-2026-11-30.md)): β reads through the λ a loop applies, and binds it where it was written.
174. **A table read where it is made was refused at lowering**, `squares(12)[7]`, with a message of the compiler's own
     (2026-11-30). **Fixed** ([mapstrings](../../gauntlet/results/mapstrings-2026-11-30.md)): it is named, and its index owes its domain.
175. **A map's read bound to a name before a store is read as a table's**: `r = m[5]; m[5] := 2; case r { … }` is refused
     with *5 < len(m) does not follow* (2026-11-30). **Fixed** ([readnamed](../../gauntlet/results/readnamed-2026-11-30.md)).
176. **A parameter in the whole word was owed by no call**, nor one in a target's name of it, `go.Word` (2026-11-30): what
     its function ensured of a word was then assumed of 2⁶³ + n, and a read past a table's end was proven and compiled.
     **Fixed** ([setclaims](../../gauntlet/results/setclaims-2026-11-30.md)): a range is a range, and a name of one is what it names.
177. **A table's set was no claim of a result**, nor of what a function leaves in a buffer it is lent (2026-11-30):
     `fn f(n ∈ 0..1000) (Array(0..9)) { array { n } }` was accepted, where a test that it was not had been refused for
     another reason. **Fixed** ([setclaims](../../gauntlet/results/setclaims-2026-11-30.md)).
178. **A lent buffer's elements and a map's values were owed by no call** (2026-11-30), and assumed by the body: the read
     past a table's end again. **Fixed** ([setclaims](../../gauntlet/results/setclaims-2026-11-30.md)).
179. **A kept function's result was in one value's range**, where its set was a target's name (2026-11-30): windows'
     `readfile` was in its failure's 1..2^32-1. Found before a program was wrong. **Fixed** ([setclaims](../../gauntlet/results/setclaims-2026-11-30.md)).
180. **A result's claim on a function over a sum is refused as one over a function**: `fn f(m ∈ Option(0..9)) (0..9)`
     (2026-11-30). **Fixed** ([prodelems](../../gauntlet/results/prodelems-2026-12-01.md)): a sum is finitely many cases. And a sum's
     payload and a table of tuples' elements were owed at no call, which is finding 212.
181. **A relevant value is refused as unused where `ignore` discards what was made of it**: `(n, r) = os.ReadAt(…);
     ignore(r)` (2026-11-30). **Fixed** ([ignored](../../gauntlet/results/ignored-2026-11-30.md)).
182. **A buffer's length was unknown where a loop that hands it back stands where it is read** (2026-11-30). **Closed**: a
     lent buffer owes its elements since 178, and the claim binds it, so no program meets it.
183. **A tuple pattern over a tuple written there is taken for a function of the buffer**: `(x, y) = (b[i], b[j])`, then a
     store into b, is refused by R3 (2026-11-30). **Fixed** ([argerror](../../gauntlet/results/argerror-2026-11-30.md)).
184. **A block with a buffer may not end in a loop that gives nothing**: `var t := …; loop i = 0 { … -> (); … }` is refused
     as a scope whose value is a function (2026-11-30). **Fixed** ([argerror](../../gauntlet/results/argerror-2026-11-30.md)).
185. **A `case` on a call that fills a cell is refused**: `case json.Unmarshal(data, n) { … }` gives its λ three values where
     the call has one, and `r = json.Unmarshal(data, n); case r { … }` compiles (2026-11-30). **Fixed** ([argerror](../../gauntlet/results/argerror-2026-11-30.md)).
186. **An entry point's parameter was typed by its uses, its declared set unread**: `fn h(s ∈ String) (Int) { if s == "" {
     1 } else { 0 } }` was refused, "an integer and a String" (2026-11-30). **Fixed** ([words](../../gauntlet/results/words-2026-11-30.md)).
187. **`==` is not built at a table of integers past the word**: `a == b` at two parameters in `Array(Int)` is refused by
     the IR's own verifier, and at two tables of cubes as an operation left the word (2026-11-30). **Fixed**, but on windows
     at a declared table past the word ([zequal](../../gauntlet/results/zequal-2026-11-30.md)).
188. **A cell lent to a definition was of a range or a record only**: `fn p(s ∈ String inout) () { s := s ++ "x" }` was
     refused at every call, "the claim s ∈ String is not proven" (2026-11-30). **Fixed** ([words](../../gauntlet/results/words-2026-11-30.md)).
189. **Two equal tables were different on Go**: `==` at two parameters in `Array(0..2^80)` compiled to `slices.Equal` of two
     `[]*big.Int`, which compares pointers (2026-11-30). **Fixed** ([zequal](../../gauntlet/results/zequal-2026-11-30.md)).
190. **Two false claims on a product along a loop were accepted** (2026-11-30): `(0..0)` of `loop q = 0, p = 5 { q >= n -> p; else ->
     again(q + 1, p * q) }`, which is 5 at n = 0, and `(0..1)` of the factorial over 0..70000. Since 2026-11-26. **Fixed**
     ([prodbound](../../gauntlet/results/prodbound-2026-11-30.md)).
191. **A program that stores a record read one variable for another: a wrong answer.** `fn k(a) { x = io.print_int(a + 1); a * 100 + x }`
     called with a variable `x`, beside a store of a record, gave 808 for 708, on every target (2026-11-30). Since records, 2026-11-17.
     **Fixed** ([recordvar](../../gauntlet/results/recordvar-2026-11-30.md)).
192. **Each `if` statement with an effect doubled the code after it**: eight in a row compiled to 1,541 lines of Go, twenty not at
     all (2026-11-30). **Fixed** where the statement writes nothing ([unitjoin](../../gauntlet/results/unitjoin-2026-11-30.md)), and where it
     writes cells and buffers ([joins](../../gauntlet/results/joins-2026-11-30.md)).
193. **A loop that drives its index below 0 was accepted**, and on Windows wrote 81 entries before its buffer: `t = s + 1` in its
     body, `again(k - 1, t)`, the next iteration's t read as this one's (2026-11-30). Since 2026-10-13. **Fixed**
     ([ownvar](../../gauntlet/results/ownvar-2026-11-30.md)).
194. **A read 200 past a table's end was accepted** where a block before it binds a name of the same spelling (2026-11-30). Since
     2026-11-20. **Fixed** (the same).
195. **An assertion about a process's id was proven** of what a block before it called by the same name (2026-11-30). **Fixed** (the same).
196. **A block with a record's cell and a loop that reads a buffer was refused**: `r.x` after it is "the projection x reads a term whose
     record labels are not known" (2026-11-30). **Fixed** ([joins](../../gauntlet/results/joins-2026-11-30.md)).
197. **A record of one field was refused** as a result, a loop's variable or a table's element, and a literal table of records read by a label
     (2026-11-30). **Fixed** ([setclaim](../../gauntlet/results/setclaim-2026-11-30.md)).
198. **Five claims were decided by nothing**: a variant's payload at a parameter, an arrow's domain where it is applied, the same under a λ that
     writes a cell, a table and a map at a binder (2026-11-30). No body was decided under them. **Fixed**
     ([setclaim](../../gauntlet/results/setclaim-2026-11-30.md)).
199. **A tuple or a variant could not be claimed at a binder**, and `p[x mod 10]` of a table of ten was refused (2026-11-30). **Fixed** (the same).
200. **A record read its next version's field** (2026-12-01): `p = record { … }; p = record { x : …, y : p.x * p.x }` in a block whose value is a conditional of records gave `p.y` the new x squared, 256272 for 1272, on every target. **Fixed** ([openapart](../../gauntlet/results/openapart-2026-12-01.md)).
201. **A loop that carries a record or an option was refused** in 89 of 120 random programs: a loop's variable was a product where no rule took
     it apart, a loop of the unit before a jump, a buffer handed on by an arm that runs a loop first, a remainder bounded before `mod` was
     defined and not after (2026-12-01). **Fixed** ([loopcarry](../../gauntlet/results/loopcarry-2026-12-01.md)).
202. **A claim that reads a record parameter's field was proven by no call**: `where p.x < p.y` kept `p.x` a name of its own, and the body assumed
     of nothing (2026-12-01). **Fixed** ([trpdocument](../../gauntlet/results/trpdocument-2026-12-01.md)).
203. **A table that a definition with a `where` answers was a `String` at a C string's parameter** (2026-12-01): the checker read nothing under the
     obligation. **Fixed** (the same).
204. **An integer's numeral was not known to hold no NUL**: `"Ln " ++ decimal(n)` at SetWindowTextA was refused (2026-12-01). **Fixed** (the
     same).
205. **A table of tuples of two sorts, written out, was one table**: `array { (0, "a"), (1, "b") }` read in a loop was refused, a string beside an
     integer (2026-12-01). **Fixed** (the same).
206. **A read past a table's end compiled** (2026-12-01): `t[k]` at a window message's answer k, beside `len(t)`. Two facts' constants were added and
     wrapped. **Fixed** ([exactcomb](../../gauntlet/results/exactcomb-2026-12-01.md)).
207. **A number too large for a C struct's field compiled** (2026-12-01): `record { x : 2^32 + 1, y : 1 }` at a POINT was the point (1, 1), and at a LONG
     by address the same. No field was claimed in its set. **Fixed** ([structleaf](../../gauntlet/results/structleaf-2026-12-01.md)).
208. **What a value's own call wrote in a record was lost** (2026-12-01), on every target: `s.a := bump(s)`, where `bump` sets `s.b`, put the old `s.b`
     back, and so did a window procedure's write inside `s.a := SendMessageA(…)`. `p.l := e` read p before e. **Fixed**
     ([putorder](../../gauntlet/results/putorder-2026-12-01.md)).
209. **Two components written at once were one** (2026-12-01): `s.a, s.b := 1, 2` left `s.a` 0, `i, b[i] := 2, 8` wrote `b[2]`, and `x, x := 1, 2` was
     accepted. **Fixed** (the same).
210. **A buffer of tuples written in a conditional was refused where it was next read** (2026-12-01), and so a map of them, since a conditional that writes
     is a join (ADR 0198); an element `b[i].x := v`, a swap of two elements, a buffer of records beside another cell in a loop, since they could be
     written. **Fixed** (the same).
211. **A kept definition with a `where`, called in a condition, made the compiler reduce until it gave up** (2026-12-01), and the program was inlined
     whole, in silence, since definitions were kept: the call was marked each time it was reduced. **Fixed**
     ([trpwindow](../../gauntlet/results/trpwindow-2026-12-01.md)).
212. **A read past a table's end compiled** (2026-12-01): a call of `f(t ∈ Array((0..9, 0..9))) (r ∈ 0..9)` owed nothing of the table's elements, and
     what f answered was believed in 0..9. **Fixed** ([prodelems](../../gauntlet/results/prodelems-2026-12-01.md)).
213. **A program could make an address** (2026-12-01): `str.at(1234567)` was a String, `HeapFree` twice of one block corrupted the heap, and a window
     procedure could read memory at the integer `lParam`, the wrong place on i686; since the LLVM layer. **Fixed**
     ([noaddress](../../gauntlet/results/noaddress-2026-12-01.md)).
214. **The Win32 generator declared every `HRESULT`, and an enum whose name begins with H, a pointer**, in 2,452 of its 11,284 declarations (2026-12-01).
     **Fixed** (the same).
215. **A quoted name could be the compiler's own** (2026-12-01): `` `#null:windows/windef:HWND`() `` was a window that is none, and a parameter named
     `` `#k` `` captured the tuple's. **Fixed** (the same).
216. **A window's message sent to a window of another class** (2026-12-01, the compiler's session):
     `richedit.ExLineFromChar(w, 1234567)`, w a tooltip, crashes on both Windows triples; `w ∈ HWND` is any window. **Fixed** for the
     rich edit control (ADR 0201: `richedit.RICHEDIT`, chapter 21 §21.4); other classes of window have no kind yet.
217. **A dialog's template is any table of bytes** (2026-12-01, the compiler's session): `DialogBoxIndirectParamA` of 18 bytes
     promising 200 controls crashes. **Fixed** (2026-12-08, dialogvalue-2026-12-08): the raw call is the target's own, and a
     template is `windows/dialog`'s encoding of a DIALOG, so its header says what follows it.
218. **`FindTextEx`'s text with no UTF-16 zero compiles** (2026-12-01, the compiler's session), reading past the text. **Fixed**
     (2026-12-07, winscope-2026-12-07): FINDTEXTEXW the target's own, `richedit.find` ending the text with its zero pair.
219. **A find handle is any HANDLE** (2026-12-01, the compiler's session): `FindNextFileA` of a console handle, or after `FindClose`,
     crashes. The first half **fixed** (ADR 0201, a search's handle is a `fileapi.FIND`); the second (2026-12-07, winscope-2026-12-07):
     the raw calls the target's own, `fileapi.search` a fold that closes the search once and uses it after nothing.
220. **`winbase.GlobalFree` twice of one block** corrupts the heap (2026-12-01, the compiler's session). **Fixed** (2026-12-07,
     winscope-2026-12-07): GlobalAlloc and GlobalFree the target's own; no program needs a block that is no table.
221. **`InitOnceExecuteOnce` of a block the program made** crashed or hung (2026-12-01, the compiler's session). **Fixed** (ADR 0201:
     the block is made by `synchapi.InitOnceInitialize()`).
222. **`CreateWindowExA` of the class `MDICLIENT`** with no parameter crashes (2026-12-01, the compiler's session). Open.
223. **An `Option` of a handle kind no struct holds was refused in a window's state**, with `#null?:…` in the message (2026-12-01,
     the compiler's session). **Fixed** (ADR 0201).
224. **A claim past int64 that the body does not read was owed by nobody** (2026-12-01, the compiler's session): `fn f(n ∈ 0..2^64-1)
     { 0 }` called at -5 compiled, and so did a parameter only an `invariant` or a ∀ reads. **Refused** (ADR 0202's step).

Findings 219–299 are the compiler's session's to give, and 300 on the book's
(`C:/d/oroboros-data/exchange/`, where each is recorded with its smallest program). Sections are
named by the numbers of 2026-12-01 from here on.

300. **A result bounded only by an invariant relating three terms is ⊤ at its claim** (found 2026-11-23, recorded 2026-12-01):
     `invariant … ans + ans + a <= n …` is accepted and the result's claim then refused as `[-inf, +inf]`; a first arm the invariant
     excludes makes it compile, as `examples/logic/bsearch.oro` has. **Fixed** (2026-12-07, bookfindings-2026-12-06): an
     invariant's conjuncts bound each other. Chapter 19 §19.4's search is now the one a person would write.
301. **A `where y != 0` at an entry point does not discharge the same `where` of what it calls** (2026-12-01): `divide requires y != 0
     at a call, which does not follow`, with `ne(+0,y)` known. **Fixed** (2026-12-01, with ADR 0202).
302. **A parameter's set on a helper hides the argument from the invariant's entry check** (2026-12-01): `0 <= x && x <=
     #req("q", "n", …, x)` does not hold on entry. **Fixed** (2026-12-01, with ADR 0202).
303. **A loop variable started from a conditional or a shift is no term the entry check reads** (2026-12-01). **Fixed** (found
     compiling by the evaluator, 2026-12-07).
304. **A `case` ending a block that ends a loop's arm is refused as no tail** (2026-12-01), which costs a binary search its midpoint
     written twice. **Answered and built** (ADR 0202, hamza 2026-12-01): a choice whose arms jump is a tail where it ends a clause or a
     block. Chapter 13 §13.5 (a square root by bisection) and chapter 14 §14.10 (the search with its middle bound once) use it.
305. **The JVM's result type is `long` for a result claimed inside 32 bits** (2026-12-01). No wrong answer. **Fixed**
     (2026-12-08, resultset-2026-12-08): an entry point's result is ρ of its declared set, as its parameter is, `int` on the JVM.
306. **No zero of a record with a table component** (2026-12-01): a gap, not a defect; chapter 12's last section. **The refusal was
     lost** with the evaluator, which gave a table the empty table as its zero; restored (2026-12-08, resultset-2026-12-08), the
     empty table a C struct's table field's zero only. A set of tables of a fixed length, whose zero is pointwise, stays open.
307. **A variant at an entry point's parameter is refused as a closure**, `fn(#t, #p) { … }` (2026-12-01): the refusal is decided,
     the message is not about it. Chapter 11 §11.12 says in prose what is refused. **Fixed** (2026-12-07): refused by its reason.
308. **A record handed from one definition's parameter to another's is an arity error** (2026-12-01), found writing chapter 12:
     `fn says(p ∈ Place) { … north?(p) … }`. The chapter's example calls its one definition from `main`. **Fixed** (2026-12-01, with
     ADR 0202).
309. **The length of a rule stored for a host is not known to be the rule's** (2026-12-01), found writing chapter 14: `ascii(coded,
     0, len(coded))` with `coded` a rule is refused, and compiles with `alloc` written by the author, as the chapter's example does.
     **Fixed** (found compiling by the evaluator, 2026-12-07).
310. **A variant chosen by a run-time `if` and taken apart at once keeps its tag** (2026-12-07, the rewrite for the evaluator): `case`
     is no longer moved into the arms of the choice that made the variant, so `tour/pick.oro`, `tour/half.oro`, chapter 11's
     `option`, `five`, `nested`, `value`, chapter 14's `maybe` and chapter 17's results carry a tag and a slot in local variables and
     test the tag. No wrong answer; longer code. Chapters 1, 11, 14, 17 and 22 say what is there. **Fixed** (2026-12-08, choicecase-2026-12-08): a tag chosen by a test of plain values is that test, a payload read where the
     test is known is the arm's, and two choices on one test are one, so `pick` is `if n >= 10 { return 3 * (n * n) }; return
     0` and `digit_of` returns `c - 48` in its arm. A host's result too (hosttest-2026-12-08): its tag is a test of its error, `if v3 == nil { return 0 }; return 1` (chapter 17's
     `save`), chapter 22's `ReadFile` the program inside that test's arm.
311. **A length bound on a table of pairs does not bound a loop over it** (2026-12-07): chapter 14's `pairs.oro`, `where len(sides) <=
     1000`, sums into two words and returns a `*big.Int` (the result's bound is 10000 · 2⁶², the flat table's trips), where the
     old compiler proved the sum in the word. No wrong answer. **Fixed** (2026-12-07, quotientbound-2026-12-07): an assumption
     on a quotient by a constant bounds its operand by the preimage; chapter 14's listings are `int` again.
312. **A refusal no longer lists what is known** (2026-12-07): the `known:` line is gone from every "does not follow". Chapter 18
     taught reading it first; it now teaches making the list by hand and asking with a claim on a binding. A question for
     hamza and the compiler's session whether it comes back. **Fixed** (2026-12-08, known-2026-12-08): every "does not
     follow" says `known:` again, in the program's own names, the facts that touch the goal's values, nearest first, at most
     eight. Every refusal block in the book shows the line (36 blocks, 2026-12-09); chapter 2 says what it is at the first
     one and chapter 18 §18.4 teaches reading it first.
313. **Messages that lost their subject** (2026-12-07), each in a chapter's checked block: `ensure, result` alone for a failed
     `ensure` whose formula was a call (chapter 19 `ends`); `` `result#0` <= `result#1` `` for a tuple result's parts (19 `split`);
     `a table is a table, but Int is required here` (19 `bump`, 20); `0 <= n %% 2` with a doubled `%` (19 `no-rem`); `the result
     of result.err_map` where the program wrote `os.WriteFile` (17 `no-save`); `` lpstrFilter requires `…` != "" `` (21). **Fixed**
     (2026-12-08, subjects-2026-12-08): an `ensure` by its results' names, `r` and `a <= b`; `%` once; a table by its
     name and a literal as J writes it; a discarded value by the call the statement wrote; and the filter (cstringconst-2026-12-08):
     a literal list is encoded while compiling and each piece decided on its entry, `lpstrFilter[0][0] != "", which is false:
     lpstrFilter[0] is ("", "*.*")`, a run-time list's piece said `lpstrFilter[i][0]`.
314. **A `var` in a loop's arm whose function a host keeps is refused as "local state around a jump"** (2026-12-07), four words
     with no line and no ADR, where ADR 0205 item 4 says a `var` may stand around a jump. The refusal may be right (L37's rule,
     a kept callback's `var` in a scope that runs more than once); the message does not say so. Chapter 20 §20.6 describes the
     rule in prose. **Fixed** (2026-12-08, aroundjump-2026-12-08): ADR 0205 item 4 built, a `var` around a jump, its scope one
     pass of the block; a kept function that captures one is refused by L37's rule and its reason. Chapter 15 §15.2 shows one.
315. **A `known:` line names a value the program did not** (2026-12-09): chapter 21's `CreateFileA` refusal lists
     `` 0 <= `result#1`, 0 <= `result#1` + 2147483648, `result#1` <= 2147483647 ``, a host call's result by the compiler's
     own name, and none of the three touches the goal (`∃ i : p(i) == 0`, about a buffer's contents). **Fixed** (2026-12-12,
     numerals-2026-12-12): a value only the compiler named is said of nowhere.
316. **A `known:` line repeats a bound in weaker forms** (2026-12-09): `i <= 12, i <= 13, i <= 11` (chapter 15), `i <= 65536,
     i <= 65535` (22), `i <= len(t), i <= len(t) + 1` beside `i < len(t)` (14, 16), `0 <= 33 * sum, 0 <= 33 * sum + 1` (22). The
     eight places go to facts the strongest one implies, and the fact that matters may be the one left out. **Fixed** (the same):
     a fact another listed one gives by itself, the same terms at a tighter constant or an equation of them, is left out.

Rereading every chapter against the compiler of 2026-12-15 (`5dea4490`) found these; 317 to 324 were fixed the same day:

317. **Under `-checked` an export's own false result is neither tested nor refused.** `export fn r(n ∈ 0..1000) (0..255) { n }`
     with `gen -checked` on Go is `return v0`, with no note; an `ensure` there the same. Without the flag it is refused, and the
     same claim on a definition that is not exported is tested at each call. ADR 0232 item 2 lists a result's set and `ensure`.
     **Fixed** (2026-12-15): an export's claims are owed at the entry, tested there, and counted in the note.
318. **A store into a cell of a table of tables, under `-checked`, gives an internal message**: `g[1][2] := 5` of `var g := array {
     array { … } … }` is *IR_P does not verify … W7 … stores into %9, which is not a live buffer*. Without the flag it is refused
     as `2 < len(g[1])`, which is true of the rows and not the reason.
     **Fixed** (2026-12-15): refused by what it is, a store into a row, with and without the flag; the store itself is not built.
319. **`==` of two tables of tables gives an internal message**, *IR_P does not verify … W5 … flows into (eq …)*, at two parameters
     `Array(Array(0..9))`.
     **Fixed** (2026-12-15): it answers, row by row, at every depth. Chapter 14 shows one.
320. **A buffer of tables of integers of any size is refused by an operand's range.** Pascal's triangle, each row
     `t[i] := array { at(j - 1) + at(j) : j ∈ 0..i }` from the row above, is *an operand is [-inf, +inf], which is not inside
     target go's signed word … only a value in the signed word widens into arbitrary precision*, on Go and windows.
     **Fixed** (2026-12-15): chapter 15 §15.3 runs it.
321. **An arrow at an entry point's parameter is refused as a table**: `export fn f(k ∈ fn(u ∈ 0..9) (Int) pure, n ∈ 0..9) (Int)
     { k(n) }` is *k[n] is an indexing, and n < len(k) does not follow*. The reason is that a host has no such function to pass.
     **Fixed** (2026-12-15): refused by the reason.
322. **`(x << k) mod 2^64` with `k ∈ 0..63` is exact arithmetic**, `big.Int` on Go, where the exchange's L116 says a count proven
     below 64 is a machine shift. Written `x << (k mod 64)` it is one.
     **Fixed** (2026-12-15): a machine shift.
323. **On the browser a 64-bit rotation by a variable is refused**: `((x >> r) | (x << ((64 - r) mod 64))) mod 2^64` is *shr of a
     value held in the unsigned word as a pair … not a constant: not built (ir/pairs.go)*. `x >> r` alone is a `BigInt`, so the
     program is refused on one target for how a value is held. Chapter 8 says so.
     **Fixed** (2026-12-15): it compiles there, and chapter 8 §8.9 runs one.
324. **`len(g[0]) > 0` does not prove `g[0][0]`.** Named, `top = g[0]; if len(top) > 0 { top[0] }`, it does. Chapter 14 shows the
     named form.
     **Fixed** (2026-12-15): the unnamed form is proven.
325. **A sort's count does not follow of a table known while compiling.** `r = sort.by(array { 503, 87, … }, …)` and then
     `assert ∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x)` is refused in `main`, and is proven of the same
     call in a function whose table is a parameter. It is `sort.by`'s own `ensure`. **Fixed** (2026-12-19, litspec-2026-12-19): a
     table written out is one table wherever a claim names it.
326. **A refused induction says `…`**: `assert square(n + 1)` in `square` is *`…` + 1 < `…` is false*, where the parameter is `n`.
     **Fixed** (2026-12-19, sortends-2026-12-19): *n + 1 < n is false*.
327. **Termination does not read a callee's `ensure`.** Chapter 24's `count` goes on from `e = word_end(src, i)`; with `ensure r > i`
     on `word_end`, proven, the loop is still not proven to end. **Not so** (2026-12-19, sortends-2026-12-19): that loop was proven, with the
     `ensure` and without. The two of seven that were not are `sort.by`'s, a width that doubles and a walk by runs, and are proven now.
328. **A `false at:` line names a value the program did not** (2026-12-17): chapter 20's `least(sort.by(t, …))` says
     `false at: len(t) = 2, w = 2`, and `w` is the run width inside the library's sort. The `known:` line leaves such values out
     since finding 315. **Fixed** (2026-12-17, falseproj-2026-12-17): the values are the model projected onto the goal's variables
     and the facts the `known:` line chose, `false at: len(t) = 2`.
329. **A grammar used on a known text and on a text of the run, in one function, is refused** (2026-12-20, chapter 23). `total("[3,14,15]")`
     and `total(av[1])` in one `main`, `total` a parse by a `peg` grammar and a fold: *6 of 60 integer operation(s) cannot be proven to
     stay inside the word … [0, +inf] in q - 1*, and `q - 1` is `lib/grammar`'s machine's. Each call alone compiles, the first to its answer
     and the second with 60 of 60 proven. The chapter has them as two programs. **Fixed** the same day: the stack's bound was lost to the number of
     constants in the program, the widening now stopping last at the loop's guards (`guardThresholds`).
330. **A notation called as a function is said to be followed by the end of the file** (2026-12-20): `roman(os.Args()[0])` gives *roman is a
     notation, followed by its block, and here by the end of the file*, on the call's own line, where what follows is `)`. **Fixed** the same day
     (ADR 0258): *and here by ")"*.
331. **A notation used in the file that declares it is a parse error that does not say why** (2026-12-20): `pub notation twice(w ∈ String) …`
     and `twice { ab }` below it give *"{" where ")" was expected*. A notation is a keyword of the files that `use` its module; the refusal
     could say so. **Fixed** the same day (ADR 0258): the file that declares a notation writes it bare.
332. **In a loop, an arm's test of a table's element does not bound the element in a later arm** (2026-12-20, chapter 23's `value`):
     `src[j] < 48 -> n; src[j] > 57 -> n; else -> again(j + 1, n * 10 + src[j] - 48)` leaves the result *[-inf, 10000000197]*; with
     `d = src[j] - 48` bound once and `if d < 0 || d > 9` it is proven. In a `case` outside a loop the two arms do bound it. **Fixed** the same day: one operation of the same values
     is one value, and starts from what is known of it (`ir/onevalue.go`).
333. **A parse promises nothing of its events** (2026-12-20, chapter 23): `grammar.parse` answers positions that lie inside the text and
     tokens whose bytes are their rule's, and has no `ensure` that says either, so a fold tests each position and each byte again. Open: it needs the
     machine's loop to carry what its events and its stack of positions hold (not-built.md).
334. **A notation's answer is no end of a range** (2026-12-20): `fn clamp(y ∈ 0..roman { MMM })` is *0..#notation(6, -45, numerals.roman(" MMM "))
     is not a type*, which shows the reader's own form, and with `top = roman { MMM }` named first, *0..top is not a type*, where
     `top = 3000` is one. In an `assert` the block is refused in the compiler's words (*a notation's block stands where the program
     computes a value, not in a claim*) and a name for it is accepted. **Half fixed** the same day: a constant computed of numerals and constants,
     `top = 3 * 1000`, is an end as `3 * 1000` is, and a computed one is refused saying to write `where x <= top`. An end that is
     computed waits for a program: a set is read before anything is (not-built.md).
335. **A module's function could not name the module's own variant in its header, once another file used it** (2026-12-20, met modelling
     state machines): `pub set Light = 'red ∪ 'green` and `pub fn code(l ∈ Light)` in one file, used from another, gave *its header's
     parameter l names Light, which is no set*. **Fixed** the same day: a header's set is the module's own, as one in a body was.
336. **`string_of(d)` in a notation's refusal shows no number** (2026-12-20): `"it has " ++ string_of(d) ++ " bytes"`, d = 8, is *it has  bytes*.
     **No defect**: `string_of` is the text of one character by its number (chapter 10), here the backspace; `decimal(d)` is *it has 8 bytes*.
337. **A host's text given to `utf8_encode` is refused by the verifier's own words** (2026-12-20, chapter 27): `args = os.Args()` and
     `len(utf8_encode(args[i]))` give *IR_P does not verify: W5: %23 is go.bytestring and flows into utf8-encode's argument 1, which is string*.
     The program is wrong, a `bytestring` is no `String`, and the refusal due is the one that says so in the program's words; `len(args[i])`
     is what was meant. **Fixed** 2026-12-21: refused where it is staged, *… is the host's go.bytestring, but String is required here:
     go.text(…) is a host's text as one*. (`repro/finding-337/encode-bytestring.oro` in the exchange folder.)
338. **A loop finds an invariant that is one equation, and not one that is two sentences about three fields** (2026-12-20, chapter 27): the
     bank's loop over `pay`, whose `where` is `s.a + s.b == 1000`, needs no `invariant`; the lock's loop over `step` is refused without the
     line, *step requires … which does not follow here … false at: i = 2*, though the candidate is `step`'s own `where`, written on both
     sides of its header. A question more than a defect: a callee's `where` that is also its `ensure` is a candidate worth trying whole.
     §27.5 teaches the line as needed. **Fixed** (2026-12-23, L200): a claim not proven in a loop, of the loop's variables alone, is
     tried whole as its invariant. §22.5's lock loop has no `invariant` line and says why none is needed.
339. **An invariant that multiplies a loop's count by a number with a point reaches the verifier** (2026-12-21, chapter 9): over
     `loop i = 0, a = 1000.000`, whose step is `round(D(3, 0..10^4), a - 0.0056, 'down)`, the line `invariant 1000 - i * 0.02 <= a` gives
     *IR_P does not verify: f: W9: (mul …) with no mode in IR_P*. **Fixed** the same day: the operation takes the mode its fact proves. (`repro/finding-339/invariant-mul.oro`.)
340. **A true invariant about a number is refused on entry** (2026-12-21, chapter 9): the same loop with
     `invariant 1000 - i * 0.02 <= a && a <= 1000` is refused, *a loop's invariant does not hold on entry: 1000 - 0 * 0.02 <= 1000.0 &&
     1000.0 <= 1000*, a sentence that is true as printed. With `a <= 1000` alone the refusal is the honest one, that `round`'s value is
     not shown inside its set. §9.9's index keeps its two indexes in their set by an arm that stops the loop, which needs no invariant.
     **Fixed** the same day: the logic folds constants of ℚ as the computation does, so an invariant over a decimal compares it with
     constants exactly. (`repro/finding-340/true-on-entry.oro`.)
341. **A literal table given to a host that writes it is the table every equal literal shares** (2026-12-21, chapter 28): with
     `silent.fill`, not pure and with no claim, whose Go is `copy(${b}, ${s})`, the program `ignore(silent.fill(utf8_encode("...."), "abcd"))`
     then `t = utf8_encode("....")` and `t[i]`, i = 0 at run, prints 97 where the language says 46: the Go gives the call the
     literal's static table, and the next use of the literal reads it. **A wrong answer**, on Go; other targets and an `array { … }`
     literal not tried. The program is accepted because a table made where it stands is the call's own, which static data is not.
     Chapter 28 gives such a host a `var` only. **Fixed** 2026-12-21 (on the compiler's branch, L166): a table made where it stands, given where
     a call may write, is made for the call. (`repro/finding-341/literal-written.oro`.)
342. **An `Option` given where its value is wanted is called a tuple of 2** (2026-12-21, TinyRetroPad's tutorial): `w = winuser.CreateWindowExA(…)`
     and `winuser.SetWindowTextA(w, "hello")` give *in argument 1 of `windows/winuser`.SetWindowTextA: a tuple of 2 is a tuple, but
     `windows/windef`.HWND is required here*. The refusal is right and its words are the representation's: the reader wrote an
     `Option(HWND)` and forgot the `case`. **Fixed** the same day: *the argument is a value of Option, a variant, but … HWND is required
     here: take it apart with `case … { 'some(x) -> …; 'none -> … }`*. (`repro/finding-342/option-as-tuple.oro`.)
343. **A refusal names a C string's variant of a function, `CreateFileA#nul1`** (2026-12-21, TinyRetroPad's tutorial, lesson 5): a table
     with no 0 given to `fileapi.CreateFileA` is refused, rightly, as *`windows/fileapi`.`CreateFileA#nul1`'s `where` is false at a call:
     … requires ∃ i ∈ 0..len(p) - 1 : p(i) == 0, which does not hold*: the name is one no program wrote, and `p(i)` is `p[i]` to a reader.
     **Fixed** the same day, the name: a C string's variant is named by the declaration the program called, `CreateFileA`, here in
     chapter 25's `no-cbuf` and in the tutorial's lesson 5. `p(i)` stays: a table is a function and `t(1)` is the language's, which chapter 14
     says and does not show applied.
344. **A `case` whose arms are a value and the unit is accepted where the same `if` is refused** (2026-12-21, TinyRetroPad's tutorial): on
     windows, `if on { winuser.ShowWindow(b, 5) } else { () }` in a function declared `()` is refused, *one arm of a choice gives the unit ()
     and another a value*, and `case w { 'some(b) -> winuser.ShowWindow(b, 0); 'none -> () }`, w an `Option(HWND)` known only at run time, is
     accepted, also bound to a name and answered from a function declared `()`. A question: which of the two is meant. The tutorial's
     lesson 1 shows the `if`. **Answered and fixed** the same day: the `if` was right and the `case` a wrong acceptance, decided by its
     first arm alone, `'none` first; every arm is asked now. As a statement, its value discarded, either stands.
     (`repro/finding-344/if-arms.oro` and `case-arms.oro`.)
345. **A window read before any call on its owner is refused where a later call writes the owner and another object was written between**
     (2026-12-22, chapter 24): with two shelves a and b, each made new, `seen = shelf.look(a)`, `shelf.refill(b, …)`, `seen` read, and then
     `shelf.refill(a, …)` with nothing read after it, the program is refused, *shelf.look is a window into the host's memory, and it is read after
     shelf.refill, which may write that memory*. Without the last line it is accepted, and so is each half alone. A correct program refused,
     and the refusal does not say which `refill`. §24.5 shows the two halves as two programs. **Answered** (2026-12-23, L192): it is
     the declaration's. `refill` said nothing of what it keeps, so the shelf it is given may be kept, and `ensure b' ↦ _`, which is
     true of it, makes the one program accepted. The chapter's module takes the clause in its next round; the two programs stand.
     (`repro/finding-345/window-before-a-later-write.oro`, with its `shelf/go.oro`.)
346. **Four messages name a word that is gone** (2026-12-23, the words of ADR 0268): the refusal §23.5 quotes ends *declare it
     `ensure x' == x` where the host says so, or `linear`* (`eval/kinds.go`), where the word is `inout` and writing `linear` is itself
     refused; a target's result that *names no `linear` parameter's storage* and *a segment is of a `linear` table*
     (`core/jreadtarget.go`, `emit/target.go`); and *a spec* in `core/jreadtarget.go`'s message for a header's formula. The chapter
     said beside the quote that the word was the older spelling. **Fixed** (2026-12-23, L199): each says `inout`, or nothing, and
     the chapter's sentence is gone.
347. **A claim that is a function of the logic in `Bool` is refused by the arity of something else** (2026-12-23, chapter 20):
     `fn even(n ∈ Nat) (Bool) { if n == 0 { true } else { !even(n - 1) } }` under `fn two(n ∈ Nat) () ensure even(2 * n) { … }`, used
     as `two(3)`, is refused *two's condition is not decided: even is a function of 0, given 1*. The same `even` in `assert even(0)`
     gets the reason: *even calls itself and is in Bool: such a function's values are integers … one of another sort is not built*.
     The first should say the second. (`repro/finding-347/bool-in-ensure.oro` and `bool-in-assert.oro`.) **Fixed** (2026-12-23,
     L199): a refused function's equation was left half read, and it is forgotten now; both say the reason.
348. **A buffer handed back needs the mode on its result, and without it the refusal is of a length** (2026-12-23, §15.6):
     `export fn squares(dst ∈ Array(0..10000) inout) (dst' ∈ Array(0..10000) inout)` is accepted, and with the result written
     `(dst' ∈ Array(0..10000))` it is refused *squares's result in Array(0..10000) is not decided: len of ()*. ADR 0268 says a result
     has no mode. A question: is the mode on a primed result meant to stay, and if so the refusal should ask for it.
     (`repro/finding-348/handback-no-mode.oro`.) **Fixed** (2026-12-23, L199): the prime says it, `(dst' ∈ Array(0..10000))` is the
     form, and `inout` written there is refused, *a result takes no mode*. §15.6 says so.
349. **TinyRetroPad was refused, and for a reason that was not the reason** (2026-12-23, found checking its tutorial): `oro build
     -target=windows trp.oro`, built by the compiler of 2026-12-21, was refused by main's (a2ab52e3): *the body of menus.context_menu
     is a computation, not a value, so unfolding it would repeat its effects*. Renaming or deleting that table moved the refusal to
     the next one. Two faults (L199's answer). A definition called twice is proven once, and its copies had lost what a host
     promises of every element, so the save dialog's promise that a path holds a zero was gone and the save was refused. And a
     refused windows build is compiled again, where every constant table of pairs was taken for a computation, so the message was of
     that and not of the refusal. **Fixed** (2026-12-23, `next` 85dec8c6): the editor builds unchanged. The small program of the
     repro is still refused, truly: its window procedure counts in a `var` with no bound.
     (`repro/finding-349/`; the sure repro is TinyRetroPad itself, d109f2b.)
350. **A buffer made of `""` or of `(0, 0)` is filled by a loop the host already ran** (2026-12-23, §15.3): on Go,
     `var b := array { "" : _ ∈ 0..3 }` is `make([]string, 4)` and then a loop storing `""` at each position, and one made of `(0, 0)`
     two `make`s and a loop storing `byte(0)` into each; made of `0` or of `false` it is the `make` alone. Since a table made of `0`
     is of numbers (L200), `""` and `(0, 0)` are what a program must write, so the form the compiler asks for is the one that pays.
     A cost, no wrong answer; the other targets not looked at. §15.3 does not say that the buffer costs nothing.
     (`repro/finding-350/`.) **Fixed for `(0, 0)`** (2026-12-23, L201): two `make`s and no loop. One made of `""` still has its
     loop, which the compiler's session keeps in not-built.md. Open for that.
351. **A map's refusal cites a table's definition** (2026-12-23, §16.1): `m = map { 1 : "one", 2 : 2 }` is refused, rightly, *a map's
     values are of one sort, and the value of its row 1 is a String and the value of its row 2 an integer (data.md: a table is a
     function [0, n) → S)*. The parenthesis is a table's, and a map is no function on [0, n). The chapter quotes it as it is.
     **Fixed** (2026-12-23, L201): *(maps.md: a map is a finite function, its keys of one set and its values of one)*.
352. **A refusal inside a definition with no header says a line that is neither the call's nor the read's** (2026-12-23, §11.6):
     with `set Shape = 'circle(Int) ∪ 'rect((Int, Int)) ∪ 'point` and `fn area(s) { case s { …; 'rect(p) -> p[0] * p[1]; … } }`, the
     call `area('rect(3))` on line 14 is refused *main, line 5: an integer literal is read as a table or called, and it is Int*.
     Line 5 is `fn area(s) {`; the read `p[0]` is on line 8. The refusal is right (no header says `s` is a `Shape`, so the value is
     held to nothing until it is read), and names neither `p` nor `'rect`. With `s ∈ Shape` in the header the message is the good
     one, *area's `s'rect`: an integer literal is Int, but Int × Int is required here*, at line 14, and the chapter writes the
     header. (`repro/finding-352/`.) **Fixed** (2026-12-23, L202): such a refusal says the line of the arm or of the `case`
     it is decided in; six quoted refusals in chapters 22 and 25 moved to their own lines with it.
353. **A table of the wrong elements in a tag is refused without its entry** (2026-12-23, §14.9): with
     `set Reply = 'body(Array(0..255)) ∪ …` and `fn size(r ∈ Reply)`, the value `'body(array { 72, 305, 33 })` is refused *size's
     parameter `r'body` is in Array(0..255), and is given a value outside it*: neither 305 nor its place is said. A string in the
     same table is told better, *in entry 1 of a table: a string literal is String, but 0..255 is required here*, and so is a
     number out of range in a record in a tag, *`s'rect`.height is declared in 0..1000, and a call passes 4000*. The chapter quotes
     it as it is. (`repro/finding-353/`.) **Fixed** (2026-12-23, L202): *… and is given a value outside it: entry 2 is 305*.
     Looking at it found a wrong answer the book had not met: a table that is a part of a record or of a pair was never asked
     for its set, so `record { b : array { 72, 305, 33 }, k : 1 }` given where `b ∈ Array(0..255)` compiled and answered 305.
     It is refused now, with the entry. No chapter showed one accepted.
354. **A pattern of too many names in a tag is refused at another function's name and line** (2026-12-23, §11.6): with
     `set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point` and, in `fn area(s ∈ Shape) (Int)`, the arm `'rect(w, h, d) -> w * h` on
     line 8, the program is refused *main, line 5: a pattern of 3 name(s) takes apart a value of 2 components: a product is its
     components, each named once (products.md)*. The pattern is `area`'s and on line 8; line 5 is `area`'s header, and `main` is
     only where it is called from. `'rect((w, h, d))` says the same. The chapter shows the value of three parts, whose refusal
     is exact, and not this pattern. (`repro/finding-354/`.) **Fixed** (2026-12-23, L205): *area, line 8*. A refusal names
     the function its line is in, and nine quoted refusals of eight chapters changed a name with it.
355. **A set that is not `pub` is refused from another module as if it did not exist** (2026-12-23, §11.12): with `set Side =
     0..1000` in `shapes.oro` and no `pub`, `fn double(n ∈ shapes.Side)` in a file that uses `shapes` is refused *its header's
     parameter n names shapes.Side, which is no set: not one of the language's and not declared by target go … Declare it, import
     the module that does, or correct the name*. The module is imported and the name is correct; what is missing is `pub`. A
     function gets the exact words (§4.4): *module geometry defines twice and does not make it `pub`*. A name `shapes` never had,
     `shapes.Nope`, is refused in the same words as the private one. The chapter says the private one in a sentence.
     (`repro/finding-355/`.) **Fixed in part** (2026-12-23, L205): *module shapes defines the set Side and does not make it
     `pub`*; what is left is finding 359.
356. **A header that names no set is followed by a refusal that only follows from it** (2026-12-23, §11.12): `fn double(n ∈ Side)
     (0..2000) { n * 2 }`, with no `Side` anywhere, is told twice: *double: its header's parameter n names Side, which is no set
     …*, and then *double, line 3: the body does not establish 0 <= result && result <= 2000; its result is [-inf, +inf]*. The
     second is true only because the first left `n` with no set, and §0.3 says a mistake that follows from another is not told.
     The chapter's refused header answers `0..4` from constants, so it prints the first line alone. (`repro/finding-356/`.)
     **Fixed** (2026-12-23, L205): a refused header's result is no longer asked.
357. **An integer past the word is not rounded onto `F64` while compiling** (2026-12-24, §9.11): `round(F64, 2^70)` is refused,
     *round(F64, `1180591620717411303424`) must be within ±2^53, where it is one: not proven (it is in
     [1.1805916207174113e+21, 1.1805916207174113e+21])*, and so are `10^21` and `9223372036854775808`. Each is a constant, and
     2⁷⁰ is a double exactly. `round(F64, 1e21)`, the same number as `10^21` written as a decimal, folds and prints `1e+21`, and
     so do `2^53 + 1` and `9223372036854775807`: the line is `int64`'s end, which is no line of the language's. The chapter
     writes its large doubles as decimals. (`repro/finding-357/`.) **Fixed** (2026-12-24, L207): `round(F64, 2^70)` folds and
     prints `1.1805916207174113e+21`.
358. **A double given to `num.decimal` is refused in the library's own words** (2026-12-24, §9.11):
     `num.decimal(round(F64, 0.1), 2)` is refused *main: x * 100 is a number of N made from doubles and not rounded …*. `x` and
     `* 100` are `num.decimal`'s, no line is said, and nothing says that `num.decimal` takes no double or that
     `double.decimal` is a double's text. The chapter quotes it and explains whose `x * 100` it is. (`repro/finding-358/`.)
     **Fixed in part** (2026-12-24, L207): the refusal says where, *main, line 38 of module num*. It still speaks of
     `num.decimal`'s `x * 100` and names neither `num.decimal` nor `double.decimal`.
359. **A private set is said private only where its module has another that is `pub`** (2026-12-24, §11.12): with `set Level =
     0..100` and `pub fn room` in `tanks.oro`, `fn twice(l ∈ tanks.Level)` in a file that uses `tanks` is still refused *names
     tanks.Level, which is no set … Declare it, import the module that does, or correct the name*. Add `pub set Other = 0..5`
     to `tanks.oro` and the same line is refused *module tanks defines the set Level and does not make it `pub`*, L205's good
     message. The chapter says a private set is refused and quotes neither. (`repro/finding-359/`.) **Fixed** (2026-12-24,
     L207): the one private set of a module is said private.
360. **What `send` owes is told of a parameter nobody wrote, `m'add`** (2026-12-24, §26.3): with `'add(0..100)` in the set and
     `send(c, 'add(k))`, k ∈ 0..200 and 150 passed, the refusal is *feed, line 5: send's parameter `m'add` is declared in
     0..100, and a call passes 150*. The reader wrote `'add(k)`; `m'add` is the compiler's name for that slot. The chapter
     quotes it and says what it means. (`repro/finding-360/`.) **Fixed** (2026-12-24, L208): *what `'add` carries in the
     message sent is declared in 0..100, and a call passes 150*.
361. **A step that may not end is accepted, and the program stands still** (2026-12-24, §26.9, §26.13): spec/processes.md §9
     refuses "a loop round a `receive` with, inside it, one that may not end". In `step-never-ends.oro` an arm runs `loop i = k
     { i == 50 -> i; else -> again(i + 2) }` on a message's `k ∈ 0..100`; it is accepted with the note *1 of 2 loop(s) proven
     terminating*, and sent `'spin(3)` the program never ends on Go, every other process held, since one loop gives each
     message its step. The chapter says a step is to end and that this is not refused today. (`repro/finding-361/`.)
     **Fixed** (2026-12-24, L208): *a process has a step that is not proven to end, and every other process waits for it*;
     §26.9 shows the refusal and its two repairs.
362. **`oro check -v` says nothing of a process, and a process's refusal is said twice** (2026-12-24): of `count.oro` it
     prints `main 0/0 ops 0/0 loops` and no line for `count`, whose one addition `oro gen` notes as bounded. And a refused
     operation in a process (`refused-twice.oro`) is printed once as `worker:` and once more as `intervals-worker:`, each
     time with an interval whose upper end is a number of some nine hundred digits. The chapter shows a process's proof by
     `oro gen`'s note. (`repro/finding-362/`.) **Fixed** (2026-12-24, L208).
363. **A table of a variant that carries something, as a parameter's set, is refused in the compiler's own words**
     (2026-12-24, chapter 13): `fn run(steps ∈ Array(Step))` with `set Step = 'add(0..9) ∪ 'double ∪ 'stop` is refused
     *run: `array`(`Step#sets`(int(0, 9))) is not a type*, no line. `Array(Light)` with `set Light = 'red ∪ 'green` is
     accepted and runs. The new part of §13.5 loops over a map's answers in its place. (`repro/finding-363/`.)
     **Fixed** (2026-12-24, L208): a definition takes one, and §14.11 has the program; an entry point is refused in words.
364. **A refusal in a definition that is called names the caller with the definition's line** (2026-12-24, §17): in
     `no-share.oro` the division is on line 1, in `share`, and the refusal is *each, line 1: `/` requires people != 0*; `each`
     is on line 3. L205 has a refusal name the function its line is in. The chapter quotes the two lines under it.
     (`repro/finding-364/`.) **Fixed** (2026-12-24, L208): a refusal names the definition its line is in.
365. **What a plain value owes at an `Option` is told of a parameter nobody wrote, `d'some`** (2026-12-24, §11.7): with
     `fn shown(d ∈ Option(0..9))`, `shown(12)` and `shown('some(12))` are refused *shown's parameter `d'some` is declared in
     0..9, and a call passes 12*. It is finding 360 again, mended for `send` and not for a definition's own parameter. The
     chapter quotes it and says what `d'some` is. (`repro/finding-365/`.) **Fixed** (2026-12-24).
366. **An answer that leaves `'some` out is refused at the caller, as a literal, where the definition is called with a
     constant** (2026-12-24, §11.7): `fn large(n ∈ 0..9) (Option(0..9)) { if n > 4 { n } else { 'none } }`, exported, is
     refused well, *large, line 2: one arm of a choice gives Int and another an Option: no set holds both*. Not exported and
     called as `large(7)` on line 11 of `main`, it is *main, line 11: large's answer: an integer literal is Int, but
     Option(0..9) is required here*: the caller's name and line, and `n` called a literal because 7 was staged into it. The
     chapter shows the exported form. (`repro/finding-366/`.) **Fixed** (2026-12-24).
367. **A member a dictionary does not have is refused without saying which it has** (2026-12-24, §23.7): `record { code :
     404 }` at `browser.ResponseInit` is refused *a record with code is given as browser.ResponseInit, which has no such
     member (`browser/ResponseInit` has those it has)*. The parenthesis says nothing; the three members, or the nearest name,
     would. The chapter says a label the dictionary lacks is refused and quotes nothing. (`repro/finding-367/`.) **Fixed** (2026-12-24).
368. **An entry outside a table of a variant is refused without the entry** (2026-12-24, §14.11): `run(array { 'add(3),
     'times(70), 'stop })` at `Array(Step)`, `'times(0..9)`, is refused *run's parameter steps is in Array(Step), and is
     given a value outside it*: neither the entry, nor `'times`, nor 70 against 0..9. Finding 353 was the same of a table in
     a tag. The chapter quotes it and says which entry it is. (`repro/finding-368/`.) **Fixed** (2026-12-24).
369. **A process whose one message is `()` is refused as a value applied to a function** (2026-12-24, §26.8): a wait wants
     one message, and `set Wake = 'up` is refused well, *a variant has two constructors or more: one alone says nothing its
     payload does not*. Its payload is nothing, so the set is `()`; and `fn main() () receive () { send(self, ()); receive {
     () -> … } }` is refused *main, line 4: a value is applied to a function*, on windows with *IR_P does not verify: W5: %2
     is int 0 0 and flows into #send:prod()'s argument 2, which is prod()* beside it, the verifier reached. The chapter's
     waits take a set of two, `'up ∪ 'stop`. (`repro/finding-369/`.) **Fixed** (2026-12-25, L212): it runs, and is §26.8's `wake.oro`.
370. **A message for later in a function the host keeps is refused in words that allow it** (2026-12-24, §26.8):
     `time.AfterFunc(d, fn() { send(me, 'rang, 50) })` is refused *`send` in a function the host calls later … which can
     only send to one, `send(a, m)` written in the function itself*. It names `send` as what is wrong and `send` as what is
     right, and not the time, which is the difference. The chapter says the rule and quotes nothing.
     (`repro/finding-370/`.) **Fixed** (2026-12-25, L212): *`send(a, m, ms)` in a function the host calls later … which can only send to one, `send(a, m)` written in the function itself*.
371. **A buffer sent from a function the host keeps is refused as a window procedure's state** (2026-12-24, §26.8): with
     `var b := array { 1, 2, 3 }`, `time.AfterFunc(d, fn() { send(me, 'rows(b)) })` is refused *a callback's state is given
     a set where it is lent, `s ∈ S inout`, and this one is lent nowhere (ADR 0133)*. A cell read there is refused well, by
     ADR 0267's sentence (*n is read here, and a function given to a host that may run two calls of it at once touches it
     too*). The chapter says a `var` stays where it is and quotes nothing. (`repro/finding-371/`.) **Fixed** (2026-12-25, L212): *a function the host keeps touches b, a `var`, which holds a table: what such a function reads and writes later is a number, a Bool, or a value of a set that is said where the `var` is lent*. Since 2027-01-01 such a place may hold a table, and this one is refused by ADR 0267's sentence, as the cell is.
372. **Three refusals of `remove` end by saying that a map is a map** (2026-12-24, §16.6): `remove(club.members, 1)`, a
     record's part, and `f = remove; f(room, 1)` are both refused *… what is given here in the map's place is a map*; and
     where a program's own `remove(n, k)` hides the language's, `remove(room, 1)` is *remove's n: a map is a map, but 0..100
     is required here*. The first wants "a part of a record, which is not lent yet", the second "remove is given to nobody
     as a value", the third "a map" once. The chapter quotes the first and reads it for its first half. Beside these,
     `remove room[k]`, the form of two days, is *"room" after a statement*, which is fair to a form no book teaches any
     more. (`repro/finding-372/`.) **Fixed** (2026-12-25, L212): *this map is given by none: a record's part is not lent yet, and `remove` is given to nobody as a value*.
373. **A definition may be named `case`, `var`, `fn` or `receive`** (2026-12-24, §16.6): `fn loop(n) …` and `fn if(n) …`
     are refused, *the program defines `loop`, which is the language's own*. `fn case(n ∈ 0..9) (0..9) { n }`, and the same
     named `var`, `fn` or `receive`, compile where nothing calls them; a call is a syntax error at its own line. The
     chapter says only that `if` and `loop` are words. (`repro/finding-373/`.) **Fixed** (2026-12-25, L212): *a definition named `case`: the word begins a form of the language, so nothing could call it; choose another name*.
374. **The chapter on processes said its programs have one output, and three had more** (2026-12-24, §26.12; found by the
     compiler's session, parallel-research §1, which ran each program in every order the five laws allow): `rally.oro`
     watched `bob`, so `main` could end before `ada` said that she had won, 332 orders of 1,000; `primes.oro` may tell
     `main` of 3 before 2, each stage sending its own prime, and `keep.oro` may say that a worker begins again before job 1
     is said to be done. No target has ever run them so. `rally` is mended, `main` watching `ada`. The other two are right
     only by a sixth law, that what was sent because of a message arrives after it, which hamza
     decided on 2026-12-25: the language promises it. **Fixed** in the book: §26.12 has six laws, `told.oro` for the new
     one, and says why each program has one output.
375. **A `try` that binds a plain name is refused as a constructor nobody wrote** (2026-12-24, chapter 17): `try a =
     half(n), b = half(a) { … }`, where the book writes `try result.'ok(a) = half(n)`, is refused *try: case: 'a is not a
     constructor of any variant type in scope*. The program wrote `a`, with no quote. com-research §1 writes its program
     this way. (`repro/finding-375/`.) **Fixed** (2026-12-25, L213): *`try` takes a success apart, and `a` is a name alone: write its constructor, `try result.'ok(a) = …`, or `try 'some(a) = …` of an Option*; §17.3 shows it before the working form (`no-bare.oro`).
376. **A result declared in `num.F32` is not decided** (2026-12-25, §9.11; a wrong answer): `fn half(x ∈ F64) (num.F32) {
     round(F64, x ÷ 2) }` is accepted, and `half(round(F64, 0.2))` prints `0.1`, the double nearest a tenth, which is no
     float. `export fn same(x ∈ F64) (num.F32) { x }` is accepted too. The same value at a *parameter* in `num.F32` is
     refused. The chapter's functions round onto the set they declare, so none shows it. (`repro/finding-376/`.) **Fixed** (2026-12-25, L213): a set of numbers is a claim wherever it is declared; the mend was wider than the finding (decimals, options, records and tables of any set of numbers). §9.11 shows it, `no-third.oro` and `third.oro`.
377. **A C function that answers a struct and is declared `pure` is never called** (2026-12-25, §25.5; a wrong answer,
     windows): with `pub fn div(a, b) (Div) pure where b != 0 { host expr call div(a, b) lib "ucrtbase" }`, `d = crt.div(17,
     5)` gives `d.quot` 0 and `d.rem` 0. The LLVM has the cell, `store [8 x i8] zeroinitializer`, and no `call @div`.
     Without `pure` it is 3 and 2. The chapter's `div` and `lldiv` do not say `pure`, though they are. (`repro/finding-377/`.) **Fixed** (2026-12-25, L213): 3 and 2 with `pure`, and §25.5's two declarations say it. The mend also found an ordinary `&r` of a pure call lost.
378. **A format outside `F64` is refused as an unbound name** (2026-12-25, §9.11): `round(float(10, 16, -383, 384), 0.1)`
     and the same at `float(2, 113, -16382, 16383)` are *float is not bound — it is not a parameter, not a definition, and
     not a primitive on this target*, with *round onto : a rounding's set is a grid restricted to an interval* after it; as
     a result's set, *a result list is a tuple type — write (tuple A B …) (spec/data.md §10), got (float 10 16 -383 384)*,
     the core's notation. The decision says each is refused saying so. The chapter says they are refused and quotes
     nothing. (`repro/finding-378/`.) **Fixed** (2026-12-25, L213): each says why no double holds it, and §9.11 quotes both (`no-quad.oro`, `no-decimal.oro`).
379. **A double given for a float is refused by an interval it lies in, and a float's negation is no float** (2026-12-25,
     §9.11): `show(round(F64, 0.1))` at `x ∈ num.F32` is *show's value inside its set: not proven (it is in [0.1, 0.1])*:
     0.1 is between the set's ends, and what is missing is that it has 24 digits. An integer and a literal are refused
     well, *is declared in float(2, 24, -126, 127), and is given an integer literal* (the chapter quotes that one, and a
     literal with a point is called "a float literal" there). And `-x`, x a float or a double, is *0 - x is a number of N
     made from doubles and not rounded*, where the negation of a float is a float, exactly. (`repro/finding-379/`.) **Fixed** (2026-12-25, L213): *a double of any digits, and the set's have fewer: round it onto the set*; a constant is named by its value, *and 0.1 is not in it*; and `-x` is accepted, which `third.oro` uses.
380. **An exported function whose whole answer is `-x` of a double does not compile** (2026-12-25, §9.11): `export fn
     back(x ∈ num.F32) (num.F32) { -x }`, and the same with `F64`, is accepted, and for Go it is written `func
     FloatsBack(v0 float64) /*num?*/ { return (0.0 - v0) }`, which Go refuses, *too many return values*; for windows it is
     refused *back: type num has no LLVM type on target windows*, the compiler's word. The browser's is right. Inside a
     program, called and inlined, it is right on all three, which is how the chapter uses it; `round(num.F32, -x)` is right
     everywhere. (`repro/finding-380/`.) **Fixed** (2026-12-25): the function answers a double, on each target.
381. **A negative given a name is no double to a later rounding** (2026-12-25, §9.11): `y = -x; round(F64, y + 1)`, x a
     double, is refused *round(F64, 0 - x + 1): no declaration of target go realizes it*: the negation is read as the term
     `0 - x`, where the mend of 379 says `-x` is a double, an exact rounding onto `F64`. (`repro/finding-381/`.) **Fixed** (2026-12-25): the negation is a double of its own there too, so the sum is one operation.
382. **The line a refused format names is the next declaration's** (2026-12-25, §9.11): `set Quad = float(2, 113,
     -16382, 16383)` on line 3 is refused at *line 5*, where the next `fn` begins; as a file's last line, at the line after
     the file's end. The chapter quotes the line as printed. (`repro/finding-382/`.) **Fixed** (2026-12-25): it is refused at the format's own line, which the chapter now quotes.
383. **A buffer stored as an entry of a table of tables, and written after, is seen changed through the table: a wrong
     answer** (2026-12-26, §24.7): `var all := array { array { 0 } : _ ∈ 0..1 }; var line := array { 5, 5 }; all[0] :=
     line; line[0] := 7`, and then `all[0][0]` is 7 on Go, windows and in the browser, where the entry is the value
     `line` had when it was stored, 5. The emitted Go is `v5[0] = v15; v15[0] = byte(7)`: one slice under two names.
     The same through a function that stores its parameter, `fn first(line, all inout) { all[0] := line }`. `old =
     draft; draft[2] := 99; old[2]` is refused for exactly this (§24.2, *a buffer's contents are read here as they were
     before a store*), and a store into a table of tables is not asked. With a copy, `all[0] := alloc(array { … })`, it
     is 5 and 7, which is what §24.7's `first.oro` runs. At 325ea254 too. (`repro/finding-383/`.) **Fixed**
     (2026-12-26): refused, *a table was put in another before this store into it, and the other is read after*, which
     §24.2 teaches now (`no-put.oro`).
384. **A table read out of a table of tables and given to a function is refused with the compiler's own words**
     (2026-12-26): `fn head(r ∈ Array(0..255)) (0..255) { … }`, `var all := array { array { 0 } : _ ∈ 0..1 }; all[0]
     := array { 5, 5 }; head(all[0])` is *internal: a claim was asked of nobody, and whether it holds is not known (ADR
     0294): head, line 3: the set of its parameter r ([], its range)*. Named first, `r = all[0]; head(r)`, it is
     refused alike. Out of a table of tables that is no `var`, or with the test written in `main` in place of the
     call, it compiles. At 325ea254 too. (`repro/finding-384/`.) **Fixed** (2026-12-26): both compile and print 5.
385. **A fragment that is refused refuses every program of the folder above it** (2026-12-26, §23.3): with
     `crate2/go.oro` beside it, whose two `use` lines give one alias to two paths, a program of three lines that names
     only `io` is refused *b, written in crate2, is given by two `use`s on its chain …*. The compiler at 325ea254
     refused only a program that used the module. The message names no file and no line. And where the alias is
     never written in the fragment the older message is still the one given, *a target's `provides … twice { … }`
     binds b to go/strings, and the module binds it to go/bytes*, to a program that uses the module and to no other:
     one fault, two messages, two reaches. The chapter keeps its two examples in folders of their own for this.
     (`repro/finding-385/`.) **Fixed** (2026-12-26): only a program that uses the module is told, with its file and the
     module named, and §23.3 quotes that message.
386. **A file and a fragment that both name a module: the file is taken, silently** (2026-12-26, §23.3): `tea.oro`
     beside `tea/go.oro`, which provides `tea.brew`. A program `cup.oro` with `use tea` is told *module tea has no
     member brew*, and so is `tea.oro` itself, which is the commoner way to meet it: a program named after the module
     it was written to try. Chapter 4 says a path names one module, and a file beside a block of its name is refused;
     this pair is not. Met twice writing this round (`later.oro`, `once.oro`). (`repro/finding-386/`.) **Fixed**
     (2026-12-26): refused, *tea is two modules: the file …, and what a target provides of that name in …*.
387. **`round(F64, x + 1)`, x any double, is refused as an overflow** (2026-12-26, §9.11): *its term within ±(2^1024
     - 2^970) is not proven (it is in [-1.7976931348623157e+308, +Inf])*. The largest double plus one is far inside
     the bound, 2^1024 − 2^971 + 1, and rounds to the largest double; the interval's upper end was rounded up to the
     next double, which is +Inf. `x + y` of two doubles may overflow and is rightly refused; a constant smaller than
     half a unit in the last place of the largest double, 2^969, cannot. (`repro/finding-387/`; finding 381's repro
     met it, and `named-bounded.oro` there shows 381 mended.) **Fixed** (2026-12-26): it compiles to `(v0 + 1.0)`.
388. **A false `x' ↦ _` on a buffer the body hands on is refused in the caller's words, with `…` for the name**
     (2026-12-26, §24.7): `export fn wrap(line ∈ Array(0..255) inout) (b ∈ bytes.Buffer) ensure line' ↦ _ {
     held.over(line) }` is refused *wrap, line 5: the buffer `…` is used after it has already been handed on, to
     held.over …*. The buffer is `line`, nothing uses it after, and what is false is the claim: with Go's own
     `bytes.NewBuffer(t)` the message is the claim's, *may keep a part of it*. (`repro/finding-388/`.) **Fixed**
     (2026-12-26): *wrap is lent line, which its caller has again after it, and gives it to held.over, whose
     declaration does not give it back*.
389. **A `main` that answers `()` and ends in a call that answers a number is refused with no line, no sort and the
     wrong name** (2026-12-26, §26.12): `export fn main() () { … io.print_int(sum) }`, as a function's last line or a
     loop's arm, is *oro: main: sum is , but () is required here*: the argument is named for the call, the sort
     between "is" and the comma is missing, and there is no line. Where the argument is an expression the name is
     `` `…` ``. `ignore(io.print_int(sum))` is what it wants. (`repro/finding-389/`.) *Mended 2026-12-26: it is told
     its line and `ignore(…)`. Of the value it says "is a value", where its set, `Int`, was promised.*
390. **A store the rules refuse is accepted where nothing reads the buffer after it** (2026-12-26, §24.6): `k =
     lent.over(line); line[1] := 73; … lent.done(k)`, over `ensure k ↦ b`, is refused when `line` is read after `done`
     (*the table is written before lent.done ends that*) and accepted when it is not, and the Go then has no store at
     all: it was dropped as dead before the rule looked, though the host reads the table, which is what the claim
     says. The run is as if the store were not written, so no answer is wrong; the program is one the rule's own words
     refuse. The same shape under P3, `pages[0] := line; line[0] := 7` with `line` not read after, is accepted too, and
     there the dropped store is right. (`repro/finding-390/`.) *Answered 2026-12-28: right by its
     meaning, and it stays as it is. A store nothing reads is no store of the program's.*
391. **`oro run -orders=N` came to no end, twice in some twenty runs** (2026-12-26, §26.12): `-orders=30` on
     `as-they-come.oro` waited over six minutes, and on `by-due.oro` 170 seconds until stopped, with no child process
     and no processor time; both were the first `-orders` run of a file just written, with another check busy on the
     machine. Asked again, each answered in 1.5 and 12 seconds, and two fresh files did not repeat it. The ten seconds
     a run has did not end it. The book's checker gives the command a minute and asks once more. *Its cause, read on
     2026-12-27 off a dump of the process, which was still waiting eleven hours later: `cmd/oro/orders.go` read
     standard input to its end before the first run, wherever it is no terminal, and a pipe that nobody closes has
     no end. A shell started by a harness gives such a pipe. Mended on the compiler's branch, where input is read
     only as far as a run asks; open here until that is in main.* (`repro/finding-391/`.) *In main since `863cd56b9`
     (2026-12-28).*
392. **A loop that folds with a given monoid's operation does not find that its total stays in the monoid's set**
     (2026-12-27, §19.8): `fn combine(t ∈ Array(Nat), m ∈ Monoid(Nat)) (Nat) { loop i = 0, a = m.unit { … again(i +
     1, m.op(a, t[i])) } }` is refused, *the body does not establish 0 <= result; its result is [-inf, +inf]*,
     though `m.unit ∈ Nat` and `m.op` answers in `Nat` by the record's own set. One call of `m.op` outside a loop
     is known to answer in `Nat`. With `invariant a >= 0` written it is proven, so the invariant is true and was
     not sought. The chapter writes it. (`repro/finding-392/`.) **Fixed** (2026-12-28): what a function
     ensures of its loop's answer is tried as the loop's invariant. Both files of the repro print 14, and the
     chapter's line is gone.
393. **A refusal names a private definition of the declarations, which the program did not write** (2026-12-27,
     §25.9): closing the console's handle, `handleapi.CloseHandle(out)` of `processenv.GetStdHandle(…)`'s answer, is
     rightly refused, as *it is what `windows/processenv`.standard answers, which does not say it gives it*.
     `standard` is the private host call under `GetStdHandle`, and the program's author has never seen the name.
     The chapter says the fact and shows no block. (`repro/finding-393/`.) **Fixed** (2026-12-28): *it is what the
     host's GetStdHandle answers, which does not say it gives it*. The chapter shows the block.
394. **A notation's loop whose guard asks about the program's value is accepted, where the decision and the
     section's draft say it is refused** (2026-12-27, §21.9): ADR 0304 ("one whose guard is a value of the run is
     refused") and the sentence the draft had ("if a guard asked about `s` … it is refused"). Four notations whose
     loop has a guard on what `of` answered, one of them moving `i` by it, compile and give right answers on Go:
     the guard becomes a test in the program, and the text's part is still worked out in each arm. Nothing wrong
     was found in what they print; the sentence is what is wrong, and it is out of the section. Which of the two
     is meant is the compiler's session's to say. (`repro/finding-394/`.) *Answered 2026-12-28: the four programs
     gave their notations literals from `main`, so each guard was known while compiling. With a value of the run
     the loop is refused (`refused-with-a-run-value.oro`, by `oro gen`, which compiles every export; `oro run`
     compiles `main` alone and did not show it). The section says "known while compiling" and shows the refusal.*
395. **`false at:` under a claim that is true, and two accounts of what the line means** (2026-12-29, §18.2; met in
     the library's lessons): two loops add a part of a table each, and their sum is claimed to be the whole, with
     no lemma called. Refused, rightly, *the body does not establish its `ensure`*, then *known: 0 <= k* and
     *false at: k = 0*. The claim holds at `k = 0` and everywhere: one `assert` of the lemma and it is accepted.
     §18.2 teaches that `false at:` is a counterexample to the argument, values the known facts allow, and that
     `run at` says whether the program fails there; by that the refusal is a gap and reads as one. L221 and
     `runfalse-2026-12-29.md` say the values "are of a run and no longer of a model of what the prover knew"; by
     that there is a run in which the claim fails, and there is none. So the line has two makers, and where
     there is no `run at` under it a reader cannot tell which. The chapter keeps its account, which is the one
     true of this refusal. (`repro/finding-395/`: with the library, without it, and accepted.) **Fixed** (2026-12-29, main at
     `3c68627a6`): the line had two makers, and where one leaves a function of the logic free it says so, *false
     at: k = 0, for all that is known of sumto*. Where no such function is in the claim the values make it false
     by themselves.
396. **A `case` over a variant with a tag taken away asks for the tag's arm** (2026-12-29, §19.11): `set Warm =
     Colour ∖ 'blue`, `fn name(c ∈ Warm) (String) { case c { 'red -> "red"; 'green -> "green" } }` is refused,
     *case on Colour is not exhaustive: blue is unmatched*. A call with `'blue` is refused by the set, so the
     arm can never run. The chapter writes `else`. (`repro/finding-396/`.) **Fixed** (2026-12-29, main at `3c68627a6`): that
     the arms cover the value is a claim, proven here by the set. The chapter's `case` has its two arms.
397. **A function by the cases of its set that calls itself at the whole set is refused as a function of the logic**
     (2026-12-29, §21.4, `code/sets/no-whole.oro`): `text(S, x)` inside the arm `A × B` gives *text(Int × String) calls
     itself and is in String: such a function's values are integers or truths, `(Int)` or `(Bool)` … (ADR 0230)*
     (the words since L223). The rule that was broken is
     ADR 0317's item 4, at a part's set and at no other, and the refusal does not say it. The same text comes for a call
     at a named set that is no part. **Fixed** (2026-12-30): *calls itself at the whole of the set it is given, which would
     never end: a definition by the cases of its set calls itself at the sets its arm names, each a part of that one (ADR 0317)*.
398. **A value whose header says `Option(Int)` has its set asked for at the call** (2026-12-29, §21.7): with
     `fn said(h ∈ Option(Int)) (String) { text(h) }`, *text's set S is left out of this call, and nothing given says which
     it is*. `h = half(8); text(h)` the same, `half` answering `(Option(Int))`. A variant of the file's own, `text('circle(4))`,
     is found. The chapter writes `text(Option(Int), …)`.
399. **A `case` on a set the function was not given is refused in the compiler's notation** (2026-12-29, §21.3):
     `fn kind(x ∈ Int) (String) { case Int { 0..255 -> "a byte"; else -> "other" } }` gives *kind: case: a clause pattern is a
     constructor, a constructor and one binding — `(ok v)` — or `else`; got (..' (#pat-lit 0) (#pat-lit 255))*.
400. **A target that glues one with a printer may not name its own** (2026-12-29, chapter 25): `glue c` and `printer
     "../print/seen.oro"`, where `c` names `toc.oro`, is refused, *printer is declared as …seen.oro and as …toc.oro*. Over a
     target with `backend` the printer said wins (ADR 0315 item 6). The chapter's steps glue a target with neither.
401. **The text a printer is handed does not say whether a target's name is a statement or an expression** (2026-12-29,
     §25.9): `host stmt "printf(…)"` and `host expr "dbl(…)"` both come as `(val (%1 …) (call NAME %0))` and `(NAME
     "spelling")`. The chapter's printer writes a statement where nothing reads the value, which is a guess.
402. **`%0` marks an operand's place in a spelling, and a host's own text may hold the same** (2026-12-29, §25.9): C's
     `printf("%05d", ${n})` comes to the printer as `"printf(\"%05d\", %0)"`, and nothing tells the first `%0` from the second.
403. **A printer that is no function is refused at a line of a file the reader has not seen** (2026-12-29, §25.11): *the
     printer of target "loud", …\loud.oro: main, line 19: argument 1 of printed, at its pure arrow f, runs an effect*. Line 19
     is of the wrapper the compiler makes. A printer that defines a name of the language's (`round`) was refused with that
     wrapper's path, `…\Temp\oro-print-2347054060\printed.oro`.
404. **A call that answers `()` is a `val` with its operand's range** (2026-12-29, §25.9): `(val (%1 (int 42 42)) (call
     io.print-int %0))`, of `pub fn print_int(n ∈ Int) ()`. And the name is `io.print-int` where the target's file says
     `print_int`.
405. **A counter-example writes a table of texts as numbers** (2026-12-30, met writing §14.6): with `names ∈
     Array(String)` and `order ∈ Array(Int)`, the refusal of `names[last(Int, order)]` says *false at: names = array { 2,
     2, 2 }, order = array { -73786971176764398075, 8 }, p = 8*. The 2s stand for texts. (`repro/finding-405/`.) **Fixed** (2026-12-30): *len(names) = 3*.
406. **A call given an entry outside its set is reported by a later line** (2026-12-30, §14.6): `place = last(0..len(names)
     - 1, array { 2, 0, 3 })` followed by `names[place]` is refused at the indexing, *array { "Ada", "Grace", "Edsger" }[3] is
     an indexing, and its index is outside it*, two lines below the call that broke its `where`. Without the indexing
     the refusal is the call's, in the set's words. Both are right; the first in the program's order would teach more.
     (`repro/finding-406/`.)
407. **The grid of a table of numbers is written `10⁻2ℤ`, and its refusal has no line** (2026-12-30, §14.6,
     `code/tables/no-grids.oro`): *oro: first: a table of numbers is declared on the grid 10⁻2ℤ, and what is stored in it
     is on 10⁻3ℤ: round it there (ADR 0318)*. The minus is raised and the 2 is not; and nothing says which line stores. **Fixed** (2026-12-30): *first, line 3: … on the grid 10⁻²ℤ*.
408. **An entry is counted from 1 in one refusal and from 0 in another** (2026-12-30, §14.6): *last(0..2)'s parameter t
     is in Array(0..2), and is given a value outside it: entry 3 is 3* names `t[2]` as entry 3, where *first's parameter
     `t[1]` is declared in D(2, 0..1000), and 3.995 is not in it* names the same kind of place as the program would. **Fixed** (2026-12-30): *the entry at index 2 is 3*, in
     every refusal that names one.
409. **A set of values that does not hold is refused in a word the program did not write, with no line and an older
     decision's number** (2026-12-30, met writing §20.2, `code/induction/no-set.oro`): *oro: passes says of each of its
     values, result, that result <= n, which does not follow from its equation, those of smaller arguments lying in it
     (ADR 0230)*. The header says `(0..n)` and never `result`; the definition's line is not given; and the set of a
     function's values is ADR 0320's. **Fixed** (2026-12-30):
     *passes, line 2: its header says of each of its values, result, that result <= n, …* and ADR 0320.
410. **A note that every operation is bounded is printed before the refusal** (2026-12-30, the same program, `oro gen`):
     *note: rate: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating* and then the refusal of 409.
     Nothing is written and the exit status is 1, so only the reader is told two things. `oro check` prints the refusal alone. **Fixed** (2026-12-30): the
     count is said of a program that is accepted.
411. **A fold of texts is refused again** (2026-12-30, met running the library's lessons on `b96792ebd`;
     `repro/finding-411/`): `fold.over(t, fold.of(algebra.monoid("", fn(a, b) { a ++ b })))` printed `abcdef` at
     `c96e60bff`, and is now *main, line 50 of module next/fold: `a loop's invariant`'s condition is not decided:
     `next/algebra`.folded(String) calls itself and is in String: such a function's values are integers or truths …*.
     The fold's own claim speaks of `folded` at the set it is given, which has no meaning at texts. **Fixed** (2026-12-30):
     a function of the logic may be in the texts, so the fold says of texts what it says of numbers.
412. **A theorem's set left out is `Int`, where the table given is of `0..99`** (2026-12-30, the same run;
     `repro/finding-412/`): with `t ∈ Array(0..99)`, `assert algebra.split(t, k, len(t) - k, algebra.greatest(0))` is
     refused as *`next/algebra`.split(Int)'s `where` is false at a call*, and with `0..99` written first it is accepted.
     The refusal does say `split(Int)`; it does not say that writing the set is the way out. **Fixed** (2026-12-30): it says that
     a call that leaves its set out is at the whole sort, and that a smaller set may be written first.
413. **A `case` on a text that names every constructor of a set is told its `else` is dead** (2026-12-30, met writing
     §21.9's `named`; `repro/finding-413/`): with `set Move = 'north ∪ 'south` and `w ∈ String`, `case w { 'north -> true;
     'south -> false; else -> false }` is refused as *oro: …/e.oro: named: case on Move: every variant is matched, so `else`
     is dead code — remove it*, with the file's path and no line. `w` is a text, so no arm matches it and the `else` is
     the one arm that could run. With the `else` taken out, as advised, or with a third constructor in `Move`, the
     refusal that is meant comes: *a `case` reads a variant's tag and its payload, and w is a text, which is no variant …*.
414. **A refusal under `-checked` is printed twice** (2026-12-30, met writing §20.3's draft, `code/induction/no-half.oro`):
     `oro gen -checked` prints *total, line 7: the body does not establish its `ensure`, r == sum(t, len(t)), and -checked
     cannot run it: it speaks of sum, a function of the logic* and then the same refusal without its second half. A
     draft that is refused does the same, with *and a draft cannot run it* (`repro/finding-416/skip-export.oro`). **Fixed** (2026-12-31): once, with why.
415. **What a draft does not check is named without its function or its line** (2026-12-30, the same program, `-draft`):
     *note:   not checked: the body does not establish its `ensure`, r == sum(t, len(t)): it speaks of sum, a function
     of the logic*. The strict refusal of the same claim begins *total, line 7*. In a program with twenty definitions the
     list is what one works from. **Fixed** (2026-12-31): *not checked: total, line 7: the body …*.
416. **A draft that is refused does not say that its claim was seen to be false** (2026-12-30, `code/induction/
     no-half-skip.oro`; `repro/finding-416/`): the loop that starts at 1 is refused as a draft in the strict refusal's
     words, with no values. Exported and without `main`, it is refused as *and a draft cannot run it: it speaks of sum,
     a function of the logic*, which is the reason that makes the right loop's claim "not checked" and lets it build,
     and then *false at: len(t) = 0, for all that is known of sum and what the loop gives*, where at an empty table the
     claim holds, 0 == sum(t, 0). Nothing tells the reader why one draft is built and the other not.
     **In part** (2026-12-31): the exported one is built, its claim named as any other's is. That a claim was seen to be false is still not said.
417. **A claim that follows only from one not checked is not named** (2026-12-30, `repro/finding-417/`): with `total`'s
     `ensure r == sum(t, len(t))` not checked, `export fn twice(t …) (r ∈ Int) ensure r == 2 * sum(t, len(t)) { 2 *
     total(t) }` builds as a draft that says *0 claim(s) are run where they stand, 1 are not checked* and names
     `total`'s alone. `twice`'s claim is neither proven, run nor named: either the claim not checked is taken as
     known there, against "known nowhere", or the list is one short. With `+ 1` in `twice`'s claim it is refused, and
     `total`'s is then printed as a second refusal, *false at: len(t) = 0, …*, though it holds there. An index that
     leans on the same claim, `u[total(t)]`, is tested when the program runs, as the rule says.
     **Fixed** (2026-12-31): it was taken as known in `twice`'s own proof. Both are named.
418. **A table of `0.0` by a rule, given to C to fill, is refused in the compiler's words** (2026-12-31, writing §27.5's
     table of floats; `repro/findings-418-421/zeros.oro`): `var m := array { 0.0 : _ ∈ 0..5 }` then `d2d.rotation(90, …,
     m)`, m `Array(llvm.float) inout`, is refused *main, line 15: the claim ∈ buffer(F64): a value is
     Array(llvm.float), but Array(F64) is required here*. With `0`, `0.5` or `1.0` in the same rule, or six `0.0`
     written out, it builds and runs. The chapter writes `0`. **Fixed** (2026-12-31): a table's making is no claim of the program's.
419. **Reading as a number a table that C filled is refused twice, the second time by the verifier** (2026-12-31,
     `repro/findings-418-421/no-read.oro`): `double.decimal(m[1])` after the call is refused *main, line 9:
     double.decimal's x: d2d.rotation(angle, `…`, `…`)[1] is llvm.float, but F64 is required here*, which names the
     call where the program wrote `m`, and then *main: IR_P does not verify: main: W5: %10 is llvm.float and flows
     into llvm.f-bits's argument 1, which is f64*. The chapter says it is refused and shows no message.
     **Fixed** (2026-12-31): once, of `m[1]`, with `num.of_double` and `num.numbers` named.
420. **A tenth in a table given where C wants floats is refused with no line, and its advice is refused in turn**
     (2026-12-31, `no-tenth.oro`, `no-tenth2.oro`): `d2d.invertible(array { 0.1, 0, 0, 1, 0, 0 })` says *main: 0.1 is
     not a double, and a numeral is exact (ADR 0086): no representation holds it at a double; round it, round(F64,
     0.1)*. `round(F64, 0.1)` there is refused by ADR 0291's long sentence on one table held in one way, which names
     `float(2, 24, -126, 127)`. `round(num.F32, 0.1)` is what builds. At one float, `crt.sqrtf(0.1)`, the refusal
     names the parameter and its set (§27.5). **Fixed** (2026-12-31): it has its line, and names `round(num.F32, 0.1)` too.
421. **A buffer of whole numbers given where C wants floats is refused without saying what to write** (2026-12-31,
     `code/c/no-whole.oro`): *in argument 1 of d2d.invertible: m is Array(Int), but Array(llvm.float) is required
     here*. The same six numbers written as a table are taken, and nothing in the message says that the difference is
     a table made already, or that `array { round(num.F32, m[i]) : i ∈ … }` is the other table. **Fixed** (2026-12-31): it says so, and shows that table.
422. **The refusal of two modules under one path says "path" in two senses where the library's module is `path`**
     (2026-12-31, met writing §4.5; a `text.oro` beside a program that says `use text` and `use path`): *text is two
     modules here: text.oro, which the program uses, and lib/text.oro, which the library's path uses. A path names one
     module (ADR 0166): give the first another name*. "One path is one module", as `spec/modules.md` §3.2 has it, or
     "a module's path", would not be read as the module. A wording only; the chapter's example is `chars` and `format`. *Mended
     2026-12-31: "which the library's module path uses. One path is one module"*.
423. **The refusal of a rounding's braces that jump where a value is awaited names the line after them** (2027-01-01,
     `code/loop/no-round-waits.oro.txt`, §13.5): *line 5: round(S) { … } is a value, so its body does not jump: write
     the `again` outside it*, where `1 + round(F64) { again(…) }` stands on line 4 and line 5 is the loop's closing
     brace. The same in a second trial, written on line 7 and said of line 8. The sentence itself is right. **Fixed** (2027-01-01): it
     names the line of the braces.
424. **A loop's end is asked without what the compiler itself knows of the loop's number** (2027-01-01, `code/loop/odd-part.oro`,
     §13.8 and §19.3): `loop x = n { x % 2 == 0 -> again(x / 2); else -> x }` with `n ∈ 1..10^9` is counted *0 of 1*.
     `assert 1 <= x` before the `again` is proven at once and makes it *1 of 1*, and so does `assert x / 2 < x`: the
     fact was there and the question did not have it. ADR 0329's item 3 says no invariant is searched for the question;
     this one needs no search, since the function's result `(1..10^9)` is accepted by the same fact. The chapters teach the `assert`.
425. **A named function's parameter may be a literal, and then it is a parameter that nothing names** (2027-01-01, found
     writing `functions.md`): `fn bad(1) { 1 * 10 }` is accepted, and `bad(5)` answers 10; with `fn bad(1, x) { x + 1 }`,
     `bad(5, 7)` answers 8. The λ `fn(1) { … }` is refused by the reader (*"1" in a λ's parameters, which are names*).
     Someone who comes from Erlang or Haskell and writes `fn fact(0) { 1 }` as the first of two cases gets a function
     that answers 1 for every number, and only the second case says *fact is defined twice*. The chapter does not show it.
     **Mended** 2027-01-02 (L237, main `28e60d277`): a literal as a definition's parameter is refused, *"1" in a
     definition's parameters, which are names*, and so for a loop's variable, a `var`, a table's index and a quantifier's
     variable. `functions.md`'s "Parameters" shows the refusal (`code/functions/no-literal.oro.txt`).
426. **A printer's byte that is no byte is refused twice, the second time from inside the compiler** (2027-01-02,
     `printer.md`): `result.'ok(array { 0x4F, 300, 0x0A })` under `result.Result(Array(0..999), String)` is refused
     *printed, line 10: what `'ok` carries in printed's parameter `f(…)` is in Array(0..255), and is given a value outside
     it: the entry at index 1 is 300*, which is right though `printed` and line 10 are no part of the printer's file, and
     then *main, line 52 of module os: `os/host`.WriteFile's parameter data is in Array(0..255) …*, the same said of the
     compiler's own writing of the file. And the header `Array(0..999)` is accepted where every element is a byte. The
     chapter says in a sentence that 300 is refused and quotes nothing.

A chapter is also allowed to teach something that is not about this language. Chapter 3's last
section is Church encodings, because the compiler's own vector type turns out to be one; chapter
4's is ML functors, because it turns out we already have them and did not notice; chapter 5's is
Boole's algebra and partial evaluation; chapter 6's is referential transparency, thunks, and
substructural logic, because the effect rule derived from three concrete hazards turns out to be
Lambek's ordered fragment, named in 1958; chapter 8's is positional notation, the adder's identity
and Gauss's congruences, because "the machine may wrap early" is the statement that a remainder
is a ring homomorphism; chapter 9's is which fractions terminate in a base, fixed point against
floating point, the bias of rounding a half upward, and what IEEE 754's arithmetic is once it is
written out: a rounding after every operation; chapter 10's is ASCII's layout, Unicode's scalar
values and the surrogates' hole, UTF-8 and UTF-16, the free monoid, and a homomorphism as the
shape of a property that is proven piece by piece (`nulfree`, beside chapter 8's remainder);
chapter 11's is state machines, Hoare's null, case-of-case as one law shared with a tuple's
pattern, and counting values, which is why the two are called products and sums; chapter 13's is
Euclid's algorithm with his termination proof, Steele's tail call, a measure as the one argument
that a loop ends, the halting problem as the reason termination is counted and not required, and
Collatz as the loop nobody can prove; chapter 14's is zero-based and half-open ranges, Heartbleed
as an unchecked index, fusion as β on a table given by a rule, binary search with its invariant,
and positions in place of pointers (struct of arrays, a list by `next`, a grid by `r·w + c`);
chapter 15's is `=` against `:=`, static single assignment, aliasing as the bug the one-name rule
removes, gather against scatter, insertion sort, and Eratosthenes' sieve; chapter 16's is the
three older answers to failure (a sentinel, a flag, an exception) and Ariane 501, the exception
monad said as "the first stop wins", relevance as chapter 6's no-dropping rule on a value, and
Erlang's let-it-crash as the case for `expect`; chapter 17's is testing, typing and proving as
three kinds of knowledge, Fourier–Motzkin elimination by adding inequalities, invariants, and
sound against complete with Presburger, Matiyasevich and Rice as the reason for the wall;
chapter 20's is Maurolico's odd numbers and Pólya's horses, binary powering, stability as the reason a card sorter works, and
Eratosthenes proven; chapter 18's is the foreign function interface, the trusted base (with TypeScript's declaration
files as the same idea), and one virtual machine against being native to each host.

Chapter 6 also uses [targets/tutorial-sloppy.oro](../../targets/tutorial-sloppy.oro) —
`targets/tutorial.oro` with the word `pure` deleted from one primitive — so the cost of a
forgotten purity marker can be shown rather than asserted.
