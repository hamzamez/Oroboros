# 17. Tables of records, and grids

A table holds values of one kind, and a record is a kind ([chapter 13](records.md)). Put the two
together and a program has what other languages build from pointers: rows, lists, trees and
grids. This chapter shows how, with no pointer anywhere.

The examples are in [code/tables/](code/tables/). `go run docs/book/check.go docs/book/rows.md`
re-runs every block.

## 17.1 Lists, records and grids, from tables

[Chapter 11](data.md) left a debt and [chapter 13](records.md) another: a variant may not contain itself, and neither
may a record. Both are paid the same way, and so is a third thing, a great many records of one
kind.

First, records and tables together. A table's elements may be records, given by a rule like any
table's:

<!-- file docs/book/code/tables/squares.oro -->
```oro
use io

set Square = record { side ∈ 0..9, area ∈ 0..81 }

fn total(t) {
    loop i = 0, s = 0 {
        i < len(t) -> again(i + 1, s + t[i].area)
        else -> s
    }
}

export fn main() {
    squares = array { record { side : k, area : k * k } : k ∈ 0..9 }
    io.print_int(squares[7].area)
    io.print_int(total(squares))
}
```

<!-- run go docs/book/code/tables/squares.oro -->
```
49
285
```

<!-- gen go docs/book/code/tables/squares.oro -->
```go
…
func TablesMain() {
    fmt.Println("49")
    fmt.Println("285")
    return
}
```

`t[i].area` reads a record out of a table and a part out of the record. And look at what ran:
no table at all, no `side`, and no loop. Every value is known, so the compiler ran `total`'s
loop itself ([chapter 9](loop.md) [§31.12](choice-staged.md#where-staging-stops-in-a-loop)) and printed 285; given a table it cannot know, the loop is code,
and [§39.5](becomes.md#a-rule-takes-no-memory)'s rule still takes no memory: the loop asks only for `area`, and `k * k` is computed
where it is read. A table of records written as a list of values,
`array { record { … }, record { … } }`, works the same way, and where it must be stored it is
stored as its parts, one table for each.

Then the debts.

> **Where another language would hold a pointer to a thing, hold the thing's position in a
> table.**

[Chapter 11](data.md)'s rectangle carried its own width and height. A program with many rectangles has
another choice: keep all the widths in one table and all the heights in another, and let the
variant carry which one.

<!-- file docs/book/code/tables/shapes.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int) ∪ 'point

fn area(s, widths, heights) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(k) -> if 0 <= k && k < len(widths) && k < len(heights) { widths[k] * heights[k] } else { 0 }
        'point -> 0
    }
}

export fn main() {
    widths = array { 3, 10 }
    heights = array { 4, 2 }
    io.print_int(area('rect(0), widths, heights))
    io.print_int(area('rect(1), widths, heights))
    io.print_int(area('circle(2), widths, heights))
    io.print_int(area('rect(7), widths, heights))
}
```

<!-- run go docs/book/code/tables/shapes.oro -->
```
12
20
12
0
```

`'rect(0)` is "rectangle number 0": 3 by 4. A record with fields *width* and *height* has
become two tables named `widths` and `heights`, and one rectangle is one position across
both. Programmers call this layout "a struct of arrays", and the ones who care about speed
choose it on purpose: a loop over all the widths touches only widths, packed side by side in
memory.

`'rect(7)` names a rectangle that does not exist, and the `if` says what to do about it. A
position is only a number, so unlike a pointer it can be checked, and here it has to be.

A linked list: each item says which item comes next.

<!-- file docs/book/code/tables/list.oro -->
```oro
use io

fn walk(value, next, start) {
    loop at = start, s = 0, steps = 0 {
        at < 0 || at >= len(next) || at >= len(value) || steps >= 1000 -> s
        else -> again(next[at], s + value[at], steps + 1)
    }
}

export fn main() {
    value = array { 30, 10, 20 }
    next = array { -1, 2, 0 }
    io.print_int(walk(value, next, 1))
    io.print_int(walk(value, next, 0))
    io.print_int(walk(value, next, 7))
}
```

<!-- run go docs/book/code/tables/list.oro -->
```
60
30
0
```

```
 position    0     1     2
 value      30    10    20
 next       -1     2     0

 start at 1:   10  →  (next is 2)  20  →  (next is 0)  30  →  (next is -1)  stop
```

Starting at position 1 the walk visits 10, 20, 30 and adds up 60. −1 is not a position, and
that is how the list says it has ended. The items sit in the table in one order and are
*linked* in another, which is the whole point of a linked list: reorder by changing `next`,
without moving anything.

The same picture with two `next` tables, `left` and `right`, is a tree. This is how a
variant "contains itself" here: it holds the position of another node.

Look at `steps >= 1000`. A list whose `next` values go round in a circle would be walked
forever. In a language with pointers that is a hang nobody can prevent. Here the walk counts
its steps, [chapter 9](loop.md)'s way of making a loop stop when there is no other measure, and so it
is proven to end.

A grid of rows and columns is one table, with the rows laid end to end:

<!-- file docs/book/code/tables/grid.oro -->
```oro
export fn cell(grid ∈ Array(Int), width ∈ 1..1000, row ∈ 0..999, col ∈ 0..999) (Int) {
    k = row * width + col
    if 0 <= k && k < len(grid) { grid[k] } else { 0 }
}
```

<!-- gen go docs/book/code/tables/grid.oro -->
```go
func TablesCell(v0 []*big.Int, v1 int, v2 int, v3 int) *big.Int {
    v5 := ((v2 * v1) + v3)
    if ((0 <= v5) && (v5 < len(v0))) {
        return v0[v5]
    }
    return new(big.Int).Set(oroTablesBig0)
}
```

Row 2, column 1 of a grid 3 wide is position 2 × 3 + 1 = 7. Every image, every spreadsheet
and every matrix in every program is stored this way underneath. The position is tested
against the length here because nothing says how long the table is. (If the header says that the grid
has `height * width` cells and that `row < height` and `col < width`, no test is needed. [Chapter 43](induction.md)
shows why.)

## 17.2 Pairs in a table

A table's elements may be tuples. Such a table arrives from outside or is built in memory
([chapter 18](state.md)), and its elements are read with a second index for the part:

<!-- file docs/book/code/tables/pairs.oro -->
```oro
export fn area(sides ∈ Array(0..100 × 0..100)) (Int) where len(sides) <= 1000 {
    loop i = 0, s = 0 {
        i < len(sides) -> again(i + 1, s + sides[i][0] * sides[i][1])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/pairs.oro -->
```go
…
func TablesArea(v0 []byte) int {
…
        if (v9 < (len(v0) >> 1)) {
            v10 = (v10 + (int(v0[(2 * v9)]) * int(v0[((2 * v9) + 1)])))
…
```

`sides[i][0]` is the first part of pair `i`, and `sides[i][1]` the second. `0..100 × 0..100`
is [chapter 11](data.md)'s product set. Look at what Go received: one flat `[]byte`, the pairs laid end
to end. Pair `i` is at positions `2 * i` and `2 * i + 1`, and the number of pairs is the
byte count halved (`>> 1`). It is [§17.1](#lists-records-and-grids-from-tables)'s grid, two wide, worked out for you, with every
index proven from the one guard `i < len(sides)`.

The sum is a plain `int`. It is at most a thousand pairs of at most 10,000 each, ten million,
and the compiler knows it: the header's `len(sides) <= 1000` is about the table of pairs, which
is the byte count halved, so it bounds the byte count too, `len(v0) <= 2001` (a half is at most
1000 exactly when the whole is at most 2 · 1000 + 1). From that bound come the loop's trips, and
from the trips the sum's.

[Chapter 11](data.md)'s pattern takes a pair apart by name, here as anywhere:

<!-- file docs/book/code/tables/pairs-named.oro -->
```oro
export fn area(sides ∈ Array(0..100 × 0..100)) (Int) where len(sides) <= 1000 {
    loop i = 0, s = 0 {
        i < len(sides) -> { (w, h) = sides[i]; again(i + 1, s + w * h) }
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/pairs-named.oro -->
```go
…
func TablesArea(v0 []byte) int {
…
        if (v9 < (len(v0) >> 1)) {
            v10 = (v10 + (int(v0[(2 * v9)]) * int(v0[((2 * v9) + 1)])))
…
```

`(w, h) = sides[i]` names the two parts, and the Go is the same two reads. No pair was
built in order to be taken apart: a pattern on a table's element is its two positions.

A table of pairs may also be written out as a list, and read at any position. The shoelace
formula gives twice a polygon's signed area from its corners in order,
2A = Σ (x_i · y_{i+1} − x_{i+1} · y_i), the last corner followed by the first:

<!-- file docs/book/code/tables/shoelace.oro -->
```oro
use io

fn area(p) {
    loop i = 0, s = 0 {
        i < len(p) && i < 1000 -> {
            j = if i + 1 < len(p) { i + 1 } else { 0 }
            (x, y) = p[i]
            (u, v) = p[j]
            again(i + 1, s + x * v - u * y)
        }
        else -> s
    }
}

export fn main() {
    io.print_int(area(array { (0, 0), (4, 0), (0, 3) }))
    io.print_int(area(array { (0, 0), (0, 5), (5, 5), (5, 0) }))
}
```

<!-- run go docs/book/code/tables/shoelace.oro -->
```
12
-50
```

The 3-4-5 triangle has area 6, so 12; the square of side 5 walked clockwise has −50. The list is
one table of coordinates, x then y for each corner, as if the program had built it.

A pair's two halves need not be of one set. Written out, such a list is two tables read at one
index, because no table holds both a string and an integer, and because a function into pairs *is* a
pair of functions:

<!-- file docs/book/code/tables/planets.oro -->
```oro
use io

fn show(p ∈ Array((String, Int))) {
    loop i = 0 {
        i >= len(p) -> ()
        else -> {
            (name, moons) = p[i]
            io.print_line(name)
            io.print_int(moons)
            again(i + 1)
        }
    }
}

export fn main() {
    show(array { ("Mars", 2), ("Jupiter", 95), ("Saturn", 146) })
}
```

<!-- gen go docs/book/code/tables/planets.oro -->
```go
func TablesMain() {
    v4 := []string{"Mars", "Jupiter", "Saturn"}
    v5 := oroTablestblb8403e8c7de7a078___byte[:]
    var v6 int = 0
    for ; ; v6 = (v6 + 1) {
        if (v6 >= 3) {
            break
        }
        fmt.Println(v4[v6])
        fmt.Println((strconv.Itoa(int(v5[v6]))))
        continue
    }
    return
}
```

## 17.3 A table of cases

In 1843 Ada Lovelace published her notes on Charles Babbage's Analytical Engine, a machine that was
designed and never built. The last of them, Note G, ends in a table. Each row is one operation,
×, −, + or ÷, with the two columns of the machine it takes its numbers from and the column that
receives the result. Gone through from the top, with rows 13 to 23 gone through again, it
computes a Bernoulli number. It is often called the first published program, and it is a table
whose rows are cases: this operation or that one, each carrying what it works on.

A table's elements may be a variant ([chapter 11](data.md)), and the cases may carry something. Here is a
small table of steps for a machine with one number in it. What a tag carries is owed by every
entry, as everywhere:

<!-- file docs/book/code/tables/no-step.oro -->
```oro
use io

set Step = 'add(0..9) ∪ 'times(0..9) ∪ 'stop

fn run(steps ∈ Array(Step)) (0..999) {
    loop i = 0, n = 0 {
        case (if i < len(steps) { steps[i] } else { 'stop }) {
            'add(k)   -> again(i + 1, (n + k) % 1000)
            'times(k) -> again(i + 1, (n * k) % 1000)
            'stop     -> n
        }
    }
}

export fn main() {
    io.print_int(run(array { 'add(3), 'times(70), 'stop }))
}
```

<!-- gen go docs/book/code/tables/no-step.oro -->
```
oro: main, line 16: run's parameter steps is in Array(Step), and is given a value outside it: in the entry at index 1, `'times` carries 70, outside 0..9
```

`'times` carries a digit, and 70 is none. With steps that are in the set:

<!-- file docs/book/code/tables/steps.oro -->
```oro
use io

set Step = 'add(0..9) ∪ 'times(0..9) ∪ 'stop

fn run(steps ∈ Array(Step)) (0..999) {
    loop i = 0, n = 0 {
        case (if i < len(steps) { steps[i] } else { 'stop }) {
            'add(k)   -> again(i + 1, (n + k) % 1000)
            'times(k) -> again(i + 1, (n * k) % 1000)
            'stop     -> n
        }
    }
}

export fn main() {
    io.print_int(run(array { 'add(3), 'times(7), 'add(1), 'stop, 'add(9) }))
    io.print_int(run(array { 'add(9), 'times(9), 'times(9) }))
}
```

<!-- run go docs/book/code/tables/steps.oro -->
```
22
729
```

The first table stops at its `'stop`, so the `'add(9)` after it is never read: 3, times 7, and 1
is 22. The second has no `'stop`, and the loop supplies one when the table is over. That is the
`if` inside the `case`: a position is read where it is proven to be there ([§14.2](tables.md#a-position-must-be-proven)), and past the
end the answer is the case that ends the run. Nine times nine times nine is 729.

`run` is a definition of the program, and it takes the table as any other. What is not built is
such a table at the program's edge:

<!-- file docs/book/code/tables/no-steps-entry.oro -->
```oro
set Step = 'add(0..9) ∪ 'times(0..9) ∪ 'stop

export fn run(steps ∈ Array(Step)) (0..999) {
    loop i = 0, n = 0 {
        case (if i < len(steps) { steps[i] } else { 'stop }) {
            'add(k)   -> again(i + 1, (n + k) % 1000)
            'times(k) -> again(i + 1, (n * k) % 1000)
            'stop     -> n
        }
    }
}
```

<!-- gen go docs/book/code/tables/no-steps-entry.oro -->
```
oro: docs/book/code/tables/no-steps-entry.oro: run's parameter steps ∈ Array(Step) is a table of a variant, and run is an entry point: such a table crosses none yet. Inside the program a definition may take one
```

A host has no table of "an addition or a multiplication or a stop", so what crosses would have
to be decided for each host, and it has not been.

## 17.4 A table of tables

A table's elements may be tables. Written out, it is a square as its rows. Lo Shu, the magic
square of order 3, has every row, column and diagonal summing to 15:

<!-- file docs/book/code/tables/loshu.oro -->
```oro
use io

export fn main() {
    sq = array { array { 4, 9, 2 }, array { 3, 5, 7 }, array { 8, 1, 6 } }
    lines = loop i = 0, n = 0 {
        i < 3 -> {
            row = sq[i][0] + sq[i][1] + sq[i][2]
            col = sq[0][i] + sq[1][i] + sq[2][i]
            again(i + 1, n + (if row == 15 { 1 } else { 0 }) + (if col == 15 { 1 } else { 0 }))
        }
        else -> n
    }
    io.print_int(lines)
}
```

<!-- run go docs/book/code/tables/loshu.oro -->
```
6
```

`sq[i]` at an `i` the loop chooses is one of three rows, and the compiler writes it that way: if
`i` is 0 the first row, if 1 the second, else the third. Each row is a table written out, so each
read of it is checked against its own length. `i` must still be proven in 0..2, as any index is.

A rule makes one too, a rule of rules. The rows need not have one length. A multiplication table needs
only its lower half, since 7 × 12 is 12 × 7:

<!-- file docs/book/code/tables/triangle.oro -->
```oro
use io

// row i has i + 1 entries: i * 0, i * 1, …, i * i
fn times_table() (Array(Array(0..144))) {
    alloc(array { array { i * j : j ∈ 0..i } : i ∈ 0..12 })
}

export fn main() {
    t = times_table()
    row = t[12]
    io.print_int(len(t[7]))
    io.print_int(if len(row) > 11 { row[11] } else { 0 })
}
```

<!-- run go docs/book/code/tables/triangle.oro -->
```
8
132
```

The inner rule's end, `0..i`, is the outer rule's position. `times_table`'s header says the entries are in
0..144 and says nothing of how long a row is, so `main` asks before it reads `row[11]`.

A function may be handed such a table, and a host too. On Go it is a slice of slices:

<!-- file docs/book/code/tables/received.oro -->
```oro
export fn corner(g ∈ Array(Array(0..9))) (0..9) where len(g) > 0 {
    top = g[0]
    if len(top) > 0 { top[0] } else { 0 }
}
```

<!-- gen go docs/book/code/tables/received.oro -->
```go
func TablesCorner(v0 [][]byte) int {
    v5 := v0[0]
    if (len(v5) > 0) {
        return int(v5[0])
    }
    return 0
}
```

A test of `len(g[0])` is as good, if you would rather not name the row. What it tells is of that row
only: nothing follows for `g[1]`, which may have another length or none.

Two tables of tables are equal when they have the same rows in the same order, and `==` asks that:

<!-- file docs/book/code/tables/equal.oro -->
```oro
use io

export fn main() {
    a = array { array { 1, 2 }, array { 3 } }
    b = array { array { 1, 2 }, array { 3 } }
    io.print_line(if a == b { "the same" } else { "not the same" })
}
```

<!-- run go docs/book/code/tables/equal.oro -->
```
the same
```

In Java `==` on these asks whether they are one object, and answers no. In JavaScript too. Go refuses to
compare slices at all.

## What to remember

- **For records, lists, trees and grids, hold positions where others hold pointers.** A table of
  tables may be written out, made by a rule or received; its rows may differ in length.

## Exercises

1. A bill is a table of lines, each an item's name and its price. Name the set of a line, write
   `total`, and print the second line's item and the bill's total.

### Answers

<!-- file docs/book/code/tables/ex-bill.oro -->
```oro
use io

set Line = record { item ∈ String, price ∈ 0..1000 }

fn total(lines ∈ Array(Line)) (Int) where len(lines) <= 1000 {
    loop i = 0, s = 0 {
        i < len(lines) -> again(i + 1, s + lines[i].price)
        else -> s
    }
}

export fn main() {
    bill = array { record { item : "tea", price : 3 }, record { item : "cake", price : 5 } }
    io.print_line(bill[1].item)
    io.print_int(total(bill))
}
```

<!-- run go docs/book/code/tables/ex-bill.oro -->
```
cake
8
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tables).

Next: [chapter 18](state.md), State: a name that can be written again.
