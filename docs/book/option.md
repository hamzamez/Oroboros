# 12. Something or nothing, and patterns

[Chapter 11](data.md) made a value that is one of several cases. The most useful variant of all has
two: something, or nothing. This chapter is about it, about the patterns that take any value
apart, and about why tuples and variants are called products and sums.

The examples are in [code/data/](code/data/) and [code/loop/](code/loop/).
`go run docs/book/check.go docs/book/option.md` re-runs every block.

## 12.1 Something or nothing

The most useful variant has two cases, and almost every program needs it. Is this character a
digit, and if so which?

<!-- file docs/book/code/data/maybe.oro -->
```oro
use io

set Maybe(T) = 'just(T) ∪ 'nothing

fn digit_of(c ∈ 0..127) { if c >= 48 && c <= 57 { 'just(c - 48) } else { 'nothing } }

fn show(m) {
    case m {
        'just(d) -> io.print_int(d)
        'nothing -> io.print_line("not a digit")
    }
}

export fn main() {
    show(digit_of(55))
    show(digit_of(65))
    show(digit_of(48))
}
```

<!-- run go docs/book/code/data/maybe.oro -->
```
7
not a digit
0
```

Character 55 is `7` ([chapter 8](text.md): the digit `d` is 48 + d). Character 65 is `A`. Character 48
is `0`, and that third line is the reason this section exists. The digit zero and "not a
digit" are different answers. A function that returned a bare integer would have to pick some
number to mean "no", and whichever it picks (0, −1, 999) is a number some caller will
eventually mistake for an answer.

**`Maybe(T)`** has a parameter: `T` stands for whatever set the `'just` case carries. It is
one declaration for "an integer or nothing", "a string or nothing", and so on. (A set with a
parameter is a function from sets to sets; [chapter 19](def.md)'s "a definition is an abbreviation"
covers it.)

Most languages answer this question with a special value that every reference may secretly
be: `null`, `nil`, `None`. Its inventor, Tony Hoare, put it into ALGOL W in 1965 "because it
was so easy to implement", and in 2009 called it his billion-dollar mistake. The trouble is
not that absence exists. It is that with `null`, *every* value might be absent and nothing in
the program says which ones, so every use is a possible crash. With `Maybe`, only the values
declared so can be absent, and the only way to reach the inside is a `case` that has a
`'nothing` arm. Forgetting to check is not a bug you find in production. It does not compile.

The cousin of `null` is the *magic value*: an ordinary value that a program agrees to read as
"none". A security researcher in California ordered the licence plate `NULL` in 2016, half hoping
that a plate reader's database would lose his tickets. It did the opposite. The system that
collected unpaid fines stored a ticket whose plate could not be read as the text "NULL", so every
such ticket in the state became his, and he was billed for twelve thousand dollars of other
people's parking. People whose surname is Null report forms that will not accept it. Wherever one
value of a set is given a second meaning, some real member of the set turns out to have that
value. A `'none` is not a string and not a plate; it is a different case, and nothing can be
mistaken for it.

You do not have to declare this one. The language has it ready-made as **`'some(v)`** and
**`'none`**:

<!-- file docs/book/code/data/option.oro -->
```oro
export fn or_zero(n ∈ 0..9) (Int) {
    found = if n > 4 { 'some(n) } else { 'none }
    case found { 'some(v) -> v; 'none -> 0 }
}
```

<!-- gen go docs/book/code/data/option.oro -->
```go
func DataOrZero(v0 int) int {
    if (v0 > 4) {
        return v0
    }
    return 0
}
```

Two values of a variant are equal when they have the same tag and, where the tag carries a value,
equal values: `'none == 'none`, `'some(5) == 'some(5)`, and `'some(5)` is neither `'some(6)` nor
`'none`. The tag is compared first, so a payload is compared only when there is one on both sides:

<!-- file docs/book/code/data/five.oro -->
```oro
export fn five(n ∈ 0..9) (Bool) {
    found = if n > 4 { 'some(n) } else { 'none }
    found == 'some(5)
}
```

<!-- gen go docs/book/code/data/five.oro -->
```go
func DataFive(v0 int) bool {
    return ((v0 > 4) && (v0 == 5))
}
```

No tag is left. `found` was made by `if n > 4`, so "the tag is `'some`'s" is that test, and the
payload where it is `'some` is `n` itself: the comparison is `n > 4 && n == 5`. A variant whose tag
depends on the run is taken apart inside the choice that made it; [§29.2](becomes.md#what-a-variant-becomes) looks at it squarely.

**The library answers this way.** [Chapter 7](numbers.md) wrote a double as a text, `double.decimal`, and left
the way back for here. `double.read` gives the double nearest the number a text says. Not every
text says a number, so it answers an `Option(F64)`:

<!-- file docs/book/code/doubles/read.oro -->
```oro
use io
use double

fn shown(s ∈ String) (String) {
    case double.read(s) {
        'some(x) -> double.decimal(x)
        'none    -> "no number"
    }
}

export fn main() {
    io.print_line(shown("2.5"))
    io.print_line(shown("6.02e23"))
    io.print_line(shown("0.1000000000000000055511151231257827"))
    io.print_line(shown("-0.30000000000000004"))
    io.print_line(shown(".5"))
    io.print_line(shown("1e999"))
    io.print_line(shown("twelve"))
}
```

<!-- run go docs/book/code/doubles/read.oro -->
```
2.5
6.02e+23
0.1
-0.30000000000000004
no number
no number
no number
```

<!-- run windows docs/book/code/doubles/read.oro -->
```
2.5
6.02e+23
0.1
-0.30000000000000004
no number
no number
no number
```

The third text has thirty-four digits after the point, and the double nearest to it is the one
nearest to a tenth, which is printed as `0.1`. The fourth is read back to the very double that
`0.1 + 0.2` gave: reading is the inverse of `double.decimal`, so a double written out and read
again is the same double. A digit must stand before the point, so `.5` is no number here; and
`1e999` is past the greatest double, so there is nothing near it to answer.

Reading a decimal correctly is harder than it looks, because the nearest double may be decided by
the thirtieth digit. William Clinger's paper of 1990, *How to read floating point numbers
accurately*, showed which texts can be read with one multiplication or one division of two
doubles that are exact, and so rounded once: those with at most 2⁵³ in their digits and a power
of ten of at most 22. The library reads those that way. The rest it gives to the host's reader,
and on Windows, which has none, to a reader of its own written in whole numbers.

### A plain value where an `Option` is taken

A function that takes something or nothing says so in its header, `d ∈ Option(0..9)`. A caller who
has a digit writes `'some(7)`, and at a call that word can only be that word: a 7 given where a
digit or nothing is taken cannot mean nothing. So **an argument that is a plain value, at a
parameter whose set is `Option(T)`, is `'some` of itself**:

<!-- file docs/book/code/data/plain.oro -->
```oro
use io

fn shown(d ∈ Option(0..9)) (Int) { case d { 'some(v) -> v; 'none -> -1 } }

export fn main() {
    io.print_int(shown('some(7)))
    io.print_int(shown(7))
    io.print_int(shown('none))
}
```

<!-- run go docs/book/code/data/plain.oro -->
```
7
7
-1
```

The word left out changes nothing of what is owed. `'some` carries a digit, so the plain value
must be one:

<!-- file docs/book/code/data/no-plain-range.oro -->
```oro
use io

fn shown(d ∈ Option(0..9)) (Int) { case d { 'some(v) -> v; 'none -> -1 } }

export fn main() {
    io.print_int(shown(12))
}
```

<!-- gen go docs/book/code/data/no-plain-range.oro -->
```
oro: main, line 6: what `'some` carries in shown's parameter d is declared in 0..9, and a call passes 12
```

The program wrote no `'some`, and the message says one: 12 stands for `'some(12)`, and `shown('some(12))`
is refused in the same words.

This is a rule for arguments, and for nothing else. **An answer says which it is.** A function
that answers a number on one side and `'none` on the other is refused, as [§11.1](data.md#two-answers-at-once)'s two shapes
were:

<!-- file docs/book/code/data/no-plain-answer.oro -->
```oro
export fn large(n ∈ 0..9) (Option(0..9)) {
    if n > 4 { n } else { 'none }
}
```

<!-- gen go docs/book/code/data/no-plain-answer.oro -->
```
oro: large, line 2: one arm of a choice gives Int and another an Option: no set holds both
```

Write `'some(n)` and it is accepted. The same holds for what a table holds, for a record's field
([chapter 13](records.md)) and for what a tag carries. The reason is the reader. At a call, the header that says
`Option` is the one the call names. In a body, an arm that says `n` beside one that says `'none`
reads as two different sets, and one would have to find the header to learn that it is one. Where
a `case` will read the value, the word that the `case` matches is written.

One more limit: where `T` is itself an `Option`, nothing is put. A `'none` given at
`Option(Option(Int))` could be the outer nothing or `'some` of the inner one, and which is meant
is the program's to say.

The rule earns its place at the edge of a program. A host is full of functions that take "a text
or nothing", "a handle or nothing" ([chapter 40](targets.md), [chapter 43](c.md)), and a
program that has the text gives it as it is.

Looking something up in a map ([chapter 31](maps.md)) answers with it, and [chapter 32](failures.md)'s failures are the
same shape with a reason attached to the "nothing".

## 12.2 A pattern is a set

So far a pattern has been a tag. An integer has no tags, and yet the oldest choice in programming
is a choice on a number. How many days has a month?

<!-- file docs/book/code/data/days.oro -->
```oro
use io

fn days(m ∈ 1..12, leap ∈ Bool) (28..31) {
    case m {
        2 if leap -> 29
        2         -> 28
        4         -> 30
        6         -> 30
        9         -> 30
        11        -> 30
        x ∈ 1..12 -> 31
    }
}

export fn main() {
    io.print_int(days(2, true))
    io.print_int(days(2, false))
    io.print_int(days(4, false))
    io.print_int(days(12, false))
}
```

<!-- run go docs/book/code/data/days.oro -->
```
29
28
30
31
```

Every form on the left of an arrow **names a subset of the value's set**:

| pattern | the values it matches | |
|---|---|---|
| `_` | all of them | binds nothing |
| `x` | all of them | calls the value `x` |
| `2` | {2} | an integer, `true`/`false`, or a string in quotes |
| `x ∈ 1..12` | those in the range | and `x` is known to be in it |
| `'c(p)` | the tag `c`, with a payload `p` matches | `p` is any pattern of this table; `'c(p, q)` is `'c((p, q))` |
| `(p, q)` | the pairs whose parts `p` and `q` match | the product of the two sets |
| `p if φ` | those `p` matches where `φ` is true | a *guard* |

Arms are tried from the top, so an arm receives what its pattern matches **minus everything the
arms above took**. In `days`, the third line's `2` means *February in a year that is not leap*
without saying so, and the last line's `x ∈ 1..12` means *the seven long months*. Written as sets,
the arms cut the value's set into disjoint pieces, a **partition**, and a `case` is a function
defined piece by piece. Two questions decide whether that definition is any good, and the compiler
answers both.

**Do the pieces cover the set?** This `case` has no `else`, and three arms for seven remainders:

<!-- file docs/book/code/data/no-cover.oro -->
```oro
export fn name(n ∈ 0..1000) (Int) {
    case n % 7 {
        0 -> 10
        1 -> 20
        5 -> 30
    }
}
```

<!-- gen go docs/book/code/data/no-cover.oro -->
```
oro: name, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: n % 7 = 5 does not follow
  known: 0 <= n, n <= 1000
  false at: n = 6
  run at n = 6: false there
```

Write all seven and it compiles, with no `else`, because a remainder by 7 *is* one of 0 to 6. Look
at what it compiles to:

<!-- file docs/book/code/data/mod7.oro -->
```oro
export fn name(n ∈ 0..1000) (Int) {
    case n % 7 {
        0 -> 10
        1 -> 20
        2 -> 30
        3 -> 40
        4 -> 50
        5 -> 60
        6 -> 70
    }
}
```

<!-- gen go docs/book/code/data/mod7.oro -->
```go
…
    if (v2 == 0) {
        return 10
    }
    if (v2 == 1) {
        return 20
```

There are six comparisons for seven arms. The last arm has no test, because the compiler has
proved that nothing else can arrive there: not 0, not 1, …, not 5, and between 0 and 6. A `switch`
in C with no `default` would have run off the end for a value you forgot. Here the forgotten value
is a refusal, and the one you did not forget costs nothing.

**Does every piece have something in it?** An arm whose values were all taken above it can never
run, and it is nearly always a mistake:

<!-- file docs/book/code/data/no-dead-arm.oro -->
```oro
export fn f(n ∈ 0..100) (Int) {
    case n {
        x ∈ 0..9 -> 1
        5        -> 2
        else     -> 3
    }
}
```

<!-- gen go docs/book/code/data/no-dead-arm.oro -->
```
oro: docs/book/code/data/no-dead-arm.oro: f: case: the arm 5 can never be chosen: every value it matches is taken by the arms above it
```

This is the warning [chapter 4](choice.md)'s `wrong_order` could not get. There the guards were arbitrary
conditions. Here the patterns are sets, and "is this one inside the union of those" is a question
with an answer.

A string in quotes is a pattern too, the set holding that one string. There are more strings than anyone can list,
so arms of literals alone never cover them:

<!-- file docs/book/code/data/no-verb.oro -->
```oro
export fn code(verb ∈ String) (0..3) {
    case verb {
        "get" -> 1
        "put" -> 2
    }
}
```

<!-- gen go docs/book/code/data/no-verb.oro -->
```
oro: code, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: verb = "put" does not follow
```

The last arm must take everything that is left: `_`, a name, or `else`.

<!-- file docs/book/code/data/verb.oro -->
```oro
use io

fn code(verb ∈ String) (0..3) {
    case verb {
        "get"    -> 1
        "put"    -> 2
        "delete" -> 3
        _        -> 0
    }
}

export fn main() {
    io.print_int(code("put"))
    io.print_int(code("delete"))
    io.print_int(code("patch"))
}
```

<!-- run go docs/book/code/data/verb.oro -->
```
2
3
0
```

Each arm's test is the `==` of [chapter 8](text.md), so two strings match when they are the same characters, on every target.
A string written twice is a dead arm, as `5` was above.

### Guards

A guard is any condition, so it can say what a set cannot. Here is the old interview question, as
a partition of 1..100:

<!-- file docs/book/code/data/fizzbuzz.oro -->
```oro
use io

fn fizz(n ∈ 1..100) (String) {
    case n {
        x if x % 15 == 0 -> "FizzBuzz"
        x if x % 5 == 0  -> "Buzz"
        x if x % 3 == 0  -> "Fizz"
        _                -> "."
    }
}

export fn main() {
    io.print_line(fizz(30))
    io.print_line(fizz(10))
    io.print_line(fizz(9))
    io.print_line(fizz(7))
}
```

<!-- run go docs/book/code/data/fizzbuzz.oro -->
```
FizzBuzz
Buzz
Fizz
.
```

An arm with a guard takes only some of its pattern's values, so by itself it covers nothing for
certain. Two guards can cover something together, and that is a claim about arithmetic, which the
logic of [chapter 35](proofs.md) decides. These two leave out 0:

<!-- file docs/book/code/data/no-guard-cover.oro -->
```oro
export fn sign(n ∈ -9..9) (Int) {
    case n {
        x if x > 0 -> 1
        x if x < 0 -> 2
    }
}
```

<!-- gen go docs/book/code/data/no-guard-cover.oro -->
```
oro: sign, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: n < 0 does not follow
  known: 0 <= n + 9, n <= 0
  false at: n = 0
  run at n = 0: false there
…
```

and these two do not:

<!-- file docs/book/code/data/guard-cover.oro -->
```oro
export fn sign(n ∈ -9..9) (Int) {
    case n {
        x if x > 0  -> 1
        x if x <= 0 -> 2
    }
}
```

### Products

A pattern on a pair is a pair of patterns, and it matches the product of their sets: `(0, _)` is
{0} × ℤ, a row, and `(0, 0)` one point. FizzBuzz is usually told as two questions at once, so ask
them at once:

<!-- file docs/book/code/data/fizzbuzz-pair.oro -->
```oro
use io

fn fizz(n ∈ 1..100) (String) {
    case (n % 3, n % 5) {
        (0, 0) -> "FizzBuzz"
        (0, _) -> "Fizz"
        (_, 0) -> "Buzz"
        _      -> "."
    }
}

export fn main() {
    io.print_line(fizz(30))
    io.print_line(fizz(10))
    io.print_line(fizz(9))
    io.print_line(fizz(7))
}
```

<!-- run go docs/book/code/data/fizzbuzz-pair.oro -->
```
FizzBuzz
Buzz
Fizz
.
```

The arms are now rectangles in the plane of (n % 3, n % 5). The compiler cuts each coordinate at
every end a pattern names, which leaves finitely many pieces, each wholly inside or wholly outside
every pattern, and it checks them piece by piece. So it knows exactly what the arms above leave, and
refuses a rectangle that lies inside them, as it refused the `5` above.

With no `_` at all, the arms must cover every pair the value can be. Here are the six pairs of a
remainder by 2 and a remainder by 3, each sent to the remainder by 6 it comes from:

<!-- file docs/book/code/data/crt.oro -->
```oro
use io

fn six(n ∈ 0..1000) (0..5) {
    case (n % 2, n % 3) {
        (0, 0) -> 0
        (1, 1) -> 1
        (0, 2) -> 2
        (1, 0) -> 3
        (0, 1) -> 4
        (1, 2) -> 5
    }
}

export fn main() {
    loop n = 0 {
        n < 12 -> { io.print_int(six(n)); again(n + 1) }
        else -> ()
    }
}
```

<!-- run go docs/book/code/data/crt.oro -->
```
0
1
2
3
4
5
0
1
2
3
4
5
```

Leave one pair out and the case is refused:

<!-- file docs/book/code/data/no-crt.oro -->
```oro
export fn six(n ∈ 0..1000) (0..5) {
    case (n % 2, n % 3) {
        (0, 0) -> 0
        (1, 1) -> 1
        (1, 0) -> 3
        (0, 1) -> 4
        (1, 2) -> 5
    }
}
```

<!-- gen go docs/book/code/data/no-crt.oro -->
```
oro: six, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: (n % 2 = 1 && n % 3 = 2) does not follow
  known: 0 <= n, n <= 1000
  false at: n = 2
  run at n = 2: false there
```

That the six pairs and the six remainders correspond one to one is the **Chinese remainder theorem**:
when m and n share no factor, a number below m·n is determined by its remainders by m and by n. It
first appears in Sunzi's *Mathematical Classic*, written in China between the third and fifth
centuries, as a puzzle about counting soldiers. The `case` above is that correspondence as a table,
and the compiler proved the table has no gap.

### Inside a tag

A tag's payload takes the same patterns, so the cases of an `'some` can be told apart in one
`case`:

<!-- file docs/book/code/data/payloads.oro -->
```oro
use io

fn describe(v) {
    case v {
        'some(0)         -> "zero"
        'some(d ∈ 1..9)  -> string_of(48 + d)
        'some(_)         -> "big"
        'none            -> "nothing"
    }
}

export fn main() {
    io.print_line(describe('some(0)))
    io.print_line(describe('some(7)))
    io.print_line(describe('some(70)))
    io.print_line(describe('none))
}
```

<!-- run go docs/book/code/data/payloads.oro -->
```
zero
7
big
nothing
```

A payload's pattern may be a tag too, and so may a tuple's parts. Leave a combination out and the
compiler names it:

<!-- file docs/book/code/data/no-nested-cover.oro -->
```oro
set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing

fn f(x ∈ Box) {
    case x {
        'full('a) -> 1
        'nothing  -> 3
    }
}

export fn run() { f('nothing) }
```

<!-- gen go docs/book/code/data/no-nested-cover.oro -->
```
oro: f, line 4: case is not exhaustive: 'full('b) is matched by no arm. Add the arm, or an `else`
```

With every combination there, no `else` is needed:

<!-- file docs/book/code/data/tag-in-tag.oro -->
```oro
use io

set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing

fn f(x) {
    case x {
        'full('a) -> 1
        'full('b) -> 2
        'nothing  -> 3
    }
}

fn add(a, b) {
    case (a, b) {
        ('some(x), 'some(y)) -> x + y
        ('some(x), 'none)    -> x
        ('none, 'some(y))    -> y
        ('none, 'none)       -> 0
    }
}

export fn main() {
    io.print_int(f('full('b)))
    io.print_int(add('some(2), 'some(3)))
    io.print_int(add('none, 'some(7)))
}
```

<!-- run go docs/book/code/data/tag-in-tag.oro -->
```
2
5
7
```

A tuple inside a tag is taken apart in the pattern too, as `'rect(w, h)` took [§11.5](data.md#a-case-that-carries-a-value)'s, and a
guard may ask about its parts.
A rectangle whose two sides are equal has a name of its own:

<!-- file docs/book/code/data/rect-name.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn name(s ∈ Shape) (String) {
    case s {
        'rect(w, h) if w == h -> "square"
        'rect(w, h)           -> "rectangle"
        'circle(_)            -> "circle"
        'point                -> "point"
    }
}

export fn main() {
    io.print_line(name('rect(3, 4)))
    io.print_line(name('rect(5, 5)))
    io.print_line(name('circle(1)))
}
```

<!-- run go docs/book/code/data/rect-name.oro -->
```
rectangle
square
circle
```

The compiler decides this the way it decides integers, one column at a time. A column of tags is
split by its tags; a tuple's column becomes one column per part; and the arms that do not look at
a column (`_`, or a name) go along with every case. That recursion is Luc Maranget's, and the same
recursion finds the value no arm matches, which is how the refusal above knew to say `'full('b)`.

Matching a value by its shape came from Rod Burstall's languages NPL (1977) and Hope (1980), and
went from there into ML, Haskell and Rust. The two questions above are the ones Luc Maranget
studied under the names *exhaustiveness* and *usefulness* (*Warnings for pattern matching*, 2007).
Here they are ordinary questions about sets, because a type already is one.

## 12.3 A loop's answer may be a pair, or something or nothing

A loop's answer can be any value. A tuple, a variant:

<!-- file docs/book/code/loop/values.oro -->
```oro
use io

fn divmod(a ∈ 0..10^6, b ∈ 1..10^6) {
    loop q = 0, r = a {
        r >= b -> again(q + 1, r - b)
        else -> (q, r)
    }
}

fn root(n ∈ 0..10^6) {
    loop r = 0 {
        r > 1000 -> 'none
        r * r == n -> 'some(r)
        r * r > n -> 'none
        else -> again(r + 1)
    }
}

fn show(found) {
    case found {
        'some(r) -> io.print_int(r)
        'none -> io.print_int(-1)
    }
}

export fn main() {
    (q, r) = divmod(17, 5)
    io.print_int(q)
    io.print_int(r)
    show(root(144))
    show(root(145))
}
```

<!-- run go docs/book/code/loop/values.oro -->
```
3
2
12
-1
```

`divmod` is division the way you first learned it: keep taking `b` away, counting, until what
is left is smaller than `b`. Its exit gives [chapter 11](data.md)'s pair. `root` searches for an exact
square root and answers `'some(r)` or `'none`: a search is the natural home of [chapter 11](data.md)'s
"something or nothing".

An inner loop may give several values, which a tuple pattern takes apart before the outer loop
goes on:

<!-- file docs/book/code/loop/digitsums.oro -->
```oro
use io

export fn main() {
    // the digit sums and the digit counts of 1 to 1000, all at once
    (sum, count) = loop i = 1, sum = 0, count = 0 {
        i <= 1000 -> {
            (s, d) = loop m = i, s = 0, d = 0 {
                m > 0 -> again(m / 10, s + m % 10, d + 1)
                else -> (s, d)
            }
            again(i + 1, sum + s, count + d)
        }
        else -> (sum, count)
    }
    io.print_int(sum)
    io.print_int(count)
}
```

<!-- run go docs/book/code/loop/digitsums.oro -->
```
13501
2893
```

<!-- gen go docs/book/code/loop/digitsums.oro -->
```
note: main: 0 of 0 integer operations bounded; 2 of 2 loop(s) proven terminating
…
```

`(s, d) = loop …` is [chapter 11](data.md)'s pattern over a loop's value, and `again` after it belongs to the
outer loop. Both loops stop, `m / 10` shrinking `m` and `i` climbing to 1000.

## 12.4 Why they are called products and sums

Count values.

`Bool` has 2. `Light` has 3. How many different pairs `(Bool, Light)` are there? Each of 2
booleans with each of 3 lights: 2 × 3 = 6. A tuple's count is the **product** of its parts'
counts, and that is why a tuple set is written with a multiplication sign, `Bool × Light`
(typed `\times`), and called a product.

How many values does `Maybe(Light)` have? The three lights, each wrapped in `'just`, and
`'nothing`: 3 + 1 = 4. A variant's count is the **sum** of its cases' counts. Variants are
called sums.

| the set | how many values | why |
|---|---|---|
| `()` | 1 | the empty tuple: one way to say nothing |
| `Bool` | 2 | |
| `Light` | 3 | 1 + 1 + 1 |
| `Bool × Light` | 6 | 2 × 3 |
| `Maybe(Light)` | 4 | 3 + 1 |
| `Maybe(Bool × Light)` | 7 | 2 × 3 + 1 |

This is arithmetic, and it obeys arithmetic's laws. `()` is the 1 of the product: a tuple
with an extra `()` in it holds no more information. A pair of an `A` and a "`B` or `C`"
carries the same information as "a pair `(A, B)` or a pair `(A, C)`", which is
a × (b + c) = a × b + a × c. Data built from products and sums is called **algebraic** for
this reason, and the idea dates from the language Hope in 1980.

The counting is a design tool. If a value in your program can be in 5 real states and its
representation has 12, there are 7 states that mean nothing, and somewhere a bug will produce
one. A struct with a `kind` field and a slot for every case's data has the *product* of the
counts where the truth is their *sum*. Choosing a variant is choosing the representation with
no impossible states.

`Bool` itself is a variant in everything but spelling: two tags, `true` and `false`, and `if`
is its `case`. [Chapter 4](choice.md) was this chapter with two cases and no payloads.

## 12.5 What is not here

**A variant cannot contain itself.**

<!-- file docs/book/code/data/no-recursive.oro.txt -->
```oro
set List = 'empty ∪ 'more(List)

export fn zero(n ∈ 0..9) (Int) { 0 }
```

<!-- gen go docs/book/code/data/no-recursive.oro.txt -->
```
oro: docs/book/code/data/no-recursive.oro.txt: set List: 'more carries a List, so the set is defined by itself, which the language has not: recursive data is a flat table and indices into it (type-algebra.md §3.1)
```

A list, a tree, a document: anything of unbounded size is a *table* here, and a "pointer" to
another node is a position in that table. [Chapter 14](tables.md) builds one. It is the layout a careful C
programmer chooses for speed anyway (everything in one block of memory, no chasing pointers),
and it keeps the promise that a variant is a tag and a few slots.

Two sets that carry each other are the same thing at one remove, and are refused the same
way. A folder holds a file, and a file may be inside a folder:

<!-- file docs/book/code/data/no-circle.oro.txt -->
```oro
set Folder = 'empty ∪ 'holding(File)
set File = 'plain ∪ 'inside(Folder)

export fn zero(n ∈ 0..9) (Int) { 0 }
```

<!-- gen go docs/book/code/data/no-circle.oro.txt -->
```
oro: docs/book/code/data/no-circle.oro.txt: set File is defined by itself, which the language has not: File's 'inside carries a Folder, and Folder's 'holding carries a File. Recursive data is a flat table and indices into it (type-algebra.md §3.1)
```

The message walks the circle, link by link, however many sets it passes through. The answer
is the same table: folders in one, files in another, and each names the other by a position.

**A last arm that jumps and needs a proof.** Where the last arm of a `case` jumps with `again`, and
only a proof could show the arms cover the value, write that arm as `else`, or say in it what is true
there, `x -> { assert x == 1; again(…) }`.

**A variant has at least two cases.** One case is just what it carries:

<!-- file docs/book/code/data/no-single.oro.txt -->
```oro
set Wrapped = 'only(Int)

export fn zero(n ∈ 0..9) (Int) { 0 }
```

<!-- gen go docs/book/code/data/no-single.oro.txt -->
```
oro: docs/book/code/data/no-single.oro.txt: set Wrapped: a variant has two constructors or more: one alone says nothing its payload does not
```

**No names for a tuple's parts.** A tuple with named parts is a *record* (a `struct`), and it is
the next chapter.

**A variant's name goes on a result and on a parameter, but not on an entry point's parameter.**
`(Light)` as a result's set was used above. Most of this chapter's functions take `l` and `s`
with no set written, and the `case` inside them says what they accept; a function of yours may
say it in the header too:

<!-- file docs/book/code/data/light-param.oro -->
```oro
use io

set Light = 'red ∪ 'green ∪ 'amber

fn wait(l ∈ Light) (0..60) {
    case l {
        'red -> 60
        'green -> 0
        'amber -> 5
    }
}

export fn main() {
    io.print_int(wait('red))
    io.print_int(wait('amber))
}
```

<!-- run go docs/book/code/data/light-param.oro -->
```
60
5
```

A call with a value of another variant is refused where the two meet, as in [§11.4](data.md#every-case-or-the-program-is-refused): `wait('on)`,
with `'on` a `Switch`'s, is *a value of Switch* tested *for a constructor of Light*.
What is not built is the same header on an `export`. A host calls an entry point with the host's
own values, a variant would have to arrive as its tag number and its slots ([§29.3](becomes.md#at-the-program-s-edge) shows that
form for a result), and that arrangement for a parameter is decided and not built. Until it is,
an entry point takes the integers or text that say which case is meant, and builds the variant
inside.

### Across modules

A variant declared in another module is marked `pub` like anything else, and its tags are
written with the module's name in front:

<!-- file docs/book/code/data/shapes.oro -->
```oro
pub set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

pub fn area(s) { case s { 'circle(r) -> 3 * r * r; 'square(w) -> w * w; 'point -> 0 } }
```

<!-- file docs/book/code/data/uses-shapes.oro -->
```oro
use io
use shapes

fn corners(s) { case s { shapes.'circle(r) -> 0; shapes.'square(w) -> 4; shapes.'point -> 1 } }

export fn main() {
    io.print_int(shapes.area(shapes.'square(5)))
    io.print_int(corners(shapes.'square(5)))
    io.print_int(corners(shapes.'point))
}
```

<!-- run go docs/book/code/data/uses-shapes.oro -->
```
25
4
1
```

`shapes.'square` is the `'square` that belongs to `shapes`. Two modules may each have an `'ok`
or a `'none` of their own, and the qualified tag says which is meant.

`corners` has no set in its header. Give it one, by the name the variant has in its own file:

<!-- file docs/book/code/data/no-uses-shape.oro -->
```oro
use io
use shapes

fn corners(s ∈ Shape) (0..4) {
    case s { shapes.'circle(r) -> 0; shapes.'square(w) -> 4; shapes.'point -> 1 }
}

export fn main() {
    io.print_int(corners(shapes.'square(5)))
}
```

<!-- gen go docs/book/code/data/no-uses-shape.oro -->
```
oro: corners: its header's parameter s names Shape, which is no set: not one of the language's and not declared by target go (spec/typevalues.md §1a, ADR 0073). Declare it, import the module that does, or correct the name
```

`Shape` is a name of `shapes`, and this file has no `Shape` of its own. The set crosses as
its tags and its functions do, with the module in front:

<!-- file docs/book/code/data/uses-shape-set.oro -->
```oro
use io
use shapes

fn corners(s ∈ shapes.Shape) (0..4) {
    case s { shapes.'circle(r) -> 0; shapes.'square(w) -> 4; shapes.'point -> 1 }
}

export fn main() {
    io.print_int(corners(shapes.'square(5)))
    io.print_int(corners(shapes.'point))
}
```

<!-- run go docs/book/code/data/uses-shape-set.oro -->
```
4
1
```

**`shapes.Shape` is the set `Shape` is in its own file**, not a copy of it and not a set that
merely looks alike: a `set` line gives a name to a set, and the name means that set wherever
it is written. So a shape made here and a shape made in `shapes` are values of one set, and
each module's functions take the other's.

The `pub` is what lets the name out. A set declared without it is its module's alone, and
naming it from another file is refused, as a private function is ([chapter 20](modules.md)). A variant without
`pub` keeps its tags to itself too: with `set Kind = 'small ∪ 'large` in a module `kinds`,
writing `kinds.'small` outside it is refused, *module kinds defines 'small and does not make it
`pub`*. And since a block is a module ([chapter 20](modules.md)), a `pub` set declared in a block `tank` of
this very file is `Level` inside the block and `tank.Level` after its brace.

## What to remember

- **A pattern is a set**: `_`, a name, a literal, `x ∈ S`, a tag or a tuple with those inside, any
  of them with a guard `if φ`. The arms partition the value's set: they must cover it, proven if
  need be, and an arm whose values are all taken above it is refused.
- **Another module's variant** is written with the module in front: its tags `shapes.'square`,
  its set `shapes.Shape`, which is the same set there and here.
- **`Maybe(T)`-shaped variants replace `null`.** The ready-made one is `'some(v)` and `'none`.
- **A plain value given where an `Option(T)` is taken is `'some` of it**, at an argument and
  nowhere else: an answer, an entry and a field say `'some(x)`.
- **Tuples multiply and variants add** the number of values. Pick the representation with no
  impossible states.
- **No recursive variants and no one-case variants.** Unbounded data is a table.

## Exercises

1. Write `divide`, which answers `'none` where the divisor is 0 and `'some` of the quotient
   otherwise, and a `show` that prints either.
2. Write `or_zero`, which takes a digit or nothing and answers the digit, or 0. Call it with
   `'some(7)`, with `'none`, and with a plain 4.

### Answers

<!-- file docs/book/code/data/ex-divide.oro -->
```oro
use io

fn divide(a, b) { if b == 0 { 'none } else { 'some(a / b) } }

fn show(q) {
    case q {
        'some(v) -> io.print_int(v)
        'none -> io.print_line("no answer")
    }
}

export fn main() {
    show(divide(17, 5))
    show(divide(17, 0))
}
```

<!-- run go docs/book/code/data/ex-divide.oro -->
```
3
no answer
```

<!-- file docs/book/code/data/ex-or-zero.oro -->
```oro
use io

fn or_zero(d ∈ Option(0..9)) (0..9) { case d { 'some(v) -> v; 'none -> 0 } }

export fn main() {
    io.print_int(or_zero('some(7)))
    io.print_int(or_zero('none))
    io.print_int(or_zero(4))
}
```

<!-- run go docs/book/code/data/ex-or-zero.oro -->
```
7
0
4
```

The plain 4 is `'some(4)`: a value given where an `Option` is taken is something.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tuples-and-variants).

Next: [chapter 13](records.md), Records: a tuple whose parts have names.
