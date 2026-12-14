# Two words are a ring too

2026-12-14. The first part of step 7 of [carried-research.md](../../docs/carried-research.md) §5: the double word as ℤ/2¹²⁸. Its condition was met: one of the laws still failed, a product over a sum whose value is two words'.

## The program

Lehmer's generator of random numbers (1951), `s := s * m mod 2^128`, its answer the state's high word; and PCG's of 64 bits (O'Neill 2014), `s := s * m + c mod 2^128`, whose m takes two words itself ([random.oro](../../examples/hash/random.oro)). Both say what they mean, a number modulo 2^128, and no word of it. Before: refused on Go, windows and the
JVM, and integers of any size on the browser.

## The algebra

r : ℤ → ℤ/2¹²⁸ is a homomorphism of rings, as onto one word. So whatever a term of +, −, · comes to on the way, its last operation's residue is its value's. And a residue of 2¹²⁸ is two digits, so the ring is computed in words with one product of two words held in two:

    a ± b = (aₕ ± bₕ + ⌊(aₗ ± bₗ) / 2⁶⁴⌋) · 2⁶⁴ + (aₗ ± bₗ) mod 2⁶⁴
    a · b = (aₕ·bₗ + aₗ·bₕ + ⌊aₗ·bₗ / 2⁶⁴⌋) · 2⁶⁴ + aₗ·bₗ mod 2⁶⁴

the high digits modulo 2⁶⁴, where they wrap. **No operation was added**: each of these the double word or fusion had, so no printer changed. I had begun with a new mode of every operation, read in forty places; the digits needed none.

It is read in two ways: under `mod 2ⁿ`, 64 < n ≤ 128; and by a proof, where the value is proven in two words and its term leaves them. The prover is asked of two words as it was of one.

Go's loop for Lehmer's is what one writes by hand:

```go
v45h, v45l := bits.Mul64(v17, uint64(15750249268501108917))
v62 := (int(v16) * (-2696494805208442699))
v66 := (int(v45h) + v62)
```

| 10⁹ numbers, seconds | Go by hand | Go | windows |
|---|---|---|---|
| Lehmer's | 0.90 | 0.93 | 0.92 |
| PCG's | 1.65 | 1.66 | 1.39 |

The two on the right with their process's start, some 0.02.

## A wrong answer, a month old

PCG's answers were wrong at first, and not the same on two targets. One cause was mine, a high digit left out of a sum. The other was not. **On windows `(v + q) mod 2^64` of an integer v of any size was 2^63 short** wherever the answer is 2^63 or more, since 2026-11-15. A sum fused under a `mod` whose operand is held exactly is computed exactly, and was then
brought into a word by the retraction ℤ ⇀ S, which is defined on a word alone. What is asked for is the residue, which is of every integer: its low 64 bits. On Go the same line read `big.Int.Int64()` outside its range; its documentation calls that undefined, and it gave the right bits.

No random program had a residue of a large number in it. One has now ([randomresidue_test.go](../../cmd/build/randomresidue_test.go)): loops whose state is a number modulo 2ⁿ, n to 130, of words, numbers to 2^128, shifts and now and then an integer of any size. 360 loops on each of Go and windows: none wrong, after three right ones were refused, all three
before today:

- `v mod 2^64` of an integer of any size, at a result that is a word. What is made of exact values may not reach a place that holds a word; a remainder was known to stop that, and a mask not. The rule is now one: **what is proven in a word comes back into one**, whatever made it.
- `x >> 0` of two words: a shift by nothing is x.
- `x << k` under `mod 2^64`, k known below 64 and no constant, as a rotation has it: an integer of any size.

## What bounds a product

The one pair of programs that had failed the law still did, after 160 others held: `(a + b) * (c - a) + (a + b) * a` is `(a + b) * c`, which two words hold, and each part alone is at an end they do not. The prover knew a product by its sign only, and did not prove so much as `s * c <= 2^50` from the two ranges. Where a ≥ A and b ≥ B, (a − A)·(b − B) ≥ 0,
which is linear in a, b and a·b: McCormick's envelope (1976), four of them, one at each corner. Each carries its own premises, so each is true wherever it stands.

It proved something I took for false. The sieve of Eratosthenes stopped at p² ≥ n − 1 was the test's example of a mistake, and it was accepted. It is a mistake where n − 1 is a square. The program asks for 100, and p² ≥ 99 only where p is 10. It is refused at 5, 10, 26, 50, 101 and 122, and of any n.

## The laws

Nothing of them is owed now. Each of the eleven on 80 fresh pairs of programs on Go and on windows, 1,760 in all, and none fails.

## Paid and bought

- **Compiler**: 330 lines (`ir/ringdouble.go`) and 160 elsewhere. **Compile time**: the same on twelve programs of the corpus, timed beside the last commit's; `factorials`, which is two words' arithmetic, 0.17 s and 0.24.
- **Emitted text**: none of the corpus's changes.
- **Refusals**: the two generators, and the shapes above, are accepted. None is added.
- **Not built**: a join of such residues, `x = if c { a * b * 8 } else { … }; … mod 2^128`, is an integer of any size; the JVM prints no unsigned word (to be archived).
