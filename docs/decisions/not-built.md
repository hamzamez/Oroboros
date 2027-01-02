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

**Read again 2026-12-13** against the 100 notes (§7), and what was kept in CLAUDE.md alone brought here (§8 what finished steps owe, §9 what waits for a program, in its words there). Struck then, as built or withdrawn: a portable library outside the targets
(`lib/sort.oro`, ADR 0184), `case` and `match` as one (J), a growable table (growth.md §8), a refusal's line (lines-2026-12-11), a helper's `(Int)` as the consent (ADR 0150), `(fails (sentinel s) …)` (niches, ADR 0146), an unsigned word's rendering on windows
(ADR 0234).

**Asked by programs since 2026-12-12** ([notbuilt](../../gauntlet/results/notbuilt-2026-12-12.md)): each entry a program can show has one in
[gauntlet/notbuilt.txt](../../gauntlet/notbuilt.txt), with the refusal it meets, and the check says so the day one compiles. The entry is struck here then. A
new entry a program can show is written with its program.

**Read against the compiler 2026-12-23** (hamza: "update every element that is built by crossing it off or writing built next to it"). What is built is struck, with what shows it: a program compiled that day, a declaration, or its result. An entry a program can show and that is not struck is asked by
`gauntlet/notbuilt.txt`; the others that are not struck were read, and nothing found that builds them. Of the 194 entries:

| section | built | built in part | not built |
|---|---|---|---|
| 1, not built at all | 0 | 0 | 2 |
| 2, partly built decisions | 2 | 5 | 54 |
| 5, found in the specifications | 1 | 1 | 24 |
| 7, found in the notes | 4 | 3 | 26 |
| 8, owed from finished steps | 5 | 12 | 22 |
| 9, waiting for a program | 1 | 10 | 22 |
| **all** | **13** | **31** | **150** |

A dozen of §9's are §2's said again, so fewer things are left than entries.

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
| [0081](0081-concurrency-is-typed-processes.md) | concurrency: processes as Mealy machines, crash as an effect, supervisors as handlers | **built** on Go, the browser and windows, a pass on the IR ([processes.md](../spec/processes.md), ADR 0270, 0272, 0273, 0276, 0277; `examples/processes/`). Left: on windows a table of texts in a message is never given back where a choice joins one made each round with one made before the loop ([sentwords](../../gauntlet/results/sentwords-2026-12-25.md)); a message whose set is `Int` sent a number past the word, refused (is it ℤ there, as at an entry point, and held exactly at every message?); two addresses compared; a message no arm takes, said by `oro check`; a host's failure caught once a turn. **processes-scheduler**: the pass writes its positions, i\*size + k in the memory of its messages, as exact by how it is built, and its text gives no reason: 2,051 of the 4,137 ranges owed one (`mostOwed`) |

## 2. Partly built

### The surface's decisions (0050–0067), built with J except these

Each of these ADRs says "not built: the surface is built when it is chosen". J was chosen (ADR 0068)
and built; what remains is j.md's not-built column.

| ADR | not built | blocker |
|---|---|---|
| [0050](0050-the-abstract-syntax-fits-the-semantics.md) | the meanings ε (erasure) and 𝒪 (obligations) as homomorphisms on the trees (the trees, D and usage are built) | **dependency**: claims that carry sets (CLAUDE.md, primary documents) |
| [0053](0053-the-arrow-is-a-claim-on-a-host-parameter.md) | item 5, a function a host returns, a host type with application | **hamza** (callbacks tier 1's open questions); **trigger** |
| [0056](0056-the-surface-is-d-or-j-and-its-choice-and-iteration.md), [0162](0162-a-pattern-is-a-subset-and-the-arms-a-partition.md) | a last arm that jumps and whose coverage is proven there (written `else`; an `assert` before a jump is built, ADR 0236) | **trigger** (j.md §2.8) |
| [0057](0057-the-handled-bind-and-its-tail.md) | `try`'s handlers, `try … else` | **trigger** (j.md §2.8); "`try`'s handlers" is deliberately not next |
| [0061](0061-separation-and-replacement-by-the-binders-place.md) | a replacement whose values are no integers and no grid (the rest built, ADR 0229); a separation among a map's values and in a host declaration's header (inside any other former built, ADR 0228; in a variant's own constructor, ADR 0247); membership on a set that is not of integers (a variant's tags) | **trigger** (j.md §2.9) |
| [0062](0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md) | a function of the logic whose values are tables or elements of a set; mutual recursion (one of numbers built, ADR 0230, one of truths, [truthspec](../../gauntlet/results/truthspec-2026-12-29.md), and one of texts, [textspec](../../gauntlet/results/textspec-2026-12-30.md)) | the first by the library: a fold's meaning over any set |
| [0063](0063-a-type-is-a-static-value-and-instantiation-is-application.md), [0066](0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) | ~~static argument inference (0063 item 7, 0066 item 2)~~ **built** in a program's definitions ([0311](0311-a-definition-over-sets-is-a-family.md)), not in a host's; a ⊆-binder in a program (built in a target's host declaration only) | **trigger**: "waits for a program that calls such a declaration" (0063) |
| [0311](0311-a-definition-over-sets-is-a-family.md) | a set written with `×` as an argument; one proof for all sets, where a body only moves and compares, of ranges too (a set with a condition is given one, [ADR 0319](0319-a-set-given-to-a-call-may-have-a-condition.md)) | the first by a program; the second by the time it would save |
| [0066](0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) | a pipe | **trigger**; the result claim of a function-valued definition, [0072](0072-a-declared-result-is-a-claim-decided-at-its-definition.md)'s |
| [0067](0067-the-lexical-level.md) | §1.4's reservation: a word a keyword only where the grammar takes it (`spec`, `set`, `map`, `export` still accepted as names elsewhere) | **trigger** |
| [0068](0068-j-is-the-surface.md) | print_J, the lossless printer (it was the translator's and went with it) | **trigger**: a tool that rewrites source |

### The logic

| ADR | not built | blocker |
|---|---|---|
| [0049](0049-types-are-sets-and-the-logic-never-prints.md) | the algebra of sorts, past types as static values' step 1 (ADR 0063) | **trigger**: "when a program states a set it cannot write" (CLAUDE.md) |
| [0145](0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md) | ~~a quantifier with several binders, `∀ i, j ∈ S`~~ **built** ([laws](../../gauntlet/results/laws-2026-12-28.md)) | |

### Data, storage and the memory model

| ADR | not built | blocker |
|---|---|---|
| [0292](0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md) | ~~`k ↦ sound`; `implicit`~~ **built** ([views](../../gauntlet/results/views-2026-12-26.md)). COM's kinds, their call through an object's table of methods and the apartment **built** ([shortcut](../../gauntlet/results/shortcut-2026-12-26.md)), and the generator of an interface by its name, a kind that is another's too, `BSTR` and a number in a `VARIANT` ([interfaces](../../gauntlet/results/interfaces-2026-12-26.md)), and an object of the program's own ([ownobject](../../gauntlet/results/ownobject-2026-12-26.md)). Left: such an object of another interface than `ISequentialStream`, by a program; a `VARIANT` answered, or with a text or a date; a method over a floating-point number; `AddRef`; the message loop's wait ([com-research](../com-research.md) §6); a table of an `implicit` kind, refused; a table held by what a cell has, and one made in the call's own arm, kept until the program ends; a host that writes what it holds (waveIn) | com-research's order |
| [0021](0021-declarations-are-theories.md) | named views: instantiation along a view (C1) and views as objects (C2); the loader's program half (`const` and manifest types in a program module). Its status says "specified, not built"; theories.md says "mostly BUILT" | named views are **deliberately not next** (CLAUDE.md) |
| [0029](0029-above-the-word-one-set-on-every-representation.md) | a declared big result narrower than the program's widest is not enforced at its own bound; ℕ's sign on the unbounded rung, O(1) | **trigger**: "No program in the corpus declares two big bounds" |
| [0031](0031-a-builds-result-is-a-product.md) | Div64's quotient bound as a component fact, which would prove `decimal`'s loop terminates; the law is "built for each producer when a program needs it" | **trigger** |
| [0084](0084-an-address-is-an-integer-and-ownership-is-a-view.md), [0070](0070-a-header-is-the-callers-view-of-a-borrow.md) | ~~a host function that writes two tables, of one buffer or of two (a program's own definition may, 2026-12-12)~~ **built** ([0260](0260-several-buffers-are-lent-as-one-borrow.md); `net`'s ReadMsgUDP); a segment moved out; a product of codecs; P6's epoch (a view lent until a named call); shared views (~~of what a function holds~~ **built** on Go, [0267](0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md); atomic ones not); page tables; uninit as a typestate (U1) | P6: **trigger**, a clipboard reader (hamza, 2026-11-29: a formula on the declarations, ADR 0191 item 3). Shared/atomic: **dependency** on 0081. Page tables: an OS target. U1: **measurement** |
| [0096](0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md), [0097](0097-a-table-born-full-takes-a-region-with-no-zero-fill.md), [0100](0100-a-dead-region-serves-a-request-it-fits.md) | the rest of R1: frame slots for a nested loop's first iteration, a token across a branch | **trigger** (input-driven programs on windows) or a **measurement** naming one |
| [0242](0242-a-loops-numerals-go-round-with-it-on-the-llvm-layer.md), [0243](0243-a-dead-values-storage-serves-the-next-on-every-target-whose-storage-is-mutable.md) | 0242's objects going round with a loop (items 1, 2, 4; ~~a dead region taken by a callee that chooses how it allocates~~ **built**, [0255](0255-a-token-is-consumed-once-on-every-path-of-its-callee.md)); reuse on Go and the browser; Goose's construction in place through calls | **measurement**: a program that shows allocation as its gap (heapone-2026-12-16 found none at 6,000 digits of π) |
| [0128](0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md) | unions and bit-fields | **trigger** |
| [0129](0129-a-struct-parameter-is-its-prototype.md) | ~~a struct returned by value~~ **built** 2026-12-24 ([float](../../gauntlet/results/float-2026-12-24.md)), but with stdcall on i686; struct by value on Go, the JVM and JavaScript | **trigger**: no host declaration has one |
| [0146](0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md) | GetStdHandle's two sentinels (a two-point niche); pseudo-handles (`HWND_TOPMOST`); the other results' failures (a struct's handle field built by ADR 0164 and swept, optsweep-2026-11-24) | **trigger** |
| [0165](0165-a-sum-at-a-definitions-parameter-is-reduced-away.md) | a sum at an entry point's parameter, its tag and slots curried into several parameters | **trigger**: a caller of another language that passes one |
| [0164](0164-an-option-at-a-pointer-field-is-a-niche-at-null.md) | an Option of a struct at a `const T*` argument (CreateFileA's security attributes); a brush or a system colour, `(HBRUSH)(COLOR_WINDOW + 1)`; an Option of a table field | **trigger**: a program passing one |
| [0189](0189-a-table-is-represented-position-by-position.md) | on windows, a map of integers past the word as a function's parameter or result where it is not inlined (refused; asked 2026-12-23, a map's claimed result is refused in words that are not its cause, "yields Array(Int)"); a map's values held past the word is built ([mapvalues](../../gauntlet/results/mapvalues-2026-12-17.md)) | **trigger** |

### Integers and representations

| ADR | not built | blocker |
|---|---|---|
| [0082](0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md) | fusion past 64 bits on JavaScript; decision procedures beyond intervals and digits (a bit operation is its digits' and `lib/hamming` proves the distance a metric by induction, 2026-12-22; BAPA for popcount, Büchi arithmetic, 𝔽₂-linear lemmas not) | **trigger**: "not built until a program asks" (item 7) |
| [0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md) | exact interiors (a term of N held exactly and rounded once); `F(p, emin, emax)` as a set; `sqrt` and fma; the directed modes; `-checked` for a rounding | **trigger**: a correctly rounded sum or dot product, an exact geometric predicate; the cost of exact interiors is a **measurement** owed (a sum 2.96× scalar) |
| [0188](0188-the-numeric-sort-is-the-field-q.md), [0291](0291-a-format-within-f64-is-a-set-held-as-a-double.md) | ~~`float` within F64, C's in calls and in layouts~~ **built** 2026-12-24 ([float](../../gauntlet/results/float-2026-12-24.md)). A table of them given to C ~~next~~ **built** 2026-12-31 ([ctables](../../gauntlet/results/ctables-2026-12-31.md)). Not: a `float` past F64 (`fp128`, decimal); a based literal | **trigger** |
| [0080](0080-the-native-targets-print-llvm-ir.md) item 7 | ~~LLVM's floating instructions~~ **built** 2026-12-24, 127 at `double` and `float`; not at `half`, `bfloat` and `fp128`, nor the constrained intrinsics and the fast-math flags, each with its reason in `targets/llvm/floating.oro` | **trigger** |
| numbers.md §6, §7 | F32; a rounding onto F64 of a decimal; the transcendentals (refused, "not built"); `f64 → int` (integers.md §13, not declared) | **trigger** each |
| numbers.md §2, ADR 0061 | F64 defined in `lib/num.oro` as a set, {m·2^(e−p+1)}, its variable in an exponent (D(k, R) is, ADR 0229); N's subsets at the checker's boundaries (grids-2026-11-01) | **trigger** |
| [0297](0297-the-librarys-design.md) | `os.ReadFile`, `os.WriteFile`, `os.Getenv` and `os.OsError` taken out for `files` and `console.variable` (hamza, 2026-12-26): some 30 programs, the tests and the book. `text` joined to `text`, when the library leaves `next` | the plain JVM, which has no `files`, being archived |
| [0297](0297-the-librarys-design.md), [0298](0298-a-record-of-functions-with-laws-is-a-parameters-set.md) | ~~a record of functions with its laws, as a set~~ **built** 2026-12-26 ([theorysets](../../gauntlet/results/theorysets-2026-12-26.md)). ~~a function of the logic with a function among its parameters~~ **built** ([0299](0299-a-function-of-the-logic-may-take-a-function.md), [foldlaws](../../gauntlet/results/foldlaws-2026-12-26.md)). ~~a part of a record lent and written~~ **built** ([0310](0310-a-table-in-a-record-is-written-where-it-lies.md)). ~~a set as a parameter of a program's header~~ **built** ([0311](0311-a-definition-over-sets-is-a-family.md)); ~~several bodies chosen by proof~~ **built** ([0312](0312-several-bodies-are-an-if-and-the-proof-chooses.md)). Not: a body chosen by the set given, `if S ⊆ 0..255`, **for hamza** ([bodies-research](../bodies-research.md)); regular sets of strings | **next** |
| printing-research §5, ADR 0274 | **a program's other values written as text** by the library, from their sets (tuples, variants, tables); a double's is built | printing's P3: a **hamza** decision |
| [0103](0103-an-intermediate-above-the-word-is-computed-in-the-double-word.md), [0153](0153-the-double-word-holds-a-loops-variable.md) | the same construction one width up | **trigger** |
| [0109](0109-a-product-is-evaluation-and-interpolation-and-its-levels-are-a-tensor-power.md) | subtractive in-place Karatsuba with the threshold re-measured, the leaf as LLVM's wide product, Toom-3, a subquadratic division at a node, printing's remaining 5–6× | **measurement**: postponed, in order (CLAUDE.md, the standing measure) |
| [0113](0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md), [0155](0155-a-kept-definitions-parameter-is-no-sink.md) | a finer search when keeping refuses (one definition dropped at a time); a kept definition's parameter above the word; keeping on JavaScript and the JVM. On Go **measured and declined** ([gofunctions](../../gauntlet/results/gofunctions-2026-12-23.md)) | **trigger**; JavaScript **measurement** |
| [0178](0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md), golib3-refl | a generic host function with a buffer it is lent, `fn f(T ⊆ Any) { fn(s ∈ Array(T) inout, …) }`: the mode is kept by the declaration's name and place, and the call's first argument is the set; refused, in words that say a name is not bound | **trigger**: no name of Go's needs it |
| [0115](0115-a-rule-at-an-exports-boundary-is-its-extension.md) | ~~a segment passed to a kept function (`pe`)~~ | **built** ([0176](0176-a-rule-at-a-hosts-argument-is-its-extension.md)) |
| [0127](0127-a-scalar-in-s32-is-held-in-an-i32-where-the-triple-prefers-it.md) | K(ℕ\*)'s digits in i32 on i686 (U₃₂); a 32-bit scalar on x86-64 | U₃₂: **measurement** (windows32's big-integer gap). x86-64: **trigger** (a program the gauntlet's JSON does not slow). |
| [0147](0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md) | an integer of any size at a windows export (a parameter, a result past the word) | **hamza**, 2026-11-21: "leave it this for now until there is demand" |
| [0151](0151-a-representation-holds-a-value-only-where-it-computes-its-uses.md) | JavaScript's pair: short division by a constant below 2²¹, a variable shift of a value held exactly (a residue's is the theory's, [bookfaults](../../gauntlet/results/bookfaults-2026-12-15.md)), a build's region; E as four 32-bit digits; a residue divided by a non-power of two | **hamza**, 2026-11-21: "optimizations for another time"; the residue **trigger** |
| [0152](0152-the-one-set-is-checked-where-it-claims.md) | each claim at its own set's width, stricter than the one set | **trigger**: "kept as a candidate, owed to a program that meets it" |
| [0157](0157-a-constant-of-z-is-the-hosts-own.md) | a static numeral that leaves its function (a result the caller does not own); the decision's ends past 192 bits, so a closed term past 2¹⁹¹ is a point | **trigger**; the first a change to the frame rule |

### Strings and text

| ADR | not built | blocker |
|---|---|---|
| [0030](0030-a-hosts-string-is-the-hosts.md) | JS and Java strings' lone surrogates read against rule 2 | **trigger**: "when a program first needs one" |
| [0091](0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md) | a C string from Win32 into a `String` (the code page's decode, partial; its bytes back to Windows built by ADR 0168, e_B); a list of C strings read back from a host; the `W` functions' UTF-16 (the list passed to C built by ADR 0163) | **trigger**: a program using Windows' text as text, an environment block or `REG_MULTI_SZ` read, a `W` function |
| [0095](0095-text-from-ascii-is-the-inclusion-and-rendering-is-integers-at-every-sort.md) | ν on ι (`nulfree(ascii(b, lo, n))` from b's elements); the general map Scalar^[0,n) → Σ\*; one integer rendering on Go, the JVM and JavaScript | **trigger**: printing's P3 for the rendering |
| (no ADR) | refinement sorts for `strings` over V ⊂ B\* | **trigger**: a program paying for `go.text` right after a `strings` call |

### Hosts, targets and calls

| ADR | not built | blocker |
|---|---|---|
| [0038](0038-the-irs-text-is-read-not-written.md) | the IR's file self-contained, carrying a program's own `provides` fragments; a writer outside the repository | **trigger**: "waits for the first reader outside the repository" |
| [0039](0039-the-targets-are-go-windows-android-and-the-browser.md) | the double word's carries on ART | ART an Android build owed (ADR 0149) |
| [0330](0330-android-gets-class-files-from-a-printer-in-the-language.md) | the prototype's programs run by ART; the corpus run from both printers; what the last text does not say and a printer needs, the class's name, the spelling of the target's own sets and whether a call may be left out ([classfile](../../gauntlet/results/classfile-2027-01-01.md)); an object that extends a class of the host's; the first application | an emulator, for which the machine needs 4 GB free |
| [classfile](../../gauntlet/results/classfile-2027-01-01.md) | a refused claim on a record that says which field is not proven | the next program that meets it |
| [0331](0331-a-set-may-have-one-case.md) | `'add(k) = e` as a binding of a set of one case; a message of one without its constant tag | a program that reads badly, or a count that shows the tag costs |
| [com-research](../com-research.md), DirectX | ~~DXGI; Direct3D 11; Direct2D with DirectWrite and the part of WIC it names~~ **built** ([dxgi](../../gauntlet/results/dxgi-2027-01-01.md), [d3d11](../../gauntlet/results/d3d11-2027-01-01.md), [d2d](../../gauntlet/results/d2d-2027-01-01.md)), each what its program calls. Arrays of numbers inside a struct, and a matrix said two ways: **built** ([inlinearray](../../gauntlet/results/inlinearray-2027-01-01.md)). Left: a text laid out (`IDWriteTextLayout`, whose two methods of one name the table holds last first); a table of objects, or of records that hold texts; Direct3D 12, by need | by need |
| [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md), what a state keeps of an object | ~~a pattern over two values loses what its object is~~ **built** ([pairs](../../gauntlet/results/pairs-2027-01-01.md)). Left: an address locked in one message and unlocked in another, with the handle kept beside it, is refused: nothing says that two cells of a state are of one object | **trigger**: a program that keeps one |
| [0088](0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md), [0089](0089-a-realization-is-a-term-over-the-hosts-operations.md) | realizations stated for the JVM, which is to be archived (Go's and JavaScript's are); item 8's templates: ~~a call with two results (the overflow intrinsics), a call into ∅~~ **built** (`llvm.sadd.with.overflow`, `llvm.trap`), pointers as values, ~~UTF-8 validity as a claim~~ **built** (`utf8_valid` in a `where`) | **trigger**: each with "a stated reason" (0089 item 8) |
| [0118](0118-a-c-calls-arguments-are-a-linear-term-over-its-parameters.md) | `store8` of a computed byte through a pointer | **trigger**: "until a program stores a computed byte through a pointer" |
| [0119](0119-a-store-owes-its-tables-domain.md) | each guard's proof: count-then-build as a builder; K(ℕ\*)'s carrier as a set | **trigger** |
| [0125](0125-a-dead-region-crosses-a-call-as-the-callees-token.md) | the token across a call for other shapes | **trigger**: "not built until a program pays for it" |
| [0126](0126-win32-is-by-header-and-a-c-type-name-is-its-whole-value-set.md) | the hand file's names resolved in the target against the generated | owed (§Why not) |
| [0132](0132-a-c-functions-pointer-and-count-are-one-segment.md) | a segment with no derived variant refused by a message naming the segment | **trigger**: "waits on a program whose refusal…" |
| [0133](0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md), [0143](0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) | a law a **host's** callback obeys (our sort's is owed, ADR 0231); ~~a callback on another thread while the call blocks~~ **built** on Go ([0267](0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)), not on the others; the variadic of places | the middle strength's word dissolved (ADR 0192: an enumerator's calls are its answer). Laws: **hamza** (callbacks, to discuss). The variadic: **hamza** (sendmessage-research §6) |
| [0158](0158-a-claimed-lambda-is-a-definition-with-a-name-of-its-own.md) | a binder's own claim as part of Γ for a lifted λ; a claimed λ capturing state; a mode on an anonymous λ's parameter | **trigger**; the second **dependency**: a result claim decided on an `inout` definition's body |
| [0172](0172-a-callback-over-a-table-is-a-fold-over-a-prefix-of-it.md) | ~~a host table parameter polymorphic in its element set: `t ∈ Array(0..15)` at forEach's `Array(Int)` is refused, a host table fixing its element representation (W5), so a program states the elements by a `where ∀`~~ **built** (`slices.All` of an `Array(0..15)`, its λ given 0..15, asked of the compiler 2026-12-23); the exact count n = len(a) of a host that traverses the whole table (the middle strength's, §3.7) | **trigger**: a program whose table set a `where` cannot state, or that needs the exact count |

### Smaller items named in a decision

| ADR | not built | blocker |
|---|---|---|
| [0037](0037-a-programs-obligations-are-in-its-residual.md) | a host function's interval `where` by the IR's intervals | **trigger**: "no program refuses for want of it" |
| [0069](0069-an-observer-at-a-host-parameter.md) | a lent **object** a later call ends (a lent table or map is a window since ADR 0191) | **trigger**: `json.Decoder.Buffered` (a lent table is a window, `xml.CharData`'s bytes among them since [conngraph](../../gauntlet/results/conngraph-2026-12-21.md)) |
| [0191](0191-what-a-call-is-lent-is-a-formula.md) | ~~`self' == self` of a host object: a call that leaves the object it is given as it was, so that it ends no window~~ **built** (the frame rule, [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md), [frame](../../gauntlet/results/frame-2026-12-22.md), with `occur`) ([unzip](../../gauntlet/results/unzip-2026-12-20.md) copies an archive's table for want of it; measured 2026-12-20, 100,000 entries copied in less than the clock shows, where their directory is read in 8.3 ms) | **built** |
| [0085](0085-a-vector-is-a-representation-of-a-table-and-a-fold-vectorizes-iff-it-is-a-homomorphism.md) | items 4–6: a GPU kernel's representation, a barrier, Go's `archsimd` | **trigger** (a program that needs one, Futhark and Dex as models); the barrier **dependency** on 0081; `archsimd` **measurement** |
| [0316](0316-a-target-is-told-which-loops-are-folds.md) | item 2: the mark on a loop that is a fold, with its runs in any order | nothing: it is work. Needed by the first target outside with lanes or a grid |
| [0188](0188-the-numeric-sort-is-the-field-q.md) | what a call requires of a number in a grid, told in the program's numbers: `g requires x ∈ D(1, 0..1)` says what is known in hundredths ([wholefill](../../gauntlet/results/wholefill-2026-12-29.md) §4) | **work**, small |
| [0317](0317-a-definition-may-be-by-the-cases-of-its-set.md) | a module's own text given to `show` (parts-research §7); `say { … }` in the library; hashing by the parts; in `next/compare` ([comparing](../../gauntlet/results/comparing-2026-12-30.md)) an order of a variant's constructors, a table of tables sorted, and that one order after another is an order proven once and not of each record | when a program asks |
| [0321](0321-a-draft-runs-what-is-not-quickly-proven.md) | a claim run where a store comes between what it reads and where it stands is refused, as under `-checked`: it is the order of the buffer's contents that is asked, after the claim is staged, and that names no claim ([draft](../../gauntlet/results/draft-2026-12-30.md) §4); a refused draft does not say that its claim was seen to be false ([draftrests](../../gauntlet/results/draftrests-2026-12-31.md)) | **work**: the refusal said of its claim, so that a draft leaves it; a refusal that says its negation follows |
| the library's proofs carried by the compiler, so that a new `oro` does not make them again ([carriedproofs](../../gauntlet/results/carriedproofs-2026-12-30.md)) | **after** a definition decided once over every set: today at most 28% of a program's first compile after an update, and nothing after it |
| [0108](0108-the-full-adder-is-the-triples-and-a-fold-over-a-split-domain-is-two-loops.md) | a program's own loop split at its guard (a table's rule is, `ir/splitrule.go`) | **trigger** |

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
| tables.md §14.3 | a table made of `""` with no loop where the host's fresh memory is `""` already, as Go's is (the book's finding 350) | **program** |
| onekind-2026-12-23 | what a table inside a joined option holds, asked where nothing reads it | **program** |
| data.md §5.5.2 | the two-spelling type error, which needs typed variant values at a boundary | **trigger** |
| data.md §5.5.5 | the sharing corollary: two slots of one type in a sum's encoding merged | **measurement** |
| data.md §0, state.md | symbols: a label `'x` as data, a function on a static set of labels (records built, ADR 0128) | **trigger** |
| ir.md §10.4 | a program's own primitive (a `provides` fragment) carried in the IR file, so the printer reads the file alone | **trigger**: no swept program has one |
| local.md §1 | a table copied in place where its source is dead when the scope begins (`thaw`; Perceus' reuse) | **measurement** |
| local.md §5 | a host's scalar cell as a stack slot on windows, where a loop passes its address | **measurement** |
| maps.md §2.1 | a header's declared `Map(K, A × B)`, a pair written there and no record; a hull for each column of a table of records, as a map's has (mapclaim-2026-12-23) | **trigger**: a program the one hull refuses |
| maps.md §7.4–7.5 | a commutative fold over a map skipping the key sort; windows' keys by a counting sort, not rank | **measurement** |
| postconditions.md §3, §7 | ~~a contract over a function, decided per instance; ⊢ e ≥ v, the small syntactic rule set "the next thing"~~ **built** (a comparator's law at its parameter, [0181](0181-a-sort-owes-its-comparators-law-over-its-elements.md); the claims' prover in the rule set's place, `ir/prove.go`) | **trigger** |
| tables.md §2.5 | a scope whose value is a function term (a variant or a closure carrying a buffer, R1) | **trigger** |
| target-system.md §11 (its §5.4) | the interface/implementation split of a target family | **hamza**: its trigger, "a second Windows ISA", is met by windows32; whether to build it |
| theories.md §8.3, §5.4 | `const` and manifest types in a program module; "a target-provided module may not declare a new name" | **trigger** |
| theories.md §7 | F3/F4 (`isqrt`, reserved); `length` respelled as `ensures`; facts in target layers beyond `max-len`; a proof that used one target's fact reported as not portable (§7.7; facts.md) | **trigger** each |
| types.md §3.1, §3.2 | a table whose first constraint is a read and second a store, solved by the store; a map's value type solved where it is read | **trigger** each |
| values.md §5 | a multi-result signature's types checked, not only its arity | **trigger** |
| data-structures.md D-D | a named record whose layout the target chooses, array of structs or struct of arrays (aossoa-2026-09-11) | **trigger** |
| typevars-research.md | type inference, and a program's parametric `sig` | **trigger** |
| callbacks-sketches.md | per-window state at `GWLP_USERDATA` (two windows that share none; ADR 0084 item 5); a host object holding our code (~~a function the host keeps~~ **built** on Go, [gokept](../../gauntlet/results/gokept-2026-12-22.md); `bufio.Scanner.Split`'s own function not, its token may be absent); Win32's documentation pages kept as evidence for a callback's marker, fetched with permission | **trigger** each |
| pointers-research.md §20–22 | uninitialized memory, U1 (a region not zeroed), on a measured trigger; a typestate in the surface; a segment as a moved result, (base, offset, length) on LLVM; sums in codecs (file formats, Win32's unions) | **measurement** for U1; **trigger** the rest |
| outparams-research.md | the JVM's out-cell as a holder the escape analysis replaces | **trigger**: a JDK or Android API that needs it |
| integers-boundary-research.md §8 | an export's parameter above the word accepting the host's word | **hamza** |
| design-direction.md §1 | `i32`/`u8` as sugar for ranges, and wrapping operations as a type ℤ/2ⁿ | deliberately **not next** (ADR 0082: wrapping is the residue map) |
| inventory.md, j.md | §1.4's reservation of J's words; `print_J`, the lossless printer | **trigger** |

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

## 7. Found in the notes, 2026-12-13

hamza: "what else is in the research documents and not in the not built list?" The 100 notes were read again, 19 days and 200 commits after §5, by three readers, each item looked for in the code, the decisions and the results; those a small program can show were asked
of the compiler (a name in `code` is its case in `gauntlet/notbuilt.txt`). Four that the notes call missing were found to work, and nine rows above were struck or corrected.

**Correct programs refused**, which is worse than a thing not built:

| case | what | why |
|---|---|---|
| (the book's finding 222) | `CreateWindowExA` of a class that needs a parameter (`"MDICLIENT"`) is accepted with none, and crashes | **hamza**, "not now" (2026-12-01): a class that is not a kind |

**Decided and not built**:

| where | what | blocker |
|---|---|---|
| sendmessage-research §6 (ADR 0191 item 4) | a variadic of places as a mode on its list, `a ∈ Array(go.Value) inout variadic`; `cell(T)` out of the target files | none: hamza, 2026-11-29 |
| pointers-research §3.5 (ADR 0084 item 9) | what a host call does with a pointer, told to LLVM: `captures(none)`, `readonly`, `writeonly`, `initializes`, `dereferenceable` on a host's declaration | none; speed alone |
| bits-research B4, B5 (ADR 0082 items 4, 5) | `lib/bits`: the signed residue, popcount, bit length, leading and trailing zeros, rotations, byte swap | **trigger** |
| records-research §9 (ADR 0190 item 4) | a record entering Go's `any` as a Go struct | **trigger**: `json.Marshal` of a record |
| widths-research W3 (ADR 0083 item 3) | a finite set past the word in LLVM's own iN, the limbs retired there | **measurement** |

**Memory and hosts**:

| where | what | blocker |
|---|---|---|
| win32-audit A1, general-purpose §9.3 | ~~an owned thing that is no table: `FindClose(h ∈ FIND linear)`, acquire and release~~ **built** (`ensure p ↦ _`, `where p ↦ _`, [lock](../../gauntlet/results/lock-2026-12-22.md), [winpairs](../../gauntlet/results/winpairs-2026-12-22.md); `FindClose` itself is the target's own, inside its walk) | **trigger**: a search or a block held across functions |
| views-finish §4 | FINDREPLACE's view given back at FR_DIALOGTERM: a second dialog while it is lent is not refused | **trigger**; nothing checks it |
| window-research | a lent host object (`json.Decoder.Buffered`) | **trigger** |
| callbacks-buffer §8 | ~~two buffers, or a map buffer, written in one λ~~ **built** ([0260](0260-several-buffers-are-lent-as-one-borrow.md); a map buffer asked of the compiler 2026-12-23) | **trigger** |
| browser-research, callbacks-research §4 | a λ the host keeps on the JVM, and on Windows at a parameter (~~on Go~~ **built**, [gokept](../../gauntlet/results/gokept-2026-12-22.md)); `removeEventListener`; one a list item | **trigger** |
| browser-research Theorem 3 | asynchronous browser functions, `fetch` and files | **dependency** on 0081 |
| containment-research §4, §7 | on windows a word overwritten in a table, or moved out of a dying one, released; an arena a map | **trigger**: a leak, no wrong answer |
| android-research §5–7 | ART in the differential suite; the rest is [0330](0330-android-gets-class-files-from-a-printer-in-the-language.md)'s | with 0330 |
| outparams §5.7, §6.4 | an address a host keeps (`flag.IntVar`: needs no language, Go's own cell and its address are declared as they are, asked of the compiler 2026-12-23; the declaration is not written); a cell a host writes, on JavaScript | **trigger** |

**The language and the logic**:

| case or place | what | blocker |
|---|---|---|
| ADR 0279 | on windows a removed key's text given back before its map is, and a removal from a map of integers past the word without asking every slot; on JavaScript a map that keys are removed from held as a `Map`, about three times as fast; that a key is there, as a fact | **trigger** |
| `map-by-bool`, `map-by-pair` | a map keyed by a truth value or a pair | **trigger** |
| `rational-in-a-map` | a number that is no integer in a map, or in a cell a host writes (in a table since [0318](0318-a-table-of-numbers-has-one-denominator.md)); and a body whose header has a table of them compiled once | **trigger** |
| `cell-set` | a set on a cell, `var c ∈ S := e` | **trigger** |
| `order-on-strings` | `<` on strings and tables (`order.compare` is the library's) | **trigger** |
| `fixed-table-in-record` | ~~a set of tables of a fixed length, in a record~~ **built** ([0228](0228-a-separation-inside-a-former-is-its-predicate-lifted.md), asked of the compiler 2026-12-23) | **trigger** (hamza, 2026-12-08) |
| `string-set` | a set of strings, `{ "GET", "POST" }`, a date's, decided by automata (settypes §5) | **trigger** |
| `keys-ascending`, `spec-of-a-map` | what is known of a map's keys and values: ascending, `∀ k ∈ keys(m)` (array-facts §6, settypes §5) | **trigger** |
| `declared-measure` | a loop whose end the program gives by a measure (facts §8) | **trigger**: since ADR 0231 a claim may not call a loop not proven to end |
| `lexicographic-lemma` | a `spec` or a `lemma` that descends by two arguments | **trigger** |
| rows-research §4 | a relation between two tables' rows, of two loops in turn, of a loop that falls | **trigger** |
| typevars §2 | ~~a set of types (`cmp.Ordered`), a host's generic type~~ **built** in declarations (`T ⊆ go/cmp.Ordered`, `unique.Handle(T)`); in a program, `S ⊆ T` is not (`subset-binder`) | **trigger** |
| [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) item 6 | ~~a permission that is a part of a record (`CloseHandle` of a process's handle out of a struct~~ **built**, [ADR 0305](0305-a-c-struct-owns-what-its-parts-own.md)), `EndPaint` of its PAINTSTRUCT, and one with no value (`OpenClipboard` to `CloseClipboard`) ([winpairs](../../gauntlet/results/winpairs-2026-12-22.md)) | **wall**, hamza's first |
| `trailing-block` | `f(a) { x -> b }`, and the formers (formers-research) | **hamza**: "let see the demand for it" |
| design-direction §3 | a library declared portable, a name that is not refused in it | **trigger** |

**Smaller, each waiting for a measurement or a program**: small float formats, stochastic rounding and an accuracy claim (floats §18.6); vector instructions as host primitives (vectors §9); a table of numerals as one flat row (bigtables Theorem 1); one expansion for
every carrier of several components (iota §5); ~~a table of strings as static data (consttables §3); `math/big`'s Float (mathbig §3)~~ **built** (`[]string{…}` on Go; `go/math/big/Float`); a layout library and format strings read by staging (printing §3); receiver auto-dereference, 52 Go types (struct-literals §6);
parameters' conversions out of about 80 Go templates (set-aside-2026-12-09 §2); `ascii` as `utf8_decode`'s case (words-audit §6.5); two parameter theories sharing one name (theories-b-or-c §6.1); `Sscanf`'s format checked against its cells (outparams §7).

## 8. Owed from finished steps

Each is named in its result document. Brought from CLAUDE.md as it stood on 2026-12-13.

- base32law ([base32law](../../gauntlet/results/base32law-2026-12-21.md)): a ∀'s instances by a quotient's
  or remainder's pattern, u[x / 2] (one of several variables was not needed, [reversal](../../gauntlet/results/reversal-2026-12-22.md));
  the outliner passes a merged constant as its own argument, unread;

- noaddress (ADR 0084 item 3): an `&x` struct argument inside a target's own definition (`cell(S) is required here`); a host `ensure` naming
  another module's operation through its import;
- segments (ADR 0084 item 6, 0070, 0191): ~~a host function that writes two tables; a kept definition's table
  parameter as a read~~ **built** ([0260](0260-several-buffers-are-lent-as-one-borrow.md); `sum` of a table kept on windows, asked of the compiler 2026-12-23) (a definition lent two written segments, a statement lending two buffers and a buffer read in the bounds it is lent by
  were asked 2026-12-12 and are built);
- claimfacts ([claimfacts](../../gauntlet/results/claimfacts-2026-11-29.md)): a claim on a result that is a variant; ~~a cell's read in a definition decided alone
  is its set (`s := n; s + n` in 0..20 refused as 0..1010)~~ **built** (asked of the compiler 2026-12-23);
- sigmart (ADR 0194): a large inline array copied by text, a load and a store a word (a loop past a size); an import
  library written by the compiler instead of by `llvm-dlltool`, 49 ms a library; the differential's printing, each host's
  own call, so no case holds ℤ beside a double (pastword);
- window, unwritten, modes (ADR 0191): a result and a parameter of one name refused (`FindReaderIndex(self, r ∈ …) (r ∈ …)`
  printed broken Go); the prototypes' check of `const`, which the survey strips; a call that lends a place expanded where
  its λ writes a cell (ADR 0144), refused until then; a lent object (`json.Decoder.Buffered`); ~~the 32 pure declarations
  given an object and answering a table read from their sources~~ **built** ([purewindow](../../gauntlet/results/purewindow-2026-12-22.md)); ~~`TestANarrowedLoopInitialiserIsCast` skips itself, its
  program having no wide local left~~ **built** (the test is gone);
- chapters (item 6): ~~a guard chain's dead arm, ADR 0162 item 4 for guards (Dᵢ = Gᵢ ∧ ¬G₁ ∧ … empty,
  the Omega test's validity)~~ **built** ([deadarms](../../gauntlet/results/deadarms-2026-12-22.md); asked of the compiler 2026-12-23);
  ADR 0067's hexadecimal premise gone since ADR 0082;
- order (ADR 0187): ~~its laws hold of strings ([strorder](../../gauntlet/results/strorder-2026-12-23.md))~~ **built** (2026-12-23); freq's sort may owe its law now, and does not yet; the
  JVM's string cell on ASCII (140 ns where the language's form is 39);
- eq (ADR 0186): ~~an option read
  inside its map buffer's own scope is no product an eliminator takes apart (`case` too, HEAD's)~~ **built** (asked of the compiler 2026-12-23); the
  conformance suite run by nothing in `cmd/check`; ~~tables and maps of tables, Δ of Δ~~ **built** (`==` of two tables of tables and of two maps, asked of the compiler 2026-12-23);
- powers (ADR 0185): ~~a one-sided constant `where` (n ≥ 0, a shift's count) read by the IR as a
  half-line, so a count from a literal table is decided; a definition's parameter set, proven at
  the call, assumed for the operations inside its inlined body (`p(n ∈ 0..15)` and its `^` still
  owing `ns[i] >= 0`)~~ **built** (asked of the compiler 2026-12-23); windows' fixed-limb result at a kept export through `decimal` (plain
  products alike, `pow-big` skipped);
- fragments (ADR 0184): ~~the library layer read from the program's packages alone, so the walk touches
  only their folders (41 s for a program in a folder holding seven worktrees); the target is read once
  through `Library()` before the program, so it needs the layer built lazily or the `use` closure first~~ **built** ([0263](0263-a-compile-loads-what-its-program-mentions.md), [loadpart](../../gauntlet/results/loadpart-2026-12-22.md), [loadfolder](../../gauntlet/results/loadfolder-2026-12-22.md));
- disjuncts (ADR 0183): a region the decision proves dead printed as `unreachable`, not as its code with
  ⊥ facts (a `long` and a cast on the JVM, no flags on LLVM); a `-timing` judgement of its compile time
  (1.08–1.39× serial on the programs measured);
- split53: ~~every differential case opaque, inputs unknown at compile time; quotient-corner, sum-slots, record-map and tuple-map proven only at their literal inputs~~ **built** ([hidden](../../gauntlet/results/hidden-2026-12-19.md));
  the split at 26.7 ns against its eight operations; ir/final.go's bit refusal reached by no
  program on JavaScript;
- sortclaim (ADR 0154): a term a message quotes shown reduced (finding 110's other half); a claim's
  copy that does not reduce or shape alone left to the body (a record read through a table rule); a
  claim reduced to a literal after it was made kept to the checker; `normalizeStep`'s frame within 8
  bytes of Ω's stack at `MaxDepth` (HEAD's too); a range by an alias (`c ∈ error`) no argument mark;
- keptnum (hamza, 2026-11-22: "put them on the list, we will get to them in time"): ~~record-map
  and tuple-map opaque, a map built in a loop carrying its values' facts to a read (`r.x * 3 +
  r.y` proven only at the literal inputs)~~ **built** ([mapclaim](../../gauntlet/results/mapclaim-2026-12-23.md); asked of the compiler 2026-12-23); a kept numeral's facts at its call, its post's
  interval (stein's `gcd` and popcount's `ones` still inlined by P4, the numeral ⊤ at the
  caller); a kept definition's parameter above the word; `TestAnIdentityCoercionMovesItsTable`
  failing once under load (`lang.cat`'s `utf8_valid`, the obligation `emit.PlantCatValid`
  turns off, which `TestATermsHostWhereIsDecided` sets in the same process), not reproduced;
- pairsel (ADR 0151): a residue divided by a non-power of two; the ascriptions on K(ℕ\*), where
  stein's compile did not end with them; a planted fault for SCT's reading of `the` as the identity;
  pairentry: the choice at an entry point by cost (≈ 25 ns a call at the boundary, a one-operation
  export 2–3× a BigInt's); oneset (ADR 0152): each claim at its own set's width, stricter than the one
  set, a candidate;
- handle (ADR 0146): a struct's handle field as `Option(K)` (ADR 0136's optional field); the
  results' niches no program has met (GetStdHandle's two sentinels a two-point niche); Windows'
  pseudo-handles (HWND_TOPMOST); an `Option` and a code crossing a join point together blew the
  reduction's step limit (lib/os's `open`, eliminated at its introduction instead); the book's
  finding 107, a wrong argument refused first by the facts;
- logic3: a C string from Win32 into a `String`, the code page's
  decode (since ADR 0168 needed by no program: a buffer holding a 0 goes back to Windows as one); ~~reads over writes under a ∀ (an invariant over a buffer written in the loop)~~ (ADR 0177); a read and a literal table printed as J writes them (finding 104);
- callbacks (ADR 0133): a slot's facts between two reads; the words audit's full pass ([words-audit.md](../words-audit.md): `inout`, `jump`,
  `underlying`, `cdecl` for hamza);
- ccall: a local buffer lent to a host in a scope that ends in further host statements is refused
  as a function term (R1), older than ADR 0131; a segment with no derived variant refused by
  the borrow's arity, not by a message naming the segment;
- invariant: ~~an invariant over a buffer's elements~~ (ADR 0177), a cell's value;
- checks: the plant audit done (probes §3: four baselines, `PlantResultUnproven` witnessed by a hand-built
  instance, `PlantRecordLetWhole` witnessed by a record loop variable);
- capacity: presence facts, a borrowed map's capacity, an O(1) windows `len`; maprealize: the windows map 1.22× Go's;
- store: the builder, K(ℕ\*)'s carrier as a set, the `abandon` arm in a borrowed buffer's code;
- strings (ADR 0117): ~~ι_V as the identity~~ **built** for a table its function made ([wholecopy](../../gauntlet/results/wholecopy-2026-12-28.md)), a copy still of one it was given; large string terms called as functions;
- P8 (ADR 0113): ~~a segment at a kept boundary (`pe`)~~ (pe on windows compiles since ADR 0176, its
  rule at a host's argument), affine templates, instances for U, per-call fallback; a rule inside a
  record's field at a C call (ADR 0176);
- u128: a constant above the word, unclaimed, under `-checked` reached Go's printer as an `int`
  (Lemma C's gap, no wrong answer); print: ~~an exit into ∅ under a tuple pattern refused by
  `CheckJoins`' arity rule~~ built (crashstore-2026-11-24: the crash its own component, the joined
  facts kept, `sum`'s `(0..200)` proven; tried first with the exit's projection itself, which loses the joined values' facts);
- bigbits (ADR 0082 above the word, [bigbits](../../gauntlet/results/bigbits-2026-11-19.md)): a kept definition returning a numeral typed as its table
  at the caller, so `decimal` of it inlines the program whole; a loop's counter bounded by its trip
  count in the body (`ones(1)`); the seven on the fixed limbs; a word mask on a host bignum
  (`y & 1` as `Bit(0)`); Stein's loops' termination on numerals.
- falserun ([falserun](../../gauntlet/results/falserun-2026-12-17.md)): a refusal's values run where a parameter is a table, the
  model naming its length and entries.
- peg ([peg](../../gauntlet/results/peg-2026-12-19.md), ADR 0251): the grammar of grammars staged once a
  process, and a program using `peg` judged by `-timing` (9.2 s for JSON's); node kinds by name in a fold.
- closedloop ([closedloop](../../gauntlet/results/closedloop-2026-12-18.md), ADR 0250): the run again after the realizations,
  so a constant's decimal rendering folds; a table result read but not frozen, or lent to a pure host call; numerals past the
  word as results; strings and maps in a closed loop.
- rows ([rows](../../gauntlet/results/rows-2026-12-19.md), ADR 0249): the sum's and the difference's chain unrolled; ~~Catalan's C(1500), 1.18 times Go, short rows~~ **built** (0.84 to 0.91 times, [tokenpath](../../gauntlet/results/tokenpath-2026-12-20.md)).
- constrow ([constrow](../../gauntlet/results/constrow-2026-12-19.md), ADR 0252): ~~the double word's quotient by a constant kept in two
  words~~ **built** ([widequotient](../../gauntlet/results/widequotient-2026-12-28.md), ADR 0309; by a word of the run not on i686); the ring's `x + c − c` on Go's digits.
- golibsha ([golibsha](../../gauntlet/results/golibsha-2026-12-18.md)): the decode of a host string, `go.text`, printed once a file as a
  helper on Go, not as a closure at each use (three times in `sha256sum`).
- checktrim ([checktrim](../../gauntlet/results/checktrim-2026-12-18.md)): the light tier's time warm on a compiler commit; compile time
  judged by `-timing` on a quiet machine (1.30–1.53 times the baseline in every run of the round, all under load); lazy congruence in the form that builds no congruence until a model breaks it, owed only where a
  proof is measured to need it; the kernel's pools (9.6 GB before a restart), the stores moved out of `%LocalAppData%` if they grow
  again.
- literals ([literals-research](../literals-research.md), researched, not decided; hamza 2026-12-18: "we may discuss the syntax
  later"): ~~compile-time buffers~~ **built** ([0250](0250-a-closed-loop-is-run-on-the-ir-after-the-decision.md)); ~~the literal form, with counted fences `#{ … }#`; `peg { … }`, `lib/grammar`'s notation written in itself~~ **built** ([0251](0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md));
  a literal whose result is code, J's trees as a static-only sort with metavariables and a splice; MLIR's declarative assembly format
  (one description, parser and printer) as the model for the IR's text, ADR 0246 item 3.
- grammarlib ([grammarlib](../../gauntlet/results/grammarlib-2026-12-18.md)): the span through an alternative, many(alt(a, C)) =
  span(C) · many(a · span(C)) where no first byte of a is in C; the library's compile (3.3 s for JSON, the rules' graphs and the
  intervals); a grammar's semantics by the module, a fold the program writes today; the shorthand in a `pub` variant (ADR 0247).

- feed ([feed](../../gauntlet/results/feed-2026-12-21.md)): a refusal inside the double word's theory, where a program's counter had no
  bound, lists the theory's shifts and not the program's operation, a comparison of a value held as its residue mod 2¹²⁸ (its name
  the program's since [programnames](../../gauntlet/results/programnames-2026-12-21.md)); encoding/xml's Unmarshal by a Go type.

- surveywalls ([surveywalls](../../gauntlet/results/surveywalls-2026-12-21.md)): ~~`flag.oro` in the hand declarations' check~~ **built** (`tooling_test.go`) (a table given
  to `go.text` refused since [hostmade](../../gauntlet/results/hostmade-2026-12-21.md); a λ's literal answer and `calls 1` since
  [lambdagives](../../gauntlet/results/lambdagives-2026-12-21.md)).

- walls ([walls](../../gauntlet/results/walls-2026-12-25.md), the raylib session's): ~~a `call` to a name the DLL does not export; a definition nobody calls, said~~ **built**; a λ's held cells still count their widening's rounds together.

- corners ([corners](../../gauntlet/results/corners-2026-12-25.md)): the rows of windows-v3 and windows32, of the fixed limbs and of N's scaled decimals not run at their corners; powers, which the interpreter has not. Refused, though they could be computed:
  `/`, `%` and `mod` of a signed word by an unsigned one; `x mod y` of a y in 1..2^64-1; `x % 2^63` of an x past the words, on Go; a shift's count past 2^53 in the browser. `emit.PlanBig` takes the square of the entries.

- claimends ([claimends](../../gauntlet/results/claimends-2026-12-25.md)): one end is enough for a claim's number, and that each call's instance was asked is not known; `oro check -v` prints no count of the ends; a table known only at run time in a set of numbers with fractions is refused as not proven.

- states ([states](../../gauntlet/results/states-2026-12-25.md)): a loop taken out because it is believed to end is no state's to see, and stays a rule of `ir/prune.go`; the order of a printed expression's parts is `ir/overlap.go`'s.

- loops ([loops](../../gauntlet/results/loops-2026-12-25.md)): what an outer analysis learnt of an inner loop is not carried to the next analysis.

**The check** (2026-12-25). ~~A test keyed on the target files it reads~~ **built** ([testreads](../../gauntlet/results/testreads-2026-12-25.md)); `examples/` and `lib/` are still whole in every key, and 86 files are in every program's part. The memory budget is fixed at the start and does not grow when the machine is given back.

**`oro run` builds what `oro gen` refuses** (the book's session, 2026-12-25): an `export fn` that `main` does not call, with a mistake of sorts in its body, since a run compiles what `main` reaches. It is to be said, as a function nothing calls is.

**A program's own folder is searched to its bottom** (2026-12-28), for the files that give a module to a target (`provides T M`), up to three times a compile. The smallest program takes 0.1 to 0.2 s in a folder of its own, and 1.5 s beside 5,845 folders. A file that gives M can only stand at M's place, so the search could follow the modules a program names; what is lost is the refusal of one that stands elsewhere.

**A relation answers whether an operation is in the word, not by how much** ([pastrung](../../gauntlet/results/pastrung-2026-12-28.md)), so what follows from it is known less well than it could be.

**What makes `emit`'s test process grow to 6.4 GB in a check.** Twice on 2026-12-28 it did, near the end of the compiler step, and the check ended itself; `emit`'s groups held 1.2 to 2.7 GB when it was continued, and 3.7 at the most outside a check, with every processor busy, an empty store, or the check's settings. Not found. A watcher that notes each process's tests and memory caught only the good run; it is to run beside the next full check. A test's room is now what lives and at most 1 GB more ([roomcap](../../gauntlet/results/roomcap-2026-12-28.md)), 0.85 GB less for the whole of `emit`; whether that was the cause, the next check says. **A likely cause was found and taken away** ([roomclaims](../../gauntlet/results/roomclaims-2026-12-31.md), 2026-12-31): tests side by side each loaded the same target, and now one does. The next check says whether it was that.

**A planted fault that nothing shows**: with `PlantHeadsUnderChecked` on, `TestAPowerPastTheWordIsHeldInZ` finds its program compiled where it is to be refused, on `main` at 53b392e46 too. A merge plants the faults of the files it touches, and the run of every fault, `cmd/check -night`, has not been made since the count began. The program is to be found again, or the rule shown needless.

**The examples compiled twice in a check.** `TestTheExamplesAnswerAlike` (322 s of a check from scratch) builds some sixty programs on three targets that the emission step has compiled. It cannot take that step's text as it is: a sweep's text is a package of the program's exports under names of their own, with no `main`, and a build's is the program. One of the two would have to be the other's: the sweep compiling what has a `main` as a build does, which changes the baseline's text for each, or a printer given both. Blocked by nothing.

**Of certificates** ([wintwelve](../../gauntlet/results/wintwelve-2026-12-27.md)), an owner for a revocation list and a trust list, and whose name a certificate is good for.

## 9. Waiting for a program

Researched, and built when a program needs it. Brought from CLAUDE.md as it stood on 2026-12-13; what §7 repeats is struck here.

- **an object deleted while a device context has it** ([drawdelete](../../gauntlet/results/drawdelete-2027-01-01.md)): its page forbids it, and nothing asks. It needs a view of the context's state, `dc ↦ h`, one place for each of five kinds, which the next selection of that kind replaces; a view today is made once and ended once. Trigger: a program that deletes one too soon.
- **Windows' handles that say nothing of their end** ([drawdelete](../../gauntlet/results/drawdelete-2027-01-01.md)): menus, which a window or another menu takes over while the program goes on changing them, so that `takes` would refuse a right program; image lists and accelerator tables, not read; and the contexts kept until another call, `wglMakeCurrent`'s, `BeginBufferedPaint`'s, `DrawDibBegin`'s, `ICDrawBegin`'s. Trigger: a program that uses one.
- **a region that `SetWindowRgn` did not take** ([drawdelete](../../gauntlet/results/drawdelete-2027-01-01.md)): where it fails the region is still the program's, and is lost. It needs to be said that a call takes only where it succeeded, as `ensure` says it of what is given. Trigger: a program that goes on after the failure.
- **a handle in a struct's field that may be none, taken** ([drawdelete](../../gauntlet/results/drawdelete-2027-01-01.md)): `where wc.hbrBackground ↦ _` is refused at every call, "an Option is several values where one is wanted", and `RegisterClassA_brush` has a record of its own. Trigger: a second such field.
- **what no page settles** ([drawdelete](../../gauntlet/results/drawdelete-2027-01-01.md)): whose is what `SHCreateShellPalette` and `GetMetaFileA` answer, and whether `FixBrushOrgEx`, `ColorMatchToTarget` and `TTCharToUnicode` keep their context; and who closes the handle of `OpenTransactionManager`, `CreateResourceManager`, `CreateEnlistment`, `FindDebugInfoFile` and `SymFindDebugInfoFile`, so that a program which calls `CloseHandle` on one is refused. Trigger: a page or a program that says.
- **an author's own message on a claim** (hamza, 2027-01-02, off the hold of 2026-12-24): one feature, of which a library's words for a set it refuses are a case: `compare.values(C, …)` of a variant says "its `case` on a set has no arm for C", and not `order.key(rank)`, which is what to write. The author's text is added and the compiler's line kept. Its surface is **hamza's**, options to come after the next row;
- **a false `assert` refused where it is written**, as an invariant is (agreed by hamza, 2027-01-02);
- **what a header says of a table, one row a value** (agreed by hamza, 2027-01-02; [born](../../gauntlet/results/born-2027-01-02.md)), which goes first;
- **the constant places of a small table known apart across a call** (raylib's Roundelay, `menu[5]`, [lentwalls](../../gauntlet/results/lentwalls-2027-01-02.md));
- **a printer's byte past 255 refused once, and of the printer** (the book's finding 426): it is said a second time of the compiler's own writing, `main, line 52 of module os`;
- ~~**an entry point's place that is no table**~~ **built** ([0335](0335-an-export-answers-its-places.md));
- **a table of a variant at an entry point** ([varianttable](../../gauntlet/results/varianttable-2026-12-24.md)): inside a program it is a parameter's set, an answer's and an `inout`'s; to a caller of another language it is a table for the tags and one for each slot, which no program has asked for.
- **Go's `go.min`, `go.max`, `go.print` and `go.println` of a table** ([jslist](../../gauntlet/results/jslist-2026-12-24.md)): a list written at the call is taken, a table made before it is not, Go having no `min(t...)`.
- **what a definition of tables promises, where a claim applies it** (~~of a table bound first, `t = g(n); assert t[0] == 3`~~ **built**, asked of the compiler 2026-12-23) ([defpromise](../../gauntlet/results/defpromise-2026-12-22.md)): of integers it is known; of a table, `f(t)[0]` in a claim is unfolded and f's `ensure` is not taken along. Trigger: a program that needs it.
- **a cell of a narrower integer, lent to a host** ([golib-net](../../gauntlet/results/golib-net-2026-12-22.md)): `a ∈ -2^31..2^31-1 inout` for Go's `*int32` is a
  cell of Go's `int`, and Go refuses the call, so nothing wrong is answered. A cell's representation is its use's, as a table's elements' is already. Trigger: a program
  that needs sync/atomic's functions over pointers, whose types (`atomic.Int32`) are declared and do the same;
- **a segment behind its own guard** ([segwhole](../../gauntlet/results/segwhole-2026-12-22.md)): `if utf8_valid(b[0:2]) { utf8_decode(b[0:2]) }` is refused, and so is Go's own pair on a whole table changed since, `if go.utf8_valid(b) { go.utf8_decode(b) }`: the guard is a symbol of `go.utf8_valid`, the `where` one of the language's `utf8_valid`, which a target states to be the same (`realize`).
  Trigger: a program that decodes a part of what it read;
- **a pure call's table and its term** (qp): `b = ix.Bytes(x)` and a claim's `len(Bytes(x))` are not identified, where a pure call's
  integer value is its term. Trigger: the same;
- **a bare name in a host declaration's claim** ([hashsize](../../gauntlet/results/hashsize-2026-12-21.md)): `Size(self)` in
  `go/hash/Hash`.Sum's `ensure`, a member of its own module, was dropped as unbound, where the qualified name binds; every declaration
  of the corpus writes it qualified. Trigger: a declaration that cannot, or a second claim found dropped;

- **numbers' exact interiors** (numbers.md §5), an optimization since the rational of any size holds one: a term of N held exactly and rounded once; trigger a
- `round(F64, a - x * 0.5)` of doubles, one rounding after a product that is exact unless x is among the least of F64's numbers: whether it is, no fact says. Of a format within F64 it is built ([scaled](../../gauntlet/results/scaled-2026-12-31.md)).
  correctly rounded sum or dot product, or an exact geometric predicate (floats-research §18);
- **numbers' loose ends** (doubles-2026-11-01, grids-2026-11-01): N's subsets at the checker's boundaries; `F(p, emin, emax)` as a set a program
  names; `sqrt` and fma as realizations, the directed modes, `-checked` for a rounding; F and D's
  definitions in `lib/num.oro` (ADR 0061's replacement sets); each its trigger in its result;
- **Win32's strings, the rest of ADR 0091**: a C string from Win32 into a `String`, dec ∘ e_B,
  partial (trigger a program using Windows' text as text: ADR 0168 sends its bytes back as a C
  string, the trigger `GetWindowTextA` named met without it), a list of C strings read back from a
  host, the `W` functions' UTF-16 (trigger a `W` function);
- **one integer rendering on every target** (ADR 0095): since ADR 0147 a word is rendered by the
  host's own (`strconv.Itoa`, `Long.toString`, `String(n)`) and a value above it by its bignum, two
  renderings where the ADR has one; trigger printing's P3;
- **storage, the rest of R1** (ADR 0096, 0097, 0100): frame slots for a nested loop's first iteration, a token across a branch; trigger input-driven
  programs on windows, or a measurement naming one;
- **storage by the shape of a lifetime** (ADR 0242, 0243): waits for a program whose gap is allocation (heapone-2026-12-16); the frame and the record reversed (ADR 0245);
- **a divisor known positive before its operands are lowered, and not after** (sentwords-2026-12-25), on windows, refused in main: `(0 - 2 * b) % ((b % (i*i + 3)) * (b % (i*i + 3)) + 3)`, b of any size. The two remainders are one value, so their product is a square; each is then lowered to a division of its own, and the divisor may be negative as far as is known. The program is right and is refused (`r * 2^62, line 800 of module big/nat`); naming the remainder once is accepted. Two equal operations on integers of any size computed once, or facts carried with what they rest on ([middle-research](../middle-research.md) step 7), each cures it. Found by a random program, seed 169787637318 of `internal/randloop`.
- **roundtrip's compile at one core** (chainmemo-2026-12-17): 1.36 times b2aba38's pinned (2.94 against 2.17 s), equal unpinned (2.13 s); the 3.2 times was ownership's `chain` rebuilt at each call, memoized. What is left is the collector's work done on one core, below the check's line for review; owed only if a measurement names it;
- **a verdict changed by a change that keeps the meaning** (heapone-2026-12-16): `TestAChangeThatKeepsTheMeaningKeepsTheVerdict`, "a value read where a test has named it". Its sum's shape is fixed (e1d0b215, seed 1061664131893: a guard's name read through to its source); ~~its product's shape, seed 175042622890, `x = (7 − c)·(1000 + b)` under `x > 1000`~~ **built** ([lawint](../../gauntlet/results/lawint-2026-12-19.md));
- **the judge believes a false range under a test an arm restates** (record-2026-12-16): a π-name made false in the second `if` of `if a && b` was not denied, the arm found dead by the claim itself (`ir/judge`'s dead-arm reading); reproduced by `TestAFalseRangeIsNotBelieved` pinned to big-subdiv on windows; `ir/judge`'s reading of a dead arm, the evaluator's guards already naming both conjuncts ([andguard](../../gauntlet/results/andguard-2026-12-18.md));
- **a 32-bit scalar on x86-64** (ADR 0127 item 5): built for i686 only; `wc`'s 64-bit lanes
  (files-2026-11-16, 1.43× C's work) are a vector's width (ADR 0085), and a scalar by use, never an
  address, is the measured candidate; trigger a program the gauntlet's JSON does not slow; a second
  candidate since, `idot`'s tables of 0..65535 in i64 elements: ours is C's at i64 and both lose
  to Go's scalar loop (SSE2 has no 64-bit lane product), and C at 16-bit elements is 0.74×. A table
  element by its set on LLVM changes llvm.md §4's layout: for hamza
  ([cpu](../../gauntlet/results/cpu-2026-11-19.md));
- **JavaScript's pair, the rest** (ADR 0151's "Why not", hamza 2026-11-21: "optimizations for
  another time"): short division by a constant below 2²¹ on the digits (4.3× BigInt on
  u64repr-2026-09-22's kernel, 1.6× on pairsel's digit sum), a variable shift of a value held
  exactly, which the selection sends to BigInt (a residue's, under `mod 2⁶⁴`, is the theory's
  vshl and vshru since bookfaults-2026-12-15), a build's region;
  and E on JavaScript as four 32-bit digits, BigInt today; trigger
  a program the selection sends to ℤ and a measurement that asks;
- **U₃₂ on i686** (ADR 0127's "Why not"): K(ℕ\*)'s digit in an i32 read unsigned; trigger the next
  measurement of windows32's big-integer gap;
- **integers' four old mechanisms as (H, d) data** (ADR 0083 item 1); trigger the next change to any
  of them, or a second string encoding;
- **refinement sorts for `strings` over V ⊂ B\*** (Freeman and Pfenning 1991); trigger a program
  paying for `go.text` right after a `strings` call;
- **an integer of any size at a Windows export** (the book's §21.10 and finding 113, hamza
  2026-11-21: "leave it this for now until there is demand"): a parameter refused, a result `Int`
  past the word refused, a result `Nat` returned as the program's own numeral; the boundary format,
  a C struct of digits and count or decimal text, decided both ways at once; trigger a library that
  hands such integers to C callers;
- ~~a callback on another thread while the call blocks (Go's `T.Run`, `RunParallel`, `WaitGroup.Go`)~~ **built** on Go ([0267](0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)); the JVM's parallel streams not;
- **concurrency's** ~~three questions left~~ **decided** (ADR 0270, 0272, 0273), its building in §1, **printing**'s three algebras
  ([printing-research.md](../printing-research.md)), a borrow a later call ends
  ([borrow-research.md](../borrow-research.md)), §1.4's reservation of J's words.

**From the run with storage and the one rule** ([ownheap](../../gauntlet/results/ownheap-2026-12-15.md), [ownrule](../../gauntlet/results/ownrule-2026-12-15.md)): the run does not model a double, nor what a host hands back and keeps; inside K(ℕ*)'s instances no copy the compiler makes, and no storage a round frees taken by the next round's allocation of its size (the digits of π 21.8 to 23.4 ms on windows, each digit's render now giving back what it leaked).

**From compile time judged** ([fitcost](../../gauntlet/results/fitcost-2026-12-15.md)): on Go a program's own claims ask the solver some 60% more of the same 76 claims since 98d6cc0, and its compile is 1.3 times as long; which part of that commit asks more is owed.

**From the fits** ([fits](../../gauntlet/results/fits-2026-12-14.md)): an `Int` result between the words is computed as one where its last operation makes it, three big integers for one; ~~on the browser `loop … again(i + 1, (s + a) mod 2^64)` at an `Int` is refused~~ **built** (asked of the compiler 2026-12-23); and 50,000 false claims asked at once, some hours of a night (`ORO_CLAIMS`, `ORO_CHANGED`; [claims](../../gauntlet/results/claims-2026-12-14.md)).

**From the night's searches** ([polybox](../../gauntlet/results/polybox-2026-12-15.md), [ringrow](../../gauntlet/results/ringrow-2026-12-15.md), [relkey](../../gauntlet/results/relkey-2026-12-15.md)): a false identity refused with its products' envelopes makes ten thousand times the rows it makes without them (the quick decision's model, in hand, ends the round); ~~a test's time judged by nothing~~ **built** ([quicksat](../../gauntlet/results/quicksat-2026-12-15.md)); ~~`∀ i ∈ 0..4 : i * y <= 8 * i` refused~~ **built** ([goalends](../../gauntlet/results/goalends-2026-12-22.md); asked of the compiler 2026-12-23); `relate`'s memo keyed by how many definitions a question has and not by what they say; why a guard's other side spends the relation's node budget.

**The unsigned word's range in its type** ([demand-research](../demand-research.md) §7, closed 2026-12-20): a value of U is typed `u64` and its range is lost to the text, 21,469 of windows' values in the corpus; a `(u64 lo hi)` needs readers of its own, the 98 of a range taking one inside S for a signed word: **trigger**, a printer or a proof that a lost range costs.

**The command `oro`** ([ADR 0259](0259-one-command-that-carries-its-library.md), 2026-12-20): `oro eval` of an expression, and a REPL; archives for each system, at the first release; Linux and macOS, where it compiles and has not been run: **trigger**, a person with one.

**State machines** (the book's chapter 27, 2026-12-20): the state that breaks a refused `ensure`, as a refused `where` gives one; a loop required to end, where it is now counted; a search the compiler writes from a step function over a finite set of states. And the book's findings: ~~**337**, `len(utf8_encode(args[i]))` of `args = os.Args()` refused in the verifier's words~~ **built** (asked of the compiler 2026-12-23); ~~**338**, whether a callee's `where` that is also its `ensure` is an invariant to try whole~~ **built** ([wholeclaim](../../gauntlet/results/wholeclaim-2026-12-23.md)).

**What a parse promises of its events** (the book's finding 333): its count and positions are promised since [parsepromise](../../gauntlet/results/parsepromise-2026-12-21.md); that a token's bytes are its rule's is not, needing the grammar's meaning in the claim; and ~~the machine's invariant is proven again in every program that parses~~, once a program ([heads](../../gauntlet/results/heads-2026-12-20.md)) and kept on disk ([verdict](../../gauntlet/results/verdict-2026-12-23.md)), **built** but for a memo that two programs share. **An end of a range that is computed** (finding 334): a set is read before anything is computed, so `0..top`, `top` a call's or a notation's answer, is refused, and
says to write `where x <= top`.

**What is asked of a number** ([ADR 0257](0257-a-number-is-held-by-what-its-readers-ask.md), 2026-12-20): on JavaScript a value of which 33 to 64 bits are asked is a `BigInt`, its pair of digits having no shift by a count of the run, no residue of a number that is no sum and no join with a number that may be negative; and one random function in three hundred or so is
refused there, an integer past its word for which no form is found. ~~Step 4 of [demand-research](../demand-research.md), the unsigned word as a reading~~: measured and **closed** (its §7). On every target a quotient by 2^c that itself fits a word is taken whole, so `(x >> 9) mod 2^32` of a loop's x past the word asks 73 bits of it and not 41, and x is held in two words, a right answer at twice the sum's cost (`TestAChangeThatKeepsTheMeaningKeepsTheVerdict`, owed there): when a program shows it. And a program whose declared set is past JavaScript's word stops there where a loop's value passes that set ([ADR 0152](0152-the-one-set-is-checked-where-it-claims.md) item 2), which the others answer.

**From joining Go's library** ([stdmerge](../../gauntlet/results/stdmerge-2026-12-22.md), 2026-12-22): the walls by cause, ~~a function the host keeps first ([kept-research](../kept-research.md))~~ **built** ([gokept](../../gauntlet/results/gokept-2026-12-22.md), [golib2](../../gauntlet/results/golib2-2026-12-23.md)), and the bugs left; a result named as a parameter is, `(r ∈ A) (r ∈ B)`, should be refused where it is declared; an argument kept by the answer alone (`doc.NewFromFiles`), a type
whose objects never change (`image.Rectangle`, a compiled `Regexp`) and an accessor giving one object each time (`flag.CommandLine`) have no sentence: **hamza**; an object is its function's own or not for the whole of it, so one given away on the last line is anyone's from the first: **trigger**.

**From the browser** ([browserfaults](../../gauntlet/results/browserfaults-2026-12-24.md), 2026-12-24): a choice whose arms are of two sets, under a set the host has for every value (`go.Value`), is refused, and inside a function given to the host emits Go that does not compile: the declared set must reach the arms.
~~**A function the host runs later that asks for itself again**~~, `fn tick(t ∈ F64) () { ignore(window.requestAnimationFrame(tick)) }`: decided (hamza, 2027-01-01), it stays refused, what comes later being a message; the refusal shows the loop that takes each ([frameloop](../../gauntlet/results/frameloop-2027-01-02.md)). ECMAScript's own library (`js/`) is declared by
hand with no account of it downloaded to compare with.

**one-zero** (numbers.md §6.3, 2026-12-24): a table of doubles lent to a host shows it each element as held, so an element that is 0 and held as −0 prints `-0`; and a host's operator written by its name, ``go.`f*` ``, keeps the sign of a zero in
its result, which is of the host's set. Taking each element to +0 where it is stored costs a sum in the inner loop of every program that fills a table, and only where the table goes to a host is it seen: **measure**, then decide.

**`unsafe.Pointer` on Go** (hamza, 2026-12-23: not now): `reflect.NewAt`, `Value.UnsafePointer`, the four of sync/atomic, `runtime.SetCgoTraceback`, syscall's raw records. Windows' logic of an address ([pointers-research](../pointers-research.md)) applies by half. That p points at a t is a claim a declaration could state,
`where at(p) == t`, and Go's collector keeps what p names, so no address is stale. Which place of the program's a write through p changes is not known: on Windows an address is an offset in a region that has a name, and here nothing names the variable it is of, so after such a write no fact of any place could stand. What is missing is that name, given by whoever makes the pointer. sync/atomic's four have `atomic.Pointer[T]` in their place, declared: **trigger**.

**From the second round of Go's library** (2026-12-23: golib-math, golib-data, golib-hosted, golib-system): the walls by cause, the widest first. (A function that answers `(T, error)` is
built, [callbackanswers](../../gauntlet/results/callbackanswers-2026-12-23.md); left, the absent point of a table, a SplitFunc's token.) **Methods the host calls on the program's own value** (flag.Var, slog.Handler, a driver, fmt.State, ast.Walk). Its design, for hamza: [methods-research](../methods-research.md). **An object nobody writes again has no sentence that it may be shared**
(`url.URL`). `reflect.Type` and `reflect.Value`; ~~a cell the host keeps~~ (needs no language: Go's own cell and its address, asked of the compiler 2026-12-23); a channel the host keeps; a program's record as a Go struct; ~~a static set inside a function's own set (MarshalToFunc(T))~~ **built** (asked of the compiler 2026-12-23, `json.MarshalFunc` at `time.Time`; not declared yet). **Owed of the compiler**: a
part of a table given to a host's variadic, `f(b[1:]...)`, is copied where the element's set is the host's own already, and its length, `len(b) - 1` under `len(a) > 1`, is refused as below 0 though b was made of len(a);
a definition lent a shared `var` cannot give the host a function that touches it (refused in words since 2026-12-23: the registration stands in main). A copy written `c = array { b[i] : … }` of a `var b`, or of a host's window, is held or read later as if it were
the original; a guard's fact `Kind(t) == 23` ends at the next call, an object that never changes having no sentence; `axiom Pointer(T) ⊆ Shared` cannot be written; the type a host's pointer points at has no name.

**A host's product written as a record** ([ADR 0285](0285-a-hosts-product-is-written-as-a-record.md), [dictionaries](../../gauntlet/results/dictionaries-2026-12-24.md), 2026-12-24), built on the browser and for six structs of Go's. Left: Go's others, whose `new` takes some fields and whose functions set the rest under other names (`http.Client`, `http.Server`, `http.Cookie`), each needing its `zero`; windows' records are the language's own.

**An object the host calls** ([ADR 0284](0284-an-object-the-host-calls-is-a-record-of-functions.md), [objects](../../gauntlet/results/objects-2026-12-24.md), 2026-12-24), built on Go for five interfaces. Left, in this order: headers that only the program's own object owes, a `Read` that makes progress, a colour's r ≤ a;
a method that answers an object (`slog.Handler`'s `WithAttrs`); ~~a kept object that writes a table~~ **built**, of one constant length ([kepttable](../../gauntlet/results/kepttable-2027-01-01.md)); the browser's (`EventListener` is a function already); a header that is generic or variadic.
The answer that is an object is built on Go ([ADR 0289](0289-a-definition-may-name-itself-in-the-object-it-answers.md)); an object with a cell of its own is "not yet" (hamza, 2026-12-24), its question [answered-objects-research](../answered-objects-research.md) §6 (b). Known to be missing: a relation between a cell such functions share and a length, `n <= len(q)`, since the stores of a
cell are followed as an interval alone ([slotset](../../gauntlet/results/slotset-2026-12-24.md)); a table's length after `if … { abandon } else { () }`, asked of intervals only; the sets of kept cells on windows; a cell under `-checked`, which stays in the signed word. `io.ByteReader`: **waits for a program**, `bufio.Reader` being one already.

**An operation which opening one body did not prove is asked again after every other is opened** (the book's B129). Raylib's printer took over two minutes for `in - 1`, whose end a loop's invariant did not say. What it is compiled twice for is told now ([again](../../gauntlet/results/again-2027-01-01.md)); the time is not less.

**What is computed again** ([edits](../../gauntlet/results/edits-2026-12-26.md)): three of four evaluations of the interval analysis are given nothing new, 5 to 116 for each statement. The network that evaluates what changed is the plan's step 7, and its count is made. A verdict keyed by its support was measured and is not built: the stored answers of the arithmetic give an edit most of it.

**From the library's first modules and the third round of Win32** ([nextrepairs](../../gauntlet/results/nextrepairs-2026-12-26.md), [nextcodec](../../gauntlet/results/nextcodec-2026-12-26.md), [fold](../../gauntlet/results/fold-2026-12-26.md), [containers](../../gauntlet/results/containers-2026-12-26.md), [grammar](../../gauntlet/results/grammar-2026-12-26.md), [relations](../../gauntlet/results/relations-2026-12-26.md), [winfive](../../gauntlet/results/winfive-2026-12-26.md), 2026-12-26). Twenty-one things found there are mended. Left:

- **the logic**: two tables equal at each place are two to a function of the logic, so `total(t, len(t))` and the same table written as a rule are two (extensionality, asked where a claim compares two such terms); an order through `x / 10 mod 4`; what `sort.by` promises of a part `t[0:k]`; a loop that steps by a length it asked `>= 1` of (`split.of`, written with a step of one); a set over the elements of two tables, `elems(x) ∪ elems(y)`; `decimal` of a value in 0..2^64-1 on windows;
- **representations**: a map whose values are tables on windows, refused in words, where a map of numerals is already a map of places into a table (`ir/mapnum.go`, the same factoring);
- **the grammars' and the relations' findings**, small cases in their documents: proving is not linear in the length of `main`; a notation's constant named twice, its parameter having a set, is proven of every text; an invariant on a length is not read where a number's representation is chosen; a set's end that is another module's constant together with a parameter, `0..grid.SIDE * n - 1`; a program refused for a claim is asked twice, so its refusal takes twice as long;
- **storage**: a text written over in a cell by a function the host calls is never given back on windows; `utf8_valid(b[a:h])` and `utf8_decode(b[a:h])` copy the segment once on Go, where a programmer copies nothing for the first; a part of a text costs 2.5 to 3.9 times Go by hand on windows, not profiled;
- a row read beside an inner loop is still read by its place in the table;
- **a text that grows begins with room for what it is likely to hold**, on Go ([library-byhand](../../gauntlet/results/library-byhand-2026-12-31.md)): `utf16` on texts of 300 characters spends 7 to 13% of its time growing from nothing, where by hand the room is asked for at the start;
- **a question that is not its loop's first, or is of two things**, `i >= n -> …; bad == 1 -> …`, and a jump that answers it, on Windows ([thread](../../gauntlet/results/thread-2027-01-01.md));
- **a table that a loop may leave half written is filled with zeros first** ([strides](../../gauntlet/results/strides-2026-12-31.md)): `ir/fill.go` proves a table born full where every turn writes its places and the loop ends at the table's end. Of a loop that may stop early, `hex.read`, nobody reads the places after the stop, which is another proof, 2% of `hex` on Windows. Nor is a table filled a row at a time, a loop in a loop, known to be full.
- **the numbers' findings** ([numbers](../../gauntlet/results/numbers-2026-12-26.md) §4): `a * b mod n` of an unknown n held exactly on Go, where the double word is there; an invariant given as a function gives no bounds to a representation; a record's law is owed again at each call; which falling parameter a message names; a wrong program 63 s in being refused; and **a definition's proof is done again wherever it is put**, which is modular-research §4's to end. Primes above 2⁶³: not written. Determinants, linear equations over the integers and `factors` with its product proven are **built** ([exact](../../gauntlet/results/exact-2026-12-27.md));
- **the heap's findings** ([holding](../../gauntlet/results/holding-2026-12-27.md) §5): **a definition that nobody calls is not said wrong where what it calls is given what it may not be**, so a module compiled by itself is no module proven; one claim refused on Go and proven on Windows and in the browser, not made small; an induction takes the first parameter with a least value that changes, and not the one that falls; a refusal is dearer than a proof, 200 s where the definition alone is refused in 2.6, since its body is opened in its callers after;
- **the exact numbers' findings** ([exact](../../gauntlet/results/exact-2026-12-27.md) §4): Sylvester's identity, by which Bareiss' divisions leave nothing, tried and not proven, so `exact.solve` asks its answer when it runs; that a prime passes what `prime` says, proven in 12 s and 43 s in a program that factors, so it is in that document and not in the library (item 2 of the plan); ~~a loop with an invariant that never goes round (`loop-that-never-goes-round`)~~ **built** (`TestALoopThatNeverGoesRoundKeepsItsWord`); a table of numbers of any size stored into makes a new number each time, where by hand the old one is written over; the kernel of a matrix over the integers, which `balance` would take in the place of its fractions; Lehmer's gcd, for which no program has asked;
- **the files' findings** ([world](../../gauntlet/results/world-2026-12-26.md) §5): a record's field that names its module's own set, in a library's header; `sort.places` by `order.compare_strings` on Windows, "a loop in a formula"; a counter with no upper end refused by the operations of `lang`, which no program wrote; a page's message for a library that has a part for other hosts alone; the scan of a folder on Windows 1.8 times Go by hand, not profiled; Linux, not run;
- **the servers' findings** ([servers](../../gauntlet/results/servers-2026-12-26.md) §5): ~~a library's function that says `receive M` of a set it is given~~ **built** ([0334](0334-a-function-may-receive-a-set-it-is-given.md)); what an `'some` in a table holds, known by its stores alone, a place of `'none` holding 0 (the 0 is read by nobody, so what is proven may take it as any one u of what is stored, and the join of the cells leaves it out; that holds once two things stop reading it: equality of two variants, which compares what `'none` holds, and the prover's word on a table's cells, which must say u and not 0, or a place of `'none` proves anything); an invariant's upper end, which the intervals do not read; a table of `'none` read above its first store, refused with a message that names no set;
- **the set parameter's findings** ([setfamily](../../gauntlet/results/setfamily-2026-12-29.md)): an entry's table of pairs cannot be handed on, `fn first(t ∈ Array(Int × Int))` given `b ∈ Array(Int × Int)`, "a table of rows of 1 values"; a claim on a value that nothing uses is not asked where the value goes round a loop, `b = f(a)` with a ∈ N at `x ∈ Int`: no answer is wrong by it;
- **a family proven once, where it is written** ([ADR 0313](0313-a-proof-at-texts-is-a-proof-at-every-sort.md), "Why not"): S a sort of its own with a predicate for "is in S", so that `push(S, …)` is proven whether called or not and no member again. It needs invariants sought of the predicate, `t[k] ∈ S` kept by a loop. **Next** after the batch, measured on `list`, `ring` and `sort`
- **a table past a mebibyte on Windows** ([heapkept](../../gauntlet/results/heapkept-2026-12-31.md)): asked of the system at each request and given back at each release, about 150 µs a mebibyte, twice what filling it costs; the process heap has no setting for it. A list of blocks of our own by size, in Σ_OS's `region` and `release`, would do it with no pass changed. It waits for a program whose profile shows it;
- **the list of any set's findings** ([anyset](../../gauntlet/results/anyset-2026-12-29.md)): `"item " ++ decimal(i)` makes two texts, the number's and the whole, on Windows as on Go (four million of them take 0.47 of Go's time there since [deadlist](../../gauntlet/results/deadlist-2026-12-31.md)); a set whose end is known when the program runs, `0..m - 1`, given to a header, which the heap and a sort of places ask for;
- **the growing list's and Prolog's findings** ([growlist](../../gauntlet/results/growlist-2026-12-26.md) §4, [prolog](../../gauntlet/results/prolog-2026-12-26.md) §6): ~~a text stored is not known to be there~~ **built** (`ir/textno.go`), ~~a record that holds a table is not lent and written~~ **built** ([0310](0310-a-table-in-a-record-is-written-where-it-lies.md)), an empty table of records has no columns (each in `gauntlet/notbuilt.txt`); `g[i] := f()` where f stores into g is refused, and is well where the value is named first; a machine of twenty cells changed in the arms of its conditionals compiles in more than 25 s, half of it in the measures of termination, and has not been made small. Two are mended: a loop over what is known is run beside a cell that is not, and rules and Prolog in one program compile in 23 s where they did not in 110 ([modular](../../gauntlet/results/modular-2026-12-26.md));
- **the views' findings** ([views](../../gauntlet/results/views-2026-12-26.md) §3, §5): ~~a table lent `inout` to a host's statement is never given back on windows~~ **built** (`TestABufferLentToAStatementIsGivenBack`: the 18 declarations of a host that returns nothing); **for hamza**, `oro build` accepts a windows `main` that never gives back a `GetDC`, where `oro gen` refuses it, since `main` ends by leaving the process;
- **the network's findings** ([libnet](../../gauntlet/results/libnet-2026-12-26.md) §4, [naturals](../../gauntlet/results/naturals-2026-12-26.md)): anything but GET, headers of the program's own, a body read by parts; **on Windows a page is waited for inside the call**, so the program's other processes stand still, until a function can be kept there; an https page that sends to an http one is untried;
- **the audit's findings** ([libaudit](../../gauntlet/results/libaudit-2026-12-26.md) §4): ~~numbers read from a text, a table with names for keys, a date read, a text's parts, the shortest road itself, `Monoid`, `Semiring` and `Codec` in a module~~ **built** (`int.read`, `names`, `calendar`, `text`, `next/road`, `algebra`). Left: two numbers that give `random.seed` one state are not shown not to be; a ring's laws are asked of no record given to `matrix`;
- **the search of `main`** ([decidedonce](../../gauntlet/results/decidedonce-2026-12-26.md)): searched once whole, and once more where its definitions are kept as functions, whose loops have other names;
- **the orders' findings** ([orders](../../gauntlet/results/orders-2026-12-26.md) §1, §4): an order drawn parts nothing that a host's function does, brings no message for later before its time, and draws no crash the program did not write; **for hamza**, whether of two messages for later to one process the one due first arrives first, which the meaning does not promise and the book's `in-order` rests on;
- **a map answered by an entry point on windows** is refused by the verifier, W5, where it should be said that C has no map to be given;
- **Win32**: one function declared at two C types and both called is a clang error, "invalid redefinition", and no refusal of ours; **a variant that a target's module declares cannot be matched by a program**, where a library's can, so an event of the console is a number and three readers ([wineight](../../gauntlet/results/wineight-2026-12-26.md) §5); three drafted functions answer a `HANDLE` whose failure nobody states (`dciman`, `rpcdcep`, `winsplp`); a telephone's handles, `HLINE` and `HPHONE`, are plain numbers, so nothing makes a program close one; the quotations of the evidence are held to their pages by nobody: eleven of the sixteenth stage's were not the page's words and were mended, and the stages before it were not read again ([winsixteen](../../gauntlet/results/winsixteen-2026-12-29.md)); a raw "next" of six more lists answers 0 for the end and for a failure; about 1,800 functions are refused for want of what their headers leave unsaid;
- **the library**: ~~a heap out of a whole table (Floyd 1964), a key that changes while it is in a heap, a stretch of a Fenwick tree by inverses~~ **built** ([holding](../../gauntlet/results/holding-2026-12-27.md)), and `heap.of` used by Huffman's code ([libmore](../../gauntlet/results/libmore-2026-12-28.md)); union by size measured and left out; `road` tried with `keyed` and not kept: 33 lines shorter, its search stopped after 207 s ([pieces](../../gauntlet/results/pieces-2026-12-27.md) §5); sets of a union linked by size, whose joining was not proven in 60 s; whether a grammar can be read backwards, layout, more than 32 faults of one text, the parentheses of a rule of their own ([grammar2](../../gauntlet/results/grammar2-2026-12-27.md)), a repetition of what may match nothing; the star of a closure where no law removes it, rules of more than three names and with `not`; ~~a CSV file read a piece at a time~~ **built** ([pieces](../../gauntlet/results/pieces-2026-12-27.md)), that its rows are the whole's tried and not proven, and its rows of a page's `Blob` not there; that `top` leaves nothing out and `run` says nothing of the groups after; `first`, `last` and `from` of a state; the width of letters of two places.
- **the certificates' findings** ([winthirteen](../../gauntlet/results/winthirteen-2026-12-27.md) §Walls): ~~168 functions of printers wait for a library whose name does not end in `.dll`~~ **built**: a `lib` is a file's name as Windows' loader reads it, `.dll` added where it has no dot (`TestALibrarysFileIsNamed`), and 67 functions more are drafted, `winspool.drv`'s and `bthprops.cpl`'s; ~~no evidence says yet what ends a printer's handle~~ **built** ([winfourteen](../../gauntlet/results/winfourteen-2026-12-27.md)); whether a chain's engine keeps the stores it is made of, which no page says; ~~`CryptQueryObject_file`'s three numbers; 13 functions that wait for a row of what they read~~ **built** (the same); six whose pages leave something unsaid or whose shape does not fit, `CryptXmlOpenToDecode`, `CryptXmlOpenToEncode`, `CimCreateFile`, `CertFindSubjectInSortedCTL`, `CryptSetKeyIdentifierProperty` and `WSAGetQOSByName`; `CommitSpoolData`; which fields of a printer to watch, a record that holds a table of records; a function that takes a handle and answers one, `FreeSid`, whose answer counts as part of what was taken, so that no program can ask whether it is NULL; the texts given to `winspool`, not settled in `lends.tsv`; a loop that goes on by a definition's claim, `last`, not proven to end unless it carries a count too;

**From the library's vocabulary** ([algebra](../../gauntlet/results/algebra-2026-12-26.md) §4, [givensets](../../gauntlet/results/givensets-2026-12-26.md)):
- **a number that is no double, where a header says F64**: `x + 0.1` of an integer is given to `y ∈ F64` and computed exactly; its grid is not asked, and nothing false was got from it. A set of doubles asks its ends, and a set of fewer digits its digits;
- **a sum of an unsigned word and a signed one, trapped**: under `-checked` an operation computed on residues whose integer nothing proves in the word is refused, having no checked form ([unprovenresidue](../../gauntlet/results/unprovenresidue-2026-12-29.md)). Computed in two words and taken down with a trap, it would have one;
- **the compiler as one walk**, a body evaluated and proven in the same pass: tried four times ([oneval](../../gauntlet/results/oneval-2026-12-28.md), [onewalk](../../gauntlet/results/onewalk-2026-12-28.md), [held](../../gauntlet/results/onewalk-held-2026-12-28.md), [big](../../gauntlet/results/onewalk-big-2026-12-28.md), [host](../../gauntlet/results/onewalk-host-2026-12-28.md)) on the branch `onewalk`. The design holds and what it writes runs as fast; 16 of 38 whole programs are taken, on Go alone. In its way first: `sort.by`'s proof grows to 312,000 formulas there, where today's prover proves it;
- ~~a false law is refused slowly~~ **built** ([runfalse](../../gauntlet/results/runfalse-2026-12-29.md)): a claim is run before its proof is sought and beside it, and one that a run is false at is refused with the values. Left of it: a claim that is true and has no proof is still searched to the end; after the refusal the program is compiled again for its other refusals, which takes the sieve 27 s more; a run that meets a body compiled apart draws its answer, where it could go into it; and the values are not made smaller, `n = 43` where 10 is the least
- **a loop run while compiling keeps all it made** (2026-12-27): `examples/num/brake.oro` with a hundred rounds in place of six takes over 3 GB, main's compiler as the next; and `brake`, its bodies apart, meets a quotient the notation's run does not compute, and is compiled whole;
- **a map given as a parameter is listed at each `len` in the browser**, having no count of its own ([jsmaps](../../gauntlet/results/jsmaps-2026-12-27.md));
- ~~a set of records narrowed twice (`set { m ∈ Monoid(S) : … }`)~~ **built** ([setops](../../gauntlet/results/setops-2026-12-28.md)), with `∪`, `∩` and `∖` of every kind of set;
- ~~a law said once~~ **built** ([laws](../../gauntlet/results/laws-2026-12-28.md)). Left of it: **an operation over a set with a condition** (`fn(a ∈ Even, b ∈ Even) (Even) pure`) is asked to stay in the set at every element of 0..8, the even numbers' condition not assumed of a and b (`core/read.go`, the arrow's claim), so a right one is refused; an arrow named (`set Op = fn(…) (Int) pure`); a `case` in a set's condition or a program's `ensure`;
- **from hamza's reading of `algebra` and `fold` with the book's session** (2026-12-27): `by` and `top` are folds with `open` alone, and are refused by a stage in the words of the library (a stage could ask `open` alone, and be defined for each); a claim over `t` wants `array { t[i] : … }` written out; `fold.of` is of numbers alone and its comment says any way; a refusal inside the library names the library's line, which a header that asks would mend, `by`'s key first; a loop that ends on `i == len(t)` loses the sum's bound, and the sum is held as a `*big.Int`; a law of two equations under one ∀ of three is not used in a proof; `made`, `added`, `together` and `there` are `pub` and the module's own;
- ~~the laws of `|`, `&` and `⊕`~~ **built**, of numbers of any width ([onebit](../../gauntlet/results/onebit-2026-12-28.md)). Left of it: a law with a shift in it, or with `+` beside a bit operation, past the ranges whose cases are tried;
- a program that defines `any` cannot write a record's set in a header; `P.n` of a constant record is "not imported" in its own file;
- **a claim beside an associative law** had not ended after 300 s, and has no limit; through a lemma of plain numbers it takes 0.4 s;
- `Codec` for `base32law` and `base64law`.

**What a C struct owns** ([ADR 0305](0305-a-c-struct-owns-what-its-parts-own.md), [structowns](../../gauntlet/results/structowns-2026-12-27.md), 2026-12-27) is built: a claim is said of a part, and a number that names a thing is a kind. **Win32's handles** are built with it ([ADR 0306](0306-what-a-call-gives-it-gives-where-it-succeeded.md), [handles](../../gauntlet/results/handles-2026-12-27.md), 2026-12-27): `CloseHandle` takes one, forgetting it is refused, and a call gives where it succeeded.
What another function than `CloseHandle` ends is a kind of its own, 114 of them ([hkinds](../../gauntlet/results/hkinds-2026-12-27.md)). Left: the order of two ends said beside a condition (the filtering platform's engine closed before its lists is accepted); a second count of one handle (`AddRefActCtx`), and what a thread is left in (`ActivateActCtx`); the functions whose pages do not say whose the handle is (`DsBind…`, `rtmv2`, a remote machine's `HMACHINE` and its 80 functions; the list is in [the README](../../gauntlet/stdlib/win32/README.md)); 23 kinds with an end and no maker; and a handle a library keeps until later (`SetThreadpoolWait`).
Beside it: `SOCKET` as a kind, none of whose numbers is −1; an `Option` of a number that names a thing in a struct or in a cell the host's functions share, `implicit` of one, and a callback given one, each refused.

**An answer that no caller reads is answered all the same** ([jsonplaces](../../gauntlet/results/jsonplaces-2027-01-02.md), 2027-01-02): a record of 60 fields of which a program reads six goes through each function between them, where its parts fell away when the call was written out. LLVM drops them, so what it costs is text (`win/logons.oro`, 3.4 times), and on Go the answers. Which are read is a least fixed point over the calls.

**A definition lent a map is written out at each call** ([ADR 0336](0336-a-body-answers-what-it-leaves.md), 2027-01-02): 24 of the 376 calls that lend something in the corpus. So is a call given the same table to read as well, and one of a body that leaves another table in the place than it was given, `b := array { … }`. A cell that a kept function writes too is read before the call and written after.

**A definition's body compiled once** ([closedwin](../../gauntlet/results/closedwin-2026-12-27.md), [bodyowner](../../gauntlet/results/bodyowner-2026-12-27.md), 2026-12-27) is opened at its calls where its header, as inferred, cannot say what holds:
- **what a body takes, said by a `Bool` or by two numbers together**: one number says it ([handleowner](../../gauntlet/results/handleowner-2026-12-29.md)); by another, or for what is held in a table or the program's state, the body is opened;
- **an integer of any size that a call hides the bound of** stays one in the entry ([claimhull](../../gauntlet/results/claimhull-2026-12-30.md)): `map/words` on windows holds a count as a numeral, its functions apart, and in the word when what it calls is opened. The question is asked where it is never true; asked earlier, it opens the functions of programs whose integers are their own, three times the compile of `text/expenses`. Wanted: the call that hides it, and it alone;
- **a text joined in a closed body** is written out at each place: `traced`'s `follow`, 1,286 lines to 2,849;
- **what a caller knows of a text or a value it gives**: `nulfree(name)`, `scalar?(src[i])` where a word begins, `m` divided by `p`; a header would have to state it, and nothing seeks a premise as a body's answer is sought;
- **the payload of a variant a body answers, where 0 is not in its set** (`'ready(5..90)`): the caller is told "the set or 0", the slot's zero where the tag is another's, and not that the tag's own is in the set, which the header's formula says ([wholecondition](../../gauntlet/results/wholecondition-2026-12-30.md));
- **two reasons that name no body** open all a function calls: a table's storage asked at two widths is said now, naming the two calls ([ctables](../../gauntlet/results/ctables-2026-12-31.md)), and it still names no body.
**What a function compiled once answers, in the run of what is proven** (`eval`'s step, 2026-12-27): a table of records it answers is a table for each field, all of one length, and the text of the caller does not say
which of the answer's tables are one table's. The run had made them up apart, and called three right proofs of `files/copy` and `files/ls` false on Windows. It makes them of one length half the time now, and says nothing of an index inside
one and past another (`TestTheTablesOfAnAnswerMayBeOne`). So it cannot see a proof that takes the length of one table of an answer for that of another. The text of a call should say which tables are one's, and the verifier ask it.

**A table of texts chosen in one arm, beside a constant table or `'none` in the other**, is given back by nobody on Windows where the program is compiled whole ([closedwin](../../gauntlet/results/closedwin-2026-12-27.md), 2026-12-27): the constant one is made once, before the loop, so it is not the arm's to give. Answered by a body compiled once it is given back ([bodyowner](../../gauntlet/results/bodyowner-2026-12-27.md)). A table of numbers in that place is copied (`ir/contract.go`); a table of texts should have one owner more where it is handed over, `share-table`, as one a message holds has, and its last owner ends it: O(1) where a copy is O(n), and nothing for a constant. The same step would take the place of the copies of tables of numbers.

**From the fifteenth round of Win32** ([winfifteen](../../gauntlet/results/winfifteen-2026-12-27.md)), two right programs refused. A host function that says `ensure (r >= 0 ⇒ t ↦ _)`, t of an `implicit` kind: on the path where it failed the compiler writes `free` itself, and then refuses it as an end of what was not given (ADR 0292 with 0306); the one place an end is written must ask the condition of the gift. And on `windows` alone `even(w[2:len(w)])`, `len(w) % 2 == 0`, does not follow where the maker ensures a value of `w[len(w)-2]` too; the cause is not found.

**From VARIANT and SAFEARRAY** ([winvar](../../gauntlet/results/winvar-2026-12-28.md)), one right program refused: a remainder of a length proven in a small program and not beside another's loop. Declared nowhere, eight: `SafeArrayAllocDescriptor`, `AllocDescriptorEx` and `AllocData`, whose bounds the program would write; `DestroyData` and `DestroyDescriptor`, which leave half an array; `PtrOfIndex`, an address with no end of its own; `GetRecordInfo` and `SetRecordInfo`, `IRecordInfo` being undeclared.

**A table whose words are moved about in it gives none of them back** on Windows (`ir/share.go`, [shares](../../gauntlet/results/shares-2026-12-25.md)): `w[n] := w[i]`, a sort's or a list's made compact, on main too. A share at each move was argued too dear and left out; measured on 2026-12-27, 60 insertion sorts of 1,000 words: 163 to 181 ms and 5.1 MB lost as it is, 244 to 321 ms and 24 KB with the shares (`PlantSortShares`). Neither is right. A sort is a permutation, which changes no owner and owes no count: with x taken out, the table has ONE HOLE, a move fills it and opens another, and x is put in the last. That is a claim on the state of the table (middle-research), the hole's place a loop variable's; and where it is not proven, `w[n] := w[i]` of a list made compact, a word is of two places and the share is owed. **Derived since**: such a table has one hole, and a sort then gives its words back with no count and no code ([ownership-research](../ownership-research.md), "A table with one hole").

**A table of tables loses its rows** where a body answers it, `examples/table/sudoku.oro`'s nine (the run with storage, bodies apart, 2026-12-27); what the whole form does is not known, its run never coming to an end in that judge.

**From the book, 2026-12-26** (B84): 390, a store that `k ↦ b` forbids is dropped as dead before W19 looks, so a wrong program is accepted, and does no harm.

**From the numbers' texts and Windows' processes, 2026-12-27** ([formatnums](../../gauntlet/results/formatnums-2026-12-27.md), [wintwelve](../../gauntlet/results/wintwelve-2026-12-27.md), [winthirteen](../../gauntlet/results/winthirteen-2026-12-27.md)):
- **a loop that divides by a base known only as it runs** has no close bound: with b in 2..36 it ends in 62 rounds, and 2⁶² is what is known; the logarithm of a quotient's descent, asked of the base's least value;
- **the bytes of two texts one after the other are a text's**: V is a submonoid of B\*, and it is not known of a table written in two parts; and `utf8_valid(t)` is asked as it runs where every entry of t is below 128, though `utf8_decode(t)` is taken there;
- `hex.decode` checks its letters and then reads them, two passes where Go makes one; `places`, `sixties` and `sixtieths` of `lib/num.oro` grow a text at its front, a copy each time, as `in_base` did: a `++` whose left part is new and whose right is the text grown is not made in place (ADR 0295 does the other side);
- **a loop that remembers a place, `last`, is not proven to end** unless it also carries a count, though its claim is enough; the smallest program is in winthirteen;
- one form of `CreateProcessA_on` that carried `(p, bad, r)` out was refused, and three smaller programs of its shape are accepted: the cause is not found.

**A notation whose text holds the program's expressions** ([0304](0304-a-notations-text-may-hold-the-programs-expressions.md), built): not in a segment yet, a `case`, a `try`, another notation's block; the tools that rename, colour and look for the unused do not ask the notation where its segments are.

**An integer given where a grid is wanted**: `fn g(x ∈ 0..9) (set { k ÷ 10 : k ∈ 0..90 }) { x }` is refused, and each of those integers is a number of tenths.

**From the library's owed tests and times** ([libowed](../../gauntlet/results/libowed-2026-12-26.md)): **(1)** a table read once by columns whose texts are each a block of the heap: `int.read` over a million texts is 1.75 times Go's on Windows and level over a thousand; Go keeps a text's length in the table, Windows in front of its bytes (the memory model, reasoned and not counted). **(2)** an empty rule's table as an arm, on the plain JVM: its loop counts in a `long`, and javac refuses it. **(3)** `examples/access/who.oro` is 96 s from an empty store, 77 of them the invariants sought of `main`, into which everything is opened. **(4)** a program run by no test: `expenses`. Five more are in [notbuilt.txt](../../gauntlet/notbuilt.txt).

**From a list by cons** ([conslist](../../gauntlet/results/conslist-2026-12-29.md) §5, 2026-12-29; the first is asked by [notbuilt.txt](../../gauntlet/notbuilt.txt)):
- a number that only a claim keeps in the word is held in arbitrary precision, and refused as an index: the intervals choose how it is held, and do not read the claims.

**From reading JSON** ([jsonread](../../gauntlet/results/jsonread-2027-01-01.md)):
- **a grammar's machine turned into code**: `grammar.parse` runs rules that are known while compiling by fetching each instruction from a table, 57% of `json.read`'s time, and less since a choice looks ahead ([ahead](../../gauntlet/results/ahead-2027-01-01.md)). It is Futamura's first projection, which [tower-research](../tower-research.md) §3.5 says staging already is, and is not here because the place in the rules is not static: it is, though, one of finitely many
  (Jones, Gomard and Sestoft 1993, "the trick"), so the loop's turn is a `case` over the places a loop or a return can come back to, and from each the instructions are run while compiling up to the next such place. Only rules on a cycle need the stack ([jsongrammar](../../gauntlet/results/jsongrammar-2026-12-17.md)). To be judged by the prover's time too, whose loop then has an arm a place.
- **a way that alone may begin with the byte there needs no place to go back to** ([ahead](../../gauntlet/results/ahead-2027-01-01.md)): no other way would match, so a value of JSON would be chosen with no stack.

**From a loop's end asked of the prover** ([ADR 0329](0329-a-loops-end-is-a-claim.md), [ends](../../gauntlet/results/ends-2027-01-01.md)):
- two numbers in order on one way, `(f + 1, 0)` or `(f, k + 1)` chosen before the `again`: one program, `graph/touched`.
- **what a remainder's test says of the number** (the book's finding 424): `loop x = n { x % 2 == 0 -> again(x / 2); else -> x }` from n ≥ 1 is not proven to end without `assert 1 <= x`. In the arm x is even and at least 1, so at least 2, and x / 2 is at least 1 and below x. That is the product of intervals and remainders (Granger 1989): under x ≡ c (mod m)
  each end of x moves in to the nearest number that is so, lo to lo + ((c − lo) mod m). An arm has a name of its own (a π) for what its test compares, which is x % 2 and not x, so x needs one there, and with it the text of every program that tests a remainder changes.

**From verdicts kept on disk** ([verdicts](../../gauntlet/results/verdicts-2027-01-01.md)):
- **what it is to be an element of a table that is a rule**: `sort.by(array { k : k ∈ 0..n - 1 }, …)` is not proven where it is written, for `v ∈ elems(t)` of a rule has no term, and it is proven at each call, where the table is made first. Two definitions, `files.by_name` and `relation.turned`. By the meaning it is ∃ k ∈ 0..n - 1 : v = e(k), which
  the prover is weak at, so a name for the rule with its entries for a law is the likely form;
- **the printed functions on disk**, and what the kinds of a definition are found to be: a second compile still stages each definition once to ask its kinds, 0.2 s of `json/tasks`' 3.7;
- a value of the wrong kind in an arm that no call takes is not told, `if k == 2 { len(x) }` with x an integer and k given as 1.

**From the sort of any set** ([sortany](../../gauntlet/results/sortany-2026-12-29.md), 2026-12-29): the second buffer of `sort.by` begins as a copy of the table, 6% of sorting integers on Windows. Nothing reads what it began with, and the compiler does not see that across the exchange of the two buffers (`ir/fill.go`'s theorem is of one). A table of a host's own texts, `strings.Fields(s)`, is given to a function of any set with the set written, `n(go.bytestring, strings.Fields(s))`: a set of the host's that is no kind is not found by itself.

**From four containers that are each one record** ([onerecord](../../gauntlet/results/onerecord-2026-12-29.md) §4, 2026-12-29; the first two are asked by [notbuilt.txt](../../gauntlet/notbuilt.txt)):
- a set given a record of functions is not read where that parameter stands behind, `fn f(q ∈ One(m), m ∈ Way)`: so `fenwick`'s functions say `ok(q, size, m)` in a `where`;
- a copy of a table that is a part of a record is not known to be the part, so `heap.push` asserts it;
- a refusal says `q < len(q.items)` for `q.size < len(q.items)`;
- `ensure t' == t` of a table nothing touches is refused, and its elements said one by one is proven;
- the laws of a way over 0..99 are asked case by case at every use, a million for the grouping of three: 18 s for a small program, and 0.6 with 2^32;
- the heap's proofs from an empty store cost 17 to 31% more on Windows than when its parts were lent apart. The cause was not found.

**From a target made outside the compiler** (the raylib session's GLSL, its walls 23 to 38, 2026-12-29; two of them are asked by [notbuilt.txt](../../gauntlet/notbuilt.txt)):
- **a target cannot say how near an operation is**: GLSL's `a / b` is within 2.5 units of the last place and not `a ÷ b` rounded, so that target has no division;
- **what is known of a double**: a `where` that bounds one is not read by a rounding; a loop that doubles one is unbounded;
- **tables given to C** ([ADR 0323](0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md), [ctables](../../gauntlet/results/ctables-2026-12-31.md)): a table of records of **several C types**; a table of records held side by side from its birth, where the copy at a call is seen to cost; a host statement lent **two** tables (ADR 0070), where a function that answers may be; 22 that read one and whose page does not say it is not kept (`Polygon`), so the copy laid out at each call is given back by nothing, 1 KB for 100 points ([pointtables](../../gauntlet/results/pointtables-2026-12-31.md)); arrays of wider integers, which could say `Array(INT)` (`ExtTextOutW`'s `lpDx`);
- **the IR's text** writes a type `num` that ir.md §4.1 does not list. (It has no names of parameters, and will not: a name binds and means nothing, so two programs that differ in it alone have one text; what a host sets by its name is an operation of the target's, `pub fn ms() (0..2^24) pure { host expr "ms" }`.)
- an operation that a claim's or a program's `mod` or `^` is made of is not asked of a target with its own printer: `x mod 3` is accepted where `%` has no `realize`, and the printer meets it ([sixgaps](../../gauntlet/results/sixgaps-2026-12-29.md));
- a `case` whose last arm goes round a loop (`again`) must have an arm for every constructor, those its value's set leaves out too: an obligation before a jump is not built.
- the functions of any number of arguments that the survey of Win32 leaves out (`wsprintfA`), whose format decides its arguments' types, a claim of the format nothing says yet ([raylibwalls](../../gauntlet/results/raylibwalls-2026-12-29.md)).
- **a refused proof of a sort takes longer than the proof**: five mistakes made in `sort.by` (the order turned round, a turn too few, an invariant, a loop's fact and an `assert` left out) are refused in 14 to 36 seconds, eight compiles side by side, where the right one is proven in 6 (2026-12-31). The four to five minutes said here before were with one of the
  prover's own rules taken away (`TestASortsProofIsLazy` and its two neighbours, cmd/gen), which no program does. Where the time goes is not read yet;
- **the book's findings 397 to 404** (docs/book/README.md, 2026-12-29), of functions by the cases of their set and of targets with a printer of their own.
- **what reading the whole compiler found and is not mended** ([pairsjoined](../../gauntlet/results/pairsjoined-2026-12-30.md), 2026-12-30): on Go `(a * b) % m` works out again the remainder `bits.Div64` gives, a multiplication and a subtraction beside two divisions; that it also asks `h % m < m` costs nothing, Go's compiler leaving it out (read in its assembly).

**From what the library needs to leave `next`** ([leavingnext](../../gauntlet/results/leavingnext-2026-12-31.md), 2026-12-31; its seven questions answered, [ADR 0326](0326-the-library-leaves-next.md), [leaving-next-research](../leaving-next-research.md) §6):
- `t == array { }` is refused where t is a table of pairs whose length is the run's.
- `show.text` of a record that holds a function is refused with the set's name left blank.
- `result.err_map`'s laws are run and not proven.
- **the set that a definition's result is in is not known where the call is written out** ([leftnext](../../gauntlet/results/leftnext-2026-12-31.md)): `fn rests(…) (r ∈ Array(0..99))`, proven at its definition by its loop's ∀, is refused as an argument of `Array(0..99)`, *not proven here*, unless its `ensure` says the ∀ too. `ev.in` keeps a number's range and drops a table's set. What is to be known is that the value answered is in S, so that no part of S is asked of it again (`tableIn`), and only to the end of the region the call is in: `f(t)` may answer t itself, in S under the `where` that an arm's guard gave. First a count: how many of the questions `tableIn` asks are of such a value.
- lines 5 to 7 of the research's §5: `http` (`web` until 2027-01-01, named by hamza); `show`, `json`, `csv`; and what lacks a second program.
- owed a quiet machine: the times of `keyed`, `stat`, `compare`, `ways`, `rules`, `split`, `utf16`, `json` and `calendar`, and again those of `heap`, `fenwick` and `texts` at their new sizes; `parsing` repeats its input.
