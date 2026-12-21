# What a λ gives its host, and what its count says, 2026-12-21

The plan's item 2 ([assessment-2026-12-21b](../../docs/assessment-2026-12-21b.md) §5), two findings of declaring the survey's names.

## The algebra

**An answer is an argument.** A host applies the λ and receives its answer: the answer flows into the host as an argument does, and
what the host may be given is one relation, the verifier's (W5), whose edges the target states (`axiom String ⊆ go.bytestring`, the
encoding of the language's text as the host's). A call's argument was checked by it; a λ's answer by its own rule, which refused
every value of the language at a host's set, so `os.Expand`'s λ could not answer `"1"`. Both are now `languageAgrees`.

**A count is a trip bound.** The analysis takes the cells a λ writes as a loop of the host's activations, whose fixpoint it widens;
a callback over a table already bounded the activations by the table's length (Theorem 1 over the activations, trip.go), so a cell
counted once per call is within B steps of its value at the call. A count the claim states, `calls 1` or `calls 0..3`, is the same
bound with its top known, and is now read as one: `c := c + 7` in `subtle.WithDataIndependentTiming`'s λ is 7 after, not unbounded.

## Paid and bought

- **Bought**: a λ may answer its host what a call may give it; a stated count bounds what the λ writes.
- **Compiler**: some 25 lines (`eval/call.go`, `eval/claim.go`, `ir/interval.go`); two planted faults (`PlantAnswerNoArgument`,
  `PlantCallsCountIgnored`), one test.
- **Emitted text, proofs**: none of the corpus's (no program states a count of its own, and none answered a literal), measured by the check.
