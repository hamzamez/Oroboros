# 56. Every run at once

[Chapter 55](machines.md) proved that one step keeps a claim. This chapter speaks of whole runs: the state
after any number of steps, one machine standing for another, a small machine searched whole while
compiling, and the one thing that is counted and not proven, that a machine gets there.

The examples are in [code/machines/](code/machines/). `go run docs/book/check.go docs/book/runs.md` re-runs every block.

## 56.1 Every run at once

So far the argument "it starts true and every step keeps it, so it is always true" has been made
in prose, by this book. [Chapter 52](induction.md) has the means to make it a theorem the compiler checks: a
function of the logic to say what a run *is*, and a theorem to prove something of every run by
induction.

A run of the bank is a table of payments. Account `a` after the first n of them is defined the way
[chapter 52](induction.md) defined a sum: after none, 1000; after n, what one more payment does to what was there
after n − 1.

<!-- file docs/book/code/machines/always.oro -->
```oro
use io

// account a after the first n payments of a behaviour: it starts with 1000, and a payment it cannot make is skipped
fn left(pays ∈ Array(0..1000), n ∈ Nat) (Int) {
    if n == 0 { 1000 } else { if pays[n - 1] <= left(pays, n - 1) { left(pays, n - 1) - pays[n - 1] } else { left(pays, n - 1) } }
}

// in every behaviour, at every step, the account is between 0 and 1000
fn always(pays ∈ Array(0..1000), n ∈ Nat) () where n <= len(pays) ensure 0 <= left(pays, n) && left(pays, n) <= 1000 {
    if n > 0 { assert always(pays, n - 1) }
}

// the program: the same machine, run
fn run(pays ∈ Array(0..1000)) (r ∈ 0..1000) ensure r == left(pays, len(pays)) {
    loop i = 0, a = 1000 invariant 0 <= i && i <= len(pays) && a == left(pays, i) {
        i >= len(pays) -> { assert always(pays, len(pays)); a }
        pays[i] <= a -> again(i + 1, a - pays[i])
        else -> again(i + 1, a)
    }
}

export fn main() { io.print_int(run(array { 300, 900, 200 })) }
```

<!-- run go docs/book/code/machines/always.oro -->
```
500
```

Three things are stated, and each is proven.

- `left` says what the machine does, as mathematics. It is never run.
- `always` says that for **every** table of payments and **every** n, the account is within its
  bounds. The proof is one line: it holds after n steps because it held after n − 1. No table was
  tried. A tool that explores runs one by one could not do this, because there is no longest run.
- `run` is the loop a machine would actually execute, and its `ensure` says it computes exactly
  `left`. So what was proven of the mathematics is proven of the program.

And a claim that is slightly too strong fails where it should, at the very first state:

<!-- part docs/book/code/machines/no-always.oro -->
```oro
fn always(pays ∈ Array(0..1000), n ∈ Nat) () where n <= len(pays) ensure 0 <= left(pays, n) && left(pays, n) < 1000 {
```

<!-- gen go docs/book/code/machines/no-always.oro -->
```
oro: always, line 10: the body does not establish its `ensure`, left(pays, n) < 1000, which does not hold
```

Before anything is paid, the account holds exactly 1000.

## 56.2 One machine in place of another

The owner asked for an hour clock, [§55.2](machines.md#the-states-are-a-set-and-the-set-is-a-claim)'s. What the engineer built counts the hours since it was
switched on, in one growing number, and computes what to show. Is the thing that was built the
thing that was asked for?

It is if every step of the one, looked at through its face, is a step of the other:

<!-- file docs/book/code/machines/ticks.oro -->
```oro
use io

// what the owner asked for: an hour clock
set Hour = 1..12
fn next(h ∈ Hour) (Hour) { if h == 12 { 1 } else { h + 1 } }

// what was built: a count of the hours since it was started, and what its face shows
fn shown(count ∈ 0..10^9) (Hour) { count % 12 + 1 }

// one tick of the count is one step of the clock
fn tick(count ∈ 0..10^9 - 1) (t ∈ 0..10^9) ensure shown(t) == next(shown(count)) { count + 1 }

export fn main() { io.print_int(shown(tick(tick(10)))) }
```

<!-- run go docs/book/code/machines/ticks.oro -->
```
1
```

`tick`'s `ensure` is the whole statement: showing the count after a tick is the same as showing
it before and then advancing the clock. `shown` is the map from the machine that was built to the
machine that was asked for, and the claim says the map carries steps to steps. A count that
advanced by two would show a clock that skips, and is refused:

<!-- part docs/book/code/machines/no-ticks.oro -->
```oro
fn tick(count ∈ 0..10^9 - 2) (t ∈ 0..10^9) ensure shown(t) == next(shown(count)) { count + 2 }
```

<!-- gen go docs/book/code/machines/no-ticks.oro -->
```
oro: tick, line 11: the body does not establish its `ensure`, shown(t) == next(shown(count))
```

### A step that shows nothing

A real clock counts something faster than hours. Count minutes, and fifty-nine ticks in sixty
leave the face as it was. Demand that every tick advance the hour and the claim is false:

<!-- part docs/book/code/machines/no-minutes.oro -->
```oro
fn tick(minutes ∈ 0..10^9 - 1) (t ∈ 0..10^9)
    ensure shown(t) == next(shown(minutes))
{ minutes + 1 }
```

<!-- gen go docs/book/code/machines/no-minutes.oro -->
```
oro: tick, line 11: the body does not establish its `ensure`, shown(t) == next(shown(minutes))
```

The right statement allows a step of the finer machine to be *no step* of the coarser one:

<!-- file docs/book/code/machines/minutes.oro -->
```oro
use io

set Hour = 1..12
fn next(h ∈ Hour) (Hour) { if h == 12 { 1 } else { h + 1 } }

// a count of minutes: most of its ticks leave the hour where it was
fn shown(minutes ∈ 0..10^9) (Hour) { minutes / 60 % 12 + 1 }

fn tick(minutes ∈ 0..10^9 - 1) (t ∈ 0..10^9)
    ensure shown(t) == shown(minutes) || shown(t) == next(shown(minutes))
{ minutes + 1 }

export fn main() {
    io.print_int(shown(tick(58)))
    io.print_int(shown(tick(59)))
}
```

<!-- run go docs/book/code/machines/minutes.oro -->
```
1
2
```

Minute 58 to 59 leaves the hour at 1, and 59 to 60 moves it to 2. Either the face is unchanged or
it advanced by one hour, on every tick of a billion. Lamport's name for the unchanged case is a
*stuttering* step, and he built his whole method so that a specification always allows them, for
this reason: any machine, looked at closely enough, is made of steps that its description does not
mention.

## 56.3 Looking at every state

Back to the fountain. Suppose the plan of [§55.3](machines.md#a-choice-from-outside) had not occurred to anyone, and the question were
whether 4 gallons can be measured at all. Try the tool of this chapter: claim the big jug *never*
holds 4, as something every step keeps.

<!-- part docs/book/code/machines/no-never.oro -->
```oro
// the claim that the big jug never holds 4, written as something every step keeps
fn step(s ∈ Jugs, a ∈ Act) (t ∈ Jugs) where s.big != 4 ensure t.big != 4 {
```

<!-- gen go docs/book/code/machines/no-never.oro -->
```
oro: step, line 8: the body does not establish its `ensure`, result.big != 4
```

Refused. But [§55.5](machines.md#true-and-still-not-kept) taught what that is worth: a refusal says the claim is *not kept*, which is not
the same as *false*. Some state with something other than 4 in the big jug steps to one with 4.
Whether the machine ever reaches that state, from two empty jugs, the refusal does not say. For the
lock the answer was "no, say more". Here nobody knows what more to say.

There is another way to settle it, and it needs no cleverness. The jugs have 4 × 6 = 24 states.
Look at all of them. Start from the empty jugs; find every state one step away; then every state
one step from those; and stop when a round finds nothing new.

<!-- part docs/book/code/machines/search.oro -->
```oro
fn act(k ∈ 0..5) (Act) {
    case { k == 0 -> 'fill_small; k == 1 -> 'fill_big; k == 2 -> 'empty_small; k == 3 -> 'empty_big; k == 4 -> 'small_to_big; else -> 'big_to_small }
}

// Every state that can be reached from two empty jugs, a round at a time. A state is numbered
// small * 6 + big, and reached[c] is the round that first reached state c, or -1.
// The answer is the fewest steps after which the big jug holds `goal`, or -1 if it never does.
fn fewest(goal ∈ 0..9) (-1..24) {
    var reached := array { -1 : _ ∈ 0..23 }
    reached[0] := 0
    loop depth = 0 {
        depth >= 24 -> -1
        else -> {
            found = loop c = 0, found = false {
                c >= 24 -> found
                reached[c] != depth -> again(c + 1, found)
                else -> {
                    s = record { small : c / 6, big : c % 6 }
                    loop k = 0 {
                        k >= 6 -> ()
                        else -> {
                            n = step(s, act(k))
                            code = n.small * 6 + n.big
                            if reached[code] < 0 { reached[code] := depth + 1 }
                            again(k + 1)
                        }
                    }
                    again(c + 1, found || s.big == goal)
                }
            }
            if found { depth } else { again(depth + 1) }
        }
    }
}

export fn main() {
    io.print_int(fewest(4))
    io.print_int(fewest(2))
    io.print_int(fewest(6))
}
```

<!-- run go docs/book/code/machines/search.oro -->
```
6
2
-1
```

The file's `Jugs`, `Act` and `step` are [§55.3](machines.md#a-choice-from-outside)'s, unchanged. The search treats `step` as what it
is, a function, and calls it on every state it has found with every action there is. Four gallons
are six steps away, so the film's plan is as short as any. Two gallons take two steps. Six gallons
never happen, which the set `0..5` could have told us.

So "the big jug never holds 4" is false, with a number to show for it, and "it never holds 6" is
true, because every state the machine can reach was looked at. Nothing was proven by argument.
Everything was checked by visiting.

This is **model checking**. Edmund Clarke and Allen Emerson in the United States, and Jean-Pierre
Queille and Joseph Sifakis in France, came to it independently around 1981, and Clarke, Emerson and
Sifakis received the Turing Award for it in 2007. It finds what people do not. Engineers at Amazon
wrote in 2015 that a model of one of their databases, checked this way, showed a fault in its
replication whose shortest path from the start was 35 steps long. Nobody draws a 35-step path on a
whiteboard.

The two methods of this chapter have opposite strengths:

| | an invariant, proven | every state, visited |
|---|---|---|
| how many states | any number, even without end | as many as fit in memory |
| what you must supply | the invariant, which may take thought | nothing but the machine |
| when the claim is false | "not kept", and no more | the state, and how far away it is |
| when the claim is true | a proof for every size | a result for this size |

They are used together. Search a small machine until the claim survives, then look for the
invariant that makes it true of the large one.

## 56.4 The search, while compiling

`search.oro` finds its answer when the program runs. But the machine, the start and the goal are
all in the source. [Chapter 63](notations.md) has the means to ask the question earlier: a notation is computed
while compiling, and may refuse its text.

Put the machine and the search in a module, and give it two notations:

<!-- part docs/book/code/machines/diehard.oro -->
```oro
// steps { 4 }: the fewest steps until the big jug holds 4
pub notation steps(w ∈ String) (Int) { fewest(digit(w)) }

// never { 4 }: the claim that the big jug never holds 4, asked of every state that can be reached
pub notation never(w ∈ String) {
    d = fewest(digit(w))
    if d < 0 { result.'ok(0) } else { result.'err((0, "the big jug holds it after " ++ decimal(d) ++ " steps")) }
}
```

`digit` reads the block's one digit, and the rest of the module is [§56.3](#looking-at-every-state)'s, word for word. A
program uses them like any notation:

<!-- file docs/book/code/machines/plan.oro -->
```oro
use diehard
use io

export fn main() {
    io.print_int(diehard.steps { 4 })
    io.print_int(diehard.never { 6 })
}
```

<!-- gen go docs/book/code/machines/plan.oro -->
```go
…
func MachinesMain() {
    fmt.Println("6")
    fmt.Println("0")
    return
}
```

The whole search ran inside the compiler. What is left is the digit 6 in a string. And a claim
that is false does not print a wrong number at run time. It stops the build:

<!-- file docs/book/code/machines/no-plan.oro -->
```oro
use diehard
use io

export fn main() {
    io.print_int(diehard.never { 4 })
}
```

<!-- gen go docs/book/code/machines/no-plan.oro -->
```
oro: main, line 5: the notation's text is refused at line 5, column 33, `4`: the big jug holds it after 6 steps
```

A model checker, of this one machine, written as a library, whose verdict is a compile error at
the line that made the claim. A program that ships with `diehard.never { 6 }` in it was built by
a compiler that had looked.

## 56.5 It gets there

Everything so far has the form "something bad never happens": never thirteen o'clock, never two
inside, never a lost coin. Lamport named these **safety** properties in 1977, and in the same
paper named the other kind: **liveness**, "something good eventually happens". The lift arrives.
The waiting process gets in. The message is delivered. Bowen Alpern and Fred Schneider showed in
1985 that every property of a machine's runs is one of each kind, joined by "and".

The two kinds are proven differently, and this language is much stronger on the first. Here is
what it has for the second. A lift is called from one floor to another:

<!-- file docs/book/code/machines/lift.oro -->
```oro
// a lift at floor `at`, called to floor `to`
fn ride(at ∈ 0..100, to ∈ 0..100) (r ∈ 0..100) ensure r == to {
    up = loop f = at { f < to -> again(f + 1); else -> f }
    loop f = up { f > to -> again(f - 1); else -> f }
}

export fn call(at ∈ 0..100, to ∈ 0..100) (0..100) { ride(at, to) }
```

<!-- gen go docs/book/code/machines/lift.oro -->
```
note: call: 2 of 2 integer operations bounded; 2 of 2 loop(s) proven terminating
…
```

"It gets there" is two facts. `ensure r == to` says that *if* the ride ends, it ends at the right
floor. That is safety, and it is proven or refused like every claim of this chapter. And *2 of 2
loop(s) proven terminating* says the ride ends: [chapter 9](loop.md)'s measure, a whole number that shrinks
each trip and has a floor, here the distance still to go.

Now a lift whose way down goes up:

<!-- part docs/book/code/machines/lost.oro -->
```oro
    loop f = up { f > to -> again(f + 1); else -> f }
```

<!-- gen go docs/book/code/machines/lost.oro -->
```
note: call: 1 operation(s) past every word and the double word, held exactly: line 4: f + 1
note: call: 2 operation(s) in arbitrary precision
note: call: 1 of 1 integer operations bounded; 1 of 2 loop(s) proven terminating
…
```

It compiles. `ensure r == to` is still true, for the plain reason that a ride which never ends
never ends at the wrong floor. What changed is the count, *1 of 2*, and a floor number that the
compiler now holds as an integer of any size, because it has no bound. **A loop that is not proven
to end is counted, not refused** ([chapter 9](loop.md) [§10.3](loop-trust.md#does-it-stop)). For a machine, read that count as you would
read a refusal.

That is the whole of what the language says about "eventually" today. It cannot say "if `b` keeps
getting turns, `b` gets in", because that is a statement about an endless run and about a scheduler
being fair, and the language has no way to state either. For the lock of [§55.5](machines.md#true-and-still-not-kept) the honest summary
is: proven never to let two in, proven never to be stuck, and not proven to be fair to `b`.

## What to remember

- **Every run at once**: a function of the logic for the state after n steps, and a theorem by
  induction.
- **One machine stands for another** when a map from its states carries each of its steps to a
  step of the other, or to no step at all.
- **A small machine can be searched whole**, and a notation runs the search while compiling, so a
  false claim is a refusal at its line.
- **Safety is proven or refused. "It ends" is counted.** Nothing is said yet about fairness or
  "eventually" in a run without end.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#state-machines).

Next: Part 4, Many at once, which begins with [chapter 57](processes.md).