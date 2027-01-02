# 63. Notations

This chapter is about *text* written in another language, inside your own program.

Every program has some. A file's path follows the rules of an operating system. A date follows
the rules of a calendar. A pattern to search for, a query to a database, a grammar, a picture
drawn with dots: each is a small language of its own, and in nearly every programming language
it travels as a string. The compiler sees quotes and stops reading. Whether the text inside
makes sense is found out when the program runs, by whoever is running it.

So the question of this chapter is: **can a text in another notation be read while compiling, so
that what is wrong in it is a refusal, and what is right in it costs nothing at run time?**

The answer is two sentences.

> **A notation is a name followed by a block of text**: `numerals.roman { MCMXCIV }`. The name is a
> function's that a module declares, and the block is its last argument, exactly as written.
>
> **It is computed while compiling.** What the program holds is the answer: a number, a table,
> a grammar. A text the notation cannot read is refused, at its line and column.

Along the way: why `"C:\new\table.txt"` is not a path, a picture drawn in dots that becomes eight
bytes, JSON's whole grammar in nine lines, and a boy whose name deleted a school's records.

The examples are in [code/notation/](code/notation/). `go run docs/book/check.go
docs/book/notations.md` re-runs every block.


## 63.1 A path that is not a path

A program wants to print the name of a file on Windows:

<!-- file docs/book/code/notation/path.oro -->
```oro
use io

export fn main() {
    io.print_line("C:\new\table.txt")
}
```

<!-- run go docs/book/code/notation/path.oro -->
```
C:
ew	able.txt
```

[Chapter 8](text.md) said that inside quotes a backslash starts an *escape*: `\n` is the end of a line and
`\t` is a tab. Windows separates folders with a backslash. So this path has a line break after
`C:` and a tab before `able`, and nothing was refused, because it is a perfectly good string. It
is only not the one that was meant.

The usual cure is to double every backslash, `"C:\\new\\table.txt"`, and to do it again for every
layer the text passes through. A pattern that searches for one backslash is written `"\\\\"` in
more than one language. People count them with a finger on the screen.

The cure here is to stop asking the string to be two things. A library module, `text`, gives a
notation of the same name, which takes a block and answers its text, with nothing in it read as
anything else. (The `(text)` on the `use` line asks for the short name. [§63.3](#a-notation-of-your-own) comes to it.)

<!-- file docs/book/code/notation/raw.oro -->
```oro
use io
use text (text)

export fn main() {
    io.print_line(text #{C:\new\table.txt}#)
    io.print_line(text {say "hello" to {everyone}})
    io.print_line(text #{an open brace, {, alone}#)
    io.print_line(text ##{the mark }# itself}##)
    io.print_line(text {
        Dear reader,
          this line was indented by two.
        Yours.
    })
}
```

<!-- run go docs/book/code/notation/raw.oro -->
```
C:\new\table.txt
say "hello" to {everyone}
an open brace, {, alone
the mark }# itself
Dear reader,
  this line was indented by two.
Yours.
```

`text` is the first **notation** of this chapter, and those five lines show every way a block is
written.

## 63.2 The block

A block is text between two marks, and there are no escapes in it. A backslash is a backslash and
a quote is a quote. Since nothing inside can be escaped, the only question is where the block
ends, and you choose marks that the text does not contain:

| written | the block ends at | use it when |
|---|---|---|
| `k { … }` | the `}` that closes the first `{` | the text's own braces come in pairs |
| `k #{ … }#` | the first `}#` | the text has a brace with no partner, or you would rather not count |
| `k ##{ … }##` | the first `}##` | the text itself contains `}#` |

In the first form braces inside the text are counted, so `{everyone}` above did not end the
block. A lone `{` would have, at the wrong place, which is what the second form is for.

**Everything between the marks is the text**, spaces included: `text { a }` is a space, an `a` and
a space. That is why the path above was written with no space after `#{`.

**A block over several lines** is the one exception, made so that a block can be indented with
the code around it. Where the opening mark ends its line and the closing mark begins one, the
text is the lines between them, with the indentation they all share taken off. The letter above
kept the two spaces that only its middle line had.

## 63.3 A notation of your own

`text` is not built into the language. It is one line in a library file, and anyone can write
another. The year a film was made is written at the end of its credits in Roman numerals, a
notation about two thousand years older than any programming language. Here is a module that
reads it.

First, what each letter is worth. [Chapter 8](text.md) turned a string into its bytes with `utf8_encode`,
and a capital `I` is the byte 73:

<!-- file docs/book/code/notation/letters.oro -->
```oro
// what one Roman letter is worth, and 0 for any other byte
pub fn worth(c ∈ 0..255) (0..1000) {
    case {
        c == 73 -> 1      // I
        c == 86 -> 5      // V
        c == 88 -> 10     // X
        c == 76 -> 50     // L
        c == 67 -> 100    // C
        c == 68 -> 500    // D
        c == 77 -> 1000   // M
        else -> 0
    }
}
```

Then the rule everyone half remembers: add the letters up, except that a smaller letter standing
before a larger one is taken away, so that `IV` is four and `CM` is nine hundred:

<!-- file docs/book/code/notation/numerals.oro -->
```oro
use letters

pub notation roman(w ∈ String) (Int) {
    b = utf8_encode(w)
    loop i = 0, total = 0 {
        i >= len(b) -> total
        i + 1 < len(b) && letters.worth(b[i]) < letters.worth(b[i + 1]) -> again(i + 1, total - letters.worth(b[i]))
        else -> again(i + 1, total + letters.worth(b[i]))
    }
}
```

Read the first line of it slowly, because it is almost a line you know. Put `fn` where
`notation` stands and this is an ordinary public function from a string to an integer, with
nothing in its body that [chapter 9](loop.md) did not teach. **A notation is a function. The word
`notation` changes how it is called**, and nothing about how it is written. Its last parameter is
the block's text.

Another file uses it as it uses anything of a module's, by the module's name, a dot and its own
([chapter 25](modules.md)), and then the block:

<!-- file docs/book/code/notation/year.oro -->
```oro
use numerals
use io

export fn main() {
    io.print_int(numerals.roman { MCMXCIV })
    io.print_int(numerals.roman { MMXXVI } - numerals.roman { MCMXCIV })
}
```

<!-- run go docs/book/code/notation/year.oro -->
```
1994
32
```

(The spaces inside the braces are part of the text, and `worth` gives a space 0, so they add
nothing.) Now look at what was compiled:

<!-- gen go docs/book/code/notation/year.oro -->
```go
func NotationMain() {
    fmt.Println("1994")
    fmt.Println("32")
    return
}
```

There is no loop, no table of letters, and no Roman numeral. The compiler ran `roman` on the text,
three times, did the subtraction, and wrote down what was left to do when the program runs, which
is to print two lines. This is [chapter 28](staging.md)'s idea, that a program is run as far as it can be before
its inputs exist, and a block of text is an input that always exists.

So `numerals.roman { MCMXCIV }` *is* 1994, as much as `1994` is. It can stand wherever the program
computes a number: in arithmetic, as an index, as the length of a table. (A claim is not such a
place. An `assert` or a header names the answer, `y = numerals.roman { MCMXCIV }`, and speaks of `y`.)

### The short name

A grammar or a picture is written with its notation's name once. Roman numerals might be written
twenty times in a page, and `numerals.` twenty times over is noise. Without it the program is
refused, and the refusal says what to do:

<!-- file docs/book/code/notation/no-bare.oro -->
```oro
use numerals
use io

export fn main() {
    io.print_int(roman { MCMXCIV })
}
```

<!-- gen go docs/book/code/notation/no-bare.oro -->
```
oro: docs/book/code/notation/no-bare.oro: line 5: "{" where ")" was expected
  roman is a notation, written with its module, `numerals.roman { … }`, or bare where the file asks for it, `use numerals (roman)`
```

**A file that wants the short name asks for it on the `use` line**, in parentheses:

<!-- file docs/book/code/notation/bare.oro -->
```oro
use numerals (roman)
use io

export fn main() {
    io.print_int(roman { MMXXVI } - roman { MCMXCIV })
}
```

<!-- run go docs/book/code/notation/bare.oro -->
```
32
```

Several are asked for with commas, `use digits (sum, counts)`. Only a notation can be asked for:
a function is always written with its module. The reason is that a short name costs something a
function's would not. `roman` is now a word of this file, like `if`: no parameter and no variable
here may be called `roman`, because the reader must know, at the word, that a block of foreign text
follows. So the words a file gives up are the ones its own first lines name, and a library that
adds a notation takes no word from anyone.

## 63.4 What a notation may not do

A function called in the ordinary way would have given the same Go here, because the compiler
runs whatever it can. The word `notation` adds a promise the ordinary call does not make: **the
answer is computed while compiling, or the program is refused.** There is no third outcome in
which the text is quietly carried into the program to be read later.

Three things follow, each a refusal. They use this module, which the next section reads properly:

<!-- part docs/book/code/notation/pictures.oro -->
```oro
// a notation that prints as it reads
pub notation loud(w ∈ String) (Int) {
    io.print_line(w)
    len(utf8_encode(w))
}
```

**A notation cannot do anything to the world.** Printing happens when a program runs, and nobody
is running it yet:

<!-- file docs/book/code/notation/no-loud.oro -->
```oro
use pictures
use io

export fn main() {
    io.print_int(pictures.loud { hello })
}
```

<!-- gen go docs/book/code/notation/no-loud.oro -->
```
oro: main, line 5: the notation at line 5 is not computed while compiling: it makes the call go/fmt.Println, which only the program's run makes (ADR 0251)
```

**It cannot depend on anything the run will supply.** `numeral(base) { … }`, also in that module,
reads a number in a base you give. Give it a base that comes from the command line:

<!-- file docs/book/code/notation/no-run.oro -->
```oro
use pictures
use io
use os

export fn main() {
    io.print_int(pictures.numeral(len(os.Args()) + 1) { 1010 })
}
```

<!-- gen go docs/book/code/notation/no-run.oro -->
```
oro: main, line 6: the notation at line 6 is not computed while compiling: it makes the call go/os.Args, which only the program's run makes (ADR 0251)
```

**And the name is nothing without its block:**

<!-- file docs/book/code/notation/no-block.oro -->
```oro
use numerals

export fn main() (Int) { numerals.roman + 1 }
```

<!-- gen go docs/book/code/notation/no-block.oro -->
```
oro: docs/book/code/notation/no-block.oro: line 3: numerals.roman is a notation, followed by its block, `numerals.roman { … }`, and here by "+"
```

A notation is not a value that can be passed around or stored. What can be is its answer. The
compiler learns which names are notations from the `use` lines that begin a file, before it reads
anything else, so a `use` that asks for a short name belongs there. In the file that declares a
notation its name is short already, as every name is in its own file.

## 63.5 A picture, and an argument

A number is the smallest thing a notation can answer. Here are two that do more.

<!-- file docs/book/code/notation/pictures.oro -->
```oro
use io

// A picture drawn in text: each line is a row, `#` a dot that is on. A row is the integer whose bits are its dots.
pub notation bitmap(w ∈ String) (Array(Int)) {
    b = utf8_encode(w)
    var rows := array { 0 : _ ∈ 0..7 }
    loop i = 0, r = 0 {
        i >= len(b) || r > 7 -> rows
        b[i] == 10 -> again(i + 1, r + 1)
        b[i] == 35 -> { rows[r] := rows[r] * 2 + 1; again(i + 1, r) }
        b[i] == 46 -> { rows[r] := rows[r] * 2; again(i + 1, r) }
        else -> again(i + 1, r)
    }
}

// a numeral in base `base`, its digits 0-9 and a-z
pub notation numeral(base ∈ 2..36, w ∈ String) (Int) {
    b = utf8_encode(w)
    loop i = 0, n = 0 {
        i >= len(b) -> n
        b[i] >= 48 && b[i] <= 57 && b[i] - 48 < base -> again(i + 1, n * base + b[i] - 48)
        b[i] >= 97 && b[i] <= 122 && b[i] - 87 < base -> again(i + 1, n * base + b[i] - 87)
        else -> again(i + 1, n)
    }
}

// a notation that prints as it reads
pub notation loud(w ∈ String) (Int) {
    io.print_line(w)
    len(utf8_encode(w))
}
```

`bitmap` is [chapter 18](state.md)'s buffer and [chapter 38](bits.md)'s bits: eight rows, each starting at 0, and for
every `#` (the byte 35) the row is doubled and one is added, for every `.` (46) it is only
doubled, and a line's end (10) moves to the next row. The early home computers' fonts and icons
of the 1980s were stored this way, a byte a row, and many were typed in as numbers by someone
with squared paper. Here the paper is the program:

<!-- file docs/book/code/notation/face.oro -->
```oro
use pictures
use io
use os

face = pictures.bitmap {
    .##..##.
    .##..##.
    ........
    #......#
    .######.
}

export fn main() {
    io.print_int(face[0])
    io.print_int(face[4])
    k = len(os.Args()) % 8
    io.print_int(face[k])
}
```

<!-- run go docs/book/code/notation/face.oro -->
```
102
126
102
```

`.##..##.` is the binary numeral 01100110, which is 102, and the mouth is 01111110, 126. The third
line reads a row the program does not know until it runs (with no arguments `k` is 1). And the Go:

<!-- gen go docs/book/code/notation/face.oro -->
```go
var oroNotationtblc297825bacea0bba___byte = [8]byte{102, 102, 0, 129, 126, 0, 0, 0}
…
    fmt.Println("102")
    fmt.Println("126")
…
    v15 := oroNotationtblc297825bacea0bba___byte[:]
    fmt.Println((strconv.Itoa(int(v15[(len(v8) & 7)]))))
```

The picture is eight bytes of data. Where the row was known the answer is printed outright, and
where it was not, one read of that table is left. The buffer that `bitmap` wrote row by row, the
loop over the text and the text itself were all used up while compiling. (The compiler even chose
bytes for the rows, since no row passes 255: [chapter 14](tables.md)'s table of small numbers.)

**A notation may take arguments before its block.** They go in parentheses after the keyword, and
the text is still the last parameter:

<!-- file docs/book/code/notation/bases.oro -->
```oro
use pictures
use io

export fn main() {
    io.print_int(pictures.numeral(16) { ff })
    io.print_int(pictures.numeral(2) { 1010 1010 })
    io.print_int(pictures.numeral(36) { oroboros })
}
```

<!-- run go docs/book/code/notation/bases.oro -->
```
255
170
1940983881004
```

An argument's set is a claim like any other parameter's, so there is no base 40:

<!-- file docs/book/code/notation/no-base.oro -->
```oro
use pictures
use io

export fn main() {
    io.print_int(pictures.numeral(40) { ff })
}
```

<!-- gen go docs/book/code/notation/no-base.oro -->
```
oro: main, line 5: pictures.numeral's parameter base is declared in 2..36, and a call passes 40
```

## 63.6 A text that is wrong

`roman` in [§63.3](#a-notation-of-your-own) has a flaw that every example so far shares: it reads anything. A letter that is
no Roman numeral is worth 0, so `numerals.roman { MMXXVJ }`, with a slip of the finger at the end, is
2025, and the program is wrong by one year without a word from anyone. A notation that accepts
every text has moved the problem of [§63.1](#a-path-that-is-not-a-path) and not solved it.

[Chapter 23](failures.md) gave failure a shape: a `Result`, which is `'ok` with the answer or `'err` with the
reason. A notation may answer one, and then **the program gets the answer and the compiler gets
the reason**:

<!-- file docs/book/code/notation/strict.oro -->
```oro
use letters
use result

pub notation roman(w ∈ String) {
    b = utf8_encode(w)
    loop i = 0, total = 0 {
        i >= len(b) -> result.'ok(total)
        b[i] == 32 -> again(i + 1, total)
        letters.worth(b[i]) == 0 -> result.'err((i, "no Roman numeral has this letter"))
        i + 1 < len(b) && letters.worth(b[i]) < letters.worth(b[i + 1]) -> again(i + 1, total - letters.worth(b[i]))
        else -> again(i + 1, total + letters.worth(b[i]))
    }
}
```

Two arms are new. A space (the byte 32) is skipped on purpose now. Any other byte that is worth
nothing ends the reading with `'err((i, "…"))`: a pair of *where*, the number of the byte in the
text, and *why*.

<!-- file docs/book/code/notation/no-letter.oro -->
```oro
use strict
use io

export fn main() {
    io.print_int(strict.roman { MCMXCIV })
    io.print_int(strict.roman { MMXXVJ })
}
```

<!-- gen go docs/book/code/notation/no-letter.oro -->
```
oro: main, line 6: the notation's text is refused at line 6, column 38, `J`: no Roman numeral has this letter
```

Line 6, column 38 is the `J`, in the program's own file. The notation counted bytes of its text
and knew nothing of files. The compiler knew where the block began, and turned the one into the
other. That is the whole of what an editor needs to put a red line under the right letter.

Where the text is right, the program never sees the `Result`. `strict.roman { MCMXCIV }` on line 5 is
the integer 1994 and can be added to, with no `case` and no `try`. The failure was dealt with
before there was a program, so there is no failure left to handle.

A notation that cannot say where may answer `'err("why")` with no place, and the refusal names the
block's line.

There are now two notations called `roman`, the careless one and the strict one. One file may use
both, since each has its module's name in front, and it may ask for the short name of one:

<!-- file docs/book/code/notation/two.oro -->
```oro
use numerals
use strict (roman)
use io

export fn main() {
    io.print_int(numerals.roman { MMXXVJ })
    io.print_int(roman { MMXXVI })
}
```

<!-- run go docs/book/code/notation/two.oro -->
```
2025
2026
```

## What to remember

- **A notation is a name and a block of text**: `numerals.roman { MCMXCIV }`, and with arguments
  `pictures.numeral(16) { ff }`.
- **The short name is asked for**: `use numerals (roman)`, and then `roman { MCMXCIV }`. It is a word
  of that file, so nothing else there may have the name.
- **The block has no escapes.** It ends at the `}` that balances, or write `#{ … }#`, or
  `##{ … }##` if the text holds `}#`. Everything between is the text, spaces too; a block over
  several lines loses the indentation its lines share.
- **`pub notation k(…, w ∈ String) (R) { … }` declares one**, in a module. It is a function whose
  last parameter is the text.
- **It is computed while compiling, or refused.** It may not print, read, or depend on anything
  the run supplies. Its answer is a value like any other: a constant, a table of data.
- **A notation that answers a `Result` refuses a wrong text**: `'err((at, why))` is reported at the
  line and column of the program's file. A right text is just its answer.
- **`text { … }`** is a string exactly as written, for paths, patterns and anything with quotes.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#notations). What other languages do about it is in [Coming from another language](languages.md#notations).

Next: [chapter 64](grammars.md), Grammars.
