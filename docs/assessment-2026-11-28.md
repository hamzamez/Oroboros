# Assessment: the plan of 11-26 done to its item 6, the check 42 → 26 minutes, the Go library's first night

2026-11-28. Deliberately **not** an ADR. It follows [assessment-2026-11-26](assessment-2026-11-26.md).

Written at **29 commits in two days**, this the 30th, the rule's limit (CLAUDE.md: "an assessment at least every
ten days or 30 commits"), during the night hamza gave to the Go standard library ("for this night,
you are going to work on the go standard library … what needs a choice or a decision or a wall set
it aside, everything else add it"). The round wrote **9 ADRs** (0179–0187), **26 result documents**
and **three research notes** (sortensure, templates, order).

> **Short answer: items 1–6 of the last plan are done, with 3′ added and done, and item 8 added
> (why a host is faster). The check takes 26 minutes where it took 42. Then the Go standard library:
> the coverage tool read 10 packages, 314 of 590 names declared (53.2%), and reads 30 now, 956 of
> 1,125 declared by hand (85.0%),
> each package's algebra first and a program for each, its laws printed and compared with
> hand-written Go. Seven batches, twenty-one packages new or completed. One wrong answer found and
> fixed: a host's pair in a one-value position was cut to its first component. The decisions the
> library meets are set aside for hamza (§4), not built in passing, after one false start that hamza
> stopped (§3.4).**

## 1. What the last plan asked for, scored

| # | item | outcome |
|---|---|---|
| 1 | a claim above the word decided uniformly | **Done** (ADR 0179, claimabove) |
| 1′ | `-accept -retest` | **Done** (retest) |
| 2 | `Preorder(S)`, the merge, `sort.by`'s law | **Done** to the rank's guard (ADR 0180, 0181; preorder, merge, rankrange); the `ensure` with the run table, item 7 |
| 3 | `mod`, the 26 closure templates | **Done** (ADR 0182; templates, fits, jschecked, coercions, hosttype, recognizer) |
| 3′ | a program outside the repository with two library modules | **Done** (ADR 0184, fragments) |
| 4 | `^` an IR operation | **Done** (ADR 0185, powers) |
| 5 | equality the diagonal; the order on strings | **Done** (ADR 0186, 0187; eq, order) |
| 6 | chapters 5–7, every limit citing its decision | **Done** (chapters) |
| 7 | the run table, binary search, the plan in force's items 5 and 6 | **Not started** |
| 8 | where a host is faster, why | **Added** (hamza, 2026-11-27); two findings recorded (order, chapters) |

**Off the plan**, each at hamza's word: the check shortened (checktime-2026-11-27) and the Go
library (the seven golib results).

## 2. What this round established

### 2.1 A host library is an algebra with a checked boundary

The method is ADR 0022's, made routine (golib-2026-11-28 §1):
1. **The algebra first.** Each package's header states the sets, the operations and the laws:
   Clean a projection, Split a factorization, a Hash a monoid action, a CRC affine over GF(2),
   base64's E injective with D its left inverse, a byte order a pair of inverse bijections, a
   RangeTable a set and its predicate χ, a SectionReader a restriction, a Root a capability.
2. **The declarations by hand**, every claim beyond a type read in Go's source.
3. **The check** against the survey (functions, methods), the manifest (interfaces, and now
   variables), each entry's planted mistakes caught.
4. **A program whose sections are the laws**, its expected output hand-written Go calling the real
   package in the same order.

The lengths are theorems where Go's code computes them, such as 4⌊n/3⌋ ≤ EncodedLen(n) ≤
4⌊(n+2)/3⌋ for every base64 encoding. Each domain is the preimage of the word, and each `where`
is the bound Go's unchecked indexing needs.

### 2.2 The checker learned the library's vocabulary

The hand check had been written for the packages it was first used on. The new packages met six
gaps, each in the checker's own reading of Go and each fixed there:
- the unsigned widths;
- a statement method in an interface;
- a trailing issue number in the manifest;
- slices of named types;
- J's spelling of `_`;
- a value receiver reached through the pointer, which Go's method sets allow.

**A package variable is now checked against the manifest** (golib-tables): 273 of unicode's, and
every exemption written before. Each rule has a planted fault.

### 2.3 Measured, not argued, about the check

The check's wall is the machine's total work when the steps finish together (checktime-2026-11-21).
It had a pole: one differential case, `pow-big`, a skip whose build is run to confirm it fails. Its
compile spent a quarter of its time recomputing a pure function, and memoized, 1,469 → 322 s. The
check is 26 minutes, its steps within three minutes of one another.

## 3. Are we on the right track

### 3.1 The balance of effort

| | 2026-11-26 | **2026-11-28** |
|---|---:|---:|
| **compiler** (`core`, `emit`, `ir`, tests included) | 122,210 | **126,310** |
| of which tests | 30,892 | **31,665** |
| `core` / `emit` / `ir` | 33,789 / 44,458 / 43,963 | **34,490 / 45,442 / 46,378** |
| Oroboros written (`examples/`, `lib/`) | 3,809 | **3,932** |
| acceptance programs (`gauntlet/stdlib/acceptance`) | 794 | **1,329** |
| hand declarations (`targets/*.oro`) | 6,439 | **8,508** |
| overall | 32.1 : 1 | **32.1 : 1** |
| (`emit` + `ir`) : `core` | 2.62 : 1 | **2.66 : 1** |

`python gauntlet/balance.py 55eaa239 HEAD` reproduces it.

**The compiler's +4,100 lines are the plan's**: claims above the word, powers, equality, the order,
the templates. Tonight's library cost the compiler **12 lines** (the host product's fix) and put
**2,069 lines of declarations and 535 of programs** in their place. That is the parasite thesis
measured: a package is a page of data and a program, not compiler work, once the language has its
forms.

### 3.2 Precision and performance

- **Provability**: unchanged, **14,575 of 14,627** operations and **1,936 of 2,239** loops. Tonight
  added no corpus program; the acceptance programs are not in the sweep.
- **Compile time**: noted at 1.39× and 2.50× on loaded runs, not judged. A `-timing` run on a quiet
  machine is owed.
- **The check**: 42 → 26 minutes; an accept after it 3½ minutes.

### 3.3 Soundness: the round's findings

- **A wrong answer, found writing the codecs and fixed**: a call into a host's product in a
  one-value position was its first result. `fmt.Println(1, utf16.EncodeRune(r))` printed one unit
  of the pair. It is now refused, as the program's own tuple is; the emission is byte-identical and
  a planted fault prints the old wrong answer.
- **Two compiler defects worked around in declarations and recorded, not fixed**:
  - an untyped Go constant past the signed word was printed into an `int` (`uint64(crc64.ISO)` now
    spells its type);
  - a bare interface name in an `axiom` is stored unqualified, so the edge matched nothing. hash.oro
    had it, hidden by its `include`.

### 3.4 Process: five things

1. **I began extending `==` to Go's string.** That is a change to the language's diagonal, made in
   passing for a host library. hamza stopped it: "== is for the language, go has it own equal and we
   can access it". The library's programs use the host's `go.==` and `strings.Join`. A memory now
   says so (host-ops-before-compiler).
2. **Heredocs broke scripts again** (a quote, a `\n`). The memory's rule, the Write tool for a script
   with escapes, held each time it was followed.
3. **A sample too kind tests nothing.** base64's first sample was a multiple of 3 with no `+` or
   `/`, so padding and the URL alphabet went untested until it was replaced.
4. **A law misstated in a program was caught by the host**: NativeEndian's String is its own name,
   and a writer's minimum size is not a reader's. The reference is the oracle, and it did its job.
5. **The full check was not run after the library batches.** Each batch ran its own checks, the
   emission sweep of every program it could touch, and the hand checks; the full check is owed before
   the next accept.

## 4. What is left: the Go library's decisions, set aside for hamza

Each is a choice the algebra does not make alone, met tonight and not built:
1. **An iterator, `iter.Seq`** (strings' and bytes' Lines, SplitSeq, FieldsSeq): a function the
   program would call with its own `yield`, a range-over-func the language has no form for.
2. **A host function as a value** (`bufio.Scanner.Split(bufio.ScanWords)`): ADR 0053 item 5, and the
   host keeps the function past the call, outside ADR 0143's region.
3. **A callback returning a host error it must construct** (`filepath.WalkDir`): the λ returns
   `SkipDir` or nil.
4. **A precondition on a table's elements at a host's parameter** (base64.NewEncoding's 64 distinct
   bytes, no newline).
5. **A host map keyed by strings** (unicode's Categories and Scripts): the language's maps are keyed
   by integers.
6. **Reflection over Go values** (encoding/binary's Read and Write, cause D).
7. **A borrow a later call ends** (Buffer.Bytes, ReadSlice, Peek, cause C), borrow-research's open
   question.

**Answered** (hamza, 2026-11-28: "I agree to 1. a, 2.a, 3.a 4.a can't decide the others yet"), on the
options laid out that day, to be built when the Go library resumes:
- **1A, uncurrying** (built 2026-11-29, [golibseq](../gauntlet/results/golibseq-2026-11-29.md)). A Seq is (V → Bool) → (), so Lines : S → Seq is, by the exponential law, S ×
  (V → Bool) → (): declared with a callback parameter `yield ∈ fn(v ∈ V) (Bool) ordered`, ADR 0143's
  region, its template Go's range-over-func with `break` on false; the hand check accepts the
  declaration through the isomorphism. Not Pull (a coroutine a step), not a loop form yet (with the
  scope forms).
- **2A, a host function is a constant of its host type** (built with 1A): `set SplitFunc = host "bufio.SplitFunc"`,
  `fn ScanWords() (SplitFunc) pure { host expr "bufio.ScanWords" }`, a package variable's form; a
  program's own λ the host keeps waits on P4's `kept`.
- **3A, a callback's result `Option(error)`**, nil its niche (errors.Join's encoding): `'none` goes
  on, `'some(fs.SkipDir())` skips; no per-API sum.
- **4A, a precondition on a table's elements is a `where`** decided by the logic's array property
  fragment: NewEncoding's `len(a) == 64`, distinct as ∀ i < j : a[i] ≠ a[j] (sortedness's shape), no
  CR or LF; a literal decided by reduction. It meets logic3's owed quantifier with several binders,
  or is written nested.
- **Open**: 5 (a host map keyed by strings: a read-only host lookup recommended, `Map(String, V)` its
  own plan item), 6 (reflection: undeclared, a derived encoder researched), 7 (a borrow: a copy at
  the boundary, `lent` when a program pays for it).

The packages not yet reached are the rest of the 171: time, math, sort and slices, container,
regexp, the crypto digests, encoding/json and csv, net/url, html, mime, text/tabwriter,
go/token… Each is work by the method above until it meets one of these.

## 5. The next plan (for hamza)

In order:
1. ~~**The full check**~~ **done** (2026-11-28, from scratch, 878518da,
   [targetleak](../gauntlet/results/targetleak-2026-11-28.md)); no accept needed.
2. **The Go library, continued by the method**, package by package: time (Duration a ℤ-module,
   an instant a torsor over it), math (F64's finite functions, the NaN and ∞ edges a decision of
   their own, numbers.md), sort and container, regexp, the digests, encoding/csv and json, net/url,
   html, mime, text/tabwriter. Each meets §4's decisions or does not.
3. **hamza's answers to §4**, each then an ADR and its packages.
4. The last plan's item 7 (the run table, binary search) and the plan in force's items 5 and 6.
5. Item 8, each host's gap read by the algebra.

### Added 2026-11-28: why a library's host cells are still templates

hamza: "we were working on why host implementations still use templates, and we stopped at readAt". It
goes ahead of the items above, where the detour interrupted it
([golibos](../gauntlet/results/golibos-2026-11-28.md)). The rule: a library's host cell is the host
library's checked declaration where there is one, and a term over declarations where it is one; a `host
expr` is an unchecked copy of either. Go's os cells are converted but one. In order:

- ~~**T1. `os.ReadAt` on Go**~~ **done** (2026-11-28, [delta](../gauntlet/results/delta-2026-11-28.md)): a
  term, and the template it replaces was a wrong answer (a directory read as an empty file). The reducer's
  question answered: δ reduced a definition at every occurrence, 2ⁿ in the depth of calls, and it is now
  tabulated. Found with it, each its own step: ~~**T1a**, η for products copies what follows a sum's binding~~ done
  ([sumbind](../gauntlet/results/sumbind-2026-11-29.md): 2ᵏ, now linear, by three exact laws); **T1b**, `x'` in a program's `ensure` (ADR 0066 item 7), its programs
  ReadAt's two clamps; **T1c**, Shannon's expansion; **T1d**, the step limit's message;
  ~~**T1e**, a word at an unsigned argument with no conversion (W5)~~ done
  ([voidarg](../gauntlet/results/voidarg-2026-11-29.md)); T1a's program: four
  `os.ReadFile` cases in sequence on windows.
- **T2. The two compiler findings beside it**, the first done (sumbind), the second an unbuilt form set
  aside for hamza (set-aside-2026-11-28): a cell `fn p(e) { q(e) }` does not lower where `p = q`
  does; a segment lent inside a definition that lends a buffer and answers a product does not splice.
- **T3. `io.print_line` and `io.print` on Go** (built and taken out, set aside for hamza), `fmt.Println` and `fmt.Print`, declared and checked in
  targets/go/fmt.oro as variadics over `go.Value`, which the cells spell again.
- **T4. `go.text`**, itself a template, the maximal-subpart repair: written in J as windows' is, measured
  first, so when the machine is quiet.
- **T5. The JVM's and JavaScript's cells**: os nine each, io two, order's `compare_strings` one. hamza
  (2026-11-28) agreed to both halves' recommendation:
  - **JavaScript's** go to a Node layer, ADR 0039's split into ECMAScript, the browser and Node, with **the
    browser's note** (B): a page that handles events is the window procedure's Mealy machine, the first
    program a counter or a list run in Edge; it settles a function the host keeps (P4's `kept`), since
    `addEventListener` keeps its own; `fetch` and promises wait for ADR 0081.
  - **The JVM's** wait on the class-file prototype (Q9): a class file's host call is an owner, a name and
    a type, with no text to be a template, so converting them first could be thrown away.

### Added 2026-11-28: numbers in any base

hamza: "numbers in any base, I agree, put it in the list of primary documents". ADR 0188; its item 6 is
the order, [spec/numbers.md](spec/numbers.md) rewritten first; the sort, ÷ and `fixed` done (2026-11-29, [quotients](../gauntlet/results/quotients-2026-11-29.md), [rational](../gauntlet/results/rational-2026-11-29.md)).

### Added 2026-11-28: the check and the compiler's time, for a quiet machine

hamza: "put all of this on the plan, to be resumed when the machine is quiter, since measurments are
part of the deal". The detour it ends: the check as a memoized function, the instance, body, entailment
and analysis memos, the target leak and the check's memory budget (results of 2026-11-28). In order:

- **Q1. What one `oro-build` holds 4.2 GB for.** Three runs show about 4.2 GB in `oro-build`, one process
  in one of them; the program is not identified. One process at a time, under a memory cap.
- **Q2. A `-timing` run.** It answers: the noted 1.19× median and the 31 compiles at 1.5× or more, and
  Go's 2.20×, which nothing explains (analysismemo's correction).
- **Q3. The analysis memo on, or removed.** Off since 878518da, its key corrected
  ([analysismemofix](../gauntlet/results/analysismemofix-2026-11-28.md)), its 1.28–1.33× on render given up.
  On only if Q2 says the time is needed, with a check from scratch of its own; the comment of
  `analysisMemoOn` corrected with it.
- **Q4. The day's gains measured again**, paired, in one window: the body memo's 1.55×, the entailment
  table's 1.45×, the analysis memo's. Each was measured while the machine's speed moved by up to 4×.
- **Q5. The witnesses owed**: the closure of the body memo's cone; a finer planted key for the analysis
  memo, whose witness catches only a coarse one. And Houdini's memo's key (4 hits of 522).
- **Q6. What the passes rewrite, counted**, before an incremental analysis is tried again
  ([incremental](../gauntlet/results/incremental-2026-11-28.md), not kept).
- **Q7. The check's leftovers**: a run that outlives its session is stopped by nothing; `cmd/build`,
  `emit`, `core` and `cmd/check` outside Go's test cache; the collector (`GOGC=400`, −12% on two tests,
  its memory unmeasured).
- **Q8. `Target.Defs` written in place** by a compile (a library definition's result set replaced by its
  alias's). It costs the instance memo a hit and no answer. No measurement needed.

- **Q9. M2, a class-file printer's prototype** for the IR (android-research.md §6), on the gauntlet's
  kernels against Java source, on ART and HotSpot: version 50, no frames. It decides the JVM's half of T5.

**The next assessment** is due by the rule at 30 commits; 25 are made since this one. It waits for the
quiet machine only if fewer than five come first.

### Added 2026-11-28: the algebra and the need decide the order

hamza: "let the algebra and need decide the order same with everything in the plan and the not built".
It replaces the lists' own order, here, in the earlier plans and in
[not-built.md](decisions/not-built.md).

**The rule.** The items are a set under two relations. *The algebra* is a partial order, a ≺ b where b is
stated over a or its meaning depends on a's. *The need* is a predicate, a program that is refused, wrong
or cannot be written for want of the item. The order is a linear extension of ≺, the needed items first
among those ≺ leaves free, an item inheriting the need of what is above it. A wrong answer, or a check of
the compiler's own failing, is before all of them; a measurement waits for a quiet machine (Q1–Q8), and
so does what waits on one.

**Applied to what is open**: 1–4 have a need and come first; 5–7 have none, and only ≺ places them.

| | item | the need | ≺ |
|---|---|---|---|
| 1 | ~~T1~~, T1e, T2: the η-expanded cell, the lent segment; T1a, the product law; T1b, `x'` in a program's `ensure` | T1e, a program refused by W5, seen under a planted fault only; two spellings of one cell, one refused; four reads in sequence; ReadAt's contract a clamp on two targets | before every cell written as a term |
| 1′ | B, the browser's note and its first program | a primary target with no program | P4's `kept` before its handlers; before JavaScript's half of T5 |
| 2 | 1A–4A, the Go library's four answers | strings' and bytes' Lines, `Scanner.Split`, `WalkDir`, `NewEncoding`: not writable | 4A after the logic's several binders, or written nested |
| 3 | TinyRetroPad's body | a program of its own, half written | its struct forms and two segments before the modules that use them |
| 4 | a table of integers of any size, its note first | the tour's `prefix_sums` refused | free |
| 5 | T3 | none: an unchecked copy | free |
| 6 | ℚ (ADR 0188) | none: no program is refused for want of it | before `fixed`, F32, the transcendentals, exact interiors and based printing, all over the sort; unrelated to the run table, which is over ℤ |
| 7 | the run table | none | before `sort.by`'s `ensure`, and what leans on it |
| Q | T4, item 8's timings, Q1–Q9 | | a quiet machine |

**The table is derived again whenever an item ends or a
program asks for something.** The triggers of not-built.md are the need's predicate already; its **plan**
rows take their place from here.

### Derived again, 2026-11-29

Every decision set aside is answered (ADR 0189–0195). The same rule over what they leave to build. ≺ now has one relation
it lacked: **a declaration is stated over the default**, so ADR 0191's weakest default comes before every declaration
still to be written, or each is read twice.

| | item | the need | ≺ |
|---|---|---|---|
| 0 | ~~a place lent once, and a mode kept~~ ([modes](../gauntlet/results/modes-2026-11-29.md)); ~~a λ over a lent cell, and one that writes any cell at such a call~~; ~~a map's key that is no integer~~ ([mapkey](../gauntlet/results/mapkey-2026-11-29.md)) | wrong answers | |
| 1 | ~~ADR 0191 items 1–3: `↦`, the weakest default, a window's end~~ ([unwritten](../gauntlet/results/unwritten-2026-11-29.md), [window](../gauntlet/results/window-2026-11-29.md)) | `Peek` not writable; a claim forgotten is a wrong answer | before every new declaration; before `kept` |
| 2 | ADR 0192, `ordered` | counting the windows refused | after 1's reading of a call's footprint where it is wanted; its marker is the declaration's |
| 3 | ADR 0190 items 2 and 3: the zero, the bytes | `WalkDir`, `NewEncoding` not writable | after 1 |
| 4 | ADR 0194, `__chkstk` | a program with a large frame does not link | free |
| 5 | `kept`, `&f`, two segments of one buffer; TinyRetroPad's modules | a program half written | after 1 |
| 6 | the browser's layers, `kept` there, the counter (ADR 0193) | a primary target with no program | after 5's `kept`; the layers before T5's JavaScript half |
| 7 | T1b, `x'` in a program's `ensure` | ReadAt's contract a clamp on two targets | after 1, whose formulas are in an `ensure` |
| 8 | ADR 0189 items 1–6: tables past the word, LLVM's widths | `prefix_sums` refused; 16-bit tables in 64 | free |
| 9 | ADR 0189 item 7, `Map(K, V)` | `freq`; the gauntlet's G4 and G3's tally on windows; Go's maps | after 8 |
| 10 | ADR 0190 items 1 and 4: the segment's call, `any` at a stated type, `repr … go(…)` | `os.ReadAt` into a part; `json.Marshal` | item 4 after 8, whose classes it fixes |
| 11 | ADR 0195, then T3's cells | a message without its place | before every cell written as a term |
| 12 | the words that go (ADR 0191 item 6) | none | after 1, 3 and the strings' `++` |
| 13 | the run table; numerals in a base; further packages | none | as before |
| Q | T4, item 8's timings, Q1–Q9 | | a quiet machine |

### Deliberately not next

- Extending the language for a host library's sake (§3.4.1).
- The compiler defects of §3.3 beyond the workarounds, unless a program meets them again.
- The coverage tool's count of every one of the 171 packages: it reads the 30 with a file, and the
  survey's 87.8% is the whole library's bound.

## 6. The one sentence

A host library costs a page of algebra, a page of declarations and a program per package, and
nothing from the compiler, until it meets a decision.
