# Assessment: TinyRetroPad's first module, the struct fields it needed, and one more name read by its spelling

2026-11-24, the second of the day. Deliberately **not** an ADR. It follows
[the morning's](assessment-2026-11-24.md).

Written at hamza's request ("make sure chapter 4 is up to date and go ahead with the assessment"),
at **19 commits and the same day**, inside the rule. The round wrote **4 ADRs** (0163–0166), built
two decided ones (ADR 0061's membership, ADR 0136 item 1), and wrote **13 result documents**.

> **Short answer: the round did what the morning's plan asked first. It fixed finding 117, built
> membership, and began TinyRetroPad's body for the first time in five rounds: the Open and Save As
> dialogs in J ([trpdialogs](../gauntlet/results/trpdialogs-2026-11-24.md)), with the three struct
> forms they need. Writing them took 1,647 compiler lines for 32 lines of Oroboros (§3.1). The
> book's chapter 4 turned up the round's one wrong answer: two modules that differ only by `-` and
> `_` became one symbol on windows (§3.3).**
> - **Built**:
>   - **a buffer inside a struct** (ADR 0136 item 1): the field is the call's copy, its length
>     claimed in the field's C type and read back with it;
>   - **a list of C strings** (ADR 0163): the concatenation of a prefix code, each part
>     `nulfree ∧ nonempty`, and `nonempty` the second homomorphism into (𝔹, ∨) beside ν;
>   - **an Option at a pointer field** (ADR 0164): a niche at NULL, written by a section and read back
>     by a retraction, r ∘ s = id; every struct's handle field swept;
>   - **a sum at a definition's parameter** (ADR 0165): reduced away, its set a claim at the call;
>   - **a block in a library file is its child** (ADR 0166), `use holder/inner`;
>   - the morning's two small items: finding 117 (a parameter is a pair's seed) and membership as
>     χ_S;
>   - off the plan: a crash beside a store (ADR 0119's defect), finding 128 (⊥ for a statement that
>     never completes), the two checks (correctness and compile time apart), and a tag inside a
>     pattern (Maranget's usefulness).
> - **One wrong answer found and fixed** (finding 130), by a question hamza asked reading §4.2.

## 1. What the morning's plan asked for, scored

| # | item | outcome |
|---|---|---|
| 1 | finding 117, ahead of the rest | **Done** ([seed](../gauntlet/results/seed-2026-11-24.md)): every value of U past the word is a pair's seed, an entry point's parameters included |
| 2 | membership as a test (ADR 0061) | **Done** ([member](../gauntlet/results/member-2026-11-24.md)): `e ∈ S` is χ_S(e) on a set of integers |
| 3 | item 2, then 5: TinyRetroPad's body, each module bringing its struct form | **Begun.** The first module, `examples/trp/dialogs.oro`: each dialog a function into 1 + Path. Its forms: a buffer field, a list of C strings, `Option(String)` and `Option(K)`, all built. A nested record `&f`, an inline array `f[N]`, two segments lent at once and P4's `kept`: **not started**, since no module written so far needs them |
| 4 | items 3, 4 and 6 after it | **Not started**, as ordered |

**Off the plan**, each asked for by hamza:
- a crash beside a store (ADR 0119's defect, on the morning's §4 list);
- finding 128, found building it;
- the two checks;
- a tag inside a pattern, **against the morning's "deliberately not next"**, at hamza's word;
- not-built.md re-scanned over the specs and notes, after hamza's question (§3.4);
- the toolchain's plan item 2′;
- chapter 4's §4.2, §4.3, §4.6 and §4.7, with ADR 0166 and finding 130.

For the first time in five rounds the plan's program was written. The cost is that every form it
needed was compiler work, and §3.1 shows it.

## 2. What this round established

- **A C struct's field is an algebra's encoding, and each one this round was a known structure.**
  - A buffer field is a copy with a determined length.
  - A list of C strings is the concatenation of a prefix code. It is injective because
    {s·0 : s ∈ (Σ∖0)⁺} is a prefix code, so the condition on a part is exactly what injectivity
    needs, nonempty and NUL-free, and no more.
  - An optional pointer is the coproduct 1 + X sent into pointers by a niche: a section s and a
    retraction r with r ∘ s = id.
  - In each case the derivation said which programs the form must refuse before anything was built:
    the empty part, and NULL where X can be NULL.
- **A value computed from a test is one variant, not a conditional of two.** The retraction written
  as `if NULL?(h) then none else some(h)` cost the reduction 13× (1.31 million steps against 102
  thousand), because case-of-case copies every continuation into both arms. Written as one variant
  whose tag is computed, ⟨if NULL?(h) then none#tag else some#tag, h⟩, the work is linear. This is
  the same law as the join point that keeps a branch's continuation out of its arms, applied to a sum.
- **A path is a word over segments, and a symbol must be an injective image of it.** The book's §4.2
  separates a file's name, which may contain `-`, from an identifier, which may not. Writing that down
  raised the question of two names that differ only there, which hamza asked, and the answer was a
  wrong answer (§3.3). ADR 0166 then used the same tree of paths: a block in a library file is
  that file's child, one level down, so a `use` names the file to read and nothing depends on the
  order modules were loaded.
- **Correctness is a function of the tree; compile time is a function of the tree and the
  machine** ([timing](../gauntlet/results/timing-2026-11-24.md)). That is why there are now two
  checks: correctness judged on every run, compile time judged only on a quiet machine.

## 3. Are we on the right track

### 3.1 The balance of effort

| | 2026-11-20 | 2026-11-24 | **2026-11-24b** |
|---|---:|---:|---:|
| **compiler** (`core`, `emit`, `ir`, tests included) | 106,603 | 116,205 | **117,852** |
| of which tests | 29,996 | 30,486 | **30,574** |
| `core` / `emit` / `ir` | 29,174 / 39,519 / 37,910 | 31,729 / 41,924 / 42,552 | **32,701 / 42,416 / 42,735** |
| Oroboros written (`examples/`, `lib/`, lines of code) | 3,419 | 3,689 | **3,721** |
| J outside that count: the book's programs (`docs/book/code`) | 3,778 | 4,399 | **4,560** |
| J outside that count: the LLVM layer (`targets/llvm/*.oro`) | 455 | 456 | **458** |
| **at the margin**, counted the usual way | 5.3 : 1 | 35.6 : 1 | **51.5 : 1** (1,647 : 32) |
| at the margin, with the J outside the count | 2.6 : 1 | 10.8 : 1 | **8.4 : 1** (1,647 : 195) |
| overall | 31.2 : 1 | 31.5 : 1 | **31.7 : 1** |
| (`emit` + `ir`) : `core` | 2.65 : 1 | 2.66 : 1 | **2.60 : 1** |
| hand declarations (`targets/*.oro`) | 6,203 | 6,299 | **6,417** |

`python gauntlet/balance.py 824a11a8 HEAD` reproduces the compiler's rows and the language's. The
book's and the LLVM layer's rows count lines of code by the same rule, `.oro` files only.

**The 32 lines are exactly TinyRetroPad's first module** (59 lines with its comments, for
TinyRetroPad's 51 lines of assembly). A margin of 51 : 1 on a round of 1,647 lines says little by
itself. What it does say is that the struct forms cost far more than the program that needed them:
`core` +972 for the copies, sections and retractions, `emit` +492 for the layouts, `nonempty` and
literal-table reads, and `ir` +183 for the table field's class and the symbol's spelling. The round
also wrote 118 lines of hand declarations (four headers' structs and functions), 161 lines of the
book's programs, and 1,034 lines of tests in `cmd/build`, `cmd/gen` and `cmd/oro` that the script
does not count (and 281 in `cmd/check`, the two checks).

The next module should cost less, because its forms are built. That is a prediction, and the next
assessment checks it.

### 3.2 Precision and performance

- **Provability**: **12,660 of 12,714** operations and **1,600 of 1,902** loops, against 12,652 of
  12,706 and 1,599 of 1,901. Every new operation is proven, and so is the one new loop. Windows32 was
  measured through the programs that run on both triples, and not by a `-tier2` sweep.
- **Run time**: one branch per Option field at a call and one NULL test per handle read back. No
  existing program changed. The emission step was byte-identical on 856 runs at optfield, and the
  three changes accepted are new programs plus `wndproc-win.oro`, whose `-O2` assembly is
  byte-identical.
- **Compile time**: the full check noted 1.06–1.18× the baseline's median in five results, and judged
  none of them. **No `-timing` run** has been made since the calibration (§3.4).
- **Measured for the plan, not built**: a windows build spends 2.07–2.12 s in `vcvars` and MSVC's
  `link`, against 0.20–0.25 s with `lld-link`. The outputs are the same, and lld-link's binary is
  smaller on x86_64 (5,632 → 5,120 bytes).

### 3.3 Soundness: the round's findings

**One wrong answer**, fixed with its planted fault:

1. **Finding 130.** `mod-1.oro` and `mod_1.oro` are two modules. Where each one's `k` was kept as a
   function, windows spelled both as `@mod_1.k`. clang refused the second `define`. Worse, a program
   function's call template had its own copy of the spelling, so once the `define` was fixed every
   call went to one of the two modules: `dash.k` answered 1924954 where Go answers 2042667.
   - **Fixed** ([twopaths](../gauntlet/results/twopaths-2026-11-24.md)): the symbol is the path as
     written plus the member in J's spelling, which is injective. One function, `ir.LLVMName`, is now
     read by the `define` and by the calls. `PlantPathSpelled` is its fault.

**It is the fifth instance of last round's cause**: a name meant something by its spelling, where the
algebra says it is a fresh symbol (ADR 0159–0162). ADR 0161 stated the law for definitions against
the target, but nobody swept the printers' symbol names for it. Each instance has been found the
same way: a new program or a section of the book used a spelling that no test had used. No existing
test found any of them.

**Found while building, never committed**:
- The table field read back through the struct's pointer crashed, because the host rewrites that
  pointer. A program run on both triples caught it, and the field is now read back as the copy.
- A binder in the list's encoding shadowed the cell's threaded name.

**The book's findings**:
- 128 found and fixed (never).
- 129 settled for a list's parts; for a record literal's internal binder `#rc8#a` it is **open**, a
  message defect.
- 130 found and fixed.
- 125 superseded by ADR 0166.
- 117 closed (seed).

### 3.4 Process: six things

1. **A law was stated and its consumers were not swept.** ADR 0161 said a program and its target
   share only Σ_L, and that a definition is a fresh symbol. Two places still made a symbol from a
   spelling: the LLVM printer and the call templates, which were duplicate maps. The lesson "a relation
   relaxed for one check weakens every check that reads it" has a dual: **a law stated for one reader
   binds every place that produces the thing it is about.** The sweep is owed: every place that makes a
   name from a path or a spelling. Go, JavaScript and the JVM inline every definition, so they print
   no module's symbol today.
2. **not-built.md was built from the ADRs alone**, and hamza found it missing floats and decimals
   ("did I miss it, or did you?"). I had missed them. The list claimed to hold every decision not
   built, but it covered one source. The re-scan over the specs and research notes added 33 items
   and corrected the stale lines it found. A list's coverage is a claim too.
3. **A construction was chosen for convenience, and its cost showed up as a failure.** The
   retraction as a conditional of two sums ran into the reduction's step limit, and the 13× was
   measured only after that. The one-variant form was what the algebra pointed to from the start (§2).
4. **The timing check has run once.** It was built this round and its calibration recorded (734
   ms). Five results since then noted 1.06–1.18× and each wrote "a `-timing` run owed". Owing the
   same thing five times means it is not being done.
5. **The compiler's documented test command fails.** `go test ./core/ ./emit/ ./ir/...`, as
   CLAUDE.md gives it, reaches `go test`'s default ten-minute timeout in `ir` (602 s). `cmd/check`
   passes `-timeout 40m`. CLAUDE.md's command now passes the same.
6. **A test pinned an old refusal, twice** (`TestTypeArgumentsAreWrittenAndCounted`,
   `TestALibraryFileIsOneModule`). Each time it was read and changed on purpose. The lesson in
   CLAUDE.md held, and the cost was a rerun each time.

What went right: the plan's program was written, every check was run in order (the new tests, then
the changed chapters, then the full check), and the assessment came on time.

## 4. What is left

- **The plan's items** still open:
  - 2's nested record `&f`, inline array `f[N]`, two segments lent at once and P4's `kept`;
  - 2′, the toolchain;
  - 3, T1-4;
  - 4, the logic's stages 4–6;
  - 5, TinyRetroPad's other modules;
  - 6, a table of integers of any size.
- **TinyRetroPad's next module needs two things**:
  - LoadStartupFile opens the chosen path: the buffer's C string is passed to CreateFileA.
  - GetOpenFileNameA's promise that the buffer holds a NUL-terminated path is a host `ensure` not
    stated yet (ADR 0145's L5, as GetWindowTextA's was).
  - Taking the path into a `String` is the "C string from Win32 into ours" that CLAUDE.md lists as
    waiting on a trigger. **This program is the trigger.**
- **Owed from this round's results**:
  - **the table field's copy is never released**, one region per call. It is no use after free
    (ADR 0096). The rule is a move into the cell and back.
  - the empty literal list, which is not decided;
  - finding 129's record-literal binder;
  - the sweep of symbol names (§3.4.1);
  - a `-timing` run;
  - an Option of a struct at a `const T*` argument (CreateFileA's security attributes), a brush as a
    sum, and Windows' pseudo-handles.
- **Set aside for hamza**, as before: the middle strength's word, a law a callback obeys, a function
  a host returns, the variadic of places, a table's element by its set on LLVM, `__chkstk`.

## 5. The next plan (for hamza)

1. **The windows toolchain, step 1: `lld-link`** (plan item 2′). It is measured, small, and makes
   every windows build about 1.9 s faster, the check's builds included. Its ADR amends ADR 0122's
   toolchain.
2. **A `-timing` run on a quiet machine**, owed by five results, before the linker changes what a
   build costs. It needs hamza's machine quiet, so it is his to schedule.
3. **TinyRetroPad's next module, LoadStartupFile**. It brings two things with it:
   - GetOpenFileNameA's `ensure`, believed with its sentence (L5);
   - the C string from Win32 into a `String`: a decode B* ⇀ Σ*, total on the image of valid UTF-8
     under the program's manifest, recognized by ADR 0112's monoid.

   Then the modules after it, each bringing its own form (the nested record, the inline array, two
   segments, P4's `kept` with find and replace).
4. **The table field's copy released**, a move into the cell and back: a leak per call in every
   program that uses the form.
5. **The toolchain, step 2: import libraries from the program's own declarations**, so that compiling
   a windows program needs only LLVM.
6. **The plan's items 3, 4 and 6** after that, as ordered.

### Deliberately not next

- **More of not-built.md by ease alone**, while TinyRetroPad's modules are being written. This round
  kept to that and finished its program item.
- **Struct forms no module has asked for**: an Option of a struct or of a table field, a brush as a
  sum, pseudo-handles, an entry point taking a sum.
- **Finding 129's record-literal binder**, a message defect, to be fixed when the record path is next
  touched.
- **Anything in the earlier lists' "deliberately not next"**, which stands.

## 6. The one sentence

The round wrote the program the plan has asked for since 11-17, and found that its forms cost fifty
lines of compiler for each of its own. The next round should make windows builds ten times faster,
then write the next module and check whether that ratio falls.
