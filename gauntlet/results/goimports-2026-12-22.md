# Two Go packages of one name in one program: 2026-12-22

Found by the worker declaring `text/template`. A program that uses `math/rand/v2` and `crypto/rand` was written with both imported as `rand`, and Go refused it: *rand redeclared in this block*. Eight or more names of the library are two packages': `rand`, `template`, `json`,
`scanner`, `pprof` among them.

## What it is

A declaration names its package as Go's text does, `rand.IntN(${n})` with `import "math/rand/v2"`. The name is a function of the path and not an injective one, so the reference is the path, and the name is the file's to give (`emit/gopackages.go`):

- where a target has two packages of a name, the printer writes the reference marked with its path, read by Go's own tokens, so that a field, a longer name and a string are left;
- the file, which alone sees all its imports, names them: the package's own name where one import has it, and its path's words where two do, `import mathrandv2 "math/rand/v2"`, made fresh of the names the file has.

One declaration that names two packages of one name says nothing of which is meant, and is refused saying so.

## The tests

`TestTwoPackagesOfOneName`, both packages in one program, built and run, with a string that spells their names; `PlantOneNameTwoPackages`, and Go refuses it. `TestAGoFileNamesItsPackagesByPath`, the names, a clash with the file's own, and what is no reference.

## Paid and bought

- **Emitted text**: none of the corpus. **Refusals**: none taken away but Go's own. **Language**: none.
- **Compiler**: 190 lines with their comments, one file. **Compile time**: not measured; a target without two packages of a name, and a file without one of them, do nothing more.
