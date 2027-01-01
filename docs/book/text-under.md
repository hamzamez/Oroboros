# 31. Text underneath

[Chapter 8](text.md) wrote text, joined it and compared it, and said that no program sees how a
machine stores it. This chapter is about the edges of that: which numbers are characters at all,
how bytes become text and text bytes, a property of text that the compiler can prove through a
join, and the strings that a host calls its own.

The examples are in [code/text/](code/text/). `go run docs/book/check.go docs/book/text-under.md`
re-runs every block.

## 31.1 Not every number is a character

`string_of` has a precondition: its argument must be a character's number.

<!-- file docs/book/code/text/no-any.oro -->
```oro
export fn any(n ∈ Int) (String) { string_of(n) }
```

<!-- gen go docs/book/code/text/no-any.oro -->
```
oro: any, line 1: string_of requires ((n >= 0 && n <= 55295) || (n >= 57344 && n <= 1114111)), which does not follow
```

There is no character number −5 and none at ten million; 1114111 is 0x10FFFF. With the
argument proven in range, the call is the host's own conversion and nothing checks anything at
run time:

<!-- file docs/book/code/text/letter.oro -->
```oro
export fn letter(i ∈ 0..25) (String) { string_of(97 + i) }
```

<!-- gen go docs/book/code/text/letter.oro -->
```go
func TextLetter(v0 int) string {
    return (string(rune((97 + v0))))
}
```

<!-- gen browser docs/book/code/text/letter.oro -->
```js
export function textLetter(v0) {
    return (String.fromCodePoint((97 + v0)));
}
```

Now the surprise. A range that looks fine is refused:

<!-- file docs/book/code/text/no-hole.oro -->
```oro
export fn wide(n ∈ 0..70000) (String) { string_of(n) }
```

<!-- gen go docs/book/code/text/no-hole.oro -->
```
oro: wide, line 1: string_of requires ((n >= 0 && n <= 55295) || (n >= 57344 && n <= 1114111)), which does not follow
  known: 0 <= n, n <= 70000
  false at: n = 55296
  run at n = 55296: false there
```

**There is a hole in the characters.** The 2048 numbers from 55296 to 57343 (0xD800 to 0xDFFF)
are not characters and never will be. Unicode's name for a number that *is* allowed is a
**scalar value**: 0 to 0x10FFFF, minus the hole. The compiler's messages use that name.

Step around the hole and the program compiles:

<!-- file docs/book/code/text/hole.oro -->
```oro
export fn wide(n ∈ 0..70000) (String) {
    case {
        n < 0xD800 -> string_of(n)
        n > 0xDFFF -> string_of(n)
        else -> "?"
    }
}
```

<!-- gen go docs/book/code/text/hole.oro -->
```go
func TextWide(v0 int) string {
    if (v0 < 55296) {
        return (string(rune(v0)))
    }
    if (v0 > 57343) {
        return (string(rune(v0)))
    }
    return "?"
}
```

Each arm's guard is the fact that arm needs ([chapter 5](integers.md): a condition is a fact).

The hole cannot be written in a literal either:

<!-- file docs/book/code/text/no-surrogate.oro.txt -->
```oro
use io

export fn main() {
    io.print_line("\u{D83D}\u{DE42}")
}
```

<!-- build go docs/book/code/text/no-surrogate.oro.txt -->
```
oro: docs/book/code/text/no-surrogate.oro.txt: line 4: \u{D83D} is a SURROGATE, which is not a scalar value — it exists only inside the UTF-16 encoding form, and a sequence containing one has no representation in UTF-8 at all (docs/spec/string-literals.md §1)
```

Why would a table of characters have 2048 numbers reserved for nothing? The message gives it
away: "the UTF-16 encoding form". The hole is a scar left by a storage format, and the next
section is about storage.

## 31.2 From bytes to text, and back

Text arrives from outside as bytes: a file, a network connection, a keyboard. Two operations
turn bytes into a `String`. Both take a list of numbers written `array { … }`, which is
[chapter 14](tables.md)'s subject; here it is only a way to write some bytes down.

<!-- file docs/book/code/text/bytes.oro -->
```oro
use io

export fn main() {
    io.print_line(utf8_decode(array { 0x41 }))
    io.print_line(utf8_decode(array { 0xC3, 0xA9 }))
    io.print_line(utf8_decode(array { 0xE6, 0x97, 0xA5 }))
    io.print_line(utf8_decode(array { 0xF0, 0x9F, 0x99, 0x82 }))
    io.print_line(utf8_decode(array { 0x63, 0x61, 0x66, 0xC3, 0xA9 }))
    io.print_line(ascii(array { 72, 105, 33 }, 0, 3))
}
```

<!-- run go docs/book/code/text/bytes.oro -->
```
A
é
日
🙂
café
Hi!
```

**`utf8_decode(bytes)`** is the string those bytes encode in UTF-8. One byte for `A`, two for
`é`, three for `日`, four for the smile: [§8.7](text.md#how-machines-store-it-and-why-length-has-three-answers)'s table, run forwards. Work the second one by
hand. C3 is `11000011` and A9 is `10101001`; the table's second row says keep the last five
bits of the first and the last six of the second: `00011` and `101001`, together `11101001`,
which is 0xE9, `é`.

Bytes do not say which encoding they are in, and a program that guesses can guess wrong. For
years, typing `Bush hid the facts` into Windows Notepad, saving the file and opening it again
showed nine Chinese characters. Nothing was corrupted. Asked to open a file with no label,
Notepad ran a statistical test for UTF-16, and those eighteen bytes of ASCII, read two at a time,
happen to pass it. Here nothing guesses: `utf8_decode` is told the bytes are UTF-8, and bytes
that are not are refused or tested for, below.

**`ascii(bytes, start, count)`** is for the simple case: `count` bytes from `start`, each
below 128, each its own character.

Not every sequence of bytes is text:

<!-- file docs/book/code/text/valid.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(utf8_valid(array { 0xE6, 0x97, 0xA5 })))
    io.print_int(bit(utf8_valid(array { 0xE6, 0x97 })))
    io.print_int(bit(utf8_valid(array { 0xA5 })))
    io.print_int(bit(utf8_valid(array { 0xC0, 0x80 })))
    io.print_int(bit(utf8_valid(array { 0xED, 0xA0, 0x80 })))
    io.print_int(bit(utf8_valid(array { 0xFF })))
}
```

<!-- run go docs/book/code/text/valid.oro -->
```
1
0
0
0
0
0
```

**`utf8_valid(bytes)`** says whether the bytes are well-formed UTF-8. Five ways to fail:

1. `E6 97 A5` is `日`. Valid.
2. `E6 97`: the first byte promised three and there are two. Cut off.
3. `A5` alone: a middle byte with no beginning.
4. `C0 80`: the two-byte pattern used to write the number 0, which fits in one byte. UTF-8
   allows only the shortest form, so that each character has exactly one encoding. (Without
   that rule a filter looking for the byte `/` could be dodged by writing `/` the long way.
   That was a real attack on web servers in 2000.)
5. `ED A0 80`: the three-byte pattern for 0xD800, the first number of the hole. Not a
   character, so not text.
6. `FF`: no UTF-8 sequence contains this byte at all.

`utf8_decode` requires valid bytes, as `string_of` requires a character's number. For the
literals above the compiler checked while compiling. For bytes read at run time, the program
tests `utf8_valid` first, and the test is the proof. So a `String` is always well-formed, on
every target, however it was made. Go's `string` does not promise that, and neither do
Java's or JavaScript's, which can hold half of a surrogate pair.

The other direction is **`utf8_encode(s)`**, a string's UTF-8 bytes:

<!-- file docs/book/code/text/back.oro -->
```oro
use io

fn yes(b ∈ Bool) (String) { if b { "T" } else { "F" } }

export fn main() {
    b = utf8_encode("café")
    io.print_int(len(b))
    io.print_int(b[3])
    io.print_int(b[4])
    io.print_line(yes(utf8_decode(b) == "café"))
}
```

<!-- run go docs/book/code/text/back.oro -->
```
5
195
169
T
```

Five bytes: `c`, `a`, `f`, and é's two, 0xC3 and 0xA9. The two names say the encoding, the
direction, and that they undo each other:

- `utf8_decode(utf8_encode(s)) == s` for every string `s`.
- `utf8_encode(utf8_decode(b)) == b` for every `b` with `utf8_valid(b)`.

The valid byte sequences and the strings are two descriptions of one thing: each sequence
reads as exactly one string, and each string writes as exactly one sequence. Mathematics
calls that an *isomorphism*. It respects joining as well, `utf8_encode(a ++ b)` being the
bytes of `a` followed by the bytes of `b`. So `len(utf8_encode(s))` is a length with one
answer on every host: the length *in UTF-8 bytes*, which names its encoding, where [§8.8](text.md#so-there-is-no-length-and-no-index-but-there-is)'s
"length" did not.

### Which string comes first

`order.compare_strings(s, t)`, from the library's `order` module, is −1 when `s` comes
first, 0 when they are equal, and 1 when `t` does. Characters are compared by their
Unicode number, the first one that differs decides, and a prefix comes first:

<!-- file docs/book/code/text/before.oro -->
```oro
use io
use order

export fn main() {
    io.print_int(order.compare_strings("apple", "apricot"))
    io.print_int(order.compare_strings("pear", "pea"))
    io.print_int(order.compare_strings("Zebra", "apple"))
    io.print_int(order.compare_strings("\u{FF61}", "\u{1F600}"))
    io.print_int(order.compare_strings("same", "sa" ++ "me"))
}
```

<!-- run go docs/book/code/text/before.oro -->
```
-1
1
-1
-1
0
```

<!-- run browser docs/book/code/text/before.oro -->
```
-1
1
-1
-1
0
```

`Zebra` comes before `apple` because `Z` is 90 and `a` is 97. That is the characters'
order, not a dictionary's, which depends on the language a reader speaks.

The fourth line is where the hosts disagree. ｡ is 65377 and 😀 is 128512, so ｡ comes first.
JavaScript's `<` and Java's `compareTo` say the opposite: they compare UTF-16 units, and 😀 is
stored as two units of which the first, 0xD83D, is below 0xFF61. UTF-8 does not have that
problem. A character's first byte grows with its number, and a longer encoding's first byte
is larger than any shorter one's. So comparing two strings' UTF-8 bytes in order *is*
comparing their characters, and that is what `compare_strings` means:
`order.compare(utf8_encode(s), utf8_encode(t))`, the order on tables of [chapter 14](tables.md). Each
host computes that meaning its fastest correct way. Go compares its bytes directly, since
its strings already are UTF-8. On JavaScript and Java a short correction is applied to their
own comparison where a pair of units is met.

## 31.3 A property that survives joining

One more operation, and it is here for what it teaches about proofs.

In 1972 the C language decided how to mark the end of a string: put a byte 0 after the last
character. No length is stored; you find the end by walking until you meet the zero. The
operating systems that followed, Unix and Windows both, took their strings in that form, and
still do. It has a consequence: **a string that contains character number 0 cannot be handed
to them**, because they will stop reading at it. A file name `report` + (number 0) + `.txt`
passes a check that it "ends in .txt" and then opens the file `report`. That exact trick has
broken security checks in real systems for decades.

The same decision has a second consequence, the more famous one: since nothing stores how long a
C string is, nothing stops a program writing past the end of the space set aside for one. On 2
November 1988 a graduate student's program used exactly that, in a network service that read a
line of text into 512 bytes without counting, to copy itself from machine to machine; within a
day it had stopped about a tenth of the computers then on the internet. That was the Morris worm,
the first of a kind that has not ended. [Chapter 14](tables.md) is about why a read or a write past the end
does not compile here.

Character 0 is a legitimate character here (U+0000), so a `String` may contain it. The
predicate **`nulfree(s)`** says it does not:

<!-- file docs/book/code/text/zero-char.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(nulfree("report.txt")))
    io.print_int(bit(nulfree("report\u{0}.txt")))
    io.print_int(bit(nulfree("")))
}
```

<!-- run go docs/book/code/text/zero-char.oro -->
```
1
0
1
```

A function that will pass its argument to the operating system says so in its header, with
[chapter 5](integers.md)'s `where`:

<!-- file docs/book/code/text/cname.oro -->
```oro
fn open_name(s ∈ String) (String) where nulfree(s) { s }

export fn fixed() (String) { open_name("report" ++ ".txt") }

export fn checked(s ∈ String) (String) {
    if nulfree(s) { open_name(s ++ ".txt") } else { "" }
}
```

<!-- gen go docs/book/code/text/cname.oro -->
```go
func TextChecked(v0 string) string {
    if ((strings.IndexByte(v0, 0) < 0)) {
        return (v0 + ".txt")
    }
    return ""
}

func TextFixed() string {
    return "report.txt"
}
```

Both calls were proven, and look at what the second proof needed. `checked` tested `s`. It
then passed `s ++ ".txt"`, a *different* string that was never tested, and the compiler
accepted it. It knew three things: `s` has no zero (the test), `".txt"` has no zero (it can
see the literal), and

> **`nulfree(a ++ b)` is exactly `nulfree(a) && nulfree(b)`.**

A joined string has a zero in it only if one of the pieces did. So the property follows the
structure of the string: check the pieces once, and every string built from them by `++` is
known good without looking at it again. One scan in the emitted Go, not two.

This is the same idea as [chapter 28](bits.md)'s "the machine may wrap early". There, taking a remainder
commuted with `+` and `*`. Here, "has no zero" commutes with `++`, turning it into `&&`. A
function that turns one monoid's operation into another's is called a **homomorphism**, and it
is the most useful shape a property can have: it can be computed piece by piece. Length would
be another (the length of `a ++ b` is the sum of the lengths, `++` into `+`), if it were
defined.

The proof cannot be faked:

<!-- file docs/book/code/text/no-cname.oro -->
```oro
fn open_name(s ∈ String) (String) where nulfree(s) { s }

export fn hidden() (String) { open_name("report\u{0}.txt") }
```

<!-- gen go docs/book/code/text/no-cname.oro -->
```
oro: hidden, line 3: open_name's `where` is false at a call: open_name requires nulfree("report\u{0}.txt"), which does not hold
```

and a string nobody tested is not assumed good:

<!-- file docs/book/code/text/no-unknown.oro -->
```oro
fn open_name(s ∈ String) (String) where nulfree(s) { s }

export fn unknown(s ∈ String) (String) { open_name(s) }
```

<!-- gen go docs/book/code/text/no-unknown.oro -->
```
oro: unknown, line 3: open_name requires nulfree(s), which does not follow here
```

There is a second homomorphism of the same kind, and you can already write it. **`s != ""`** says `s`
has at least one character, and

> **`a ++ b != ""` is exactly `a != "" || b != ""`.**

A joined string is empty only if both pieces are. `nulfree` turns `++` into `&&`, and `!= ""`
turns it into `||`. Both look at each character and ask one question of it: "is it 0?" for
`nulfree`, and "is it a character at all?", always yes, for `!= ""`. A homomorphism from
strings into true and false is fixed by which characters it says yes to, so these two are the
same idea with different answers.

[Chapter 45](c.md) needs both at once. Some C functions take a list of strings, each followed by its own
0, the list ending where two 0s meet. A piece of that list may not hold a 0, which would split it,
and may not be empty, which would end the list early:

<!-- file docs/book/code/text/no-empty.oro -->
```oro
fn part(s ∈ String) (String) where nulfree(s) && s != "" { s ++ "/" }

export fn blank() (String) { part("") }
```

<!-- gen go docs/book/code/text/no-empty.oro -->
```
oro: blank, line 3: part's `where` is false at a call: part requires s != "", which is false, with s = ""
```

A piece built from a non-empty one, or read from a table whose every entry is non-empty, is
proven so whichever entry is read:

<!-- file docs/book/code/text/nonempty.oro -->
```oro
use io

fn part(s ∈ String) (String) where nulfree(s) && s != "" { s ++ "/" }

fn path(i ∈ 0..2) (String) {
    names = array { "usr", "local", "bin" }
    part(names[i])
}

export fn main() {
    io.print_line(part("" ++ "home") ++ path(0) ++ path(2))
}
```

<!-- run go docs/book/code/text/nonempty.oro -->
```
home/usr/bin/
```

`"" ++ "home"` is non-empty because one side is. `names[i]` is non-empty for every `i` because
each of the three entries is, so the compiler checks the table's entries rather than knowing `i`.

## 31.4 The host's own strings

[Chapter 23](modules.md) said a target can supply modules. Go's standard library is full of string
functions, and a program for Go may use them:

<!-- file docs/book/code/text/host.oro -->
```oro
use io
use go
use go/strings

export fn main() {
    io.print_line(strings.ToUpper("stra\u{DF}e caf\u{E9}"))
    io.print_int(strings.Count("banana", "an"))
    io.print_int(strings.Index("chicken", "ken"))
    io.print_line(go.text(strings.Repeat("ab", 3)) ++ "!")
}
```

<!-- run go docs/book/code/text/host.oro -->
```
STRAßE CAFÉ
2
4
ababab!
```

Here is counting and searching, and it is honest about what it is: `strings.Index` returns
Go's answer, a position in bytes, and the program that calls it runs on Go only.

<!-- portable docs/book/code/text/host.oro -->
```
portable to go — not browser, java, windows
```

The last line of `main` shows the one piece of care this needs. A Go `string` is any sequence
of bytes, valid text or not, so it is a different set from `String`, a bigger one. A `String`
may go wherever Go wants a string (every text is bytes). The other way needs a step:

<!-- file docs/book/code/text/no-host.oro -->
```oro
use io
use go/strings

export fn main() {
    io.print_line(strings.Repeat("ab", 3) ++ "!")
}
```

<!-- build go docs/book/code/text/no-host.oro -->
```
oro: main, line 5: in argument 1 of `++`: `go/strings`.Repeat("ab", 3) is the host's go.bytestring, but String is required here: go.text(…) is a host's text as one
```

`strings.Repeat` hands back whatever bytes it was given, repeated, so its result is typed as
Go's string, `go.bytestring`. **`go.text`** brings it into `String`: it checks the bytes, and
replaces anything that is not well-formed UTF-8 with the character U+FFFD, `�`, which Unicode
reserves for "something unreadable was here". It never fails. `strings.ToUpper` needed no such
step, because Go's source shows it always produces valid text, and its declaration says so.

JavaScript's strings are bigger than `String` too, in a way of their own. They are made of 16-bit
units, and a character such as `😀` takes two of them ([§8.7](text.md#how-machines-store-it-and-why-length-has-three-answers)). JavaScript's `slice` counts in
units, so it may cut between the two and leave half a character:

<!-- file docs/book/code/text/half.oro -->
```oro
use io
use js
use js/String

export fn main() {
    s = String.slice("\u{1F600}!", 0, 1)
    io.print_line(if js.valid(s) { "a text" } else { "no text" })
    io.print_line(js.text(s) ++ js.text(String.toUpperCase("abc")))
}
```

<!-- run browser docs/book/code/text/half.oro -->
```
no text
�ABC
```

Half a character is a JavaScript string and no text. So the browser's set has a name of its own,
`js.DOMString`, which is what the web's standards call it, and **`js.text`** brings one into
`String`: a half that stands alone becomes U+FFFD, as with `go.text`. `js.valid` asks first
whether anything would be replaced. What a page answers, the `value` of a box or the name of a
key, is a `js.DOMString`.

### Comparing needs no step

Joining a host's string to a `String` needs `go.text` or `js.text`, because what comes out must be
a text. Comparing does not. Every `String` is one of the host's strings, so **a `String` and a
host's string are compared as two of the host's**, and `==` is written between them as it stands:

<!-- file docs/book/code/text/same.oro -->
```oro
use io
use go
use go/strings

export fn main() {
    twice = strings.Repeat("ab", 2)
    io.print_line(if twice == "abab" { "the same" } else { "another" })
    io.print_line(if "abab" == twice { "the same" } else { "another" })
    io.print_line(go.text(twice) ++ "!")
}
```

<!-- run go docs/book/code/text/same.oro -->
```
the same
the same
abab!
```

It is more than a convenience. Converting first can change the answer. Take the half character
again, and ask whether it is the character U+FFFD:

<!-- file docs/book/code/text/half-equal.oro -->
```oro
use io
use js
use js/String

export fn main() {
    half = String.slice("\u{1F600}!", 0, 1)
    io.print_line(if half == "\u{FFFD}" { "equal" } else { "not equal" })
    io.print_line(if js.text(half) == "\u{FFFD}" { "equal" } else { "not equal" })
}
```

<!-- run browser docs/book/code/text/half-equal.oro -->
```
not equal
equal
```

The first line is the truth: half a `😀` is not `�`. The second compares what `js.text` made of
it, and `js.text` makes `�` of anything unreadable, so it says "equal" of two strings that differ.
Compare first and convert when a text is needed.

What is compared must still be one kind of thing. A host's string and a number are refused as
[chapter 4](choice.md)'s `true == 1` was, and so are two of a host's sets that have no value in common.

[Chapter 42](targets.md) is about writing those declarations.

## What to remember

- **The numbers that are characters are the scalar values**: 0 to 0x10FFFF, except the hole
  0xD800 to 0xDFFF.
- **`utf8_decode(bytes)` and `ascii(bytes, start, count)`** make a `String` from bytes;
  `utf8_valid(bytes)` says whether bytes are well-formed. A `String` is always well-formed.
- **`utf8_encode(s)`** is a string's UTF-8 bytes, and `utf8_decode` undoes it: the two are an
  isomorphism between strings and valid byte sequences.
- **`order.compare_strings(s, t)`** orders strings by their characters' numbers, the first
  difference deciding and a prefix first: the order of their UTF-8 bytes, the same on every
  host, where JavaScript's and Java's own comparisons are not.
- **`nulfree(s)`** says `s` has no character 0, and `nulfree(a ++ b)` is `nulfree(a) &&
  nulfree(b)`: a property proven piece by piece. **`s != ""`** says it has a character, and
  `a ++ b != ""` is `a != "" || b != ""`.
- **A host's string is the host's** (`go.bytestring`, `js.DOMString`); `go.text` and `js.text` bring one into `String`.
  `==` between a `String` and a host's string needs neither.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#text).

Next: [chapter 11](data.md), Tuples and variants. Two values at once, and one value out of several
kinds.
