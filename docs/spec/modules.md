# Modules

Status: built. [ADR 0011](../decisions/0011-modules-add-nothing-to-the-reducer.md),
[0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md),
[0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md), 0166 and 0218. What a module *is*, a theory, its target a model and an
import a morphism, is [theories.md](theories.md)'s; this is how names resolve. Rewritten in J 2026-12-12; the document in the notation J
replaced is in git, at 5982cfeb. A block marked `oro` is read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
module shapes {
    pub fn area(w, h) { checked(w) * checked(h) }
    fn checked(x ∈ 0..1000) (0..1000) { x }
}

use shapes

export fn floor(w ∈ 0..99, h ∈ 0..99) (Int) { shapes.area(w, h) }
```

---

## 0. Entry file and library file

Two roles, not two kinds: a file is in one or the other by how it was reached.

> The **entry file** is the one named on the command line. A **library file** is one reached by a `use`.

| | entry | library |
|---|---|---|
| its name | none; its modules are absolute | its path: `lib/order.oro` is the module `order` |
| a `module X { … }` in it | a module X | its child, `order/X` ([ADR 0166](../decisions/0166-a-block-in-a-library-file-is-its-child.md)) |
| `pub` | read by nobody | its interface: what an importer may name |
| `export` | the program's entry points | not the program's |
| `export fn main()` | what `build` compiles | ignored |

Two relations, kept apart: the interface is read by resolution, the entry points by the build. A dependency cannot supply `main`, so adding
one never moves where the program starts.

## 1. Modules add nothing to evaluation

Resolution happens **before** staging. `order.compare` under `use order` becomes the one name `order.compare`, whatever alias the file gave
it, so the evaluator sees one flat namespace and cannot tell that modules existed. A module system that needed a rule of its own would be the
wrong design.

## 2. One namespace, no functors

A module takes no parameter but the target, which every module has: a library that means something different on two targets is one module with
two models ([theories.md](theories.md)). What varies otherwise is a definition's parameter.

## 3. Names

```
use PATH            an import; its alias the path's last segment
use PATH as NAME    or one given
NAME.member         a member, by the alias
```

- **A name with a dot is always an import's**, and one without is this module's, a binder's, or the language's.
- **An alias is one module's.** Two paths bound to one alias are refused.
- **`pub` marks a member of the interface, and the default is private.** Naming another module's private member is refused, saying so.
- **A `pub` set is its definition wherever it is named** ([ADR 0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)):
  after `pub set Point = record { x ∈ Int, y ∈ Int }` in m, `m.Point` is that record's set. What the definition names is m's, and its imports', whatever the importer
  calls by the same alias.
- **A block's definitions end with it**: a block `module m { … }` sees its file's sets and constants, its own shadow them, and neither is a name after its `}`.
- **A tag is qualified as a name is**, `result.'ok`.

### 3.1 A host module's path is the host's own

`use go/encoding/hex` is Go's `encoding/hex`, its functions Go's with Go's behaviour
([ADR 0025](../decisions/0025-a-module-path-is-the-hosts.md)). The path says which host, so a program says where it depends on one, and
the compiler says which targets accept it. A host type's methods are a companion's, `go/strings/Replacer`
([theories.md](theories.md) §4).

### 3.2 Which file a path is

`use p` is `p.oro` on the search path: the folder of the program, and then the libraries ([ADR 0326](../decisions/0326-the-library-leaves-next.md)).
- **A name is looked up from where it is written.** The folder of the program is on the path of the program's own files alone. What a module of a library uses is a library's, whatever file of that name stands beside the program.
- **One path is one module in a program.** Where the program uses a file of its own and a library's module needs the library's of that path, both files are named and the program is refused.
- **A program is no module**, so no `use` names the file being compiled: `fold.oro` that says `use fold` has the library's.

## 4. What a target declares

A target's modules are declared in its files and need no library file: a `use` with no file on the search path and a target that provides it
is how a target's module looks ([target-files.md](target-files.md)). A library may be provided by a target, in a fragment `provides T M`, its
cells calling what the target declares ([ADR 0221](../decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md)).

## 5. The algebra

N(M) is the names module M exports, P_T the names target T provides, D the names the program's libraries define.

> **R1, one namespace.** Targets and libraries name into the same qualified namespace: a target provides `order/host.compare_strings`, a
> library defines `order.compare_strings`, and a program names either by its path.

Each name a program uses is one of four:

| | | what happens |
|---|---|---|
| n ∈ P_T ∖ D | the host's | staging stops at it |
| n ∈ D ∖ P_T | a definition | δ unfolds it |
| **n ∈ P_T ∩ D** | **both** | **the target's is taken** |
| n ∉ P_T ∪ D | neither | refused where it is written, with the targets that do provide its module |

> **R2, native wins.** A definition the target also provides is the fallback for those that do not.

**A program builds on T iff every name it reaches is in P_T ∪ D**, so portability is computed ([ADR 0001](../decisions/0001-parasite-model.md)),
and what a porter owes is the list of what is missing, names the program reaches and no others.

## 6. Conditional lowering

The third row is the mechanism by which one program emits at the highest layer each host has: a library defines an operation in the language,
and a target with the operation says so. One program, a fused loop on one target and a library call on another, with no word for it in the
program ([chapter 33](../book/modules-staged.md), [ADR 0002](../decisions/0002-capability-graph.md)).

## 7. Scopes inside a target

A name in a target's own files is sought from its module outward, and one that two of the open scopes give as two symbols is refused where it
is written ([ADR 0218](../decisions/0218-a-bare-name-two-scopes-give-is-refused-where-it-is-written.md)). A program's modules have one scope,
their file's, beneath the language's.

## 8. Conformance

> **Covering proves a name is provided. It cannot prove the name is right.**

A name two targets provide has one meaning, and its module ships the cases that say so, run on each host
([gauntlet/conformance/](../../gauntlet/conformance/)). A failure never says a target cannot have the module, but that our cell for it is
wrong. It has happened: a word splitter declared on three hosts passed every check and answered differently where a text held a tab.

So a portable name is dear not because its cells are but because its meaning is a promise to every program that uses it, the one thing here no
target may revise.

## 9. Deliberately absent

- **Functors**: §2.
- **Separate compilation.** Staging is whole-program, and fusion crosses every boundary a module would draw.
- **A cycle of modules.** Two modules may each use the other; two definitions may not ([def.md](def.md) §9).
- **Overloading.** A name is one thing; a host's overloads are declared as the names they are.

## 10. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `m.b`, b not `pub` | *"module m defines b and does not make it `pub`: a declaration is private to its module unless marked `pub`"* |
| `m.a` with no `use m` | *"m is not imported: add `use m` or `use PATH as m`"* |
| `use nosuch/thing`, and a name of it | *"`use nosuch/thing` matched no file on the search path and this target provides no module nosuch/thing either, so every name from it is unbound. Check the path."* |
| `use sort` beside a `sort.oro` of the program's own, and `sort.count` | *"module sort has no member count. It is work/sort.oro, which is found before lib/sort.oro: give the first another name to use the second"* |
| `use chars` and `use format`, beside a `chars.oro` of the program's own | *"chars is two modules here: work/chars.oro, which the program uses, and lib/chars.oro, which the library's module format uses. One path is one module (ADR 0166): give the first another name"* |
| `use go/strings` and `use go/bytes as strings` | *"the program binds strings to both go/strings and go/bytes — give one of them a different alias"* |
| `export fn a`, called by `export fn b` | **accepted**: an entry point is a definition too |
