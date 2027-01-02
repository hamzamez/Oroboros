# classfile: class files, from a printer written in the language

2027-01-01. [ADR 0330](../../docs/decisions/0330-android-gets-class-files-from-a-printer-in-the-language.md) items 2, 3, 4 and 6: the prototype that may stop it.

**The answer is yes, on a desk machine.** Every program of the gauntlet that the Java version has is a class file made by a program in the language. `java` runs it and answers what the Java version answers, `javap` reads it and `d8` takes it.
**ART has not run one**: the emulator takes 2,560 MB whatever it is asked for, and it was stopped at the 3 GB this work is allowed. ADR 0330 makes that the last condition, so it is still open.

## What was built

- **A printer may answer bytes**: `pub fn print(ir ∈ String) (result.Result(Array(0..255), String))`, beside the text it could answer. Only `cmd/build/printer.go` was changed (+12 −5). `TestAPrinterAnswersBytes` asks it.
- **`gauntlet/android/`, a target of its own**: `android/android.oro` the declarations, `toclass.oro` the printer, and six modules beside it, each a function of the ones before: `words`, `types`, `scan`, `lower`, `expand`, `code`.
- **A host call is what the class file says**, in the order the stack takes it: `host expr "invokevirtual java/lang/String.split (Ljava/lang/String;)[Ljava/lang/String; ${a} ${b}"`. A call of several instructions has ` / ` between them. Nothing in the compiler was changed for it.
- **The judge**, `bash gauntlet/android/judge/judge.sh OUT`: one harness class over the class of each version, `d8`, and `depth.py`, which finds the deepest stack of each method again from what `javap` prints.

## The algebra

A program in the last text is a function of values that are set once, so a value is a local and another name of it is the same local. A loop is a label and a `goto`.

- **Going round again sets all the parameters at once.** All are put on the stack, and then stored in reverse. No order has to be found and no spare local is needed.
- **The stack's height is a homomorphism** of the instructions' word into ℤ. `max_stack` is the greatest height of a beginning of the word, and the walk that writes the bytes finds it. Every label has an empty stack, which is asked at each.
- **Arithmetic that is used once, in the loop it is made in, is worked out where it is used.** What it reads cannot have changed. A comparison that one choice asks is that choice's jump, and `a && b` is no value: its ends jump where the choice would go.
- **The pool** is an interning map: an entry is known by a text, is numbered at its first use, and a `long` or a `double` takes two numbers.

### What of the Java printer is not wanted here

- A truth held in a `boolean` so that the next line can ask it: 53 in the JSON tree, none here.
- The order of a loop's moves, and the local that breaks a cycle of them.
- `yieldTo`, a place for what a statement answers where Java wants an expression; and the zero that Java wants in it first.
- Casts as text, `new T[(int) n]`, fresh names, imports, and the words Java keeps for itself.
- What was not met, so nothing is claimed of it: functions given to the host, and the records Java makes for several answers.

## What runs

Each against the Java version through `javac`, the same harness class, the same inputs, every line of output compared. JDK 17.

| program | answers alike | class, bytes | javac's | deepest stack, here / javac's | instructions |
|---|---|---|---|---|---|
| a constant | 1 | 116 | 256 | 2 / 2 | 3 / 2 |
| dot | 5,000 | 151 | 403 | 6 / 4 | 27 / 43 |
| centroid | 5,000 | 171 | 474 | 6 / 4 | 33 / 55 |
| search | 5,000 | 155 | 422 | 4 / 4 | 23 / 44 |
| smooth-java, three functions | 12,000 | 405 | 1,065 | 7 / 4 | 119 / 198 |
| generic-java, `-checked` | 8,000 | 724 | 1,716 | 4 / 4 | 66 / 79 |
| wordcount-java, `-checked` | 8,000 | 765 | 1,911 | 4 / 4 | 82 / 99 |
| report-java | 4 | 378 | 697 | 6 / 4 | 52 / 74 |
| json/tokenize | 40,012 | 1,013 | 3,370 | 6 / 3 | 419 / 762 |
| json/tree | 40,012 | 1,762 | 5,576 | 6 / 4 | 856 / 1,314 |
| forms | 22,539 | 6,684 | 21,594 | | |
| stops, `-checked` | 40,010 | 640 | 975 | | |

- The whole table was made by `judge.sh`, through `oro gen -target=android`.
- The JSON programs were given 40,000 random documents, half of them broken. `javac`'s files carry line numbers and stack maps, and these do not, so the sizes are not one measure.
- `forms.oro` is what the gauntlet leaves untouched: tables of every width, constants of every size, parameters that turn, truths put together, texts with a nul and with a character past U+FFFF, and a method of 300 locals. `stops.oro` is what ends a program: 5,130 of its answers are `long overflow`, the same ones as Java's.
- **The depth is exact**: `depth.py` finds the same number for all 36 methods, and for the 42 of `javac`'s it can read, which is why it is trusted.
- Refused by name, and seen: a method past 65,535 bytes (`big-big is 95876 bytes of instructions, and a method has 65,535 at most`), a function of two answers, a map.

### The planted faults

| fault | `java` | `depth.py` | `d8` |
|---|---|---|---|
| a stack one too low | all 6 refused | every method | **took all 6** |
| a jump one byte short | all 6 refused | all 6 | **took dot and search**, refused 4 |
| a loop's moves one after another | **forms alone**, 4,602 wrong answers | none | none |

Six programs were asked: dot, search, smooth-java, the two of JSON and forms. **The gauntlet does not see the moves**: its loops never read a parameter that the same turn has set already. That is why `forms.oro` has Fibonacci's pair, three parameters that turn, and Euclid's.

**`d8` is no judge of a class file.** It takes one whose stack is too low, and one whose jumps land in the middle of an instruction. `java` has to run it.

## What failed first

- **A cell lent to helpers.** The first printer kept its pool, its bytes and its stack in one record, lent to `emit`, `utf8`, `push`. A definition that is lent a cell is written out at each call, so 12 calls were 5,393 statements of the compiler's and the compile 15 to 50 s, before there was a printer. It was thrown away, and written as functions from tables to tables.
- **An answer given to another choice.** `forms.counted`: an `if` with two answers, one of them a comparison. The comparison was taken to be a jump, and nobody made it. `java`'s verifier saw it, and `d8` fell over with a `NullPointerException`. No program of the gauntlet has the form.
- **The harness threw in both versions**, and "alike" was printed for 70 answers. The judge now asks that the harness ended well.
- `println`'s one-type-each: a class file names one method, where Java's compiler chooses among ten. A `?` in the declaration is the type of what is given.

## What the language made hard

1. **A cell lent is not compiled once.** `fn put(s ∈ State inout, x ∈ Int) () { s.at := s.at + x }` is written out at each call. A printer is a fold that carries a state, and the state cannot be handed to a definition without paying for it at each call. This one thing decided the shape of the whole printer.
2. **A table written and answered is copied or opened.** A definition that answers `record { n : n, bytes : b }` of tables it wrote is compiled once only if each is `alloc(b)`.
3. **The bounds are written at every loop.** The loop of `code.all` has an invariant of 20 parts, nearly all `0 <= x && x <= room`. Without an upper one a counter becomes an integer of any size, and nothing says so but the time.
4. **A refused claim on a record does not say which field.** "the body does not establish that its result is in record {…}" of a record of ten tables. It was found by taking fields away.
5. **A position in a table is no set.** Every `t[k]` whose k came out of another table is asked through `at`, which stops the program: an offset is known to be one only where it was made. The set "a place in this table" has to outlive the function that made the table.
6. **The compile of the printer is long**: 4½ to 5¾ minutes with the machine shared, and once it was not done in 10. It is kept after the first time. 1,570 lines are 12,000 statements of the compiler's, 98 bodies of them compiled once.

Small ones: a line may not begin with `&&`; `301 -> f := x` wants braces; a function inside another cannot write a table it is given as a parameter; `round` and `keys` are no names for a binder.

## Found in the compiler

- **A false refusal**: a module's function named `int` breaks that module's sets where another uses them. `pub set B = 0..255; pub fn int(x ∈ B) (B) { x }`, and then `fn f(x ∈ m2.B) (m2.B) { x }` is "a result list is a tuple type … got (m2.int 0 255)".
- **Go that does not compile, from a program taken.** In `code.all`, put `if f < m { if depth > most[f] { most[f] := depth mod 65536 } else { () } } else { () }` where `high` is set, and take `most[f] := high` out. The program is accepted, and `go build` of what is written says `undefined: big`: the table is of `*big.Int`, and what is stored in it an `int`. It gives no wrong answer. Two small programs of the same form did not show it, so its cause is not known.
- **A refusal speaks of C** to a target that has none: a parameter `0..2^70` on `android` "lies in no integer type of C".
- **No wrong answer of the compiler was met.**

**What the last text does not say**, and a printer has to know: what the class is to be called (it is `Main` here); how a set that the target names itself is spelled, `double-array` and `map-string-long` (they are in `types.oro`, a second copy of the declarations); and whether a call may be left out where its answer is not read.

## Time

First looks, on a machine that others used.

- **A print**, the whole process: dot 14 ms, the tokenizer 39, the tree 56, forms 119. `javac` is 0.7 s and 0.85 s for dot and the tree.
- **The programs**, processor time of the harness's thread, least of six batches, in turn with the Java version, three times each:

| program | here against `javac`, the least of each | | program | |
|---|---|---|---|---|
| dot | 1.04 | | generic's sum | 0.97 |
| centroid | 0.90 | | wordcount | 0.92 |
| search | 0.98 | | **wordcount by `merge`** | **1.27 by the middle of three, 1.66 by the least** |
| smooth, a table's rule | 1.03 | | json/tokenize | 1.06 |
| smooth, a loop | 1.04 | | json/tree | 0.97 |
| smooth, into a given table | 1.03 | | | |

So no difference past the noise but one. Its likely cause, not profiled: Java's `merge` looks a word up once, and the `get` and `put` here look it up twice. To write it as Java does waits for a second class, or `invokedynamic`, which `d8` has to take apart.

## Paid and bought

| | |
|---|---|
| bought | Android's code with no `javac` and no Java, from outside the compiler; a printer of bytes; the calls with no template; classes of a third to a half of the size |
| printer | 1,570 lines in seven files, 1,342 of them code; `ir/java` is 2,206, 1,818 of them code, and it uses `ir/plan`'s 2,147. It writes more of the language than this does |
| compiler | +12 −5, one file |
| language | nothing |
| compile time | none of a program on the other targets; the printer's own, once: 4½ to 5¾ minutes, the machine shared |
| run time | the table above; ART's owed |
| proofs | the printer's: 1,070 of 1,070 integer operations bounded, 114 of 116 loops proven to end |
| emitted text | none changed, no target of the compiler's being touched |
| refusals changed | one: a printer's answer that is neither a text nor bytes is refused at its arrow |
| rules made less general | none |

## Not built

- **ART**: nothing was run on it. The harness classes of `gauntlet/android/judge/` were made into DEX with both versions and wait for a machine that gives the emulator 4 GB; `Time.java` wants `System.nanoTime` there.
- Maps of the language, integers past 64 bits, functions of several answers, functions given to the host, arithmetic past an `int` that wraps, tables of tables written out, `++` and the rest of the texts, line numbers.
- **A table written out is made each time it is asked for.** Java's version has a `static final`. It wants a field and a class's beginning.
- A value whose set is one number is worked out and not written as the number, where Java's text lets `javac` do it: `treeRun` is 60 instructions against 34.
- Java's `merge(k, 1L, Long::sum)` is a `get` and a `put`, one class having no second one.
- A test of this target in the check. It would compile the printer, which is minutes.
