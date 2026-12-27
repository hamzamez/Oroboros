# 0305 — A C struct owns what its parts own

Date: 2026-12-27
Status: Accepted (hamza, 2026-12-27: "sure", to a texture's `id` being no number in a program's eyes, and to the claim said of the part). Built ([structowns](../../gauntlet/results/structowns-2026-12-27.md)). Extends [0191](0191-what-a-call-is-lent-is-a-formula.md), [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) and [0291](0291-a-format-within-f64-is-a-set-held-as-a-double.md).

## Context

raylib answers a texture as a struct by value, and what has to be given back is one number in it. `CreateProcess` answers a struct with two handles, each to be closed. Nothing could say so: `ensure t ↦ _` of a struct is refused, since a struct is copied into its parts where the call returns, and a program that forgets one was accepted.

## What it is

What is owned is an element of a kind: a value that its host's functions alone take, and of which nothing else is known. A product owns what its parts own,

    own(S × T)  =  own(S) ∗ own(T)

and a number owns nothing: 5 is 5 whoever has it. (Separation logic's ∗: Reynolds 2002. An abstract type is given with its operations, and what it is made of is not known: Mitchell and Plotkin 1988.) So the claim is of a part, and the part is of a kind.

## Decision

1. **A claim may be said of a part of a C struct**, by its path: `fn LoadTexture(…) (t ∈ Texture) ensure t.id ↦ _` gives it, `fn UnloadTexture(t ∈ Texture) () where t.id ↦ _` takes it. A font says each of its own, `ensure f.texture.id ↦ _ && f.glyphs ↦ _`. A call that says nothing may keep what a part names, as it may a handle given alone, and says that it does not by `ensure t' ↦ _`.
2. **What a program sees is what it sees of any owned thing.** Forgetting `UnloadTexture(t)` is refused, giving it back twice, and using it after. `t with { width : 3 }` has the same `id`, and can be given back in its place. A part may be given back alone, by a call that takes the part, and the rest after.
3. **A part that is a number is refused such a claim**, and one that is not there; the refusal says to make its set a kind.
4. **The number that names a thing is an element of a kind whose representation is a number**, `pub set TextureId = host "i32"` on the LLVM layer. It is compared and given to the host's functions, and is neither printed nor added to. Which of its numbers says there is none is each function's to say, `niche NULL` or `niche -1`: 0 may be a thing's own, a thread's slot.
5. **`implicit` stays of a kind alone** ([0292](0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md)): the compiler can write the end of `t.id` wherever that name dies, and could not write `UnloadTexture(t)`, since a program may have kept the part and dropped the rest.

As it is built (`emit/parts.go`): the struct crosses in a cell, and its parts are values of their own on this side, each with one name in the IR. So each claim is a step beside the call, an identity that prints nothing,

    f(&c);  k = given(read c.id)        store c.id, k;  f(c);  taken(k)

and who asks what is given up, or writes the end of what is `implicit`, sees one call more and has no rule for structs.

## Why not

- **The struct is one thing with an owner**, `ensure t ↦ _`. Then a font cannot give its texture back alone, `t with { … }` is another thing that nobody can end, and a process's two handles, closed one by one in every program ever written, are a case apart. It would be worth having as a short form where one part alone is of a kind; not now.
- **A token named by the number**, which stays a number. The analysis would follow it through arithmetic, two textures of the number 5 would be one, and no program computes with it.
- **Nothing is said, and each binding wraps what it answers in a record of its own.** It is what bindings do today, and the program keeps count.

## Consequences

- A binding whose struct says such a claim changes the part's set from a range to a kind: a program that printed a texture's `id` is refused.
- Go's structs and the page's objects say nothing of the sort: there a value is the host's to collect.
