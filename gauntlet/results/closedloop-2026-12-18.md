# closedloop: a closed loop is run on the IR after the decision (2026-12-18)

The plan's first item, compile-time buffers, on the IR after the decision (hamza, 2026-12-18, after
[evalbuf](evalbuf-2026-12-18.md) and [staticbuf-2026-12-08](staticbuf-2026-12-08.md)); decided by
[ADR 0250](../../docs/decisions/0250-a-closed-loop-is-run-on-the-ir-after-the-decision.md).

## The algebra

A loop is the least fixed point of its round, and a closed term (one whose free values are constants) has one value at every run:
its run is that value (ADR 0009), and a finite run is the proof that it ends (ADR 0217). Where the run happens decides what it
touches. In the evaluator a buffer is still a place, so a value standing for it meets every rule of the memory model; on the IR
after the decision those rules have been checked on the program as written, and a loop is only a computation of its results.
What a result may become is the one question left: an integer or a Boolean is a constant; a table is constant data only where
nothing writes it after, every reader a `freeze` (a frozen table being a value, ADR 0209).

## What was built

- **The IR's interpreter in the compiler** (`ir/run.go`, moved from `interp_test.go`): one meaning of the IR, the tests' oracle
  and the compiler's run; a run with storage plugs in through a two-method hook, and a quiet run records nothing.
- **`ir.RunClosed`** (`ir/closed.go`), at `represent`'s head: each loop whose initial values and free values are closed (constants,
  arithmetic, comparisons, `new`, `set`, `index`, `len`, `array`, a global, `freeze`) is run within the interpreter's step budget;
  its integer and Boolean results inside the word become constants, a table read only by freezes the global its integers name, the
  evaluator's name for the same table (ADR 0209); otherwise it stays code. The loop and its `new` are pruned, the decision taken
  again, and each loop it ran counted proven to end (ADR 0217 item 5).

## What it measured

- **CRC-32's table** is the global `tbl7f46166529fb0b25` on Go and Java, the loop gone, `0d4a1185` for `hello world` as zlib gives.
- **A JSON text parsed to a constant**: tree.oro's parser and walk on `{"a":[1,2],"b":true}` compile to `fmt.Println` of
  `strconv.Itoa(7070331)`, the answer the program's comment works by hand; tree's Go 33,315 → 5,437 bytes, tokenize's 17,985 →
  3,075.
- **The sweep**: 842 emitted and 342 refused (841 and 343): kara's core on Go, refused because the decision could not bound a
  limb's multiply-accumulate, is computed by its run and accepted, every value inside the word; 55 files of 13 programs changed,
  all smaller but three: CRC-32 by its table (Go 2,424 → 4,867), limbs by the numeral 1 as 64 constant limbs (Go +46 bytes), and
  popcount on windows +1.7%, its answers computed and their decimal rendering, which the target's theory substitutes after this
  pass, still a loop for each. horner on windows 1,055,171 → 384,027 bytes.
- **What failed first**: the table a slice literal made at each call (the global instead); the walk's buffer, `set` before its loop,
  not counted closed; the run loops' counts lost (counted proven, as ADR 0217's). The evaluator's two attempts' failures did not
  occur: no rule of the memory model was stated again.

## A fault found on the way: a compile wrote the shared load

The from-scratch run's `TestTheLoadMemoChangesNoEmission` saw a compile write the memoized load of the JVM's and windows' targets,
at the last commit too: the copy each compile is given (`emit/loadmemo.go`'s `copied`) cloned the maps and clipped the slices, two
levels, and shared a declaration's signature, a pointer, on the premise its comment stated, that nothing writes one after a load.
core's reduce does: it gives a variant crossing a boundary its tag and slots in place (`ReadFile`'s `result.Result`) and qualifies a
parameter's set in place (windows' `winnt.HANDLE`). Both are idempotent, so the next compile read the same and no answer was wrong;
adding sha256sum moved the test's every-twentieth sample onto fnv on the JVM, which showed it. Fixed in the copy, whose contract it
is: each form of `Defs` the copy's, its signature and the signature's slices copies; `PlantCopySharesSigs` shares them again and the
test sees the write.

The same test then could not let this step be accepted: it compared each batched compile with the accepted baseline, which an accept
writes only after the compiler's tests pass, so a change of emission in its sample (merge on Go, sum on windows) was refused for
ever. It now compares with the same program compiled from a load of its own (`emit.LoadAlone`: no memo, no copy), which is its
claim; the planted faults (aliases lost, signatures shared) live in the copy, so they still fail it. A from-scratch run with
`-accept` met it first: accept in a plain check, then run from scratch.

`TestADeadRegionCrossesACall` took 347 s in the check against 35 s recorded: 140 s at the base commit alone and 134 s with the
change, so the weight was stale on this machine, not this step's; kept with `-retest`.

## Paid and bought

| | |
|---|---|
| compile time | judged by `-timing` on a quiet machine (hamza, 2026-12-18): the median 0.71× the baseline, 88 programs faster (sort-places 0.44–0.49×); 3 slower, random.oro on Go, the browser and the JVM (3.3–5.8× in serial pairs), the closed run spending its budget on a million rounds over ℤ/2¹²⁸ and losing them; fixed by not running a loop whose result's set lies outside the word and by a compile's budget, 2¹⁴ regions, twice the most a folding run uses (popcount's 8,848): random.oro 438–446 ms against 392–396 ms with the run off |
| run time | CRC-32's table, tree's and tokenize's parses, merge's, sum's, csort's and popcount's answers no longer computed at run time |
| code size | as measured above: every changed program smaller but CRC-32, limbs and popcount on windows |
| proofs | 6,242 of 6,244 operations (6,321 of 6,323): a run's operations are no target's; 1,397 of 1,522 loops (1,389 of 1,512): a run loop counted proven, kara's added |
| refusals changed | kara's core on Go, now emitted |
| compiler lines | `ir/closed.go` 314; `ir/run.go` moved (553 lines, +20); builder +7 |
| language | none |
| emitted text changed | 55 files of 13 programs: windows 10, Go 9, Java 8, browser 7 |
| a rule made less general | none: a result past the word, or a table with another reader, stays code |

## Not built

- the run again after the realizations, so that a constant's decimal rendering (`render`, a loop of the target's theory) folds;
- a table result whose readers are reads but no freeze, and one lent to a pure host call;
- numerals past the word as results (K(ℕ*)'s cost, evalbuf's 47 s for 451);
- strings and maps in a closed loop.
