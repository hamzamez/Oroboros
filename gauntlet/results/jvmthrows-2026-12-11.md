# A throwing call run by its target; lib/os's ReadFile and WriteFile over the JDK (ADR 0222; ADR 0221 item 2, step 2), 2026-12-11

## What was measured

[fraghost-research](../../docs/fraghost-research.md)'s class B: a call that throws, reified into `Result`. A method
`B m(A) throws E` is a Kleisli arrow A → T B of the exception monad T X = X + E, and catching is its run, the bijection
Kl(T)(A, B) ≅ Set(A, B + E), the same natural transformation at every such method ([ADR 0222](../../docs/decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md)).

- **The word `throws`** after a host declaration's header, beside `pure`: the declaration is the call alone, its result
  `result.result(B, error)`.
- **The target's run, once**: `repr throws host expr "try { ${r}0 = ${call}; ${r}1 = null; } catch (Exception $oroE) { … }"`
  in `targets/java/java.oro`. Once the target is glued (`composeThrows`, after the retraction gives each fallible
  declaration its raw call with two destinations), each raw call of a `throws` declaration is the run with its call
  substituted, and `Call` keeps the call for the host check. Refused: `throws` on a target with no run, on a result that is
  no `result(B, error)`, on a call of no value (the run of a `void` method not built).
- **`java.nio.file` declared at the JDK's path** (`targets/java/java/nio/file.oro`): `Path.of(first, more)`, which throws too
  (InvalidPathException, unchecked), `Files.readAllBytes`, `Files.write`; each checked by `TestJVMHandDeclarationsAreTheHosts`,
  a throwing declaration by its call and its value against the host's result (a sixth mistake: a value the host does not
  return).
- **`lib/os/java.oro`'s ReadFile and WriteFile** are definitions: `Path.of`, then `Files`, composed by the result's bind
  written as a `case`. ReadAt stays a template, with its reason: its loop reads into a `ByteBuffer` wrapping the program's
  lent buffer, a host object that keeps the buffer, which is the memory model's P4, not this step's.

Measured:

- **The corpus**, each compiler in its own tree: 11 of 1,103 compiles differ, all on the JVM, every outcome, proof count and
  note identical; the text the bind written out (`Path.of`'s run, its test, `Files`' run) where one `try` held both calls.
- **3,000 reads of a 212 KB file** on the JVM, alternating six runs each: 457–467 ms against 447–493, the same answer.
- A missing file: the error arm, as before.

## What failed first

1. **The JVM survey refused every variadic**, so `Path.of(String, String...)` and `Files.write(Path, byte[], OpenOption...)`
   had no member to check against. Its reason was "format: one declaration per arity", the format's before ADR 0046, which
   decided a variadic is one declaration over a table; on the JVM that is the method's descriptor, `String...` the parameter
   `String[]`. The survey now reads `...T[]` as `T[]` where it splits a parameter list: 31,047 of 38,042 declarable (81.6%,
   from 81.4%), 23,213 usable (61.0%, from 60.9%), the pinned counts and their quotes updated.
2. **My first corpus comparison was wrong**: the base compiler, built from a stash, ran in this tree and read its new
   `targets/java/java.oro`, so it refused every JVM program at `repr throws` and 256 compiles "differed". `gen` reads the
   target files where it runs; a base must run in a worktree at its commit (the lesson's species "an old binary on the new
   tree", scope-2026-12-09, again). The earlier steps' comparisons changed no target file, and stand.
3. `Path.of`'s and `Files.write`'s tables were refused without `ensure x' == x` (ADR 0191), as `PrintStream.write`'s was.

## Paid and bought

| | |
|---|---|
| compile time | not measured; one pass over the throwing declarations at load, a string substitution each |
| run time | 0.98–1.0× on 3,000 reads; two empty arrays allocated per ReadFile (Path.of's `more`, Files.write's options) |
| code size | 11 JVM texts: the bind's test between two `try`s where one held both, and the two empty arrays |
| proofs, refusals | none changed; new refusals for a `throws` with no run or no coproduct |
| compiler lines | emit +72 (the run, the flag, `composeThrows`), core +1 (the word) |
| target and library lines | targets/java/java/nio/file.oro +45, java.oro +6; lib/os/java.oro's two templates replaced by two definitions |
| survey | jvm.go: a variadic its array; +88 declarable, +43 usable |
| tests | `TestAThrowingCallIsRun` (the run, its fault `PlantThrowsUnrun`, both refusals); the JVM check's sixth mistake |
| emitted text | the JVM's ReadFile and WriteFile; nothing on Go, JavaScript or windows |
| a rule made less general | none |

## Not built

- fraghost-research §4 step 3: class C, the error kinds' `instanceof` as `java.is(e, T)`, the retraction of an inclusion.
- The run of a `void` method (a call of no value), until a declaration needs one; ReadAt's `FileChannel` read (P4).
- Node's templates: no typed source of its API on this machine (fraghost-research §1), set aside for hamza.
