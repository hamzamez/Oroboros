# 8. Text

Every chapter so far has printed text and none has said what text is. `"hello, world"` went to
`io.print_line` in [chapter 1](tour.md) and has been taken on trust since.

Numbers were easy to pin down: an integer is an integer. Text is harder, and most languages
get it subtly wrong in a way you can measure. Ask five of them how long the string `🙂` is:

| | Go | JavaScript | Java | Python 3 | Swift |
|---|---|---|---|---|---|
| length of `"🙂"` | 4 | 2 | 2 | 1 | 1 |
| length of `"café"` | 5 | 4 | 4 | 4 | 4 |
| length of `"🇫🇷"` | 8 | 4 | 4 | 2 | 1 |

One smiling face, and the answers are 4, 2 and 1. So the question of this chapter is: **what
is a piece of text, and what may a program do with it?**

The answer is two sentences.

> **A string is a finite sequence of characters, where a character is a number that Unicode
> assigned.** How a machine stores the sequence is not part of it, and no program can see it.
>
> **You can write a string, join two with `++`, and make a one-character string from its
> number with `string_of`.** That is enough to produce any text. To examine text you compare two
> strings, or turn one into its bytes; there is no length and no index.

Along the way: where the numbers came from, why there is a hole in them, the three ways
machines store text and why they disagree about length, a structure called a monoid that you
have been using since [chapter 4](choice.md), and the one-byte decision in 1972 that security teams are
still paying for.

The examples are in [code/text/](code/text/). `go run docs/book/check.go docs/book/text.md`
re-runs every block. Checked 2026-12-23.

---

## 8.1 Writing text

<!-- file docs/book/code/text/hello.oro -->
```oro
use io

export fn main() {
    io.print_line("hello, world")
    io.print_line("")
    io.print("no line break after this, ")
    io.print("so this continues it")
    io.print_line("")
    io.print_line("café 日本 🙂")
}
```

<!-- run go docs/book/code/text/hello.oro -->
```
hello, world

no line break after this, so this continues it
café 日本 🙂
```

A **string literal** is text between double quotes. `""` is the empty string: no characters at
all, which is a perfectly good string, the way 0 is a perfectly good number. `io.print_line`
prints a string and ends the line; `io.print` prints it and does not.

The last line is not a trick. A literal may hold any character of any writing system, and it
prints the same on every target:

<!-- run windows docs/book/code/text/hello.oro -->
```
hello, world

no line break after this, so this continues it
café 日本 🙂
```

The set of all strings is called `String`, and it goes in a header where `Int` or `Bool`
would:

<!-- file docs/book/code/text/greet.oro -->
```oro
export fn greet(name ∈ String) (String) { "hello, " ++ name ++ "!" }

export fn answer(c ∈ Bool) (String) { if c { "yes" } else { "no" } }
```

<!-- gen go docs/book/code/text/greet.oro -->
```go
func TextAnswer(v0 bool) string {
    if v0 {
        return "yes"
    }
    return "no"
}

func TextGreet(v0 string) string {
    return (("hello, " + v0) + "!")
}
```

A string is a value like any other. An `if` can choose between two, a function can take one
and return one. `++` joins two strings and is the subject of [§8.4](#joining). On Go a `String` is Go's own
`string` and `++` is Go's own `+`: nothing was wrapped.

## 8.2 A character is a number

A machine stores numbers. To store text, someone has to decide which number means which
character, and everyone who exchanges text has to agree.

The agreement that lasted is **ASCII**, from 1963: 128 numbers, 0 to 127, for the English
letters, the digits, punctuation and some control signals for teleprinters. 65 is `A`, 97 is
`a`, 48 is `0`, 32 is a space, 10 is "new line".

128 numbers do not hold `é`, let alone Greek, Arabic or Chinese. For thirty years every
country and every vendor extended ASCII in its own way, into the numbers 128 to 255, and the
same byte meant `é` on one machine and `Θ` on another. Text that crossed a border arrived as
garbage. The fix, begun in 1991, is **Unicode**: one table for all of humanity's writing, one
number per character, the same on every machine. Its first 128 entries are ASCII, unchanged.

Unicode writes a character's number in hexadecimal after `U+`: `A` is U+0041, `é` is U+00E9,
`日` is U+65E5, `🙂` is U+1F642. The numbers run from 0 to 0x10FFFF, a little over a million.

**`string_of(n)`** is the string made of the one character whose number is `n`:

<!-- file docs/book/code/text/scalars.oro -->
```oro
use io

export fn main() {
    io.print_line(string_of(65))
    io.print_line(string_of(0x41))
    io.print_line(string_of(0xE9))
    io.print_line(string_of(0x3B1))
    io.print_line(string_of(0x4E2D))
    io.print_line(string_of(0x1F642))
}
```

<!-- run go docs/book/code/text/scalars.oro -->
```
A
A
é
α
中
🙂
```

65 and 0x41 are the same number, written in tens and in sixteens, so they are the same letter.

ASCII was laid out by people who had to build the hardware, and three of its patterns are
still useful:

- **The digits are in order from 48**: the character for the digit `d` is number 48 + d.
- **The letters are in order**: `a` to `z` are 97 to 122, `A` to `Z` are 65 to 90.
- **A lower-case letter is its capital plus 32.** So adding 32, or taking it away, changes a
  letter's case.

<!-- file docs/book/code/text/ascii.oro -->
```oro
use io

fn digit(d ∈ 0..9) (String) { string_of(48 + d) }

fn letter(i ∈ 0..25) (String) { string_of(97 + i) }

fn capital(i ∈ 0..25) (String) { string_of(65 + i) }

fn small(c ∈ 65..90) (String) { string_of(c + 32) }

fn large(c ∈ 97..122) (String) { string_of(c - 32) }

export fn main() {
    io.print_line(digit(0) ++ digit(7) ++ digit(9))
    io.print_line(letter(0) ++ letter(1) ++ letter(25))
    io.print_line(capital(0) ++ capital(1) ++ capital(25))
    io.print_line(large(97) ++ small(65) ++ large(122))
}
```

<!-- run go docs/book/code/text/ascii.oro -->
```
079
abz
ABZ
AaZ
```

`large(97)` turned `a` into `A`, and `small(65)` turned `A` into `a`. Their headers say which
numbers they take: 65..90 are the capitals and 97..122 the small letters, and a number outside
them is refused at the call. (It is only a change of case for those 52 letters. The trick does
not apply to `é` or `α` at all. Real case conversion is a table lookup, and belongs to the host.)

## 8.3 Writing the characters you cannot type

Most characters can stand for themselves between the quotes. A few cannot: the quote itself
would end the literal, and a line break inside a literal is far more often a forgotten closing
quote than an intention. For those there are **escapes**, each starting with a backslash:

| escape | the character |
|---|---|
| `\"` | a double quote |
| `\\` | a backslash |
| `\t` | a tab (number 9) |
| `\n` | a new line (number 10) |
| `\r` | a carriage return (number 13) |
| `\u{H…}` | the character whose number is the hexadecimal `H…`, one to six digits |

<!-- file docs/book/code/text/escapes.oro -->
```oro
use io

export fn main() {
    io.print_line("a \"quoted\" word")
    io.print_line("a back\\slash")
    io.print_line("name\tage")
    io.print_line("line one\nline two")
    io.print_line("caf\u{E9}, \u{65E5}\u{672C}, \u{1F642}")
    io.print_line("\u{41}\u{0041}\u{000041}")
}
```

<!-- run go docs/book/code/text/escapes.oro -->
```
a "quoted" word
a back\slash
name    age
line one
line two
café, 日本, 🙂
AAA
```

`\u{…}` writes any character at all by its Unicode number, so every string can be written
with a plain keyboard. Leading zeros do not matter.

There are six escapes and no others. C has about a dozen, and they do not travel: `\a` rings a
bell in Go, is a compile error in Java, and is the letter `a` in JavaScript. Here an unknown
escape is an error where it is written:

<!-- file docs/book/code/text/no-bell.oro.txt -->
```oro
use io

export fn main() {
    io.print_line("ding \a")
}
```

<!-- build go docs/book/code/text/no-bell.oro.txt -->
```
oro: docs/book/code/text/no-bell.oro.txt: line 4: \a is not an escape. The escapes are \" \\ \t \n \r and \u{H…} for any scalar value (docs/spec/string-literals.md §3)
```

And a literal ends on the line where it began:

<!-- file docs/book/code/text/no-raw.oro.txt -->
```oro
use io

export fn main() {
    io.print_line("line one
line two")
}
```

<!-- build go docs/book/code/text/no-raw.oro.txt -->
```
oro: docs/book/code/text/no-raw.oro.txt: line 4: a string literal may not contain a raw tab, newline or carriage return; write \t, \n or \r
```

The error is on line 4, where the mistake is. In a language that lets a literal run across
lines, a missing quote is reported hundreds of lines later, at the next quote it happens to
find.

## 8.4 Joining

`a ++ b` is the string `a` followed by the string `b`.

<!-- file docs/book/code/text/join.oro -->
```oro
use io

export fn main() {
    io.print_line("rail" ++ "road")
    io.print_line("road" ++ "rail")
    io.print_line(("a" ++ "b") ++ "c")
    io.print_line("a" ++ ("b" ++ "c"))
    io.print_line("" ++ "same" ++ "")
}
```

<!-- run go docs/book/code/text/join.oro -->
```
railroad
roadrail
abc
abc
same
```

Three facts are in those five lines.

- **Order matters**: `"rail" ++ "road"` is not `"road" ++ "rail"`.
- **Grouping does not**: `(a ++ b) ++ c` is `a ++ (b ++ c)`, so nobody writes the parentheses.
- **`""` changes nothing**, on either side.

An operation whose grouping does not matter, with a value that changes nothing, is called a
**monoid**. You have met several without the name:

| the things | the operation | the value that changes nothing | does order matter? |
|---|---|---|---|
| integers | `+` | 0 | no |
| integers | `*` | 1 | no |
| booleans | `&&` | `true` | no |
| booleans | `\|\|` | `false` | no |
| bit patterns | `\|` | 0 | no |
| strings | `++` | `""` | **yes** |

The name is worth having because of what it buys. If grouping does not matter, a long join can
be done in any grouping: left to right, right to left, or in halves on two processors at once,
and the answer is the same. Every fast algorithm that splits work in two leans on exactly this
law, and [chapter 23](tables.md) will use it.

Strings are the *plainest* monoid there is: joining obeys those laws and **no others**. With
numbers, 2 + 3 and 4 + 1 are the same number made two ways. With strings, two different lists
of characters never join to the same string. Mathematicians call this the *free* monoid, and
"free" means free of extra coincidences. That is the precise sense in which a string is "just
a sequence".

`++` is its own symbol, not `+`, because it is a different operation with different laws:

<!-- file docs/book/code/text/no-plus.oro -->
```oro
use io

export fn main() {
    io.print_line("rail" + "road")
}
```

<!-- build go docs/book/code/text/no-plus.oro -->
```
oro: main, line 4: in argument 1 of io.print_line: in argument 1 of `+`: a string literal is String, but Int is required here
```

In JavaScript `"1" + 2` is `"12"` and `"3" - 2` is `1`, and a great many bugs live in that
gap. Here `+` is for numbers, where order does not matter, and `++` is for strings, where it
does. Nothing is converted for you either:

<!-- file docs/book/code/text/no-mix.oro -->
```oro
use io

export fn main() {
    io.print_line("n = " ++ 5)
}
```

<!-- build go docs/book/code/text/no-mix.oro -->
```
oro: main, line 4: in argument 1 of io.print_line: in argument 2 of `++`: an integer literal is Int, but String is required here
```

5 is a number, and a number is not text.
Turning one into the other is a computation, and `decimal` is the function that does it:
`"n = " ++ decimal(5)` is `"n = 5"`. [§8.6](#a-number-as-text) writes one.

## 8.5 Building text with functions

Since strings are values and `++` is an operation, text is built the way numbers are: with
small functions.

<!-- file docs/book/code/text/build.oro -->
```oro
use io

fn bracket(s ∈ String) (String) { "[" ++ s ++ "]" }

fn twice(s ∈ String) (String) { s ++ s }

fn row(a ∈ String, b ∈ String) (String) { a ++ "\t" ++ b ++ "\n" }

export fn main() {
    io.print_line(bracket("x"))
    io.print_line(bracket(""))
    io.print_line(bracket(twice(twice("ab"))))
    io.print(row("name", "age") ++ row("Ada", "36") ++ row("Alan", "41"))
}
```

<!-- run go docs/book/code/text/build.oro -->
```
[x]
[]
[abababab]
name    age
Ada    36
Alan    41
```

`row` ends its text with `\n`, so three rows joined are three lines, and one `io.print` (the
one that adds no line break of its own) writes the table.

The oldest text-processing program is of this kind. Suetonius records that Julius Caesar wrote
to his friends with every letter replaced by the one three places further along the alphabet, D
for A, and that anyone who wanted the sense had to count back. A letter is a number ([§8.2](#a-character-is-a-number)), so
the cipher is arithmetic and `string_of`:

<!-- file docs/book/code/text/caesar.oro -->
```oro
use io

// A capital letter, three places on, round the alphabet.
fn caesar(c ∈ 65..90) (String) { string_of(65 + (c - 65 + 3) % 26) }

// And back: three places is twenty-three the other way.
fn back(c ∈ 65..90) (String) { string_of(65 + (c - 65 + 23) % 26) }

export fn main() {
    io.print_line(caesar(86) ++ caesar(69) ++ caesar(78) ++ caesar(73))
    io.print_line(back(89) ++ back(72) ++ back(81) ++ back(76))
    io.print_line(caesar(88) ++ caesar(89) ++ caesar(90))
}
```

<!-- run go docs/book/code/text/caesar.oro -->
```
YHQL
VENI
ABC
```

86, 69, 78, 73 are V, E, N, I. The `% 26` is what takes X, Y, Z round to A, B, C. The functions
take a letter's number and not a string because a program cannot yet walk along a string, which
[§8.8](#so-there-is-no-length-and-no-index-but-there-is) explains; [chapter 23](tables.md) does a whole message, as a table of bytes. As a cipher it kept
secrets from people who could not read at all, and Caesar's successor Augustus is said to have
used a shift of one.

A string never changes. `twice(s)` does not double `s`; it makes a new string and `s` is what
it was. There is no operation in the language that alters a string, so two parts of a program
that hold the same string can never surprise each other. (C's strings can be overwritten in
place, and Java made its strings unchangeable in 1995 for exactly this reason.)

## 8.6 A number, as text

`io.print_int(42)` printed `42`. Somebody turned the number forty-two into the two characters
`4` and `2`. Here is how, for a small number.

<!-- file docs/book/code/text/digits.oro -->
```oro
use io

fn digit(d ∈ 0..9) (String) { string_of(48 + d) }

fn two(n ∈ 0..99) (String) { digit(n / 10) ++ digit(n % 10) }

fn three(n ∈ 0..999) (String) { digit(n / 100) ++ two(n % 100) }

fn clock(h ∈ 0..23, m ∈ 0..59) (String) { two(h) ++ ":" ++ two(m) }

fn date(y ∈ 1000..9999, m ∈ 1..12, d ∈ 1..31) (String) {
    two(y / 100) ++ two(y % 100) ++ "-" ++ two(m) ++ "-" ++ two(d)
}

export fn main() {
    io.print_line(two(7))
    io.print_line(three(42))
    io.print_line(clock(7, 5))
    io.print_line(clock(23, 59))
    io.print_line(date(2026, 11, 16))
}
```

<!-- run go docs/book/code/text/digits.oro -->
```
07
042
07:05
23:59
2026-11-16
```

`two` is the whole idea. [Chapter 5](integers.md)'s division gives the tens (`n / 10`) and the remainder
gives the ones (`n % 10`); `digit` turns each into its character; `++` puts them side by side.
Positional notation, run backwards.

Every claim in those headers was proven. `two(h)` needs `h` in 0..99, and 0..23 is inside it.
`digit(n / 10)` needs a number in 0..9, and with `n` in 0..99 the quotient is. Try `two(100)`
and the program is refused: a three-digit number has no two-digit numeral.

A number of any size needs repetition: divide by ten until nothing is left. That is chapter
13's `loop`, and it is what the language's own `decimal(n)` does, for an integer of any size, and
`num.decimal` from [chapter 7](numbers.md), for a number with a point. With the second, formatting money is one
line:

<!-- file docs/book/code/text/price.oro -->
```oro
use io
use num

fn price(cents ∈ 0..10^9) (String) { "$" ++ num.decimal(cents * 0.01, 2) }

export fn main() {
    io.print_line(price(1250))
    io.print_line(price(5))
    io.print_line("total: " ++ price(1250 + 5))
}
```

<!-- run go docs/book/code/text/price.oro -->
```
$12.50
$0.05
total: $12.55
```

## 8.7 How machines store it, and why "length" has three answers

A string is a sequence of numbers up to about a million. A machine's memory is a sequence of
bytes, each 0 to 255. There are three common ways to fit one into the other, and they are
called **encodings**.

**UTF-32: four bytes per character.** Simple, and four times the size of ASCII text. Almost
nobody stores text this way.

**UTF-16: two bytes per character, usually.** When Unicode began it promised to need no more
than 65536 characters, so two bytes each would always do. Java (1995), JavaScript (1995) and
Windows all built their strings on that promise. Then Unicode outgrew it. The repair was to
take 2048 numbers out of the table, the hole, and use a *pair* of them to stand for each
character past 65535. Those are the **surrogates**. `🙂`, U+1F642, is the pair D83D DE42.

You have paid for this one yourself. A phone's text message holds 160 characters of a small
alphabet agreed in the 1980s. Put one character from outside it into the message, an emoji or a
curly quotation mark pasted from a document, and the whole message is sent in UTF-16 instead,
where it holds 70; a message that was one text becomes three.

**UTF-8: one to four bytes per character.** Designed by Ken Thompson and Rob Pike in 1992, on
a placemat in a New Jersey diner. ASCII characters are one byte, themselves, so every ASCII
file was already valid UTF-8. Everything else takes two, three or four bytes, each with its
high bit set:

```
 character number         bytes (x are the number's bits)
 0     to 0x7F            0xxxxxxx
 0x80  to 0x7FF           110xxxxx 10xxxxxx
 0x800 to 0xFFFF          1110xxxx 10xxxxxx 10xxxxxx
 0x10000 to 0x10FFFF      11110xxx 10xxxxxx 10xxxxxx 10xxxxxx
```

A byte beginning `10` is always the middle of a character and never the start, so a reader
dropped anywhere into a stream can find the next character boundary. Go, Rust and nearly the
whole internet use UTF-8.

You can see the three hosts disagree, by compiling one literal:

<!-- file docs/book/code/text/smile.oro -->
```oro
export fn smile() (String) { "caf\u{E9} \u{1F642}" }
```

<!-- gen go docs/book/code/text/smile.oro -->
```go
func TextSmile() string {
    return "caf\u00E9 \U0001F642"
}
```

<!-- gen browser docs/book/code/text/smile.oro -->
```js
export function textSmile() {
    return "caf\u00E9 \uD83D\uDE42";
}
```

<!-- gen windows docs/book/code/text/smile.oro -->
```llvm
@.str.0 = private unnamed_addr constant { i64, [11 x i8] } { i64 10, [11 x i8] c"caf\C3\A9 \F0\9F\99\82\00" }, align 8
```

One string, six characters, three spellings.

- **Go** writes the smile as one escape, `\U0001F642`, and stores it in UTF-8.
- **JavaScript** has no way to write a character past 65535, so the compiler wrote the
  surrogate pair, `\uD83D\uDE42`. In JavaScript's memory that smile is two units.
- **Windows** gets the bytes themselves: `C3 A9` is `é` in UTF-8, `F0 9F 99 82` is the smile,
  and the `i64 10` in front says ten bytes.

Now the table that opened this chapter explains itself. Ask each host for "the length":

| the string | Go's `len` | JavaScript's `.length` | characters |
|---|---|---|---|
| `abc` | 3 | 3 | 3 |
| `café` | 5 | 4 | 4 |
| `日本` | 6 | 2 | 2 |
| `🙂` | 4 | 2 | 1 |

Go counts **bytes of UTF-8**. JavaScript and Java count **units of UTF-16**. Neither counts
characters, and for the smile all three numbers differ. None of the hosts is wrong. They are
answering three different questions, each about its own storage, and all three call the answer
"length".

<!-- portable docs/book/code/text/smile.oro -->
```
portable to go, browser, java, windows
```

The program is portable anyway, because it never asked.

## 8.8 So there is no length and no index, but there is `==`

This language's rule ([chapter 5](integers.md) said it for integers) is that a program means one thing on
every target. "The length of a string" does not, so it is not in the language:

<!-- file docs/book/code/text/no-len.oro -->
```oro
export fn count(s ∈ String) (Int) { len(s) }
```

<!-- gen go docs/book/code/text/no-len.oro -->
```
oro: count, line 1: len(…) is a table's, and a String is text, the free monoid over Unicode scalars, not a table: its length and its indexing are not in the language: utf8_encode gives its bytes (docs/spec/strings.md)
```

Nor is "the character at position i", which has the same three answers:

<!-- file docs/book/code/text/no-index.oro -->
```oro
export fn first(s ∈ String) (Int) { s[0] }
```

<!-- gen go docs/book/code/text/no-index.oro -->
```
oro: first, line 1: an index is a table's, and a String is text, the free monoid over Unicode scalars, not a table: its length and its indexing are not in the language: utf8_encode gives its bytes (docs/spec/strings.md)
```

Equality is another matter. Two strings are equal when they hold the same characters in the
same order: the diagonal of [chapter 4](choice.md), for the free monoid of [§8.4](#joining). And that has one answer on
every host, because each host stores text in a way that never gives two different strings the
same form. UTF-8 and UTF-16 are both one-to-one: a character has exactly one encoding in each, so
two encodings are equal exactly when the strings are. Each host's own comparison is therefore
the language's:

<!-- file docs/book/code/text/equal.oro -->
```oro
export fn same(a ∈ String, b ∈ String) (Bool) { a == b }
```

<!-- gen go docs/book/code/text/equal.oro -->
```go
func TextSame(v0 string, v1 string) bool {
    return ((v0 == v1))
}
```

Go compares the bytes, JavaScript the UTF-16 units with `===`, the JVM with `equals` (its `==`
asks whether two strings are the same object, which equal strings need not be).

Be clear about how much that is. A program in this language can *produce* any text, and compare
two. It cannot yet *take text apart*: it cannot count, search or split a `String`. The message's
last words say where that work goes: "`utf8_encode` gives its bytes". Text that a program must examine
is handled as a table of bytes ([chapter 23](tables.md)), where length and position are plain integer
questions with one answer each, and it becomes a `String` at the end, by [§19.2](text-under.md#from-bytes-to-text-and-back)'s operations. The
repository's JSON reader and its word counter are written this way.

Why not simply count characters, the one count every host could agree on? It could be done,
and may be. But notice that even "character" is not what a person means by it:

<!-- file docs/book/code/text/looks.oro -->
```oro
use io

export fn main() {
    io.print_line("\u{E9}")
    io.print_line("e\u{301}")
    io.print_line("\u{1F1EB}\u{1F1F7}")
    io.print_line("\u{1F468}\u{200D}\u{1F469}\u{200D}\u{1F467}")
}
```

<!-- run go docs/book/code/text/looks.oro -->
```
é
é
🇫🇷
👨‍👩‍👧
```

- The first two lines look identical. The first is one character, U+00E9. The second is two:
  a plain `e`, then U+0301, "put an acute accent on the previous character". Two different
  strings, one appearance.
- The flag is two characters, the "regional indicators" F and R.
- The family is five: three people and two invisible joiners.

`==` says those two differ, because they are different sequences of characters:

<!-- file docs/book/code/text/accents.oro -->
```oro
use io

fn say(b ∈ Bool) (String) { if b { "equal" } else { "different" } }

export fn main() {
    io.print_line(say("caf\u{E9}" == "caf" ++ "\u{E9}"))
    io.print_line(say("caf\u{E9}" == "cafe\u{301}"))
}
```

<!-- run go docs/book/code/text/accents.oro -->
```
equal
different
```

That two of them *look* the same is a second relation, Unicode's canonical equivalence, which
needs its tables and a normalization first. It is a different question, and `==` does not
answer it on any host.

What a reader sees as one symbol is called a **grapheme**, and finding graphemes needs tables
that change with every Unicode release. So "how long is this text?" has at least four honest
answers (bytes, UTF-16 units, characters, graphemes) and a fifth if you mean width on screen.
A language that hands you one number and calls it `length` has picked for you, silently. That
was the table at the top of this chapter.

## What to remember

- **A string is a finite sequence of characters; a character is a Unicode number.** `String`
  is the set of them. A string never changes.
- **A literal is text in double quotes.** Six escapes: `\"`, `\\`, `\t`, `\n`, `\r`, and
  `\u{…}` for any character by number. A literal ends on its own line.
- **`string_of(n)`** is the one-character string for `n`, which must be proven a scalar value.
  The digit `d` is `string_of(48 + d)`.
- **`a ++ b` joins.** Grouping does not matter, `""` changes nothing, order matters. That is a
  monoid, and strings are the free one.
- **`+` is not `++`**, and a number is not converted to text for you.
- **Hosts store text differently**: Go in UTF-8 (bytes), Java and JavaScript in UTF-16 (units,
  with surrogate pairs), and "length" means a different thing on each.
- **So `len(s)` and `s[i]` on strings are not in the language.** Text a program must examine is
  handled as bytes and made a `String` at the end.
- **`==` on strings is**: the same characters in the same order, each host's own comparison,
  since every host's encoding is one-to-one. Two strings that only look alike are different.

## Exercises

1. Write `initials`, which takes the numbers of two capital letters and gives a text such as
   `A.T.`, and print it for 65 and 84.
2. Write `row`, a label and a count on one line, such as `apples: 12`. `decimal(n)` is the text of
   a whole number. Print two rows.
3. Print whether `"Zoë"` and `"Zoe"` are the same text, and whether `"a" ++ "b"` and `"ab"` are.

### Answers

<!-- file docs/book/code/text/ex-initials.oro -->
```oro
use io

fn initials(first ∈ 65..90, last ∈ 65..90) (String) {
    string_of(first) ++ "." ++ string_of(last) ++ "."
}

export fn main() {
    io.print_line(initials(65, 84))
}
```

<!-- run go docs/book/code/text/ex-initials.oro -->
```
A.T.
```

<!-- file docs/book/code/text/ex-row.oro -->
```oro
use io

fn row(label, count) { label ++ ": " ++ decimal(count) }

export fn main() {
    io.print_line(row("apples", 12))
    io.print_line(row("pears", 0))
}
```

<!-- run go docs/book/code/text/ex-row.oro -->
```
apples: 12
pears: 0
```

<!-- file docs/book/code/text/ex-same.oro -->
```oro
use io

fn word(b) { if b { "the same" } else { "different" } }

export fn main() {
    io.print_line(word("Zoë" == "Zoe"))
    io.print_line(word("a" ++ "b" == "ab"))
}
```

<!-- run go docs/book/code/text/ex-same.oro -->
```
different
the same
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#text). What other languages do about it is in [Coming from another language](languages.md#text).

Next: [chapter 22](loop.md), `loop`: doing a thing many times, and saying how it ends.
