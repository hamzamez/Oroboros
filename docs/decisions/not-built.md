# What the decisions left unbuilt, and what blocks each

Scanned 2026-11-23, over all 160 ADRs (hamza: "scan all our decisions and make a file, that list every
decision that is not built and is partially built. what are the blockers"). **Re-scanned 2026-11-24
over the specifications and the research and design notes** (hamza: "fix them now and re-scan the
specs and research notes"), after the numbers were found thin: an item recorded only in a spec, a
result or a note was outside the first scan's method, which read the ADRs' markers. §5 holds what
that found, §6 the stale lines it corrected. Each ADR was searched for
its build markers ("not built", "owed", "waits", "Built …") and every candidate read in context. The
state is cross-checked against [spec/j.md](../spec/j.md)'s status table and CLAUDE.md's plan and
"waiting on a trigger" list. The citation after each item is where the ADR says it.

**What a blocker is**, one of six kinds:

| kind | meaning |
|---|---|
| **trigger** | waits for a program that needs it ("the analysis grows only for a refusal a program names") |
| **measurement** | waits for a measurement to say it pays, or which form wins |
| **hamza** | a decision not yet taken, put to hamza |
| **dependency** | waits on another unbuilt item, named |
| **wall** | a primitive the language cannot state yet |
| **plan** | scheduled: an item of the plan in force (CLAUDE.md), its number given |

---

## 1. Not built at all

| ADR | what | blocker |
|---|---|---|
| [0024](0024-comments-are-erased.md) | documentation as a term, a form the reader keeps beside `sig` | **trigger**: "Nothing is built, because nothing consumes it" (§Decision) |
| [0081](0081-concurrency-is-typed-processes.md) | concurrency: processes as Mealy machines, crash as an effect, supervisors as handlers | **trigger**: "Nothing is built until a program asks"; §7's six questions and the surface open; measurements M2–M6 are where the build starts |
| [0136](0136-a-struct-field-is-a-value-and-its-pointer-is-the-layouts.md) | a struct's field as a value: a nested record by pointer `&f` (an inline array `f[N]` built, inlinearray-2026-11-29; the buffer field `= len(m)` built, tablefield-2026-11-24; `Option(String)` built by ADR 0164; the copy's release built, fieldfree-2026-11-25) | **plan**, item 2: built with TinyRetroPad's modules |

## 2. Partly built

### The surface's decisions (0050–0067), built with J except these

Each of these ADRs says "not built: the surface is built when it is chosen". J was chosen (ADR 0068)
and built; what remains is j.md's not-built column.

| ADR | not built | blocker |
|---|---|---|
| [0050](0050-the-abstract-syntax-fits-the-semantics.md) | the meanings ε (erasure) and 𝒪 (obligations) as homomorphisms on the trees (the trees, D and usage are built) | **dependency**: claims that carry sets (CLAUDE.md, primary documents) |
| [0053](0053-the-arrow-is-a-claim-on-a-host-parameter.md) | item 5, a function a host returns, a host type with application | **hamza** (callbacks tier 1's open questions); **trigger** |
| [0056](0056-the-surface-is-d-or-j-and-its-choice-and-iteration.md), [0162](0162-a-pattern-is-a-subset-and-the-arms-a-partition.md) | an obligation before a jump (such a last arm is written `else`); loop-arm patterns | **trigger** (j.md §2.8); loop-arm patterns are on CLAUDE.md's "deliberately not next" |
| [0057](0057-the-handled-bind-and-its-tail.md) | `try`'s handlers, `try … else` | **trigger** (j.md §2.8); "`try`'s handlers" is deliberately not next |
| [0061](0061-separation-and-replacement-by-the-binders-place.md) | replacement `set { e : x ∈ S }`; separation inside a former other than a binder's whole set; membership on a set that is not of integers (a variant's tags) | **trigger** (j.md §2.9); ADR 0084's two segments of one buffer wait on separation with `len` in its formula |
| [0062](0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md) | `spec` and `lemma` | **plan**, item 4 (ADR 0145 stages 4–6) |
| [0063](0063-a-type-is-a-static-value-and-instantiation-is-application.md), [0066](0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) | static argument inference (0063 item 7, 0066 item 2); a ⊆-binder in a program (built in a target's host declaration only) | **trigger**: "waits for a program that calls such a declaration" (0063) |
| [0066](0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) | the arrow as a binder's set, `cmp ∈ fn(a ∈ S, b ∈ S) (Int)` (item 4); `x'` in a program's `ensure` (item 7: read, then refused); a pipe | **trigger**; the arrow also blocks [0072](0072-a-declared-result-is-a-claim-decided-at-its-definition.md)'s result claim of a function-valued definition |
| [0067](0067-the-lexical-level.md) | §1.4's reservation: a word a keyword only where the grammar takes it (`spec`, `set`, `map`, `export` still accepted as names elsewhere) | **trigger** |
| [0068](0068-j-is-the-surface.md) | print_J, the lossless printer (it was the translator's and went with it) | **trigger**: a tool that rewrites source |

### The logic

| ADR | not built | blocker |
|---|---|---|
| [0049](0049-types-are-sets-and-the-logic-never-prints.md) | the algebra of sorts, past types as static values' step 1 (ADR 0063) | **trigger**: "when a program states a set it cannot write" (CLAUDE.md) |
| [0145](0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md) | stages 4–6: congruence closure and the combination (a comparator's law through a host's sort); `spec` and recursive `lemma` (L3, L4); `-checked` running a bounded ∀ as a loop (L6); a quantifier with several binders; an invariant over a buffer's elements, written in the loop, or over a cell's value. Its status line says "Not built" although stages 1–3 are | **plan**, item 4 |

### Data, storage and the memory model

| ADR | not built | blocker |
|---|---|---|
| [0021](0021-declarations-are-theories.md) | named views: instantiation along a view (C1) and views as objects (C2); the loader's program half (`const` and manifest types in a program module). Its status says "specified, not built"; theories.md says "mostly BUILT" | named views are **deliberately not next** (CLAUDE.md) |
| [0029](0029-above-the-word-one-set-on-every-representation.md) | a declared big result narrower than the program's widest is not enforced at its own bound; ℕ's sign on the unbounded rung, O(1) | **trigger**: "No program in the corpus declares two big bounds" |
| [0031](0031-a-builds-result-is-a-product.md) | Div64's quotient bound as a component fact, which would prove `decimal`'s loop terminates; the law is "built for each producer when a program needs it" | **trigger** |
| [0084](0084-an-address-is-an-integer-and-ownership-is-a-view.md) | two segments of one buffer lent at once (wc's tail by `RtlMoveMemory`); a segment moved out; a product of codecs; P4, a pointer the host keeps (the mode `kept`); P6's epoch (a view lent until a named call); shared and atomic views; page tables; uninit as a typestate (U1) | P4 and the two segments: **plan**, item 2. P6: **hamza** (the scope form, scopeforms-research). Shared/atomic: **dependency** on 0081. Page tables: an OS target. U1: **measurement** |
| [0096](0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md), [0097](0097-a-table-born-full-takes-a-region-with-no-zero-fill.md), [0100](0100-a-dead-region-serves-a-request-it-fits.md) | the rest of R1: the helpers' strings, a table inside a table, frame slots for a nested loop's first iteration, a token across a branch | **trigger** (input-driven programs on windows) or a **measurement** naming one |
| [0128](0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md) | unions and bit-fields | **trigger** |
| [0129](0129-a-struct-parameter-is-its-prototype.md) | a struct returned by value (the hidden-pointer return); struct by value on Go, the JVM and JavaScript | **trigger**: one Win32 entry point needs it; no host declaration has one |
| [0146](0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md) | GetStdHandle's two sentinels (a two-point niche); pseudo-handles (`HWND_TOPMOST`); the other results' failures (a struct's handle field built by ADR 0164 and swept, optsweep-2026-11-24) | **trigger** |
| [0165](0165-a-sum-at-a-definitions-parameter-is-reduced-away.md) | a sum at an entry point's parameter, its tag and slots curried into several parameters | **trigger**: a caller of another language that passes one |
| [0164](0164-an-option-at-a-pointer-field-is-a-niche-at-null.md) | an Option of a struct at a `const T*` argument (CreateFileA's security attributes); a brush or a system colour, `(HBRUSH)(COLOR_WINDOW + 1)`; an Option of a table field | **trigger**: a program passing one |
| [0163](0163-a-list-of-c-strings-is-a-prefix-codes-concatenation.md) | an empty literal list (`array {}`), its vacuous join not reached through the cell; a literal list folded at compile time | **trigger**: a program passing an empty list; a measurement of the encoding's loop |
| (no ADR yet) | a table of integers of any size, `Array(Int)` with elements past the word | **plan**, item 6: a research note first, then **hamza** (windows' representation) |

### Integers and representations

| ADR | not built | blocker |
|---|---|---|
| [0082](0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md) | the bitwise operations on fixed limbs; fusion past JavaScript's 32 bits; decision procedures beyond intervals (BAPA for popcount, Büchi arithmetic, 𝔽₂-linear lemmas) | **trigger**: "not built until a program asks" (item 7) |
| [0083](0083-a-representation-is-an-abstraction-function-chosen-by-place.md) | integers' four old mechanisms re-declared as (H, d) data | **trigger**: the next change to any of them, or a second string encoding |
| [0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md) | exact interiors (a term of N held exactly and rounded once); `F(p, emin, emax)` as a set; `sqrt` and fma; the directed modes; `-checked` for a rounding | **trigger**: a correctly rounded sum or dot product, an exact geometric predicate; the cost of exact interiors is a **measurement** owed (a sum 2.96× scalar) |
| [0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md), numbers.md §6.3 | the host's double as its own type, every target's float declarations and the surveys' `float64 → F64` moved to it, and its decode, letting NaN in where a program asks (Java's and JavaScript's need an option of a double); `num.of_double` | **trigger**: a program reading a host's double into N (doubles-2026-11-01) |
| [0188](0188-the-numeric-sort-is-the-field-q.md) | the sort ℚ with ÷ exact, the denominator fact, `fixed(d, R)` and `sexagesimal`, the rational of any size and its report; `float(b, …)`, decimal floats and a based literal | **plan**, its item 6's order, the specification first; the last three **trigger** |
| numbers.md §6, §7 | F32; a rounding onto F64 of a decimal; the transcendentals (refused, "not built"); `f64 → int` (integers.md §13, not declared) | **trigger** each |
| numbers.md §2, ADR 0061 | F64 and D(k, R) defined in `lib/num.oro` as sets, {m·2^(e−p+1)} and 10⁻ᵏℤ ∩ R, which needs ADR 0061's replacement (or ∃); N's subsets at the checker's boundaries (grids-2026-11-01) | **dependency** on 0061's replacement |
| printing-research §2.3, gauntlet.md | **an F64 printed on windows**: the gauntlet's program 5 does not run there; the digits are the shortest decimal that rounds back, the closest among the shortest (Steele and White 1990; Ryū, Schubfach), written once in the language; and the hosts disagree on the digits today (2e23 is `1.9999999999999998E23` on JDK 17 and ART, `2.0E23` on JDK 21; −0 is `0` in JavaScript), so one rendering on every target is owed too | **wall** on windows (CLAUDE.md, the gauntlet); printing's P3, its portable rendering library, a **hamza** decision (printing-research §5) |
| [0103](0103-an-intermediate-above-the-word-is-computed-in-the-double-word.md), [0153](0153-the-double-word-holds-a-loops-variable.md) | the same construction one width up; a π or an `if`'s result in E | **trigger** |
| [0109](0109-a-product-is-evaluation-and-interpolation-and-its-levels-are-a-tensor-power.md) | subtractive in-place Karatsuba with the threshold re-measured, the leaf as LLVM's wide product, Toom-3, a subquadratic division at a node, printing's remaining 5–6× | **measurement**: postponed, in order (CLAUDE.md, the standing measure) |
| [0113](0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md), [0155](0155-a-kept-definitions-parameter-is-no-sink.md) | a finer search when keeping refuses (one definition dropped at a time); a kept definition's parameter above the word; keeping on Go, the JVM and JavaScript | **trigger**; the other hosts **dependency**: a printer of theirs that learns functions |
| [0102](0102-factoring-never-changes-an-answer-or-a-verdict.md) | lifted preconditions (P3) | **measurement**: "built when M-S1 and M-S2 say they pay" |
| [0115](0115-a-rule-at-an-exports-boundary-is-its-extension.md) | a segment passed to a kept function (`pe`) | **trigger** |
| [0127](0127-a-scalar-in-s32-is-held-in-an-i32-where-the-triple-prefers-it.md) | K(ℕ\*)'s digits in i32 on i686 (U₃₂); a 32-bit scalar on x86-64; a table's element by its set on LLVM (i16, i32) | U₃₂: **measurement** (windows32's big-integer gap). x86-64: **trigger** (a program the gauntlet's JSON does not slow). Element width: **hamza** (a change to llvm.md §4's layout) |
| [0147](0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md) | an integer of any size at a windows export (a parameter, a result past the word) | **hamza**, 2026-11-21: "leave it this for now until there is demand" |
| [0148](0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md) | a helper's `(Int)` as the consent | **dependency**: a rung demand that prefers U |
| [0151](0151-a-representation-holds-a-value-only-where-it-computes-its-uses.md) | JavaScript's pair: short division by a constant below 2²¹, a variable shift, a build's region; E as four 32-bit digits; a residue divided by a non-power of two | **hamza**, 2026-11-21: "optimizations for another time"; the residue **trigger** |
| [0152](0152-the-one-set-is-checked-where-it-claims.md) | each claim at its own set's width, stricter than the one set | **trigger**: "kept as a candidate, owed to a program that meets it" |
| [0157](0157-a-constant-of-z-is-the-hosts-own.md) | a static numeral that leaves its function (a result the caller does not own); the decision's ends past 192 bits, so a closed term past 2¹⁹¹ is a point | **trigger**; the first a change to the frame rule |
| (no ADR) | a map read with a key of any size (finding 111) | **trigger**: a program reading a map at a key computed past the word |
| (no ADR) | `lib/num/u128.oro` in the language's own operations | **dependency**: U₆₄ ↪ ℤ, the unsigned word widened into the rung above (plan item 5) |

### Strings and text

| ADR | not built | blocker |
|---|---|---|
| [0030](0030-a-hosts-string-is-the-hosts.md) | JS and Java strings' lone surrogates read against rule 2 | **trigger**: "when a program first needs one" |
| [0091](0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md) | a C string from Win32 into a `String` (the code page's decode, partial; its bytes back to Windows built by ADR 0168, e_B); a list of C strings read back from a host; the `W` functions' UTF-16 (the list passed to C built by ADR 0163) | **trigger**: a program using Windows' text as text, an environment block or `REG_MULTI_SZ` read, a `W` function |
| [0095](0095-text-from-ascii-is-the-inclusion-and-rendering-is-integers-at-every-sort.md) | ν on ι (`nulfree(ascii(b, lo, n))` from b's elements); `big_str` of a U value past 2⁶³ on windows; the general map Scalar^[0,n) → Σ\*; one integer rendering on Go, the JVM and JavaScript | **trigger**: printing's P3 for the rendering |
| [0112](0112-os-on-windows-is-a-library-over-kernel32-and-valid-utf-8-is-recognized-by-its-monoid.md) | errors.md §4.4's `(fails (sentinel s) (error GetLastError))` | **trigger** |
| (no ADR) | refinement sorts for `strings` over V ⊂ B\* | **trigger**: a program paying for `go.text` right after a `strings` call |

### Hosts, targets and calls

| ADR | not built | blocker |
|---|---|---|
| [0038](0038-the-irs-text-is-read-not-written.md) | the IR's file self-contained, carrying a program's own `provides` fragments; a writer outside the repository | **trigger**: "waits for the first reader outside the repository" |
| [0039](0039-the-targets-are-go-windows-android-and-the-browser.md) | Android's toolkit: android-research's six decisions; the double word's carries on ART | **trigger**; ART an Android build owed (ADR 0149) |
| [0088](0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md), [0089](0089-a-realization-is-a-term-over-the-hosts-operations.md) | realizations restated for Go, JavaScript and the JVM, which "are found by spelling until each is restated"; item 8's templates: a call with two results (the overflow intrinsics), a call into ∅, pointers as values, UTF-8 validity as a claim | **trigger**: each with "a stated reason" (0089 item 8) |
| [0118](0118-a-c-calls-arguments-are-a-linear-term-over-its-parameters.md) | `store8` of a computed byte through a pointer | **trigger**: "until a program stores a computed byte through a pointer" |
| [0119](0119-a-store-owes-its-tables-domain.md) | each guard's proof: count-then-build as a builder; K(ℕ\*)'s carrier as a set | **trigger** |
| [0123](0123-a-triples-runtime-is-a-library-in-the-language.md) | `__chkstk`: a function whose frame passes a page does not link on windows without the C runtime | **wall**, to hamza (an assembly routine) |
| [0125](0125-a-dead-region-crosses-a-call-as-the-callees-token.md) | the token across a call for other shapes | **trigger**: "not built until a program pays for it" |
| [0126](0126-win32-is-by-header-and-a-c-type-name-is-its-whole-value-set.md) | the hand file's names resolved in the target against the generated | owed (§Why not) |
| [0132](0132-a-c-functions-pointer-and-count-are-one-segment.md) | a segment with no derived variant refused by a message naming the segment | **trigger**: "waits on a program whose refusal…" |
| [0133](0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md), [0143](0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) | a law a callback obeys (a comparator's strict weak order); our own higher-order definitions refusing the λ a host's `ordered` admits; a callback on another thread while the call blocks; T1-4, a buffer written in the λ; the variadic of places | the middle strength's word dissolved (ADR 0192: an enumerator's calls are its answer). Laws: **hamza** (callbacks, to discuss). Another thread: **dependency** on 0081. T1-4: **plan**, item 3. The variadic: **hamza** (sendmessage-research §6) |
| [0158](0158-a-claimed-lambda-is-a-definition-with-a-name-of-its-own.md) | a binder's own claim as part of Γ for a lifted λ; a claimed λ capturing state; a mode on an anonymous λ's parameter | **trigger**; the second **dependency**: a result claim decided on an `inout` definition's body |
| [0172](0172-a-callback-over-a-table-is-a-fold-over-a-prefix-of-it.md) | a host table parameter polymorphic in its element set: `t ∈ Array(0..15)` at forEach's `Array(Int)` is refused, a host table fixing its element representation (W5), so a program states the elements by a `where ∀`; the exact count n = len(a) of a host that traverses the whole table (the middle strength's, §3.7) | **trigger**: a program whose table set a `where` cannot state, or that needs the exact count |

### Smaller items named in a decision

| ADR | not built | blocker |
|---|---|---|
| [0037](0037-a-programs-obligations-are-in-its-residual.md) | a host function's interval `where` by the IR's intervals | **trigger**: "no program refuses for want of it" |
| [0069](0069-an-observer-at-a-host-parameter.md) | `lent`, a borrow a later call ends | **trigger**: `Peek` and `Scanner.Bytes`; borrow-research |
| [0085](0085-a-vector-is-a-representation-of-a-table-and-a-fold-vectorizes-iff-it-is-a-homomorphism.md) | items 4–6: a GPU kernel's representation, a barrier, Go's `archsimd` | **trigger** (a program that needs one, Futhark and Dex as models); the barrier **dependency** on 0081; `archsimd` **measurement** |
| [0108](0108-the-full-adder-is-the-triples-and-a-fold-over-a-split-domain-is-two-loops.md) | the split fold written by a program | **trigger** |

## 3. Status lines corrected, 2026-11-23

Twenty-one ADRs said "not built" where the thing had since been built, wholly or but for §2's items:
0018, 0020, 0021, 0047, 0050, 0052, 0054–0057, 0059, 0060, 0062–0067 and 0145 (built with J, the
surface, or by their own later steps), and 0011's and 0017's markers, which no longer described
anything. Each now carries a dated **State** line above its Context saying what is built and pointing
here for the rest.

**Closed since the scan**: ADR 0156's constant past JavaScript's word spelled as a BigInt literal,
done by ADR 0157 (`4611686018427387904n`). ADR 0110's square of an unbounded x, proven by the facts' 0 ≤ x·x; and the
IR's intervals take a square as one operand twice (square-2026-11-23).

## 4. Superseded or reversed, for completeness

0004 (by 0039); 0012's window (by 0026); 0013 (by 0020); 0060 item 2 (by 0065); 0104 (by 0106); 0129
item 2 (by 0130); 0134's B (by 0139); 0133 item 6's spelling (by 0135).

## 5. Found in the specifications and the notes (scanned 2026-11-24)

Each item is unbuilt where its document says so, read in context; an item another row covers is not
repeated. A research note's open list is the note's date's, so each item was checked against the
code or a result before it was kept.

| where | what | blocker |
|---|---|---|
| build.md (its head; §7) | the doctor: a command that says what a machine lacks for each target's build | **trigger** |
| data.md §5.4, state.md | a constructor's payload of several parts, `'point(Int, Int)` destructured as two | **trigger** |
| data.md §5.5.2 | the two-spelling type error, which needs typed variant values at a boundary | **trigger** |
| data.md §5.5.5 | the sharing corollary: two slots of one type in a sum's encoding merged | **measurement** |
| data.md §0, state.md | symbols: a label `'x` as data, a function on a static set of labels (records built, ADR 0128) | **trigger** |
| data.md §10 | the heterogeneous `array { a, b }` literal's refusal by the checker | **trigger** |
| integers.md §1a | a value held on fixed limbs taken to the word: refused by name, owed | **trigger** |
| integers.md §1b | a negative divisor of a fixed-limb value by a constant (signlimbs-2026-11-09) | **trigger** |
| ir.md §10.4 | a program's own primitive (a `provides` fragment) carried in the IR file, so the printer reads the file alone | **trigger**: no swept program has one |
| local.md §1 | a table copied in place where its source is dead when the scope begins (`thaw`; Perceus' reuse) | **measurement** |
| local.md §5 | a host's scalar cell as a stack slot on windows, where a loop passes its address | **measurement** |
| maps.md §2.1 | a header's declared `Map(K, A × B)`; a hull per component of a map's slot | **trigger**: a program the one hull refuses |
| maps.md §7.4–7.5 | a commutative fold over a map skipping the key sort; windows' keys by a counting sort, not rank | **measurement** |
| postconditions.md §3, §7 | a contract over a function, decided per instance; ⊢ e ≥ v, the small syntactic rule set "the next thing" | **trigger** |
| refinements.md §3a | an unread binder's claim whose set is no range, `s ∈ String = n`: decided by nothing | **trigger** (owed) |
| sums.md, "The unification" | `case` and `match`, two eliminators, merged | **trigger**: a parser whose state is a sum, `again` over a sum |
| tables.md §2.5 | a scope whose value is a function term (a variant or a closure carrying a buffer, R1); a tuple-valued loop or scope as an export's result | **trigger** |
| tables.md §14.3 | the growable table, a second construct beside `array {}` | **trigger**: a real program |
| target-system.md §11 (its §5.4) | the interface/implementation split of a target family | **hamza**: its trigger, "a second Windows ISA", is met by windows32; whether to build it |
| target-system.md §8, modules.md §6 | a portable library outside every target's folder | **trigger** |
| theories.md §8.3, §5.4 | `const` and manifest types in a program module; "a target-provided module may not declare a new name" | **trigger** |
| theories.md §7 | F3/F4 (`isqrt`, reserved); `length` respelled as `ensures`; facts in target layers beyond `max-len`; a proof that used one target's fact reported as not portable (§7.7; facts.md) | **trigger** each |
| theories.md §10.6 | positions on terms, owed as a decision of their own | **hamza** |
| types.md §3.1, §3.2 | a table whose first constraint is a read and second a store, solved by the store; a map's value type solved where it is read; a join of a concrete type and its interface held at the interface | **trigger** each |
| values.md §5 | a multi-result signature's types checked, not only its arity | **trigger** |
| data-structures.md D-D | a named record whose layout the target chooses, array of structs or struct of arrays (aossoa-2026-09-11) | **trigger** |
| typevars-research.md | type inference, and a program's parametric `sig` | **trigger** |
| callbacks-sketches.md | per-window state at `GWLP_USERDATA` (two windows that share none; ADR 0084 item 5); a host object holding our code (`bufio.Scanner.Split`); Win32's documentation pages kept as evidence for a callback's marker, fetched with permission | **trigger** each |
| pointers-research.md §20–22 | uninitialized memory, U1 (a region not zeroed), on a measured trigger; a typestate in the surface; a segment as a moved result, (base, offset, length) on LLVM; sums in codecs (file formats, Win32's unions) | **measurement** for U1; **trigger** the rest |
| outparams-research.md | the JVM's out-cell as a holder the escape analysis replaces | **trigger**: a JDK or Android API that needs it |
| integers-boundary-research.md §8 | `io.print_int` as `print_line(decimal(n))` timed against the direct call; an export's parameter above the word accepting the host's word | **measurement**; **hamza** |
| design-direction.md §1 | `i32`/`u8` as sugar for ranges, and wrapping operations as a type ℤ/2ⁿ | deliberately **not next** (ADR 0082: wrapping is the residue map) |
| inventory.md, j.md | `spec` and `lemma` (plan item 4, ADR 0145); §1.4's reservation of J's words; a quantifier with several binders; `print_J`, the lossless printer; static argument inference (ADR 0066 item 2) | **plan** item 4 for `spec` and `lemma`; **trigger** the rest |

## 6. Stale lines corrected, 2026-11-24

The same scan found documents saying "not built" of what has been built, each corrected with a dated
note where it stood (a research note keeps its text, its status line updated):
- **specifications**: abstract.md (ADR 0052, 0054 and records), data.md (`option`, `k > 1`, an
  applied type at a parameter, records and `with`), integers.md §11 (constant folding, ADR 0156),
  llvm.md §6b (`= len(m)`), modules.md (a target is a directory), products.md (records), state.md
  (membership as a test, callbacks during a call, `assert`), sums.md (several payload types at a
  boundary, the niche encoding), theories.md (its status line, a library file's header),
  typevalues.md (membership in a computation), inventory.md (`assert` and `invariant`);
- **research notes**: records-research (ADR 0128 built), arrow-research (ADR 0053 built at a
  host's callback), bits-research (ADR 0082 built), storeorder-research (ADR 0052 built),
  joinjump-research (ADR 0139), views-finish-research (the LLVM niche, ADR 0146),
  sets-are-claims-research §10 (E and A built), precision-by-declaration (ranges, ℤ and the rung
  built), products.md §10, integers-boundary-research §7 (ADR 0150);
- windows-target.md's "not built" row is the retired MASM target's (mastretire-2026-11-03), and the
  document already says so at its head.
