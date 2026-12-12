# A definition

Status: built. [ADR 0051](../decisions/0051-a-definition-is-a-named-lambda.md),
[0062](../decisions/0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md),
[0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md). Rewritten in J 2026-12-12; the document in the
notation J replaced, with what each choice was weighed against, is in git, at 5982cfeb. A block marked `oro` is read, and one with an entry
point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
scale = 100

fn percent(part ∈ 0..1000, whole ∈ 1..1000) (Int) { part * scale / whole }

fn twice(f, x) { f(f(x)) }

export fn f(n ∈ 0..9) (Int) { twice(fn(x) { x * 3 }, n) + percent(n, 10) }
```

---

## 1. What a definition is

`fn f(x̄) { e }` and `c = e` say what a name **is**: f ≡ fn(x̄) { e }, c ≡ e. In type theory's words it extends the context with a definition
where a parameter extends it with an assumption:

```
Γ ::=  ·  |  Γ, x ∈ S  |  Γ, f := t
```

It is a judgement about names and not a term, so it stands at a file's or a module's top and never inside an expression. A name inside one
is a binding's ([binding.md](binding.md)), and a function inside one a λ bound to a name.

## 2. What it means: definitional equality

`f ≡ t` holds by computation, and using it is δ: the name is its definition wherever it is used. Nothing is called. Staging
([eval.md](eval.md)) evaluates the definition at each use, with what that use gives it, so `twice` above leaves `3 * (3 * n)` and no function.

**A definition may become a function of the target** where the compiler finds that smaller: the same text, its calls kept
([ADR 0113](../decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md), 0214). Keeping one changes no
answer, no claim and no refusal (ADR 0102).

## 3. Abbreviation, never recursion

δ has a normal form only where no definition leads back to itself, and recursion is not in the language
([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)), so a definition needs no mark to say which it is. See §9.

## 4. The forms

```
fn f(x₁ ∈ S₁, …, xₙ ∈ Sₙ) (R) where φ ensure ψ { e }        a function, its claims optional
c = e                                                      a constant, e's value
set S = …                                                  a set
```

- **The header is a claim**, f ∈ Π(x̄ ∈ S̄) R ([claims.md](claims.md)). A parameter with no set takes what its uses ask of it; an entry point's
  each state one.
- **A constant is a value**, not a function of none: `scale`, never `scale()`.
- **A definition's parameter may be a function**, its set an arrow, `f ∈ fn(x ∈ S) (R)`, or none
  ([ADR 0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md)); it may be a set, so a
  definition is generic ([typevalues.md](typevalues.md)); and its result may be a function, applied while staging: `add(a)(b)`.
- **A λ carries the same header**: `fn(x ∈ S) (R) { e }`, its claim a definition's (ADR 0158).

## 5. Literals

| | |
|---|---|
| integers | ℤ's, of any size, in base 10 or 16: `255`, `0xFF` ([integers.md](integers.md)); another base is a function of the library's, `base` ([ADR 0188](../decisions/0188-the-numeric-sort-is-the-field-q.md)) |
| numbers | exact: `0.1` is one tenth ([numbers.md](numbers.md)) |
| strings | Σ*'s, a sequence of Unicode scalars ([string-literals.md](string-literals.md)) |
| `true`, `false` | [choice.md](choice.md) |
| a tag | a variant's, `'ok(3)` ([sums.md](sums.md)) |

**There are no symbols**, Lisp's interned names: they serve a reader and an `eval` at run time, and the language has neither.

## 6. Several at once

A block binds within a definition, and is [binding.md](binding.md)'s.

## 7. Names

A name is defined once in its module, and its module's other definitions may use it wherever they stand: the order of definitions says
nothing. A definition nobody uses is checked all the same.

## 9. A recursive definition is refused

`f` in f's own body, or around a cycle of any length, has no normal form to be. It is refused where it is loaded, naming the cycle. Iteration
is `loop` ([iteration.md](iteration.md)); a balanced recursion is a loop over its levels.

## 10. Tail calls

None: staging leaves no call to be in a tail but a kept definition's, whose callers are known. A jump is `again`.

## 11. What a name hides, and what is said of it

**A name of the language's signature is bound by nothing.** `+`, `if`, `len` are the operations J writes its constructs with, not variables,
so neither a definition nor a binder takes one ([ADR 0159](../decisions/0159-no-binder-binds-a-symbol-of-the-languages-signature.md)):
`fn(`if`) { … }` would capture every `if` in its body, and compiled once to a wrong answer.

**A binder that hides a definition, or an outer binder, is accepted and not reported.** It changes no meaning by target, what goes wrong with
it is refused where it goes wrong, and languages that warned of it have found the warning read past.

**A definition spelled like something of the target's is the program's own**
([ADR 0161](../decisions/0161-a-program-and-its-target-share-only-the-language.md)): the two meet only in the language. A target's name is
reached by its module, `go/math.Sqrt`.

## 12. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `fn f(n) { f(n) }` | *"f is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form"* |
| `even` in terms of `odd`, and `odd` of `even` | *"even, odd are mutually recursive"* |
| two definitions of `f` | *"f is defined twice"* |
| `fn len(x) { 7 }` | *"the program defines len, which is the language's own … choose another"* |
| `fn g(len ∈ 0..9) { … }` | *"a binder in g names len, which is the language's own"* |
| a name nothing defines, in a definition nothing uses | *"undefined_name is not bound — it is not a parameter, not a definition, and not a primitive on this target"* |
| `export fn g(n ∈ 0..9) { fn(x) { x + n } }` | *"a function is a value of staging, and here the program would hold one"* |
| `fn f(a, a) { … }` | *"fn binds a twice; a binder group may not repeat a name"* |
