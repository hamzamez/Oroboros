# Edges

What a construct does not do, with the refusal a program meets when it asks. Each part left its
chapter on 2027-01-01, and stands under the name of what it is about. A first reading does not need
this page; it is for the day a program is refused and the chapter did not say why.

## Tuples, variants and patterns

From [chapter 12](option.md).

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

**A variant may have one case.** It carries what it carries, under a name of its own, and that is
what it is for. A length in metres and a length in feet are both integers, and a number of one is
not to be handed where the other is meant:

<!-- file docs/book/code/data/single.oro -->
```oro
use io

set Metres = 'metres(0..10000)
set Feet = 'feet(0..40000)

fn in_feet(m ∈ Metres) (Feet) {
    case m { 'metres(n) -> 'feet(n * 3281 / 1000) }
}

export fn main() {
    case in_feet('metres(100)) { 'feet(n) -> io.print_int(n) }
}
```

<!-- run go docs/book/code/data/single.oro -->
```
328
```

Hand it the bare number, `in_feet(100)`, and the program is refused:

<!-- file docs/book/code/data/no-single.oro -->
```oro
use io

set Metres = 'metres(0..10000)

fn twice(m ∈ Metres) (Int) {
    case m { 'metres(n) -> n * 2 }
}

export fn main() {
    io.print_int(twice(100))
}
```

<!-- gen go docs/book/code/data/no-single.oro -->
```
oro: main, line 10: twice's m: an integer literal is Int, but Metres is required here
```

Nothing is kept beside the number for its name: there is one name it could be.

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
own values, a variant would have to arrive as its tag number and its slots ([§43.3](becomes.md#at-the-program-s-edge) shows that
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
naming it from another file is refused, as a private function is ([chapter 25](modules.md)). A variant without
`pub` keeps its tags to itself too: with `set Kind = 'small ∪ 'large` in a module `kinds`,
writing `kinds.'small` outside it is refused, *module kinds defines 'small and does not make it
`pub`*. And since a block is a module ([chapter 25](modules.md)), a `pub` set declared in a block `tank` of
this very file is `Level` inside the block and `tank.Level` after its brace.

## Records

From [chapter 13](records.md).

**A record is equal only to a record:**

<!-- file docs/book/code/records/no-equal.oro -->
```oro
use io
export fn main() {
    a = record { x : 1, y : 2 }
    io.print_line(if a == 3 { "same" } else { "different" })
}
```

<!-- build go docs/book/code/records/no-equal.oro -->
```
oro: main, line 4: `==` between a record and an integer literal: Δ_S is a relation on one sort S (ADR 0186)
```

`==` relates two values of one kind, and a record is not an integer. Two records are compared as
tuples are ([chapter 11](data.md)), part by part, `a == b`
being `a.x == b.x && a.y == b.y`, whatever the parts are:

<!-- file docs/book/code/records/equal.oro -->
```oro
use io
export fn main() {
    a = record { x : 1, y : "two" }
    b = record { x : 1, y : "tw" ++ "o" }
    io.print_line(if a == b { "same" } else { "different" })
    io.print_line(if a == b with { x : 2 } { "same" } else { "different" })
}
```

<!-- run go docs/book/code/records/equal.oro -->
```
same
different
```

The same record of a number and a string, two ways. (`b with { x : 2 }` is `b` with its `x`
replaced, [§13.5](records.md#a-changed-copy-with).)

**Two branches must give records of the same labels:**

<!-- file docs/book/code/records/no-arms.oro -->
```oro
fn pick(c ∈ Bool) { if c { record { x : 1 } } else { record { y : 2 } } }
export fn first(c ∈ Bool) (Int) { pick(c).x }
```

<!-- gen go docs/book/code/records/no-arms.oro -->
```
oro: pick, line 1: one arm of a choice gives record { x ∈ Int } and another record { y ∈ Int }: no set holds both
```

Which labels does `pick(c)` have? It depends on `c`, which is known only when the program runs, and
a record's labels are known before. If `c` were a constant, [chapter 4](choice.md)'s rule would keep one branch
and the question would go away.

**A record cannot contain itself:**

<!-- file docs/book/code/records/no-self.oro.txt -->
```oro
use io
set Node = record { value ∈ Int, next ∈ Node }
export fn main() { io.print_int(1) }
```

<!-- gen go docs/book/code/records/no-self.oro.txt -->
```
oro: docs/book/code/records/no-self.oro.txt: line 2: set Node mentions Node itself, so the set contains itself. That is a recursive type, which is refused; recursive data is a flat table plus indices (type-algebra.md §3.1)
```

[Chapter 11](data.md) refused a variant that contains itself, for the same reason: a `Node` would be infinitely
large. A linked list, a tree, a graph: [chapter 14](tables.md) builds each from a table and positions in it.

**Labels are names, never values.** There is no `p[l]` with `l` computed: a label decided while
the program runs would be a dictionary, and [chapter 21](maps.md)'s maps are that.

## Maps

From [chapter 22](map-values.md).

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
