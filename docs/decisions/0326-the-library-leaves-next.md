# 0326 — The library leaves `next`

Date: 2026-12-31
Status: Accepted (hamza: "Yes, I agree to all recommendations", to the seven questions of [leaving-next-research](../leaving-next-research.md) §6). Carries out [ADR 0297](0297-the-librarys-design.md)'s rule for a module's leaving.
Built with [leftnext](../../gauntlet/results/leftnext-2026-12-31.md).

## Context

The library was built under `next/`, a name that promises nothing. ADR 0297 lets a module leave when a second program has used it unchanged, its laws are asked and its time is known. Twenty-three have come so far. What a module is called when
it has left cannot be changed without breaking who uses it, so names, and how a name is found, are decided before.

## Decision

1. **A module of the library has a bare name**, `use fold`, as `sort` and `int` have.
2. **A name is looked up from where it is written.** The folder of the program stands before the library for the program's own files, and is not there for the library's: what `format` uses is the library's `chars`, whatever file of that
   name a person has beside the program.
3. **One path is one module in one program** (ADR 0166). Where a program uses its own `chars.oro` and a library's module it uses needs the library's, the program is refused, both files named.
4. **A program is no module** (ADR 0025), so `fold.oro` that says `use fold` has the library's.
5. **A module that hides another says so where it lacks what is asked of it**: *module sort has no member count. It is work/sort.oro, which is found before lib/sort.oro: give the first another name to use the second.*
6. **One name for one thing** through the library: `has`, `table`, `at`, `text`, `lower`, `greatest`, `least`; a theorem never has a function's name.
7. **A theorem is `pub` and its comment says "For a proof"**: no word of the language for it.
8. **A module of the library counts as a program that uses another.**
9. **`numeral` is taken out**, which nothing used. **`ordered` is `sort`'s and `formula` is `units`'.** `texts` is `text`, with the notation of that name.
10. **A row of a sheet that ends before a field is refused** unless the field is an `Option`: *row 3 has no Date*.

## Why not

- **A folder for good, `use std/ring`**: `sort` and `int` would have to join it, and it answers a clash that items 2 to 5 answer where it happens.
- **The library first, and a file of its name refused**: a new module of the library would then break programs that have a file of that name.
- **Item 5 alone**, as the research had it: it says what is wrong when a member is missing. A person's `sort.oro` with a `by` of its own would have been the library's own sort, and nothing missing. Found by moving the modules, when `text` was given a
  `chars.oro` that stood beside the program.
- **Two modules of one path, each to who sees it**: a refusal, a proof and an emitted name all say a path, and would say it of two things.
- **A word of the language for what only a claim may use**: seventeen names, and no program was wrong for the lack of it.
- **A cell that is not there read as `""`**: a number there was refused already, and a text was not; `Option` says that a cell may be missing.
- **`occurs` inside `split` and `csv`**: two modules use it, and it is proven once.
