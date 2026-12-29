# 0307 — A block's cell lives with what reaches it

Date: 2026-12-27
Status: Accepted (hamza, 2026-12-27: "ok, build it"), after the compiler's session and the book's had answered apart and compared. Built ([owncell](../../gauntlet/results/owncell-2026-12-27.md)). Amends [0205](0205-a-place-is-a-static-value.md)'s P1.

## Context

    fn counter(n) { var c := n; record { bump : fn() { c := c + 1 }, value : fn() { c } } }
    a = counter(0)
    a.bump()                    // "a place is read out of its scope (ADR 0205, P1)"

The same `var` and the same record written in the caller's block were accepted. So the library lent instead: `list.with("", fn(names) { … })`, ten modules of it. What was done with a list stood in a function that was given; two lists were two levels; an `again` could not cross it; and no
definition could make one and hand it on. In none of the ten did anything happen after the function had answered.

## What it is

    { c = { var n := 0; R }; rest }   =   { var n := 0; c = R; rest }            n not free in rest

A block's binding is associative: the third law of a monad's `let`, and the scope extrusion of the π-calculus (Milner), whose `new` this is. Binders are named apart (ADR 0036), so the side condition always holds. The right side has been the language's since ADR 0205. The left side is the
same program, and P1 refused it because it was asked before the inner block was opened into the outer. P1's reason, that outside its scope "there is no store to read", is not so of the left side: the block around has the store.

`with(fn(c) { rest })` is the same law in continuation-passing style, for a language in which a binder cannot move out.

## Decision

1. **A place lives to the end of the innermost block in which a function reaches it.** Where a block answers functions, alone or in a record or a product, the places their text names, themselves or by a function they call, are the enclosing block's from there. Every other place ends with its
   block, as before.
2. **It is one cell**, whatever it is called: `d = a` is a second name of one counter. `=` binds a value that never changes, and the value is the functions.
3. **P2 and P3 are as they were.** A table answered beside the function that writes it is a version of the buffer: read before the write, refused after it. `alloc(t)` keeps one.
4. **A function is no value of the run**, and that is the wall: such a record is not chosen by an `if` the program decides, nor is a loop's variable, nor in a table or a message, nor what an entry point answers. Each refusal says so.
5. **A function leaves a loop by its one exit** with what it names of the loop, its cells among them.
6. **The library makes and does not lend**: `names = list.new("")` (`next/sequence` since 2026-12-29). `new` is a new one at each call, and `of(t, …)` one that begins with t's. **A lending form is for what must happen after**, a file closed or a lock given back, and there is none of those in the library today.

## Why not

- **An owner tracked for each value** (Rust, Mojo), so that such a record can be stored and returned anywhere. It is a second discipline beside the logic, with words of its own at each header. Here the block is the owner. What a program needs many of, it keeps as numbers in a table.
- **A box on the host's heap** for a cell that outlives its block: an allocation nobody wrote.
- **A statement that takes the rest of the block as a function** (Koka's `with`, Gleam's `use`): a word, and `again` is still on the wrong side of a λ.
- **`var a := counter(0)`**: a `var` holds a value of the run, and this is none.
- **Keeping both forms in the library**: two ways to say one thing, one of them the other in continuation-passing style.
- **`of` for the maker**: `list.of("")` reads as a list with "" in it.

## Consequences

- [spec/eval.md](../spec/eval.md) §7's P1, [spec/local.md](../spec/local.md) §7. The book's chapter 15 teaches it before any container of the library is taught, its second name (item 2) with it.
- A definition that answers such a record is opened at each call and never compiled once, as one that takes a function is.
- Nothing can be claimed of such a record in the header of what makes it: its `ensure` would name a cell no one else has a name for. The functions over lent cells (`list.push(t, n, x)`) have their headers and stay the ground it stands on (0297).
