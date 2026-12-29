# A body chosen by the set it is given

2026-12-29. Agreed by hamza the same day and built, [ADR 0314](decisions/0314-a-condition-may-ask-what-its-set-is-a-part-of.md). [ADR 0312](decisions/0312-several-bodies-are-an-if-and-the-proof-chooses.md) has the half that needs none.

## 1. The case

A table of bytes is sorted by counting: 256 counters, one pass, no comparison (Seward 1954). A table of any integers is not. So a sort over S has two bodies, and which one is right depends on S:

```oro
pub fn sorted(S, t ∈ Array(S)) (r ∈ Array(S)) ensure … {
    if S ⊆ 0..255 { by_counting(t) } else { by_merging(t) }
}
```

The test cannot be one of the values: to ask of a million entries whether each is below 256 costs a pass, and the answer is known before the program runs.

## 2. What it is

S is given while compiling ([ADR 0311](decisions/0311-a-definition-over-sets-is-a-family.md)), so `S ⊆ 0..255` is a truth value known while compiling, as `2 < 3` is. The member `sorted(0..255)` has one body and `sorted(Int)` the other. Each is a definition as any other, proven to keep the same `ensure`.

Inclusion of ranges is a comparison of their ends, and of the language's other sets it is what the logic decides already of a header (settypes-research §5). **It asks nothing of the prover**, so a better compiler never changes an answer. That is what `if proven(…)` could not say.

It may change an answer in one way, which is the meaning of a parameter: a function given two sets may answer differently for each, as one given two numbers may. Where `ensure` has one solution, as a sort's has, it cannot.

**A set left out is the whole sort** (ADR 0066), so `sorted(t)` of a table of bytes merges, and `sorted(0..255, t)` counts. The quicker body is asked for by saying what is known, once, and it is owed there.

## 3. What it asks of the language

One thing: `⊆` between sets, in an `if` or a `case` of a definition that is given a set. Today a set's operator in a computation is refused, saying that a set has no representation ([ADR 0073](decisions/0073-a-sets-name-denotes-a-set.md)). It would have none here either: the test is gone before anything runs, and `b = S ⊆ T` that leaves a function stays refused.

## 4. The question

May a definition that is given a set ask `S ⊆ B` of it in an `if`?

I recommend yes. The sort of bytes, the heap of small numbers and a set of small numbers as bits each want it, and without it a library has two names for one function.
