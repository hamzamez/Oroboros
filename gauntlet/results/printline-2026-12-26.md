# A line said answers nothing: `io.print_line` is `()`

2026-12-26, branch `print-line`, from `b3d857b0b`. Decided by hamza ([ADR 0297](../../docs/decisions/0297-the-librarys-design.md), the audit's row 18).

## 1. What it is

`io.print_line : String → 1`. It is done for its effect, and 1 = {()} is the set of what has nothing to say. It answered its text, a convention of the first host statements ("their value is their first argument"), and two things followed:

- an arm that says a line did not stand beside one that says nothing, String and () being two sorts, so programs wrote `ignore(io.print_line(e))`;
- a `main` whose last word was a line answered that line, and its text was held to the end for nobody.

`ignore(io.print_line(e))` is `io.print_line(e)` everywhere now. `ignore(())` is still accepted, so a program that kept its `ignore` compiles to the same.

## 2. How it was done

`rewrite.py` (kept outside the tree, `oroboros-tmp/w/print-line/`) took 359 places in 144 files: the J of `.oro` files, of fenced blocks and inline code in Markdown, and of string literals in Go tests, neighbours joined by `+` read as one text. Parentheses are matched outside strings and comments. Run again it changes nothing. What it cannot match it names.

**By hand**, where the answer was used:

| where | what |
|---|---|
| `lib/io/{go,js,java,windows}.oro` | the four definitions |
| `examples/access/who.oro` | `show` answered String by its last line: it answers `()`, and its two calls lose their `ignore` |
| `examples/io/freq.oro`, `examples/io/jsonfmt.oro`, `examples/tally/tally.oro`, `cmd/build/files_test.go`, `cmd/build/keep_test.go` | an arm says `io.print(e)`, a String, beside one that says a line, `()`: `ignore(io.print(e))` |
| `cmd/build/containers_test.go` | a program made by an expression inside a string, which the script does not read |

No test about `ignore`, relevance or a discarded value lost it: `chapters56_test.go`'s `ignore(io.print_line)` discards the function and stays, `sumatoms_test.go`'s `say` gives its String by itself.

## 3. What a program sees

`s = io.print_line("x"); s ++ "y"` is refused on every target: *main, line 2: in argument 1 of `++`: () is a tuple, but String is required here*. A definition whose header says String and whose last word is a line: *say's header says it answers String, and its body answers nothing, ()*. `TestALineSaidAnswersNothing` asks the first, that two lines print on the four targets, that a line stands in an arm beside `()`, and that the same program with `io.print`, which answers its text, builds: the refusal is of the answer.

## 4. The emitted text

Each program that names `io.print_line`, 163 of the book and 71 of `examples/`, `gauntlet/` and `experiments/`, compiled by one compiler on the tree before and after, and compared:

| target | the same, byte for byte | changed | refused before and after, in the same words |
|---|---|---|---|
| go | 99 | 101 | 34 |
| browser | 71 | 83 | 80 |
| windows | 92 | 90 | 52 |
| java (the 71 alone) | 38 | 13 | 20 |

What is refused is a program of another host, or one meant to be. No program that compiled is refused now.

The differences, the lines of each text compared with the variables' numbers taken out, are these:

- **an entry point whose last word is a line answers nothing**: `func Main() string` is `func Main()`, `return "x"` is `return`, on windows `define void`;
- **a text named only to be said and answered is written where it is said**: `v := e; fmt.Println(v); return v` is `fmt.Println(e); return`;
- **the arms of such a `main` are an `if` and its `else`**, where each arm returned its text (`freq`, `jsonfmt`, `wc`);
- **on windows a text made for the last line is given back once it is written**, where it was `main`'s answer and lived to the end: `write` is given the storage and frees it. A program that printed other texts had `write` twice, one that frees and one that does not, and has it once now, about 50 lines of LLVM fewer (13 programs); two that freed no text before (`popcount`, `fact-run`) have the function that does it, 300 lines more.

A program that wrote `ignore(…)` as the last word is byte-identical.

## 5. The book

Eleven chapters and 27 programs changed; every chapter was run with `check.go` and holds. For the book's own session, what is more than a lost `ignore`:

- **4 §4.10** and **23 §23.1, §23.4**: the quoted definitions, and the sentence "call `fmt.Println`, and be the string", which is "and answer nothing, `()`".
- **6 §6.1**: "This call has a value too (it is the string it was given, §6.12)" is "(it is `()`, the value that says nothing, §5.9)". **6 §6.12**: "the value of a print is what it printed" is said of `io.print_int`, with one sentence that `io.print_line` answers `()`.
- **1 §1.6** (`rot13`'s Go) and **27** (the ledger's first lines of Go): the emitted text.
- No chapter explained `ignore` by a line said. **23's `walk.oro`** still has `{ ignore(e); io.print_line("no directory"); () }`, whose `; ()` says nothing now.

`docs/spec/target-system.md` §8.1 quotes the new definition. Research notes and ADRs are left as they were written.

## 6. Found

- **`io.print` and `io.print_int` answer their argument for the same reason**, so that a statement of a host had a value, and `print` pays for it now: the five arms above. `ignore(io.print_int(n))` stands 30 times in `lib/`, `examples/` and the book. `print_int`'s answer is taught (6 §6.12) and used (`second(announce(1), announce(2))`); nothing found uses `print`'s. Left as they are: hamza's.
- **A fault with no witness, before this step**: `TestTheRealizationsByTheEvaluator` fails with `PlantParamSetsUnassumed` on, *limbs nil; want the copy's size … unbounded*, on `b3d857b0b` as here. The program is right and is accepted; another rule bounds the copy now, and the fault needs another program or another fault beside it.

- **A test that fails before this step**: `TestAPlainValueStandsForSomeOfIt`, *both, line 10: both's `g(1)`: an integer literal is Int, but Option(0..9) is required here*, on go, the browser and windows; the compiler of `b3d857b0b` refuses the same program on its own tree. The program writes `g(4)`; the 1 is the compiler's, an argument it tries a function parameter at. Its cause is not looked for.
- **A test whose judge was laxer than the library**: `TestADateIsReadAsGoReadsIt` draws its dates from its own text, so the new text drew new ones, and Go's `time.Parse` reads `6068-09-28  3:05:24`, an hour of one digit after two spaces, which `calendar.read` refuses as it says. The test asks now that Go write the same text back.

## Paid and bought

| | |
|---|---|
| compiler, language | nothing |
| library | 10 lines for 19 |
| programs, tests, book | 359 `ignore(…)` fewer, five `ignore(io.print(…))` more; one new test |
| emitted text | §4 |
| storage | on windows a last line's text is released; not measured |
| refusals | a program that used the text a line answered is refused, and says why; one in this tree, `who.oro` |
| proofs, compile time, run time | no rule changed; not measured |
| owed | the emission baseline and `book-outcomes.txt`, by the `-accept` of the merge |

## Run

Two processes at the most, on a machine others used: no time is given.

- Every chapter of the book by `check.go` (28 and the introduction; 1 and 27 again after their mending).
- `cmd/build`: 141 of the 190 tests whose program says a line, at least one of each file changed, every random search whose text changed, and 18 of the 20 that read a changed program (`TestCompilesBesideEachOther` and `TestTheCompilesRaced` not). `cmd/gen`, `cmd/oro`, `eval`, `ir`, `emit`, `core`: every one whose program says a line, and those that read a changed program. All pass but the two of §6 that fail without this step.
- `ir`'s changed claims, `emit`'s walk of the library, `cmd/check`'s endings, directives and faults.

Not run: `cmd/check`, and the other 49 tests of `cmd/build` whose program says a line.
