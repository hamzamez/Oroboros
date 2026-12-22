# The words audit: which words bought nothing (first pass 2026-11-19, second 2026-11-25)

2026-11-19. Plan item 6 of [assessment-2026-11-18](assessment-2026-11-18.md) §5 (hamza, 2026-11-18: "ask
what other words did we add, that didn't need to be, didn't buy us anything"). **Research: verdicts,
nothing withdrawn.** A withdrawal is a reversal ADR, and each is hamza's to decide (§4).

## 1. The method

Each word gets three questions:
- **The program**: write the smallest program that uses it, then the same program with only the
  other words. What fails, exactly?
- **ADR 0130's test**: does a program observe what the word states (meaning, in the header or the
  language), or not (representation, in the host clause or the `repr`)?
- **What it bought**: a refusal it enables, a fact it carries, a representation it chooses, each
  named with the program that needs it.

**The measurement first** (`gauntlet/surface/words.py`, §5): every keyword's uses across the
corpus's `.oro` files, with comments and string literals removed. A count describes the measurer
(CLAUDE.md), so a low count is where to look, not a verdict.

## 2. The two found before this pass

| word | what it said | what the language already had | outcome |
|---|---|---|---|
| `in`, after a struct parameter's set | `_In_`'s const T* | the call's argument term, `&x` (`ref(x)` then) | withdrawn, ADR 0130 |
| `ui(s₀, step) { … }` | the window procedure's extent | the cell's own `var` scope | never added (sketches §1.4c, ADR 0133) |

Both were representation or structure put in the language, and both came from not asking what the
language already expressed.

## 3. Verdicts

### Candidates: a word that buys nothing today

| word | uses | what it says | what fails without it | verdict |
|---|---:|---|---|---|
| `inout` vs `cell(T)` | 0 vs 4 | the same declaration twice: `x ∈ T inout` and `x ∈ cell(T)` (abstract.md's D: `D(x ∈ S inout) = (x (cell ⌜S⌝))`) | nothing: they are synonyms (fit-research's F1) | **`cell(T)` is the leak, `inout` the word** (hamza, 2026-11-19: "we use linear and not buffer()"). A set ranges over values, and a cell is a place, not a value (ADR 0049, 0084). `T` is the set and `inout` the mode, as `Array(V)` and `linear` are; `cell` and `buffer` are the core's types, D's image. The count, 4 against 0, measured the leak: the target files, and ADR 0133's `s ∈ cell(S)`, wrote the core's form. *Corrected 2026-11-19*: this pass first kept `cell(T)` for its uses |
| `jump` | 0 | `(jump "l")`, a predicate that branches instead of computing, on MASM's templates (windows-target.md) | nothing: the MASM backend is deleted (ADR 0080, mastretire-2026-11-03), and no file writes `jump`. The reader still parses it | **dead**: its backend retired |
| `underlying` | 0 | `(underlying T (int LO HI))`, a named host type over an integer set, read by the hand-declaration checker and ignored by the compiler (target-files.md §2a) | nothing today: no declaration writes it | **unused**, though its job may still be wanted (Go's `type FileMode uint32`); hamza's whether to keep it for that or drop it until a declaration needs it |
| `cdecl` | 0 | a C function's convention, after its call | nothing: the printer treats every convention but `stdcall` as C's default, so `call F cdecl` and `call F` print the same | **a synonym of its absence**. As documentation of the prototype it says what the prototype's absence of `__stdcall` says |

### Reserved for what is not built

`spec`, `lemma`, `assert` (0 uses): the logic's definitions (ADR 0062) and assertions, reserved so a
program cannot take them as names before they are built. Their reservation is decided, so the
question is not whether they buy something today.

### The header modes, where `in` was: each states a meaning

The two found before were a mode (`in`) and a construct (`ui`). So the modes get the three questions
in full.

- **`linear`** (`s ∈ Array(0..255) linear`, ReadFile's). *Without it*, the table is a value: the
  host's writes into it are writes into a copy no program can see again, so `(got, r) =
  ReadFile(h, b[lo:hi])` would read nothing into b, and every buffer the program fills by a host
  would have to be returned as a fresh table. *Observed*: yes, the program reads the bytes the host
  wrote (ADR 0070, a header is the caller's view of a borrow), and a call that lends b may not be
  reordered past a read of b. *Bought*: in-place reads into a lent buffer (`os`, `freq`, `jsonfmt`
  write through it) and R1's uniqueness. **Meaning; keep.**
- **`pure`** (on 736 host declarations). *Without it*, a host call is impure by default (ADR 0010):
  never dropped, duplicated or reordered, and its argument let-bound. A call whose value is unused
  stays, `strings.ToUpper(s)` included. *Observed*: no single answer changes, but which programs
  reduce to which residuals does. A pure call substituted into one use is work moved, never repeated
  (ADR 0071), and a pure host call may observe a live buffer (ADR 0069), which an impure one may not.
  It cannot be derived: a host's body is opaque. **Meaning (an effect bit); keep.**
- **`out`** (`fmt.Sscan(s, out Int, out go.bytestring)`). *Without it*, a cell parameter needs a
  cell in scope, `var a := 0; fmt.Sscan(s, a)`, whose set is ℤ and cannot choose what Sscan parses
  into. `out τ` is a fresh cell whose set the program chooses, and Go's `Sscan` reads τ from it.
  *Observed*: yes, τ chooses the parse. ADR 0131 removed it where the declaration already knows τ (an
  `_Out_`), which was the redundant half, and kept it where the program chooses. **Meaning; keep.**
- **`inout`**: the mode of a value-result parameter, as `linear` is of a borrow. *Without it*, the
  program writes the core's `cell(T)`, a place where J writes sets. *Observed*: yes, the value comes
  back written. **Meaning; keep, and refuse its synonym `cell(T)`** (above).

### In use, with the job each does

Each of these is written by a program or a declaration, and removing it loses the job named. ADR
0130's test is answered by where each word stands: the host clause's and the target model's words are
representation, and they stand in the host clause, the `repr` and the target files, where ADR 0130
puts representation. None is a mode or a construct that restates what another word says. That was
the shape of `in` and `ui`, and of three of the four candidates above.

| word | uses | the job | where it is needed |
|---|---:|---|---|
| `out` | 2 | a fresh cell at a host's cell parameter, its set the program's choice | `roundtrip`'s `out set { … }` and `pe`'s `out Head` at `os.ReadAt`, and the emit tests' `fmt.Sscan`; ADR 0131 kept it exactly there. (The counter's 76 are mostly a parameter named `out`.) |
| `linear` | 79 | a borrowed buffer, uniqueness the program keeps (ADR 0020, 0070) | every buffer parameter of `os`, `freq`, `jsonfmt` |
| `pure` | 736 | the effect bit β reads (ADR 0010) | every host declaration that can be dropped or reordered |
| `index` | 5 | a host array read lowered to the IR's own index, so its bounds are proven (ir/lower.go) | the JVM's and JavaScript's array reads |
| `variadic` | 26 | Go's `f(xs...)`, one declaration over a table (ADR 0046) | `fmt.Print` and its family |
| `checked` | 21 | each operation's trapping form under `-checked` (ADR 0088) | `+ − × / <<` on every target |
| `narrow` | 1 | Go's `q = q[:n]`, the host's bounds-check proof (1.96×, bce-2026-08-15) | Go's tables |
| `structural` | 6 | a kind the book's tutorial targets bind | the book's normal-form chapters |
| `comma_ok` | 1 | Go's `(v, ok)` read as an `Option` (typevalues.md §7) | `errors.AsType` |
| `success`, `relevant` | 2, 1 | a variant's roles: what `try` continues on, what must be used (ADR 0040, 0043) | `lib/result` |
| `invariant` | 1 | a loop's invariant, Hoare's rule | `lib/os/windows.oro`'s read loop |
| `as`, `with`, `mod`, `record` | 75, 11, 47, 25 | an import's alias; a record's override; the residue; a record's former | throughout |
| `where`, `ensure` | 153, 80 | a declaration's domain and postcondition, obligations and facts | throughout the targets |
| `host`, `expr`, `stmt`, `import`, `lib`, `call`, `stdcall`, `NULL` | many | the host clause: representation, where ADR 0130 puts it | every declaration |
| `repr`, `word`, `niche`, `realize`, `glue`, `triple`, `runtime`, `c`, `pack`, `size`, `len`, `read`, `write`, `include`, `data`, `fact`, `link`, `build`, `artifact`, `backend` | 1–149 | the target model's data: representations, realizations, layout, the toolchain | the target files |

**Tonight's additions are no new words.** ADR 0133's surface reuses `set Q = …` (a claim as a set's
value, ADR 0053), `repr Q c(…) stdcall` (the struct layout's form), and `cell(S)` at a definition's
parameter. Its reader forms `callback-set` and `conv` are the inventory's, not J's.

## 4. For hamza

1. **`cell(T)` in J**: refuse it at a parameter, naming `x ∈ T inout`; amend W7 so `inout` may stand
   on a program definition's parameter (ADR 0133 item 6); respell item 6, `s ∈ S inout`, and the
   uses (SetFilePointer, PrintDlgA, the tests, `wndproc-win.oro`, `cell-param`). The emitted code is
   unchanged, both spellings being one core term.
2. **`jump`**, 3. **`underlying`**, 4. **`cdecl`**: **kept for now** (hamza, 2026-11-19: "keep them
   for now").
5. **The rest of §3's table** has its job named and its place checked against ADR 0130's test. A
   word-by-word program for each of the host clause's and the model's words is not written. They are
   representation in representation's places, the class neither of the two earlier finds came from.
   It is owed only if hamza wants the pass exhaustive.

## 5. The measurement

`python gauntlet/surface/words.py .`, 2026-11-19, on commit `3ae3d996` plus
ADR 0133's work in progress. Columns are uses outside comments and strings, by area.

| word | targets | lib | examples | cases | stdlib |
|---|---:|---:|---:|---:|---:|
| `inout` | 0 | 0 | 0 | 0 | 0 |
| `jump` | 0 | 0 | 0 | 0 | 0 |
| `underlying` | 0 | 0 | 0 | 0 | 0 |
| `cdecl` | 0 | 0 | 0 | 0 | 0 |
| `spec`, `lemma`, `assert` | 0 | 0 | 0 | 0 | 0 |
| `invariant` | 0 | 1 | 0 | 0 | 0 |
| `comma_ok` | 1 | 0 | 0 | 0 | 0 |
| `relevant` | 0 | 1 | 0 | 0 | 0 |
| `success` | 0 | 1 | 0 | 1 | 0 |
| `narrow` | 1 | 0 | 0 | 0 | 2 |
| `index` | 5 | 0 | 0 | 0 | 0 |
| `structural` | 6 | 0 | 0 | 0 | 0 |
| `checked` | 21 | 0 | 0 | 0 | 0 |
| `variadic` | 26 | 0 | 0 | 0 | 0 |
| `out` (the word, and a parameter so named) | 0 | 0 | 68 | 0 | 8 |
| `linear` | 40 | 10 | 23 | 6 | 0 |
| `pure` | 724 | 12 | 0 | 0 | 0 |

## 6. The second pass, 2026-11-25: every word, by the algebra

hamza, 2026-11-25: "what other things that we added to the surface that are not necessary, make an
full audit, see what the algebra says", after `over` (ADR 0172) turned out to restate j.md §2.4's
decided arrow. **Research: verdicts, nothing withdrawn**; each withdrawal is a reversal ADR, hamza's
(§6.5).

### 6.1 The test

The first pass asked what a program loses without a word. This one asks what the word **denotes**,
and whether a term over the other words already denotes it. A word is necessary when it names an
operation, a relation or a promise with a law of its own that no such term states. It is
unnecessary when:
- **R1, a second spelling**: a form already decided states the same meaning (`over`, j.md §2.4's
  arrow);
- **R2, a special case**: its meaning is another word's restricted to a subset the facts can
  recognize, so one meaning and a realization chosen by the facts (ADR 0088, ρ);
- **R3, representation where meaning goes**: it changes no value a program observes (ADR 0130's
  test) and stands in a computation, not in the host clause, a `repr` or a target file;
- **R4, dead**: nothing writes it, or its subject is gone.

The measurement: `gauntlet/surface/words.py`'s count with the words added since the first pass
(`calls ordered ctx over cpu`) and the language's named operations a program writes, on d021c33b.

### 6.2 Unnecessary, by the test

| word | rule | what it denotes | what already denotes it | uses (files) |
|---|---|---|---|---:|
| `over a` (ADR 0172) | R1 | a callback's parameters are elements of a, and its calls at most len(a) | j.md §2.4's arrow as a binder's set in a telescope (ADR 0062 item 2, ADR 0066 item 4): `f ∈ fn(x ∈ elems(a)) () ordered calls 0..len(a)`. Missing from what is built: `elems(a)` and `calls K` with K a term over earlier binders. The ordering and pairing `over` also said no analysis reads | 6 |
| `ascii(b, lo, n)` (ADR 0095) | R2 | ι : (B₇)* ↪ Σ*, a byte table in 0..127 as text | `utf8_decode` (ADR 0112), ι_V : V ↪ Σ*. UTF-8's automaton sends every byte below 128 from the start state to itself, so its transition-monoid homomorphism φ is the identity on (B₇)*, so (B₇)* ⊆ V and ι_V restricted to it is ι. One meaning, ι_V; where the elements are proven in 0..127 the realization is the ASCII one, chosen by the facts. Missing: `utf8_valid` decided from an element set (today a literal by φ, else a guard), and `utf8_decode` on a segment | 6 |
| `set N = S`, an alias | R1 | a name for a set, unfolded where used | a value binding, `N = S`: a set is a static value (ADR 0063), bound as `cap = 65536` binds an integer. Today a definition naming a set is refused at a header (*a program cannot yet name its own set*, typevalues.md §1), and `set N = S` is a second mechanism standing in for it. Both are typevalues.md §10's step 2 | — |
| `set P(S) = …`, proposed for `Preorder` (never added) | R1 | a set taking a set | a definition over sets, `fn Preorder(S) { set { c ∈ … : φ } }` (ADR 0066), its `pub` the module rule's, so it crosses modules where `pub set` is refused. A variant, `set R(T, E) = 'ok(T) ∪ 'err(E)`, stays: it introduces tags, a former of its own | — |
| `ghost`, proposed for the merge's runs (never added) | R1 | a value only the logic reads, erased | a usage: a binder with no use in ε's image is dead after ε (abstract.md's 𝒰). No keyword needed for non-interference, which holds by construction. Missing: dead-buffer elimination (probed: an unread buffer keeps its `make` and a store per iteration on Go) | — |
| `alloc(…)` at a host's argument | R3 | a rule's table written to storage | ADR 0115's own argument: at a boundary the representation is fixed, so a rule's only meaning there is its extension. ADR 0115 applied it to an export's result, and a host's argument is the same boundary. In the interior, where materializing is a choice whose cost is the point, `alloc` stays. **Found with it**: without the `alloc`, the book's histogram is refused for a lost fact (*known: nothing*: the literal's hull does not reach the λ through the definition), a defect of its own | 14 |
| `cdecl` | R4 (first pass) | C's default convention | its absence: every convention but `stdcall` prints the same | 0 |
| `jump` | R4 (first pass) | MASM's branching predicate | nothing: MASM retired (ADR 0080) | 0 |
| ~~`underlying`~~ | — | a named host type over an integer set, read by the declaration checker | **in use, corrected 2026-11-25 (ADR 0174)**: the Go survey generator writes it into its declarations, and the checker's fourth justified difference reads it; this count read `.oro` files only, and a word's uses include generated text | 0 in `.oro` |

### 6.3 Necessary, and named for a law

| word | what it denotes, and why no term over the others does |
|---|---|
| `ordered` | the host's activations are one sequence, its answer or what its documentation fixes (ADR 0192): a promise about the host, unobservable from its type (Theorem D needs it for an effect) |
| `calls K` | the number of activations, a usage grade in 𝕌; the promise the B bound and `calls 0..1`'s effect rest on. Incomplete, not redundant: K should be a term over earlier binders (`over`'s other half) |
| `ctx` | the C context word, `ctx(f)` among a C call's arguments: representation in the host clause, where ADR 0130 puts it |
| `niche`, `NULL`, `niche -1` | the host's failure value inside its own type, the retraction r : P → Option(K): representation in the host clause |
| `nulfree` (and `nonempty`, withdrawn 2026-11-30: `s != ""`, ADR 0191 item 6) | the kernels of two homomorphisms Σ* → (𝔹, ∨): strings have no length in the core (length means three things, strings.md §2), so neither is `len(s) > 0`; each is the portable statement of its predicate |
| `string_of` | the free monoid's generator, a scalar to a one-scalar string; not a rendering |
| `decimal` | ℤ's rendering, the one (ADR 0147) |
| `utf8_decode`, `utf8_valid` | ι_V and V's predicate, V = φ⁻¹(F): the inclusion bytes have into text, and its domain |
| `ignore` | !_A : A → 1, the discard a relevant type's weakening needs (ADR 0043) |
| `zero(T)` | a set's chosen element, a function over sets (data.md §4.6), as Q3's `Preorder(S)` is |
| `record`, `with`, `.l` | the product's former, the lens's put, its get (ADR 0128): `r with { l : e }` is a term over the former and the projections, but a path's override is the lens law's, decided whole |
| `mod` | the residue map ℤ → ℤ/2ⁿ (ADR 0082), not `%`'s truncated remainder |
| `inf`, `sup` | a range's ends, functions over sets: generic code over a range parameter needs them |
| `invariant`, `assert`, `where`, `ensure` | Hoare's rule, a sequent, a definition's domain and postcondition |
| `linear`, `inout`, `out`, `pure` | the first pass's verdicts (§3), unchanged |
| the host clause's and the model's words | representation in representation's places (§3), unchanged |

### 6.4 Overlaps the algebra notices, below a verdict

- **`axiom` and `fact` are named the other way round.** `axiom T ⊆ I` is `implements`, a view the
  compiler **checks** (theories.md §6.1, V1–V2); `fact max_len …` is an axiom schema it **assumes**,
  believed with its evidence (§7). In logic an axiom is assumed. And `T ⊆ I` is itself a formula,
  ∀ x ∈ T : x ∈ I, so one word for an assumed formula and one for a checked one would do.
- **`include` and `glue` are one operation at two levels.** A companion's `include` and a target's
  `glue` are each the colimit of theories agreeing on their shared symbols (theories.md §6.2,
  target-system.md §2.1).
- **`structural`, `loop2`, `iterate`**: the retired portable layer's, alive in the book's tutorial
  targets and `blas.oro` (`loop2` "kept for old benchmarks", one use).

### 6.5 For hamza

1. **`over`**: a reversal ADR to j.md §2.4's arrow, with `elems(a)` and `calls K` over a term built;
   the analysis it fed unchanged. *Built 2026-11-25 (ADR 0175)*.
2. **`ascii`**: folded into `utf8_decode`, once `utf8_valid` is decided from an element set (φ is the
   identity on (B₇)*), the ASCII realization chosen by the facts. *Half built 2026-11-25*
   ([asciiv](../gauntlet/results/asciiv-2026-11-25.md)): `utf8_valid` is decided from an element
   set, so `utf8_decode` takes every table `ascii` did. The word stays until two more are built: a
   host's table parameter taking a narrower element set (`b ∈ Array(0..127)` at `utf8_decode`'s
   `Array(0..255)`, refused by the type checker today), and a segment handed to a pure host as a view
   (ADR 0074 at a host), without which `utf8_decode(b[lo:hi])` copies where `ascii(b, lo, n)` does not,
   windows' `print_int` among its callers.
3. **`set N = S` and the parameterized sets**: one mechanism, a definition over sets, with
   typevalues.md §10's step 2; the variant former kept. *Decided 2026-11-25*: step 2 is the algebra of
   sorts, a primary document's next item, which takes its research note first; `set` stays until it.
4. **No `ghost`**: ε and dead-buffer elimination, with a note naming what was erased. *Decided
   2026-11-25*: no keyword; dead-buffer elimination, a new IR transformation (`deadBuild` decides the
   buffer dead today only to release it, W11), is built with its first program, the merge's run
   table (sorted-research §5 (a)), as the plan's rule for IR passes asks.
5. **`alloc` at a host's argument**: ADR 0115 extended to that boundary; the lost hull fixed first.
   *Built 2026-11-25 (ADR 0176)*.
6. **`cdecl`, `jump`, `underlying`**: still unused; withdraw, or keep as on 2026-11-19. *Built
   2026-11-25 (ADR 0174)*: `cdecl` and `jump` withdrawn, `underlying` found in use and kept.
7. **`axiom`/`fact`, `include`/`glue`, the retired layer**: noted; no program pays for them.

## 7. The third pass, 2026-12-22: what is sugar for something more general

hamza, 2026-12-22: "what else is there that is not needed or is/should be sugar for something more general, built or unbuilt or in the literature?", after `concurrent` and `shared` turned out to need no word (ADR 0267). §6.1's test, with every pair written both ways and compiled. **§7.1 decided by hamza the same day** ([ADR 0268](decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md)); nothing withdrawn yet.

### 7.1 A word that can go

| word | what it is | what was run, and what is missing |
|---|---|---|
| `spec`, `lemma` | a pure `fn` the logic reads, and one whose result is `()` | a claim over `fn dbl` and `fn sorted` (a ∀ inside) is decided as over a `spec`, a false one refused; `fn sq(…) () where … ensure …`, called, proves what the lemma does and prints nothing. `spec` is the weaker: it may not answer a `Bool`. **Missing**: recursion, which the two may have and a `fn` may not (ADR 0014). It is safe where nothing that runs calls it, which a usage of 0 says; and a lemma nobody uses is proven. Dafny's lemma is a ghost method; Liquid Haskell has the program's own functions as specifications and a proof as a function into the unit (Vazou et al. 2018). A host's `spec` with no body is a header with none |
| `linear` | `inout` of a table | six programs, three with each word, a cell stepped, an element stored, a whole table replaced: the same answers, and the same Go. ADR 0191 kept the two because one word could not say which resource is meant; at a program's own definition the compiler does not ask, and what the body does says it. **Missing**: at a host, `[]T` against `*[]T`, which is representation and belongs to the host clause |
| `kept` | nothing said of `f'` | ADR 0191: `kept` is a view given and not returned, and ADR 0261 makes what is unsaid the top, written and kept. A function's parameter is the one place where the unsaid is the bottom: `kept` forgotten is a wrong program, which the tooling catches on Go alone. By the rule the declarations that say nothing today, 100 by a script's count, where the call is over before it returns, say `ensure f' ↦ _`, and the word goes |
| `include I` in a companion | `axiom T ⊆ I`, and I's names on T | theories.md §6.2: "it says ⊆ of each". T ⊆ I gives T every operation of I, so the names follow from the axiom |
| `fact` | `axiom ∀ a ∈ Array(A) : len(a) <= N` | §6.4 noted it: one word for what is assumed. An inclusion is itself a ∀ |
| `structural`, `loop2`, `store` | the retired layer, and a spelling of `b[i] := v` | dead but for the tutorial targets and `blas` |

### 7.2 Sugar worth its place

`case`, `try`, `expect` and `!=` are defined by others already and read better. So are `a << k`, a·2ᵏ, `a >> k`, ⌊a / 2ᵏ⌋, and `pure`, whose row ADR 0261 gives. `alloc(t)` is `{ var b := t; b }`, and stays: it is the program's consent to memory (ADR 0115), and prints the better loop.
**But a word should not be the only way to the good code**: `a * 2^k` prints a loop of squarings where `a << k` prints a shift. The realization is the facts' to choose (ADR 0088).

### 7.3 Words that go when something is built

| | goes with |
|---|---|
| `ascii`, `nulfree`, `utf8_valid` | strings as tables under `++` (ADR 0190 item 3): each is a ∀ over the text, or a set of strings. `utf8_decode(b[0:n])` copies today where `ascii(b, 0, n)` does not |
| `comma_ok`, `throws`, `niche` | one retraction from what the host answers to `Option` or `Result`; `comma_ok` waits for a claim under a condition (ADR 0191) |
| `set N = S` | a set as a value (§6.5 item 3) |
| `repr shift N by …` | `realize`, whose later operations are chosen by the facts |

### 7.4 One thing missing under several lines

`window` and `console` (ADR 0264), a step that may not wait and a program whose order cannot matter (ADR 0267), and `pure` itself each ask **what a call may do**, and each would walk the calls on its own. It is one computation: a set of effects for each host operation, joined over the calls, a graded monad's (Katsumata 2014). Two readers are built and two decided, so it is designed once before the third: [effects-research](effects-research.md). No program writes it.

### 7.5 Found with it

- A definition with a ∀, used by an `if`, is refused as *"#forall is not bound"*, a name no program writes.
