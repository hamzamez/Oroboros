# The survey's walls read against what is built, 2026-12-21

The plan's item 2 ([assessment-2026-12-21](../../docs/assessment-2026-12-21.md) §5). `gauntlet/stdlib/coverage.go` gave every undeclared Go
name whose signature holds `func(` the cause A, "a callback … not built", and every one holding `...` the cause H, "variadic over any:
closable". Both had been built: a λ the host applies during the call (ADR 0143, 0171, 0172), and a variadic over `any` as a table of
`go.Value` (ADR 0046). A survey's label is a claim; each of the 58 names was read.

## What was read, and what it is

**A, 27 names**, by when the host calls the function, which `callbacks-go-markers.txt` records for each of Go's 150 callback-taking
functions from its documentation (callbacks-tier1-research §2.1):

| what | names | now |
|---|---|---|
| called during the call | os.Expand, regexp's ReplaceAllFunc and ReplaceAllStringFunc, flag.Visit and VisitAll, Ring.Do, subtle.WithDataIndependentTiming | **declared** (7, and flag's `Flag`), each run by a test |
| the same, of a type with no file | flag.FlagSet's Visit and VisitAll | work (L) |
| kept beyond the call, or on another goroutine | crypto.RegisterHash, image.RegisterFormat, color.ModelFunc, time.AfterFunc, flag's Func and BoolFunc (four) | the wall, A, 8 |
| writes its point, its order not stated | rand/v2's Shuffle (two) | M: its λ may write nothing of the caller's, so declaring it buys nothing |
| under a type parameter | hkdf's Expand, Extract, Key; pbkdf2.Key | N |
| a λ reading a table the host permutes | sort.Slice, SliceIsSorted, SliceStable | O |
| a uintptr | os.Process.WithHandle | F |

The survey now reads each callback's escape from the markers file, so a name called during the call is work, not a wall.

**H, 31 names**: built; its real cause is the declarations' checker, which reads a variadic's module of restrictions alone where
`go/log` also holds ordinary names (log.oro's own note), and Fatal and Panic's result ∅. Relabeled; none declared here.

## What failed first, each a fault of the compiler or the checks, found by declaring

- **`calls 1` and `calls 0..` were refused**, the two counts the refusal offers: a literal count read as no set, and a count with no
  top read as a finite range. Fixed (`PlantCallsLiteralUnread`, the test of the loader's checks).
- **A λ that answers nothing printed broken Go** on Go: `func(…) /*prod()?*/ { …; return 0 }`. Only a lent λ's unit result had been
  printed; no Go declaration had a λ answering nothing. Fixed (`PlantUnitCallbackValued`, `TestGosCallbacksThatAnswerNothing`).
- **`oro build` and `oro run` still named `oro-main`** where their printers verify the IR after `eval.Run`, and `Run`'s own renaming
  changed a message's head alone: both fixed (`PlantRenamedHeadOnly`), item 1's remainder.
- **The `ordered` check never found a method's row**: keyed by the module's path, `container/ring/Ring.Do`, where the markers write
  Go's `container/ring.Ring.Do`.
- **My first declarations claimed `ordered` where go doc states no order** (Expand, the two ReplaceAll…Funcs, Shuffle), and the
  markers' check refused them: corrected to the evidence.

## Found, not fixed (not-built §8)

- A λ answering a host's `bytestring` with a literal is refused: a literal is a String, and only a call's argument takes it as the
  host's.
- `calls 1` does not bound a cell the λ writes: `c := c + 7` in a λ called once is refused as unbounded.
- A table given to `go.text`, which wants a `bytestring`, fails the verifier's W5, not a refusal while staging (book finding 337's kind).
- `targets/go/flag.oro` has no entry in the hand declarations' check, so nothing checks it against the host.

## Paid and bought

- **Bought**: 7 names of Go declared (2,130 to 2,138 of 3,121); the survey's A 27 to 8, its labels true; declarable today 3,040 to 3,049.
- **Compiler**: some 60 lines (`emit/target.go`, `emit/layout.go`, `ir/golang`, `eval/entry.go`, `cmd/build`); three planted faults, three tests.
- **Emitted text**: none of the corpus's.
