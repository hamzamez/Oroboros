# A library fragment read as a module (ADR 0221 item 1), 2026-12-11

## What was measured

A fragment, `provides T M { … }`, was read by the loader's own loop: `noteMembers`, `pub`, then `declare` on each datum,
which takes a host declaration, a program definition or `use` and refuses anything else. A target's `module M { … }` is read
by the module table, `declareModuleForm`, which takes sets, formers, set definitions, named claims, specs, axioms,
`repr … niche`, `c-layout`, `include`, host declarations and program definitions, and calls `declare` for the rest. So the
module table's reading of a fragment's forms is a superset of the loop's: on every form the loop accepted the two agree (the
default arm is the same `declare`), and the forms it refused are a module's.

The fragment is now read as forms (`core.ReadTargetFormsIn`) and each `ModuleForm` for the target goes through
`declareModuleForm`, ADR 0184's package and nearer-root rules kept before it. The fragment's own loop is the planted fault
`PlantFragmentDispatch`.

- **A host set in a fragment loads** (`TestAFragmentIsAModule`): `pub set Handle = host "*os.File"` beside a declaration
  returning it, in `lib/m/x.oro`; with the fault on, "expected a host declaration, got (type Handle …)". The target root's
  words stay refused there, `backend go` in a fragment.
- **0 of 1,103 compiles differing**, output and notes, against the commit before.

## What failed first

The probe's program, `h = pkg.stdout()` with h unread, compiled on Go to `os.Stdout` as a statement, which Go refuses. Not
the fragment's: an unread `os.Args()` of `targets/go/os.oro` printed `os.Args`, and on the JVM `lib/os`'s printed `oroArgs;`.
An unused value is kept for its effect (ADR 0071), as a statement, and each printer wrote the expression alone; but an
expression statement is a restricted form on both hosts:

- **Go**: a call or a receive, parenthesized or not, and not of `len`, `cap`, `append`, `make`, `new`, `complex`, `real`,
  `imag`, `min`, `max` (the spec's "Expression statements"). Anything else is `_ = e`, a blank per result
  (`ir/golang`'s `discard`, decided by `go/parser`).
- **The JVM**: an assignment, `++`/`--`, a method invocation or an instance creation (JLS §14.8). Java has no blank
  identifier, so anything else is bound in a block of its own, `{ var oroD = e; }` (`ir/java`'s `discard`, its predicate
  read off the template's text: outer parentheses stripped, `new`, a top-level assignment, else a final `)` after a name with
  no other top-level operator and no cast at the head).
- JavaScript's expression statement is any expression; LLVM's printer binds every value.

Both by a table of cases with the bare form as the planted fault (`PlantDiscardBare` in each printer), the table checked to
fail with it on. No program of the corpus had met it, which the 0 differing says.

## Paid and bought

| | |
|---|---|
| compile time | not measured; one forms reading of each fragment where there was one datum reading, the same reader |
| run time, code size | none: 0 of 1,103 outputs differ |
| proofs, refusals | none of the corpus's changed; a fragment's set, claim, spec, niche and layout accepted where refused |
| compiler lines | emit +26 −21 (the loop replaced by the table, the fault kept); ir/golang +47 −2, ir/java +136 −1 (the two discards) |
| tests | `TestAFragmentIsAModule`, two `TestAnUnusedHostValueIsAStatement` |
| emitted text | none of the corpus's; an unused non-call value now `_ = e` on Go, `{ var oroD = e; }` on the JVM |
| a rule made less general | none |

## Not built

- ADR 0221 item 2, the 24 `host` templates of the JVM's, Node's and the browser's fragments, each a declaration of its
  target's: next.
- `var` needs Java 10; the JVM's runtime of record is ART, where `var` is source-level only. A template whose type is the null
  literal could not be bound by `var`; none exists.
