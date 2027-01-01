# 21. Maps

A table answers one kind of question: *what is at position 7?* Most of the questions a program
asks are not about positions. How many times have I seen this word? What is the name for error
404? Have I met this customer number before? The thing you have in your hand is not a place in
a row. It is a number from anywhere, or a piece of text.

[Chapter 18](state.md) ended with a buffer and a count beside it. This chapter is one more
kind of state, built on that one, and it is the data structure programs lean on more than any
other except the table itself. So the question is: **how does a program find something by what
it is, and not by where it was put?**

The answer is three sentences.

> **A map is a table whose positions are keys you choose**: integers from anywhere, or text.
> `m[k] := v` stores, and `m[k]` looks up.
>
> **A lookup can miss**, so its answer is `'some(v)` or `'none`, and a `case` answers for both.
>
> **A map is made with room for a stated number of keys, `map(c)`**, and every store is proven
> to have room.

Along the way: the answer every language gives when a key is missing and why most of them are
wrong, an IBM memorandum from 1953, the one web request that, it was shown in 2011, could stall most of the web's servers,
and the program a map was invented for, counting words.

The examples are in [code/state/](code/state/), with [chapter 18](state.md)'s. `go run docs/book/check.go
docs/book/maps.md` re-runs every block.


## 21.1 A table with keys you choose

A table's positions are 0, 1, 2, … in a row. Often the thing you want to look up *by* is not
like that: a customer number, an error code, a year. A **map** is a table whose positions,
called **keys**, are whatever integers you put in, or whatever strings (below).

<!-- file docs/book/code/state/map.oro -->
```oro
use io

fn look(m, k) { case m[k] { 'some(v) -> v; 'none -> -1 } }

export fn main() {
    m = {
        var m := map(8)
        m[42] := 1
        m[7] := 2
        m[42] := 3
        m
    }
    io.print_int(look(m, 42))
    io.print_int(look(m, 7))
    io.print_int(look(m, 5))
    io.print_int(len(m))

    codes = map { 200 : 1, 404 : 2, 500 : 3 }
    io.print_int(look(codes, 404))
    io.print_int(look(codes, 418))
}
```

<!-- run go docs/book/code/state/map.oro -->
```
3
2
-1
2
2
-1
```

- **`var m := map(8)`** is an empty map buffer with room declared for 8 keys.
- **`m[42] := 1`** stores under the key 42. A second store under the same key replaces the
  first, so `m[42]` ends as 3 and the map has two keys, not three.
- **`map { 200 : 1, 404 : 2, 500 : 3 }`** writes a map out, as `array { … }` writes a table.
- **`m[k]`** looks a key up, and here is the difference from a table.

A table's positions are known from its length, so the compiler can *prove* `t[i]` is there.
A map's keys are whatever was stored, and nothing can know while compiling whether 418 is
among them. So `m[k]` does not give a value. It gives [chapter 11](data.md)'s "something or nothing":
**`'some(v)`** if the key is there, **`'none`** if it is not. You cannot use the answer
without a `case`, and the `case` must say what to do about `'none`. `look` says "−1".

[Chapter 14](tables.md) called a table a function on its positions. A map is a function on its keys, and
each kind of function pays for "is this argument allowed?" in its own way:

| | defined on | how you know the argument is allowed |
|---|---|---|
| a function | every member of its parameter's set | the caller proves it, while compiling |
| a table | positions 0 to len − 1 | you prove `0 <= i < len`, while compiling |
| a map | the keys stored | you cannot know: the answer is `'some` or `'none`, at run time |

That third row is where other languages each made a choice, and it is instructive how different
the choices are:

| | a lookup of a key that is not there |
|---|---|
| Python | stops the program with `KeyError`, unless you wrote `m.get(k)`, which gives `None` |
| Java | gives `null`, which is also what it gives for a key stored *with* `null` |
| Go | gives the zero value, so a missing count and a stored count of 0 look the same unless you ask for the second result, `v, ok := m[k]` |
| JavaScript, an object used as a map | gives `undefined`, except for keys such as `"constructor"` and `"toString"`, which every object has without your storing them |
| C++ | `m[k]` *inserts* the key with a default value, so looking can change the map |

Each of these is a way of answering a question that has two answers with a type that has room
for one. The bugs are the ones you would expect: a null used as if it were a value, a zero
believed, a web form with a field named `constructor`, a map that grew because someone printed
it. Go's two-result form and Python's `get` are the honest versions, and both are optional. Here
the two-answer form is the only one there is.

### Keys of one kind, values of one kind

A map's keys are integers or they are strings. One map does not have both:

<!-- file docs/book/code/state/no-key-kinds.oro -->
```oro
use io

export fn main() {
    var m := map(8)
    m[1] := 10
    m["two"] := 20
    io.print_int(len(m))
}
```

<!-- gen go docs/book/code/state/no-key-kinds.oro -->
```
oro: main, line 6: a key is String, and every key of this map is in Int
```

The first store made it a map of integer keys, and the second is refused where it stands. A
lookup is asked the same question, so `m["one"]` in that program has the same refusal: a
string is not a key that might be missing from a map of integers, it is a key the map cannot
have. JavaScript is the cautionary tale. An object used as a map turns every key into a
string, so `m[1]` and `m["1"]` are one entry, and a program that kept an account under the
number and a note under the text has kept one of the two.

The values are of one kind too:

<!-- file docs/book/code/state/no-value-kinds.oro -->
```oro
use io

export fn main() {
    m = map { 1 : "one", 2 : 2 }
    io.print_int(len(m))
}
```

<!-- gen go docs/book/code/state/no-value-kinds.oro -->
```
oro: main, line 4: a map's values are of one sort, and the value of its row 1 is a String and the value of its row 2 an integer (maps.md: a map is a finite function, its keys of one set and its values of one)
```

Whoever looks a key up gets `'some(v)` and must know what `v` is without knowing which key
it was. (A *sort* is the compiler's word for a kind of value: integer, string, truth value.
The rows are counted from 1, as written.)

And a map written out gives each key once. A map answers one value at a key, so two rows with one
key would have to be one row, and the compiler will not choose which:

<!-- file docs/book/code/state/no-key-twice.oro -->
```oro
use io

export fn main() {
    m = map { 1 : 10, 2 : 20, 1 : 30 }
    io.print_int(len(m))
}
```

<!-- gen go docs/book/code/state/no-key-twice.oro -->
```
oro: main, line 4: a map written out has each key once, and 1 is there twice (docs/spec/maps.md §3.1)
```

It is [chapter 13](records.md)'s rule for a record, "each label once", for the same reason. Where the keys are the
program's values, that they differ is owed like any other claim:

<!-- part docs/book/code/state/no-keys-alike.oro -->
```oro
export fn pair(a ∈ 0..9, b ∈ 0..9) (Int) {
    m = map { a : 10, b : 20 }
    len(m)
}
```

<!-- gen go docs/book/code/state/no-keys-alike.oro -->
```
oro: pair, line 4: a map written out has each key once, and a and b are two of its keys, and a != b does not follow
  known: 0 <= a, a <= 9, 0 <= b, b <= 9
  false at: a = 0, b = 0
  run at a = 0, b = 0: false there
```

With `where a != b` in `pair`'s header it compiles. (A store, `m[k] := v`, is another matter: a second
store at a key replaces the first, [§21.2](#the-capacity-is-a-promise).)

A function that takes a map says both kinds in its header, `Map(String, Int)`, and a call is
held to it:

<!-- file docs/book/code/state/no-map-claim.oro -->
```oro
use io

fn count(m ∈ Map(String, Int)) (Int) { len(m) }

export fn main() {
    var m := map(8)
    m[1] := 10
    io.print_int(count(m))
}
```

<!-- gen go docs/book/code/state/no-map-claim.oro -->
```
oro: main, line 8: count's m: m is Map(Int, Int), but Map(String, Int) is required here
```

<!-- file docs/book/code/state/lookup.oro -->
```oro
export fn lookup(k ∈ 0..1000) (Int) {
    m = map { 1 : 10, 2 : 20, 5 : 50 }
    case m[k] { 'some(v) -> v; 'none -> 0 }
}
```

<!-- gen go docs/book/code/state/lookup.oro -->
```go
func StateLookup(v0 int) int {
    v7 := map[int]int{1: 10, 2: 20, 5: 50}
    v9, ok8 := v7[v0]
    v8 := 1
    if ok8 {
        v8 = 0
    }
    if (v8 == 0) {
        return v9
    }
    return 0
}
```

<!-- gen browser docs/book/code/state/lookup.oro -->
```js
export function stateLookup(v0) {
    const v7 = {1: 10, 2: 20, 5: 50};
    const r1 = v7[v0];
    const v8 = r1 === undefined ? 1 : 0;
    const v9 = r1 ?? 0;
    if ((v8 === 0)) {
        return v9;
    }
    return 0;
}
```

The key you ask for may be any integer at all, even one that no key of the map could be. A
web server's reply carries a number, and this is what some of them mean:

<!-- file docs/book/code/state/any-key.oro -->
```oro
use io

fn name(codes, n ∈ Int) (String) {
    case codes[n] { 'some(s) -> s; 'none -> "no such code" }
}

export fn main() {
    codes = map { 200 : "OK", 404 : "Not Found", 418 : "I'm a teapot" }
    io.print_line(name(codes, 404))
    io.print_line(name(codes, 10^30 + 404))
}
```

<!-- run go docs/book/code/state/any-key.oro -->
```
Not Found
no such code
```

A map's keys are held in machine words. 10³⁰ + 404 fits in none, so it is no key of this map or of any other,
and the honest answer is `'none`. (A language that cut the number down to its word first would look up some other
key, and might find it.) To *store* under a key you must show that it is a word.

On Go a map is Go's own `map`, and the lookup is Go's two-result form, `v, ok := m[k]`, which
is the same "something or nothing" with the flag carried beside the value. JavaScript has
nothing of the kind: a missing key gives `undefined`, and the compiler turns that into the
flag, and the value into 0, what Go's `v` holds for a missing key. A `'none` has no value, but
its place holds the same 0 wherever a `'none` comes from, so two `'none`s compare equal
([chapter 11](data.md)) whether one was looked up and the other written.

A map is filled the way [§19.1](buffers.md#building-a-table-in-place)'s histogram was, and it removes the histogram's restriction to
digits. Count how often each value occurs, whatever the values are:

<!-- file docs/book/code/state/tally.oro -->
```oro
use io

fn look(m, k) { case m[k] { 'some(v) -> v; 'none -> 0 } }

fn tally(t) {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> m
        else -> {
            c = look(m, t[i])
            m[t[i]] := if 0 <= c && c < 1000000 { c + 1 } else { c }
            again(i + 1)
        }
    }
}

export fn main() {
    m = tally(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })
    io.print_int(len(m))
    io.print_int(look(m, 5))
    io.print_int(look(m, 7))
    ks = keys(m)
    loop j = 0 {
        j < len(ks) -> { io.print_int(ks[j]); again(j + 1) }
        else -> io.print_line("end")
    }
}
```

<!-- run go docs/book/code/state/tally.oro -->
```
7
3
0
1
2
3
4
5
6
9
end
```

Seven different values, 5 seen three times, 7 never. `look(m, t[i])` reads the count so far
(0 if the key is new), and the store writes it back one higher. The `if` around `c + 1` is
[chapter 9](loop.md)'s stated bound, how high a count may go before it stops counting. Here it is caution and
not need: the loop bounds the count by itself, and [§21.3](#words-as-keys) counts without one.

**`keys(m)`** is a table of the map's keys, **in ascending order**. That is a decision worth
knowing. Most languages hand back a map's keys in whatever order their hash table happens to
hold them, and it differs from run to run and from one machine to another: Go even shuffles
it on purpose so that nobody relies on it. A program whose output depended on that order
would not mean one thing. Sorted keys cost a sort, and the same program prints the same lines
everywhere.

On windows there is no map to borrow: the target is LLVM, and LLVM has integers and memory.
The compiler builds the map from a table and the program does not change:

<!-- run windows docs/book/code/state/tally.oro -->
```
7
3
0
1
2
3
4
5
6
9
end
```

## 21.2 The capacity is a promise

The 16 in `map(16)` is the most keys the map will ever hold. Go's maps and JavaScript's
grow without limit, so why say it? Because "without limit" is not something a program can be
held to. A bound is: it is the number an attacker cannot push you past ([§21.3](#words-as-keys) has the story), the
number that sizes whatever the map's contents are copied into, and the one thing about a map
the compiler can prove before the program runs.

The bound is not the map's size in memory. On a target with no map of its own, Windows, the
compiler builds one from a table of this language's, and that table starts small, sixteen
places, and doubles as keys arrive. `map(2^20)` holding five hundred words costs what five
hundred words cost. What the bound promises is where the doubling stops.

And a promise in this language is proven. Three keys do not go into a map of two:

<!-- file docs/book/code/state/no-full.oro -->
```oro
use io

export fn main() {
    var m := map(2)
    m[1] := 10
    m[2] := 20
    m[3] := 30
    io.print_int(len(m))
}
```

<!-- gen go docs/book/code/state/no-full.oro -->
```
oro: main, line 7: a map's capacity requires len(m) < 2, which does not follow
```

Line 7 is the third store. Before each
store the compiler must know that there is room: that the map holds fewer keys than its
capacity. It counts. An empty map has none, and a store adds at most one: at most, because
storing to a key already present adds nothing. After two stores there may be two, and two
is not less than two.

In a loop the count is the loop's:

<!-- file docs/book/code/state/distinct.oro -->
```oro
export fn distinct(t ∈ Array(0..10^6)) (Int) where len(t) <= 16 {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> len(m)
        else -> { m[t[i]] := 1; again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/state/distinct.oro -->
```go
note: distinct: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func StateDistinct(v0 []uint32) int {
    v5 := make(map[int]int, 16)
    var v8 int = 0
    v9 := v5
    var v7 int
    for ; ; v8 = (v8 + 1) {
        if (v8 >= len(v0)) {
            v7 = len(v9)
            break
        }
        v9[int(v0[v8])] = 1
        continue
    }
    return v7
}
```

How many different values are in a table? Store each as a key and count the keys. The
header says the table has at most 16 values. After `i` trips the map has at most `i` keys
(the compiler finds that for itself: it is true at the start and each trip keeps it), `i`
is less than `len(t)` inside the arm, and `len(t)` is at most 16. So there is room, every
time, and the Go has no test for it. `make(map[int]int, 16)` is Go being told the size in
advance.

Let the table be one longer and the same loop is refused:

<!-- file docs/book/code/state/no-distinct.oro -->
```oro
export fn distinct(t ∈ Array(0..10^6)) (Int) where len(t) <= 17 {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> len(m)
        else -> { m[t[i]] := 1; again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/state/no-distinct.oro -->
```
oro: distinct, line 5: a map's capacity requires len(m) < 16, which does not follow
  known: 0 <= i, i <= 16, i < len(t), len(t) <= 17
  false at: i = 16, len(t) = 17
```

Seventeen different values would be seventeen keys. When nothing bounds the input, ask the
map itself, and decide what the program does when it is full:

<!-- file docs/book/code/state/distinct-guard.oro -->
```oro
export fn distinct(t ∈ Array(0..10^6)) (Int) {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> len(m)
        len(m) < 16 -> { m[t[i]] := 1; again(i + 1) }
        else -> -1
    }
}
```

<!-- gen go docs/book/code/state/distinct-guard.oro -->
```go
note: distinct: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
```

`len(m) < 16` is the fact the store needs, tested where it is needed, and the `else` arm is
the program's answer to "too many": here −1. That is not a way round the rule. It is what
the rule is for: the question "what if there are more than I planned for?" has to be
answered by somebody, and the only choice is whether it is answered in the source or
discovered in production.

`tally` above needed neither a header nor a test, because it is called on a table written
out in the program, eleven values long, and the compiler can count to eleven.

A map's values may be records, read with [chapter 13](records.md)'s dot after the `case` has found one:

<!-- file docs/book/code/state/mapped.oro -->
```oro
use io

set Stock = record { count ∈ 0..1000, price ∈ 0..100 }

fn value(m, k) { case m[k] { 'some(s) -> s.count * s.price; 'none -> -1 } }

export fn main() {
    m = {
        var m := map(4)
        m[7] := record { count : 3, price : 20 }
        m[9] := record { count : 10, price : 5 }
        m[7] := record { count : 4, price : 20 }
        m
    }
    io.print_int(value(m, 7))
    io.print_int(value(m, 9))
    io.print_int(value(m, 8))
}
```

<!-- run go docs/book/code/state/mapped.oro -->
```
80
50
-1
```

<!-- run windows docs/book/code/state/mapped.oro -->
```
80
50
-1
```

Item 7 was written twice, and the second record replaced the first: 4 at 20 is 80. Go keeps the
records as `struct`s in its own `map`; Windows, which has no map of its own, keeps each record's
two parts side by side in the slots of a table the program's own code manages.

A map can be read while it is still being filled, and that is what makes it a **memo**: a table
of answers already found. The Collatz map sends an even n to n/2 and an odd one to 3n + 1, and
the number of steps to reach 1 obeys L(2k) = L(k) + 1. So for an even n the answer is one more
than the one already stored for n/2:

<!-- file docs/book/code/state/memo.oro -->
```oro
use io

fn steps(n ∈ 1..100) (Nat) {
    loop x = n, k = 0 {
        x > 1 && k < 1000 && x < 100000000 -> again(if x % 2 == 0 { x / 2 } else { 3 * x + 1 }, k + 1)
        else -> k
    }
}

export fn main() {
    var m := map(32)
    m[1] := 0
    loop n = 2 {
        n <= 20 -> {
            l = if n % 2 == 0 {
                case m[n / 2] { 'some(x) -> if x < 1000 { x + 1 } else { x }; 'none -> steps(n) }
            } else { steps(n) }
            m[n] := l
            again(n + 1)
        }
        else -> ()
    }
    io.print_int(case m[9] { 'some(x) -> x; 'none -> -1 })
    io.print_int(case m[18] { 'some(x) -> x; 'none -> -1 })
}
```

<!-- run go docs/book/code/state/memo.oro -->
```
19
20
```

<!-- run windows docs/book/code/state/memo.oro -->
```
19
20
```

Each pass reads `m[n / 2]` and then stores `m[n]`. The read changes nothing, so the map after it
is the map before it, and the store is proven to have room: one key per pass, nineteen passes,
32 places. L(9) = 19 was computed by `steps`, and L(18) = 20 was found in the map.

The values need not be small. How many different trees can be made with n forks, when left and right
matter? With none there is one, the empty tree. Otherwise choose how many of the other n − 1 forks go left,
and the rest go right: C(n) is the sum of C(i) · C(n − 1 − i). The numbers are called after Eugène Catalan,
who wrote about them in 1838, and each needs all the ones before it, which is what a memo is for:

<!-- file docs/book/code/state/catalan.oro -->
```oro
use io

fn get(m, i) { case m[i] { 'some(x) -> x; 'none -> 0 } }

export fn main() {
    var m := map(256)
    m[0] := 1
    loop n = 1 {
        n > 200 -> ()
        else -> {
            c = loop i = 0, s = 0 {
                i >= n -> s
                else -> again(i + 1, s + get(m, i) * get(m, n - 1 - i))
            }
            m[n] := c
            again(n + 1)
        }
    }
    io.print_int(get(m, 3))
    io.print_int(get(m, 20))
    io.print_int(get(m, 200))
}
```

<!-- run go docs/book/code/state/catalan.oro -->
```
5
6564120420
512201493211017079467541693136328292324432464582475861864920694407578768023144072628540276213813397768975366156750120
```

Nothing in the program says that the values outgrow a word, and they do, before n is 40. A map's values are
held as a table's elements are: in words where the compiler proves that every value stored is one, and as
integers of any size where it cannot. Here Go's map is a `map[int]*big.Int`.

<!-- run windows docs/book/code/state/catalan.oro -->
```
5
6564120420
512201493211017079467541693136328292324432464582475861864920694407578768023144072628540276213813397768975366156750120
```

Two maps are equal when they have the same keys and the same value at each: the diagonal again,
for a function defined on finitely many keys. The order the keys went in is not part of it:

<!-- file docs/book/code/state/same-map.oro -->
```oro
use io

fn pair(a ∈ 1..3, b ∈ 1..3) {
    var m := map(8)
    m[a] := 10 * a
    m[b] := 10 * b
    m
}

fn yes(b ∈ Bool) (String) { if b { "equal" } else { "different" } }

export fn main() {
    io.print_line(yes(pair(1, 2) == pair(2, 1)))
    io.print_line(yes(pair(1, 2) == pair(1, 3)))
    io.print_line(yes(pair(2, 2) == pair(2, 2)))
}
```

<!-- run go docs/book/code/state/same-map.oro -->
```
equal
different
equal
```

<!-- run windows docs/book/code/state/same-map.oro -->
```
equal
different
equal
```

Go compares with `maps.Equal` and the JVM with its map's `equals`. On Windows a map is a table
of places, and where a key lands depends on what was inserted before it, so two equal maps can
be two different tables: there `==` is a loop in the language, over the keys of one, looking
each up in the other, after comparing how many keys each has.

## 21.3 Words as keys

A key may also be a string, and then a map counts words:

<!-- file docs/book/code/state/words.oro -->
```oro
use io

fn count(ws ∈ Array(String)) where len(ws) <= 100 {
    var m := map(100)
    loop i = 0 {
        i >= len(ws) -> ()
        else -> {
            m[ws[i]] := (case m[ws[i]] { 'some(n) -> n; 'none -> 0 }) + 1
            again(i + 1)
        }
    }
    m
}

fn show(m, k) { io.print_line(k ++ " " ++ (case m[k] { 'some(n) -> decimal(n); 'none -> "never" })) }

export fn main() {
    m = count(array { "the", "cat", "saw", "the", "toString", "the" })
    show(m, "the")
    show(m, "toString")
    show(m, "constructor")
    ks = keys(m)
    loop i = 0 {
        i >= len(ks) -> ()
        else -> { io.print(ks[i] ++ " "); again(i + 1) }
    }
    io.print_line("")
}
```

<!-- run go docs/book/code/state/words.oro -->
```
the 3
toString 1
constructor never
cat saw the toString
```

<!-- run windows docs/book/code/state/words.oro -->
```
the 3
toString 1
constructor never
cat saw the toString
```

`toString` and `constructor` are there on purpose. On JavaScript the first dictionary anyone
reaches for is an object, and an object answers for names nobody stored: `m["constructor"]` is
a function. The word was never counted, and a program that asked would be told it was. The
language's map answers for what was stored and for nothing else, on every host: Go's
`map[string]int`, the JVM's `HashMap`, JavaScript's `Map`, and on Windows the program's own
table, where a word is found by a **hash**, a number computed from its letters, so that two
equal words begin looking in the same place. `keys` are in the order on strings ([chapter 8](text.md)).

Nothing here needed a guard. A count starts at 1 and grows by one each time round, and the loop
goes round at most a hundred times, so `n + 1` is proven: what is read back from a map is
bounded by what was stored in it.

**Some history.** Hashing is Hans Peter Luhn's idea, in an IBM memorandum of January 1953, for
finding a word by arithmetic on its letters; Arnold Dumey printed it first, in 1956. The hash
here is Fowler, Noll and Vo's (1991), a multiplication and an exclusive or for each byte.

A hash table is fast only while its keys land in different places, and somebody who knows the
hash function can choose keys that do not. In December 2011 two researchers showed that a single
web request carrying a few hundred kilobytes of chosen form-field names would keep a server busy
for minutes, on PHP, Java, Python, Ruby and most of the rest at once, because every one of them
put the names into a hash table with a function anyone could read. The languages answered by
mixing a secret, chosen when the program starts, into the hash. On Go, Java and JavaScript the
map here is the host's own and has the host's defences. On Windows it is the table described
above, with a plain FNV, and a program that takes its keys from strangers should bound how many
it accepts, which `map(c)` makes it say anyway.

A key of any other kind is refused:

<!-- file docs/book/code/state/no-bool-key.oro -->
```oro
export fn flags(b ∈ Bool) (Int) {
    var m := map(4)
    m[b] := 1
    len(m)
}
```

<!-- gen go docs/book/code/state/no-bool-key.oro -->
```
oro: flags, line 3: a map's key is an integer or a string, and b is Bool: a lookup needs a dictionary whose equality is the key's on every target, built for the two alone (maps.md §2, ADR 0189)
```

## 21.4 Two numbers that add up

The best-known small problem a map solves is the first one on the list every programmer
practises from before an interview: *given some numbers and a target, find two of them that add
up to the target.* The obvious program tries every pair, which for a million numbers is half a
trillion additions. The map makes it one pass. Walk the numbers once, and at each ask: *have I
already seen the number that would complete this one?* If the target is 9 and this number is 7,
the question is whether 2 has gone by.

<!-- file docs/book/code/state/two-sum.oro -->
```oro
use io

// the positions of two elements that add up to t, or (-1, -1)
fn two_sum(a ∈ Array(0..1000), t ∈ 0..2000) (-1..1000, -1..1000) {
    var seen := map(16)
    var first := -1
    var second := -1
    loop j = 0 {
        j < len(a) && j < 16 && first < 0 -> {
            case seen[t - a[j]] {
                'some(i) -> { first := i; second := j }
                'none -> ()
            }
            seen[a[j]] := j
            again(j + 1)
        }
        else -> ()
    }
    (first, second)
}

fn show(a ∈ Array(0..1000), t ∈ 0..2000) {
    (i, j) = two_sum(a, t)
    io.print_line(decimal(t) ++ ": " ++ decimal(i) ++ " " ++ decimal(j))
}

export fn main() {
    a = array { 2, 7, 11, 15 }
    show(a, 9)
    show(a, 26)
    show(a, 22)
    show(a, 5)
}
```

<!-- run go docs/book/code/state/two-sum.oro -->
```
9: 0 1
26: 2 3
22: 1 3
5: -1 -1
```

<!-- run windows docs/book/code/state/two-sum.oro -->
```
9: 0 1
26: 2 3
22: 1 3
5: -1 -1
```

`seen` maps each number met so far to the position it was met at. At position `j` the program
looks up `t - a[j]`, the number that would complete this one. `'some(i)` means it went by at
position `i`, and the pair is found; `'none` means not yet. Either way this number is then
stored, for whoever comes later. 2 + 7 is 9, at positions 0 and 1. 11 + 15 is 26. 7 + 15 is 22.
Nothing here adds up to 5, and the answer for that is the pair of −1s the cells started with.

Three small things, each from an earlier section.

- **The key may be negative.** With a target of 5 and the number 15 the lookup is at −10. No
  such key was ever stored, the answer is `'none`, and nothing needed guarding. A table could
  not be asked that question at all.
- **`j < 16` is the room.** The map was made for sixteen keys and one is stored per trip, so
  the guard is what proves each store fits ([§21.2](#the-capacity-is-a-promise)). A real version would take the capacity
  from the table's length.
- **`first < 0` stops at the first pair.** A `loop` has no `break`; the condition for going on
  says it.

The quadratic program and this one give the same answers, and `examples/map/twosum.oro` in the
repository runs both on every target and counts the agreements.

## What to remember

- **A map is a table with keys you choose, integers or strings.** `m[k] := v` stores, `m[k]`
  gives `'some(v)` or `'none`, `keys(m)` is the keys in ascending order, `len(m)` how many.
- **One map, one kind of key and one kind of value.** A store or a lookup with another kind
  of key is refused.
- **A lookup that might miss says so.** There is no default value and no error at run time;
  the `case` on the answer is where the program says what a missing key means.
- **`map { k : v, … }` is a map written out**, each key once, and `var m := map(c)` one you fill, in a scope,
  as a buffer is filled.
- **`map(c)` holds at most `c` keys, and each store is proven to have room**: from a bound on
  the input, or under `len(m) < c`.
- **Ask the map the question whose answer you want next.** Two Sum looks up the number that
  would complete the one in hand, and one pass replaces every pair.
- **A value read back is bounded by what was stored**, so a count kept in a map needs no guard
  where the loop that counts is the loop that bounds it.

## Exercises

1. A shop's stock is a map from an item's number to how many are left. Write it out for three
   items, and print what is left of one that is there and of one that is not.
2. Write `times`, how often a digit stands in a table of digits, by counting every digit into a
   map and looking one up at the end.

### Answers

<!-- file docs/book/code/state/ex-stock.oro -->
```oro
use io

fn show(found) {
    case found {
        'some(n) -> io.print_int(n)
        'none -> io.print_line("no such item")
    }
}

export fn main() {
    stock = map { 101 : 7, 202 : 0, 303 : 12 }
    show(stock[202])
    show(stock[999])
}
```

<!-- run go docs/book/code/state/ex-stock.oro -->
```
0
no such item
```

None left and no such item are two answers, and a map keeps them apart: the first is `'some(0)`.

<!-- file docs/book/code/state/ex-seen.oro -->
```oro
use io

fn times(t ∈ Array(0..9), x ∈ 0..9) (Int) where len(t) <= 100 {
    var seen := map(10)
    loop i = 0 {
        i < len(t) -> {
            seen[t[i]] := case seen[t[i]] { 'some(c) -> c + 1; 'none -> 1 }
            again(i + 1)
        }
        else -> case seen[x] { 'some(c) -> c; 'none -> 0 }
    }
}

export fn main() {
    io.print_int(times(array { 3, 1, 3, 3 }, 3))
    io.print_int(times(array { 3, 1, 3, 3 }, 5))
}
```

<!-- run go docs/book/code/state/ex-seen.oro -->
```
3
0
```

There are ten digits, so a map of ten keys always has room, and that is the promise `map(10)`
makes.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#maps).

Next: [chapter 22](map-values.md), A map as a value, and taking a key out.
