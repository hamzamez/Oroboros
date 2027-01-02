# 54. A sort and a sieve, proven

The last two chapters proved small things about sums. This one is about whole algorithms: what a sort
promises and how a program uses the promise, a sort that never compares, the sieve of Eratosthenes
with nothing taken on trust, and what a proof may not do.

The examples are in [code/induction/](code/induction/). `go run docs/book/check.go docs/book/sorted.md` re-runs every block.

## 54.1 What a sort promises

[Chapter 18](state.md) sorted a table, and [chapter 46](proofs.md) proved that a merge gives a table in order. "In order" is not
enough. Here is a sorting function whose answer is always in order:

<!-- file docs/book/code/induction/no-lost.oro -->
```oro
use sort

fn firsts(t ∈ Array(0..9)) (r ∈ Array(Int))
    ensure len(r) == len(t) && (∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x))
{
    alloc(array { t[0] : _ ∈ 0..len(t) - 1 })
}

export fn main() (Int) { 0 }
```

It answers its first element, over and over. The table is sorted, has the right length, and every
element in it came from `t`. What is wrong is that the others are *gone*. A sort must give back the same
elements, each as many times as it was there, in another order. The library has the word for that:
`sort.count(t, n, x)`, how many of the first n elements of t are x. It calls itself, so it is spoken of
and never run:

<!-- part lib/sort.oro -->
```oro
pub fn count(S, t ∈ Array(S), n ∈ Nat, x ∈ S) (Int) { if n == 0 { 0 } else { count(S, t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }
```

`S` is the set the table is of ([§15.1](table-work.md#functions-over-tables)), and a call leaves it out: `sort.count(r, len(r), x)` is of the integers, because `r` is.

The impostor does not keep the count:

<!-- gen go docs/book/code/induction/no-lost.oro -->
```
oro: firsts, line 6: the body does not establish its `ensure`, ∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x)
```

`sort.by` does. Its header is the whole of what a sort is, and it has been proven once, for every table
and every order:

<!-- part lib/sort.oro -->
```oro
pub fn by(S, t ∈ Array(S), c ∈ order.Preorder(elems(t))) (r ∈ Array(S))
    ensure len(r) == len(t) && (∀ p ∈ 0..len(r) - 1 : r[p] ∈ elems(t)) && (∀ x ∈ S : count(S, r, len(r), x) == count(S, t, len(t), x)) &&
        (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ c(r[p], r[q]) <= 0)
```

Four promises: as long as `t`, made of `t`'s elements, each as often as in `t`, and in `c`'s order.
`elems(t)` is the set of t's elements, and it is what `c` is asked to order: not every element of S, only
those that are there. So the function you give must *be* an order of them ([§49.1](function-sets.md#naming-a-set-of-functions)), and one that is not is
refused where you call:

<!-- file docs/book/code/induction/no-order.oro -->
```oro
use io
use sort

export fn main() {
    r = sort.by(array { 503, 87, 512 }, fn(u, v) { u - v + 1 })
    io.print_int(r[0])
}
```

<!-- gen go docs/book/code/induction/no-order.oro -->
```
oro: main, line 5: sort.by(Int)'s `where` is false at a call: sort.by(Int) requires ∀ u ∈ elems(t) : ∀ v ∈ elems(t) : c(u, v) == 0 - c(v, u), which does not hold
```

`u - v + 1` says that 503 comes after itself. Given such a comparison, sorts in other languages
answer in some order or other, and a few read outside the table. C's `qsort` leaves what happens
undefined. Java's may stop with *Comparison method violates its general contract!*, if it
happens to notice.

### Using the promise

A promise is worth what it lets the caller prove. [Chapter 46](proofs.md)'s `least` asks for a table in order and
answers its first element. Sort a table first, the wrong way round:

<!-- file docs/book/code/induction/no-unsorted.oro -->
```oro
use sort

fn least(a ∈ Array(0..1000)) (r ∈ Int)
    where len(a) >= 1 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])
    ensure ∀ k ∈ 0..len(a)-1 : r <= a[k]
{
    a[0]
}

export fn lowest(t ∈ Array(0..1000)) (Int) where len(t) >= 1 {
    least(sort.by(t, fn(u, v) { v - u }))
}
```

<!-- gen go docs/book/code/induction/no-unsorted.oro -->
```
oro: lowest, line 11: least requires ∀ i ∈ 0..len(a) - 1 : ∀ j ∈ 0..len(a) - 1 : i <= j ⇒ a(i) <= a(j), which does not follow here
  known: 0 < len(t)
  false at: len(t) = 2
```

`v - u` puts the greatest first. With `fn(u, v) { u - v }` it compiles. The compiler has connected the
two headers, the sort's `ensure` and `least`'s `where`, through the comparison you wrote between them.
`examples/logic/lookup.oro` goes one further, and gives the sorted table to [chapter 46](proofs.md)'s binary search:
a search that answers wrongly on an unsorted table cannot be given one.

Counting answers questions by itself, too. Two words are **anagrams** when each letter is as often in
one as in the other, *listen* and *silent*. The program in `examples/logic/anagram.oro` sorts the letters of
both and compares, and what it promises is the definition:

<!-- part examples/logic/anagram.oro -->
```oro
fn anagrams(a ∈ Array(0..255), b ∈ Array(0..255)) (r ∈ Bool)
    ensure r ⇒ len(a) == len(b) && (∀ x ∈ Int : sort.count(a, len(a), x) == sort.count(b, len(b), x))
```

Its proof uses one theorem of the library, `sort.alike`: two tables with the same elements in the same
places hold each x as often.

### Ties

[Chapter 18](state.md)'s sort by the last digit kept 41 before 31, because it came first, and called that **stable**.
The order calls the two equal, so "in order" says nothing of which comes first, and `sort.by`'s header
does not either. When you need it promised, ask for the *positions*:

<!-- file docs/book/code/induction/places.oro -->
```oro
use io
use sort

export fn main() {
    people = array { "Ada", "Bob", "Cleo", "Dan", "Eve" }
    ages   = array { 36, 41, 36, 29, 41 }
    p = sort.places(ages, fn(u, v) { u - v })
    loop i = 0 {
        i >= len(p) -> ()
        else -> { io.print_line(people[p[i]] ++ " " ++ decimal(ages[p[i]])); again(i + 1) }
    }
}
```

<!-- run go docs/book/code/induction/places.oro -->
```
Dan 29
Ada 36
Cleo 36
Bob 41
Eve 41
```

`sort.places(t, c)` answers where each element of the sorted table *was*: the youngest is at position 3,
the next at 0. So it can order one table by another, as here, names by ages. And its `ensure` says that
of two elements the order calls equal, the one that stood first stands first: Ada before Cleo, Bob
before Eve. Positions have no ties, so for them there is nothing left unsaid.

## 54.2 A machine that never compares

The 1890 census of the United States was counted by Herman Hollerith's machines, from holes in cards,
and the sorters that grew out of them were in offices for the next seventy years. A sorter looks at *one
column* of each card and drops the card into one of ten pockets, by the digit punched there. To sort a
deck by a three-digit number you run it through three times. And you start with the **last** digit.

That seems backwards. After the first run the deck is in order by its units, and the second run, by
tens, scatters it again. Here are twenty numbers, as dealt, and after the first, second and third run:

<!-- run go examples/logic/cards.oro -->
```
0 389 778 167 556 945 334 723 112 501 890 279 668 57 446 835 224 613 2 391
0 890 501 391 112 2 723 613 334 224 945 835 556 446 167 57 778 668 389 279
0 501 2 112 613 723 224 334 835 945 446 556 57 167 668 778 279 389 890 391
0 2 57 112 167 224 279 334 389 391 446 501 556 613 668 723 778 835 890 945
```

It works because of ties. In the second run, 613 and 112 and 2 are dropped by their tens, and any two
cards that fall in the same pocket keep the order they came in, which was the order of their units. So
within a pocket they are sorted already. After the last run the hundreds are in order, and within one
hundred the tens, and within one ten the units, and that is what it means to be sorted.

The argument is an induction on the runs, and the program states one run as a function. `d` is the digit
a run looks at, `k` is whatever the deck was already in order by:

<!-- part examples/logic/cards.oro -->
```oro
// one run: a deck in order by k comes out in order by (d, k), the same cards
fn run(a ∈ Array(0..999), d ∈ fn(x ∈ 0..999) (0..9) pure, k ∈ fn(x ∈ 0..999) (0..999) pure) (r ∈ Array(0..999))
    where ∀ p ∈ 0..len(a) - 1 : ∀ q ∈ 0..len(a) - 1 : p <= q ⇒ k(a[p]) <= k(a[q])
    ensure len(r) == len(a) &&
        (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ d(r[p]) < d(r[q]) || d(r[p]) == d(r[q]) && k(r[p]) <= k(r[q])) &&
        (∀ x ∈ 0..999 : sort.count(r, len(r), x) == sort.count(a, len(a), x))
```

*In order by d, ties in order by k, and the same cards.* Then the sort is three calls, and each call's
promise is the next one's premise:

<!-- part examples/logic/cards.oro -->
```oro
fn sorted(a ∈ Array(0..999)) (r ∈ Array(0..999))
    ensure len(r) == len(a) && (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ r[p] <= r[q]) &&
        (∀ x ∈ 0..999 : sort.count(r, len(r), x) == sort.count(a, len(a), x))
{
    ones = run(a, fn(x) { x % 10 }, fn(x) { 0 })
    tens = run(ones, fn(x) { x / 10 % 10 }, fn(x) { x % 10 })
    assert ∀ p ∈ 0..len(tens) - 1 : tens[p] % 100 == tens[p] / 10 % 10 * 10 + tens[p] % 10
    all = run(tens, fn(x) { x / 100 }, fn(x) { x % 100 })
    assert ∀ p ∈ 0..len(all) - 1 : all[p] == all[p] / 100 * 100 + all[p] % 100
    all
}
```

The two assertions are arithmetic, that a number is its digits. Run the columns in the other order and
the second call is refused: the deck is not in order by what it claims. The whole program, with the
four theorems `run` needs, is [cards.oro](../../examples/logic/cards.oro).

## 54.3 The sieve, with nothing to trust

[Chapter 18](state.md) crossed out multiples to find the primes, and gave two reasons in prose. Crossing out may
start at i·i, "because the smaller multiples were crossed out when 2, 3, … had their turn". And the whole
thing may stop once i·i passes n. Both are true. Both are exactly the kind of sentence that is
written in a comment, believed, and one day found wrong by one.

[eratosthenes.oro](../../examples/logic/eratosthenes.oro) is the sieve with every such sentence proven. It is
the longest proof in this book, and you can read it now. First, what does "k divides n" mean, to
something that only knows recursion? Take k away as often as you can, and see what is left:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn left(n ∈ Nat, k ∈ 1..) (Int) { if n < k { n } else { left(n - k, k) } }
fn many(n ∈ Nat, k ∈ 1..) (Int) { if n < k { 0 } else { many(n - k, k) + 1 } }

// 1 where nothing in 2..k divides n, and 0 where something does: n is prime where clean(n, n - 1) is 1
fn clean(n ∈ Nat, k ∈ Nat) (Int) { if k < 2 { 1 } else if left(n, k) == 0 { 0 } else { clean(n, k - 1) } }
```

`k` divides `n` where `left(n, k)` is 0. A number is prime where nothing from 2 up to one below it
divides it, `clean(n, n - 1) == 1`. (`clean` could answer true and false, as [§52.2](induction.md#saying-what-a-thing-is)'s `sorted` does. It answers 1
and 0 because those are the numbers the sieve's table holds, so the claim below is a plain equality.) Nothing
here is efficient, and nothing has to be. It is the definition, as short as it can be made, because
the definition is the one part nobody can check for you.

The promise is then one line. `t[i]` is 1 exactly where i is prime:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn sieve(n ∈ 2..10000000) (t ∈ Array(0..1)) ensure len(t) == n && (∀ i ∈ 2..n - 1 : t[i] == clean(i, i - 1))
```

Between the two are nineteen theorems, half of them one line. Some are what a child knows and a machine
must be told, such as *what divides a divisor of n divides n*:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn through(n ∈ Nat, k ∈ 1.., q ∈ 1..) () where left(n, k) == 0 && left(k, q) == 0 ensure left(n, q) == 0
{
    if n >= k { assert less(n, k); assert through(n - k, k, q); assert sum(n - k, k, q) }
}
```

And this is the sentence about i·i. A multiple of p below p·p has another factor, and that factor
is below p, so the number was crossed out on an earlier turn:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn small(i ∈ 2.., p ∈ 2.., k ∈ 1..) () where i < p * p && k < i && p <= k && left(i, k) == 0 ensure clean(i, p - 1) == 0
{
    if clean(i, p - 1) == 1 {
        assert other(i, k)
        assert whole(i, k)
        assert least(many(i, k), k)
        assert most(many(i, k), k, p)
        assert below(i, p - 1, many(i, k))
    } else { assert bit(i, p - 1) }
}
```

Two things in it are new. The `if` asks a question no program could, whether `clean(i, p - 1)` is 1,
and `clean` is never run. In a proof nothing is run, so this is not a test. It is a **proof by
cases**: suppose it is 1, and the five steps end in a contradiction; suppose it is not, and it is 0.
Each case owes the conclusion at its end. And the theorems in the first case are used *at* `many(i, k)`,
the other factor itself, which no variable holds.

The program at the bottom is [chapter 18](state.md)'s, two loops and a store:

<!-- run go examples/logic/eratosthenes.oro -->
```
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97
78498
```

There are 78,498 primes below a million. That number can be looked up. What cannot be looked up, and
is now known, is that the program would be right for any bound you gave it.

## 54.4 What a proof may not do

**It must end.** A loop that never ends makes every claim after it true, since nothing comes after it. In a
program that is harmless: the program hangs, and the false claim is never reached. A proof is not run, so
there is nothing to hang, and the false claim would be believed. Each loop in a proof, and in anything a
proof calls, must be *proven* to stop:

<!-- file docs/book/code/induction/no-loop.oro -->
```oro
fn spin(n ∈ Int) (r ∈ Int) ensure n < r - 1000 && r <= 100 {
    loop i = 0, h = 0 invariant i == 2 * h && 0 <= h && h <= 50 {
        i % 2 == 1 -> i
        h >= 50 -> again(0, 0)
        else -> again(i + 2, h + 1)
    }
}

fn negative(n ∈ Int) () ensure n < 0 {
    x = spin(n)
    assert x <= 100 && n < x - 1000
}

export fn at(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) == 10 {
    assert negative(n)
    t[n + 50]
}
```

<!-- gen go docs/book/code/induction/no-loop.oro -->
```
oro: negative: a loop in a proof is not proven to end, and a proof is never run: what is known after a loop is so only where it has an end (ADR 0230)
```

`spin` waits for an even number to be odd. It never answers, so its `ensure` can say what it likes of the
answer. Through it, `negative` proves that every integer is below 0, and `at` would read
position 59 of a table of 10. The compiler accepted such a program once, for part of a day in
December 2026, until somebody asked what a proof that never ends had proven.

**It must do nothing.** A proof prints nothing and writes nothing, and an `abandon` in it proves nothing.
Stopping is how a program avoids a case; a proof that stopped would have avoided it without saying so.
A function with a theorem's header whose steps *do* something, print a line say, is no proof. It is an
ordinary function: it runs where it is called, its `ensure` is proven of it as of any other, and it may
not call itself.

**It is not a value.** A theorem used where a number is wanted is refused:

<!-- file docs/book/code/induction/no-value.oro -->
```oro
fn fine(n ∈ Nat) () ensure n + 1 > n { }

export fn f(n ∈ 0..9) (Int) { fine(n) }
```

<!-- gen go docs/book/code/induction/no-value.oro -->
```
oro: f: its header says it answers Int, and its body answers nothing, ()
```

**And there are no axioms.** A theorem with no proof is refused, so there is no way to write "trust me" in
a program. What is believed without proof comes from one place only, the host's own functions, and that
is [chapter 65](targets.md).

## What to remember

- **`sort.by` promises** the same elements, each as often, in your order, and asks that it be one.
  **`sort.places`** promises the order of ties as well.
- **A proof must end and must do nothing**, and leaves nothing in the program.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#induction).

Next: [chapter 55](machines.md), State machines.
