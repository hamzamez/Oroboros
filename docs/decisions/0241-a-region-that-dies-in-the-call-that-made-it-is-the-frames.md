# 0241 — A region that dies in the call that made it is the frame's

Date: 2026-12-16
Status: **Reversed by [ADR 0245](0245-one-allocator-subsumes-the-frame-and-the-record.md)**: one allocator's free list is the stack this asked for. Accepted (hamza, 2026-12-16: "I agree to all 4", on [frame-research.md](../frame-research.md) §9's questions 1 to 4). **Amends
[ADR 0096](0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md) item 6**, its data stack restored for one family, and **reverses
[ADR 0100](0100-a-dead-region-serves-a-request-it-fits.md)'s replacement of it for that family**: a loop's carried value still takes a dead region by fit.

## Context

[integers-research.md](../integers-research.md) §5.7 took Goose's data stack, and ADR 0096 item 6 decided it: a table of run-time length that dies inside the
region that made it goes on a stack. ADR 0100 replaced it the next day, because a loop's carried values interleave and are not LIFO. The same day
[ADR 0101](0101-a-library-instance-is-a-function-of-the-program.md) made a library instance a function of the program, called and not inlined, and §5.7's
premise, that every call is inlined into its entry point, ended.

Since then a K(ℕ\*) operation's temporaries die inside a call that ADR 0100's tokens do not cross. On windows `nat.div` makes 5.3 heap allocations a call and only
the quotient leaves it; the digits of π make 111,000 such allocations and their releases. An emulation that put them in the frame took about 20 ms of 546
([frame-research.md](../frame-research.md) §5).

## Decision

1. **The family.** A region allocated outside every loop of the function that made it, owned by that function by ownership's fixed point (`ir/modes.go`),
   and released in it on every path. Activations nest or are disjoint, so the family is laminar, and a stack serves it: ADR 0100's equation holds at every
   call with no token, the next call taking the addresses the last one popped (Tofte and Talpin 1997, `letregion`).
2. **The machine stack.** A region of the family is an `alloca` in its function's frame when its bytes are at most C, a constant of the target, and the
   heap's classes above it. Its release at its death chooses by the same test: nothing for the frame. The frame pops with the return.
3. **The stack's need is computed.** With no recursion (ADR 0014) the call graph is acyclic, so the need is the heaviest path's Σ frame(f), each frame at
   most its sites times C. The LLVM layer hands it to the linker.
4. **W11 checks a frame region.** It is never:
   - its function's result;
   - stored into a value;
   - handed to an operation that takes or puts it, or as a token;
   - made inside a loop.

   Each refusal has a planted fault, the dangling return first.

## Why not

- **Several tokens a call** (ADR 0125 extended). They hand a callee its caller's dead regions; a callee's own temporaries die inside it and the caller never
  holds them.
- **The temporaries handed back to the caller**, carried round its loop to the next call. It is a stack written through every signature: each instance's arity
  and each caller's loop state grow, transitively (GMP's `_itch` functions), and a call outside a loop gains nothing.
- **A data stack the program keeps** (Goose's form, ADR 0096's, Go's `math/big`). It holds any size, but it is one more piece of state, per process when
  concurrency comes, and measured no faster (§5). It is the form to take if a program needs regions past C in the family.
- **A region kept by the function across its calls** (Fortran's static frames). With no recursion at most one activation is alive at a time, but a window
  procedure is re-entered by `SendMessage` and a host may call back from several threads. A stack indexes storage by activation; a static region by function,
  which is sound only where activations never overlap (ADR 0238's "Why not").
- **A collector or reference counts**: ADR 0096's "Why not".

## Consequences

- `nat.div`'s temporaries leave the heap; π's division makes one heap allocation a call, its quotient.
- Σ_OS has a frame class beside `class`'s two, C per target; i686, with a 32-bit address space, has its own.
- A frame past a page is probed by `__chkstk`, which the windows targets already import.
- Go, the browser and the JVM are unchanged: Go's `math/big` keeps its temporaries on its own stack, and the others' are their collectors'.
- No change to the surface: a program's answers, refusals and text are the same.
