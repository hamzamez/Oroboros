# 0193 — The browser is a layer over `js`, declared by the host's own names

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29, on [browser-research.md](../browser-research.md) §8: "agree to B and A with C, it
also would good to compare our derivation to typescript's"; "why not use the name of the host document.getElementById
the same way we are doing with go and windows"). Builds
[0039](0039-the-targets-are-go-windows-android-and-the-browser.md) and
[0025](0025-a-module-path-is-the-hosts.md). **Built**, 2026-11-30 ([kept](../../gauntlet/results/kept-2026-11-30.md),
[firstclass](../../gauntlet/results/firstclass-2026-11-30.md)).

## Context

The JavaScript backend's host is the browser and nothing has run in one. §8 asked five things; three were already
answered: the HTML is the author's, an input to the machine as argv is, so a build writes the module alone; a kept λ
captures a cell of `main`'s block, the one place that outlives every call; an event is a host type with methods, since
it has identity (`preventDefault`) and a record is a copy.

## Decision

1. **`js` is the shared layer**, the language alone; **`browser` and `node` glue it**. A module needing no host builds
   for `js`; what uses files or the console moves to `node`.
2. **A declaration has the host's name.** A global object is a module (`browser/document`), a method is its interface's
   (`EventTarget.addEventListener(e, …)`), a property a function of its object (`Node.textContent(e)`), its write the
   setter JavaScript itself names `set x`, `Node.set_textContent(e, s)`.
3. **The declarations are checked against the standards' WebIDL** (`@webref/idl`), **and against the browser** that the
   name is there. **And against TypeScript's** (`@types/web`), an independent derivation from the same source: erasing
   our sets to its types must give its declaration, and each difference is examined.
4. **`kept`** is ADR 0191's: the host takes the λ's view and does not give it back. Every kept λ over a cell shares it.
5. **A test runs Chrome headless**: Edge printed nothing on this machine.

## Why not

- **`ecmascript` for the layer**: exact, and it renames every script, baseline and book command for nothing a program says.
- **Names of our own** (`by_id`, `on`): someone who reads the documentation should not learn them.
- **`e.textContent := s`**: a new meaning of `:=` for a host library's sake.
- **TypeScript's declarations as the source**: they depart from the standard by hand. `Document.head` drops the null it
  has; `DataTransfer.dropEffect` adds four values WebIDL does not say, which is why they are compared. A first reading
  of the properties agreed on 2,150, differed on 89 and did not find 1,052.
- **The counter declared `ordered`**: it compiles today and is wrong. `addEventListener` keeps the λ, the one cell becomes
  two variables, and + + + − showed 0 where hand-written JavaScript shows 2 (Chrome, run).

## Consequences

- Neither source says whether a callback is kept: that is the standard's prose, kept as evidence as Go's is.
- An `axiom Element ⊆ Node ∩ EventTarget` in a scratch layer was not used by the checker. The cause, found 2026-11-30: an
  axiom's bare names were not its module's. An interface's inheritance is `include`, which derives the edge.
- A statement declared `()` has the unit as its value, where its first argument had been.
- **`browser` is a first-class target and `node` is not** (hamza, 2026-11-30): it is the one `portable`, the emission step, the
  differential and the book read. `js` holds what every host of it has, `console` among them, as `win32` holds what both its
  members have (ADR 0122), which amends item 1's "the language alone"; files, the process and its standard output are `node`'s.
- `EventListener` is not `ordered`: an event's λ owes no order (Theorem 3), so the declaration claims less.
- The two archives are data, outside the repository, their hashes the registry's.
