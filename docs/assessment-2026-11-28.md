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
- **1A, uncurrying.** A Seq is (V → Bool) → (), so Lines : S → Seq is, by the exponential law, S ×
  (V → Bool) → (): declared with a callback parameter `yield ∈ fn(v ∈ V) (Bool) ordered`, ADR 0143's
  region, its template Go's range-over-func with `break` on false; the hand check accepts the
  declaration through the isomorphism. Not Pull (a coroutine a step), not a loop form yet (with the
  scope forms).
- **2A, a host function is a constant of its host type**: `set SplitFunc = host "bufio.SplitFunc"`,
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
1. **The full check**, then any accept it needs, before more library work.
2. **The Go library, continued by the method**, package by package: time (Duration a ℤ-module,
   an instant a torsor over it), math (F64's finite functions, the NaN and ∞ edges a decision of
   their own, numbers.md), sort and container, regexp, the digests, encoding/csv and json, net/url,
   html, mime, text/tabwriter. Each meets §4's decisions or does not.
3. **hamza's answers to §4**, each then an ADR and its packages.
4. The last plan's item 7 (the run table, binary search) and the plan in force's items 5 and 6.
5. Item 8, each host's gap read by the algebra.

### Deliberately not next

- Extending the language for a host library's sake (§3.4.1).
- The compiler defects of §3.3 beyond the workarounds, unless a program meets them again.
- The coverage tool's count of every one of the 171 packages: it reads the 30 with a file, and the
  survey's 87.8% is the whole library's bound.

## 6. The one sentence

A host library costs a page of algebra, a page of declarations and a program per package, and
nothing from the compiler, until it meets a decision.
