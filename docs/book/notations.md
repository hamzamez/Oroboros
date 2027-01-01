# 22. Notations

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
docs/book/notations.md` re-runs every block. Checked 2026-12-27.

---

## 22.1 A path that is not a path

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

[Chapter 10](text.md) said that inside quotes a backslash starts an *escape*: `\n` is the end of a line and
`\t` is a tab. Windows separates folders with a backslash. So this path has a line break after
`C:` and a tab before `able`, and nothing was refused, because it is a perfectly good string. It
is only not the one that was meant.

The usual cure is to double every backslash, `"C:\\new\\table.txt"`, and to do it again for every
layer the text passes through. A pattern that searches for one backslash is written `"\\\\"` in
more than one language. People count them with a finger on the screen.

The cure here is to stop asking the string to be two things. A library module, `text`, gives a
notation of the same name, which takes a block and answers its text, with nothing in it read as
anything else. (The `(text)` on the `use` line asks for the short name. [§22.3](#a-notation-of-your-own) comes to it.)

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

---

## 22.2 The block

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

---

## 22.3 A notation of your own

`text` is not built into the language. It is one line in a library file, and anyone can write
another. The year a film was made is written at the end of its credits in Roman numerals, a
notation about two thousand years older than any programming language. Here is a module that
reads it.

First, what each letter is worth. [Chapter 10](text.md) turned a string into its bytes with `utf8_encode`,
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
nothing in its body that [chapter 13](loop.md) did not teach. **A notation is a function. The word
`notation` changes how it is called**, and nothing about how it is written. Its last parameter is
the block's text.

Another file uses it as it uses anything of a module's, by the module's name, a dot and its own
([chapter 4](modules.md)), and then the block:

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
is to print two lines. This is [chapter 2](fn.md)'s idea, that a program is run as far as it can be before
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

---

## 22.4 What a notation may not do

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

---

## 22.5 A picture, and an argument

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

`bitmap` is [chapter 15](state.md)'s buffer and [chapter 8](bits.md)'s bits: eight rows, each starting at 0, and for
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

---

## 22.6 A text that is wrong

`roman` in [§22.3](#a-notation-of-your-own) has a flaw that every example so far shares: it reads anything. A letter that is
no Roman numeral is worth 0, so `numerals.roman { MMXXVJ }`, with a slip of the finger at the end, is
2025, and the program is wrong by one year without a word from anyone. A notation that accepts
every text has moved the problem of [§22.1](#a-path-that-is-not-a-path) and not solved it.

[Chapter 17](failures.md) gave failure a shape: a `Result`, which is `'ok` with the answer or `'err` with the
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

---

## 22.7 A grammar

Now the notation this construct was built for.

In 1975 Stephen Johnson at Bell Labs wrote a program called yacc, "yet another compiler-compiler".
You described a language's grammar in a file of its own, and yacc turned that file into a C
program that read the language. It was a great success, and it fixed a habit that lasted fifty
years: a grammar lives outside the program, in another file with another syntax, and a separate
tool has to run before the compiler does. When the two fall out of step, the build breaks in a
way that neither tool can explain.

In 2004 Bryan Ford described a simpler kind of grammar, the *parsing expression grammar* or PEG.
It reads like the rules it is made of: this, then that; this, or else that; any number of these.
The library module `grammar` gives a notation for it, `peg`. Here is the grammar of a list of
numbers in square brackets, and a function that adds them up:

<!-- file docs/book/code/notation/lists.oro -->
```oro
use grammar

numbers = grammar.peg {
    skip <- [ \t]*
    rule list <- "[" (number ("," number)*)? "]"
    token number <- [0-9]+
}

// the number whose digits are src's bytes from o up to p
fn value(src ∈ Array(0..255), o ∈ Int, p ∈ Int) (0..10^10) {
    loop j = o, n = 0 {
        j >= p || j < 0 || j >= len(src) || n >= 10^9 -> n
        else -> {
            d = src[j] - 48
            if d < 0 || d > 9 { n } else { again(j + 1, n * 10 + d) }
        }
    }
}

// the sum of a list's numbers, or -1 where the text is no list
pub fn total(text ∈ String) (Int) {
    src = utf8_encode(text)
    if len(src) >= 1000 { 0 - 1 } else {
        (ok, ne, ev) = grammar.parse(numbers, src)
        loop k = 0, o = 0, sum = 0 {
            ok == 0 -> 0 - 1
            k >= ne || 2 * k + 1 >= len(ev) || sum > 10^12 -> sum
            ev[2 * k] == 6 -> again(k + 1, ev[2 * k + 1], sum)
            ev[2 * k] == 7 -> again(k + 1, o, sum + value(src, o, ev[2 * k + 1]))
            else -> again(k + 1, o, sum)
        }
    }
}
```

### Reading the grammar

Three lines, three kinds of definition.

- **`token number <- [0-9]+`**: a number is one digit or more. `[0-9]` is any one byte from `0`
  to `9`, and `+` means "one or more". A `token` is matched exactly as written, with nothing
  allowed between its parts, so `1 2` is not one number.
- **`rule list <- "[" (number ("," number)*)? "]"`**: a list is an opening bracket, then perhaps
  some numbers, then a closing bracket. Things written side by side must come one after the other.
  `*` is "any number of, none included", and `?` is "once or not at all". So the part in the
  outer parentheses reads: a number, followed by any number of comma-and-number, or nothing.
- **`skip <- [ \t]*`**: what may stand *between* the parts of a `rule`. Here, any run of spaces
  and tabs. Without this line a list could have no spaces in it at all.

The other marks, which this grammar does not need, are `/` for "or else" (try the left side, and
only if it fails the right), `.` for any one byte, `!e` for "not followed by e" and `&e` for
"followed by e", and `'…'` as a second pair of quotes. Inside quotes `\n`, `\t`, `\r`, `\\` and
`\"` are the usual escapes. They are the grammar's escapes, read by `peg`. The block itself still
has none.

### Reading the answer

`grammar.parse(numbers, src)` answers three things: `ok`, which is 1 if the whole of `src` is a
list and 0 if not; and a table of **events**, `ev`, with their count `ne`. Each time a `rule` or
`token` begins and each time it ends, the parse notes an event, which is two numbers: which
definition and whether it opened or closed, and the position in the text.

The definitions are numbered in the order they are written, starting from 2 (0 and 1 are the
whole text and `skip`). So `list` is 2 and `number` is 3. Definition r opens as 2r and closes as
2r + 1: a `number` opens with a 6 and closes with a 7. For `[3,14,15]` the events are:

```
 4 at 0     list opens
 6 at 1     number opens      ┐ the bytes 1 to 2: "3"
 7 at 2     number closes     ┘
 6 at 3     number opens      ┐ the bytes 3 to 5: "14"
 7 at 5     number closes     ┘
 6 at 6     number opens      ┐ the bytes 6 to 8: "15"
 7 at 8     number closes     ┘
 5 at 9     list closes
```

`total` walks them once. At a 6 it remembers the position. At a 7 it has both ends of a number,
and `value` reads the digits between. Everything else it steps over. No tree was built. If a
program wants a tree it builds one from these events, and most programs, like this one, only
want a sum, a count or a few fields.

(`value` tests each byte and each position although the grammar has already said they are digits
inside the text. The parse does not yet promise that in a form the compiler can use, so the
tests are the price of an index it will accept.)

### Running it

<!-- file docs/book/code/notation/known.oro -->
```oro
use lists
use io

export fn main() {
    io.print_int(lists.total("[3,14,15]"))
    io.print_int(lists.total("[ 3, 14 , 15 ]"))
    io.print_int(lists.total("[]"))
    io.print_int(lists.total("[3, 14"))
    io.print_int(lists.total("[3, fourteen]"))
}
```

<!-- run go docs/book/code/notation/known.oro -->
```
32
32
0
-1
-1
```

Three lists and two texts that are not lists. And the Go, which is worth a look:

<!-- gen go docs/book/code/notation/known.oro -->
```go
func NotationMain() {
    v15 := (strconv.Itoa(32))
    fmt.Println(v15)
    v33 := (strconv.Itoa(32))
    fmt.Println(v33)
    v51 := (strconv.Itoa(0))
    fmt.Println(v51)
    v69 := (strconv.Itoa(-1))
    fmt.Println(v69)
    v87 := (strconv.Itoa(-1))
    fmt.Println(v87)
    return
}
```

Five answers. The grammar was read while compiling, as a notation must be. But these five texts
were known too, so the compiler went on and ran the five *parses* as well, and the walks over
their events, and kept the sums. Nothing here is special to grammars. It is [chapter 13](loop.md)'s rule
that a loop whose every value is known is run while compiling.

A text that arrives when the program runs is another matter:

<!-- file docs/book/code/notation/asked.oro -->
```oro
use lists
use io
use os

export fn main() {
    av = os.Args()
    io.print_int(lists.total(if len(av) > 1 { av[1] } else { "[1, 2]" }))
}
```

<!-- run go docs/book/code/notation/asked.oro -->
```
3
```

<!-- gen go docs/book/code/notation/asked.oro -->
```
note: main: 67 of 67 integer operations bounded; 5 of 6 loop(s) proven terminating
```

Run with no argument it adds up `[1, 2]`. Run as `asked "[40,2]"` it prints 42. Now the Go holds a
parser: the grammar, turned into a few short tables of bytes, and the loop of a small machine
that follows them. That is what `peg` computed. The text of the grammar, and the code that read
it, are not in the program. Every operation is proven inside the word, and five loops of six
are proven to end. The one that is not is the machine's own: how long a parse runs depends on the
grammar it was handed, and the compiler does not reason about that. [Chapter 13](loop.md) said to look
again at a loop the count does not vouch for, and this is one.

### A grammar that is wrong

A grammar is a text in a notation, so [§22.6](#a-text-that-is-wrong) applies to it. An extra parenthesis:

<!-- file docs/book/code/notation/no-grammar.oro -->
```oro
use grammar

numbers = grammar.peg {
    rule list <- "[" (number ("," number)*)? "]"
    token number <- [0-9]+ )
}

export fn main() (Int) { 0 }
```

<!-- gen go docs/book/code/notation/no-grammar.oro -->
```
oro: line 3: the notation's text is refused at line 5, column 28, `)`: the text is no grammar: a definition is `rule NAME <- e`, `token NAME <- e` or `skip <- e`
```

And a name spelled two ways:

<!-- file docs/book/code/notation/no-rule.oro -->
```oro
use grammar

numbers = grammar.peg {
    rule list <- "[" (number ("," numbr)*)? "]"
    token number <- [0-9]+
}

export fn main() (Int) { 0 }
```

<!-- gen go docs/book/code/notation/no-rule.oro -->
```
oro: line 3: the notation's text is refused at line 4, column 35, `numbr)*)? "]"`: a name no `rule` or `token` defines
```

Notice that `main` in both programs never mentions `numbers`. A notation's block is read where it
is written, whether or not anything uses the answer, so a broken grammar cannot hide in a corner
of a program that no test happens to reach.

---

## 22.8 JSON in nine lines

JSON is the format most data on the internet travels in. Its inventor, Douglas Crockford, liked
to say that its grammar fits on the back of a business card. Here it is:

<!-- file docs/book/code/notation/json.oro -->
```oro
use grammar
use text (text)
use io

json = grammar.peg {
    skip <- [ \t\n\r]*
    rule value <- object / array / string / number / literal
    rule object <- "{" (pair ("," pair)*)? "}"
    rule pair <- string ":" value
    rule array <- "[" (value ("," value)*)? "]"
    rule literal <- "true" / "false" / "null"
    token string <- '"' ("\\" . / !["\\] .)* '"'
    token number <- "-"? [0-9]+ ("." [0-9]+)? ([eE] [+\-]? [0-9]+)?
}

// how many values a JSON text holds and how deep its brackets nest; (-1, -1) where it is not JSON
fn measure(doc ∈ String) {
    src = utf8_encode(doc)
    if len(src) >= 10000 { (0 - 1, 0 - 1) } else {
        (ok, ne, ev) = grammar.parse(json, src)
        loop k = 0, values = 0, depth = 0, deepest = 0 {
            ok == 0 -> (0 - 1, 0 - 1)
            k >= ne || 2 * k >= len(ev) || values > 10^6 || depth > 10^6 -> (values, deepest)
            ev[2 * k] == 4 -> again(k + 1, values + 1, depth, deepest)
            ev[2 * k] == 6 || ev[2 * k] == 10 -> again(k + 1, values, depth + 1, if depth + 1 > deepest { depth + 1 } else { deepest })
            ev[2 * k] == 7 || ev[2 * k] == 11 -> again(k + 1, values, depth - 1, deepest)
            else -> again(k + 1, values, depth, deepest)
        }
    }
}

export fn main() {
    (values, deepest) = measure(text #{
        {"name": "Ada", "born": 1815, "notes": [1, [2, 3]], "alive": false}
    }#)
    io.print_int(values)
    io.print_int(deepest)
    (v, d) = measure(text #{ {"name": "Ada", } }#)
    io.print_int(v)
}
```

<!-- run go docs/book/code/notation/json.oro -->
```
9
3
-1
```

Two things in the grammar are new. `value` is used inside `object` and `array`, which are used
inside `value`: a grammar's rules may refer to each other in a circle, which nothing else in this
language may ([chapter 13](loop.md)). The circle is a property of the text being described, a list inside a
list inside a list, and it lives in the parsing machine's own stack when it runs. And the `string`
line says: a quote, then any number of either a backslash with whatever follows it, or any byte
that is not a quote or a backslash, then a quote.

`measure` counts the times `value` opens (it is definition 2, so a 4), and goes one deeper each
time an `object` (3, so 6 and 7) or an `array` (5, so 10 and 11) opens. Ada's record holds nine
values, three brackets deep. The second text has a comma with nothing after it, which JSON
forbids, so it is not JSON.

And both notations of this chapter are at work together. The JSON is full of quotes, which would
each need a backslash inside a string. In a `text #{ … }#` block they are just quotes.

---

## 22.9 A block that uses the program's names

A greeting is a text with holes in it, and what goes in the holes is the program's. Every notation
so far reads its block and answers a value, and has never heard of the program around it. So a
name written in a block is seven letters and nothing more:

<!-- file docs/book/code/notation/plain.oro -->
```oro
use io

// a notation that answers its text as it is
pub notation plain(w ∈ String) { w }

fn greet(name ∈ String) (String) { plain {{name} is here} }

export fn main() { io.print_line(greet("Ada")) }
```

<!-- run go docs/book/code/notation/plain.oro -->
```
{name} is here
```

`plain` was given the text and answered it. Nothing told it that `name` is anything, and nothing
could: a notation is a function of its text, and `greet`'s parameter is not in the text. One
parameter more lets the notation ask:

<!-- file docs/book/code/notation/say.oro -->
```oro
use io

// the text b[a..z - 1]
fn part(b, a, z) { s = array { b[a + k] : k ∈ 0..z - a - 1 }; if utf8_valid(s) { utf8_decode(s) } else { "" } }

pub notation say(w ∈ String, of) {
    b = utf8_encode(w)
    loop i = 0, a = 0, s = "" {
        i >= len(b) -> s ++ part(b, a, i)
        b[i] == 123 -> again(i + 1, i + 1, s ++ part(b, a, i))   // {
        b[i] == 125 -> again(i + 1, i + 1, s ++ of(a, i))        // }
        else -> again(i + 1, a, s)
    }
}

export fn greet(name ∈ String, born ∈ 1900..2100) (String) { say {{name} is {decimal(2026 - born)} this year} }

export fn main() {
    io.print_line(greet("Ada", 1990))
    io.print_line(greet("Zoé", 2020))
}
```

<!-- run go docs/book/code/notation/say.oro -->
```
Ada is 36 this year
Zoé is 6 this year
```

**`of` is the program's side of the block.** The text is `w`, as in any notation, and **`of(a, i)`
is what the program calls the thing written at bytes `a` to `i - 1` of the text.** `say` walks the
text. At a `{` it keeps what it has passed and remembers where the hole begins, and at the `}` it
asks for the hole. In `greet` the first hole is `name`, greet's parameter, and the second is a whole
expression, `decimal(2026 - born)`. The compiler reads a hole by the language's own rules, as if it
stood where the block stands. `of` is an ordinary parameter, the last one, with no set.

**What depends on the text alone is still worked out while the program is compiled.** That is `b`,
each `part`, and the loop itself: how often it goes round, and which hole it asks for next, is told
by the text. What the holes come to is told by the run. So the loop is gone from the program, and
what is left is the pieces put together:

<!-- gen go docs/book/code/notation/say.oro -->
```go
…
	return (((("" + v0) + " is ") + (strconv.Itoa((2026 - v1)))) + " this year")
…
```

A programmer who wrote `name ++ " is " ++ decimal(2026 - born) ++ " this year"` by hand would have
the same line of Go.

**The names are those of the place where the block stands.** The notation has variables of its own,
`a`, `b` and `s`, and a program whose variables have the same names may write them in its holes.
Here the notation's parameter is called `holes`, since any name will do, and the program's
parameters are `a`, `b` and `s`:

<!-- file docs/book/code/notation/names.oro -->
```oro
use io

// the text b[a..z - 1]
fn part(b, a, z) { s = array { b[a + k] : k ∈ 0..z - a - 1 }; if utf8_valid(s) { utf8_decode(s) } else { "" } }

pub notation say(w ∈ String, holes) {
    b = utf8_encode(w)
    loop i = 0, a = 0, s = "" {
        i >= len(b) -> s ++ part(b, a, i)
        b[i] == 123 -> again(i + 1, i + 1, s ++ part(b, a, i))   // {
        b[i] == 125 -> again(i + 1, i + 1, s ++ holes(a, i))     // }
        else -> again(i + 1, a, s)
    }
}

// the program's a, b and s, beside the notation's
fn three(a ∈ String, b ∈ String, s ∈ String) (String) { say {{a} and {b}, then {s ++ "!"}} }

export fn main() { io.print_line(three("one", "two", "three")) }
```

<!-- run go docs/book/code/notation/names.oro -->
```
one and two, then three!
```

The two sets of names never meet. And a name that is nothing at the block's place is refused at its
line and column, as a misspelt name is anywhere:

<!-- part docs/book/code/notation/no-say.oro -->
```oro
export fn greet(name ∈ String, born ∈ 1900..2100) (String) { say {{nam} is {decimal(2026 - born)} this year} }
```

<!-- gen go docs/book/code/notation/no-say.oro -->
```
oro: greet, line 16: the notation's text is refused at line 16, column 72, `nam} is {decimal(2026 - …`: nam is not bound: it is not a parameter, not a definition, and not a primitive on this target
```

**The text decides how the loop goes, and the run may not.** The loop is gone from the program
because each of its guards was known while compiling: where the text ends, where a brace stands. A
guard that asks about what a hole came to is a question for the run. This notation adds up its holes,
and has one line that tries to stop early:

<!-- part docs/book/code/notation/no-total.oro -->
```oro
pub notation total(w ∈ String, of) {
    b = utf8_encode(w)
    loop i = 0, a = 0, n = 0 {
        i >= len(b) -> n
        n > 100 -> n                                          // enough: stop here
        b[i] == 123 -> again(i + 1, i + 1, n)                 // {
        b[i] == 125 -> again(i + 1, i + 1, n + of(a, i))      // }
        else -> again(i + 1, a, n)
    }
}

export fn sum(x ∈ 0..1000, y ∈ 0..1000) (Int) { total {{x} and {y} and {x * y}} }
```

<!-- gen go docs/book/code/notation/no-total.oro -->
```
oro: sum, line 14: a notation asks for an expression of its text at a place that is not known while compiling: which one it is, and how often the loop round it goes, is for the text to say, and here something the program works out has a part in it
```

`n` is the sum so far, which only the run knows, so whether the loop asks for the next hole would be
the run's to say. Without that line the text says it all, and nothing of the loop is left:

<!-- gen go docs/book/code/notation/total.oro -->
```go
…
	return ((v0 + v1) + (v0 * v1))
…
```

A guard on a value of the program's that *is* known while compiling is no trouble. The same notation,
line and all, with numbers written in the holes:

<!-- part docs/book/code/notation/known-total.oro -->
```oro
export fn main() { io.print_int(total {{3} and {4}}); io.print_int(total {{300} and {4}}) }
```

<!-- run go docs/book/code/notation/known-total.oro -->
```
7
300
```

The second stopped after its first hole. That is ordinary staging, as everywhere in the language.

### Who decides what goes in a hole

On Christmas Day of 1998 the hackers' magazine *Phrack* printed an article on the weaknesses of
Windows NT's web servers, signed rain.forest.puppy. One part of it showed that a web page which
builds its database query by putting what a visitor typed into a text can be made to run a query the
visitor wrote. The fault has been called *SQL injection* since, and it is still found every year.
In 2007 the comic xkcd gave it a face: a mother who named her son so that his school's database
would lose its table of students. Here is the school's program, with `say`:

<!-- part docs/book/code/notation/tables.oro -->
```oro
fn find(name ∈ String) (String) { say {select * from Students where name = '{name}'} }

export fn main() {
    io.print_line(find("Ada"))
    io.print_line(find("Robert'); DROP TABLE Students;--"))
}
```

<!-- run go docs/book/code/notation/tables.oro -->
```
select * from Students where name = 'Ada'
select * from Students where name = 'Robert'); DROP TABLE Students;--'
```

The quote in the boy's name ends the text that SQL was reading, and the rest of his name is a
command. Nothing in `say` is wrong: it puts texts together, and the query's author forgot that a
name may hold a quote. Every author forgets it once, which is why it is found every year.

A notation is asked for each hole, so a notation can decide what a hole becomes. This one puts every
hole between quotes and doubles each quote inside it, which is how SQL writes a quote in a text:

<!-- file docs/book/code/notation/quoted.oro -->
```oro
use io

// the text b[a..z - 1]
fn part(b, a, z) { s = array { b[a + k] : k ∈ 0..z - a - 1 }; if utf8_valid(s) { utf8_decode(s) } else { "" } }

// t between quotes, each quote inside it doubled, which is how SQL writes a quote in a text
fn quoted(t ∈ String) (String) {
    b = utf8_encode(t)
    loop i = 0, a = 0, s = "'" {
        i >= len(b) -> s ++ part(b, a, i) ++ "'"
        b[i] == 39 -> again(i + 1, i + 1, s ++ part(b, a, i) ++ "''")   // '
        else -> again(i + 1, a, s)
    }
}

pub notation sql(w ∈ String, of) {
    b = utf8_encode(w)
    loop i = 0, a = 0, s = "" {
        i >= len(b) -> s ++ part(b, a, i)
        b[i] == 123 -> again(i + 1, i + 1, s ++ part(b, a, i))        // {
        b[i] == 125 -> again(i + 1, i + 1, s ++ quoted(of(a, i)))     // }
        else -> again(i + 1, a, s)
    }
}

fn find(name ∈ String) (String) { sql {select * from Students where name = {name}} }

export fn main() {
    io.print_line(find("Ada"))
    io.print_line(find("Robert'); DROP TABLE Students;--"))
}
```

<!-- run go docs/book/code/notation/quoted.oro -->
```
select * from Students where name = 'Ada'
select * from Students where name = 'Robert''); DROP TABLE Students;--'
```

The boy's whole name is one text now, quote and all, and the table is safe. The one line that
changed is the notation's, `quoted(of(a, i))`, and the school's programmer can no longer forget: the
query's author writes `{name}`, and has no way to put a name into the query unquoted. `quoted` runs
when the program does, on a name nobody knew while compiling, and the loop around it was still run
by the compiler.

This is a text, and a real library would go further and hand the database the values apart from the
query, which is the cure databases themselves offer. The design is the same: the notation is given
the text's pieces and the program's values separately, and it decides how they meet. JavaScript's
tagged templates, of 2015, hand a function exactly those two things.

The library that is being built has a larger notation of this kind, arithmetic over numbers with
units, where a length times a length is an area and a length plus a time is refused. Its names may
still move, and it is not shown here.

---

## 22.10 What other languages do

**Strings, checked when the program runs.** This is what nearly everyone does. A regular
expression in Go or Java or Python is a string handed to a function, and a mistake in it is an
error, or a crash, the first time that line runs. Go's library has a function whose name admits
the arrangement, `MustCompile`: it stops the program if the pattern is wrong.

**One notation the compiler was taught.** C's `printf("%d items", n)` takes a string in a small
language of its own, and C compilers learned to read that one string and compare it with the
arguments. It works well and it is one notation, built into the compiler by its authors.

**A separate tool.** yacc and its descendants, and the tools that turn a database's queries or a
network's message formats into code. The notation is checked before the program is compiled,
which is right, by a second program with its own files, versions and error messages.

**Macros.** Lisp, and later Rust and others, let a program define new syntax: code that receives
a piece of the program and returns another piece. It is the most powerful answer and the
hardest to live with, because the result is code, and a reader must know what each macro expands
to before they can read the page.

A notation here is deliberately less than a macro. It receives text and returns a *value*: a
number, a table, a grammar. Where it asks for the program's expressions ([§22.9](#a-block-that-uses-the-program-s-names)), it is given their
values and never their names. It cannot make new control flow or bind a name, and the words around
it mean what they always mean. What it shares with the compiler's own constructs is the two
things that matter for text in another language: it is read while compiling, and what is wrong
with it is said where it stands.

---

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
- **`pub notation k(w ∈ String, of) { … }`** lets the block hold the program's expressions:
  `of(a, e)` is what the program calls bytes `a` to `e - 1` of the text. What the text alone decides
  is worked out while compiling, and the notation decides what each expression's value becomes.
- **`peg { … }`** is a grammar: `rule`, `token` and `skip`, with `/`, `*`, `+`, `?`, `!`, `&`.
  `grammar.parse(g, bytes)` answers whether the text fits and the events of its rules, which a
  loop folds into whatever the program wants.
- **A text known while compiling is parsed while compiling**, like any loop over known values.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **Names for a grammar's parts.** A fold over a parse compares event numbers, 6 and 7, counted by
  hand from the order of the rules.
- **A promise from the parse** that its positions lie inside the text and that a token's bytes are
  the ones its rule allows ([§22.7](#a-grammar)): today the fold tests them again.
- **A notation for regular expressions**, and for dates, colours and the other small languages a
  program carries.
- **A notation's answer as the end of a header's range**, `x ∈ 0..numerals.roman { M }`, or written directly
  inside a claim.
- **New syntax for the language itself.** Deliberately not: a program cannot add a construct, and
  a notation's block is the only place where another language's rules hold.

The decisions behind the chapter, each with what was rejected: a notation is a keyword applied to
a block of text while compiling
([ADR 0251](../decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md));
its text may hold the program's expressions, and it is one function of the text and of them
([0304](../decisions/0304-a-notations-text-may-hold-the-programs-expressions.md));
its name is its module's, and short only where a file asks
([0258](../decisions/0258-a-notations-name-is-its-modules.md));
a grammar is a module a program calls, and there is no user syntax
([0246](../decisions/0246-a-grammar-is-a-module-a-program-calls.md)); a loop whose inputs are all
known is run while compiling, after its proof
([0250](../decisions/0250-a-closed-loop-is-run-on-the-ir-after-the-decision.md),
[0217](../decisions/0217-a-loop-whose-state-stays-static-is-run-by-staging.md)).

The article of 1998 is rain.forest.puppy, *NT Web Technology Vulnerabilities*, Phrack 54, of 25
December; it is widely credited with bringing the fault to the public, and nobody claims it was the
first to know of it. The comic is xkcd 327, *Exploits of a Mom*, of October 2007. Tagged templates
are in ECMAScript 2015. How the passage on a guard came to say "known while compiling" is finding
394 in the [index](README.md).

---

Next: [chapter 23](machines.md), State machines. A program that waits, and what can be proven of every step it will ever take.
