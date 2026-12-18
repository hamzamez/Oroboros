# A JSON grammar written in J: what it needed, and what it costs

*2026-12-17. The plan's item 2 (set 2026-12-17, the third): a grammar written in the language before anything is built for one,
what fails named. ADR 0246, tower-research §3.3 and §5. Time limit a day; it took an evening.*

## What was written

`examples/json/grammar.oro`, 150 lines: JSON's grammar as six rules (value, object, pair, array, string, number), built by
combinators (`lit`, `range`, `alt`, `many`, `opt`, `call`, `cat`) at the static level into the program of a parsing machine
(Medeiros and Ierusalimschy, DLS 2008, LPeg's), one loop over the bytes with an explicit stack of returns and backtrack points,
recording each captured rule's open and close as events in postorder; then a semantics, how many values and how deep the
containers nest, folded over the events by a second loop. It answers `values * 1000 + depth * 10 + ok`.

**tower-research §5's claim held: no recursion was needed at either level.** A rule refers to another by number (`call(r)`,
an index into `starts`), so compiling the grammar walks each rule's finite right-hand side, which staging folds: a probe of
`alt(cat(lit, lit), lit)` came out as five constants. The cycle value → object → pair → value lives at run time in the
machine's stack, a table and a loop. Staged, the program proves 43 of 43 integer operations inside the word on all four
targets, and 2 of its 3 loops end; the machine's own loop is not proven to end, and a PEG's termination is undecidable in
general, so that is the expected answer.

Run on Go: `{"a":[1,2],"b":true}` 5 values, depth 2, valid; `[[[1]]]` 4, depth 3; the unterminated object, a lone `]` and
`[1,]` refused; whitespace and an escaped quote read; 200 objects of 8 values each, 1,601 values at depth 3.

## What failed first, each named

1. **A backward loop's exit bound** (compiler, a missing fact). `q = loop q = sp { q > 0 && … -> again(q - 1); else -> q }`
   exits with `q >= 0`, and `kpc[q - 1]` under `q != 0` was refused: `0 <= q - 1 does not follow, known: q <= 64`. Written
   `q <= 0`, marked in the file.
2. **An integer encoding loses what each instruction's field is** (my representation). One integer per instruction made
   `starts[arg]` at a `call` unprovable: the table's elements are one wide range, and that a call's argument is a rule
   number is a fact of each element, not of the table.
3. **A sum's payloads cannot be sets** (a language rule). The instruction set is a sum, `'byte(0..255) ∪ 'call(0..5) ∪
   'choice(-4096..4096) ∪ …`, and the machine a `case` over it, which would give each arm its payload's set. Refused: "a
   constructor's payload is a set's name … a constructor has no contract to decide it"; a named range is refused the same
   way. The program uses a tuple of fields instead, `(tag, byte, offset, rule)`, which a table holds one column a field, each
   column its own values: `starts[r]` is then proven. The sum is the algebra; the tuple is the workaround.
4. **A table made by a rule stays its rule where it is read at a run-time index** (compiler, a choice of representation).
   `cat` makes `array { if k < len(a) { a[k] } else { b[k - len(a)] } : k ∈ … }`, and `prog[pc]` at the run's `pc` became a
   binary search over the concatenation's structure: 1,804 lines of Go, 51 one- and two-element tables, nested comparisons on
   `pc` to each leaf. Every entry is a constant; read at a run-time index, the table should be one constant table, one load.

## Measured

Go 1.26, the same 200-object document (15 KB), three runs each, interleaved:

| form | MB/s | per document |
|---|---|---|
| the grammar, as written (`prog[pc]` the rule's search) | 9.7 | 1.54 ms |
| the grammar, the program copied into four buffers first | 24.5 | 0.61 ms |
| `tokenize.oro`, the hand-written tokenizer, compiled | 490 | 31 µs |

The tokenizer classifies and matches brackets and validates no grammar, so it is a bound, not the same algorithm: the gauntlet's
rule (same algorithm) is not met, and no parity is claimed. **Compile time**, `gen` built and warm: the grammar 10.6 s as
written, 4.1 s with the program in buffers; the tokenizer 0.7 s. Profiled (`gen -cpuprofile`): 66% of the 10.6 s is the
prover's invariant search (Houdini) over the machine loop, whose fetch's binary search gives it some 300 branches; the
combinators' staging is negligible.

**Each gap classified** (the standing rule, after the profile):
- the fetch, 2.5× of the run and 6.5 s of the compile: **compiler** (item 4: a rule-made table of constants read at a run-time
  index held as data);
- the remaining 20× against the tokenizer: **not built**, the machine's design. A string's byte costs about eight
  instructions (a choice, three ranges as alternatives, commits); LPeg has a set instruction and a span. Further, by the
  algebra: only the rules on a cycle of the rule graph (here value → object → pair → value, and value → array → value) need
  the machine; the others (string, number, whitespace) can be unfolded at the static level into straight loops with no stack
  and no dispatch, the strongly connected components of the grammar deciding which is which;
- the compile's remaining 4.1 s against 0.7: **compiler**, the invariant search over an eleven-armed loop of five variables.

## What `lib/grammar` needs, by dependence

1. A rule-made table of constants read at a run-time index is data (item 4): the run's 2.5× and the compile's 6.5 s, and every
   table a static program builds by combinators.
2. A sum whose payloads are sets (item 3), so that an instruction is a variant and the machine a `case`: a constructor with a
   contract, owed where it is made and assumed where it is matched, as a definition's parameter is. A language change, for
   hamza.
3. The grammar compiled by its components: a rule on no cycle unfolded at the static level; the machine for the rules on one;
   a byte set and a span as instructions.

## Paid and bought

- **Corpus**: one program, `examples/json/grammar.oro`, 150 lines, compiled on four targets by the emission sweep: 10.6 s on Go
  alone, a cost to the check owed until item 1 above.
- **Counts** (the accept, 2026-12-18; 6,228 of 6,230 since rulegraph-2026-12-18): 6,232 of 6,234 integer operations proven (was 6,060 of 6,062), 1,380 of 1,503 loops
  (was 1,372 of 1,491): the grammar's 43 operations and 3 loops on four targets. The `ir` step's `mostOwed` 1,582 → 1,589: the
  grammar's texts state 9 ranges a target with no reason, 7 of them a loop-carried count's lower bound, the first finding's class.
- **Compiler and language lines**: none changed.
- **Bought**: the answer to whether a grammar needs recursion (no), three things to build named with their measures, and a
  program that will show each when built.
