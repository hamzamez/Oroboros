# 30. A second program: counting words

[Chapter 29](whole.md) read a ledger: bytes in, arithmetic, three lines out, and seven cells
of state. This chapter reads a program of the other common kind, one that *collects*. It keeps a
map that grows with its input, sorts what it gathered, and reports the top of the list. It is
63 lines, it introduces nothing, and it is the best-known small program in the literature of
programming, because of an argument three famous people had about it in 1986.

## The argument

Jon Bentley wrote a column in the *Communications of the ACM* called "Programming Pearls". In
1986 he invited Donald Knuth, who had just invented what he called *literate programming* (a
program written as an essay, to be read by people), to demonstrate it on a small problem:

> Given a text file and an integer k, print the k most common words in the file (and the number
> of their occurrences) in decreasing frequency.

Knuth's answer filled the column. It was eight pages of Pascal woven with commentary, and at its
heart was a data structure made for the occasion, a trie whose nodes were packed into one array
by a trick borrowed from a typesetting program. It was, as everything Knuth writes is, correct
and beautiful.

Bentley then asked Doug McIlroy, the man who had put pipes into Unix, to review it. McIlroy
praised the craftsmanship, compared the program to a Fabergé egg, and ended his review with six
lines:

```bash
tr -cs A-Za-z '\n' |
tr A-Z a-z |
sort |
uniq -c |
sort -rn |
sed ${1}q
```

Turn everything that is not a letter into a line break. Make capitals small. Sort the words.
Count each run of equal lines. Sort the counts, largest first. Print the first k. Each stage was
a program that already existed, and the whole thing, as McIlroy noted, was written on the spot
and worked the first time.

Programmers have argued ever since about who won. Knuth had been asked to show a way of writing
programs, not to solve the problem cheaply.
McIlroy's point was not really about brevity: it was that the parts were *reusable* and Knuth's
trie was not. Both of them were right about something that matters.

This chapter's program takes a third road, the one most programmers would take today: a map
from each word to its count. Knuth did not have one to hand in Pascal, and it is what his trie
was standing in for. McIlroy's `sort | uniq -c` is the same computation done without one.

`go run docs/book/check.go docs/book/words.md` re-runs every block. The program is in
[code/words/](code/words/), adapted from `examples/map/words.oro`. Checked 2026-12-23.

---

## 30.1 Running it

The text is the first sentence of *A Tale of Two Cities*, which is 119 words long and says
"it was the" ten times:

```
It was the best of times, it was the worst of times, it was the age of wisdom, it was the
age of foolishness, it was the epoch of belief, it was the epoch of incredulity, …
```

<!-- file docs/book/code/words/tale.oro -->
```oro
use words

export fn main() {
    words.run("docs/book/code/words/tale.txt")
}
```

<!-- run go docs/book/code/words/tale.oro -->
```
14	the
12	of
11	was
10	it
4	we
2	age
2	all
2	before
2	direct
2	epoch
58 distinct words
```

Fourteen `the`s: ten in "it was the", and four more near the end. Below the top five, many
words occur twice, and the report shows the first five of them in alphabetical order, which
[§30.5](#the-report) arranges on purpose. The same on a Windows executable, where the map is this language's own
table and not the host's:

<!-- run windows docs/book/code/words/tale.oro -->
```
14	the
12	of
11	was
10	it
4	we
2	age
2	all
2	before
2	direct
2	epoch
58 distinct words
```

<!-- portable docs/book/code/words/tale.oro -->
```
portable to go, java, windows — not browser
```

Not the browser, for the reason the ledger gave: a page has no files to read. Everything after
the file is read would run there.

---

## 30.2 What a word is

<!-- part docs/book/code/words/words.oro -->
```oro
fn letter?(c) { c >= 65 && c <= 90 || c >= 97 && c <= 122 }

// a capital as its small letter, and a byte that is not ASCII as a space
fn fold(c) { if c >= 65 && c <= 90 { c + 32 } else if c < 128 { c } else { 32 } }
```

McIlroy's first two commands, as two functions on a byte. **`letter?`** is `A-Za-z`: 65 to 90
are the capitals and 97 to 122 the small letters ([chapter 10](text.md)). **`fold`** is
`tr A-Z a-z`: a capital plus 32 is its small letter, because ASCII's designers put the two
alphabets exactly 32 apart so that one bit would tell them apart.

`fold`'s third arm is not about letters. A file may hold any bytes, and a byte of 128 or more is
part of some character outside ASCII (an accented letter, a curly quotation mark). The program
makes those spaces. That is a decision about what the program *means*: a word here is a run of
unaccented Latin letters, so "café" counts as "caf". A sentence saying so belongs in the
comment at the top of the file, and it is there. It is also, as the next section shows, a proof.

Neither function has a header. They are four lines used in one place each, their arguments are
bytes because of where they are called, and the compiler works out the rest
([chapter 3](def.md)).

## 30.3 Where a word ends

<!-- part docs/book/code/words/words.oro -->
```oro
// the position just past the word that starts at i
fn word_end(src, i) {
    loop j = i + 1 {
        j >= len(src) -> j
        letter?(src[j]) -> again(j + 1)
        else -> j
    }
}
```

One loop variable and three arms ([chapter 13](loop.md)). Start one past the word's first
letter. If the file has ended, the word ends here. If this byte is a letter, look at the next.
Otherwise the word ends here.

The first arm is the proof that `src[j]` is a position ([chapter 14](tables.md)): the read
is in an arm reached only when `j < len(src)` is true. A position has two ends, and the other one,
`0 <= j`, is written nowhere. The function has no header, so it is checked where it is called
([chapter 3](def.md)), and there `i` is a position that the caller has just read. `j` starts above
it and only goes up. No line of this function is there for the compiler: the test is the one the
problem needs.

## 30.4 Counting

<!-- part docs/book/code/words/words.oro -->
```oro
fn count(src) {
    n = len(src)
    low = alloc(array { fold(src[i]) : i ∈ 0..n-1 })
    var m := map(wmax)
    loop i = 0 {
        i >= n || len(m) >= wmax -> ()
        letter?(src[i]) -> {
            e = word_end(src, i)
            w = ascii(low, i, e - i)
            m[w] := (case m[w] { 'some(k) -> k; 'none -> 0 }) + 1
            again(e)
        }
        else -> again(i + 1)
    }
    m
}
```

This is the program. Four things are worth a slow look.

**`low` is the whole file, folded**, as a table by a rule stored once with `alloc`
([chapter 14](tables.md) [§14.5](tables.md#a-rule-takes-no-memory)). It is stored because `ascii` below needs real bytes to make
text from, and it is folded in one pass so that the words cut from it are already in small
letters.

**`var m := map(wmax)`** is a map with room for 2²⁰ keys ([chapter 16](maps.md)). The loop
fills it, and its last line, `m`, hands it out frozen: after `count` returns nobody can add a
word to it ([chapter 15](state.md) [§15.4](state.md#freezing)).

**`w = ascii(low, i, e - i)`** makes the text of one word: `e - i` bytes of `low` starting at
`i` ([chapter 10](text.md) [§10.10](text.md#from-bytes-to-text-and-back)). `ascii` demands that every byte it is given be below
128, since that is what makes a byte a character by itself. `low`'s elements are `fold`'s
results, and `fold` never gives 128 or more: its third arm is what the proof rests on. Take the
folding away and cut the word from the raw file instead:

<!-- gen go docs/book/code/words/no-fold.oro -->
```
oro: count, line 36: argument 1 of ascii is in Array(0..127), which is not proven here
  known: 0 <= i, i <= 16777215
  false at: i = 0
```

A file's bytes run to 255, and `ascii` will not have them. The decision that "café" is "caf" and the
proof that the text is well formed are the same line.

**`m[w] := (case m[w] { 'some(k) -> k; 'none -> 0 }) + 1`** is the count. A lookup may miss, so
it answers `'some(k)` or `'none`, and the `case` says a word not yet seen has been seen 0 times.
Then one more than that is stored. In Python this line is `m[w] = m.get(w, 0) + 1`, and the
`0` is in the same place for the same reason.

And the guard at the top. `i >= n` ends the loop when the file does. **`len(m) >= wmax` ends it
when the map is full**, and that half is what makes the store legal. Leave it out:

<!-- gen go docs/book/code/words/no-room.oro -->
```
oro: count, line 37: a map's capacity requires len(m) < 1048576, which does not follow
```

A map of capacity 2²⁰ may be stored into only where it is known to hold fewer than 2²⁰ keys
([chapter 16](maps.md) [§16.2](maps.md#the-capacity-is-a-promise)). With the guard, the program's behaviour on a text of more than a million
different words is written down: it stops counting. Without it there would have to be another
answer, and the languages that give one silently give "use more memory until there is none".

Is stopping the right answer? For a tool that reports the ten commonest words, a million
distinct words is more than any natural text has (all of Shakespeare has about thirty
thousand), so the limit will not be met by accident, and a file built to meet it gets a report
about its first million words. A program for a different job would print a warning there. The
point is that the place exists, and the program had to say something at it.

## 30.5 The report

<!-- part docs/book/code/words/words.oro -->
```oro
fn report(m) {
    ks = keys(m)
    n = len(ks)
    ns = alloc(array { case m[ks[i]] { 'some(k) -> k; 'none -> 0 } : i ∈ 0..n-1 })
    ord = sort.by(array { i : i ∈ 0..n-1 }, fn(i, j) { ns[j] - ns[i] })
    loop i = 0 {
        i >= n || i >= top -> ()
        else -> { io.print_line(decimal(ns[ord[i]]) ++ "\t" ++ ks[ord[i]]); again(i + 1) }
    }
    io.print_line(decimal(n) ++ " distinct words")
}
```

McIlroy's last three commands. The map has the counts; the report wants them in order of count,
and a map has no order of count. So:

- **`ks = keys(m)`** is every word, in ascending order: alphabetical, since text is ordered by
  its characters ([chapter 16](maps.md) [§16.1](maps.md#a-table-with-keys-you-choose), [chapter 10](text.md)).
- **`ns`** is the count of each, in the same positions, looked up once and stored.
- **`ord`** is the positions 0, 1, …, n − 1, *sorted by count, largest first*. `sort.by(t, c)`
  sorts `t` by the comparison `c`, which answers a negative number when its first argument
  should come first ([chapter 15](state.md) [§15.6](state.md#lending-a-buffer)); `ns[j] - ns[i]` is negative exactly when
  `i`'s count is the larger.

The words themselves are never moved. What is sorted is a table of *positions*, and the loop
then prints `ns[ord[i]]` and `ks[ord[i]]`. Sorting an index and leaving the data where it lies
is what a database does, for the same reason: the rows are big and the positions are small.

Now the tie. `age`, `all`, `before`, `direct` and `epoch` all occur twice. Why do they come out
alphabetically? Nothing in the comparison mentions the alphabet. The answer is two facts met in
earlier chapters. `keys` gave the words in alphabetical order to begin with. And `sort.by` is
**stable**: elements the comparison calls equal stay in the order they arrived in. So equal
counts keep the alphabet. A sort that is not stable (Go's own `slices.SortFunc` is not) would
print those five in an order that could change with the size of the table, and the three targets
would print three different reports. One program, one answer is the reason the language has a
sort of its own.

The loop's guard, `i >= n || i >= top`, stops at ten or at the end of a short list, and both
halves are needed for `ord[i]` to be a position.

## 30.6 The world

<!-- part docs/book/code/words/words.oro -->
```oro
pub fn run(path ∈ String) {
    case os.ReadFile(path) {
        result.'ok(src) ->
            if len(src) > cap_in { io.print_line("words: file is larger than this tool accepts") } else { report(count(src)) }
        result.'err(k) -> io.print_line("words: cannot read that file")
    }
}
```

The only public name, and the only place the outside world gets in. `os.ReadFile` answers with a
result ([chapter 17](failures.md)), the `case` answers for both, and a file too large is
turned away in a sentence. `cap_in`, 2²⁴ bytes, is not politeness. It is what lets every
position and every count in the program fit a machine word on every target: sixteen million
bytes cannot hold more than sixteen million words.

## 30.7 What was proven

<!-- intervals go docs/book/code/words/tale.oro -->
```
  main                      22/22  ops  8/8 loops
tale.oro                  22/22  ops (100.0%)  loops 8/8 terminate
```

Twenty-one integer operations, every one proven inside the word, with no check at run time.
Every table read and every store proven inside its table. Every map store proven to have room.
Every byte handed to `ascii` proven to be ASCII.

And eight loops of eight proven to stop. Two of them are worth a second look. `count`'s loop goes
on from `e`, the end of the word, so that it makes progress depends on `word_end` answering
something larger than `i`. It does, always: it starts at `i + 1` and only goes up. The compiler
puts `word_end`'s loop where it is called, sees both, and finds that on its own, with no header
on `word_end` to say it. The other is inside `sort.by`, which sorts runs of one, then of two, of four, and so
on. A width that doubles passes any length in the end, because it starts at 1: doubling 0 would go
nowhere, and the compiler reads that 1.

## 30.8 Three programs

| | Knuth, 1986 | McIlroy, 1986 | this chapter |
|---|---|---|---|
| length | eight printed pages | 6 lines | 63 lines |
| holds the words in | a trie packed into an array, hand-built | a sorted file | a map |
| finds the top k by | a sort written for the purpose | `sort -rn` | the library's stable sort |
| reusable parts | none, said McIlroy | all six | `count` and `report`, and the map and sort they stand on |
| what is proven of it | nothing, formally | nothing | every index, every overflow, the map's room, the text's encoding |

McIlroy's pipeline is still the shortest, and for a question asked once at a terminal it is
still the right answer. What the comparison shows is how much of Knuth's eight pages was
machinery that a language now supplies: the trie became `map`, his sorting became `sort.by`,
and his careful treatment of where each word ends became a loop of three arms. What his
program had that the pipeline did not, a single artefact that runs anywhere with nothing
installed, this one has too. And it has one thing neither had: when it compiles, the claims in
the last section are true of every file anyone will ever give it.

---

## What to remember

- **A program that collects has three parts**: gather into a map, order what was gathered,
  report the top.
- **Decide what a word is, and say it once.** Here the folding function is the definition, and
  it is also the proof that the text is well formed.
- **A map store needs room, and the guard that gives it room is the program's answer to "what
  if there are too many?"**
- **Sort positions, not data.** A table of indices sorted by a comparison that reads another
  table leaves the data where it is.
- **A stable sort after an ordered listing gives ties a defined order**, the same on every
  target.
- **Read the loop count.** An unproven loop is not a wrong loop; it is one whose reason you
  hold and have not written down.

## Not built yet, and the decisions

What this program had to work around, each named in its own chapter: there is no way to walk a
string, so the text is handled as bytes and words are made with `ascii`
([chapter 10](text.md)); a map does not grow, so its capacity is chosen at the start
([chapter 16](maps.md)); and words with letters outside ASCII are cut at them, because the rest
of Unicode's tables (which characters are letters, how they fold) are the host's and not the
language's.

The decisions the program leans on: a map keyed by text
([ADR 0189](../decisions/0189-a-table-is-represented-position-by-position.md)) with a capacity
that is a claim ([0121](../decisions/0121-a-maps-capacity-is-a-claim-on-its-len.md)); the
language's own stable sort
([0173](../decisions/0173-a-sort-by-a-comparator-is-the-languages-and-stable.md)); text from
ASCII bytes ([0095](../decisions/0095-text-from-ascii-is-the-inclusion-and-rendering-is-integers-at-every-sort.md));
a rule stored where the author says
([0115](../decisions/0115-a-rule-at-an-exports-boundary-is-its-extension.md)).

---

A third program is too large for a chapter and has a tutorial of its own:
**[Windows programming in Oroboros](https://hamzamez.github.io/tinyretropad/)** reads a whole text editor, a window with menus,
dialogs, files and printing, 1,091 lines in twelve lessons. It picks up where
[chapter 27](c.md) stops.

This is the last chapter. The idea under all of them is small enough to say in a breath.
*Write what you mean: an integer, a set, a table, a failure. Let the compiler turn it into
what the host already does well. And have it prove, before the program exists, that the two
agree.*
