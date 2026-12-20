# A number is held by what its readers ask

2026-12-20, for hamza: where the algebra points for "one choice of representation" ([rewrite-research](rewrite-research.md) §3.7). I had recommended closing that item, and this note takes it back.

**Status**: agreed, steps 1 to 3 ([ADR 0257](decisions/0257-a-number-is-held-by-what-its-readers-ask.md)), and built the same day ([demand](../gauntlet/results/demand-2026-12-20.md)). Two things below were not so: `SelectDouble` asks whether the target has each operation in two words, a question of its own, and stays; and one pass went, not four. JavaScript's 32 bits are built too; step 4 was measured and closed (§7, hamza, 2026-12-20).

**The short version.** Not to a table of representations. The passes that choose a residue each ask the same question of a value's uses, each with its own list of what a use is, and the question has one answer, computed from one line for each operation: *how many of its low bits do my readers need?* That number is the representation.
Measured, the passes hold in integers of any size what one word holds: a generator read `mod 2^32` at its end takes 383 ms on Go, and 17 when the program cuts it every round by hand. Recommended: build it, in four steps, the first a test.

## 1. What there is

`Fuse` computes a term in a word under a `mod 2ⁿ`. `SelectRing` does under a proof that the term's value fits. `RingDouble` does both for two words, and `SelectDouble` holds intermediates in two words where each use reads them back. Four files, and one shape in all four: *the greatest set of operations such that every reader of each cannot tell its residue from it*.
What a reader may be was learned by each apart: a loop's variable (ADR 0153), an arm's value (ADR 0198), a table's element, a name a test gives. `Fuse` knows none of these: its term is a tree, each operation read once.

Twelve programs of one line, each with a result of at most 40 bits that one word computes:

| | today, on Go and windows |
|---|---|
| `(a * b * a) mod 2`, `((a * b * a) mod 2^64) >> 56`, a store of `(a * a * a) mod 2^32` | one word |
| `((a * b * c) >> 10) mod 2^32`, and with `/ 1024` | integers of any size |
| `s = s * 1103515245 + 12345` in a loop, then `s mod 2^32`, and `(s >> 8) mod 2^32`; `s * s + 1`, then `s mod 4 == 3` | integers of any size |
| `x = if q { a * b * a } else { b * b * b + 1 }; x mod 2^32` | integers of any size |
| `x = a * b * a`, read by `x mod 2` and by `x mod 2^32` | integers of any size |
| a product shifted, squared and shifted; a product, `| 5`, `>> 4`, `& 255` | integers of any size |

## 2. The algebra

### 2.1 What a reader asks is an equivalence

Let x be an integer of the program and g what the rest of the program makes of it. g does not read x but x up to the equivalence x ~ y ⇔ g(x) = g(y). A carrier holds r(x). **r will do for x exactly where the carrier decides what is asked, on the values x may have**:

    ker r ∩ (φ × φ) ⊆ ~,   φ the set x is proven in.

Both halves are old. A context as what it asks of its argument is Wadler and Hughes's projection (1987), made an equivalence by Hunt (1991). φ is what our facts are. A representation is what lies between.

### 2.2 For a machine word the equivalences are a chain

The carrier of k bits is r(x) = x mod 2ᵏ, so what is asked is cut to a number: **d(x), how many low bits of x are needed**, 0 ≤ d ≤ ∞. Each operation gives, for k bits of its result, how many of each operand:

| operation | bits of the operand for k of the result |
|---|---|
| `+ − ·`, negation, `& \| ⊕ ~` | k |
| `<< c` | k − c |
| `>> c`, and `/ 2ᶜ` of a natural | k + c |
| `mod 2ᵐ`, `& (2ᵐ − 1)` | min(k, m) |
| a π, an ascription, an arm's value, a loop's variable, a table's element | k, of each thing that flows in |
| a comparison, another quotient, an index, a call, a result | all of it |

This is the modulus of continuity of the operation on the 2-adic integers. Those of the first row are Lipschitz with constant 1: Klimov and Shamir's T-functions (2002), where no bit of the result depends on a higher bit of an operand. A right shift is continuous too, and costs c bits. An order is not continuous, so it asks for all.

**"All of it" is a number as well.** Where φ lies in a word, read signed or unsigned, x mod 2⁶⁴ decides x on φ, so all of x is 64 bits. So let w(x) be how wide x is *proven* to be: 64 where its fact or a proof puts it in a word, 128 in two, ∞ in none; a join is as wide as what comes into it. w runs forward, d backward, and

    d(x) = min( w(x), the most any reader asks ).

**Theorem.** Take the least d that satisfies these. Hold each x in any carrier of at least d(x) bits, compute each operation in the ring of its result's carrier, and read a whole x by the one element of φ with its residue. Then each reader gets what it would have got. *Proof*: by induction on the steps of a run, x̂ ≡ x (mod 2^d(x)) for every value: the table is each operation's
step, a jump or an arm is the identity, and a whole read is §2.1 with r = mod 2^w. It is an invariant of runs, so a loop needs nothing more. The least d exists, since each rule is monotone and d may be cut at 128 and then ∞. ∎

### 2.3 What falls out

- **There is nothing left to choose.** The row of x is the least carrier of d(x) bits, and the cheapest one is the least. The representations are the points of a chain, and the table is one line for each operation, not one for each operation at each representation.
- **The four passes are its values**: `Fuse` is d under a `mod`; `SelectRing` is d cut by w = 64 of a value proven to fit, in ADR 0239's words, a fit owed where a value is read; `RingDouble` and `SelectDouble` are the same at 128. A dead value is d = 0.
- **S and U are not two representations.** One carrier, the ring, and two readings of it ([carried-research](carried-research.md) §2.2). Where φ lies in neither but is narrower than 2⁶⁴, lo..lo + 2⁶⁴ − 1, the order is still read, by x − lo unsigned.
- **It corrects ADR 0239's item 3**, which lists a right shift among what reads the integer. It reads c bits more.

**What it is not.** A residue is for a carrier that is a ring. JavaScript's Number is none, its exact window ±2⁵³ is held as today, and its rings are the 32 bits of its operators, the pair and `BigInt.asUintN`. Numerals, limbs, the host's integer, scaled decimals and doubles are no points of this chain: they are what holds d = ∞, and their passes stay.

## 3. What was measured

A probe, in no commit: d computed beside the compiler, changing nothing.

**The theorem, run.** Random programs of loops, arms, shifts, products and bit operations, run over ℤ twice, the second time with a random multiple of 2^d(x) added to every value x as it is made:

| | programs | runs | values moved | answers changed |
|---|---|---|---|---|
| d bits kept | 983 | 4,915 | 98,859 | **0** |
| one bit fewer | 118 | 590 | 13,676 | 313 |

It earned its place: the first version of the table had a clause of mine that was false, each operand of `x & y` excused from the bits above the other's length, and 10 of 1,780 runs showed it. Only a constant's zeros are kept.

**What the passes hold too dear**, Go and windows:

| | values held in any size | one word enough | two enough | operations in two words | one enough |
|---|---|---|---|---|---|
| the examples and the differential, 50,428 values | 1,294 | 389 | 63 | 56 | 0 |
| 240 random programs, 15,411 values | 1,219 | **1,116** | 32 | 302 | **248** |

The corpus shows less because it was written by people who knew to write `mod 2^64` in every round; 332 of its 389 are in differential cases, most made to exercise large integers. And the rule asked more than the passes get by with for one value of the 50,428, in `big/render.oro`, which I have not explained.

**What it costs.** 20,000 rounds of `s * 1103515245 + 12345`, in ms, about 8 of each the process:

| | read `mod 2^32` at the end | cut `mod 2^64` every round |
|---|---|---|
| Go | 383 | 17 |
| windows | 98 | 8 |

It is quadratic: the number grows by 30 bits a round.

**And correct programs are refused where the passes meet**: 17 of 1,000 random programs on Go, all correct. A value of two words that an arm or a loop carries reaches a printer that has no such operation; an unsigned value flows into an `&` typed signed, and the IR does not verify. They are the faults of §1's lists meeting, found here by the way, and are owed whatever is decided.

## 4. The design

One analysis, `ir/demand.go`: w forward from the facts and the proofs that a fit has, d backward by the table, one fixed point over a function, everything above in one page. What chooses a residue asks it.

1. **The theorem as a test in the check** (§3's run, its one bit fewer its planted fault), and a law beside the eleven: *a residue taken every round or at the end is one program*. Ends when both run. Nothing of the compiler changes.
2. **One word.** `Fuse` and `SelectRing` read d: through loops, arms, names, right shifts. Ends when the twelve programs of §1 are words on Go, the JVM and windows, the random programs' 1,116 are none, and `SelectRing` is gone.
3. **Two words.** The selections of `SelectDouble` and `RingDouble` are d at 128; the rewriting below them stays. Ends when the 17 refusals are none and the two selections are gone.
4. **The unsigned word is a reading**: chosen where a value is read, and not a type that flows. Ends when no flow converts between S and U and no printed program is slower. This is the step I am least sure of: the types reach the verifier and four printers. It is to be decided again after 3.

By 3, some 900 lines of selection are replaced by about 250. I do not claim more: the rewriting, the kernels and what holds d = ∞ stay.

**After that, if a measurement asks**: 32 bits on i686 and JavaScript, where a narrower ring is a cheaper one; today d says which values they are.

## 5. Against

- **The corpus gains little.** True today: our programs were written around the gap. The gain is for a program written as its meaning reads, and the cost of the gap is silent, a note that says "arbitrary precision" and a program some forty times slower.
- **A loop could be slower.** What is computed modulo the word loses LLVM's `nsw`. The rule takes a residue only where the value is in no word, so no operation proven to fit loses its flag, and the gauntlet says so or the step is wrong.
- **Compile time.** One linear walk, repeated until d stops rising; to be measured, and the function's facts are there already.
- **It is another analysis.** It is four fewer.
- **Was the old recommendation wrong, or only early?** Wrong in its reason. "The passes already make the one choice" is a theorem of rho-research §11, and it is about the rows they know, for the uses they know. The eleven equations did not show it because none of them moves where a residue is taken.

## 6. For hamza

1. **Build steps 1 to 3**, then decide 4 by what they cost. Recommended.
2. Or the first alone, with the 17 refusals fixed where they are: the gap then stays, and is written down.

## 7. Step 4, measured before it is built (2026-12-20, evening)

hamza: after the push, the next plan's first. Measured on the corpus's IR texts (`.check/ir`, 869 programs) before anything changed:

| | Go | the JVM | windows |
|---|---|---|---|
| values typed `u64` | 321 | 222 | 21,469 |
| U's operations (`u64+` … `u64>>`) | 210 | 150 | 11,446 |
| conversions (`u64-of`, `int-of-u64`) | 222 | 188 | 11,005 |
| values in U past S typed by their range | 19 | 19 | 58 |

Windows' are the numerals of any length, whose digits are words of U. The browser has none: its unsigned word is a pair of digits (`pairs.go`), a representation of its own, and stays.

**What it does not cost**: the selection (`ir/words.go`) is under a hundredth of a compile in the profiles of `pidigits`, `words` and `ledger` on windows; no wrong answer of [wrong-answers.md](wrong-answers.md) is of it. **What it costs**: a value typed `u64` has no range in the text, so what the IR proved of it is lost to everything that reads only the text (the printers' range attributes, `ir/judge`); 98 planted faults keep `words.go` and `expanddouble.go`'s rows; 149 of the 870 commits since 2026-11-20 name the unsigned word or a row.

**What it is.** A value is an integer, held as the residue of a 64-bit word. `+ − · & | ⊕ ~ <<` are the ring's, and read no sign. What reads one is an order, a division, a remainder, `>>`, a widening (to two words, to a double) and a crossing into the host (a decimal, a host's `uint64` or `int64`). At each of those the reading is the operand's range: signed where it lies in S, unsigned where in U, either in S ∩ U. So the reading is a function of the range, and a type `u64` says nothing a range does not, and loses the range.

**The steps**, each a check from scratch and a measurement, stopped where a printed program is slower:

1. **R1, the range is the type.** A value of U is typed by its range, `(int 0 18446744073709551615)` or narrower; the spelling `u64` leaves the IR's types, and the verifier's flow is containment, which already says that a value past S does not flow into S. Nothing printed changes.
2. **R2, U's operations are the language's.** `u64+` … `u64>>` become `add` … `shr`, wrapping or exact by the proof as every operation; a printer reads the operands' ranges for an order, a quotient and `>>`.
3. **R3, the conversions are what they are.** `u64-of` is `mod 2^64` and `int-of-u64` the signed residue: the identity on the bits, and on the integer where both readings agree, where they are taken out.
4. **R4, the printers.** Go declares a variable `uint64` where its range is past S, and converts where a value of one reading meets the other: Go's printer first, as hamza said, each program timed against today's.

**Closed before R1 was built** (hamza, 2026-12-20). Step 4's premise holds where a word has no sign, LLVM's and the JVM's, and not on Go: a value whose range lies in S ∩ U is held as one reading or the other by what it meets, and Go declares it so. That is a representation, chosen by the least fixed point of its uses
([rho-research](rho-research.md)), and no function of the range; so the type `u64` is to stay, and R2 to R4 do not follow. What would follow is R1 alone, a `u64` that carries its range, and it is wider than it looks: the 98 readers of a range take one inside S for a signed word, so the unsigned word's range would need readers of its own, for
ranges the printers and the judge would read and nothing measured asks for. It is in [not-built.md](decisions/not-built.md).

## Literature

P. Wadler and R. J. M. Hughes, *Projections for Strictness Analysis*, FPCA 1987. S. Hunt, *PERs Generalise Projections for Strictness Analysis*, 1991. A. Klimov and A. Shamir, *A New Class of Invertible Mappings*, CHES 2002, and *Cryptographic Applications of T-functions*, SAC 2003. M. Stephenson, J. Babb and S. Amarasinghe, *Bitwidth Analysis with Application to Silicon
Compilation*, PLDI 2000. M. Budiu, M. Sakr, K. Walker and S. Goldstein, *BitValue Inference: Detecting and Exploiting Narrow Bitwidth Computations*, Euro-Par 2000: unused bits run backward, for hardware. All of them start from a machine's words. Here the program is of ℤ, so the same analysis decides what a correct word is, and not which of its bits are waste.
