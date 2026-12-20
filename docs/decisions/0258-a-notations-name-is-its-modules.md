# ADR 0258: A notation's name is its module's, and bare only where a file asks

Status: Accepted (hamza, 2026-12-20: "yes, both forms, with use grammar (peg)"). Amends
[ADR 0251](0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md) item 2. Proposed by the book's session, which tried the
programs, after hamza asked whether two modules of one notation's name conflict.

## Context

ADR 0251 made each notation of a module a file uses a keyword of the file, bare. So the reserved words of a file were the union of
what its imports declare, required disjoint:

- **A clash had no way out.** A file with `use numerals` and `use strict`, each with a `roman`, was refused at its `use` lines,
  though it wrote neither, and no `as` renamed a keyword.
- **A library reserved words in its users' files.** `pub notation sum` added to a library refused every importer that binds `sum`.
- Every other name of a module is written with it, `io.print_line`.

What it is: a `use` is a morphism of theories and the names a file sees of its imports are their coproduct, of which `m.k` is the
injection, so two are never one. The bare name is the quotient that forgets m, a function only where the names are disjoint already.
The injection is the construct, and the bare name a convenience where the file can see that it is harmless.

## Decision

1. **`m.k { w }` and `m.k(a) { w }` are the form**, m a module the file's first `use` lines name, by its name or its `as`, k a `pub
   notation` of it. It reserves nothing and clashes with nothing. The reader decides it as it did the bare keyword, from the `use`
   lines and each import's `pub notation` lines, without running anything: after `m.`, a notation's name is followed by its block.
2. **`use m (k₁, …, kₙ)` asks for names to write bare**, with an `as` before it, `use m as a (k)`, on one line. Each is then a
   keyword of the file, which no binder binds (ADR 0251's rule). One asked for twice is refused at the second, and one that m does
   not give, or that is no notation. `m.k` stays written beside it.
3. **In the file that declares it a notation is bare**, as every name of a file is there.
4. **A block after the bare name of a notation not asked for is refused with both forms said**, since without them it is J's own
   block and the refusal would be of the text's first character that is no J.

## Why not

- **The bare keyword kept, a clash refused where it is written** (ADR 0218's rule for a target's names): it ends the first cost and
  leaves the second, a library reserving words in files that never asked.
- **Any name asked for so, `use io (print_line)`**: one way to write a name of a module (fit-research's F1) is what makes a line
  readable alone; a notation's bare name is the exception because it stands before foreign text, where `m.` is noise, and it costs
  a reserved word, which is why it is asked for.
- **`use grammar with peg`, `use peg from grammar`**: a new word each, for what parentheses say: arguments of the `use`.
- **A rename, `use strict (roman as r)`**: two names of one notation; `as` on the module is enough.
- **`m.k(args, w)` as a plain call of the notation**: `if m.k(x) { … }` would ask whether the block is the notation's or J's. A module
  that wants both declares a function and a notation that calls it.
