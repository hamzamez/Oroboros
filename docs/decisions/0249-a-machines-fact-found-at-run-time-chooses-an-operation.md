# 0249 — A machine's fact found at run time chooses an operation; windows stays at the first level

Date: 2026-12-18
Status: Accepted (hamza, 2026-12-18: "v1", to "the instructions' flag: its default, an x86-64-v3 member by default, or v1 with a
run-time test"). **Built
2026-12-19** for its first use, the row's code generation ([rowasm](../../gauntlet/results/rowasm-2026-12-19.md)): the kernel is the row, so the branch of item 2 is one a row, as Go's is; made once a call or once a run it was
2 to 4% faster and the program 1.8 times the size. Amends nothing; extends ADR 0225's
choice of a realization from facts proven while compiling to a fact of the machine found while running.

## Context

Go's `math/big` chooses its row kernel when the program starts: `addMulVVWW` in `arith_amd64.s` takes MULX, ADCX and ADOX, two carry
chains at once, where CPUID says the machine has BMI2 and ADX, and the plain kernel where it has not (pidigits2-2026-12-16). Windows is
x86-64 at its first level (ADR 0142: "baseline stays the default"), and the `windows-v3` member gains MULX and BMI2 but not ADX, which
no x86-64 level includes: π at 6,000 digits ran 7–10% faster there in one set, about 4% in a quieter one (heapone-2026-12-16). So
the gap the standing measure names is partly the machine's instructions, and three answers were open: a machine's fact **declared**
(a member at a higher level, the program running only there), **absent** (the first level, the gain left), or **tested by the run**.

## Decision

1. **Windows stays at x86-64's first level by default.** Every program built for `windows` runs on every x86-64 machine; `windows-v3`
   stays the member that states its level (ADR 0142).
2. **A fact of the machine may be found at run time and choose an operation.** A target declares such a fact as a test the program
   runs once (CPUID's leaf 7, its BMI2 and ADX bits), and a realization may name, beside its default term, a term for when the fact
   holds: `realize OP = A, B when FACT` in the manner of ADR 0225's later operations. The choice is a branch on the fact's value, taken
   where the operation is a function (a kernel the program calls), never inside an expression, so one test costs one well-predicted
   branch a call. Both terms are the realization's and both are decided as any realization is: each a term over host operations whose
   meaning is OP's, so the program's answer is the same on every machine (ADR 0009's rule, read across machines).
3. **The test is a host's declaration**, like any: its result a set of facts, its purity that of a constant of the run, so it is read
   once and its value kept.

## Why not

- **A member at a higher level by default** (`windows` at x86-64-v3): every program would refuse to start on a machine without AVX2,
  for a gain measured at 4–10% on one kernel. hamza chose the first level.
- **The first level and nothing more**: leaves the instructions Go by hand uses at run time, the part of the gap no compiler change
  reaches (kernels-research §7).
- **Function multiversioning by the C toolchain** (`target_clones`, an ifunc resolver): it chooses a whole function by a resolver the
  loader runs, outside the IR's text, so `cmd/check` could not see what each machine runs (ADR 0142's reason against flags on the build
  line). The choice belongs in the module.
- **Choosing per expression**: a branch inside a product's inner loop on every digit; the choice belongs where a kernel is called.

## Consequences

The row's code generation (the plan's item 4) builds the first instance: the row kernel with MULX and ADX chosen by the test, the
plain one otherwise, both realizations of one operation. The differential runs both on a machine that has the facts by forcing the
test's answer, so neither term is a path nothing runs.
