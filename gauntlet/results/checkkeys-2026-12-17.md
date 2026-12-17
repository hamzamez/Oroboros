# A program is read by its tokens: the check's keys, by what each step sees

*2026-12-17. hamza, after a license and three comment lines reran the compiler step: "the comment, and example, and a
license, there should no 17 test for this, it is a waste of time and resources".*

## What was wrong

The check reuses a step's verdict while what the step reads is unchanged (keys.go, check-research.md). It sorted paths
into prose, chapters and the base, and hashed every file of the base by its bytes. That was right for its classes and
too coarse in two ways:

- **A license is no Markdown file**, so `LICENSE` and `examples/trp/LICENSE.TXT` were in the base: every step reran.
- **A comment is a gap and never a token** (ADR 0024: "nothing below the reader can see one", core/comment_test.go).
  A step that reads a program only through the compiler cannot tell two sources apart whose tokens are the same at the
  same lines and columns. Keyed on bytes, it reran on any comment.

Measured on the license's commit (5bfc168e, ck284): two `.oro` comments, one Go test comment and two license files moved
every key, and the compiler step had run 15 minutes, `cmd/build` and `cmd/gen` whole, when hamza stopped it.

## The algebra

A step's verdict is a function v(t) of the tree, and the memo is sound for any key q with q(t) = q(t′) ⇒ v(t) = v(t′):
the key must be a quotient of the tree finer than the verdict's kernel. Bytes are the finest such quotient. The
coarsest a step can use is what the step's readers can distinguish, and for a program read only by the compiler that
is the lexer's image: the sequence of tokens, each with its kind, its text, its line and its column (`core.Ungapped`).
Lines stay in the image because a refusal names a line; columns stay because nothing proves no message shows one. The
column is counted from the line's start, so a comment, which ends its line, moves none; counted from the file's start,
as the lexer holds a token, every comment's edit would move every token after it (planted, `PlantUngappedByOffset`).

A harness reads some comments: the differential's `// expect:`, `// skip:`, `// checked:` and `// opaque`, the builds'
`// inputs:`, `// prints:`, `// abandons:`, `// big-repr:`. Those are kept in the image, each with its line. They are a
list, read off the code: the first form kept every comment shaped `// word:`, and `save-win.oro`'s first line,
`// save: TINYRETROPAD'S…`, is prose of that shape.

Each reader then takes the quotient it can see:

| reader | reads a program by | why |
|---|---|---|
| emission, gauntlet, ir, assemble, differential, tooling, eval | its image | the compiler, and the harness's directives |
| the compiler step's packages, core's and emit's included | its image | through the reader, which drops comments |
| the check's own tests (`cmd/check`) | its bytes | `harness_test.go` plants a fault in `hello.oro`'s first comment |
| a chapter | the bytes of what it quotes (`<!-- file -->`, `<!-- part -->`), the image of the rest | it shows those files verbatim |
| vet, endings | (unchanged) | endings runs always |

Go stays keyed on its bytes for every reader: the compiler's own tests read Go's text with its comments
(`ir`'s TestTheCompilersCallsAreListed matches patterns over the raw file, `ir/known`'s counts `known.Always` in it), so
the image of a Go file is not a quotient of their verdicts. A license or a notice, `LICENSE*` and `NOTICE*` in any folder,
is prose.

One more coarsening fell out of reading the eval step: it runs `go test ./eval -run TestGate`, whose binary holds eval's
tests alone, and it had been keyed on every package's tests.

## Measured

On the tree at 385057cd, each edit's moved keys (a throwaway test over `keysOf`, deleted):

| edit | before | now |
|---|---|---|
| `LICENSE` and `examples/trp/LICENSE.TXT` | every step | nothing |
| a comment on an example's line (`save-win.oro` line 1) | every step | `cmd/check`'s tests (45 s) |
| a comment in a file chapter 25 quotes (`examples/trp/window.oro`) | every step | chapter 25 and `cmd/check`'s tests |
| a comment line added (`status-win.oro`) | every step | every step: the lines below it moved |
| a comment in a Go test (`cmd/build/dialog_test.go`) | vet, eval, five packages' tests | vet, five packages' tests |

Computing the 1,511 programs' images costs 105–110 ms per run, against the 200 ms the keys took.

## Faults planted, each failing its witness

- `core.PlantUngappedByOffset`, a token placed by its offset: TestACommentLeavesTheImage.
- `PlantLicenseInTheBase`: TestAProseChangeLeavesEveryKey.
- `PlantCommentsKeyed` (every program by its bytes), `PlantDirectivesDropped` (an `// expect:` edit leaves the
  differential's key), `PlantBookReadsTokens` (a quoting chapter keyed on the image), `PlantEmitReadsBytes`:
  TestACommentRerunsOnlyWhatReadsIt.
- `PlantEvalReadsEveryTest`: TestAnEditedTestRerunsItsPackage.
- TestEveryCommentReadIsADirective scans the code of every image-keyed reader for a string literal that begins a comment
  the image drops, and fails on one (planted: `strings.Contains(s, "// note")`); 16 literals that read or write the text
  of something else than a program (C headers, Go's API, Java and Go the printers write) are exempt, each with its
  reason and each required to match.

**What the scan cannot see**: a reader matching a comment's words without `//` (as `harness_test.go` does, which is why
`cmd/check` keeps the bytes), or a test counting a code snippet that a comment also contains. The memo's oracle stays the
daily run from scratch, which reuses nothing.

## Paid and bought

- **Compile time**: none; the check's keys, about 105 ms more per run.
- **Run time, code size, proofs, refusals**: unchanged; no emitted text changes.
- **Compiler and language lines**: core +41 (`Ungapped` and its plant) and its test +47; cmd/check +112 net and its tests +217.
- **Rule made less general**: none; the keys are coarser, each by a reader's own quotient.
- **Bought**: a license, a notice or a comment that keeps its lines reruns at most the check's own tests and the chapters
  quoting the file, where it reran the whole check, 25 minutes on this machine.

**Not built**: Go by its tokens for the steps that only run binaries (their readers include byte-compared generated
files and tests that read Go's text); a comment that adds a line still reruns everything, by the lines a refusal names.
