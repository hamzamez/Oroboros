# js/console checked against WebIDL and TypeScript's (ADR 0221 item 2), 2026-12-11

## What was measured

The JavaScript base's `js/console` (targets/js/namespaces.oro) was declared by hand and checked by nothing: the browser's
check (`TestTheBrowsersDeclarationsAreItsInterfaces`, ADR 0193 item 3) covered `targets/browser` alone. WHATWG Console is a
WebIDL namespace, the same in the browser and in Node, so its members are checked with the browser's, three ways: WebIDL
(`console.idl`), TypeScript's `interface Console` (`index.d.ts`), and Chrome (the member is there). Five rows, read off the
two archives of 2026-11-29 (their sha256s as recorded), join `browser-evidence.txt`.

The check learned three things, each the algebra of the standard's own forms:

- **A namespace is an object**, its members its own: `console.log(…)` has no receiver, as `document`'s members do not, and
  Chrome is asked `"log" in console`, not `console.prototype`.
- **A variadic `T... data` is a family**: the declaration at arity k is its member there, k arguments of T, TypeScript's
  `...data: T[]`; `log2` is `log`'s member at two (Go's rule for its variadics, "B or Bk is B's family member at arity k").
- **A trailing optional may be passed**: `time(optional DOMString label = "default")` given its label is the member's
  restriction to the calls that pass it, TypeScript's `label?: string`.

And `any` erases to our `Any`.

**What it found**: every member declared `(Any)`, a value, where the standard returns `undefined`. Each is now `()`, the
unit; no program of the corpus read the value, so **0 of 287 JavaScript compiles differ** (each compiler in its own tree).

Three mistakes, each made and each refused: `log` returning a value (the declaration as it stood), `log2` at one argument,
`time`'s label of another set.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, emitted text | none: 0 of 287 JavaScript compiles differ |
| proofs, refusals | none |
| target lines | targets/js/namespaces.oro: six results `(Any)` → `()`, a comment |
| tests | the browser check's namespace, variadic and optional cases; five evidence rows; three mutations |
| a rule made less general | none |

## And lib/io's JavaScript print over it

Held for chapter 20 §20.1 (exchange L78), which now teaches a host declaration from `js/console`'s own line (the book's
c5ac11b9, B22): `lib/io/js.oro`'s `print_line` is `ignore(console.log(s)); s`, the target's declared API.

**What failed first, and what I misread.** 7 JavaScript compiles differed, and I had diffed one (`freq` on node: its values
renumbered, one more bound) and called all seven that. Three were (`freq`, `jsonfmt`, `words` on node, α-equivalent); the
other four were the browser's refusals of `io.print` (`cmp`, `freq`, `jsonfmt`, `roundtrip`), each now ending in a false
hint, "`use io` matched no file … and this target provides no module io either". `print_line` had been a primitive, and
the hint (`core.importHint`) asked whether the target provides a module by its primitives alone; a module of the target's
own library provides names by definitions too. Fixed: a module with a member in `Defs` is provided
(`PlantHintPrimsOnly`, `TestAModuleOfDefinitionsIsProvided`); the four refusals are their old text, and the change is the
three node texts alone.

## Not built

The rest of
`targets/js/namespaces.oro` (`Math`, `Number`, `String`, `Date`, `JSON`), ECMAScript's, not WebIDL's, checked by nothing yet:
its typed source is TypeScript's `lib.es*.d.ts`, which the archives do not hold.
