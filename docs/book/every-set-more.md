# 62. Other functions for every set

[Chapter 61](every-set.md) wrote one function that gives the text of a value of any set. The same way of
writing makes others: this chapter has several, says what each of them owes, and what the whole
thing costs.

The examples are in [code/sets/](code/sets/). `go run docs/book/check.go docs/book/every-set-more.md` re-runs every block.

## 62.1 Other functions for every set

`text` is one such function. The form is not about texts.

**The sum of every number in a value**, whatever the value is:

<!-- file docs/book/code/sets/total.oro -->
```oro
use io

fn total(S, x ∈ S) (Int) {
    case S {
        Int      -> x
        A × B    -> { (a, b) = x; total(A, a) + total(B, b) }
        Array(T) -> loop i = 0, s = 0 { i >= len(x) -> s; else -> again(i + 1, s + total(T, x[i])) }
        record { l ∈ T } -> {
            parts = array { total(T, x.l) : l }
            loop i = 0, s = 0 { i >= len(parts) -> s; else -> again(i + 1, s + parts[i]) }
        }
        else     -> 0
    }
}

export fn main() {
    io.print_int(total(7))
    io.print_int(total((3, (4, "five"))))
    io.print_int(total(record { item : "tea", price : 12, tips : array { 1, 1, 2 } }))
}
```

<!-- run go docs/book/code/sets/total.oro -->
```
7
7
16
```

Here `else` earns its place: a text, a truth value and a shape have no numbers in them, and count
for nothing.

**A function may answer a value of its set**, and so make a new value of the same shape as the
one it was given. In an arm, `record { l : e }` is a record with every field of `S`, each given by
`e`.

In 2003 Ralf Lämmel and Simon Peyton Jones opened a paper with a small task: a company is a
record of departments, each with a manager and its staff, each of them with a name and a salary.
Raise every salary by ten percent. The work is one multiplication. Written by hand it is a
function for the company, one for a department, one for a manager and one for an employee, each
doing nothing but taking its value apart and putting it together again around the next function.
They called that code *boilerplate*, and the paper *Scrap your boilerplate*. Here is their
company, smaller:

<!-- file docs/book/code/sets/raise.oro -->
```oro
use io
use show

fn raised(S, x ∈ S, k ∈ 0..100) (S) {
    case S {
        Int      -> x + x * k / 100
        Array(T) -> alloc(array { raised(T, x[i], k) : i ∈ 0..len(x) - 1 })
        record { l ∈ T } -> record { l : raised(T, x.l, k) }
        else     -> x
    }
}

export fn main() {
    company = record {
        name  : "Paradise",
        head  : record { name : "Ralf", pay : 8000 },
        staff : array { record { name : "Joost", pay : 1000 }, record { name : "Marlow", pay : 2000 } }
    }
    io.print_line(show.text(raised(company, 10)))
}
```

<!-- run go docs/book/code/sets/raise.oro -->
```
record { head : record { name : "Ralf", pay : 8800 }, name : "Paradise", staff : array { record { name : "Joost", pay : 1100 }, record { name : "Marlow", pay : 2200 } } }
```

The multiplication is in the first arm. The other three arms take a value apart and put it
together, once, for every company there will ever be.

One thing to know before using it on a real company: `raised` raises *every* integer it finds.
Give an employee a year of birth and that goes up by a tenth as well. An arm is chosen by what is
in a set, and a salary and a year are both integers. [§62.3](#what-it-costs-and-what-a-set-cannot-say) comes back to this.

**JSON**, the format most data on the internet travels in ([chapter 63](notations.md) has its story), is `show`
with other punctuation:

<!-- file docs/book/code/sets/json.oro -->
```oro
use io

fn joined(t ∈ Array(String)) (String) {
    loop i = 0, s = "" {
        i >= len(t) -> s
        i == 0      -> again(1, t[0])
        else        -> again(i + 1, s ++ "," ++ t[i])
    }
}

fn json(S, x ∈ S) (String) {
    case S {
        Int      -> decimal(x)
        Bool     -> if x { "true" } else { "false" }
        String   -> "\"" ++ x ++ "\""
        Array(T) -> "[" ++ joined(array { json(T, x[i]) : i ∈ 0..len(x) - 1 }) ++ "]"
        record { l ∈ T } -> "{" ++ joined(array { "\"" ++ l ++ "\":" ++ json(T, x.l) : l }) ++ "}"
    }
}

export fn main() {
    beagle = record { name : "Beagle", at : record { lat : -33, lon : -71 }, crew : array { "FitzRoy", "Darwin" }, sails : true }
    io.print_line(json(beagle))
    io.print_line(json(array { 1831, 1836 }))
}
```

<!-- run go docs/book/code/sets/json.oro -->
```
{"at":{"lat":-33,"lon":-71},"crew":["FitzRoy","Darwin"],"name":"Beagle","sails":true}
[1831,1836]
```

The program says nothing of JSON about the ship. It says what a ship is, and the five arms do the
rest. A pair has no arm here, because JSON has no pairs, and a program that asks for the JSON of
one is told so while compiling.

**Which of two comes first.** So far a function took one value of its set apart. It may take
two, side by side. To sort anything, or to keep equal things together, a program needs to say
which of two values comes first, and for a set made of parts the usual answer is the
dictionary's: by the first part, and by the next where the first are the same. Start with what
has no answer:

<!-- file docs/book/code/sets/no-compared.oro -->
```oro
use io
use order

// the first of t that is not 0
fn first(t ∈ Array(Int)) (Int) { loop i = 0 { i >= len(t) -> 0; t[i] != 0 -> t[i]; else -> again(i + 1) } }

// below 0 where u comes first, 0 where they are the same, above 0 where v does
fn compared(S, u ∈ S, v ∈ S) (Int) {
    case S {
        Int      -> if u < v { -1 } else if u > v { 1 } else { 0 }
        String   -> order.compare_strings(u, v)
        Bool     -> if u == v { 0 } else if u { 1 } else { -1 }
        A × B    -> { (a, b) = u; (c, d) = v; first(array { compared(A, a, c), compared(B, b, d) }) }
        record { l ∈ T } -> first(array { compared(T, u.l, v.l) : l })
    }
}

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'dot

export fn main() {
    io.print_int(compared(Shape, 'circle(4), 'dot))
}
```

<!-- gen go docs/book/code/sets/no-compared.oro -->
```
oro: main, line 21: compared: its `case` on a set has no arm for Shape
```

Is a circle before a dot? Nothing says so. The marks of a variant are names, and the set does
not put them in a row, so an arm that chose an order would be inventing one. The function has
no arm for a variant, and a program that asks is told while compiling.

For the rest there is an answer:

<!-- part docs/book/code/sets/compared.oro -->
```oro
export fn main() {
    io.print_int(compared(3, 7))
    io.print_int(compared((1969, "July"), (1969, "April")))
    io.print_int(compared(record { name : "Grace", born : 1906 }, record { name : "Alan", born : 1912 }))
    io.print_int(compared(record { name : "Grace", year : 1906 }, record { name : "Alan", year : 1912 }))
}
```

<!-- run go docs/book/code/sets/compared.oro -->
```
-1
1
-1
1
```

- 3 is before 7.
- The two pairs have the same year, so the months decide, as texts: "April" is before "July"
  ([chapter 8](text.md)'s `compare_strings`).
- The last two lines differ in one word and give opposite answers. A record's fields go in the
  order of their names ([§61.6](every-set.md#a-record)), and that is the only order they have. `born` is before `name`,
  so the first two people are compared by the year, and Grace Hopper, born in 1906, comes first.
  `name` is before `year`, so the same two people are then compared by name, and Alan comes
  first.

So this order is for when any order will do, as long as it is always the same one: to put
equal things next to each other, or to write a table the same way each time. Where a particular
order is meant, by the year and then the name, say it in a function of your own.

**A value from its name.** Everything so far took a value apart, or made one out of another of
the same shape. A program also has to make a value out of what somebody typed. In 1976 Will
Crowther's *Adventure* let a player walk through a cave by typing a word or two, `north`,
`take lamp`, and one magic word, `xyzzy`. The program's first work on each line was to find out
which of its words this one was.

Here the moves of such a game are a variant, and the first try reads the word as if it were one:

<!-- file docs/book/code/sets/no-named.oro -->
```oro
use io

set Move = 'north ∪ 'south ∪ 'east ∪ 'west

fn named(w ∈ String) (Option(Move)) {
    case w { 'north -> 'some('north); 'south -> 'some('south); else -> 'none }
}

export fn main() {
    case named("north") { 'some(m) -> io.print_line("known"); 'none -> io.print_line("unknown") }
}
```

<!-- gen go docs/book/code/sets/no-named.oro -->
```
oro: named, line 6: a `case` reads a variant's tag and its payload, and "north" is a text, which is no variant: a text names a constructor of S in an arm `'c(T)` of a `case S`, with an `else` for one that names none, `case w { 'c -> 'c; 'c(U) -> 'c(e); else -> f }` (ADR 0317)
```

A text is no variant, and `'north` in an arm is a tag to find in a value, which a text has not.
The refusal says where a text may name a constructor: in the variant's arm of a `case S`. There
a `case` on a *text* is the other side of [§61.7](every-set.md#a-variant)'s `case` on a value:

```oro
'c(T) -> case w { 'c -> …; 'c(U) -> …; else -> … }
```

- `'c ->` is for every constructor that holds nothing, where `w` is its name. In it `'c` is
  that constructor, a value.
- `'c(U) ->` is for every constructor that holds something, where `w` is its name. `U` is the
  set of what it holds, and `'c(e)` is the value that holds `e`.
- `else ->` is for a text that names none of them. It must be there: no set of constructors has
  every text for a name.

<!-- file docs/book/code/sets/named.oro -->
```oro
use io

set Move = 'north ∪ 'south ∪ 'east ∪ 'west ∪ 'wait(0..9)

// the value of S that the word names, n what it holds where it holds a number
fn named(S, w ∈ String, n ∈ Int) (Option(S)) {
    case S {
        'c(T) -> case w { 'c -> 'some('c); 'c(U) -> if n ∈ U { 'some('c(n)) } else { 'none }; else -> 'none }
    }
}

fn said(m ∈ Option(Move)) (String) {
    case m {
        'none    -> "I do not know that word"
        'some(v) -> case v { 'north -> "you go north"; 'south -> "you go south"; 'east -> "you go east"; 'west -> "you go west"; 'wait(k) -> "you wait " ++ decimal(k) ++ " turns" }
    }
}

export fn main() {
    io.print_line(said(named(Move, "north", 0)))
    io.print_line(said(named(Move, "wait", 3)))
    io.print_line(said(named(Move, "wait", 30)))
    io.print_line(said(named(Move, "xyzzy", 0)))
}
```

<!-- run go docs/book/code/sets/named.oro -->
```
you go north
you wait 3 turns
I do not know that word
I do not know that word
```

`named` has two arms and an `else`, and `Move` has five constructors. For `Move` the `case` on
`w` becomes five comparisons of texts, one after another, and what is left over is the `else`.
Give the same function the suits of a deck of cards and it reads those.

The third line is `wait 30`. A `'wait` holds one of `0..9`, so the test `n ∈ U` ([§24.2](results.md#giving-up-on-purpose-expect)) fails
and the answer is `'none`. The test is owed. With the arm written `'c(U) -> 'some('c(n))`:

<!-- gen go docs/book/code/sets/no-wait.oro -->
```
oro: named(Move), line 6: the body does not establish that its result is in Option(Move)
  false at: n = -1
```

`'wait(-1)` is no move, and the function for `Move` would have made one.

## 62.2 A claim is owed by each of them

A function for every set has one header, and the header may make a claim ([chapter 44](claims.md)). Who proves
it? `count` answers how many simple values a value holds, and claims there is at least one:

<!-- file docs/book/code/sets/no-count.oro -->
```oro
use io

fn count(S, x ∈ S) (r ∈ Nat) ensure r >= 1 {
    case S {
        Int      -> 1
        String   -> 1
        A × B    -> { (a, b) = x; count(A, a) + count(B, b) }
        Array(T) -> loop i = 0, s = 0 { i >= len(x) -> s; else -> again(i + 1, s + count(T, x[i])) }
    }
}

export fn main() {
    io.print_int(count((3, (4, "five"))))
    io.print_int(count(array { 3, 1, 4 }))
}
```

<!-- gen go docs/book/code/sets/no-count.oro -->
```
oro: count(Array(Int)), line 8: the body does not establish its `ensure`, r >= 1
```

Read the name at the front: `count(Array(Int))`. Each function that is made owes the claim, of
its own arm. `count(Int)` answers 1, and 1 is at least 1. `count` of a pair adds two numbers that
are each at least 1, and it knows they are, because the claim it relies on is the one `count(A)`
and `count(B)` have proven. `count` of a table adds one for each element, and a table may have
none. The claim is false, of exactly one way of making a set, and that is the function refused.

A claim that is true of every way goes through:

<!-- part docs/book/code/sets/count.oro -->
```oro
fn count(S, x ∈ S) (r ∈ Nat) {
```

<!-- run go docs/book/code/sets/count.oro -->
```
3
3
```

`r ∈ Nat` is a claim too, and all four kinds of function proved it.

A function nobody calls at tables is never made at tables, and is not asked. The claim is proven
for the sets a program uses, each time one is used, and not once for all sets.

## 62.3 What it costs, and what a set cannot say

**No time when the program runs, to choose.** The choice of arm is made while compiling, and what
is left is the arm. [§61.4](every-set.md#a-pair-and-a-function-that-calls-itself) showed a pair's text come out as the one line a programmer would write.

**The loops you wrote are still loops.** For a record, the arm makes a table of the fields' texts
and `joined` goes over it. Written by hand, the same text is one line:

<!-- file docs/book/code/sets/hand-go.oro -->
```oro
export fn line(name ∈ String, born ∈ 1000..3000) (String) {
    "record { born : " ++ decimal(born) ++ ", name : \"" ++ name ++ "\" }"
}
```

<!-- gen go docs/book/code/sets/hand-go.oro -->
```go
func SetsLine(v0 string, v1 int) string {
	return (((("record { born : " + (strconv.Itoa(v1))) + ", name : \"") + v0) + "\" }")
}
```

<!-- file docs/book/code/sets/shown-go.oro -->
```oro
use show

export fn line(name ∈ String, born ∈ 1000..3000) (String) {
    show.text(record { name : name, born : born })
}
```

<!-- gen go docs/book/code/sets/shown-go.oro -->
```go
func SetsLine(v0 string, v1 int) string {
	v4 := ("born : " + (strconv.Itoa(v1)))
	v13 := []string{v4, ("name : " + (("\"" + v0) + "\""))}
	var v15 int = 0
	var v16 string = ""
	for {
		if (v15 >= 2) {
			break
		}
		if (v15 == 0) {
			v15, v16 = 1, v4
			continue
		}
		v15, v16 = (v15 + 1), ((v16 + ", ") + v13[v15])
		continue
	}
	return (("record { " + v16) + " }")
}
```

Nothing in the second asks what `v0` and `v1` are: `born` goes through `strconv.Itoa` and `name`
between quotes, each decided before the program existed. But the table of two texts and the loop
that puts a comma between them are there, as written. The answer is the same and the work is a
little more. A function for every set costs what its arms cost.

**A body for each set.** `show.text` at ten sets is ten functions, and one more for every part of
each. That is program size and compile time, paid once for each set and never for each call.

**A set is what is in it.** `Ratio = record { num ∈ Int, den ∈ Int }` and `Point = record { num ∈
Int, den ∈ Int }` are one set with two names, and no arm can tell them apart. So `show` cannot
write a ratio as `3/4` because it "is a `Ratio`", and `raised` cannot leave a year alone because
it "is a `Year`". Where a program wants that, it says so in the value: a variant `'pay(Int)`
differs from `'year(Int)`, and the variant's arm is handed the name.

**A set with a condition has no arm.** [§51.1](type-set.md#a-type-is-a-set) gave a function a set written with a condition,
the even numbers. A function that only moves its elements about takes it. One that goes by the
cases of its set does not:

<!-- file docs/book/code/sets/no-condition.oro -->
```oro
use io

fn kind(S, x ∈ S) (String) { case S { Int -> "a number"; String -> "a text" } }

export fn main() { io.print_line(kind(set { x ∈ Nat : x % 2 == 0 }, 4)) }
```

<!-- gen go docs/book/code/sets/no-condition.oro -->
```
oro: main, line 5: kind is given a set with a condition, which is not built for it: it goes by the cases of its set, says in its body that a value is in it, or is a function of the logic that calls itself and asks of its whole set (ADR 0319)
```

The even numbers are numbers, and `kind(Nat, 4)` is the call to write.

## What to remember

- **A claim is owed by each function that is made**, of its own arm.
- **It costs what the arms cost.** The choosing is free, and there is a body for each set.
- **A set is what is in it.** Two names for one set are one set.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#a-function-for-every-set).

Next: [chapter 63](notations.md), Notations.
