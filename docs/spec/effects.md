# Effects

Status: built ([ADR 0010](../decisions/0010-effects-as-structural-rules.md), [0071](../decisions/0071-work-stays-where-it-was-written.md),
[0116](../decisions/0116-a-statement-whose-value-is-a-function-is-refused.md)). How staging keeps it is [eval.md](eval.md)'s. Rewritten in J
2026-12-12, section numbers kept; the document that decided it, written before the code in the notation J replaced, is in git at 5982cfeb, and
its derivation in [g5-bindings.md](../derivations/g5-bindings.md). A block marked `oro` is read, and one with an entry point compiled, by
`TestTheSpecificationsBlocksAreJ`.

```oro
use io

fn say(n) { io.print_int(n); n }

export fn f(a ∈ 0..9) (Int) { say(a) + say(a + 1) }
```

prints a, then a + 1. An operation with an effect is done once, where it is written, in the order it is written.

---

## 1. What an effect is

An operation is **pure** where it is a function of its arguments and does nothing else, and has an effect where a program, or anyone watching it,
can tell how often or when it was done: a line printed, a file read, a buffer or a map written, a clock or a random generator asked. An allocation
is none: a table is its values, and no program sees which memory holds it.

## 2. Three licences

Purity is what lets a term be moved about. The three things that could be done to a term are the structural rules of a sequent calculus, and each is
a way to be wrong:

| rule | done to an effect |
|---|---|
| **contraction**, a term used twice written twice | one effect becomes two |
| **weakening**, a term used nowhere dropped | it never happens |
| **exchange**, a term moved | it happens in a loop, in an arm, or after what it came before |

A pure term admits all three. A term with an effect admits none: **exactly once, where it was written**. The language needs no linear type for its
values to say so; one bit per operation says it.

## 3. What is pure

**A host's operation says so in its declaration, and one that says nothing is taken to have an effect:**

```oro
module go/strings {
    pub fn ToUpper(s ∈ String) (String) pure { host expr "strings.ToUpper(${s})" import "strings" }
}

module go/fmt {
    pub fn Println(args ∈ Array(Any)) () variadic { host stmt "fmt.Println(${args})" import "fmt" }
}
```

The other default would be wrong in silence: a forgotten word would duplicate or drop an effect. This one is slow where it could be seen, a value kept
where it could have been folded.

The word is the declaration's promise, read off the host's source, as a template is. `pure` does not say cheap: `strings.Fields(s)` is pure and
costly, and is kept to the one evaluation written for a reason of its own (§7d).

**A term's effect is found, not declared:**

- a name, a literal and a λ have none: a λ does nothing until it is applied;
- an application has its arguments' and what its function does: a host's by its word, a definition's its body's, a λ's its body's;
- a table by a rule has its rule's: one whose rule does nothing is made where it is read, and one whose rule has an effect or writes a `var` is made where it is written, each index once and in order
  ([ruleeffect-2026-12-22](../../gauntlet/results/ruleeffect-2026-12-22.md));
- a read of a table is pure, and a read of a buffer or a map that may still be written is in its place among the writes (§7c);
- a call of a function held in a variable has the effects of what the variable may hold
  ([latent-2026-12-01](../../gauntlet/results/latent-2026-12-01.md)).

**Not coming back is an effect too** (ADR 0269): a loop not proven to end, `abandon`, a host's call that is not `pure`, and under `-checked` an operation that may
stop the program. What may not come back is never dropped, though nothing reads it, and what is known after it is not known before it. A host that does not
promise the order of its calls is given no function that has any of these.

A program writes none of this, but for an arrow whose callback must do nothing, `c ∈ fn(u ∈ S, v ∈ S) (Int) pure`
([ADR 0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md)).

## 4. Order

**Evaluation is in program order**: a block's statements down the page, an application's arguments from left to right, then the call; an `if`'s
condition, then one arm; a loop's starting values, then its rounds. A definition is its body at the call, with its arguments done first, so

```oro
use io

fn say(n) { io.print_int(n); n }
fn swapped(a, b) { b + a }
fn first(a, b) { a }

export fn f() (Int) { swapped(say(1), say(2)) + first(0, say(3)) }
```

prints 1, 2, 3: an argument's effect is done whether the parameter is used or not, and not where it is used. On every host and for every program: the
evaluator writes each operation with an effect into the code once, where it meets it, and binds a pure value where the code needs it.

**A module's name is a value**: `x = io.print_line("a")` is refused, since each use of x would be the computation again. `fn x() { … }`, applied where it is
wanted, says which.

## 5. A statement

A block's statement is a binding whose name is thrown away: `e; rest` is `_ = e; rest`. An effect is done and its value dropped; a pure one is
nothing, and is not emitted. `ignore(e)` says the dropping was meant, and is asked for where it might not have been: a failure
([errors.md](errors.md) §7) and a function that was never applied (ADR 0116).

The unit `()` is what a statement with nothing to say gives, and a host's operation declared with no result.

## 6. Output is the host's

Three hosts print the number 1 as `1`, `1` and `1.0`, so a host's own print, `go/fmt.Println` of a double, promises nothing of another host: such a name is
in no library module the hosts share. What `io` prints is the language's: a string's characters, and an integer by one rendering on every target
([ADR 0147](../decisions/0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md)). The order of the lines is the
language's on every target.

## 7c. A read of what may be written

A read of a buffer is done where it is written, before the next write:

```oro
export fn swap(n ∈ 0..9) (Int) {
    var b := array { n, 2 }
    x = b[0]
    y = b[1]
    b[0] := y
    b[1] := x
    b[0] * 10 + b[1]
}
```

is a swap, and moving `x = b[0]` to where x is used would make it a copy, as it did once on every target. So is what a pure host's operation reads of
a live buffer ([ADR 0069](../decisions/0069-an-observer-at-a-host-parameter.md)), a map's length and its entries, a window a host's call gave
until the call that ends it ([ADR 0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md)), and a host's object: `S.has(s, n)` is pure, and is of
the set as it is there, before an `S.add(s, n)` and not after it ([ADR 0256](../decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)).

## 7d. Work stays where it was written

A pure term moved into a loop changes no answer and multiplies its cost. So a value is computed where the program wrote it, once, whatever uses it:

```oro
use go/strings

export fn f(s ∈ String, n ∈ 0..9) (Int) {
    m = len(strings.Fields(s))
    loop i = 0, a = 0 { i >= n -> a; else -> again(i + 1, (a + m) % 1000) }
}
```

splits s once. What is evaluated at most once, and no further in than it was, may move: the rule is of the number of evaluations, and preserves the cost
(Moran and Sands 1999). A value the code names is bound by the printer where a second reading of its expression would be work (`n + 1`, read twice,
is written twice on Go, whose compiler computes it once: measured).

## 8. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `x = io.print_line("a")` in a module | *"the body of x is a computation, not a value, so unfolding it would repeat its effects"*, and how to write it |
| `io.print_line` on a line of its own | *"a statement's value is a function, io.print_line, which does nothing until it is applied"*, before a jump too |
| `if n > 3 { n + 1 }` as a block's value | refused: its one arm gives an integer and the other `()`; as a statement it is accepted, and so is `if n > 3 { io.print_int(1) }` in either place, a print's answer being `()` (ADR 0297) |
| a λ that prints, given to a host that may call it in any order | refused, unless the host is `ordered` ([callbacks.md](callbacks.md)) |
| `1 / 0` in a statement nothing reads | refused: an obligation is owed where it is written, read or not ([claims.md](claims.md)) |

## 9. What this is not

There are no effect types and no monads in a program: a host's word and a judgement over terms are the whole of it. What a host's declaration says is
believed, its `pure` as its template; the tooling checks each against the host's source.
