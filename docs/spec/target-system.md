# The target system

Status: built ([ADR 0002](../decisions/0002-capability-graph.md), [0093](../decisions/0093-the-llvm-layer-is-a-theory-with-a-parameter-and-windows-instantiates-it.md),
[0122](../decisions/0122-the-windows-family-is-a-fibration-and-a-triple-is-a-model.md), [0184](../decisions/0184-a-fragment-is-its-packages.md),
[0220](../decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md), [0221](../decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md)).
What a target is; [target-files.md](target-files.md) is the file one is written in, and [theories.md](theories.md) what a declaration means. Rewritten in J
2026-12-12, section numbers kept; the document in the notation J replaced, with the surveys that shaped it, is in git at 5982cfeb. A block marked `oro` is read by
`TestTheSpecificationsBlocksAreJ`.

```oro
glue go

module my/clock {
    pub fn tick(n ∈ 0..9) (Int) { host expr "clock.Tick(${n})" import "example.com/clock" }
}
```

in `targets/mine/` beside a program is a target, `mine`: Go's, with one module more.

---

## 1. What a target is

```
T = (B, Δ, ι)        B a backend        Δ : N ⇀ Decl        ι : Σ_L → T(Δ)
```

- **N** is the names, one set for targets, libraries and programs alike;
- **Δ** is what the host offers: for each name a declaration, its header, its form, what it needs imported;
- **ι** is what computes each operation of the language there: an operation of Δ's or a term over them
  ([ADR 0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md), `realize`);
- **B** is what writes the code: one of the compiler's four, `go`, `js`, `java`, `llvm`, or a program in the language that the target names ([ADR 0315](../decisions/0315-a-target-names-its-own-printer.md)). It is no template, since a
  template cannot say how a host binds a name or goes round a loop.

The names of Δ are the target's capabilities, and a program is built on T where everything it names is the language's, its own, a library's, or in Δ.

### 1.1 The backend is said

`backend js`, by the target or one it glues, or by its name where the name is a backend's. There is no default: a wrong one would be a wrong program.

`printer "../toglsl.oro"` in its place names a program in the language, by its place from the file that says it. It is a module that defines

```oro
pub fn print(ir ∈ String) (result.Result(String, String)) { … }
```

and is given what `oro gen -ir=FILE` writes: the IR's text ([ir.md](ir.md) §7 and §9) and how the target spells each operation the program calls. `'ok` is the code, and `'err` why there is none for this program. It may keep tables of
its own and does nothing else: it is a function, so one text has one code. It stands beside the target's folder, whose every file declares the target. A target that glues another and names a printer has the other's declarations and its
own code.

## 2. Two ways declarations come together

### 2.1 Gluing, within a layer

```
(φ ⊔ ψ)(n) = φ(n) or ψ(n)        defined where they agree on every name they share
```

Order does not matter, and two files that say different things of one name are an error. Declarations are a sheaf over the names: a file is a section, and files glue
where they agree on their overlap.

A header with no body is a section too ([ADR 0093](../decisions/0093-the-llvm-layer-is-a-theory-with-a-parameter-and-windows-instantiates-it.md)): `fn region(n ∈ Nat) (ptr)` says there
is such an operation, agrees with a definition of the same header, and unmet when all is glued it is refused. That is how a layer asks for what it needs.

### 2.2 Overriding, between layers

```
(φ ▷ ψ)(n) = φ(n) where φ has n, else ψ(n)
```

Order is everything, and disagreement is the point: the nearer layer wins.

Two words for two operations, so that adding a file never changes a program in silence: within a layer it is refused, between layers it is meant.

## 3. A declaration is what it means and how it is done

Its header is its meaning, `fn f(x ∈ S) (R) where φ ensure ψ pure`, the same wherever the operation is; its `host` form is how one host does it. Two members of a family agree on
the first and differ in the second.

## 4. What covers a program

A program builds on T where nothing it needs is missing, asked of what is left after staging and reported by name. Adding declarations never takes that away.

## 5. Families

### 5.2 One interface, several hosts

The Windows targets share Win32, `targets/win32`, every header of it, and differ in the machine: `windows` (x86_64), `windows32` (i686), `windows-v3` (x86_64 with AVX2). The map from a
declaration to its header has the API for its base, and a target is a choice over each point of it: a fibration
([ADR 0122](../decisions/0122-the-windows-family-is-a-fibration-and-a-triple-is-a-model.md)).

The browser is the other kind: one backend and more declarations, `glue js` and the page's.

### 5.2a A triple is a model

The LLVM layer, `targets/llvm`, is a theory with a parameter, what it needs of an operating system and no instruction computes: a region of memory, writing an error, ending the process.
`targets/win32` gives it. What a member says beyond is its triple: the data model's C types, its address space, its processor's own instructions, and the symbols its code
generator leaves to a library ([llvm.md](llvm.md)).

### 5.4 What a family is worth

A member with the same names covers the same programs (§9), so a port is the fibre alone.

## 6. The language inside a target

### 6.2 A third source of definitions

A target may define in the language what its host lacks, `fn f(…) { … }` in a module of its own. A name is then the host's, else the target's definition, else the library's or the
program's:

```
P_T  ▷  D_T  ▷  D
```

and a definition of the target's unfolds as any does. What every host lacks and several targets need is a theory they all glue, `targets/theory`: the double word, fixed limbs.

### 6.3 How much of the language

All of it. What is asked is of the names a target's definition leaves free: the language's, the target's own, or a library's, and never another target's. A target file is the
language's static level, run once, before any program: it may compute a declaration, a set from a set (`set hash(K, V) = …`), a table of names, and its value is the model T
([ADR 0220](../decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md)). So it ends, calls no host, and reads no program.

## 7. Where a target is found

### 7.2 The search path

```
T  =  L₁ ▷ L₂ ▷ … ▷ Lₖ           each Lᵢ what the folder T of path i glues to
```

`-targets a;b` is the path, nearest first, and the program's own folder is before it. So a project changes one declaration of Go's by a file in its own `go` folder, and the rest is
Go's. **A glued name is that target along the same path**, from the gluing layer on: a project's `glue go` is the whole of Go as the project has it, its backend too.

Without `-targets` the path is the compiler's `targets`; with it, `targets` is named where it is wanted.

## 8. A library with a host's own version

### 8.1 A fragment

A library's definition serves every target. Where a host has the operation, the library says so in a file of its package:

```oro
provides go io {
    use io
    use go/fmt
    pub fn print_line(s ∈ String) () { fmt.Println(s); () }
}
```

It is a module of T's, the farthest layer, so a target's own files win over it, and it calls what the target declares
([ADR 0221](../decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md)). It is read only from its package's folder, under the root that has the package
([ADR 0184](../decisions/0184-a-fragment-is-its-packages.md)); one out of place is named where its module is missed. A library's author edits no target, and a target's no library.

### 8.2 What it promises

That it computes what the library's definition does. Adding one changes what a program is compiled to, so each has a case the differential suite runs on every target.

## 9. Laws

1. **The order files are found in changes nothing**: ⊔ is commutative, associative and idempotent where it is defined.
2. **A family shares what it covers**: covering reads T only through its names.
3. **A declaration added never takes away a program**, and may change what one is compiled to (§8.2).
4. **A target's definitions add no power to staging**: they are definitions.

## 10. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| one name declared in two files of a folder, differently | *"my/host.twice is declared twice in this target"* |
| two headers of one name that disagree | *"headers disagree"* |
| a header nothing defines | *"target T requires base/os.tick, and no fragment defines it"* |
| `pub fn f` outside a module | *"`pub` marks a module's member"* |
| no backend said, and the name is none | *"does not say which backend compiles it"* |
| `glue a` where a glues the target | refused: a cycle |
| `-target nosuch` | *"no target "nosuch" on the search path"*, and where it looked |
| a construct of the language declared | refused: a target may neither decline nor declare one |
