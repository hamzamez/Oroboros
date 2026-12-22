# A table a pure call reads of an object is the object's: 2026-12-22

Found by the worker declaring `go/ast`, asked to test a tree's read before and after a change. **A wrong answer, in main too.**

    ds = File.Decls(f)             // func g, func H
    ignore(ast.FileExports(f))     // moves H down in the memory ds is a part of
    ds[0]                          // H, where it was g

## The cause

A table a host's call answers is a window, read before the first call that may change it ([ADR 0191](../../docs/decisions/0191-what-a-call-is-lent-is-a-formula.md)). It was asked of calls that are not pure. That was enough while a method of an object that changes could not be pure;
[ADR 0256](../../docs/decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md) made it so, and this rule did not follow.

## The rule

A table a pure call answers is a window where the call is given a host's object it does not give back whole. The three things a declaration can say were there already:

| what the host does | what the declaration says | example |
|---|---|---|
| makes the table | `ensure r ↦ _` | `Regexp.FindStringIndex`, `Time.MarshalText` |
| answers a part of another argument | `ensure self' ↦ _` | `Regexp.Find(b)`, a slice of `b` |
| answers its own memory | nothing | `File.Decls`, `pem`'s `Block.Bytes` |

What a host's object is was written twice, for the logic and for the printers, and is once now, `Target.Object`, which the rule asks too.

**47 declarations were asked**, all Go's; no other target has one. Each was read in Go 1.27.5's source: 38 make their table, 4 answer a part of another argument, 3 their own memory. The other two were wrong.

## What reading them found

`Time.AppendText(b)` and `AppendBinary(b)` were pure over an ordinary table. Go's `append` writes in the room past the table's end, so two appends to one table were written over each other: at three of six lengths, two different days were equal. **A second wrong answer, in main too.** They take their buffer `linear`, as
`AppendFormat` beside them does, and `TestAnAppendTakesItsBuffer` refuses any declaration that has the host append to a value.

## What is refused that is right

`Regexp.SubexpNames(re)`, its entries printed one by one: the names are the pattern's own and never change, and no declaration can say so. A copy of one line clears it, as for any window, or reading the names before the call: `acceptance/regexp.oro`, which printed the table whole, does the second. **A set whose objects never change** would be a new sentence of the language, and is set aside for hamza.

## The tests

`TestATableReadOfAnObjectIsAWindow`: three programs refused and five accepted; `PlantPureReadNoWindow` accepts the three.

## Paid and bought

- **Refusals changed**: a program that keeps such a table across a call that may change it, and one that appends twice to one table at a time's text.
- **Emitted text**: none of the corpus changed, and no proof: 8,098 of 8,100 operations, 1,644 of 1,678 loops, 893 emitted and 375 refused, as before. **Language**: no word. **Compiler**: about 25 lines, and one definition for two.
- **Compile time**: not measured. `-witnesses` is owed: it runs with the library's merge.
- **Beside it**: a host's set whose name has the letters `any` in it, `Company`, was refused as a value of no known type; the word is looked for now, not the letters (`ir/final.go`, `openType`).
