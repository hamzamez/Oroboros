# A crash beside a store leaves the buffer as it is

Date: 2026-11-24. hamza, 2026-11-24: "go ahead always mathematical and algebraic", on the defect ADR 0119
named: an `abandon` arm in a borrowed buffer's code did not compile, so a store the compiler could not
prove was guarded by skipping it.

## Measured first

On HEAD (947a0c27):

| program | Go and windows |
|---|---|
| `put(b ∈ Array(Int) linear, i, v) { if i ∈ 0..len(b)-1 { b[i] := v } else { abandon(…) } }` | refused, *a store writes into #nl14, which is a frozen table* |
| the same `if … else { abandon(…) }` in a loop writing a local buffer | refused, *a tuple pattern of 2 names … every exit must give 2 values* |
| the same without the `else` | compiles, and `put(b, 7, 1)` on three elements silently writes nothing |

The reduced term showed where. The state translation was right: it hands the crash the continuation
that takes the buffer's next version apart, `((abandon "bad") (fn (#nl5 #nl6) (#nl5 1)))`. The reducer
left that stuck, and the buffer was read from a crash.

## The law

`abandon` is crash : E → 0, and 0 is the initial object: one arrow 0 → Y into every Y, so k ∘ h = h for
every continuation k and every h into ∅ (ADR 0090). The reducer applied it at an argument (`absorb`) and
not at an application's **head**:

    ((h w) k…)  ⟶  (h w)      h into ∅, every k pure

And for a tuple pattern taking a loop's exits apart, πⱼ ∘ h = h: a crash is every component of an exit,
whatever the pattern's arity.

## What was built

1. **`core/reduce.go`**: the head rule, beside case-of-case's commuting conversions, which push an
   eliminator through what β leaves in operator position. `PlantCrashAtHeadStuck` is its fault.
2. **`emit/prodresult.go`**: `projectTail` takes a call into ∅ as its own component.
   `PlantCrashExitHasNoComponents` is its fault.
3. **`TestACrashBesideAStoreLeavesTheBufferAsItIs`** (cmd/build): `put` written with `expect`, the form the
   book teaches for giving up, prints 7 and stops with its reason on four targets, the line after it not
   run; the loop form prints 30; each fault restores its refusal.
4. **The book**: §16.6 shows `put`, and why a crash owes no buffer.

## What failed first

- **The first witness always crashed.** `i < 4` over three elements reaches `abandon` on every run, so the
  decision proved the code after the loop unreachable, and a value whose fact is ⊥ was then refused as ⊤.
  The same happens with no buffer on windows (finding 128), so it is older than this step, and it is
  recorded, not fixed here.
- **The rule overflowed the Go stack.** Written inline in `normalizeStep`, its few lines grew the frame
  that Ω's reduction recurses through, which CLAUDE.md records as within 8 bytes of the stack at
  `MaxDepth`. The book's Ω and Y examples then crashed the compiler instead of meeting the step limit,
  and 135 tests did not run. Moved to `crashAtHead`, never inlined, as `recordClaim` was for the same
  reason.

## Paid and bought

| | |
|---|---|
| compile time, run time, emitted text, proofs | 1.07× the baseline's median; all 852 runs byte-identical, since no program in the corpus had a crash beside a store, which was refused; 12,652 of 12,706 operations and 1,599 of 1,901 loops, unchanged |
| refusals changed | the two above, now compiling |
| compiler lines | 12 in `core/reduce.go`, 6 in `emit/prodresult.go`; about 100 of test |
| a rule made less general | none |

## Not built

- The guarded stores of `lib/` and of the numeral library rewritten as `expect`: each guard stands for a
  proof owed, not an error, and changing them changes emitted code.
- Finding 128, the facts of code after a loop that never exits: fixed the same day,
  [never](never-2026-11-24.md).
