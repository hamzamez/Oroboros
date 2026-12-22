# A failure that is put somewhere: cells, pairs, records, tables

2026-12-22. hamza: "Research?", of what [relevance](../gauntlet/results/relevance-2026-12-22.md) left open. **The answer: no new rule and no new word.** The rule for a name is already the rule for a cell once a cell is read as the names it stands for, and for a pair ADR 0043 decided it and it is not built. **Decided by hamza, 2026-12-22, and built**: [ADR 0262](decisions/0262-what-is-held-is-used.md), [heldfailure](../gauntlet/results/heldfailure-2026-12-22.md); what follows is as it was asked.

## 1. What is dropped today

`half(n)` answers a `Result(Int, Int)`. Each program run through main's compiler and this branch's; both say the same.

| where the failure is | dropped | |
|---|---|---|
| a name | refused | |
| a pair taken apart, the other component read | refused | |
| `var r := half(n)`, never read | **accepted** | out of scope |
| the same, read on one path of two | **accepted** | out of scope |
| the same, then `r := half(3)` | **accepted** | overwritten |
| `r := half(i)` each round, r read after the loop | **accepted**, and all but the last round's are lost | overwritten |
| a pair or a record, named and not opened | **accepted** | out of scope |
| a record, its other field read | **accepted** | out of scope |
| a table, by a rule or made | **accepted** | out of scope |

## 2. What the literature has

Rubio-González, Gunawi, Liblit and the Arpaci-Dusseaus ("Error propagation analysis for file systems", PLDI 2009) looked for lost error codes in five Linux file systems and the code they share, and sorted them so: **overwritten**, **out of scope**, **unsaved**. They found 312. Unsaved is the call as a statement, which is refused here already. The other two are the table above, so what is open is where such faults were found in practice.

Their analysis runs forward over a whole program, from each error to where it is lost. Here a value says that it is owed (ADR 0043), so the question is of one scope.

## 3. A cell is the names of its versions

A `var` is state, and the core has none: it is threaded, each store a new version (ADR 0047), which is the SSA form of the same block (Appel, "SSA is functional programming", 1998). `var r := a; r := b; e` is `r₀ = a; r₁ = b; e` with r read as r₁. So [errors.md](spec/errors.md) §7.1 says it already, of each version: **used on every path of its scope, and a version's scope ends where the next is made.** r₀ above is used by nothing, and is refused.

As a judgement, U(e) is whether the version held before e is read on every path through e and what follows, before it is written over:

    a read of r                  ⊤
    r := e                       U(e), and ⊥ where e does not read r
    the end of r's block         ⊥
    a; b                         U(a) ∨ U(b), where a does not write r
    if c { a } else { b }        U(c) ∨ (U(a) ∧ U(b))
    abandon                      ⊤
    a loop, L                    the greatest L with L = U(its body), `again` read as L and an exit as what follows the loop

It is asked at each point a relevant value is stored. This is a backward must-analysis (Kildall 1973; "very busy", with a write as the kill), on a lattice of two points, so each loop is settled in at most two passes.

**The greatest**, because a path that goes round for ever ends nowhere and owes nothing. **For a name it is the rule there is**: nothing writes a name, so L = body[⊤], which is "`again` is vacuous for what is bound outside".

The loop of the table is then refused, by its own round: `r := half(i)` is written over in the next. This one is accepted, each version being read before it is written over, and it is what a careful programmer writes:

```oro
case r { result.'ok(v) -> { r := half(i) }; result.'err(e) -> () }
```

## 4. A pair, a record, a table

A product owes what its components owe: rel(S × T) = rel(S) ∨ rel(T). ADR 0043 item 3 says so, "or a tuple containing one"; the evaluator that replaced the reducer looks at the outermost alone. The evaluator holds a product as its components, so each is a name of its own: `p.k` uses p's k and not its r, and p handed on whole is used as its parameter is.

**A table is asked as one value**: it owes where its elements' set does, and reading it is its use. That each element was looked at is a ∀ over its indices, a claim and no count of uses, so `t[0]` alone would do. It is a limit to be named in §7.4, as a payload left is.

## 5. What it costs, and what it serves

- **No program of the corpus holds a failure in a `var`**: each `var` of 1,285 files was listed, 527 cells, and none begins with a result (32 begin with a record, whose fields were not read one by one). Pairs, records and tables were not searched; the emission check says for certain what would be refused.
- `core/usage.go`, the specification, gets the same equations, and the evaluator's walk is held to it by the test that is there.
- **It is the walk `GlobalLock` needs.** What option D of [lock-research](lock-research.md) does not say is that a lock is given up at last. With `Locked` relevant, and its use the call that takes `p ↦ _`, a lock never released is a value not used on some path: the same judgement with another set of uses. So this comes first.
- The program for it: several files written and the first failure reported, with the loop of §1 as its false form.

## 6. For hamza

**Build §3 and §4, before `GlobalLock`.** Recommended. Programs that lose a failure in a cell, a record or a table are refused where they compiled; `ignore(…)` says the discard, as it does for a name. Nothing is added to what a program can write.

One consequence to know: `var r := result.'ok(0)`, a first value put there to be written over, is refused, as `r = result.'ok(0); 0` is where nothing reads it. The program begins with its first call's result, or with the value of an `if`. An exemption for a success written out would be a second rule for a value that §7.1 treats as any other, so it is not proposed.

## Why not

- **A warning.** Rust's `must_use` is one, on a value nobody binds. The language has no warnings, and the rule for names is a refusal.
- **Refuse a relevant value in a `var`**: simplest, and the first failure of a loop could then not be kept in one.
- **Asked where the program ends**, once per value, as the 2009 analysis does: it needs the whole program, and a definition's body would be judged by its callers.
