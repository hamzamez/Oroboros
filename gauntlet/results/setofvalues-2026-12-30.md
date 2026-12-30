# A function of the logic says the set of its values, and a law is matched by what is known equal

2026-12-30. [ADR 0320](../../docs/decisions/0320-a-function-of-the-logic-says-the-set-of-its-values.md). The step began as the library's: `next/fenwick`, a tree of sums, was of integers in `lo..hi`, two numbers in its record and a premise in each of its functions, where the other containers are of any set.

## What is so now

```oro
fn folded(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ Way(S)) (S) { if n <= 0 { m.unit } else { m.op(folded(S, t, n - 1, m), t[n - 1]) } }
```

A definition that calls itself says the set of its values. It is proven once, by the induction the definition is; and known of each application whose arguments are in their sets, the functions among them keeping to theirs. `next/fenwick` is one record over S, `next/algebra`'s plain fold and its laws are over S,
`list.length` is in `0..l`, `hamming.weight` in `0..n` and `union.root` in `0..x`.

## What failed first

1. **The set was known of any function.** `fold(n, fn(a, b) { a + b }) <= 9` was accepted of an operation declared on `0..9`, and three more. Never shipped. What a header asks of its functions is a condition of what is known now (`Spec.Laws`).
2. **A member of a family that takes a record was not seen to call itself**: its two functions are one argument written and two read. Nothing was asked of its descent. No program could reach it with a false equation: seven were tried on main, and each is refused, for another reason. It is counted as written now, and a use not
   recognised refuses the definition.
3. **An operation over a given set was said to answer any integer**, S being a text by then and no range.
4. **`split`, the theorem that a table may be cut anywhere, was no longer proven**, at `Int` or at a range. The branch's own tests had been run for the tree and not for it, and it was committed so; the module's test found it. Four causes, all in how a law is used:
   - *By names alone.* The step of the induction needs (a·b)·c = a·(b·c) where the hypothesis says X = a·b and X·c is what stands; (a·b)·c is written nowhere. The matcher looks through the equations that are known outright now, which is E-matching as de Moura and Bjørner have it.
   - *Without end.* Associativity makes terms associativity matches. The few instances were as many as all combinations, and so were never asked. A law is not asked of what a law made.
   - *One application by two names*, `op(f(k), y)` of a claim and of a law's instance, which a congruence had to join, and the congruences are counted.
   - *A law said twice was two laws*, and that it fails, said at each unfolding of a fold, had new elements at each, which were terms to match again. One sentence is one now, and has one witness.
5. **What the compiler tried at texts was asked of the program.** A theorem over S is first asked at texts, to be proven for every sort at once. A fold has no term there. The try was a theorem of the program from then on, and refused it: "`split`(String) is not proven: a function". Before that it stopped the compiler.

6. **"One sentence is one" was wrong twice**, and the tests of the touched rules said so; it was in no merge. Two tables made alike, `utf8_encode(ks[i])` written twice, have one name, and the reads of the second were asked nothing, so a
   sort of texts was refused on Windows. A sentence is one with the tables it reads now. And an application inside another was spelled as the number it is where it was an object, whose name is its state.

## A false proof in main, found by it

```oro
fn grow(t ∈ Array(Int)) () ensure t' == t && (∀ i ∈ 0..len(t) - 1 : t[i] <= size(all()))    // all() is the host's own list
grow(t); clear(); whole(t)                                                                  // whole asks the same, and was given it
```

A quantified claim is known by its words ([ADR 0232](../../docs/decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)). A value of the program has in its name what state it is in; a call written in the claim that gives the host's own object had it where the claim is taken apart, and not in the words. So what one call had promised was known after another undid it.
The words have it now (`madeHere`, `TestAClaimOverATableIsOfWhenItIsRead`, its fault `PlantWordsTimeless`). It took a program with host declarations of its own: no declaration of the targets says such a claim.

## Measured

Empty store, Go, one program at a time, the two compilers one after the other. The night's check was running beside them, so the pairs may be compared and the numbers are too large.

| program | before, ms | now, ms |
|---|---|---|
| examples/containers/rankings | 56,898 | 39,937 |
| examples/containers/network | 21,925 | 10,432 |
| gauntlet/library/fenwick | 19,292 | 15,099 |
| examples/graph/ladder | 17,045 | 8,455 |
| gauntlet/library/union | 8,484 | 7,866 |
| examples/hash/near | 7,447 | 7,150 |

Alone on the machine, before the four mends of item 4: rankings 57.3 s, then 23 s.

Instances made for `split` at `0..255`: 664; with a law taken apart wherever it is said, 699; with a witness at each place, 1,387.

A finite law, `∀ a, b, c ∈ 0..255 : (a + b) mod 256 + c …`, is run case by case, 2²⁴ of them; its answer is kept on the machine now, by its text and the compiler: 11.7 s the first time and 1.4 s after.

## Paid and bought

- **The compiler** 601 lines more and 87 less. **The library** 126 more and 181 less: nine theorems and a premise in each of the tree's functions are gone.
- **The language**: one refusal fewer; no word.
- **Emitted text**: `rankings` differs by the numbers of its values alone; every example is compared before the merge.
- **Compile time**: the table above. Of programs that use no law, no change that can be told: ten whose times are longest, each compiler from an empty store and the two at one moment, are 0.90 to 1.10 of main's. One was five times slower, `examples/logic/linkrev.oro`, 17 s to 99 on Java, found by the sweep: a condition that a table's type settles was dropped from a function's equation, which then went off at more places, and the first attempt at a claim ran out. Dropped, the condition had gained nothing in forty-five programs that prove, the library's thirty among them, and the rule is gone.
- **Run time**: nothing changes, since none of this is run.
- **Less general**: a fold over S is no longer proven at texts for every sort at once, so once for each set it is used at.

## Not built

Texts as the sort of such a function's values; `x ∈ S`, S a set that is given, in a header's formula; the congruences of terms a pool leaves out.
