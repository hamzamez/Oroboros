# 0290 — In Go's modules a capital is Go's name, and a name of ours begins small

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24), built ([gonames](../../gauntlet/results/gonames-2026-12-24.md)). It answers the rule of names the Go target's review of 2026-12-24 left open.

## Context

A module of Go's holds Go's names, and names Go does not have: `slog.LevelOf(3)` for the conversion `slog.Level(3)`, `Client.SetTimeout(c, d)` for `c.Timeout = d`, `sync.NewMutex()` for `sync.Mutex{}`, `strings.RunePred` for the type of a predicate. They were spelled alike, so a reader looked in Go's documentation for
`LevelOf` and did not find it.

## Decision

1. **A name that begins with a capital is Go's**: in a package, one it exports; in a companion, a field or a method of the type. **A name of ours begins small**: `slog.levelOf`, `Client.setTimeout`, `sync.newMutex`, `strings.runePred`.
2. **Initials go small together**: `htmlOf`, `urlOf`; where that is a word of the language another word is taken (`names` for `Keys`, `size` for `Len`, `put` for `Set`).
3. **It is the module that is asked, not the spelling alone.** `Len` of `types.arrayType` keeps its capital: the set is Go's `types.Array` under our name, and `Len` is that type's method.

A test asks each of the names with a capital of Go's own packages (`TestACapitalIsGosName`).

## Why not

- **A mark**, `slog.Level'of` or a module of ours beside each of Go's: one more place to look, for what a letter says. In Go itself a small letter is a name the package does not export, so no small name can be mistaken for one of Go's.
- **No names of ours.** A conversion, a field's store and a zero value are operations of Go with no name, and a program needs them.
- **The same in the browser and Windows.** Their own names begin small as often as not (`querySelector`, `memcpy`), so the letter would say nothing.

## Consequences

A set of ours whose companion a program uses gives that program a small module name, `params`, `trees`, which a variable of the program's may hide. The program names one of the two otherwise.
