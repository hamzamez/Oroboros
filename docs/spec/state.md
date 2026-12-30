# The state of the language

Read off the code, not from memory. Everything here is checkable by grep, and the words it describes
are pinned by two tests: [inventory.md](inventory.md) lists every word the compiler knows
(`TestTheInventoryIsTheWordsTheCompilerKnows`), and [j.md](j.md) §1.4 every keyword J's reader takes
(`TestJsKeywordsAreTheReadersKeywords`). Each fails when its document and the code disagree.

Rewritten 2026-10-25 in J; brought up to date 2026-11-20 (records, the bit operations, C calls, the
window procedure). The surface is J ([j.md](j.md), [ADR 0068](../decisions/0068-j-is-the-surface.md)),
and the examples here are J's. **Two levels are shown, and kept apart**: what a source file says, in J,
and the core term J's reader makes of it by D ([abstract.md](abstract.md) §8, `core/desugar.go`),
which the reducer and everything after it read. A core term is printed as an s-expression,
`(def f (fn (x) (+ x 1)))`; nothing writes one by hand but the tests of the core and the IR's text.
The version before, in the notation the J switch replaced, is in git at `1e2bdcd`.

---

## 1. The whole language

### The core's terms

**Seven term kinds.** That is the entire grammar of what reduction sees.

```
term ::= name | integer | numeral | string | true | false
       | (fn (name…) term) | (term term…)
```

- **`KBound` is not an eighth.** `core.Term` has a further kind that no source can write: a bound
  variable stored as *"the parameter of the binder N levels out"*, the locally nameless representation.
  The names in `Params` are hints, kept so emitted code reads well.
- **The names a consumer reads are apart**, by two invariants (a value of the IR is a number, and its name a hint):
  no binder's hint equals a name its body refers to past it, so opening a body by its hints captures
  nothing; and **no binder's hint equals an enclosing binder's**, whether or not its body mentions
  that variable. The second is the variable convention (Barendregt 1984, 2.1.13) along the scope
  chain, and it is what a consumer carrying a context keyed by name needs: the refinement layer's
  facts about a parameter `n` were read as facts about a loop variable `n`, and an index of 101 into
  a table of 6 was accepted on every target (bufio-2026-10-01). Sibling binders keep their names
  ([ADR 0036](../decisions/0036-a-residuals-binders-are-named-apart.md)).

### A source file

A file is a theory named by its path ([ADR 0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md),
j.md §2.1–2.2). Its declarations:

```oro
use go/os                            // an import, its alias the path's last segment
use result as r                      // or one given
module companion { … }               // a child module

cap = 4096                           // a value
fn f(x ∈ 0..255, b ∈ Array(Int) inout) (r ∈ Int) where x < len(b) ensure r >= 0 { … }
set Kind = 'not_found ∪ 'other(error) success 'not_found relevant
pub fn area(w, h) { … }              // in the interface: another module may name it
fn helper(x) { … }                   // private to this module, the default
export fn main() { … }               // an entry point
```

- **A comment is `//` to the end of the line**, and it is **gap**, not a token: the lexer erases it, so
  no pass below the reader can see one and no emitted file carries one. There are no doc comments, no
  pragmas and no block comments ([comments.md](comments.md), [ADR 0024](../decisions/0024-comments-are-erased.md)).
  The IR's text and a printed core term keep `;`.
- **`fn f(…) … { e }` is a definition**, a named λ, and its header carries its claims: each binder's
  set, a mode (`inout`, `out`), the result, `where φ` and `ensure ψ` ([def.md](def.md),
  ADR 0051, 0062). D makes two core forms of it, **`def`**, the named λ, and **`sig`**, its claim:
  `(def f (fn (x b) …))` and `(sig f ((x (int 0 255)) (b (buffer int))) int (where …) (ensures …))`.
  `def` and `sig` are the core's words, written by no source file (inventory.md §1).
- **An anonymous `fn(…) … { e }` carries the same header** (ADR 0051, 0158): D lifts a claimed λ to a
  definition of its own, `f#λN`, over its free variables ȳ bound around it, and writes
  `fn(x̄) { f#λN(ȳ, x̄) }` in its place; a yᵢ that is the enclosing definition's parameter keeps its
  set, any other claims nothing. A mode on its parameter, and a claimed λ capturing state, are refused.
- **The claims are checked** ([types.md](types.md), [refinements.md](refinements.md)):
  - a parameter's set and `where` are obligations at every call a definition is inlined into, and
    assumed only at an export's own boundary ([ADR 0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md),
    refinements.md §6b); above the word, a range is the set a sign and a bit length decide
    ([ADR 0029](../decisions/0029-above-the-word-one-set-on-every-representation.md));
  - the result's set and `ensure` are a claim decided at the definition, against the body, exported
    or not, called or not ([ADR 0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md),
    [postconditions.md](postconditions.md));
  - every name a header uses as a set must denote one ([ADR 0073](../decisions/0073-a-sets-name-denotes-a-set.md)).
- **`set S = …` with tags is a variant**, closed, finite and non-recursive, with type arguments,
  `set Result(T, E) = 'ok(T) ∪ 'err(E)` ([sums.md](sums.md), [data.md §5](data.md)). D makes the core's
  `variant`, which generates ordinary definitions: constructors and tag constants. A variant is its
  qualified declaration, and a pattern resolves in its module. `option` is one declaration, in `lang`.
- **`use`, `module`, `pub` and `export`** are resolution, not reduction ([modules.md](modules.md),
  [ADR 0011](../decisions/0011-modules-add-nothing-to-the-reducer.md)). A declaration is private to its
  module unless marked `pub`, which puts it in the interface an importer sees; `export` marks an entry
  point, the core's `(pub …)` and `(export …)`, two relations ([ADR 0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md)).
  The build's entry is `export fn main()`, taking nothing ([build.md §2](build.md)).

**A C function is declared by its prototype** in its header's module (`windows/fileapi`), and called as
C writes it, `host expr call WriteFile(h, s, len(s), &put, NULL) stdcall lib "kernel32"`: a table and
its length one segment parameter, `&r` a result, `&x` a struct's or a cell's address, a constant a
family's member. The ABI is derived from the triple, and each declaration is read against the SDK's
prototype ([llvm.md §6a](llvm.md), ADR 0094, 0118, 0126, 0129–0132, 0141). **A C struct is a record**
with its layout, `repr RECT c(left, top, right, bottom)`, derived and checked against clang
([llvm.md §6b](llvm.md), ADR 0128).

A library directory may also hold `provides TARGET PATH { … }` fragments: the target's own
declarations and definitions for that module, `D_T` ([target-system.md](target-system.md),
[theories.md §5.4](theories.md)).

### From J to the core term

**Nothing of the surface survives the reader except `case`**, and the two forms that expand into it.
J's reader builds abstract Oroboros's trees (`core/abs.go`, `core/decl.go`; [abstract.md](abstract.md),
ADR 0050), and D makes each core term below. ADR 0015's tail rule is a sort of the trees, not a walk
over terms (abstract1-2026-10-11). A target file's declaration is a definition with a host body, read
once into one node (`core/hostdecl.go`), of which the loader makes the primitive (`emit`'s `primOf`).

| J | the core term | spec |
|---|---|---|
| `fn f(x, y) { e }` | `(def f (fn (x y) e))`, and the header's claims a `sig` | [def.md §4](def.md) |
| `{ x = e; (a, b) = p; body }` | nested applications: `((fn (x) …) e)`, and `(p (fn (a b) body))` for a tuple pattern | [binding.md](binding.md), ADR 0054 |
| `{ e; body }`, a statement | `((fn (_) body) e)`, a binding whose name is discarded | [binding.md §6](binding.md), [effects.md §5](effects.md) |
| `{ var b := array { 0 : _ ∈ 0..n-1 }; b[i] := v; … }` | per binder, by its initializer: a fresh table makes a **buffer**, the core's `(build n (fn (b) …))`, its stores in program order threaded by S, the state translation (`core/place.go`, R0–R4); `map(cap)` a **map buffer**, `(build-map cap (fn (m) …))`; anything else a **cell**, translated into loop variables after `case` expands, so nothing below the loader learns cells exist, each elimination it assumes marked `((#elim op) λ)` and decided on op's normal form | [local.md](local.md), [ADR 0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md), [ADR 0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md), [ADR 0058](../decisions/0058-a-map-buffer-is-a-state-binder-holding-a-map.md) |
| `a && b`, `a \|\| b`, `!a`, `a != b`, `case { φ -> a; else -> b }` | `if`; and `(if (not c) a b)` is built as `(if c b a)`, unless a branch is a boolean literal and the term is a connective | [booleans.md §4.2](booleans.md) |
| `(a, b)`, `()` | `(fn (k) (k a b))`, `(tuple)` | [data.md](data.md) §3 |
| `loop x = z { φ -> again(e); else -> r }` | `(loop (fn (x…) …) z…)` | [iteration.md](iteration.md), [ADR 0015](../decisions/0015-loop-and-again.md); `again` may sit under a binding ([ADR 0027](../decisions/0027-a-host-calls-continuation-is-a-tail.md)), in a `try` or `expect` success arm ([ADR 0041](../decisions/0041-a-success-arm-is-a-tail.md)), and in each arm of a `case` in a tail ([ADR 0076](../decisions/0076-a-case-in-a-tail-is-a-tail-when-its-arms-are.md)) |
| `case e { 'c(x) -> a; else -> b }` | `if` over a tag comparison, **in `Load`**, because the variant may be declared in another file | [sums.md](sums.md) |
| `try p = e { body }`, `expect p = e else why` | a `case` in `Load`, on a variant marked `success`: `try` returns every other constructor unchanged, `expect` crashes with `why` through `abandon` | [errors.md](errors.md) §5, §8 |
| `b ∈ S = e` | the binder's claim: an obligation, proven or refused, then the core's `(the S e)`, which the IR reads; on a record, one claim per component | [ADR 0069](../decisions/0069-an-observer-at-a-host-parameter.md) |
| `record { l : e }`, `r.l`, `r with { p : e }`, `zero(T)`, `p.l := e` | `(#rec "l…" e…)`, `(#get "l" r)`, `(#with "l" r e)`, the zero computed from T, the cell's `with`; erased by the lens laws as δ-rules and by currying at each binder; a record set with functions among its labels, a parameter's alone, is curried in the header (`core/packs.go`, [ADR 0298](../decisions/0298-a-record-of-functions-with-laws-is-a-parameters-set.md)) | [data.md §4](data.md), [ADR 0128](../decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md) |
| `f(x, ys...)`, `f(out S)` | `(f x (spread ys))`, `(f (out S))`, rewritten by the loader | [variadic.md](variadic.md), [local.md §6](local.md) |
| `m.k(a…) { text }`, `m.k #{ text }#`, a notation's application, k a `pub notation` of m, a module a first `use` line names; `k { text }` where the line asks for it, `use m (k)`, or the file declares it ([ADR 0258](../decisions/0258-a-notations-name-is-its-modules.md)) | `(#notation first indent (alias.k a… "text"))`, computed while compiling: staged in a region of its own and run whole by the IR's interpreter where staging does not compute it, its value static, a `Result`'s failure refused at its place, `'err((at, why))`; refused where it is not computed there (an effect, a value known only at run time). Declared `k(… w ∈ String, of)`, it is given a last argument, `(fn (#a #e) (#written … "l" l …))`, the program's expressions in the text by their places, and is staged where it stands, what in it depends on the text alone run ([ADR 0304](../decisions/0304-a-notations-text-may-hold-the-programs-expressions.md)) | [j.md §1.3, §2.7](j.md), [ADR 0251](../decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md) |

**A `loop` with no `again` is not a loop.** The name is dropped, and what remains is a β-redex
([match.md §5b](match.md), a record).

What J does not build yet (`try`'s handlers) is j.md's status
table.

### Names the language owns

These are injected into every target, and the backend implements each on each host. They are Σ_L, the
language's signature (`core.LanguageSignature`): the names J's reader and `Load`'s expansions emit bare.
The four that begin with `#` no program can write, so `concat`, `insert`, `build` and `table` are a program's to define ([ADR 0296](../decisions/0296-four-operations-give-their-names-back.md)).
**A target file declaring one is an error, and so is a module of a program defining one** (§2).

| the core's names | J writes | what | spec |
|---|---|---|---|
| `if`, `loop` | `if c { a } else { b }`, `loop`; a block is an application | control and binding | [ADR 0017](../decisions/0017-booleans-are-in-the-language.md), [binding.md](binding.md), [ADR 0015](../decisions/0015-loop-and-again.md) |
| `=` | `==` | the diagonal Δ_S of every first-order sort: ℤ and N the primitive, a product componentwise in the reducer, a sum by its tag then its payload, Bool, String, tables and maps by the host's equality where injective, `lib/eq.oro`'s term where not; a function's refused | [ADR 0186](../decisions/0186-equality-is-the-diagonal.md), [match.md](match.md) |
| `& \| ⊕ ~ << >> mod` | the same; `⊕` is `\oplus` | ℤ's 2-adic and, or, xor, not; a·2ᵏ and ⌊a/2ᵏ⌋; the Euclidean remainder. On every target, the word and above it (`ir/big.go`'s bit; K(ℕ\*)'s by De Morgan on the magnitudes); under `mod 2ⁿ` a polynomial is computed wrapping (fusion) | [integers.md §0b](integers.md), [ADR 0082](../decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md) |
| `+ - * / % < <= > >=` | the same | integer arithmetic and order, realized by each target's `realize` (the plain JVM's by spelling); `+ - *`, the order and `==` are also N's on a number of N (ℤ ≤ N), and `/` and `%` are ℤ's alone | [integers.md §0a](integers.md), [numbers.md §1](numbers.md) |
| `round`, `÷` | `round(S, e)`, `round(S, e, 'mode)`; `a ÷ b` (`\div`) | `÷` is N's own, exact (ADR 0188), its divisor proven not 0, held as two integers of any size where its denominator is data; `round` the one lossy operation: onto a decimal grid or a range, realized by integer operations on numerators (`ir/numbers.go`); onto F64, the call of a target declaration whose `ensure` states it (`ir/doubles.go`); `round(S) { … }` rounds every operation of N in its body | [numbers.md §3](numbers.md), [ADR 0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md) |
| `array`, `#table`, `len` | `array { 2, 3 }`, `array { e : k ∈ 0..n-1 }`, `len(t)` | a table's graph, its rule and its domain bound; indexing `t[i]` is APPLICATION | [tables.md](tables.md) |
| `alloc`, `#build`, `set`, `local` | `var b := …`, `b[i] := v`, `x := v` | allocation, the scoped linear buffer, and a scope of local state | [tables.md](tables.md), [local.md](local.md), [ADR 0018](../decisions/0018-immutable-values-linear-buffers.md), [ADR 0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md) |
| `map`, `build-map`, `#insert`, `keys` | `map { 1 : 10 }`, `var m := map(cap)`, `m[k] := v`, `keys(m)` | maps over `Int` keys | [maps.md](maps.md) |
| `#concat`, `string-of` | `a ++ b`, `string_of(n)` | the free monoid over scalars, and its generator | [string-operations.md](../string-operations.md) |
| `nulfree`, `ascii`, `utf8-decode`, `utf8-encode`, `utf8-valid` | the same, `_` for `-` | ¬ν, the C strings' predicate, decided on a term's structure; ι from ASCII bytes; UTF-8's isomorphism Σ* ≅ V, its decode and its encode, and V's predicate | [strings.md §9–11](strings.md), ADR 0091, 0095, 0112, 0187 |
| a host's string | `go.bytestring` | its own type, with `String` a subtype of it; it enters `String` only through d, the maximal-subpart decode (`go.text`, and the portable `os.text_of` on every host) | [ADR 0030](../decisions/0030-a-hosts-string-is-the-hosts.md), [strings.md §8](strings.md) |
| `abandon` | `expect`'s failure | crash : E → 0, a statement taking the reason; realized by each target, and impure. Its value is in 0 | [errors.md](errors.md) §8–9 |
| `the` | `b ∈ S = e` | a range ascribed to a term, erased at emission; J refuses `the` itself | [ascribe-2026-09-03](../../gauntlet/results/ascribe-2026-09-03.md) (no spec yet) |

**Indexing has no word at all.** `t[i]` is an application, because a table is a function with a known
finite domain, and a named indexing operation would be a second spelling. The bounds obligation is
generated from the form.

### The sets

- **Base sets:** `Int`, `F64`, `Bool`, `String`, a host's double a set of its own with F64 within it, read as a number by `num.of_double` (numbers.md §6.3); the core spells them `int`, `f64`, `bool`, `string`.
  **`Nat`** is ↑0, read as `0..` (ADR 0079).
- **A grid** `fixed(d, lo..hi)`, the core's `"fixed D LO HI"`: the elements of (1/d)ℤ between two
  integers, of sort N (the core's `num`), held as its numerator x·d ([numbers.md §2](numbers.md)), and
  **`D(k, lo..hi)`**, which is `fixed(10^k, lo..hi)`. A
  numeral (`0.1`, `2.50`) is exact and declared at N ([numbers.md §1](numbers.md)). F64's elements are
  held as doubles, and `set { x ∈ F64 : lo <= x && x <= hi }` is F64 ∩ [lo, hi], a set like a range,
  usable as a table's element ([numbers.md §2](numbers.md)).
- **A range** `LO..HI` is a set, the core's `(int LO HI)`. Its endpoints are compile-time expressions
  over literals, unary `-`, `+ - *` and `^`, and in a target file its constants. **An end may be omitted**:
  `lo..` is ↑lo and `..hi` is ↓hi, the core's `(int lo +inf)` and `(int -inf hi)` (ADR 0077).
- **Tables:** `Array(V)` and `Map(K, V)`.
- **A buffer parameter** is `b ∈ Array(V) inout`, the core's `(buffer V)`
  ([ADR 0020](../decisions/0020-uniqueness-on-parameters.md), [ADR 0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md));
  a buffer may not be an element type. **Handed back** at a result it is primed, `(b' ∈ Array(V))`,
  the caller's buffer written, and takes no mode (ADR 0268); `buffer(V)` there is refused ([ADR 0140](../decisions/0140-a-lent-buffer-handed-back-is-a-primed-result.md)).
  **A cell a definition writes** is the mode `x ∈ T inout`, the core's `(cell T)`, on a host's
  declaration and a program's own ([ADR 0135](../decisions/0135-a-cell-parameter-is-the-mode-inout-not-the-set-cell.md));
  `cell(T)` at a J binder is refused naming `inout`.
- **Products** `A × B` and the unit `()`; a variant applied to its arguments, `result.Result(T, E)`;
  a static parameter `E ⊆ S` in a host declaration ([ADR 0063](../decisions/0063-a-type-is-a-static-value-and-instantiation-is-application.md)).
  **A definition may be given a set**, `fn push(S, t ∈ Array(S) inout, …)`, and its header names it: it is a
  family, a member made and proven for each set it is called with (`core/family.go`, `eval/family.go`,
  [ADR 0311](../decisions/0311-a-definition-over-sets-is-a-family.md)). A set a call leaves out is the whole sort of what is given.
  It may ask `S ⊆ T` in a condition ([ADR 0314](../decisions/0314-a-condition-may-ask-what-its-set-is-a-part-of.md)), and be by the
  cases of its set, `case S { … }` (`core/setcase.go`, `eval/setcase.go`, [ADR 0317](../decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md)).
- **Records** ([data.md §4](data.md), [ADR 0128](../decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md)):
  `record { l ∈ S, … }` is a set, structural (two with the same labels and sets are one, in any
  order), and `record { l : e, … }` a value, total on its labels. `r.l` projects, `r with { l.m : e }`
  overrides along prefix-free paths, `zero(T)` is every component's zero where each has one, and
  `p.l := e` writes a cell's component in program order, and `p.t[i] := v` an entry of a table in one
  ([ADR 0310](../decisions/0310-a-table-in-a-record-is-written-where-it-lies.md)). A claim on a record is a claim on each
  component. Erased into the tuple of its components in ascending label order (`core/record.go`,
  `recerase.go`); a record goes wherever a tuple goes, and into a map's value and an export's
  parameter. `'at(a, b)` is `'at((a, b))` (ADR 0271). Not built: a table of records written as a list
  and read at an unknown index. **A set may not mention itself**, a record as a variant.

A range means three things, kept apart:
- an `Int` for typing;
- a premise for the analyses;
- a representation for storage.

The representation is chosen on the IR from the proven fact, by what the target declares, `repr LO..HI
…` below the word and `repr big …` above it ([ADR 0003](../decisions/0003-range-typed-integers.md),
[ADR 0033](../decisions/0033-an-integers-representation-is-chosen-on-the-ir.md)). **A declared set is a
claim and names no representation** ([ADR 0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md),
[integers.md §1a](integers.md)): a claim above the word is the consent to the rung above, which holds a
value exactly only where its fact leaves the word, and is the representation itself only where the claim
is the fact, an entry point's parameter or result.

### Reduction

On the core's terms. **Four rules**, two of them with two clauses, and η for products, the
extensionality law that lets β see a bound product (sumloop-2026-10-06).

| | |
|---|---|
| **β**, call-by-need | An impure argument is let-bound rather than substituted ([effects.md §4](effects.md)); a table read through a bound variable is not substituted into an impure body (§7c); a pure argument is substituted when its hole is evaluated at most once, counted in {0, 1, ω} with a loop's body and a table's rule ω, and otherwise only if it is a value, a let around a value floated out first (§7d, ADR 0071). **β-tab** is its second clause: a table or map written as a graph, applied to a literal, is looked up |
| **δ** | unfolding a definition, declining a cycle; a target's native name wins over a library's (`▷`) |
| **evaluation on literals** | `(if true a b) → a`; the language's integer operators and `=` on two integer literals, **only inside the target's word (ADR 0026), checked against int64 overflow, and never dividing by zero** ([ADR 0009](../decisions/0009-staging-preserves-results.md)). No float folds, and no primitive of a target is ever evaluated |
| **η for products** | a binding whose value has every tail an n-tuple is taken apart where it stands, `(let V (fn (r) B)) → (V (fn (c̄) B[r := (tuple c̄)]))`, so each `(r k)` is a β-redex; tails through `if`, `let`, a host call's continuation, a scope and a loop's exits, and anything else is left bound ([ADR 0041](../decisions/0041-a-success-arm-is-a-tail.md), sumloop-2026-10-06). **n = 0** is η for the terminal object, r = () for every r : 1, so a unit's binding is taken apart into no components ([errors.md §7.3](errors.md)) |
| **`ignore`** | !_A : A → 1, the language's discard, by the terminal object's universal property: `ignore(e)` is `(e (fn (x̄) (tuple)))` when e's tails are n-tuples, the unit when e is pure, and `(let e (fn (_) (tuple)))` otherwise; it never reaches a target ([errors.md §7.3](errors.md)) |
| **variadic calls**, at loading | a call of a declaration marked `variadic` is the declaration applied to the word its trailing arguments spell, `f(x, a₁, …, aₙ)` ⟶ `(f x (array a₁ … aₙ))`, and `f(x, xs...)` ⟶ `(f x xs)`; rewritten once, from the target's forms, so nothing below the loader sees one ([variadic.md](variadic.md), ADR 0046) |
| **relevance**, a side condition on β | a binder the program wrote, given a value with a relevant constructor's tuple (`#k!`) among its tails, must be used on every path of the λ as written: `if` additively, `abandon` vacuously, `again` vacuously for a variable bound outside its loop and strictly for one bound inside the iteration (abstract2-2026-10-11), a hand-off as the receiver's parameter is used. Otherwise the program is refused ([errors.md §7](errors.md), ADR 0043) |
| **commuting conversion** | push an eliminator through `if`, `let` and a multi-result host call's continuation — the n-ary let, `(((p a…) (fn (x̄) M)) k…) → ((p a…) (fn (x̄) (M k…)))` — only when every argument is pure (u128-2026-09-23). **At arity 0** it is the crash's absorption: `abandon w` is a term of the empty sum, whose eliminator is the empty copairing, and K ∘ [] = [], so a primitive's application with a crash in a strict position (an argument not a λ, an `if`'s condition) is the crash, after the impure arguments before it, kept in order ([errors.md §8](errors.md)) |

**No recursion** ([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)). A definition in
terms of itself is an error, checked per target before reduction. δ still declines to unfold a cycle,
so the reducer stays correct on a term the front end rejects. Self-application still diverges and is
guarded by fuel ([pcf.md §9](pcf.md)).

**Two parameters,** both supplied by a target:
- which names are primitive ([ADR 0002](../decisions/0002-capability-graph.md));
- which of those are pure. This defaults to *impure*, so an omission costs speed rather than
  correctness.

**Size** (2026-11-20): 21,919 lines of Go in `core/` outside its tests, 28,665 with them; 237 test
functions there, 409 in `emit/`.

### What runs after reduction

These are not language, but they decide what is legal.
- **The type checker** runs on the residual, which is monomorphic, first-order and closed
  ([types.md](types.md)).
- **Linearity** is checked on the residual (`emit.CheckLinear`, ADR 0018 and ADR 0020), after R0–R4
  on each place's scope in the reader (ADR 0052).
- **The refinement layer** discharges obligations in linear integer arithmetic by Fourier–Motzkin
  entailment, with facts instantiated from `lang` and the target
  ([refinements.md](refinements.md), [theories.md §7](theories.md)).
- **The IR** ([ir.md](ir.md), ADR 0032) decides that every integer operation stays inside its target's
  word **or the program is refused** (ADR 0019, 0026), chooses each value's representation, and proves
  termination by size-change termination, reporting the loops it cannot.

---

## 2. What a program may *not* say

- **A host body, an `axiom` and the model's data are a target file's** (j.md J5): a program writing one
  is refused by the reader. Primitives come from `targets/NAME/*.oro` and from `provides` fragments,
  and nowhere else.
- **No module defines a language name, no binder binds one, and no target file declares one** (§1's
  Σ_L), nor a program a variant colliding with `lang`'s in the main module. A binder, a λ's or a
  definition's parameter, a block's name, a `var`, a loop variable or a pattern's, is refused when
  its name is in Σ_L (ADR 0159): bv(t) ∩ Σ_L = ∅, decided on the reader's tree. A definition introduces a fresh name (a
  definitional extension); one of Σ_L's would redefine a symbol J's syntax is read as. Until
  defects-2026-10-26 it was accepted: in a nested module `fn if(c, a, b) { 7 }` captured every `if` in
  the module, and a function answered 7 whatever its argument; in the root it was ignored beside the
  target's, with a note.
- **A set has no representation** (ADR 0049): a set operator (`∈ ∉ .. ∪ ∩ ∖ × ⊆ ⊂`) in a computation or a
  claim's formula is refused saying what it is; a set stands in a binder, a binder's claim, a former or
  a `set` declaration. Membership as a test, χ_S(e), is built for a set of integers (ADR 0061,
  member-2026-11-24); on another sort it is refused saying what it is.
- **An integer operation not proven inside its target's word is a compile error on that target**
  (ADR 0026: the word is data, `repr LO..HI word`; Go also realizes 0..2^64-1 as `uint64`,
  ir/words.go). It is cleared by narrowing a range, declaring one above the word, or `-checked`.
  Portability across targets is computed and reported (`oro check -target=all`), not assumed
  ([ADR 0019](../decisions/0019-precision-by-declaration.md)).
- **A buffer is used in program order and at one place** (ADR 0052's R0–R4), and an immutable table
  may not reach a parameter lent as a place, `inout`.
- **A closure may not survive staging**, and all four backends refuse one
  ([callbacks.md](callbacks.md)), with one exception: a λ at a host struct's field whose set is a
  named callback claim, a window procedure at `WNDCLASSA.lpfnWndProc`, lifted to a function of its
  own at that convention, its state a `var` cell of the enclosing scope (ADR 0133). A callback a host
  calls only during a call is built on every target (ADR 0143).
- **`forall` is reserved** in a target file's facts: facts beyond F-B are specified and
  not built ([theories.md §7](theories.md)).

## 3. What is absent, and deliberately

| | Status |
|---|---|
| Type annotations on terms | none. A header's claims are about a definition, and a value's set is a binder's claim, `b ∈ S = e`, proven |
| Recursion and recursive data | **rejected** (ADR 0014); recursive data is a flat table plus indices |
| Unbounded iteration | **built**, `loop`/`again`; termination is a computed program property |
| Tail-call optimisation | not guaranteed, and moot |
| Escaping closures | refused, but for the window procedure (ADR 0133); the tiers are in [callbacks.md](callbacks.md) |
| Mutation | only of a state binder, `var`, in a block: a buffer, a map buffer or a cell, or of an `inout` parameter (ADR 0018, 0020, 0047, 0052). A cell is a loop variable after translation; a closure over one is refused |
| Effect types, monads | none. Purity is one declared bit per primitive ([effects.md](effects.md)) |
| General equality | **built** (ADR 0186): `==` is the diagonal of every first-order sort; tables and maps of integers, Booleans and strings; a table of tables row by row, at every depth (the book's finding 319); a function refused |
| Bitwise operators | **built** (ADR 0082): ℤ's own, the same on every target; JavaScript's 32-bit operators used only where a result is proven to fit ([integers.md §0b](integers.md)) |
| String indexing, `length` | not in the language: three hosts give three answers, and three text programs needed neither ([strings.md](strings.md)) |
| Records and `with` | **built** (ADR 0128, §1 above) |
| Symbols, views | specified ([data.md](data.md), [theories.md](theories.md)) and not built. def.md §5's refusal of *runtime* symbols stands; a tag `'x` never survives staging |
| Extensionality | none; η |

## 4. Effects

[effects.md](effects.md) was written before any code, the first time this project used that order.

> **Purity is the licence to use the structural rules.** A pure term may be copied, dropped and moved.
> An impure term is *ordered*: exactly once, where it was written.

Denying contraction, weakening and exchange to impure terms is the whole discipline. It needs no effect
types, no monads, and no linear types on values. Buffers are the one linear thing, and they are a mode
because a host call can hand one back ([host-buffers.md](../host-buffers.md), ADR 0070).

## 5. What the language has that is unusual

- **Generics with no generics.** One definition instantiates at any number of types, with no type
  parameters, no monomorphization pass and no dictionary.
- **Fusion with no fusion rules.** β and δ alone; the intermediate structure never exists.
- **The normal form is a parameter.** One source, four targets, and each target's choice of host
  construct comes from what was measured faster there.
- **Sequencing with no sequencing construct.** A statement is a β-redex whose binder is unused, and it
  works because β refuses to drop an impure argument.
- **A variant that costs nothing at either level.**
  - A tag known at compile time reduces away by β.
  - A tag decided at run time reduces to the `if` that decided it, by the commuting conversion.
- **Exhaustiveness that REMOVES a branch.** A variant is closed, so the last clause needs no test.
- **A product that is currying.** A table of tuples is flattened before the checker runs
  ([products.md](products.md)), so no backend knows products exist.
- **Proofs instead of checks.**
  - An index, an integer operation or a table's contents that the compiler proves costs nothing at
    run time.
  - One it cannot prove is a compile error, never a silent trap.

## 6. The rule this document exists to enforce

**Nothing goes into the language without a specification that says how it behaves on every target.**
String literals were added without one, and [strings.md](strings.md) is the correction.

The test for a proposed addition is not "is it useful" but:
1. What does it mean, independently of any target?
2. What does each target do with it, and do they agree?
3. If they disagree, is the disagreement observable? If so, the feature is Tier 2 and carries no
   portability claim.

The words that are not yet specified are listed in [inventory.md §6](inventory.md), and the test keeps
that list honest.
