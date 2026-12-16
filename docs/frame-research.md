# A region that dies in its own call: the data stack, again

Status: **superseded by [ADR 0244](decisions/0244-one-allocator-the-heap-by-classes.md) and [0245](decisions/0245-one-allocator-subsumes-the-frame-and-the-record.md)**: measured with code placed alike, allocation was not π's gap, and one allocator's free list is the stack §3 derived. decided, 2026-12-16 (hamza: "I agree to all 4"; the fifth, our numerals on the browser, not now): [ADR 0241](decisions/0241-a-region-that-dies-in-the-call-that-made-it-is-the-frames.md), [0242](decisions/0242-a-loops-numerals-go-round-with-it-on-the-llvm-layer.md), [0243](decisions/0243-a-dead-values-storage-serves-the-next-on-every-target-whose-storage-is-mutable.md); question 3 is the plan's research. ADR 0241's first step is built ([frames](../gauntlet/results/frames-2026-12-16.md)): a region dies in its call and its block, a fixed slot in lines of its own where the facts bound it. It answers what
[pidigits2-2026-12-16](../gauntlet/results/pidigits2-2026-12-16.md) left as "a design question before it is code": the
division's temporaries, which die inside it after its last allocation, so nothing in one call reuses them.

**It is not new.** [integers-research.md](integers-research.md) §5.7 took it from Goose (van Oortmerssen), whose
default it is: every value of run-time size on a data stack, popped at its scope's exit. [ADR 0096](decisions/0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md)
item 6 decided it, and [ADR 0100](decisions/0100-a-dead-region-serves-a-request-it-fits.md) replaced it the next day
(hamza, 2026-11-10). The first draft of this note derived it again without citing §5.7; §2 says what has changed
since, and why the question returns.

## 1. The question

The digits of π on windows at 6,000 digits run in 546 ms, 1.27 times Go by hand. `nat.div` makes 137,071 of the
program's 294,000 heap allocations, 5.3 a call:
- `v` and `u`, the divisor and the dividend normalized (`mul_small` by 2^sh);
- the first window, `slice(u, kq, n − 1)`;
- the quotient `o`;
- the rounds' remainders, `msub` and `addv`.

Only the quotient leaves the call. The rest die in it: the remainders inside its loop, where R1d's
token hands each to the next round (ADR 0100), and `v`, `u` and the last remainder at its end, after its last
allocation. A quotient of π's has one or two digits, so the loop has one or two rounds, and almost every one of
these regions is allocated and released once. The next call allocates the same regions again, of the same classes.

Three answers were named: several tokens a call; the temporaries handed back to the caller; and, unnamed until
now, the stack.

## 2. What was decided, and what changed

§5.7 kept three of Goose's rules: storage chosen by size class; a table of run-time length that dies inside the IR
region that made it on a data stack, popped at the region's exit; and construction in place at a join. It refused
Goose's specialization per destination because "β inlines every call of the program into its entry point
(ADR 0071), so every value's destination is already in the one function the IR sees". ADR 0100 then replaced the
data stack with a token by fit. Its reason was the loops K(ℕ\*) had just made common, whose carried values
interleave and are not LIFO.

**The premise changed the same day.** [ADR 0101](decisions/0101-a-library-instance-is-a-function-of-the-program.md)
made a library instance a function of the program, called, not inlined. Since then a K(ℕ\*) operation's
temporaries die inside a call, and a call is a boundary that §5.7's argument assumed away. Two things follow:
- ADR 0100's token answers the loops but not the call. Every call of `div` allocates its temporaries afresh.
- §5.7's reason for refusing Goose's destination passing through calls, that there are no calls, is no longer
  true. Destination passing would also let a caller give the quotient its storage; ADR 0125's token is half of it.

So the question is a reversal of hamza's 2026-11-10 decision for one family, the regions that die in the call
that made them, and it needs a new ADR. This note gives the algebra and the measurement that would ground it.

## 3. The algebra

**The lifetimes.** Write each region's life as an interval of the run, [allocated, released]. ADR 0100's
equation reuses a dead region for the next request of its class:

    release(p, b) ; q ← region(b′)   ≡   q ← p      when class(b′) = class(b)

R1b applies it inside a region, R1d across a back edge, and ADR 0125 across a call, from a caller's dead region to
its callee's result. Each needs the release and the request to meet at one point of one function, with a token
carrying p between them.

**A region that dies in the call that made it.** Let f allocate p, outside every loop of f, and release it in f
on every path: ownership's fixed point (`ir/modes.go`) says f owns p, no operation takes or puts it, it is not
f's result, and W11 places its release in f. Then p's interval lies inside f's activation. Two activations of
f, or of any two functions, are either nested or disjoint: that is what a call is. So these regions form a
**laminar family**, any two intervals nested or disjoint, and a laminar family is served by a stack.

**Proposition.** On a stack, ADR 0100's equation holds at every call without a token. Let A and A′ be
consecutive activations made by one caller. A pops its frame when it returns, so the stack's top is back where A
found it, and A′'s first allocation takes A's first address. A′ takes each of A's regions in turn wherever its
sizes fit. This is ADR 0125's first rule, that a release commutes with a call that does not read the released
region, applied to all of f's temporaries at once, with the stack's top in place of the token. It is Tofte and
Talpin's `letregion ρ in e` (Information and Computation 132(2), 1997), with e the body of f.

**What is not laminar.** ADR 0100 gave up the data stack for one reason: a loop's carried value outlives the
iteration that made it while its successor is born, as in fib's (a, b) → (b, a + b), and that is not LIFO. The
same holds here: a region made inside a loop is not in the family. If it sits in the frame, every iteration adds
to the frame until the return. Those regions stay on the heap with R1d's alternation, as the division's remainders
already do.

**The bound.** The language has no recursion (ADR 0014), so the call graph is acyclic and the stack's depth is
the heaviest path through it, Σ frame(f) along that path. That number is finite and computed. A frame holds one
region for each of its sites, so the frame is bounded whenever each site is. A site's size is a run-time quantity,
a numeral's length, which no fact bounds. So the site chooses at run time, as `class` already does (ADR 0100,
0107):
- frame when b ≤ C;
- the heap's classes above C;
- VirtualAlloc from 65,536 bytes.

The release at the region's death chooses by the same test: nothing for the frame, `release` for the others.
This is GMP's `TMP_ALLOC`, the stack below a threshold and the heap above it. With C fixed, frame(f) ≤ (f's
sites) · C, and the program's stack need is a sum the compiler states and hands to the linker (`/STACK`).

**What a good programmer does.** Go's `math/big`, the reference we are measured against, does exactly this for
these temporaries. In go1.27's `nat.go`, temporary storage for multiplication and division is a stack of words,
popped by `defer stk.restore(stk.save())` in each function that pushes. `natdiv.go` divides with `v`'s
normalized copy and its q̂·v on that stack, and marks and restores it inside its loop wherever a value dies in
its iteration. Go by hand gets this for free.

## 4. The designs

| | reaches the callee's own temporaries | changes signatures | state | built on |
|---|---|---|---|---|
| (a) several tokens a call | no | each instance's | none | ADR 0125 |
| (b) temporaries handed back, then (a) | yes, through every caller's loop | each instance's, and its callers' loop state | none | ADR 0125 read backwards |
| (c) the machine stack, a dynamic `alloca` | yes | none | none | W11, Σ_OS's `class` |
| (d) a data stack in the program | yes | none | one top pointer | W11, Σ_OS |
| (e) Goose's construction in place through calls | the results too | each instance's, by destination | none | ADR 0125, completed |

- **(a)** hands a callee more of its caller's dead regions. The division's temporaries die inside the division,
  and the caller never holds them, so (a) alone does not reach them.
- **(b)** returns them. f ends `(y, p₁, …, p_k)`, the caller releases each pᵢ or carries it round its loop to the
  next call's tokens. This is ADR 0125's equation read from right to left at the callee's end, and it is a stack
  written by hand:
  - the caller's loop state grows by k pairs for each callee;
  - a callee's callees add theirs, transitively (GMP's `_itch` functions compute exactly that scratch size);
  - a call outside any loop gains nothing.

  Its tokens are linear and W12 checks them, but every instance's arity and every caller's loop change for what
  (c) and (d) do inside one function.
- **(c)** gives each site in the family `alloca i8, i64 b` when b ≤ C, in the frame LLVM already has. It needs
  no runtime state, and the frame pops with the return. Windows probes a frame that passes a page with
  `__chkstk`, which `targets/windows/windows.oro` already imports from ntdll. i686 has a 32-bit address space,
  so its C and its `/STACK` are smaller.
- **(d)** is Go's `stack` and the ML Kit's region stack: one reserve of address space, a top saved at entry and
  restored at return. It holds any size up to the reserve. But it is state the decision does not see: a global
  that becomes per-thread when concurrency comes, and ADR 0125's "Why not" refused a free list in Σ_OS's
  allocator for being hidden. Here the pushes and pops would be the program's, placed and checked as W11 checks
  releases, so the objection does not hold as stated; the state remains. It is Goose's own form, and
  ADR 0096 item 6's.
- **(e)** is Goose §4.3 and §7.3, and Shaikhha et al.'s destination passing (FHPC 2017): the caller allocates the
  result's storage in its own frame or stack, from a bound of the result's size, and the callee builds into it.
  That would bring the quotient and the products into the family too. It is a larger change: each instance
  needs a size bound for its result, stated and proven, and its body is specialized by destination. It
  belongs after (c) or (d), once the frame exists for the callee's own temporaries.

## 5. Measured

An emulation, `build -keep`'s LLVM text for `examples/big/pidigits.oro` at 6,000 digits, at `rewrite`'s d33820c3:
- in `@nat.div` alone, every `HeapAlloc` became a frame or arena allocation;
- every `HeapFree` of such a pointer became nothing;
- a result found in the frame or arena was copied to the heap at the return, at its own class.

That leaves one heap allocation a call, the quotient's, in place of 5.3. All three builds print the same 6,000
digits (md5 aacf3f6d…). Alternated in the same window, fifteen runs each, the order changed from set to set, the
machine quiet (a first set of nine runs gave the arena 5 ms, the five since 16 to 25):

| | sets | best | median |
|---|---|---|---|
| as built | 5 | 534–539 ms | 540–569 ms |
| (d), an arena with a saved top | 5 | 515–521 ms | 524–553 ms |
| (c), dynamic `alloca` | 2 | 512–518 ms | 544–547 ms |

**About 20 ms, 3.7%**: some 111,000 allocation and release pairs, about 180 ns a pair, the class's computation
included. (c) and (d) are equal within the noise. `nat.render` treated the same way changed nothing measurable:
its 47,000 allocations are a sixth of the program's, but they are small and come one digit at a time. This agrees
with fitreuse-2026-11-10: in K(ℕ\*) the allocation is a small share of the time, and the products' per-digit work
is where the time goes.

So the stack would take the digits of π from 1.27 to about 1.23 times Go by hand. The token variants of `div`
and `mul` (pidigits2, about 13 ms) reach the regions that do leave, the quotients and products, and do not
overlap with it.

## 6. Two shapes of lifetime, two allocators

Storage assignment is a colouring. Each value has a lifetime; two values may share storage when their lifetimes do
not meet; the fewest regions a program needs is the most values alive at once. On SSA the interference graph is
chordal, so that bound is reached by a greedy colouring (Hack, Grund and Goos 2006). Goose's N stacks and ADR 0238's
objects are both this colouring.

A program's values have two shapes of lifetime, and each shape has its own allocator that reaches the bound:

| shape | in π | the allocator | literature |
|---|---|---|---|
| nested in a call, a laminar family | the division's `v`, `u` and window; render's temporaries | a stack: each call pops what it pushed (§3) | Tofte and Talpin 1997; Goose's data stacks; GMP's `TMP_ALLOC`; Go's `math/big` stack |
| crossing calls, carried by a loop | `q`, `r`, `t`, `d`, `e`, `3q + r` | a fixed set of objects going round the loop, each operation writing into a dead one | Chaitin 1982; Hack 2006; ADR 0238; destination passing (Minamide 1998; Shaikhha et al. 2017) |

**The two mature libraries converged on this pair.**
- **GMP**: an `mpz_t` result is written into an object the caller owns, grown in place (`_mp_alloc`). The
  temporaries of `mpn` go to `TMP_ALLOC`.
- **Go's `math/big`**: `z.Mul(x, y)` writes into z, reusing its capacity (`nat.make`). The temporaries go on
  `nat.go`'s stack of words.

Go by hand is the pair, so it allocates nothing in its steady state:

```go
u.Mul(q, three); u.Add(u, r); d.Quo(u, t); e.Mul(d, t)
```

**So the stack is half the answer.** Of π's 294,000 allocations on windows:
- some 111,000 are the division's temporaries, the first shape: about 20 ms, emulated (§5);
- some 130,000 are results that no token met: `add`, `mul` and `mul_small` called with none, a token of the wrong
  class, the quotient. They are the second shape, about 23 ms by the same 180 ns a pair, estimated and not yet
  emulated.

Together they are Go by hand's model, no allocation once the loop is running.

**ADR 0238 on the LLVM layer is the second allocator.** It is what took ours on Go to 1.08 times Go by hand.
ADR 0125's token variants of `div` and `mul` are a local form of it: one dead region, met at one call. The colouring
carries the spare regions round the loop, so every operation finds one. It replaces them in the plan.

**It reverses a second "Why not".** An object that goes round holds numerals of different lengths over time. Its
region must keep its true capacity, or a numeral that shrinks across 64 KB would be released by the wrong rule (ADR
0100: VirtualFree against HeapFree). ADR 0100 rejected recording capacity, "a word per table, for slack the measured
loops do not have". Objects going round are the program that pays for it: Go's `nat` has its capacity, and GMP's
`_mp_alloc` is that word.

**What is not better: storage kept in the function, shared by its calls.** It is Fortran's static frames. With no
recursion (ADR 0014) at most one activation of a function is alive at a time, so each temporary site could keep one
region across calls, with no bump and no bound C. ADR 0238's "Why not" refused it: "two calls at once would write
one object". That happens here. A window procedure is re-entered by `SendMessage` while it runs, and Go may call a
callback from several goroutines. A stack indexes storage by activation, and a static region by function; the second
is the first's quotient, sound only where activations never overlap. The stack is the sound form of the same idea.

## 7. On every target

The equation underneath, `release(p) ; q ← region(b′) ≡ q ← p`, is a property of the IR. Ownership's fixed point
(`ir/modes.go`) is computed on every target; only the realization differs. On Go, the JVM and the browser the
release is the collector's, so the equation reads: a dead value's storage serves the next request it fits, in place
of a fresh allocation. That saves the allocation, its zeroing and the collector's work. A collector makes reuse
needless for correctness, not for speed. Today the reuse pass runs only where a target realizes `reuse` and
`discard` (`ir/reuse.go`), which is the LLVM layer.

| target | a table's reuse | an integer past the word |
|---|---|---|
| Go | a slice's capacity is the region's: `if cap(old) >= n { t = old[:n] }`, with no clearing for a table born full (ADR 0097) | ADR 0238, built: objects going round |
| the browser | a typed array has its length and no capacity: reuse at equal length, or the length kept beside it | `BigInt` is immutable: every operation allocates. Only K(ℕ\*) on JavaScript could go round |
| the JVM | an array's length is fixed: reuse at equal length | `BigInteger` is immutable: the same |

**π on the browser** at 6,000 digits runs in 1.88 s on Node (V8, 26.12), 4.4 times Go by hand's 0.43 s. Every
`BigInt` operation allocates, and nothing can write into one. The alternative is K(ℕ\*), our numerals in a typed
array, going round the loop. It would beat `BigInt` only if its arithmetic is close enough: JavaScript has no 64-bit
word, so a digit is 26 or 32 bits and a product of two is split. That is to be measured (ADR 0008), not argued.

**It means lowering below what the host offers**, and CLAUDE.md says "never lower further than the target requires".
That rule's example is a hand-rolled hash table into Go, which has `map`. A form chosen because it is measured faster
is not that case: it is ADR 0008 applied to the host's own construct. It still needs its own decision.

## 8. Recommendation

**Both allocators of §6**, each for its shape. This section states the first, the stack. The second is ADR 0238
built on the LLVM layer, with its own result document when it is built.

**Restore ADR 0096 item 6's data stack for the family §3 defines**, on the machine stack, design (c):
- a region allocated outside every loop of the function that made it, owned by it and released in it, takes the
  frame when its size is at most C, and the heap above;
- the release at its death chooses by the same test;
- the program's stack need is computed over the acyclic call graph and given to the linker.

It amends ADR 0096 item 6 and ADR 0100, and keeps ADR 0100's "Why not": a loop's carried value still takes a
dead region by fit.

Of the three answers it is the one the algebra gives: the lifetimes are laminar, and a stack is that order's
allocator, with ADR 0100's equation at every call for nothing. (a) does not reach the temporaries. (b) is the
same stack written through every signature. Between the two stacks, (c) is chosen because it has no state; (d)
is the answer if a program needs regions past C on the stack, and none does.

What it would change:
- **W11**: a release at a frame site is the frame test, and a frame region is never:
  - the function's result;
  - stored into a value;
  - handed to an operation that takes or puts it, or as a token;
  - made inside a loop.

  Each of these refusals gets a planted fault, the dangling return first.
- **Σ_OS**: a frame class beside `class`'s two, and C per target.
- **The LLVM printer**: an `alloca` and the stack bound.

This first allocator is the LLVM layer's: Go's `math/big` already keeps its temporaries on its stack, and on the browser and
the JVM a temporary is the collector's (§7).

**What it buys is small, and the rule is general**: about 20 ms of π's 117, and it applies to every K(ℕ\*) instance that
normalizes or copies before it computes, `div` among them; `kmul` and `ksqr` copy their operands too, which
is to be measured. In the order of the plan it comes beside the second allocator,
ADR 0238 on the LLVM layer (§6), which replaces the token variants of `div` and `mul`, and after a row of one digit as
`mul_small`. Time limit: two days to build it with its planted faults. If the built form does not reproduce
§5's 20 ms on π, it is not kept.

## 9. For hamza

1. Reverse ADR 0100's replacement for the regions that die in the call that made them, restoring ADR 0096 item
   6's data stack for them, as §6 states? A new ADR, since it reverses hamza's 2026-11-10 decision for this
   family; the storage class is the memory model's.
2. If so, the machine stack, design (c), or Goose's and ADR 0096's own form, a data stack the program keeps,
   design (d)?
3. Is Goose's destination passing through calls, design (e), which §5.7 refused on a premise ADR 0101 ended,
   to be researched next?
4. ADR 0238 on the LLVM layer, the second allocator (§6), with a region's capacity recorded: a reversal of ADR
   0100's "Why not".
5. On the browser, K(ℕ\*) in place of `BigInt` where it is measured faster (§7): a host's construct replaced by
   a lower form, by measurement.

## 10. Not here

- **Marks inside a loop** (`natdiv.go`'s `mark := stk.save()`): a value that dies in its own iteration is
  already reused by R1b and R1d.
- **Texts' regions** (R1e, containment).
- **Regions past C on the stack**: (d)'s case, until a program needs it.
