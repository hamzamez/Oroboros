# golib-exec: os/exec and os/user

2026-11-28. The Go library's nineteenth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `os/exec` | 31 | 26 | a Cmd is a process's description, running it an effect whose value is its observation: Run is Start then Wait, a sum; Output the stdout captured; CombinedOutput a partial success; LookPath PATH's first executable, a sum |
| `os/user` | 16 | 8 | users and groups two finite relations, each keyed by name and by id, the Lookups their partial maps |

**An ExitError is reached by `errors.AsType(exec.ExitError)`**, ADR 0063's instance over a set, so
a failing command's code is read as Go reads it. A User's fields are read as projections, each an
exemption.

Not declared:
- **CommandContext**: needs context.
- **The Cmd's fields set before Start**: field writes.
- **The error types' Error methods in os/user**: they are value types reached only through
  errors.AsType, owed with them.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `os/exec.oro` 70, `os/user.oro` 35 |
| programs | `acceptance/exec-user.oro`, running the go command; its reference in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 62 packages, 1,983 names, 1,628 declared, 82.1% |
| owed | CommandContext with concurrency; field writes |
