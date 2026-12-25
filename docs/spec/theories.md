# Theories: declarations, modules, models and views

Status: built, but for what §11 names ([ADR 0021](../decisions/0021-declarations-are-theories.md), [0025](../decisions/0025-a-module-path-is-the-hosts.md),
[0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md),
[0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md), [0166](../decisions/0166-a-block-in-a-library-file-is-its-child.md),
[0218](../decisions/0218-a-bare-name-two-scopes-give-is-refused-where-it-is-written.md),
[0220](../decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md)). What a declaration means and how declarations come together. Modules as a program uses
them are [modules.md](modules.md)'s, a target's composition [target-system.md](target-system.md)'s, its file [target-files.md](target-files.md)'s. Rewritten in J 2026-12-12, section
numbers kept; the document in the notation J replaced is in git, at 5982cfeb. A block marked `oro` is read by `TestTheSpecificationsBlocksAreJ`.

---

## 1. Declarations

### 1.1 What one is

```
x : A  [= t]  [↦ ρ]
```

| part | is | in J |
|---|---|---|
| x | a name, its module's before it | `go/encoding/hex.Encode` |
| A | what it is an element of | a header, `fn f(a ∈ S) (R) where φ ensure ψ`; a set |
| t | what it equals, which staging may use | a body, `{ e }`; `= e` |
| ρ | how a host does it | `{ host expr "…" }`, `= host "…"` |

### 1.2 Three levels

| x is | declared by |
|---|---|
| a set, or a function from sets to sets | `set S = …`, `set F(T) = …`, `set W = host "…"` |
| an operation or a value | `fn f(…) (R) { … }`, `c = e`, a variant's tags |
| a fact | `axiom S ⊆ T`, `axiom ∀ x ∈ S : φ`, and the `where` and `ensure` of a header |

### 1.3 One order

The declarations of a program can be put in an order where each names only what is before it. That refuses a set defined by itself and a function that reaches itself
([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)) by one rule.

## 2. Four cases, and which is used

| | no host form on T | a host form on T |
|---|---|---|
| **no body** | missing: an error where a program needs it | the host's: staging stops at it |
| **a body** | the program's or a library's: staging unfolds it | the host's, where both are: the body is what it must compute |

### 2.2 The host's wins

A declaration with a host form on the target is not unfolded, whatever its level: a host's set is known by its name, and a constant is written by its name and known by its value (§8.3).

### 2.3 Missing

Asked of what a program needs after staging, and said by name.

## 3. Modules

### 3.1 A file is a module

A library file's module is its path under the library, `lib/text/regex.oro` is `text/regex`, and it says nothing of it. The file a program is built from is the root, whose names have no module. A
target's file says the modules it declares, `module go/strings { … }`, since it may declare several.

### 3.2 A module in a module

`module X { … }` in the module P is P/X. A module's names are one space: a set and a value of one name are refused; its tags, quoted, and its inner modules, reached by a path, are apart.

### 3.3 A companion

A module with the name of a set of its parent holds that set's operations, its first parameter of the set:

```oro
module go/strings {
    pub set Reader = host "*strings.Reader"
    module Reader {
        pub fn Len(self ∈ Reader) (0..2^63-1) { host expr "${self}.Len()" }
    }
}
```

`use go/strings/Reader as r` and `r.Len(x)` is Go's `x.Len()`.

**A file of such modules side by side is read module by module** (`emit/loadpart.go`): a standard of the web is one file, `module browser/Node { … }` after `module browser/Attr { … }`, each said by its whole path, and a program loads
those it mentions, those above them by an axiom, and those they are inside of. So a target may hold thousands and a small page still compiles in 0.4 s.

### 3.4 Names

- **A name with a module** is an alias of a `use` and a member, `strings.ToUpper`, or a path written out, `` `go/strings`.ToUpper ``.
- **A target module's `use` is read in the module and in those inside it**, for a set, a function and a claim alike: `use p as a` says that a is p, and what a module says is said inside it. It is not read outside.
  An alias two scopes of a chain give, as two paths, is refused where it is written, the rule of a bare name (below).
- **A bare name** is looked for in its module, then in each enclosing one, then in the language. Enclosing is of paths: in `go/strconv/NumError` a bare `NumError` is `go/strconv.NumError`, whether the module
  was written inside the other or alone.
- **A target's names are looked for once everything is glued**, so a set declared in one file is found from another, and by one rule wherever they stand: a declaration's set, a range's end, a claim, a definition's body.
- **A bare name two of a target's scopes give, as two symbols, is refused where it is written** (ADR 0218), naming both: a declaration added to one file never changes what another's bare name means. In a
  program's module the nearest wins, one file being one reader's.

### 3.5 What is left of it

One space of names, each with its path. Staging knows nothing of modules ([ADR 0011](../decisions/0011-modules-add-nothing-to-the-reducer.md)).

## 4. Coming together

| | between | law |
|---|---|---|
| glue ⊔ | the files of one layer | commutative, associative; defined where they agree, and one name written twice is refused even where they do |
| override ▷ | layers, nearest first | associative; the nearer wins |
| restriction | a module and who uses it | its `pub` names, and no more |

## 5. A target is a model

### 5.1 What it is

A backend, and for what the theories leave open, how its host does it. Its file is the language's static level, run once before any program, and the model is its value
([target-system.md](target-system.md) §1, §6.3).

### 5.2 `host`

The one form that holds a host's text, `${x}` a parameter's place in it:

```oro
module go/strings {
    pub set Builder = host "*strings.Builder"
    pub fn ToUpper(s ∈ String) (String) pure { host expr "strings.ToUpper(${s})" import "strings" }
}
```

`expr` gives a value, `stmt` none, `call` a C function's call ([llvm.md](llvm.md) §6). Its target is the file's, or the `provides` it stands in, and is not written in it; a file with no `host` says nothing of any
host, and a program has none.

### 5.3 The language

What every module has and no module defines: its constructs, its operators, its sets' formers. A target says how it computes the operators (`realize`) and how it spells the sets; it adds no word and declines none.

### 5.4 `provides`

`provides go io { … }` in a library's folder is the module `io` on Go ([target-system.md](target-system.md) §8): the target's declarations, or definitions over them.

### 5.5 How the language's sets are held

| | |
|---|---|
| `repr -2^63..2^63-1 word` | the machine's word |
| `repr 0..255 host "byte"` | a host's narrower integer, in a table |
| `repr big host` | integers of any size are the host's |
| `repr error niche host expr "%s == nil"` | a value that stands for none |
| `axiom ∀ a ∈ Array(A) : len(a) <= 2^31-1` | a length's bound |

A set with a name for its definition, `set int32 = -2^31..2^31-1`, is that set wherever it is read.

### 5.6 Spelling the formers

`set Array(A) = host "[]${A}"`, `set Map(K, V) = host "map[${K}]${V}"`, `set cell(A) = host "*${A}"`. A target whose host writes no types, the browser, spells none.

### 5.7 Where a host wants an object

`repr ref(Int) host "Long"`: on the JVM a map's value is an object, and an integer there is a `Long`. `ref(T)` names those positions and is no set.

### 5.8 A map where the host has none

The LLVM layer's is a table of cells, each of the map's operations a term over it: `realize insert = lang.map_put` ([ADR 0120](../decisions/0120-a-map-on-the-llvm-layer-is-realized-after-the-decision.md)).

### 5.9 `repr narrow`

How Go is told a table's length before a loop, so that it drops its own checks.

### 5.10 A segment at a host that writes it

A host that writes what it is lent, `fn F(…, b ∈ Array(S) inout, …)` with no `b'` among its results, writes b's own
storage (ADR 0070), so F(b[lo:hi]) has a meaning on every host: **F|ᵢ, F over (b, lo, hi) in b's place**, with
0 ≤ lo ≤ hi ≤ len b its `where`, every claim of F's read over the segment (b(e) as b(lo + e), len b as hi − lo, the
primed b' likewise), and what is outside the segment as it was (ADR 0074, 0132). What a host needs beside is how its
segment is written, and there are two ways to state it:

- **the target's**, where the host has a value for a part of a table that is the part's own storage:

  ```oro
  repr segment host "${b}[${lo}:${hi}:${hi}]"                // Go: a slice, no room past its end
  repr segment(narrow) host "${b}.subarray(${lo}, ${hi})"    // JavaScript: a typed array's view, and no other table's
  ```

  Every such declaration's F|ᵢ is derived, its template F's with the segment in each hole of b. `repr segment(read)`
  is the same of a host that only reads, where its text is another: Go's `${b}[${lo}:${hi}]`;
- **the declaration's**, where the host has none, as the JVM, whose `byte[]` has no part:

  ```
  host expr "read(${b})" segment "read(${b}, (int) (${b.lo}), (int) (${b.hi} - ${b.lo}))"
  ```

  `segment` is the call over a segment of the one parameter whose ends it names.

**A host that only reads b** has F|ᵢ too, where it is done with b when it returns: an observer (ADR 0069), or one that
says it gives the view back, `ensure x' ↦ _` (ADR 0191). Its argument is then the host's part and no copy. One whose
result may be a part of what it read (`bytes.TrimSpace`) is given the segment's extension (ADR 0176), so what it answered
is read after a store as it was.

C's is derived from its prototype (llvm.md §6a). A declaration with neither refuses a segment where the program writes
it, as does one that hands back storage of its own (an append): a copy would lose what the call writes.

**A segment at a definition** is the definition restricted, f|ᵢ = λ(…, p, lo, hi, …). f's body with p[lo:hi] for p: a
store p[e] := v is p[lo + e] := v on 0 ≤ e < hi − lo, a call p is handed to is restricted again, and a segment of it
composes, (p[lo:hi])[l:h] = p[lo + l:lo + h]. f's premises are owed at the call, of the segment, with p's set owed of
the buffer it is of; its claims are decided once, at f, and its `ensure` of b' is the caller's of the segment after.

## 6. Views

### 6.1 `axiom S ⊆ T`

Every value of S is one of T's, and is given where T is wanted as it is, the host making whatever change it makes:

```oro
module go/io {
    pub set Writer = host "io.Writer"
}

axiom `go/strings`.Builder ⊆ `go/io`.Writer
```

Checked against the host by the tooling, for Go by a conversion the compiler of Go must accept.

### 6.2 What an axiom gives

`axiom ReadWriter ⊆ Reader ∩ Writer` gives the companion of `ReadWriter` the operations of each above it, their first parameter this set's: what may be asked of every element of a set may be asked of every element of a part of it. An operation the companion declares itself is its own (ADR 0268).

### 6.3 Not here

A view with a name, chosen where a module is used.

## 7. Facts

What is assumed and not proven is written where the thing is declared: a host operation's `ensure`, with its evidence in the tooling, an `axiom`. What is true of the language's own operations is the
compiler's to know, by its procedures ([claims.md](claims.md)), and no file states it.

### 7.5 Where one holds

A host's `ensure` is known after the call, and of a call whose `where` was proven. A fact of a target holds on that target, and a proof that used it is that target's.

### 7.9 A pure operation in a formula

`len(hex.EncodeToString(src)) == 2 * len(src)`: a pure host operation applied to its arguments is a term, and two calls of equal arguments are equal.

### 7.11 Facts of every element

`∀ k ∈ 0..len(t)-1 : φ(t[k])`, stated by a header and derived through a buffer's stores and a loop ([claims.md](claims.md) §6).

## 8. The forms

[j.md](j.md) §2 has the grammar.

### 8.3 A constant of the host's

```oro
module go/unicode/utf8 {
    pub MaxRune ∈ set { 1114111 } = host "utf8.MaxRune" import "unicode/utf8"
}
```

Its set has one element, so its value is known: it is written `utf8.MaxRune` in what is emitted, is 1114111 to every proof, and may end a range, `0..MaxRune`. An integer's alone is declared so; another is an operation of no
arguments.

### 8.4 One name, one declaration

No form is an abbreviation of another left for the reader to choose.

## 10. What a message says

### 10.1 Rules

1. **Nothing is dropped in silence**: a declaration that breaks a rule is refused, or the rule is not one.
2. **What can be decided of a declaration alone is said when it is loaded**, whatever program is built.
3. **A refusal names where**: the file, and the line of a program's; both files where two disagree.
4. **In the program's spelling**, and in J.
5. **It says what to write.**
6. **A claim that does not follow says what was known**, in the program's names.
7. **The same run prints the same text.**

### 10.2 What is not a mistake

A library's fragment for some of its names; a companion; a nearer layer that replaces a declaration; a fact no program uses.

### 10.6 Lines

A refusal in a body says its line ([lines](../../gauntlet/results/lines-2026-12-11.md)). One met in deciding a claim after staging says the claim and not the line yet.

## 11. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| a module's name that is not `pub`, from outside | *"module a defines h and does not make it `pub`"* |
| `use nosuch/mod` | *"matched no file on the search path and this target provides no module nosuch/mod either"* |
| two `use`s of one alias | *"give one of them a different alias, `use … as …`"* |
| `fn a(x) { b(x) }`, `fn b(x) { a(x) }` | *"mutually recursive, and recursion is not in the language"* |
| `set g = 0..9` and `fn g(y) { y }` | *"a name is one or the other"* |
| `fn f` twice | *"f is defined twice"* |
| `host expr "…"` in a program | *"a `host` form is how a target does an operation: it stands in a target's file or in a library's `provides`"* |
| a file of `provides` alone, built | *"is a target fragment … so there is no program here to build"* |

**Not built**: a named view (§6.3); a suggestion of the nearest name.
