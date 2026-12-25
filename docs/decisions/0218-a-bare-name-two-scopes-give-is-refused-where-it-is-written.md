# ADR 0218: A bare name two scopes give is refused where it is written, not where it is declared

Status: Accepted (hamza, 2026-12-09: "I don't like 1, it sounds like a special case dictating how the language works, our
solutions should be general, what does the algebra say. forget what go says", then "I agree", on
[set-aside-2026-12-09](../set-aside-2026-12-09.md) §1a). Amends [theories.md](../spec/theories.md) §3.4 item 4 (built by
names-2026-09-25).

## Context

theories.md §3.4 resolves a bare name in module p by p, then each module enclosing it by path, then the root, and item 4
refused a module type named like a type of an enclosing scope, naming both. The reason was nestmod-2026-09-20's hazard:
modules are open, glued from fragments in any file and layer (ADR 0021, 0184), so under lexical shadowing a declaration added
to a parent rebinds, in silence, every bare use below it.

Go's packages met the rule from the other side. `image/color` is below `image` by path, and each declares an `RGBA`, the
colour and the image. Item 4 refused the pair, so the image was declared `RGBAImage` (golibimage-2026-12-09), and two pieces
of tooling undid the rename: the checker's `renamed` map and the coverage tool's `hostTypeName`. `hash/maphash`'s `Hash` had
been `MapHash` since golib-2026-11-28 for `hash`'s interface `Hash`. Every image type of Go shares its name with a colour
model, so declaring the rest of `image` would rename each.

The first recommendation, scoping a host package by the host's own nesting, was withdrawn: it let one host's packaging decide
the language's scope rule. This ADR is the general answer.

## Decision

1. **Two laws.**
   - (G) *Gluing*: load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂), so a scope is a function of a module's path, never of the file it
     is written in. Enclosure stays read off the path.
   - (S) *Stability*: for every accepted target T and declaration d, a bare use accepted in T ⊔ {d} resolves there to what it
     resolved to in T. Adding a declaration may refuse a use. It never moves one.
2. **The rule R.** For a bare use u of N in module p, let D(u) be the set of **symbols** that the scopes on p's chain (p, its
   enclosing modules, the root) give N. Then u is refused iff |D(u)| ≥ 2, the refusal naming both. A declaration is never
   refused for sharing a name with an enclosing scope's: m.T and m/k.T are two symbols. Two scopes that give one symbol are
   one element of D(u). LLVM's `lang` names its `release` bare because the root's `release` is realized as `lang.release`
   (`Target.Denotes`).
3. **The theorem.** Among the rules that satisfy (G) and accept every target whose uses each have |D(u)| ≤ 1, R is the
   weakest that satisfies (S).
   - R satisfies (S): adding d leaves D(u) alone, or makes it two and refuses u.
   - Any rule satisfying (S) refuses such a u. Suppose it accepts T with D(u) = {q₁, q₂} and resolves u to q₁. Remove q₁'s
     declaration to get T₀. By (G) it may stand in a fragment of its own, so T = T₀ ⊔ {q₁'s}. In T₀, D(u) = {q₂}, and u is
     accepted at q₂, so T rebinds it, against (S). Symmetrically for q₂.
   - Item 4 refused at the declaration a conflict that matters only at a use. On every target item 4 accepts, R accepts with
     the same resolution.
4. **Where R applies: the open scopes.**
   - It applies to a target's modules and root, for types, constants and term names alike.
   - A program's or library's module is one file (ADR 0064, 0166), and the one scope enclosing it is the language's, which
     no fragment extends, so (S) holds there with nearest-wins. ADR 0161's own `decimal` stands, and so do a block's and a
     λ's binders, which shadow as before.
   - A language type word stays no module's (ADR 0159's rule for binders, `langTypes`).
5. **Written by its path.** A use R refuses names the one it means: `` `go/image/color`.RGBA `` in a type or constant
   position. An axiom's subject is its own module's and is no chain lookup.

6. **An alias is a bare name** (2026-12-25, hamza: "why not? what does the algebra say?", and of two paths "sure"). For `a.x`
   in module p, D(a) is the set of paths that the `use`s of the scopes on p's chain give a, and R is asked of it. So a `use`
   is read inside its module, as what the module declares is. It had been read there for a set's name and not for a
   function's, and the nearest of two paths won in silence. No shipped name depended on either.

## Why not

- **Keep item 4 and rename** (`RGBAImage`, `MapHash`). It refuses programs no rebinding can reach. It cost each name a
  spelling the host does not use, which a reader translates, plus tooling to undo the renames. It is strictly stronger than
  (S) needs.
- **Scope a host package by the host's nesting** (the first recommendation). That is a special case: one host's packaging
  dictating the language's scope rule, and it says nothing of a library's or a target's own modules.
- **Nearest-wins, the λ-calculus's rule, everywhere.** It fails (S) in an open scope. A fragment adding `T` to `m/k`
  silently moves every bare `T` below it from m.T to m/k.T, which is nestmod-2026-09-20's hazard. In a closed scope (a block,
  a λ, a program's file) the whole scope is one text, and nearest-wins is kept there.
- **Nearest-wins where the nearer declaration is in the use's own file.** It satisfies (S) for extensions by other
  fragments, but it breaks (G): concatenating two files would turn a refusal into an acceptance.
- **Stop scope at a package boundary for every module.** It would lose the companion's bare type name (`go/image/RGBA`
  naming `Rectangle`), which (G) and §3.4 give on purpose.

The Haskell 2010 report (§5.5.2, name clashes) makes the same cut: two entities of one name may be in scope, and only an
unqualified reference to that name is an error.

## Consequences

- **The census** (scope-2026-12-09): every corpus file compiled on Go and windows with the resolver counting D(u).
  - Two bare uses had |D(u)| ≥ 2 in open scopes. One was `utf8`'s `MaxRune` beside `unicode`'s, in four declarations, now
    written `` `go/unicode/utf8`.MaxRune ``.
  - The other was `lang`'s `release`, one symbol with the root's, so it is not refused.
  - Program modules met nearest-wins twice, the book's two ADR 0161 examples, unchanged.
- **Go's names are restored**: `go/image.RGBA` is the image and `go/hash/maphash.Hash` is Go's Hash. The checker's
  `renamed` and the coverage tool's `hostTypeName` are deleted. Under `image/color` and `hash/maphash` the colour and the
  hash are written by their path.
- **Owed**: maphash's `Hash ⊆ hash.Hash64` is still undeclared. Its view compares a method handing its receiver back with
  the interface's, a question of views, not of names.
- **Planted fault**: `core.PlantNearestWins`, witnessed by `TestABareNameTwoScopesGiveIsRefused` (types, a constant's
  module, a root type) and `TestATargetModulesOwnNameTheRootGivesIsRefused` (a target module's term).
