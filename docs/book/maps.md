# 16. Maps

A table answers one kind of question: *what is at position 7?* Most of the questions a program
asks are not about positions. How many times have I seen this word? What is the name for error
404? Have I met this customer number before? The thing you have in your hand is not a place in
a row. It is a number from anywhere, or a piece of text.

[Chapter 15](state.md) ended with a buffer and a count beside it. This chapter is one more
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

The examples are in [code/state/](code/state/), with [chapter 15](state.md)'s. `go run docs/book/check.go
docs/book/maps.md` re-runs every block. Checked 2026-12-23.

---

## 16.1 A table with keys you choose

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

It is [chapter 12](records.md)'s rule for a record, "each label once", for the same reason. Where the keys are the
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
store at a key replaces the first, [§16.2](#the-capacity-is-a-promise).)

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

A map is filled the way [§15.3](state.md#building-a-table-in-place)'s histogram was, and it removes the histogram's restriction to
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
[chapter 13](loop.md)'s stated bound, how high a count may go before it stops counting. Here it is caution and
not need: the loop bounds the count by itself, and [§16.3](#words-as-keys) counts without one.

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

## 16.2 The capacity is a promise

The 16 in `map(16)` is the most keys the map will ever hold. Go's maps and JavaScript's
grow without limit, so why say it? Because "without limit" is not something a program can be
held to. A bound is: it is the number an attacker cannot push you past ([§16.3](#words-as-keys) has the story), the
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

A map's values may be records, read with [chapter 12](records.md)'s dot after the `case` has found one:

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

## 16.3 Words as keys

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
equal words begin looking in the same place. `keys` are in the order on strings ([chapter 10](text.md)).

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

## 16.4 Two numbers that add up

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
  the guard is what proves each store fits ([§16.2](#the-capacity-is-a-promise)). A real version would take the capacity
  from the table's length.
- **`first < 0` stops at the first pair.** A `loop` has no `break`; the condition for going on
  says it.

The quadratic program and this one give the same answers, and `examples/map/twosum.oro` in the
repository runs both on every target and counts the agreements.

## 16.5 A map as a value

A map made in a scope and handed out of it is a value, as a table is ([chapter 15](state.md)): it is read
and never changes. A definition given one may read it. It may not store into it:

<!-- file docs/book/code/state/no-map-store.oro -->
```oro
use io

fn add(m ∈ Map(Int, Int), k ∈ Int) { m[k] := 1 }

export fn main() {
    var m := map(16)
    add(m, 3)
    io.print_int(len(m))
}
```

<!-- gen go docs/book/code/state/no-map-store.oro -->
```
oro: add, line 3: `:=` writes a `var`, and the place written here, a map, is none: a name bound with `=` is a value, which never changes (ADR 0047). Declare it with `var x := …` where it is bound, or bind the new value to a new name
```

`m` in `add` is a parameter bound to a value. To be written, a map is lent, `inout`, as a
buffer is ([§15.6](state.md#lending-a-buffer)); and a map *value* put into a `var` is a copy of it, which the program may
then write while the value stays as it was:

<!-- file docs/book/code/state/map-value.oro -->
```oro
use io

// how often each word of a list occurs
fn tally(ws ∈ Array(String)) {
    var m := map(16)
    loop i = 0 {
        i >= len(ws) || len(m) >= 16 -> m
        else -> { m[ws[i]] := (case m[ws[i]] { 'some(n) -> n; 'none -> 0 }) + 1; again(i + 1) }
    }
}

fn count(m ∈ Map(String, Int), w ∈ String) (Int) { case m[w] { 'some(n) -> n; 'none -> 0 } }

fn bump(m ∈ Map(String, Int) inout, w ∈ String) { m[w] := count(m, w) + 1 }

export fn main() {
    before = tally(array { "a", "rose", "is", "a", "rose" })
    var after := before
    bump(after, "rose")
    bump(after, "thorn")
    io.print_line(decimal(count(before, "rose")) ++ " " ++ decimal(len(before)))
    io.print_line(decimal(count(after, "rose")) ++ " " ++ decimal(len(after)))
}
```

<!-- run go docs/book/code/state/map-value.oro -->
```
2 3
3 4
```

<!-- run windows docs/book/code/state/map-value.oro -->
```
2 3
3 4
```

`tally` makes a map in its scope and hands it out: `before` is a value. `count` reads one,
plain. `bump` writes one, lent. `var after := before` is a copy: the two stores into `after`
leave `before` with its two roses and three words. The copy is made where it is first
written, and it is each host's own: Go's `maps.Clone`, the JVM's `HashMap` copied, a
JavaScript `Map` made from the old one. On Windows it is the map's table copied, and for a map
keyed by text each key with it, since a map owns its keys.

Being a value, a map goes where values go, a variant's tag included. An index that was built,
or the news that there is none:

<!-- file docs/book/code/state/lookup-tag.oro -->
```oro
use io

set Lookup = 'index(Map(String, Int)) ∪ 'missing

fn entries(l ∈ Lookup) (Int) {
    case l {
        'index(m) -> len(m)
        'missing -> 0
    }
}

export fn main() {
    io.print_int(entries('index(map { "rose" : 2, "word" : 3 })))
    io.print_int(entries('missing))
}
```

<!-- run go docs/book/code/state/lookup-tag.oro -->
```
2
0
```

The set says both kinds, `Map(String, Int)`, as a header does, and in the `'index(m)` arm `m`
is that map.

## 16.6 Taking a key out

A table of who is connected, a cache of answers, a list of jobs still to do: each of these
loses entries as well as gaining them. A map that could only grow would have to keep a mark
for "gone" beside every value, and would count the gone among its keys for ever. So a key can
be taken out, with `remove(m, k)`. It is written as a call because it is one: `remove` is a
function of the language, and it is *lent* the map, as `bump` was lent it in [§16.5](#a-map-as-a-value).

<!-- file docs/book/code/state/remove.oro -->
```oro
use io

fn here?(m ∈ Map(String, Int), who ∈ String) (Int) { case m[who] { 'some(_) -> 1; 'none -> 0 } }

export fn main() {
    var room := map(8)
    room["ada"] := 1
    room["bob"] := 1
    room["cy"] := 1
    io.print_int(len(room))
    remove(room, "bob")
    remove(room, "dan")
    io.print_int(len(room))
    io.print_int(here?(room, "bob"))
    io.print_int(here?(room, "cy"))
}
```

<!-- run go docs/book/code/state/remove.oro -->
```
3
2
0
1
```

- **`remove(room, "bob")`** takes the key out. The map has two keys, and a lookup of `"bob"`
  answers `'none`, exactly as if it had never been stored.
- **`remove(room, "dan")`** removes a key that is not there, and nothing happens. It is not a
  failure and it is not refused. "Make sure this key is absent" is what the call means,
  and it is true afterwards either way. A program that needs to know whether the key *was*
  there asks first, with a `case` on `m[k]`.

If `remove` could be written in this language, its header would be this one, for every kind of
key `K` and of value `V`:

```oro
fn remove(m ∈ Map(K, V) inout, k ∈ K) ()
```

It answers nothing. All it does is in the word `inout`: the map it was lent is, afterwards, the
same map without `k`. And the header's two claims are checked as any header's are. The key is
one of the map's kind of key:

<!-- file docs/book/code/state/no-remove-key.oro -->
```oro
use io

export fn main() {
    var room := map(8)
    room["ada"] := 1
    remove(room, 7)
    io.print_int(len(room))
}
```

<!-- gen go docs/book/code/state/no-remove-key.oro -->
```
oro: main, line 6: a key is Int, and every key of this map is in String
```

And the map is one that can be lent, which is to say one that can change. A map that is a value
is refused:

<!-- file docs/book/code/state/no-remove-value.oro -->
```oro
use io

fn without(m ∈ Map(String, Int), who ∈ String) (Int) {
    remove(m, who)
    len(m)
}

export fn main() { io.print_int(without(map { "ada" : 1, "bob" : 1 }, "bob")) }
```

<!-- gen go docs/book/code/state/no-remove-value.oro -->
```
oro: without, line 4: `remove` takes an entry out of a map a `var` holds, and what is given here, a map, is a value, which never changes: a name bound with `=`, or a parameter without `inout` (ADR 0047)
```

The message names the two ways out. A parameter *with* `inout` is a map that was lent to you,
and what was lent to you, you may lend on. So the question the list above left open, "was the
key there?", is a function of four lines:

<!-- file docs/book/code/state/leaves.oro -->
```oro
use io

fn leaves(room ∈ Map(String, Int) inout, who ∈ String) (Bool) {
    was = case room[who] { 'some(_) -> true; 'none -> false }
    remove(room, who)
    was
}

export fn main() {
    var room := map(8)
    room["ada"] := 1
    room["bob"] := 1
    io.print_line(if leaves(room, "bob") { "bob left" } else { "bob was not here" })
    io.print_line(if leaves(room, "dan") { "dan left" } else { "dan was not here" })
    io.print_int(len(room))
}
```

<!-- run go docs/book/code/state/leaves.oro -->
```
bob left
dan was not here
1
```

`main` lends its `room` to `leaves`, and `leaves` lends it to `remove`. There is one map all
the way down, and it is `main`'s.

### Two edges

**The map is named.** `remove` takes the name of a `var`, or of an `inout` parameter. A map
that is one part of a record is not lent to it yet:

<!-- file docs/book/code/state/no-remove-field.oro -->
```oro
use io

export fn main() {
    var club := record { name : "chess", members : map { 1 : 10, 2 : 20 } }
    remove(club.members, 1)
    io.print_int(len(club.members))
}
```

<!-- gen go docs/book/code/state/no-remove-field.oro -->
```
oro: main, line 5: `remove` is lent a map by the name of the `var` that holds it, `remove(m, k)` (docs/spec/maps.md §3.4), and this map is given by none: a record's part is not lent yet, and `remove` is given to nobody as a value
```

`club.members` is a map, but it is not the *name* of a `var`: the `var` is `club`, and the
map is a part of the record it holds. Until this is built, a map that loses keys
lives in a `var` of its own, beside the record and not inside it.

**`remove` is a name, and not a word of the language.** `if` and `loop` are words: no program
can have a function called `loop`. `remove` is a function that happens to be there already, so
a program with a `remove` of its own means its own:

<!-- file docs/book/code/state/own-remove.oro -->
```oro
use io

// what is left of n marbles when k are taken, and never less than none
fn remove(n ∈ 0..100, k ∈ 0..100) (0..100) { if n >= k { n - k } else { 0 } }

export fn main() { io.print_int(remove(10, 3)) }
```

<!-- run go docs/book/code/state/own-remove.oro -->
```
7
```

In that file a key cannot be taken out of a map, because `remove` is the marbles' now. A program
that wants both gives its own function another name.

### Does the room come back?

[§16.2](#the-capacity-is-a-promise) said every store is proven to have room. Removing a key makes room, so this ought to
pass:

<!-- file docs/book/code/state/no-remove-room.oro -->
```oro
use io

export fn main() {
    var seats := map(2)
    seats[1] := 10
    seats[2] := 20
    remove(seats, 1)
    seats[3] := 30
    io.print_int(len(seats))
}
```

<!-- gen go docs/book/code/state/no-remove-room.oro -->
```
oro: main, line 8: a map's capacity requires len(seats) < 2, which does not follow
```

It does not, and the reason is honest. After `remove(seats, 1)` the compiler knows the map has
*at most* as many keys as before, and at least one fewer than that. It does not know which,
because it does not track whether a given key is present: the `remove` might have been of a
key that was not there. So what it knows is `len(seats) <= 2`, and the store needs `< 2`. The
room is there when the program runs. Say so with the guard [§16.2](#the-capacity-is-a-promise) taught:

<!-- file docs/book/code/state/remove-room.oro -->
```oro
use io

export fn main() {
    var seats := map(2)
    seats[1] := 10
    seats[2] := 20
    remove(seats, 1)
    if len(seats) < 2 { seats[3] := 30 } else { () }
    io.print_int(len(seats))
    io.print_int(case seats[1] { 'some(v) -> v; 'none -> 0 })
    io.print_int(case seats[3] { 'some(v) -> v; 'none -> 0 })
}
```

<!-- run go docs/book/code/state/remove-room.oro -->
```
2
0
30
```

<!-- run windows docs/book/code/state/remove-room.oro -->
```
2
0
30
```

On Go and in the browser this is the host's own deletion. On Windows the map is this language's
table, and a removed slot is closed up by the entries after it, so a lookup still stops at the
first empty slot and no mark for "gone" is ever stored.

## 16.7 What is not here

What maps do not do today, plainly:

- **Keys are integers and strings.** A key needs `==`, which every first-order value has, and on
  every host a dictionary that decides by it, which is built for those two. A pair, a record or
  a Boolean is no key yet.
- **A header does not say a range for the keys** (below).
- **A value is bounded by its loop, where the loop is.** Counted in one loop it needs no guard;
  a map handed to a function and stored into there is bounded by what that function says.

The keys' range, as the compiler says it. A header claims a map's keys to be integers or to
be strings, and no narrower:

<!-- file docs/book/code/state/no-key-range.oro -->
```oro
export fn digits(m ∈ Map(0..9, Int)) (Int) { len(m) }
```

<!-- gen go docs/book/code/state/no-key-range.oro -->
```
oro: digits: its header's parameter m has its map's keys in 0..9, and a map's keys are claimed of Int or of String alone: that each is in a range is not built (maps.md). Write Map(Int, …)
```

---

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
- **`remove(m, k)` takes a key out, and does nothing where it is absent.** It is a function
  that is lent the map, so the map is a `var` or an `inout` parameter, given by its name. It
  is not known to make room: a store after it wants its guard.
- **A value read back is bounded by what was stored**, so a count kept in a map needs no guard
  where the loop that counts is the loop that bounds it.
- **Two maps are equal when they hold the same keys with the same values.**
- **A map handed out is a value, read plain and written lent**; put into a `var`, it is a copy.
- **On Go, the JVM and JavaScript a map is the host's own.** On Windows it is a table in this
  language, each key found by a hash of its bytes, and the answers are the same.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **An integer past the word as a key stored** ([§16.1](#a-table-with-keys-you-choose)): reading at one is built, and so is a value past the word.
- **A key that is neither an integer nor text**: a pair, a record, a Boolean, a table.
- **A map with no bound at all.**
- **That a key is there, as a fact.** So a `remove` is not known to make room ([§16.6](#taking-a-key-out)), and a
  store under a key just looked up is still asked for room.
- **A key taken out of a map that is a part of a record** ([§16.6](#taking-a-key-out)): `remove` is lent a map by
  its name.
- **A number with a point as a map's value** ([chapter 9](numbers.md)).
- **A map of pairs handed to an entry point by its host.** One of integers or text is: Go's own
  `map[string]int` is a `Map(String, Int)`.
- **A set with a property among a map's values** ([chapter 19](proofs.md)).

The decisions behind the chapter, each with what was rejected: a map is state in a scope, as a
buffer is ([ADR 0058](../decisions/0058-a-map-buffer-is-a-state-binder-holding-a-map.md)); its
capacity is a claim about how many keys it holds
([0121](../decisions/0121-a-maps-capacity-is-a-claim-on-its-len.md)); to remove a key is total, and means that the key is absent
([0279](../decisions/0279-a-key-is-removed-by-writing-that-it-is-absent.md)), and it is done by a function that is lent the map
([0288](../decisions/0288-a-key-is-removed-by-a-function-that-is-lent-the-map.md)); on the hosts without a
map it is a table of cells, made after everything is proven
([0120](../decisions/0120-a-map-on-the-llvm-layer-is-realized-after-the-decision.md)), which
grows with what it holds
([0215](../decisions/0215-a-maps-table-grows-with-its-contents.md)); a map value put into a
`var` is its copy
([0216](../decisions/0216-a-map-value-into-a-buffer-is-its-copy.md)); a map is
held position by position as a table is, and its key may be anything with an equality every
host can decide, which today is integers and text
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); equality of maps
([0186](../decisions/0186-equality-is-the-diagonal.md)). The specification is
[spec/maps.md](../spec/maps.md).

---

Next: [chapter 17](failures.md), Failures. What a function says when it cannot do what it was asked.
