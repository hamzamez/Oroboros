# Containers: a heap, a ring, a Fenwick tree and union-find: 2026-12-26

Item 6 of the library's order (std-compare §4), in the two layers of its §3.1: functions with headers over cells they are lent, and a
record of functions over a scope's own cells, made from the first. New: `lib/next/heap.oro`, `ring.oro`, `fenwick.oro`, `union.oro`,
`examples/containers/`, `cmd/build/containers_test.go`. No compiler file was changed.

## 1. The programs

| program | needs | why that one |
|---|---|---|
| `schedule.oro`, `sched.oro` | two heaps | jobs in a file: arrival, rank, length, whom they wait for; who ran when, when all ended, how long they waited. The ready jobs by rank, the running ones by their end |
| `desk.oro` | a ring | first come, first served, five chairs. What a full queue means is the program's |
| `rankings.oro` | a Fenwick tree | pairs two rankings put in another order (Kendall): counts of a stretch while it fills |
| `network.oro` | union-find | the shortest roads that connect every town (Kruskal 1956) |

The scheduler needs no ring, tree or union, so each has a program of its own. All four answer alike on Go, Windows and the browser's
engine (Node, not a page), and the last three as plain definitions written in Python do. The browser reads no file, so there the scheduler is
`sched.plan`, called with the bytes.

## 2. What each is, and what is proven

| | what it is | proven, by `ensure` | theorem |
|---|---|---|---|
| heap | a table whose parent (k-1)/2 is before or beside k | the first is before or beside every other; pop's answer is before all that is left; every number is there as often as put in less taken out (`sort.count`); the order is kept | Williams 1964 |
| ring | a queue in a table, nth(k) at (head + k) mod cap | put leaves the others where they were and is behind them; take gives nth(0), and nth(k+1) becomes nth(k) | none needed |
| fenwick | node j holds the fold of (j & (j-1), j] | upto(k) is the fold of the first k one by one; add changes exactly the folds past i, by x | Fenwick 1994 |
| union | each thing linked to one no greater | find changes no class; after join, two are of one class iff they were, or each was of one of the two joined (`exactly`) | Tarjan 1975; Tarjan and van Leeuwen 1984 |

- **The least equivalence** is `exactly` applied join by join. That induction over a program's joins is said in a comment's reasoning and here; it is
  not itself a theorem of the module.
- **What Fenwick needs of the operation**: `upto` needs grouping and a unit, and takes one whose order matters (tried: the first that is
  not 0). `add` needs order not to matter as well, since x goes into the middle of a node. Neither needs an inverse. The record
  `fenwick.with` gives has both, so it asks all of them. The operation is closed on 0..size-1, so a sum is one modulo size.
- **Not proven**: the costs. They are the literature's, and the tables of §4 measure them at one or two sizes.
- **Missing room is a refusal**: `push` and `put` ask `n < cap`, `pop` and `take` ask `0 < n`. Nothing is clamped.

`TestWhatComesOutOfAHeapIsInOrder` proves in a client that a table pushed and popped is sorted. It found that `pop` did not say its answer
is before what is *left*; it now does.

## 3. What was tested beside the proofs

`TestTheContainersAreWhatTheyAreSaidToBe`: random operations on each against a plain definition (counts, one long table, a loop over all, class
labels), on three targets, drawn from `planted.Seed`; with each definition made a little wrong, each of the four disagrees.
`TestABrokenContainerIsRefused`: six library faults, each refused, and the modules as they are taken. `TestAContainerAsksWhatItNeeds`: nine
programs refused, each for its reason (no room, nothing there, an operation whose order or grouping matters, no unit, an order that is none).

## 4. Measured

The machine was shared and a check was running. Microseconds, the least of 8 runs taken in turn, same answers in all. By hand is Go, of the same
algorithm. Under 15% no difference is claimed.

| | Go by hand | Go | Windows |
|---|---|---|---|
| heap, 2^20 numbers in, then out | 123,189 | 116,388 | 74,373 |
| heap, 1000 numbers, 500 times | 27,950 | 25,111 | 15,312 |
| heap, 1000 places by a key, 500 times | 41,143 | 42,142 | 27,515 |
| ring, 20 million puts and takes | 121,799 | 119,928 | 122,697 |
| fenwick, 2 million adds and asks, 2^17 things | 64,416 | 58,443 | 58,421 |
| union, 2^21 joins of 2^20 things | 37,465 | 43,049 | 42,917 |

Go's `container/heap` on the second row: 56,150. Union is 1.15 times by hand here and was 0.98 in an earlier window (54,791 against 55,788): at the
floor, not settled. It was 1.23 until `find` read each link once. The browser was not timed.

**Two children or four** (the hole form, an earlier window, milliseconds, the least of 12, two / four; "key" is 2^20 or 1000 places by a key):

| | key, big | key, small | numbers, big | numbers, small |
|---|---|---|---|---|
| Windows | 272 / 209 | 51 / 74 | 70 / 116 | 26 / 44 |
| Go | 361 / 365 | 117 / 123 | 157 / 197 | 64 / 73 |

**Two is kept.** A pop makes about 2·log₂ n comparisons with either (four children: 4·log₄ n, the same number), so four can save only misses
of the cache (LaMarca and Ladner 1996). It won once, for a million places read through their keys on Windows. Moving a hole and not swapping two
was at the 15% in two cases of eight, both numbers on Windows (87 against 100 ms, 24 against 28), and within 4% in the rest; its proof is longer. Swapping is kept.

## 5. What failed first

- heap's `push` and `pop` took up to 38 s to prove with (k-1)/2 written out. Over a parent `up` of which only 2·up(k) < k ≤ 2·up(k)+2 is known,
  with each step a lemma, a program that only uses the module compiles in 11 to 15 s, `sort`'s own 3 s among them.
- Sums over all of ℤ: the tree held every node as a big integer. That made the operation closed on 0..size-1.
- `union.join` was proven again inside `network` and ran past 110 s, until `find` said that an end stays an end.
- The scheduler as two nested loops over two heaps ran past 110 s; as one flat loop it compiles.
- The scheduler in the browser computed two counts in arbitrary precision: a line's end was i + 1 past the text, and an end times 1000 passed 2^53.

## 6. Findings, for the compiler

1. **A right program is refused by the verifier**, on all three targets. No wrong answer was seen.
   ```oro
   export fn f(a ∈ 0..1000, b ∈ 0..1000) (Int) {
       q = loop i = 0, q = 1 { i < 100 -> again(i + 1, q * 7 + a); else -> q }
       if q >= 0 && q <= b { b - q } else { 0 }
   }
   ```
   "IR_P does not verify: W2: %27 is used in a π outside its scope". With the two conditions nested, or an arm that does not use q, it compiles.
   Suspected: q's reading as a word is made inside the arm of `&&`, and the π after the join names it.
2. **`again((i - 1) / 2)` under `i > 0` is not proven to end**, and `again(i / 2)` is. Suspected: `ir/trip.go` takes a quotient's step only where the
   dividend is the variable. So `push`'s loop is among those not proven to end; union's `find` is another.
3. **A table added to in an inner loop is held in big integers**: `t[j] := t[j] + 1` for j below 10, 1000 times over, is `[]*big.Int` though no
   entry passes 1000. In one loop with an invariant that bounds the entries it is `[]uint16`.
4. **An arrow's codomain with an end that is a parameter is not a fact**: with `g ∈ fn(k ∈ Nat) (0..n - 1) pure`, `ensure g(m) < n` is refused. The sets
   `Joined(size)` and `Mixed(size)` state it as a law.
5. **`assert n == (if n > 7 { n } else { n })` in a proof** is refused as "its block has no value"; as an `ensure` an equality with an `if` is taken.
6. **An induction with `ensure c(0, n) <= 0`** over an `order.Preorder` is refused, and with `0 <= n ⇒ c(0, n) <= 0` taken.
7. A definition with neither an invariant nor a function parameter is proven again at its one call, which is what made `join` dear.

## 7. Paid and bought

| | |
|---|---|
| library | 649 lines, of which 135 are comments |
| programs, tests | 290 lines and a file of jobs; 346 lines, 107 s of tests run together |
| compile time | network 4.7 s on Go and 5.6 on Windows, desk 2.5 and 2.7, rankings 6.8 and 8.8, schedule 23.9 and 47.5: the instance store off, machine shared. With the store schedule took 12 to 27 s |
| code size | Windows: desk 7,168 bytes, rankings 6,656, network 11,776, schedule 25,088 |
| proofs | network 31 of 31 operations on Go, desk 19, rankings 39, sched 69 of 69; loops not proven to end: 1, 0, 0 and 3 |
| compiler, language, existing emission | nothing changed |
| owed | the scheduler's compile time, by what; union on a quiet machine; the browser's times; the emission baseline has not these programs |

## 8. Not built

- **Floyd's build** (1964) of a heap out of a table in linear time: no program needed it.
- **A key that changes while it is in the heap**, for the same reason. `sched` never needs it.
- **The stretch from i to k** out of a tree whose operation has inverses: its proof did not end in 60 s. `rankings` subtracts for itself.
- **Links by size**, which with halving is Tarjan's near-constant bound: links go to the lesser number, so that `find` gives the least of the class.
- `changed`, `exchanged` and `swap` in `heap` are facts of `sort.count` that the module of ordered tables (`ordered.oro`) also proves: they should
  be in one place. `fenwick.total` is a fold, and should be the folds' module's when that is merged.
