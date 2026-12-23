# What a call may do, computed once

2026-12-22, asked for by hamza after the words' third pass ([words-audit](words-audit.md) §7.4). A design: **decided by hamza the same day** ([ADR 0269](decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md)), and nothing of it is built. It rests on [effects.md](spec/effects.md), [ADR 0010](decisions/0010-effects-as-structural-rules.md), [0261](decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md)
and [0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md).

## 1. The question is asked eleven times

Each of these walks a body and answers a form of "does this do something?":

| where | what it decides | what it does not see |
|---|---|---|
| `core/reduce.go` `pureTerm` | a constant's body is no computation | |
| `eval/purity.go` `deedsOf` | a pure arrow's argument, a rule made early | a loop that may not end |
| `ir/callback.go` `firstEffect` | a λ under a host with no order (Theorem D) | a loop that may not end, a trap |
| `ir/progfunc.go` `funcPure` | whether a kept function's call may move | a loop that may not end, a trap |
| `ir/prune.go` `effect`, `acts` | what stays though unread | every loop acts, one proven to end too, but for its `quietLoop` |
| `ir/reify.go` `effect`, `acts` | what a term may be made of | a λ's effect at its call, a trap |
| `ir/holds.go` `ends` | whether what follows is reached | that a trap ends a run, on purpose: a fact is of ℤ |
| `ir/plan` `CallEffect`, `effectRegion` | an unread call kept, a call not moved | a loop that may not end |
| `ir/plan` `PureRegion` | an arm both of whose sides may be done | every loop refused, and every division |
| `ir/plan` `effect` | what a read may move past | |
| `ir/llvm` (ADR 0264) | a window's program | a name's reach: any function of the module |

They disagree, and one disagreement shows in a program. `strings.IndexFunc` promises no order of its calls. A λ given to it that may `abandon` is refused, since where the program stops would be the host's accident. One that may not end is accepted, though there too whether the program goes on is that accident:

```oro
fn spin(n ∈ 0..200) (Bool) { loop i = n { i == 200 -> true; else -> again(i % 7) } }

export fn main() { i = strings.IndexFunc("abc", fn(r) { spin(3) }); io.print_int(i) }
```

Four times already one of them was corrected for what another knew: a λ's latent effect (finding 139, then the plan's, then the evaluator's `held`), and a table whose rule acts ([ruleeffect](../gauntlet/results/ruleeffect-2026-12-22.md)). Two more readers are decided (0267 items 4 and 6). [flexibility-research](flexibility-research.md) §9.3 has the rule: no new place answers the same question.

## 2. What an effect is

An effect is a pair, ε = (φ, o).

**φ, the footprint**: what is read and what is written, two sets of places. A place is a cell, a buffer, a host's object, or **a part of the world**: the console, the window's messages, and the rest of it, ω. "It prints" is then no kind of its own; it is a write of the console. This is what ADR 0261 already says of a call's arguments, with the world made an argument every call has:

| said of a host's call | reads | writes |
|---|---|---|
| nothing | its arguments, ω | its arguments, ω |
| `x' == x` | | not x |
| `pure` | its arguments | nothing |

**o, the ways it may not come back**: a subset of {*abandons*, *endless*, *waits*}. *Waits* is coming back only when something else happens: a message, a timer, a lock. A trap under `-checked` is an *abandons*.

What is unsaid is the top, as everywhere: all of ω, and all of o but what the language itself proves.

**The operation.** Of two in sequence, in two arms, or of a loop's rounds: the union, in both parts. So effects are a join semilattice with ∅ its unit, the simplest of the preordered monoids by which a monad is graded (Katsumata 2014). A loop's is its body's, with *endless* where it is not proven to end; the union is idempotent, so no fixed point is iterated for it. There is no recursion, so one pass from the definitions called to those that call them computes all of it.
The order of effects is not kept (Gordon's quantales would): no reader here asks which came first. The place in the code says it.

**Three rules more:**
1. **A λ has none; its call has its body's**, the latent effect (Lucassen and Gifford 1988).
2. **What a scope makes is not seen outside it**: a function that fills a buffer of its own and answers it writes nothing its caller can name. Lucassen and Gifford's masking.
3. **A process masks *abandons***, since it is where a crash is caught (0267 item 5). *Endless* and *waits* no boundary masks.

## 3. Every reader is one condition on it

Write R, W and o of an effect. The first three are the structural rules of effects.md §2; Benton, Kennedy, Hofmann and Beringer (2006) prove such transformations sound from read and write effects.

| question | condition |
|---|---|
| may it be dropped, unread? | W = ∅ and o = ∅ |
| may two become one? | W = ∅, nothing between them writes what it reads, and nothing new is made |
| may two be exchanged? | W₁ ∩ (R₂ ∪ W₂) = ∅ and W₂ ∩ R₁ = ∅ (Bernstein 1966); and where one may not come back, the other writes nothing seen outside and always comes back |
| is a fact after it reached? | o = ∅ |
| is it a function of the logic? | W = ∅, o = ∅, R within its arguments |
| a λ under a host with no order | W = ∅ and o = ∅ |
| a window's program | main reads the messages, and neither reads nor writes the console |
| a step of a shared cell | *endless* and *waits* not in o |
| can the order of overlapping calls matter? | some two of them cannot be exchanged |

The last is the report `oro check` owes. Of the counter's server, `hit(n)` reads and writes n and cannot be exchanged with itself, and its answer is printed. A handler that only read n would be reported as depending on nothing. The condition is sufficient and not necessary: two `n := n + 1` whose answers nobody reads leave the same n in either order, by a proof about the step and not by its footprint. The report says *may*, and names the two calls and the place.

## 4. What is declared

**No program says any of this**, and one line of `oro check -v` shows a definition's.

- **`pure`** as it is.
- **`window` and `console`** (ADR 0264) stay as lines of the target. They are parts of ω, and against the polarity: forgotten, a console's call is not seen. They are safe for another reason. A program writes to the console only by a handle, and has one only from a call that gives one, so the line is complete when it names every source of one. That is a property to test over the declarations: today the source is `GetStdHandle`.
- **That a call does not wait** is not said by anything but `pure`, nor is a word proposed. So **a step calls the language's own operations, the program's definitions, and `pure` host functions**. A step that must log would be refused. When a program has to, that is the time to choose how a declaration says "it comes back".
- **That it always comes back**: 0265 item 4 leaves it unclaimed, and it stays so.

## 5. How it is built

1. `ir/effect.go`: `Effect{Reads, Writes places; World parts; Out}`, computed of a statement, a region and a function, from the bottom up. Places are the ones the connection graph has (0261 item 2), so what a call reaches is asked of one structure.
2. The IR's nine readers become conditions on it, **one at a time, each its own commit with its emission compared**. A reader that answers differently is a finding: either the old rule was wrong, or this one is.
3. `deedsOf` stays, since a pure arrow is asked of the tree before there is IR. It is a second reading of one meaning, so a test over the corpus asks that they agree: what the tree says does nothing, the IR says does nothing.
4. Then the two new readers, with the server.

**Planted faults**, each with its witness: a latent effect unread, a loop taken to end, a masked place not masked and an unmasked one masked, *abandons* let through a process, a source of a console's handle left out of its line.

## 6. What it costs and buys

Bought: one rule in place of eleven, and concurrency's two readers without a twelfth and a thirteenth. A pure loop proven to end, which `PureRegion` and the plan's `effect` treat as acting, could be moved or dropped by them. **Owed, and to be measured**: compile time (one pass a function, where today each reader walks when asked), and what emitted text changes. Programs newly refused: a λ under an unordered host whose loop is not proven to end. How many the corpus has is the first thing the build counts.

## 7. Why not

- **Effects in a program's headers** (Koka's rows): a program would write what the compiler finds, and every definition would have to say it to be general over a λ. The refusal can name the effect without a type that does.
- **Handlers of effects as a construct** (Plotkin and Pretnar): the one handler wanted is a process's of its crash, and it is a rule here.
- **A flat list of labels** (`console`, `clock`, `net`…): each would be a word with a promise of its own. As places they need no law but Bernstein's.
- **Keep order in the effect** (Gordon's effect quantales): needed to say that a lock taken is given back, which the permissions say (lock-research).
- **Add the two readers and leave the rest**: a twelfth and a thirteenth.

## 8. Decided by hamza, 2026-12-22, all as written

1. **The design**, §2 and §3: an effect is a footprint and the ways a call may not come back, computed once.
2. **A new refusal**: a λ that may not end, under a host that promises no order.
3. **A step calls no host function but a `pure` one**, until a program needs more.
4. **The report's words**, for the counter: *"line 6: requests may call hit(n) in any order, and what each is answered depends on it"*.

## References

Benton, Kennedy, Hofmann and Beringer, *Reading, Writing and Relations: Towards Extensional Semantics for Effect Analyses* (APLAS 2006). Bernstein, *Analysis of Programs for Parallel Processing* (1966). Gordon, *Polymorphic Iterable Sequential Effect Systems* (2018). Katsumata, *Parametric Effect Monads and Semantics of Effect Systems* (POPL 2014). Lucassen and Gifford, *Polymorphic Effect Systems* (POPL 1988).
Benton, Kennedy, Beringer and Hofmann, *Relational Semantics for Effect-Based Program Transformations with Dynamic Allocation* (PPDP 2007).

**Benton's two were read before the first step** (2026-12-23), and their conditions compared with §3's. They agree on three: what is not read may be left out when it writes nothing; two may change places when neither writes what the other touches; an effect on what is made inside and not given out is masked.
Two things they say that §3 did not. **Two that are the same may become one only when nothing new is made**, beside reading nothing the first wrote: two tables made alike are one only while nobody writes either. And **a call that may not end is an effect of its own**: both languages are total, and the second paper's further work says that leaving out a computation needs it. The others were read as abstracts, and lecture notes for Bernstein.
