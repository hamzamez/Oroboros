# 0316 — A target is told which loops are folds, and does with them what its machine does

Date: 2026-12-29
Status: Accepted (hamza, 2026-12-29: "I don't want the language to support the GPU by default. I want the surface to be clean enough that when I create a new target … the interface stays the same. The backend uses the instruction provided by the target"). Amends [ADR 0085](0085-a-vector-is-a-representation-of-a-table-and-a-fold-vectorizes-iff-it-is-a-homomorphism.md), items 4 and 7. **Item 2 is not built.**

## Context

A target is made outside the compiler, with a printer of its own that reads the IR's text ([ADR 0315](0315-a-target-names-its-own-printer.md)). One for a shader, for a chip with lanes, or for a library of tables wants the operations on whole tables: each thing made into another, a choice at
each place, all of them put together. What it was given was looked at:

- `array { t[i] * k : i ∈ 0..len(t) - 1 }` reaches it whole, `(tabulate %n REGION)`: a length, and what stands at place i. Nothing in the region writes, so the places may be done in any order or at once. **That is `each`.**
- a choice at each place is the same with an `if` in the region. **That is `pick`.**
- a sum over a table reaches it as any loop, with its counter, its test and its `continue`. That it is a sum is lost.

## Decision

1. **The language and the library get no word for this.** A program writes a rule, or a fold, `next/fold`'s or a loop, as today. No width, no device, no kernel.
2. **The IR's last text says which loops are folds**: `(loop ends (fold add %8) (init …) REGION)`, where
   - the loop counts from 0 by one to an end known before it starts, and is left there alone;
   - the state named is made at each turn by the operation from itself and a value that does not read it, and nothing else in the loop reads it;
   - **the operation is associative and commutative on the sets it has there**: ℤ's `+ · & | ⊕`, the least and the greatest, `mod` a constant kept; F64's least and greatest. Not F64's `+` and `·`, whose answer changes with the order (ADR 0085 item 3);
   - **every sum of some of its values, in any order, is proven inside the word.** Of values that are not negative the whole's proof is enough. With both signs it is the sum of their sizes that must fit; where that is not proven the mark is not made.
3. **The mark is a permission and never an order.** The region is there, so a printer that does not read it prints the loop, and the four in the compiler go on as they are.
4. **What the machine is, is the printer's**: lanes and their number, a kernel over a grid, a call of a library. The compiler hears nothing of it.
5. **Its soundness is asked by running it**: the interpreter runs a marked loop over its places in a drawn order, in parts put together at the end, and the answer is the loop's. Planted: a sum of F64 marked; a sum with both signs whose parts leave the word; a state read in the loop.

## Why not

- **`each`, `fold` and `pick` as names a target realizes**, `realize fold = …` in its file: a second way to write what rules and folds say, and a program that used it would run fast and the same program with a rule would not. The meaning is there; it is the printer that was not told.
- **A type of vectors, a width in a program**: ADR 0085's "Why not".
- **A pass that writes the lanes in the IR**: right for one family of machines, and wrong for a shader, which has none.
- **Let each printer find the folds itself**: it could; it would then prove the law and the sums again, outside the check, in each target.
- **Marking stores into a table that do not meet** (ADR 0085 item 2's third form): a program that can says a rule. Later, if one shows a loop that cannot be one.

## Consequences

- The first who gains is whoever writes a target; the GLSL one, being tried outside, needs none of it: a shader is one dot.
- **Measured by hand** ([golanes](../../gauntlet/results/golanes-2026-12-29.md)): Go 1.27's experimental lanes make a sum 2.3 to 3.5 times faster and a product of two tables no faster. Windows has LLVM's own vectorizer, which finds these already
  ([cpu-2026-11-19](../../gauntlet/results/cpu-2026-11-19.md)).
- docs/spec/ir.md gets the mark when it is built.
