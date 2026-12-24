# 0280 — A host's function may be given fewer arguments: `optional`

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "agree"), built ([optional](../../gauntlet/results/optional-2026-12-24.md)). Of host functions alone: a program's own function is given all it takes.

## Context

JavaScript's `document.open` is one function that is called with nothing, with a URL, or with a URL and a target. A declaration here had one count of arguments, so the browser's 9,000 members had 1,138 declarations more, named by how many arguments they are given: `open`,
`open1`, `open2`, `fillText`, `fillText4`. No reader of the standard knows those names, and which number is meant (all the arguments, or those beyond the first) was not the same everywhere.

A host's function whose last n − m parameters may be left out is a family of functions, one for each count k from m to n,

    f_k : A₁ × … × A_k → R

under one name, and what is written at a call, its length, says which k it is. That is a sum of domains, Σ_k A₁ × … × A_k → R, whose injection is known where the call is written: nothing is decided when the program runs, and nothing is passed.

## Decision

1. **`optional` after a parameter's set** in a host declaration says a call may leave it out: `pub fn open(url ∈ String optional, target ∈ String optional) () { host stmt "document.open(${url}, ${target})" }`. Every parameter after an `optional` one is `optional`, since a call leaves out its last.
2. **A call with k arguments is the host's call with those k**, `document.open(url)`. The place of each one left out is cut from the text, so in the text they are the host's last arguments, before a `)`.
3. **What is claimed of a parameter that is not given is not asked, and says nothing**: of `where 1 <= n && c < channels(self)` with n left out, the second is asked. A conjunct goes whole where it names one.
4. **What a call answers, whether it fails and what it does are the declaration's, at every count.** Where the host differs by the count (`new TextDecoder()` cannot fail, `new TextDecoder(label)` can), they are two declarations with two names, as they are two facts.
5. **It is not `'none`.** A parameter that may be null is an `Option`, and is given.

## Why not

- **An `Option` for each, `'none` where it is left out**: JavaScript tells `f(null)` from `f()`, and so do hosts (`Element.insertBefore(x, null)`). It would also ask a program to write `'none, 'none` for what the host lets it not say.
- **A value the declaration gives for one left out**: it says the host's default a second time, and is wrong when the host's changes, or has none that can be written (`arguments.length` is asked).
- **Several declarations of one name, told apart by their sets** (overloading): ADR 0235 refuses it, since which one is meant would be asked of types. Here nothing is asked but the length of the list that is written.
- **The same for a program's own functions**: a program that wants two functions writes two, and names what the short one gives. No program has asked.
- **Leaving the numbers**: they were 1,138 names nobody could guess.
- **Refusing a condition on a parameter that is left out**: a condition on something that is not there has nothing to be false of.

## Consequences

- The reader makes each f_k a declaration of its own beside the whole one, `f~k`, a name no program can write, so nothing that reads a declaration learned anything new. A message says the function's name without it.
- An inclusion between two host sets (`axiom AudioBufferSourceNode ⊆ AudioScheduledSourceNode`) holds where the smaller set's function takes every call the larger's does: it may take more, if they may be left out.
- Not with it: a list (`variadic` ends in one, which may be empty already), a C call (its count is its prototype's), a function that answers through cells, and one over any set given it.
