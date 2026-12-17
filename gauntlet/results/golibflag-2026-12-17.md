# A program that needed a package: `head`, and `flag` declared for it (2026-12-17)

The plan's first item (assessment-2026-12-17b): Go's packages, a program needing each, the standing goal three rounds without a
step. Every package the hand layer declares already has a program, so the program had to need one not declared. `head`, the
first n lines of its input with n by `-n`, is what a Go programmer writes with `flag`.

## Written first

`examples/lines/head.oro`, in J before any declaration. Refused: *`go/flag`.IntValue is not bound … `use go/flag` matched no file
on the search path*. Nothing else in it was new: a Scanner's fold over the line split, as `lines.oro`, stopped at n.

## The algebra, and the wall it does not meet

The command line's flag set is a finite partial function F : names ⇀ cells, each typed and holding its default. `Int`, `Bool`
and `String` extend F by a name, and Parse is a fold over `os.Args[1:]` that writes cells. It stops at the first non-flag, at
`-`, or after `--`. What it leaves is `Args`. Its errors are ExitOnError's: status 2, or 0 for `-h`.

pointers-research §2.4 names `flag.IntVar(&n, …)` as its example of the **retained** shape: the program's own cell, kept by the
host until a later call, Parse. That is not built. **`flag.Int` does not meet it.** It answers the host's own cell, which the
program holds as an opaque name (§2.5) and never as memory. Reading it is a host call, impure as a read of state is, so program
order places the read after Parse wherever it is written after it (ADR 0010). No language work, the declarations alone.

## What was built

- **`targets/go/flag.oro`**: `Bool`, `Int`, `String` (the host's `*bool`, `*int`, `*string` as sets of their own), `Parse`,
  `Parsed`, `Args`, `NArg`, `Arg`, `NFlag`, `PrintDefaults`, and the three reads, `BoolValue`, `IntValue`, `StringValue`.
  The header has the algebra and what is not declared: the `Var` forms (§2.4's retained cell), `Func` and `Var` (a callback the
  host keeps, P4's `kept`), `FlagSet` with ContinueOnError, and the float, `Duration` and 64-bit forms.
- **`flag` joins the survey** (`gauntlet/stdlib/coverage.go`): 10 of its 80 names. Most of the rest are `FlagSet`'s methods, the
  typed `Var`s and `Func`s. The whole survey is 2,110 of 3,041 names in 88 packages → **2,120 of 3,121 in 89**.
  `TestHandDeclarationsAgreeWithTheHost` passes with them.
- **`examples/lines/head.oro`** in the corpus. It is Go's alone: the other targets have no `flag`, which is the capability graph's
  true answer.

## What the check found: the unit had no text

The check's IR step and the evaluator's gate failed on `head.oro`: *what was proven does not read back: line 11: empty list is
not a term*. `flag.Parse()` is a host statement, its value the unit, and the IR's text wrote the unit's type by its spelling,
`prod()`, which the reader cannot read: `(prod τ…)` took two types or more. `sort.Ints` had the same declaration, and no program
had called it. **The empty product is a product**: the text writes it `(prod)`, and the reader reads `(prod)` back as the unit
(`ir/types.go`). `TestTheUnitIsWrittenAsTheEmptyProduct` prints head.oro's text, reads it back and prints it again, the same.
`PlantUnitUnwritten` writes the spelling again, and the text does not read back.

## Witness

`TestHeadReadsItsFlagAfterParse` (cmd/build): eleven cases of the flag's grammar against the output and status of the program
built on Go. They cover the default, `-n N`, `-n=N`, `--n N`, an n past the input, the fold stopping at `--`, an unknown flag and
a value that does not parse (2), `-h` (0), and the program's own bound both ways (1). No compiler rule changed, so there is no
planted fault: a declaration is checked against the host by the tooling test.

## Paid and bought

- **Language and compiler lines:** `ir/types.go` +10 (the unit's text). Declarations +50 (`flag.oro`), the program +50, the test +70.
- **Coverage:** +10 names, +1 package; the share falls (67.9%) since `flag` is mostly what is not declared.
- **Not built:** `IntVar` and its kind, which is pointers-research §2.4's retained cell and waits on its design (regions across
  calls); `Func` and `Var`, P4's kept callbacks.
