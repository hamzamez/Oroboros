# What the browser's programs found in the compiler

2026-12-24. Four workers write programs of the browser's libraries that run in Chrome, and test what the declarations say. This is what they and Go's last rounds found wrong in the compiler and in the draft, each mended with a planted fault. None is a wrong answer: each
was a program refused in the wrong words, or code its host does not take.

| found | now | witness |
|---|---|---|
| `cx.fillRect(c, n, 0, 1, 1)` with n in 0..9 reached the IR's verifier, "%1 is int 0 9 and flows into …"; `math.Sqrt(3)` was taken | F64 is a set of numbers and no other sort, so an integer proven within ±2⁵³ is one of its elements (integers.md §6) and is given as `round(F64, n)`, which is n. Past 2⁵³ the obligation says so | `TestAnIntegerIsADoubleToAHost` |
| a call that throws and answers nothing, `setAttribute`, had no way to be run: the target's one form reads a value | `repr throws host stmt "try { ${call}; ${r}0 = null; } …"` beside the expression's | `TestAThrowingCallIsRun` |
| `Option(Array(0..255))` answered by the page could not be taken apart: absence was tested at `Any`, whose kind a table is not | tested at the table's own set | `TestATableThatMayBeAbsentIsTakenApart` |
| a parameter of a host's function named `array`, `buffer` or `cell`, 60 in the web's standards, was read as the set former | a header's parameter is a name (`core.NamedParam`) | `TestAHostsParameterNamedAsAFormer` |
| in Go, a family's failing answer was written `*new(/*T?*/)` | the zero is a family too, given T where the family is | `TestAFamilysZeroIsOfItsSet` |
| in Go, a loop's variable that starts at nil was `v := nil` | with its type | `TestALoopsVariableBeginsAtNil` |
| `s == "gc"` with s a text written out was no fact in a claim | two texts written out are compared | `TestTwoTextsWrittenOutAreCompared` |

**In the draft**: a `Uint8ClampedArray` and a `Float64Array` are made where one is given, since Chrome refuses a table of bytes and a plain array there; `browser.bytes(v)` tells whether a value is a table of bytes, so a program reads a canvas's pixels; the 70
constructors marked `[HTMLConstructor]` are not declared, since called they always throw. A name a promise says and nothing binds is now found by a test over every shipped declaration.

## The whole of a target, held by who needs a part

The check ended itself at its memory's limit, 10 GB: two processes of the claims' gate held 6.6. The browser's target is 107,784 calls, 90,247 of them inherited, 213 MB kept, and the gate kept one for each folder of programs. A compile has loaded only the files its program mentions since
[loadpart](loadpart-2026-12-22.md); `oro check`, `oro stage`, the gate, the printers' check and the evaluator's tests loaded everything. They load the part now, and the whole where a program is refused, so no refusal changes. **The gate on the browser: 153 MB at its peak.**

## Paid and bought

| | |
|---|---|
| compiler | about 120 lines, seven planted faults |
| declarations | 70 members fewer that always threw, one function more; five calls given another table |
| a refusal's words | an integer past ±2⁵³ at an F64 is told so; no program that compiled is refused |
| emitted text | unchanged but for the calls above |
| compile time | not measured on a quiet machine: owed with the next `-timing` |
| language | none: a rule of the specification that a host's call did not follow |

## Left

Arms of a choice whose set a definition declares as the host's `go.Value` are refused where they are of two sets, and in a function given to the host the same emits Go that does not compile: the arms need the declared set, which is a step of design. A function that asks for itself again, `requestAnimationFrame(tick)` inside tick, is
refused as recursive (ADR 0014): it is no recursion, since each call ends before the next begins, and what the rule should say of a function the host keeps is hamza's. Both are in [not-built](../../docs/decisions/not-built.md).
