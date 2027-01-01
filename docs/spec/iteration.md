# Iteration: `loop` and `again`

Status: built, [ADR 0015](../decisions/0015-loop-and-again.md), its tails widened by ADR 0027, 0076, 0139 and
[0202](../decisions/0202-a-choice-in-a-tail-is-a-tail-when-its-arms-are.md). The candidates are [loops.md](loops.md)'s record. Rewritten in J
2026-12-12; the document in the notation J replaced, with the design as it was argued, is in git, at 5982cfeb. A block marked `oro` is
read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
export fn find(a ∈ Array(0..999), k ∈ 0..999) (Int) {
    loop i = 0 {
        i >= len(a) -> -1
        a[i] > k    -> i
        else        -> again(i + 1)
    }
}
```

Read top to bottom it is the algorithm: out of range, give up; found it, that is the answer; otherwise keep going. It has **any number
of variables with no product**, **an exit at parity with hand-written code**, and **no bound it must state**. It is Clojure's
`loop`/`recur`, Dijkstra's guarded `do`, and an SSA block with arguments, which are one thing.

---

## 1. Why the language has it

A fold's length is computed before it starts, and some loops have none: a search, where the count is the answer; a convergence, where it
depends on the data; a stream, where nothing knows it. A fold alone is Gödel's recursor and computes the primitive recursive functions,
and a language that cannot loop without a bound cannot express all computation.

It was a question of speed as well. A linear search over 100,000 elements that hits at index 6, measured before the form was chosen:

| | ns | |
|---|---|---|
| `return` from inside the loop, by hand | 2.81 | 1× |
| the guard in the loop's **condition** | 4.50 | 1.61× |
| the guard as a `break` in the body | 2.62 | 0.93× |
| **`loop`, its exit a `break` to a result** | 2.94 | **1.05×** |
| a fold that cannot stop | 54,800 | 19,600× |

A compound condition defeats the host's bounds-check elimination, and the same test as a `break` is free, which is why an exit is an arm
and not a guard on the loop.

## 2. The form

```
loop x₁ = z₁, …, xₙ = zₙ [invariant I] {
    c₁   -> e₁
    …
    else -> eₖ
}
```

- **`xᵢ = zᵢ`**: the loop's variables and their first values, bound as a λ's are.
- **`cᵢ -> eᵢ`**: arms tested in order; the first whose condition holds is taken. A condition is a `Bool`, as an `if`'s is.
- **`else`** is the last arm and only the last, so one arm is always taken.
- **`eᵢ`** ends in `again(a₁, …, aₙ)`, go round with these values, or is any other value, which is the loop's.
- **`invariant I`**: a formula claimed at every round, decided on the first values and at every `again` (Hoare's rule), then known in the
  body and after ([ADR 0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)). Never run.

```oro
export fn half(n ∈ 0..1000) (Int) {
    loop i = 0, s = 0 invariant s == 2 * i {
        i >= n -> s / 2
        else   -> again(i + 1, s + 2)
    }
}
```

### Where `again` may appear

`again` is a jump, and stands only in a **tail**, where the arm ends:

```
T ::=  again(ā)  |  e                       an arm's body
    |  { item* T }                          a block's end
    |  if c T else T  |  case { … -> T }    an arm of a choice that stands there     (ADR 0076, 0202)
    |  { (x, y, …) = h(…); T }              after a host call's results              (ADR 0027)
    |  { (x, y, …) = P; T }                 after a loop or a scope of state         (ADR 0139)
```

and nowhere else: not as an argument, not in the value of a binding. The reader decides it on the syntax, since in J a tail is a sort
([abstract.md](abstract.md) W3).

Each form is here for one reason: what follows runs once, immediately, and never escapes. So a jump after a host call or after an inner
loop is a `continue` in the same function on every target. A λ handed to a function is none of them: the function may run it twice, never,
or later.

`again` goes round the **nearest** enclosing loop. No name reaches an outer one, and no program has asked for it.

### Semantics

```
x̄ := z̄
repeat:
    take the first arm whose cᵢ(x̄) holds
    if it ends in again(ā):  x̄ := ā(x̄)        all at once, each from the old values
    else                  :  the loop's value is eᵢ(x̄)
```

The rebinding is **simultaneous**:

```oro
export fn fib(n ∈ 0..90) (Int) {
    loop a = 0, b = 1, i = 0 {
        i >= n -> a
        else   -> again(b, a + b, i + 1)
    }
}
```

A loop whose state stays static is run by staging, and is gone from what is emitted
([ADR 0217](../decisions/0217-a-loop-whose-state-stays-static-is-run-by-staging.md)).

### What it emits

`find`, on Go:

```go
func PFind(v0 []uint16, v1 int) int {
	var v4 int = 0
	var v3 int
	for ; ; v4 = (v4 + 1) {
		if (v4 >= len(v0)) {
			v3 = -1
			break
		}
		if (int(v0[v4]) > v1) {
			v3 = v4
			break
		}
		continue
	}
	return v3
}
```

A host with no parallel assignment (JavaScript, the JVM) is given temporaries where one variable's new value reads another, measured free;
the LLVM layer has φs, which are what simultaneity means.

### A loop whose value is a product

An exit may yield a tuple, and every exit then yields one of that length. Taken apart by a pattern the loop is a **join point**
([tables.md §2.5](tables.md), ADR 0031): each component is one variable the exits assign, and what follows runs once. What the analyses
know of a component at each exit, joined over the exits, is what they know of its name.

```oro
export fn both(t ∈ Array(0..99)) (Int) where len(t) <= 1000000 {
    (sum, most) = loop i = 0, s = 0, m = 0 {
        i >= len(t) -> (s, m)
        t[i] > m    -> again(i + 1, s + t[i], t[i])
        else        -> again(i + 1, s + t[i], m)
    }
    sum + most
}
```

## 3. Why it needs no product

`again(a, b, c)` is an application of several arguments, not a tuple returned. Nothing is made, so nothing escapes, for any number of
variables.

## 3b. Why an exit is an arm, and not what a step returns

A fold's step returns the next accumulator. To say *stop* it must return something the loop can tell from an ordinary accumulator: a
**sum**, `done(acc)` or `more(acc)`, or a **product**, the accumulator and a flag. Either is richer than the accumulator, and is made in
one round and read in the next.

The language's products and variants cost nothing because staging brings the constructor and the eliminator together. **Across a back edge
it cannot**: one is made in round k and read in round k + 1, the same code at different times, and staging happens once. What would be left
is a value that exists while the program runs. So an arm says *stop* with a jump, and no value carries the decision.

That is a fact about what stops a loop, not about what a loop may carry. A loop's variable may be a tuple, a record or a variant, its
components variables of the loop ([products.md](products.md), ADR 0042).

## 4. What it is, mathematically

`loop x̄ = z̄ { c₁ -> e₁ … else -> eₖ }` denotes `(fix F)(z̄)`, where

```
F : (Sⁿ → R) → (Sⁿ → R)
F(f)(x̄) = the first arm whose cᵢ(x̄) holds:   f(ā(x̄)) where eᵢ is again(ā),   eᵢ(x̄) otherwise
```

Every use of `f` is in tail position, so `fix F = ⨆ₙ Fⁿ(⊥)` is computed by iterating x̄ ↦ ā(x̄) until an arm exits: a tail-recursive
function of n arguments is a while-program with n variables (Steele, *Lambda: The Ultimate GOTO*, 1977).

- **`again` is a jump, not a call.** No frame and no stack, so a loop that never ends hangs alike on every target, where recursion was
  refused because stacks overflow at depths that differ ([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)).
- **Simultaneity is φ**: x̄ := ā(x̄) is what an SSA φ means, and a branch with block arguments.

## 5. The literature

| | |
|---|---|
| **Clojure `loop`/`recur`** | this form nearly exactly, `recur` in a tail only and checked, for our reason: the JVM has no tail calls |
| **Scheme's named `let`** | the same with a bound name for the keyword, and proper tail calls |
| **Dijkstra, guarded commands (1975)** | `do G₁ → S₁ ▯ G₂ → S₂ od`, nondeterministic between guards that hold; ours are ordered, and exit through an arm |
| **SSA with block arguments** | MLIR, Swift SIL, Cranelift: `again(a, b, c)` is `br ^header(a, b, c)` |
| **Kotlin's `tailrec`, Scala's `@tailrec`** | the checked tail position, on a function |
| **Böhm and Jacopini (1966)** | sequence, selection and iteration suffice |

What was considered and not taken, a loop with a name, a checked tail-recursive definition, and a fold with a marker, is argued in ADR
0015's "Why not".

## 6. What the analyses take from it

- **Facts.** An arm's condition holds in its body, and the earlier ones do not. A variable's interval is the loop's least fixed point,
  widened at the program's own thresholds; a counter is bounded by its trip count (`ir/interval.go`, `ir/trip.go`); what relates two
  variables is found (`ir/invariant.go`) or stated, `invariant`.
- **Termination** is computed, by size-change (`ir/sct.go`) and then by the claims' prover (`ir/ends.go`), and reported: *n of m loop(s) proven terminating*. A loop that is not proven
  is accepted, since a program may run until it is told to stop. Portability is a property computed of a program and not a promise about
  all of them ([ADR 0001](../decisions/0001-parasite-model.md)), and termination is the same.

## 7. Worked examples

**Two variables and an inner loop over a buffer**, the sieve. The inner loop's value is `()`, the buffer is state in scope, written in
program order ([local.md](local.md)), and `again` after it is the outer loop's (ADR 0139):

```oro
export fn primes(n ∈ 2..100000) (Int) {
    var composite := array { false : _ ∈ 0..n-1 }
    loop i = 2, count = 0 {
        i >= n       -> count
        composite[i] -> again(i + 1, count)
        else -> {
            loop j = i * i {
                j < n -> { composite[j] := true; again(j + i) }
                else  -> ()
            }
            again(i + 1, count + 1)
        }
    }
}
```

**A choice in an arm**, each side going round its own way (ADR 0202):

```oro
export fn collatz(n ∈ 1..1000) (Int) {
    loop x = n, steps = 0 {
        x == 1 || steps >= 200 -> steps
        else -> if x % 2 == 0 { again(x / 2, steps + 1) } else { again(3 * x + 1, steps + 1) }
    }
}
```

## 8. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| no `else` arm, or one that is not last | *"the last arm of loop must be `else`, and only the last, so that every path out of the loop is one of its arms"* |
| `1 + again(i + 1)` | *"`again` is a jump, and stands only in a tail: a clause's body, a block's end, or an arm of a choice in one; not inside an expression"* |
| `x = if c { again(i) } else { 2 }` | *"a choice (`case`, `if`) with an arm that jumps is a tail, and stands only where a tail may"* |
| `g(fn(a) { again(i + a) })` | *"a λ's body is never a tail"* |
| `again(i + 1, 2)` in a loop of one variable | *"again takes 1 argument(s), one per loop variable, given 2"* |
| `again(n)` outside a loop | *"a definition's body ends in a jump"* |
| an integer as a condition, `n -> i` | *"in a condition: n is 0..9, but Bool is required here"* |
| `loop i = 0 { else -> again(i) }` | **accepted**, and never ends: its value is of ∅, which goes anywhere |
| a definition named `again` | accepted, and reachable by no call: `again(…)` is the jump |

## 9. The emitted shape, and why it is not `for { … }`

A variable that **every `again` updates alike** goes into the host `for`'s post clause, `for ; ; i = (i + 1)`. Written into each arm the
loop has several back edges, and Go's compiler no longer sees a counted loop: 1.4× on the sieve
([loopshape-2026-08-25](../../gauntlet/results/loopshape-2026-08-25.md)).

The condition is soundness. `again`'s arguments all read the old values and a post clause runs after the body, so an update that reads
another of the loop's variables stays in the body, which by then may have assigned it.
