# The schoolbook row printed as two carry chains, chosen by the machine, 2026-12-19

Research for the plan's first item, by hamza's Q1 and Q2 (kernels-research §6) and ADR 0249, after
[rowbound](../gauntlet/results/rowbound-2026-12-19.md) measured the bound: our row 0.69–0.71 ns a digit product, the same row with
MULX, ADCX and ADOX 0.47–0.50, Go's 0.36–0.39, LLVM's own wide product 0.55–0.56 and code per size.

**Built the same day** ([rowasm](../gauntlet/results/rowasm-2026-12-19.md)), with three differences from §3 and §5: eight digits a turn
and an aligned loop, without which the kernel's speed was the linker's accident; the digits' signs among the premises; and one body, the
loop printed after the kernel and taken where the machine has not the instructions.

## 1. The algebra

Algorithm M's row is o ← o + y·a·B^j over [0, ma), one digit tᵢ a turn:

    tᵢ = aᵢ·y + oᵢ₊ⱼ + kᵢ,   oᵢ₊ⱼ ← tᵢ mod B,   kᵢ₊₁ = ⌊tᵢ / B⌋,   k₀ = 0,   o_{ma+j} ← k_ma.

With aᵢ, y, oᵢ₊ⱼ, kᵢ ∈ [0, B), tᵢ ≤ (B − 1)² + 2(B − 1) = B² − 1, so kᵢ₊₁ ∈ [0, B): the row is a fold whose state is one word. Split the
product, aᵢ·y = Hᵢ·B + Lᵢ (MULX, flags untouched), and the same digit is a sum of three words and two bits:

    oᵢ₊ⱼ ← (Lᵢ + Hᵢ₋₁ + c) + oᵢ₊ⱼ + d   mod B,   with c, d ∈ {0, 1} the two carries out of the two additions,

so the row is the composite of two full adders (ADR 0108's φ, twice) over one index domain: the state (H, c, d) ∈ [0, B) × {0,1}²
and the last digit H_{ma−1} + c + d. The two adders are independent chains, CF's and OF's, which is what ADCX and ADOX are, and why
a row in them needs no carry moved through a register (Go's `addMulVVW`, GMP's `mpn_addmul_1`).

The two forms compute one function of (o, a, y, j): the fold's state differs, (k) against (H, c, d), and kᵢ = Hᵢ₋₁ + cᵢ + dᵢ by
induction, since both are ⌊(sum so far) / B^i⌋. That is the identity a witness checks.

## 2. Where it is

The row is written in the language already: `macrow` (`targets/llvm/nat.oro`), whose loop IR_P holds as

    loop (i, k):  i < ma ->  t = index(a, la, i) * y + o[i + j] + k  (the double word, ADR 0103)
                             o[i + j] := t & dm;  continue(i + 1, t >> dbits)
                  else    ->  o[i + j] := k

with the decision's facts: a's digits, y and o's in [0, B), k in [0, B), i + j inside o (rowread-2026-12-17). Hamza's Q1: "a loop
whose IR_P proves the premises is printed as one inline assembly block". The premises are exactly §1's: each leaf a word in [0, B)
(the facts), the sum's uses φ's two reads (ADR 0108 item 3), and the loop's shape the fold above, its index stepping by one from 0 to
a bound, its one carried word the sum's high part.

## 3. The printing

- **Recognition** (a pass of `ir/llvm`, beside `carry.go`): a loop of that shape, matched on IR_P's text, as ADR 0108's adder is, so a
  reprint from the text chooses the same. Anything else is printed as now.
- **Two bodies and a branch** (ADR 0249 item 2): the loop printed twice, as now and as one `call void asm sideeffect` block (the
  rowbound kernel: `mulx`, `adcx`, `adox`, the counter by `lea` and `jrcxz`, the last word taking both carries), and a branch on the
  machine's fact before it. The choice is a call's, not a digit's: one well-predicted branch a row.
- **The fact** (ADR 0249 item 3): a host declaration on `windows`, CPUID's leaf 7 (EBX bits 8 and 19, BMI2 and ADX), its term an
  inline `cpuid`, read once a process into a global and kept: a constant of the run. `windows32` has no ADX row (its word is 32 bits),
  and `windows-v3` states BMI2 and not ADX (x86-64-v3 does not include it), so the test is the same there.
- **Forcing the fact** (ADR 0249's consequences): `ORO_MACHINE_FACTS` at run time sets the fact's answer, so the differential runs
  both bodies on this machine, and neither is a path nothing runs.

## 4. What checks it

- **A witness**: random rows (every ma from 1 to 64, j from 0, digits from the extremes B − 1 and 0 and random) through both bodies,
  against the row's meaning in ℤ, on windows; the differential's big cases with the fact forced each way.
- **Planted faults**: the recognition taking a loop whose carried word is not the sum's high part (`PlantRowAsmAnyLoop`), and the asm
  block cutting the chains each turn, rowbound's first bug (`PlantRowAsmChainsCut`), each refused or answered wrong by the witness.
- **The measure**: Catalan's numbers at C(1500) and π at 6,000 digits on windows, against Go by hand, on a quiet machine, interleaved,
  baseline built at the base commit (CLAUDE.md's compile-time and run-time rules).

## 5. What is not here

- Unrolling the asm row (Go's eight digits a turn): after the one-digit row is measured in the programs.
- Karatsuba's leaves (kleaves) and the square's rows: the same idiom where their loops have the shape, each measured.
- A language construct for machine facts in a program: the facts are a target's, as ADR 0249 decided.
