# The LLVM printer: IR_P into LLVM IR

Status: **specified 2026-11-02 (ADR 0080, step 6b)**; §9's steps 1, 2 and 4 built: every differential
case MASM ran agreed, the sieve and merge sort ran at 0.65 and 0.36 of MASM
([llvm-2026-11-02](../../gauntlet/results/llvm-2026-11-02.md)), and MASM is retired: this printer is
the windows target's ([mastretire-2026-11-03](../../gauntlet/results/mastretire-2026-11-03.md)). This file says what each IR_P construct prints as, and why the printed program means what
the IR means. Where this file and the code disagree, this file is the specification.

## 1. What the printer is

`ir/llvm` is a map h_L : IR_P → LLVM IR text, read from the IR's text alone (ADR 0038), like the other
printers. It is correct when it preserves meaning, ⟦h_L(p)⟧ = ⟦p⟧ for every p the IR accepts (Leroy's
semantic preservation).

**LLVM adds no check** (ADR 0080, backend-2026-10-26 §1). An LLVM operation has undefined behaviour or
yields poison outside a domain D. Each flag the printer writes asserts a domain, and it writes one only
where the IR proved the operands inside it: an `exact` operation is proven inside the word, an index is
proven in bounds, a divisor is proven not zero. So h_L(p) has no undefined behaviour when p's
obligations are all discharged, and that is every p the decision accepts (Lee et al., "Taming Undefined
Behavior in LLVM", PLDI 2017, for poison's semantics). A flag stated without its proof would be a
miscompilation the optimizer is entitled to make. That is why W6 justifies every π (pijustified-
2026-11-02): π-parameters are where many of those proofs come from.

**The printer states the IR's proofs, and only them** (ADR 0080 item 2), and a build with
`-llvm-noflags` prints none of them, for diagnosing a proof.

## 2. The target

**Two layers** (ADR 0093). `targets/llvm/` is the LLVM layer, a theory with a parameter,
T_LLVM[Σ_OS], the same on every triple:
- `llvm.oro`: `backend llvm`, the sets, the word, the representations, and **the `realize` map**
  (ADR 0088): which declaration interprets each of the language's names, stated, never found by
  spelling;
- `instructions.oro`: Σ_LLVM, **LLVM's operations as they are**, each with its domain (the inputs
  where it is neither poison nor undefined) as its `where` or its parameters' sets:
  `llvm.shl(a, b ∈ 0..63)`, `llvm.sdiv` where b ≠ 0 and not −2⁶³ by −1. It is declared by hand, as the
  survey ([llvmsurvey-2026-10-27](../../gauntlet/results/llvmsurvey-2026-10-27.md)) classified it, and
  grows family by family;
- `lang.oro`: where no single instruction is a language operation on the whole of its domain, its
  realization as **a term over the host's operations** (ADR 0089): `~`, `<<` and `>>` past 63, `mod`,
  `/` and `%` at a divisor −1, the checked arithmetic (the overflow intrinsics' two results and
  `llvm.trap`, ADR 0090), `trap_if`, `nulfree` (ADR 0091), the crash, and the allocator (ADR 0092);
- `os.oro`: **Σ_OS, the parameter**: `region`, `release` and `zero` (ADR 0096), `write_err` and
  `exit`, five headers with no body,
  what ι's terms need from an operating system and no instruction computes;
- `str.oro`: a string's bytes, the layout this layer prints (§4).

Loaded alone it is refused, naming the three operations. `targets/windows/` is a member of its
family: `glue llvm`, `triple "x86_64-pc-windows-msvc"`, the link line and the build, and
- `os.oro`: the view Σ_OS → Win32, the definitions over kernel32's functions;
- **Win32 by header** (ADR 0126): `windows/H` is the SDK's header H.h, its type names (`minwindef`,
  `winnt`, `windef`, `basetsd`, the last's four pointer-width names the member's `model.oro`) and the
  functions programs call (`fileapi`, `heapapi`, `winuser`, …), each `declare dllimport` in the
  printed module and its `lib` the DLL that resolves it: `WriteFile` writes a table's segment, its
  domain the segment and a DWORD count. Each is checked against the survey's generated `win/H`
  (`TestWin32DeclarationsAreTheirPrototypes`), which is the rest of Win32, written the same way;

**A triple's runtime, Σ_RT** (ADR 0123): the symbols its code generator calls for an instruction it
does not expand. Computed with LLVM 23 at -O2, each generator of Σ_LLVM and each form the printer writes
compiled alone (`TestEveryGeneratorIsClosedByItsTriplesRuntime`, sigmart-2026-11-29), with `"no-builtins"` keeping
a loop from becoming `memset`, and checked on every corpus object (`cmd/check`'s `assemble`):
- **both**: `__chkstk`, called by a function whose frame passes a page, and `_fltused`, named by an object that
  computes with doubles. Each is `ntdll`'s export, stated `runtime "SYMBOL" lib "DLL"` (ADR 0194), in every
  program's import library, and linked only where an object names it;
- **i686**: four more, `__aulldiv`, `__aullrem`, `__alldiv` and `__allrem`, for a 64-bit division whose
  divisor it does not see through (unsigned by a constant is inline, signed by a constant is a
  call). They are stdcall, popped by the callee, with the result in EDX:EAX.

A member names its runtime with `runtime "FILE.ll"` (windows32: `rt/i686.ll`). The file is found
under the library directories, compiled with the program, and linked first. It is written from the
language: `lib/rt/i686.oro`, Warren's divDu over `divl`, printed by `gen -runtime x86_stdcallcc`,
which adds each export at its own symbol and convention. `cmd/check` regenerates it, and it is
defined without itself: compiled, it calls none of its symbols.

**A run is exit(0) ∘ main**: `cmd/build` composes the entry with Σ_OS's `exit`, so the printer's
`main` only calls it.

`lib/win/print.oro` prints integers and strings in the language's own operators over a byte table.

The build compiles with `clang --target=t -O2 -c` and links with LLVM's `lld-link` and `-entry:main`:
the toolchain is a function of the triple, no compiler's environment entered (ADR 0167). The import
libraries are a function of the program (ADR 0169): one module-definition file per DLL the module's
`declare dllimport` lines name, each symbol's DLL its declaration's `lib` (the target's one `link`
library where it has none), decorated F@N on i686 by its parameters' stack bytes, each made by
`llvm-dlltool` at the triple's machine; nothing installed but LLVM is read. **The program's manifest declares UTF-8 its code page**
(`<activeCodePage>UTF-8</activeCodePage>`, Windows 10 1903 and later), embedded by `lld-link
-manifest:embed`: Win32's `A` functions read their bytes in the process's code page, so with it a
string's bytes are the text the language means, and without it `CreateFileA("tést.txt")` named a file
`tÃ©st.txt` (code page 1252, mastretire-2026-11-03). The language's strings are UTF-8 (strings.md),
and this makes the identity s ↦ s + 8 the `A` functions' encoding on every string without a NUL. No C runtime is linked unless a primitive names one, and
every function is `"no-builtins"`, so no loop becomes a call to the runtime's `memset` or `memcpy`.
**The function that moves a growing text is `cold noinline`** (`text-move`, `ir.RarelyRun`): a region's length doubles, so of n writes about log n come to it, and beside the write its text takes
registers from each of the n ([charwrite](../../gauntlet/results/charwrite-2026-12-31.md)).
**The link is for the console, and a window's program says otherwise itself**: where the program calls one of the target's `window` calls and none of its
`console` calls, its module ends `!llvm.linker.options = !{!0}`, `/SUBSYSTEM:WINDOWS`, which `lld-link` takes over the command line's (ADR 0264).

## 3. Types

A value's IR_P type is its representation ρ (ADR 0083), and h_L maps it to an LLVM type:

| IR_P | LLVM | |
|---|---|---|
| `int`, `int LO HI` | `i64` | the word S₆₄, ADR 0083's choice on every triple |
| `u64` | `i64` | the unsigned word: its operations are the unsigned ones (§5) |
| `bool` | `i1` in a value, `i8` in a table | |
| `f64` | `double` | F64's representation (numbers.md §6.2) |
| `array σ`, `buffer σ` | `ptr` | §4 |
| `string` | `ptr` | a table of bytes, §4 |

The narrower widths (`i8`, `i16`, `i32` scalars, ADR 0083's register rule) are not printed in the first
step: every integer value is `i64`, and a table's element is the width §4 gives it.

### 3a. The unsigned word, U₆₄ (ADR 0083)

U₆₄ = [0, 2⁶⁴) is `i64` read unsigned: (H, d) with H the 64 bits and d their unsigned reading. `i64`
carries no sign, so the residue map r : ℤ → ℤ/2⁶⁴ is a ring homomorphism under both readings: `add`,
`sub`, `mul`, `and`, `or`, `xor` and `shl` are the same instructions on U as on S₆₄, ℤ's own where the
result is proven inside U. Order, the quotient, the remainder and the right shift do not commute with
r, and they are U's own instructions: `icmp ult ule ugt uge`, `udiv`, `urem`, `lshr`. On [0, 2⁶³) the
two readings agree, so a value moves between S₆₄ and U₆₄ as its bits. A shift past 63 is poison and
ℤ/2⁶⁴'s answer is 0, so `u64<<` and `u64>>` are terms over the instructions, as `<<` is (§5).

### 3b. Doubles, F64 (ADR 0086, numbers.md §6.2)

F64 is `double`, by d: a finite binary64 denotes its real, ±0 both 0. A constant prints as its exact
64-bit pattern, `0x3FB999999999999A`, never a decimal LLVM would round.

**A rounding is an instruction.** LLVM's default floating-point environment rounds to nearest, ties to
even, with traps disabled and the status flags unobserved (LangRef). There, `fadd`, `fsub`, `fmul` and
`fdiv` with no fast-math flag are IEEE 754's correctly rounded operations, so each realizes
round(F64, a ∘ b) by its `ensure` (`instructions.oro`). Without `contract`, no two fuse: two roundings
stay two instructions. `sitofp` of an integer in ±2⁵³ is exact, round(F64, n) = n. The obligations,
each rounding finite and each divisor not zero, are decided where the program writes the rounding, so
no instruction makes ±∞, NaN or −0.

**A comparison is N's order at the sort F64.** The language's `= < <= > >=` are N's, used at two
sorts, the word and F64. An interpretation of a many-sorted signature maps each operation at each
sort, so `=` at F64 is its own realization, a later one in `realize` (`llvm.f_eq`, …). A realization's
parameter set is its sort before its range: F64 holds of exactly the operands the IR types as doubles,
and an integer set of none of them (`sortsHold`, ir/realize.go). So `fcmp` is chosen where the operands
are doubles, and `icmp` where they are integers. An operation at F64 that no realization's sort holds
is refused, never printed as the word's. IEEE compares finite values as reals (§5.11), and `fcmp oeq`
reads −0 = +0, as d does. NaN is not in F64, so an ordered predicate (`oeq olt ole ogt oge`) and its
unordered twin agree on every pair; the ordered one is chosen because it claims nothing of NaN.

**C's `float`** (ADR 0291) is `llvm.float`, held as the double that it is and narrowed by place: at a C call and in a struct `fptrunc`, exact because the number is owed to be in float(2, 24, −126, 127), and `fpext` back. `round(F32, x)` is the two one after the other.

**LLVM's floating operations are declared whole** (`targets/llvm/floating.oro`, 127 of them, each called on both triples by `TestLLVMsFloatingOperationsAnswer`): arithmetic, `frem`, the fourteen predicates of `fcmp`, the conversions, and the intrinsics, at `double` by LLVM's name and at `float` by it and `_float`. They
are on IEEE's values, so their sets are the host's. The views of `fadd` and its three on numbers, which a rounding becomes, are `fadd_n` … An intrinsic for which the triple has no instruction becomes a C function's call, and that function is in the declaration's `import`, `ucrtbase`'s; what the file leaves out, and why, is in its head.

### 3c. The double word, an intermediate in i128 (ADR 0103)

`repr double 128` declares it. The residue map r: ℤ → ℤ/2¹²⁸ is a ring homomorphism, injective on any
interval of 2¹²⁸ integers. So a term of +, −, · and neg whose every intermediate the decision proves in
one of i128's two readings, (−2¹²⁷, 2¹²⁷) signed or [0, 2¹²⁸) unsigned (ADR 0105), is computed exactly
in i128: each step's residue is its value's, and the lift of a residue in its reading is unique. Each
value is read by its own fact: `nsw` only inside the signed range, `nuw` on naturals, a comparison of
naturals unsigned. E itself is (−2¹⁹⁰, 2¹⁹⁰) since ADR 0105.

An intermediate is a value outside the word whose every use reads it back inside the term:
- + − · neg, its result again an intermediate or in the word;
- a quotient, remainder, `mod` or right shift of which it is the dividend, by a positive constant;
- a comparison;
- a π, the same integer refined, whose uses are its own.

It is never a table's element, a call's argument, a loop variable, a branch's condition or a region's
exit (W14), so no value of the program leaves the word and no claim above the word is needed
(ADR 0079). `ir.SelectDouble` chooses them, a greatest fixed point, and marks each `double` in IR_P,
typed by its proven range.

| IR_P | LLVM |
|---|---|
| `add double a b`, `sub`, `mul`, `neg` | `add nsw i128`, … ; `nuw` on `add` and `mul` of naturals |
| a word operand of one | `sext i64 a to i128` |
| a quotient, remainder, `mod` or shift reading one | `udiv`, `urem`, `lshr` i128 of a natural, else `sdiv`, `srem`, `ashr`; `mod` of an integer `srem` lifted into [0, m); then `trunc i128 … to i64` |
| a comparison reading one | `icmp` on i128 |

A divisor is a constant or any positive word, and the quotient is held in one word or in two (ADR 0309).
By a constant, clang multiplies by its reciprocal, inline; by a word, LLVM would call `__udivti3`, so
the triple's 2-by-1 division is used (x86-64's `divq`, `llvm/isa.udiv-2by1`, its domain hi < d),
on the dividend's two halves: the high one is divided first and its remainder, below d, goes with the
low one, or, where the decision proves the quotient a digit, that one division is all. The digit bound is the two-digit lemma, a transfer of the
decision: t = u·C + w with w < C and u a π of u < d has ⌊t/d⌋ < C. The double word also reads back
by `&` with a constant mask (ℤ's & is 2-adic, so t & (2ᵏ − 1) = t mod 2ᵏ) and by a right shift by a
word count in [0, 127].

### 3d. The full adder, the triple's add-with-carry (ADR 0108)

φ reads an integer by its two halves: t ↦ (t mod B, ⌊t/B⌋) on [0, 2B), and t ↦ (t mod B, [t < 0]) on
[−B, B), B = 2⁶⁴. Each is a bijection onto [0, B) × {0, 1}. The machine's add-with-carry is φ ∘ (+)
on [0, B)² × {0, 1}: adc(c, x, y) = φ(x + y + c) and sbb(b, x, y) = φ(x − y − b). The printer prints a
term of the double word as the triple's adder (`llvm/isa.add-carry`, `sub-borrow`,
`targets/windows/x64.oro`) when IR_P's types prove the premise:

- it is x + y + c, x + c, x − y − b or x − b, each inner + or − used by it alone, with x, y in [0, B)
  and c, b in [0, 1];
- its every use reads it by φ: t & m for a word m, which is (t mod B) & m since & is 2-adic; t >> 64
  of a sum; t < 0 of a difference.

| IR_P | LLVM |
|---|---|
| the top `add double` or `sub double` | `%c = trunc i64 c to i8`; `call { i8, i64 } @llvm.x86.addcarry.64(i8 %c, i64 x, i64 y)` (`subborrow`) |
| an inner one | nothing |
| `and t m` | `extractvalue …, 1`, then `and i64 …, m` |
| `shr t 64` | `extractvalue …, 0`, then `zext i8 … to i64` |
| `lt t 0` | `extractvalue …, 0`, then `icmp ne i8 …, 0` |

The IR is unchanged, and the choice is a function of IR_P's text. It pays only where the fold has no
clause testing the index at every digit: K(ℕ\*)'s A and S are two loops in sequence for that reason
(natnum.oro). LLVM's target-independent `uadd.with.overflow` is not combined into `adc`
(carry-2026-11-13), so the triple's own operation is used. The planted faults are `PlantAdderFault` (a
bit leaf in [0, 2]) and `PlantAdderReadFault` (any shift read as the carry).

### 3d′. Algorithm M's row, two carry chains (ADR 0249, rowasm-research)

A loop that is a row d ← a·y + w and nothing more (w the destination itself, another table, either's digits complemented, or nothing), its
digits, its factor and its carry proven natural and held in 64 bits, is printed on x86_64 with one
inline assembly block before its head: MULX, ADCX and ADOX, eight digits a turn, run where `@oro.machine.adx` answers true (CPUID's leaf 7, BMI2
and ADX, asked once a process and kept). The block leaves the index at its bound and the carry's word at the row's last, so the loop, printed
after it as written, takes its exit; on any other machine the loop runs. The two compute one function
([rowasm-research](../rowasm-research.md) §2). Anything that is not that loop is printed as it is written.

### 3e. The 32-bit scalar, S₃₂ (ADR 0127)

On a target declaring `repr scalar 32` (windows32), a value whose representative's IR_P range lies in
S₃₂ = [−2³¹, 2³¹) is an `i32`: ρ₃₂ of the proven range, read off the IR's text, a π sharing its
source's. The residue map ℤ → ℤ/2³² is a ring homomorphism injective on S₃₂, so an operation is
printed at 32 bits iff
- each integer operand and an integer result are `i32`;
- its spelling names no literal type and no `${r}`;
- its 32-bit domain holds by the ranges: `sdiv`/`srem` exclude (−2³¹, −1), and a shift's count
  lies in [0, 31].

Its flags are the word's reasoning at 32 bits: `nsw` because the result is in S₃₂, `nuw` where the
operands and result are naturals, `samesign` as before.

Every other statement is printed at the word in a **wide scope**: each `i32` operand is `sext` to a
temporary first, and an integer result in S₃₂ is `trunc`ed after, to `%vN.n`. Both are the
identity on ℤ.

A join converts by `sext` or `trunc` into its slot's type, a `trunc` exact by the destination's
range. A table keeps its layout (an element of its own width, the index and the size `sext` for the
address). A function's boundary stays the word's: a parameter in S₃₂ is narrowed at entry, and a
result widened at `ret`.

## 4. Tables

A table is a pointer to a header and its elements: an `i64` length, then the elements, each of its
element type's width. An element is held in the representation the target declares for its range: 0..255 and −128..127 an `i8`, 0..65535 and
−32768..32767 an `i16`, 0..2³²−1 and −2³¹..2³¹−1 an `i32` (ADR 0189 item 5), read by `zext` or `sext` as the
carrier is unsigned or signed and stored by `trunc`, exact on the set; a class of the double word an `i128`,
accessed `align 8`, its region's data following the 8-byte length; and every other integer an `i64`; a `bool` is an `i8`; a `f64` a `double`; a table or a string a `ptr`.
An element of a format the target states a memory for, `repr float(2, 24, -126, 127) host "float"`, is a `float` where its class is of the format (ADR 0291 item 5): stored by `fptrunc` and read by `fpext`, both exact,
each element being proven one of the format. A class is so where a boundary says it, and then an element not proven in the format is refused, or where nothing fixes it, all it holds is proven in the format and something in it was made there (`ir/floattable.go`).
A row of a table of tables and a map's value stay `double`.
The width is read off the table's representative's type, so every alias of a table reads it alike.
- **`len t`** is the `i64` at t.
- **`index t i`** is `getelementptr inbounds` of the element at i, loaded and widened: `zext` for a
  byte, `icmp ne` for a Boolean. `inbounds` is the index obligation 0 ≤ i < len t, which the IR proved,
  and `-checked` never clears (refinements.md §3a).
- **`set b i x`** stores x, narrowed with `trunc` (a Boolean with `zext`), which is exact because x is
  proven inside the element's range. A buffer is linear (ADR 0018, R0–R4), so the store is in place and
  the result is b.
- **A rule on a split domain is two loops** (`ir/splitrule.go`; index-set splitting, Wolfe 1996): `array { if k < c { f } else { g } : k ∈ 0..n - 1 }` is f on [0, clamp(c, 0, n)) and then g on the rest, in the
  same order, c computed before the table. The IR's text keeps the rule; the split is this printer's. `++` is such a rule over two texts, and is two copies.
- **A table's storage** is an operation of the IR (ADR 0092, `ir.Storage`): before each `build`,
  `tabulate` and array literal of n elements of w bytes (`ir.ElemBytes`, the layout every access reads
  by), `p = alloc(n, w)`, which the statement takes as its storage (`store %p`). **w is the table's
  final layout**: its class's representation by Theorem D′ (`ir/final.go`), computed before the
  storage and written onto every table but a parameter, so the allocation, every release, every
  token and the printer read one width, in a function and across a kept one's boundary. Taken from
  the type before the classes, a byte table was allocated 8 bytes an element and released as 1, and
  past 8 191 bytes the two chose different allocators (files-2026-11-16). ι substitutes
  `lang.allocate`, alloc : ℕ × {1, 8} → Region, whose guard 0 ≤ n ≤ ⌊(2⁶³ − 9)/8⌋ makes n·w + 8 a
  proven `mul nsw` and turns a larger request away as exhaustion, the trap. **The address space bounds
  bytes** (ADR 0122 item 3): Σ_OS's `region(b)` requires b ≤ A_t, `max_bytes()` in each member's
  `space.oro` (2⁴⁷ on x86_64, 2³¹ on i686), and `allocate` binds b = n·w + 9 once and tests it, so
  the guard and the obligation are one atom and a request past it is exhaustion. Its region is zero on
  creation, which is a table's semantics (tables.md), so a `build`'s fill of zeros prints nothing:
  `VirtualAlloc` from 64 KiB, whose pages the system has zeroed, and the process heap with
  `HEAP_ZERO_MEMORY` below, since `VirtualAlloc` reserves 64 KiB a call (measured, llvm-2026-11-02).
  A null answer is a trap, never a pointer LLVM may assume.
- **A table's release** is an operation of the IR too (ADR 0096, `ir.Release`): after an owned table's
  last use on each path where it is not moved, `release(t, len t, w)`. ι substitutes `lang.release`,
  whose b = n·w + 8 is proven from the fact `len(t) ≤ max_len`, the member's user space (2⁴⁷ − 9 on
  `windows`, 2³¹ − 9 on `windows32`), and
  which calls Σ_OS's `release(p, b)`. windows defines that by the rule `region` chooses by,
  `VirtualFree(p, 0, MEM_RELEASE)` from 64 KiB and `HeapFree` below, so release ∘ region is the
  identity on the heap. A table that is not owned, being shared, inside another value, a host's or a
  constant, is not released. The verifier's W11 re-derives every release (ir.md §3).
- **A dead table's region is reused** by the next table of its size (ADR 0096, `ir.Reuse`):
  release(p, b) followed by region(b) is p zeroed, up to its address, since nothing reaches p after its
  release. Locally, a release followed in its region by an allocation of its size becomes that
  allocation's token. Across a loop's back edge, the body takes a token parameter, null on entry, which
  every path consumes once: `reuse` (lang.reuse: the token zeroed by Σ_OS's `zero`, windows'
  `RtlZeroMemory`, or `allocate` when it is null), or `discard` (its release unless null) at the start
  of an arm that makes no table of its size. Each continuing arm passes a released table's storage, or
  null. Sizes are static. W12 re-derives every token (ir.md §3).
- **A table born full takes a region with no zero fill** (ADR 0097, `ir/fill.go`): region = zero ∘
  region_raw, and the zero is a dead store when every element is written before any is read. A rule and
  an array literal are born full by construction, and a build by the written prefix: its loop writes
  b[i] at a counter from 0 up to its length, or down from n − 1, on every continuing path, without
  reading b. A turn may write several places: every b[k·i + j] for j < k·s, i going up by s and the
  loop left only where k·i ≥ n, k and s constants. Such a table is allocated by `alloc-raw` over Σ_OS's `region_raw` (`HeapAlloc` without
  `HEAP_ZERO_MEMORY`) and reused by `reuse-raw`, which does not zero its token. The allocator writes the
  byte past its elements, a string's NUL, at n·w + 8, w the width it is asked, which is the table's
  final layout: W15 (ir.md §3) refuses any other.
- **`restrict t n`** is not printed in the first step, as on MASM: a restriction's length must survive
  a join, which a header-held length does not.
- **A string is the table of its UTF-8** (ADR 0117): UTF-8 is a monoid isomorphism ρ : Σ\* ≅ V onto
  the valid UTF-8 V ⊂ B\*, and here ρ is the identity on the representation, `llvm/str.utf8` (whose
  `ensure` states ρ's image is V) and its inverse `llvm/str.text` (whose `where` is V). Every table's
  region holds one zero byte past its elements, b(n, w) = n·w + 9 (`lang.bytes`), written by the
  allocator: so a string's bytes, at s + 8, are the C string Win32's `LPCSTR` reads, exactly when the
  string holds no NUL itself (B\*₀; ADR 0091), and nothing the language computes reads the zero. A
  literal is `{ i64 len, [len+1 x i8] }`. `string_of`, `++`, ι and ι_V are definitions in the language
  (`targets/llvm/lang.oro`: `encode`, `cat`, `ascii_of`, `text_v`), each a table read back by ρ⁻¹;
  ρ⁻¹ is the identity, so its table becomes the string, and the release pass reads it as a move.

## 5. Operations

| IR_P | LLVM | the flag's domain, proven by |
|---|---|---|
| `add exact a b` | `add nsw` | the result inside the word (the decision) |
| … both operands proven ≥ 0 | `add nsw nuw` | the operands' types |
| `sub exact` | `sub nsw`; `nuw` when b ≥ 0 and the result ≥ 0 | |
| `mul exact` | `mul nsw`; `nuw` when both ≥ 0 | |
| `neg exact a` | `sub nsw i64 0, a` | |
| `div a b`, b ≠ −1 or a ≠ −2⁶³ proven | `sdiv` | its domain, decided on the operands' intervals |
| `div a b`, `rem a b`, a ≥ 0 and b ≥ 1 proven | `udiv`, `urem`, by 2ᵏ LLVM's `lshr` and `and` | on ℕ ∩ S₆₄ truncation is the floor and the bits read alike signed or unsigned; the narrowest realization the facts prove (llvm-udiv-2026-11-11) |
| the same, b proven one value and no power of two, `point(b) && !pow2(b)` | `sdiv`, `srem` | the same function on ℕ ∩ S₆₄; LLVM folds a signed remainder by a constant to C's divisibility test, where loop strength reduction rewrites an unsigned one first, and by 2ᵏ the unsigned pair is one `lshr` and one `and` (ADR 0138, srem-2026-11-19); of two realizations as narrow, the first the `realize` line lists |
| `div a b` elsewhere | the term `if b == -1 { 0 - a } else { llvm.sdiv(a, b) }` | b ≠ 0; `0 − a` decided at the site |
| `rem a b`, the same proven | `srem` | |
| `rem a b` elsewhere | the term `if b == -1 { 0 } else { llvm.srem(a, b) }` | b ≠ 0 |
| `mod a m` | the term `r = llvm.srem(a, m); if r < 0 { r + m } else { r }` | m > 0, its `where` |
| `and`, `or`, `xor`, `not` | `and`, `or`, `xor`, `xor −1` | total on ℤ (ADR 0082) |
| `shl a k`, k proven < 64 | `shl nsw`, `nuw` when a ≥ 0 | a·2ᵏ inside the word; the realization chosen by k's proven set |
| `shl a k` elsewhere | the term `if k <= 63 { llvm.shl(a, k) } else { 0 }`, the arm's `shl` with its flags | k ≥ 0, its `where`; a·2ᵏ inside the word |
| `shr a k`, k proven < 64 | `ashr` | |
| `shr a k` elsewhere | the term `if k <= 63 { llvm.ashr(a, k) } else { llvm.ashr(a, 63) }` | k ≥ 0, its `where` |
| an operation in `wrap` mode | the same instruction with no flag | ADR 0082's fusion: the residue is the answer |
| `eq` … `ge` on integers | `icmp eq/ne/slt/sle/sgt/sge` | |
| `u64` operations | `add`/`sub`/`mul` with `nuw`, `udiv`, `urem`, `icmp ult…` | ADR 0033's word selection |
| `eq` … `ge` on doubles | `fcmp oeq/une/olt/ole/ogt/oge` | a double is finite (F64), so ordered |
| `neg` on a double | `fneg` | |
| `const` | the literal: `i64 N`, `i1`, `double` in hexadecimal | exact |
| `call f …` | f's template (§6) | f's `where`, an obligation the IR discharged |
| `assume c` | nothing | an `assume` is the analyses', read at entry |
| `the`, `require` | do not reach IR_P (W9) | |

A shift by 64 or more is poison in LLVM, where in ℤ a·2ᵏ is 0 (a is 0, by the obligation) and
⌊a/2ᵏ⌋ is 0 or −1; so each shift is the instruction below 64 and its limit past it, a branch in the
term, which LLVM speculates into a `select` where cheaper (sound: each arm is defined where taken). `>>` past a count of 63, refused on MASM, is
total here. Where the IR proves the count below 64, the realization is the instruction itself, chosen
per instance by its parameters' sets (ADR 0088, ir/final.go), and `shl` takes its flags.

`sdiv` and `srem` are undefined for −2⁶³ by −1 (LangRef), where ℤ's remainder is 0 and its quotient
2⁶³ is outside the word. The terms give −1 its own arm: `%` gives ℤ's 0, and `/` gives `0 − a`, the
language's `−`, decided at the site: 2⁶³ is refused, or trapped under `-checked`, as any result outside
the word is (ADR 0019). The other targets do not yet decide it (llvm-2026-11-02).

A `trap`-mode operation (`-checked`) is its checked form's term (ADR 0089, 0090), `(s, o) =
llvm.sadd_with_overflow(a, b); if o { llvm.trap() } else { s }` and kin: the trap is the answer
`-checked` asks for, and the value is the intrinsic's, the exact one where there was no trap.

## 6. Calls: a declaration's template

A target declaration's `host expr` is an LLVM instruction's right-hand side: `${x}` is the operand x as
a typed value (`i64 %v3`), `${x:v}` x's value alone (`%v3`), and the printer writes `%vN = ` before it.
A template that names its result, `${r}`, is instead the instructions themselves, so it may be several,
with blocks of its own; `${#}` is `.N`, a number unique to the expansion, for its registers and labels
(`%o${#}`, `trap${#}:`). The printer's own names begin with `.`, and an IR value's is `%vN`, so none of
the three collide. A `host stmt` is one or more instructions, and its value is its first argument. A
declaration's `import` strings are lines of the module, each written once: a `declare`, a global, or a
helper's whole `define`. So a Win32 function is

    fn GetStdHandle(n ∈ -2^31..2^31-1) (r ∈ ptr) {
        host expr "%n${#} = trunc ${n} to i32\n${r} = call ptr @GetStdHandle(i32 %n${#})"
            import "declare dllimport ptr @GetStdHandle(i32)"
    }

and an instruction is

    fn sdiv(a ∈ Int, b ∈ Int) (Int) pure where ne(b, 0) { host expr "sdiv ${a}, ${b:v}" }

**A host operation into a product** B₁ × … × Bₙ (`llvm.sadd_with_overflow(a, b) (Int × Bool)`)
answers LLVM's aggregate `{ ρB₁, …, ρBₙ }`: the printer names it and binds each result to its
projection, `extractvalue j` (ADR 0090). **A host operation into ∅** (`llvm.trap() (∅)`,
`kernel32.ExitProcess(n) (∅)`) never returns: its region ends `unreachable` after it.

**The flags are the printer's** (§5), since they are proofs about one operation's operands, which the IR
holds and a declaration cannot: where an `add`, `sub`, `mul` or `shl` is proven, the printer writes them
after the template's first word, `add nuw nsw i64 …`. A template of several instructions takes none.

**A realization is stated** (ADR 0088): `realize OP = A, B … [wrap W] [checked C]` in the target file names the
declarations that interpret the language's name OP: the first everywhere, a host operation or **a term
over host operations** (ADR 0089, inlined after the decision, its header OP's domain); each later one a
host operation, where its domain (parameters' sets and `where`) holds of the operands' proven facts,
the narrowest such, recorded on the operation as `via` in the IR's text; C is the trap `-checked`
asks for. Inside a term, a host operation that is a stated realization of g is g. A declaration in `instructions.oro` is LLVM's operation as it is and means only that; a program naming
`llvm.shl` owes `shl`'s domain, whatever `<<` is realized by.

A `where` is an obligation (ADR 0080 item 7). A primitive the language cannot state is a wall
(llvmsurvey-2026-10-27 §4) and is not declared.

## 6a. A C function: its call derived from its prototype (ADR 0094)

`fn F(a ∈ S₁, …) (r ∈ S) { host expr call "F" [stdcall] }` declares a C function by its
symbol, and the sets are its prototype: over C's integer types the whole value set determines the
type, so a C integer's set is its type's whole value set, at an argument as at a result, and a
narrower domain is a `where` (ADR 0126). On Win32 the sets are the header's own type names
(`minwindef.DWORD`, `basetsd.SIZE_T`), each defined as its typedef, the data model's four by the
triple (ADR 0126).

| set | C type, LLVM type | into the call | out of it |
|---|---|---|---|
| −2^(w−1)..2^(w−1)−1, w ∈ {8, 16, 32} | signed, `iw` | `trunc` from i64 | `sext` to i64 |
| 0..2^w−1, w ∈ {8, 16, 32} | unsigned, `iw` | `trunc` from i64 | `zext` to i64 |
| −2⁶³..2⁶³−1 | 64-bit, `i64` | as it is | as it is |
| 0..2⁶⁴−1, where the target realizes the unsigned word | 64-bit unsigned, `i64` | the unsigned word, `u64-of` from the word | the unsigned word |
| `ptr` | a pointer, `ptr`: only a target's own definitions have one (below) | as it is | as it is |
| `Option(ptr)`, a pointer that may be NULL (ADR 0084 item 9) | a pointer, `ptr` | none ↦ `null`, and a program has no some | — |
| a host type `host "T*"`, a handle kind (ADR 0146) | `T*`, `ptr` | as it is | as it is |
| a host type `host "i32"`, or `i8`, `i16`, `i64`: a number of C's that names a thing (ADR 0305) | the integer, `iw` | as it is, held at that width | as it is |
| `Option(K)`, K a handle kind (ADR 0146) | K, `ptr` | some(h) ↦ h, none ↦ `null` | the declaration's `niche` ↦ none, h ↦ some(h) |
| `String`, `where nulfree(a)` | `const char *`, `ptr` | its bytes, s + 8 (§4) | — |
| `Array(E)`, E one of the integers above, `llvm.float` or `llvm.double` (ADR 0323) | `const E*`, or `E*` where C writes it, `ptr` | the address of its first element, s + 8 (§4); the call asks its width, `sizeof(E)`, of the table | the table |
| `Array(R)`, R a record whose layout (§6b) has every field of one C type | `const R*`, or `R*` where C writes it, `ptr` | the columns laid side by side in the layout's order, a table of the call's own | each column, read back out of it where the table is lent `inout` |
| ∅, or `host stmt` | `void` | — | — |

**A program has no addresses** (ADR 0084 item 3, `core/address.go`, finding 213). An operation over `ptr` has a
domain no header states: which addresses are mapped, whose region each is in, until when. So the set is abstract
outside the target's own layers, as a type is outside its module (Reynolds 1983: a client with no operation that
answers or takes a T is parametric in T): a definition of a program, of a library, or of a library's `provides`
fragment names no operation, declared or defined, with `ptr` in its result or its parameters, and has no `ptr` in
its header; an entry point's parameter with no set, or `Any`, is not made one by its use. `Option(ptr)` at a
parameter is no address: its one value there is `'none`. What a target's definitions do with addresses is trusted as
its declarations are. The operations are so `inttoptr` and what reads through it (`llvm.pointer`, `str.at`), and
Win32's `HeapAlloc`, `HeapFree`, `VirtualAlloc`, `RtlZeroMemory`, and the allocator's own. A pointer Windows gives for
the life of the process is a kind of its own, as a handle is (`processenv.CommandLine`, item 13).

`trunc` is exact on the set it is applied to, and `sext` and `zext` are the embedding back, so the
call is ℤ's: out ∘ F ∘ in. The `declare` is the prototype's image, `dllimport` on a Windows triple,
and the convention is the triple's: `stdcall` is `x86_stdcallcc` on i686 and the C convention on
x86-64. A set that is no C type is refused when the target loads, and so is a C-string parameter
without `where nulfree`. The word's naturals, 0..2⁶³−1, are no C type: until ADR 0126 they were a
64-bit unsigned argument's set, with the signed word its result's, two sets for one type, and at a
result a claim no C function makes (HeapSize's (SIZE_T)−1).

**The arguments, as C writes them** (ADR 0118, 0130, 0131, 0132). `host expr call F(a₁, …, aₖ)`,
F the C identifier, writes C's arguments in C's notation, and each is read as a term over the
declaration's parameters and results:

| written | C argument | printed |
|---|---|---|
| `x` | the parameter by its C type (the table above); a table decays to its first element, s + 8 (§4); a bare struct by value (ADR 0129) | as above |
| `len(s)`, s such a table | its length in elements, as the C integer its `where` bounds it in: `len(s) <= 2^32-1` is a DWORD | the length at s, then `trunc` |
| `size(r)`, r a struct the call takes by its address | the size of r's layout on the triple, C's `sizeof` (ADR 0200) | a constant of the prototype's type |
| `"RICHEDIT50W"` | a C string constant, its bytes and a NUL, where the prototype has a C string: the member a C function indexes by a name (ADR 0201); a NUL in it is refused | the constant's address |
| an integer parameter where the prototype has a pointer | the pointer it carries, a message's lParam (ADR 0200) | `inttoptr` |
| `&x`, x a parameter whose set is a C struct | &x of a fresh copy of x's encoding, `const T*` (ADR 0130) | the copy's address, `ptr` |
| `&r`, r a result | the address of a fresh cell of r's set, which r is after the call (ADR 0131); of `Option(K)`, K a handle, a cell that starts NULL, and `'none` is NULL read back | an `alloca`, read after the call |
| `&b[lo]`, b such a table, lo ∈ ℕ ∩ W, `where` lo ≤ len(b) | &b[lo] | `getelementptr inbounds i8, ptr s, i64 8`, then `getelementptr inbounds i8, ptr %c, i64 lo · sizeof(E)` |
| `NULL` | C's null pointer | `ptr null` |
| `...` | none: the prototype's own, after the arguments it names. The function is then of any number of arguments, and what follows is what this declaration gives it, each of a type C passes there: a double and no `float`, 32 bits or more | the function's type at the call, `call i32 (ptr, ...) @F(…)`, and in its `declare`; never `stdcall` |
| `k`, an integer, in a family's member (ADR 0141) | the constant, of the prototype's parameter set at its position, within it | `iw k`, w that set's width |

`&x` is decided by its binder: a parameter is `const T*`, a result an out-cell. Nothing else of C is
written here: no casts, arithmetic, macros or fields; a constant only in a family's member. The term is **linear**: every parameter appears
exactly once, except that a table's address appears once and its length at most once, the
product (address, length) taken apart (ADR 0132); every result written `&r` appears once, and the
one result not written so is the C function's own return. **A segment** b[lo:hi] passed at a
table parameter s is not formed as a table: s is &b[lo] and len(s) is hi − lo, its domain the
segment's own, 0 ≤ lo ≤ hi ≤ len b, decided where the program writes it (ADR 0084, 0132).

**Through an address.** `host expr call p[0][12](p, …)` calls a function that no DLL exports by name and an object has: p an address, `p[0]`
the first word there, and `p[0][12]` the thirteenth word of the table that is there, each read as C reads it, `getelementptr ptr, ptr t, i64 k` and
`load ptr`. p is a parameter of a kind whose value is an address, never `Option`'s, and each place is a number that is written. The arguments are
written, are typed as any call's, and hold no constant, there being no other declaration to type one; `lib` is refused, for nothing is imported. The
convention is the declaration's, as ever. It is the form of a method of COM's ([com-research](../com-research.md) §4), and names nothing of COM.

Refused when the target loads: a parameter unused or used twice; `&x` of a set with no C layout
(a scalar the host writes is `cell(T)`, `_Inout_`); `len` of no byte table, or with no `where`
bounding it by a C integer type's top; `&b[lo]` of a table not of bytes, a signed offset, or a
`where` that does not bound lo by len(b) (directly, or as lo + m ≤ len(b) with m natural). The
spellings before ADR 0131, `call "F"`, `ref(x)`, `elem(b, lo)` and `null`, are refused naming
this one.

**A family indexed by a constant** (ADR 0084's P5, ADR 0141): a declaration with a constant among
its arguments is a **member** of its C function's family, `call SendMessageA(w, 1076, 0, &cr)` for
EM_EXGETSEL. Its arguments are typed by the function's **erased declaration**, the one calling the
same symbol with its parameters in order (`winuser.SendMessageA`), position by position:
- a constant takes the prototype's set at its position, within which it must lie;
- a pointer, `&x`, a struct's copy or a C string's bytes, where the prototype takes an integer, as
  SendMessageA's LPARAM, is **the integer carrying it**: converted by `ptrtoint` to that integer
  after its own conversion (s + 8 for a string).

So every member prints the erased declaration's prototype, and all of a program's calls of the
function agree as one `declare`: `(ptr, i32, i64, i64)` on x86_64, `x86_stdcallcc (ptr, i32, i32,
i32)` on i686. A member with no erased declaration in scope, an argument count other than its, or
a constant outside its set is refused when the target loads. Win32's prototype check reads a member
against the SDK's declaration of the function it calls.

**The forms the reader hands on.** The call is `(call "F" (args t…) CONV)`, each t a parameter's
name, `(amp x)`, `(elem b lo)`, `(len s)` or `null`; the results written `&r` lead the result tuple,
in order, each becoming a trailing parameter of `cell(T)`, and the header carries `(outs i…)`, their
positions, so the loader's `cells` form fills `out T` at each where a program omits them. A
declaration gains a **segment variant** at each byte table s whose extent it states, by `len(s)` among
its arguments or in its `where`: `F#seg`, s's table followed by `s#lo` and
`s#hi`, its call `&s[lo]` and hi − lo, its `where` the segment's formation conjoined with the
original's, len(s) read as hi − lo and s(e) as s(lo + e), and a claim on the buffer handed back read by the
same restriction. A second table's is `F#seg<i>`, two tables' `F#seg<i>-<j>`, and two segments **of one
buffer**, one of them written, `F#seg<i>=<j>` (ADR 0084 item 6): the one buffer and both ranges, its `where`
with their disjointness, l₁ ≥ h₁ ∨ l₂ ≥ h₂ ∨ h₁ ≤ l₂ ∨ h₂ ≤ l₁. The loader's
`(segments "F#seg" same i …)` form rewrites a call whose arguments i … are `b[lo:hi]` to the variant at the
most of them, the one-buffer variant first where the tables are one, before the state translation, so a lent
table's segment is the table lent. `sup(S)` and `inf(S)` in a declaration's claim are the set's ends on the
triple: `len(d) <= sup(basetsd.SIZE_T)`.

## 6b. A C struct: its layout derived from its definition (ADR 0128)

A header module states a C struct as two things, the set and its representation at a C boundary:

```oro
set RECT = record { left ∈ winnt.LONG, top ∈ winnt.LONG, right ∈ winnt.LONG, bottom ∈ winnt.LONG }
repr RECT c(left, top, right, bottom)
set CHARRANGE = record { cpMin ∈ winnt.LONG, cpMax ∈ winnt.LONG }
repr CHARRANGE c(cpMin, cpMax) pack(4)
```

**The set is the language's record** (data.md §4): a function on its labels, with no order. `r.left`,
`r with { … }`, `zero(RECT)` and a header's currying are a record's. **The layout is a
representation** (ADR 0083: at a host boundary the host's, stated, never chosen): the record's labels
in the C definition's order and its packing, read as the form `(c-layout NAME "p" "l" …)`, kept by
the target under the set's qualified name and read by this printer alone. The name is the C type's, its typedef (ADR 0126), so it denotes the set
and selects the layout, and a cell of it, `cell(windef.RECT)`, keeps the name where any other use
unfolds it to its record. A field whose set is another C type with a layout (FORMATRANGE's
`rc ∈ windef.RECT`) is laid out as that type.

**The layout is the fold L_{M,p,d}** (records-research §3.2, Theorem L), over each field's size k and
alignment a in the triple's data model M:
- k and a are w/8 for an `iw` of the table in §6a, the triple's pointer size for `ptr`, and N and
  A for a nested struct;
- under pack p each a is min(a, p);
- off₁ = 0, offᵢ₊₁ = ⌈offᵢ + kᵢ⌉ at aᵢ₊₁;
- A = max aᵢ, N = ⌈end⌉ at A.

**A cell of a C struct**, `x ∈ S inout` (ADR 0048), is a region: `alloca [N x i8], align A`, zero
filled. `(#ref v)` then stores each of v's leaves, and `(#deref r)` loads each one back. A leaf at
offset o is accessed at `getelementptr i8, ptr %c, i64 o` with its C type from §6a's table (the
`trunc` in, the `sext` or `zext` out), aligned min(A, o & −o). Padding is the zero fill's. In the
IR the cell's value is its leaves: `cell-ref` takes them, and `cell-get` names the leaf it reads.

**Checked, never trusted**: every declared struct's derived offsets, size and alignment are
compared with clang's `-fdump-record-layouts` on both triples.

**A field the declaration determines** (Theorem F, ADR 0128 item 12) is on the `repr` line alone,
with its C type's set, and not in the record, which is the program's view:

```oro
repr MEMORYSTATUSEX c(dwLength ∈ minwindef.DWORD = size, dwMemoryLoad, ullTotalPhys, …)
repr PRINTDLGA c(lStructSize ∈ minwindef.DWORD = size, hwndOwner, …, lpfnPrintHook ∈ ptr = 0, …) pack(ILP32 : 1)
```

`= size` is the layout's N, which the printer writes after the zero fill, into a fresh cell too, since
a host reads it before it writes. `= 0` is the zero fill's, and so are a hook and a template never
passed. `= len(m)`, a sibling table field's length, is built (ADR 0136 item 1, below).

**A packing the data model states**, `pack(ILP32 : 1)`, is a function of the triple's model, ILP32
or LLP64 by its pointer's size: commdlg.h's `#if !defined(_WIN64)` pack(1), a definition reaching
_WIN64 and so the model's (ADR 0126's criterion). `pack(p)` alone holds on every model.

**A struct parameter is a value passed** (ADR 0084 P2), its set the bare record set, a fresh copy of
the record's encoding, `(#ref "T" leaves…)`, which the host only reads and nothing reads back.
A struct the host fills, `_Out_`, is a result, `fn GetClientRect(w ∈ windef.HWND) (rc ∈ windef.RECT,
r ∈ minwindef.BOOL)` with `call GetClientRect(w, &rc)` (ADR 0131), and `cell(T)` is the `_Inout_`
form. How C receives a struct is the call's, not the header's (ADR 0130): `const T*` is `&x`, the
copy's address, `call RegisterClassA(&wc)`, and a bare `x` is the struct **by value**, as its
prototype writes it (ADR 0129), `call PtInRect(&rc, pt)`. By value, the call passes the copy's bytes as
the triple's ABI passes an aggregate, measured against clang 23.1.4:

| triple | 1, 2, 4 or 8 bytes | any other size |
|---|---|---|
| x86_64 (Win64) | the integer of its bytes, `iN`, a load of the copy | the copy's address, `ptr` |
| i686 | `ptr byval([N x i8]) align 4`: the bytes on the stack, which clang writes as its `i32` fields where they fill it exactly and as `byval` otherwise | the same |

stdcall's `@N` follows, since LLVM counts a `byval` argument's size.

**A C string field**, `lpszClassName ∈ String` (Theorem P′), is laid out as a pointer, written as the
string's bytes, s + 8 (§4), and lent for the call. Its `nulfree` is the declaration's `where`,
`where nulfree(wc.lpszClassName)`, a parameter's projection decided on the leaf it reads. Reading one
back is ADR 0091's C string into ours, not built.

**Zero.** A pointer's zero is null, the all-zero encoding, so `zero(T)` exists for a struct whose
pointers are handles.

**A table field** (ADR 0136 item 1), `dwTypeData ∈ Array(0..255)`, is laid out as a pointer, C's
`char *`, and its size beside it is a determined length, `cch ∈ minwindef.UINT = len(dwTypeData)`.
At a struct's cell the field is a fresh copy, `alloc(table(n, k ↦ t[k]))` (core/outcell.go), a
birth the IR places, typed by the field's set as a C parameter's table is (Theorem D′'s class, the
copy and the table read back one storage), and written as its bytes, t + 8. Its length n = len(t) is
claimed in the field's C type, an obligation of the call: the encoding is defined only where the
length is a `UINT`. The pointer is the layout's, so the table read back after the call is the copy
the reference was written with, whatever the host left in the field (GetMenuItemInfoA with `cch` 0
rewrites it), and its length is the copy's, a fact derived from the reference's term: the host
writes bytes, never the header. The read stays opaque on the IR, so the host's writes into the copy
are never assumed away. **The copy is moved into the cell and out at its read**
([fieldfree](../../gauntlet/results/fieldfree-2026-11-25.md)): where the cell's one read of that leaf
follows the reference in its region and the cell meets nothing but host calls and its reads, the read
is the copy's one owner, released after its last use as any owned table is; otherwise the copy
escapes, a leak of one region per call and never a use after free.

**A list of C strings** (ADR 0163), a field whose set is a table of strings or of tuples of strings,
`lpstrFilter ∈ Array((String, String))`, `pFrom ∈ Array(String)`, is C's `PCZZSTR`: laid out as a
pointer and written as the bytes of E(t) = s₁ 0 ⋯ sₙ 0, the call's term (core/outcell.go), a
tuple's components flattened in order, each part claimed `nulfree(s) && s != ""`; the String's
own trailing 0 ends the list. **A `const char *` field**, a String or such a list, is not read back
after an `inout` call: const is the host's promise, so the field is the value written.

**An Option at a pointer field** (ADR 0164), `Option(String)` or `Option(K)` for a pointer kind K,
is a niche at NULL: written by the section s(none) = NULL, s(some(x)) = x's pointer (a string's
bytes, s + 8, claimed `nulfree`), and a kind's read back by the retraction r(NULL) = none, r(p) =
some(p), r ∘ s = id because NULL is no value's encoding, written as one variant with a computed tag,
⟨if NULL?(p) then none's tag else some's tag, p⟩ (ADR 0042), never a conditional of two sums. An
`_In_` struct's copy takes the section as a cell's reference does. The leaf the IR reads is its C value, K or
`ptr` (`core.CLeafType`); an Option(String), `const char *`, is not read back. The loader's own
primitives carry it: `#cstr-bytes`, `#null:K` and `#null?:K`, the LLVM layer's `null` and `is_null`
typed at the kind.

**An inline array** (ADR 0136 item 3), `cFileName[260]` in the layout (read `(arr "cFileName" 260)`) over a record's `cFileName ∈
Array(0..255)`, is 260 bytes of the struct itself, aligned 1; of another C type, `m[6]` over `m ∈ Array(llvm.float)`, or of a record with a layout, `at[2]` over `at ∈ Array(V2)`, it is N of them side by side, aligned as one is ([inlinearray](../../gauntlet/results/inlinearray-2027-01-01.md)). The field is a fresh copy of the table, as a table
field's is, and its length is the declarator's: claimed, len(t) ∈ {260}, at a cell the program writes
(core/outcell.go) and at an `_In_` struct (core/record.go), since the printer copies that many bytes into the struct
before the call, and out of it into the copy where the leaf is read. An `out` struct with one is a reference to the
set's zero, its arrays `alloc(table(N, 0))`, where any other `out` struct is a zeroed region alone. So the table read
back is N long by the copy's own term. Nothing links a memcpy (§2): the bytes go as words, the rest by halves.

**A nested struct by its address** (ADR 0136 item 2), `&prc` in the layout (read `(ptr-to "prc")`) over a record's
`prc ∈ windef.RECT`, is laid out as a pointer. The nested struct lies **in the same region, after the struct**, at the first
offset its alignment takes, and the field is written with its address, in a fresh cell too. So an encoding is a function of
the record into one region of Extent bytes, aligned as its most aligned struct, and each nested leaf is a leaf at an offset
like any other. It is read back from where the layout put it, never through the field, which the host may rewrite. A field
by pointer whose set has no C layout is refused at the load.

**A struct C answers** (ADR 0291's step), `fn GetColor(x) (Color) { host expr call GetColor(x) }`: the call is a map S → T read as the writing of T's cell, so the result is one written through `&r` that C's prototype says differently. Of 1, 2, 4 or 8 bytes it comes back in registers, `iN`, stored in the
cell; of any other size the call is given the cell's address, `ptr sret([N x i8]) align A`, on both triples, as clang 23.1.4 prints them. With `stdcall` on i686 it is refused, saying so: no function we declare is one.

Not yet (ADR 0128 item 13): a nested struct whose pointer may be NULL.

## 6c. A callback: a function of ours at C's convention (ADR 0133)

A header names a callback type as a claim, a λ's header without a body (ADR 0053), and gives its C
signature as a `repr`:

```oro
set WNDPROC = fn(h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (r ∈ minwindef.LRESULT)
repr WNDPROC c(h, m, w, l) stdcall
```

- **The reader's forms**: the claim is read `(callback-set Q (x "S")… (r "R"))`, and the
  convention after the C signature `(conv "stdcall")`; a lifted function's IR_P text carries
  `(callback "Q")` after its results, so a printer reads its signature off the target (ADR 0038).
- **The set** is `callback Q` for the claim Q, opaque to every set operation, and at a C boundary a
  `ptr`, so a struct field of it is the triple's pointer in the layout (§6b).
- **The `repr`** lists the claim's parameters in C's order, each once, and the convention, `stdcall`,
  or none for C's default (ADR 0174: Q's kind says signature, where a layout is a record set's).
  Each parameter's set is a C type, as a prototype's is (§6a), and so is the result's.
- **A value at the field** is a closed λ of the claim's arity, or a definition's name, its
  η-expansion. Anything else is refused, naming what the λ captures.
- **The λ is lifted** to a program function `F~cb`, built as a kept definition is (ADR 0113): its
  parameters assumed in the claim's sets, its result a claim in the claim's result set, every
  obligation decided under them.
- **The wrapper** `F~cb~c` is the function the host calls, at the claim's convention and C's types:
  each argument widened to the IR's type, by `zext` for an unsigned C type and `sext` for a signed one,
  the call of `F~cb`, its result truncated to the C result's type.

  ```
  define internal x86_stdcallcc i32 @"wndproc~cb~c"(ptr %a0, i32 %a1, i32 %a2, i32 %a3) #0 {
  entry:
    %b1 = zext i32 %a1 to i64
    …
    %r = call i64 @"wndproc~cb"(ptr %a0, i64 %b1, i64 %b2, i64 %b3)
    %c = trunc i64 %r to i32
    ret i32 %c
  }
  ```
- **The field's value** is the wrapper's address, the call of the primitive `F~cb~addr`, whose
  template is `getelementptr i8, ptr @"F~cb~c", i64 0`: a value, so the struct's copy stores it as
  any pointer leaf.

## 7. Control: regions into blocks

Structured SSA (ADR 0032) prints as basic blocks, and a region's parameters and an operation's results
are **slots**: an `alloca` per value in the entry block, stored where control passes to it and loaded
where it is read. `clang -O2`'s mem2reg makes them φ-nodes, the front-end idiom clang uses for C. A
statement's value is an SSA register `%vN`, its IR_P number.
- **`if c {A} else {B}`**: `br i1 c, %then, %else`; each arm's `yield` stores the results and branches
  to the join.
- **`loop (init z…) body`**: the parameters are stored with z and the body's block entered; `continue`
  stores the new values and branches back to the body's head, and `break` stores the loop's results and
  branches to the exit.
- **A branch both of whose arms continue, computing only operations with no undefined behaviour**
  (constants, `+ − · neg`, the Boolean operations, comparisons; never a division, a load, a call or a
  trap) is one back edge whose arguments are chosen: both arms computed, then `select` per argument
  (ADR 0080 item 2). It is sound under poison, since `select` takes none from the operand it does not
  choose (LangRef). It is printed by hand because clang `-O2` does not make it: the sieve's count of
  unmarked bytes ran at 0.99 of MASM as a branch and 0.63 as selects (backend-2026-10-26 §4).
- **An `if` whose value is data, both arms computing only such operations**, is that `select` too, and one
  that only says where to go is a branch: a truth value is control where a branch is taken by it, alone or
  through another such `if`, and any other value is data
  ([choice](../../gauntlet/results/choice-2026-12-28.md): three counts of letters in 0.52 of the time,
  and the tokenizer 1.28 times slower where every truth value was computed). A flag of an arm not chosen
  may be false, and says nothing, by the same rule of poison.
- **`branch c`** at a region's end is `br i1`.
- **`unreachable`** is LLVM's `unreachable`, after the call to `abandon`.
- **A π-parameter** is its source renamed (L9): it prints nothing, and reads of it read its source.

## 8. The function and the entry point

An exported function prints as `define internal` with its parameters and its result, its result type
LLVM's for a single result and an anonymous struct for several. The entry point `oro-main` is
`define void @main()`, ending in `ExitProcess(0)`; every function is `nounwind`. A function's name is
its IR name with `-` made `_`.

**φ, the facts printed as LLVM's attributes** (assessment-2026-11-16 item 5, one kind at a time):
- **`range(i64 lo, hi + 1)`** on a parameter or the single result whose IR_P type is a range
  narrower than the word (phi-range-2026-11-17). A printed function is a kept definition or a library
  instance, whose parameters' sets are proven at every call (or the call is inlined, P4) and whose
  result's set is the claim decided at the definition (ADR 0072). So no argument or return lies
  outside, and the attribute adds no poison. The unsigned word, a Boolean, a pointer and the whole
  word have none.
- **`icmp samesign`** on a signed order whose two operands the IR proves on one side of 0, both
  lo ≥ 0 or both hi < 0 (phi-samesign-2026-11-17). There the signed and unsigned orders agree, so
  LLVM may read the comparison either way, and the flag's poison, operands of differing signs,
  never occurs.
- **`nonnull dereferenceable(8) align 8`** on a parameter or result that is a table or a string
  (phi-ptr-2026-11-17). Each such value is a region's address, which traps on null and holds n·w + 8
  bytes and its zero byte (§4), or a string literal's 8-aligned global, so the length's word is always
  there. A cell and a raw `ptr` take none.
- **`noalias`** on a kept definition's lent buffer (phi-noalias-2026-11-17). R2 hands a buffer to one
  call once, and a table frozen from it is no longer a buffer (R3), so during the call its region is
  reached only through that parameter. A table the callee only reads takes none: it may alias
  another read-only table, which LLVM allows, but nothing is claimed of it.

## 9. Built in order, each with a time limit

1. ~~**The printer and the target, for the differential suite's windows cases**~~ **built** (llvm-2026-11-02): §3–§8 for
   the operations those cases use. `targets/windows-llvm/` with `kernel32.oro`, and `lib/win/fmt`'s
   printing written in the language's operators over a byte table, as ADR 0080 item 5 says programs
   naming x86 instructions move. The differential runner gains the target, and every case that runs on
   windows runs on it with one answer.
2. ~~**The gauntlet's sieve at parity**~~ **built** (llvm-2026-11-02): 0.65 of `ir/x86`, 0.64 of
   hand-written MASM.
3. **Σ_LLVM's stateable families declared** (`instructions.oro`), each with a differential case: **after step 4,
   and by demand** (hamza agreed the order, 2026-11-03): a family is declared when a program needs it,
   TinyRetroPad's first (CLAUDE.md 6c), each with its case.
4. ~~**MASM retired**~~ **built** (ADR 0080 item 5, mastretire-2026-11-03): `ir/x86`, `x64.oro`,
   `msvcrt.oro` and `lib/win/fmt.oro` deleted, `windows-llvm` renamed `windows`, the programs naming
   x86 instructions ported to the language's operators, and the Win32 survey's writer to `call` and
   `declare`.

**Not in these steps**: the narrow scalar widths (ADR 0083's register rule), `noalias` on buffers
(ADR 0080 item 2's next flag, measured when printed), 32-bit (`i686`, ADR 0080 item 3), the rung above
the word on LLVM (native `iN`, ADR 0083), `range` attributes.
