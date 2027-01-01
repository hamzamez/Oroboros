# 64. Grammars

A notation is a function from a text to a value, run while compiling ([chapter 63](notations.md)). The
notation most worth having is one that makes notations: a grammar. This chapter writes one, reads
JSON with nine lines of it, and lets a block hold the program's own names.

The examples are in [code/notation/](code/notation/). `go run docs/book/check.go docs/book/grammars.md` re-runs every block.

## 64.1 A grammar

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
their events, and kept the sums. Nothing here is special to grammars. It is [chapter 9](loop.md)'s rule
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
note: main: 71 of 71 integer operations bounded; 5 of 6 loop(s) proven terminating
```

Run with no argument it adds up `[1, 2]`. Run as `asked "[40,2]"` it prints 42. Now the Go holds a
parser: the grammar, turned into a few short tables of bytes, and the loop of a small machine
that follows them. That is what `peg` computed. The text of the grammar, and the code that read
it, are not in the program. Every operation is proven inside the word, and five loops of six
are proven to end. The one that is not is the machine's own: how long a parse runs depends on the
grammar it was handed, and the compiler does not reason about that. [Chapter 9](loop.md) said to look
again at a loop the count does not vouch for, and this is one.

### A grammar that is wrong

A grammar is a text in a notation, so [§63.6](notations.md#a-text-that-is-wrong) applies to it. An extra parenthesis:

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

## 64.2 JSON in nine lines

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
language may ([chapter 9](loop.md)). The circle is a property of the text being described, a list inside a
list inside a list, and it lives in the parsing machine's own stack when it runs. And the `string`
line says: a quote, then any number of either a backslash with whatever follows it, or any byte
that is not a quote or a backslash, then a quote.

`measure` counts the times `value` opens (it is definition 2, so a 4), and goes one deeper each
time an `object` (3, so 6 and 7) or an `array` (5, so 10 and 11) opens. Ada's record holds nine
values, three brackets deep. The second text has a comma with nothing after it, which JSON
forbids, so it is not JSON.

And both notations of this chapter are at work together. The JSON is full of quotes, which would
each need a backslash inside a string. In a `text #{ … }#` block they are just quotes.

## 64.3 A block that uses the program's names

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

## What to remember

- **`pub notation k(w ∈ String, of) { … }`** lets the block hold the program's expressions:
  `of(a, e)` is what the program calls bytes `a` to `e - 1` of the text. What the text alone decides
  is worked out while compiling, and the notation decides what each expression's value becomes.
- **`peg { … }`** is a grammar: `rule`, `token` and `skip`, with `/`, `*`, `+`, `?`, `!`, `&`.
  `grammar.parse(g, bytes)` answers whether the text fits and the events of its rules, which a
  loop folds into whatever the program wants.
- **A text known while compiling is parsed while compiling**, like any loop over known values.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#notations).

Next: Part 6, Hosts and targets, which begins with [chapter 65](targets.md).