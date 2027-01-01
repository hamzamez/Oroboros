# 22. A map as a value, and taking a key out

[Chapter 21](maps.md) stored keys and looked them up. This chapter is about the rest of what a program
does with a map: handing one on, comparing two, taking a key out, and a loop that goes on while a
lookup finds something.

The examples are in [code/state/](code/state/) and [code/loop/](code/loop/).
`go run docs/book/check.go docs/book/map-values.md` re-runs every block.

## 22.1 A map as a value

A map made in a scope and handed out of it is a value, as a table is ([chapter 18](state.md)): it is read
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
buffer is ([§20.2](lending.md#lending-a-buffer)); and a map *value* put into a `var` is a copy of it, which the program may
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

## 22.2 Taking a key out

A table of who is connected, a cache of answers, a list of jobs still to do: each of these
loses entries as well as gaining them. A map that could only grow would have to keep a mark
for "gone" beside every value, and would count the gone among its keys for ever. So a key can
be taken out, with `remove(m, k)`. It is written as a call because it is one: `remove` is a
function of the language, and it is *lent* the map, as `bump` was lent it in [§22.1](#a-map-as-a-value).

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

[§21.2](maps.md#the-capacity-is-a-promise) said every store is proven to have room. Removing a key makes room, so this ought to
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
room is there when the program runs. Say so with the guard [§21.2](maps.md#the-capacity-is-a-promise) taught:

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

## 22.3 A loop on what may be missing

A loop's body may be a `case` by patterns, with no arms of its own ([chapter 10](loop-trust.md)), which is
the natural way to loop on something that may be missing. A letter is sent to a house whose people
have moved, and moved again; a map says where each address forwards to:

<!-- file docs/book/code/loop/chain.oro -->
```oro
use io

// where a letter for `from` ends up, each address forwarding to the next, and after how many hops
fn deliver(forward ∈ Map(Int, Int), from ∈ Int) (Int, 0..100) {
    loop at = from, hops = 0 {
        case forward[at] {
            'some(next) if hops < 100 -> again(next, hops + 1)
            'some(_) -> (at, hops)
            'none    -> (at, hops)
        }
    }
}

export fn main() {
    forward = map { 12 : 40, 40 : 7, 7 : 93 }
    (house, hops) = deliver(forward, 12)
    io.print_int(house)
    io.print_int(hops)
    (same, none) = deliver(forward, 5)
    io.print_int(same)
    io.print_int(none)
}
```

<!-- run go docs/book/code/loop/chain.oro -->
```
93
3
5
0
```

Each trip looks the address up. `'some(next)` goes round again from `next`; `'none` is a house
that forwards nowhere, and the answer. The guard `if hops < 100` is what makes the loop end: a
map may say that 1 forwards to 2 and 2 to 1, and without the guard that letter would travel for
ever. With it, `hops` is in `0..100`, as the header claims.

## 22.4 What is not here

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

## What to remember

- **`remove(m, k)` takes a key out, and does nothing where it is absent.** It is a function
  that is lent the map, so the map is a `var` or an `inout` parameter, given by its name. It
  is not known to make room: a store after it wants its guard.
- **Two maps are equal when they hold the same keys with the same values.**
- **A map handed out is a value, read plain and written lent**; put into a `var`, it is a copy.
- **On Go, the JVM and JavaScript a map is the host's own.** On Windows it is a table in this
  language, each key found by a hash of its bytes, and the answers are the same.

## Exercises

1. Two guests, 7 and 9, are on a list. Take 7 off, and print whether each is still there.

### Answers

<!-- file docs/book/code/state/ex-remove.oro -->
```oro
use io

fn word(found) { case found { 'some(_) -> "there"; 'none -> "gone" } }

export fn main() {
    var guests := map(8)
    guests[7] := 1
    guests[9] := 1
    remove(guests, 7)
    io.print_line(word(guests[7]))
    io.print_line(word(guests[9]))
}
```

<!-- run go docs/book/code/state/ex-remove.oro -->
```
gone
there
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#maps).

Next: [chapter 23](failures.md), Failures: what a function answers when there is no answer.
