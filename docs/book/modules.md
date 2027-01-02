# 25. Modules

Every program so far was one file, and began with `use io`. Nobody said what that line does.
This chapter does: how a program is made of several files, how one file names what another
defines, and what a file keeps to itself.

The examples are in [code/mods/](code/mods/). `go run docs/book/check.go docs/book/modules.md`
re-runs every block.

## 25.1 A file is a module

Here is a file, `geometry.oro`:

<!-- file docs/book/code/mods/geometry.oro -->
```oro
pub fn area(w, h) { w * h }

pub fn perimeter(w, h) { twice(w + h) }

fn twice(n) { 2 * n }
```

And another, beside it, that uses it:

<!-- file docs/book/code/mods/room.oro -->
```oro
use geometry
use io

export fn main() {
    io.print_int(geometry.area(3, 4))
    io.print_int(geometry.perimeter(3, 4))
}
```

<!-- run go docs/book/code/mods/room.oro -->
```
12
14
```

- **`geometry.oro` is the module `geometry` because that is its name.** It has no header and no
  line that declares it. A file is a module, named by its path.
- **`use geometry` found the file**, beside the one that asked for it.
- **`geometry.area` names a member of it.** The dot separates a module from one of its
  definitions.
- **`io` is a module too**, one that comes with the compiler. `io.print_int` was a member of a
  module all along.

`room.oro` could define an `area` of its own, and that would be no conflict with
`geometry.area`: they are different names. A module is a place for names.

## 25.2 A name says where it came from

Forget the `use`, and the refusal names the repair:

<!-- file docs/book/code/mods/no-use.oro -->
```oro
use io

export fn main() {
    io.print_int(geometry.area(3, 4))
}
```

<!-- gen go docs/book/code/mods/no-use.oro -->
```
oro: docs/book/code/mods/no-use.oro: main, line 4: geometry is not imported: add `use geometry` or `use PATH as geometry`
```

And with the `use` in place, the module's name is still needed at each use:

<!-- file docs/book/code/mods/no-bare.oro -->
```oro
use geometry
use io

export fn main() {
    io.print_int(area(3, 4))
}
```

<!-- gen go docs/book/code/mods/no-bare.oro -->
```
oro: docs/book/code/mods/no-bare.oro: in main, line 5: area is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

That is on purpose. Many languages let a file take another's names as its own, and then a bare
`area` means whatever the other file defines this month. Here every name that is not the file's
own says where it came from, at the place it is used, and a library that gains a definition
cannot change what a program of yours means.

## 25.3 `pub`: what another file may name

`geometry` defines three things and marks two of them `pub`. The third is private:

<!-- file docs/book/code/mods/no-private.oro -->
```oro
use geometry
use io

export fn main() {
    io.print_int(geometry.twice(3))
}
```

<!-- gen go docs/book/code/mods/no-private.oro -->
```
oro: docs/book/code/mods/no-private.oro: main, line 5: module geometry defines twice and does not make it `pub`: a declaration is private to its module unless marked `pub` (ADR 0078)
```

A name that was never there gets a different message, because it is a different mistake:

<!-- file docs/book/code/mods/no-member.oro -->
```oro
use geometry
use io

export fn main() {
    io.print_int(geometry.volume(3, 4, 5))
}
```

<!-- gen go docs/book/code/mods/no-member.oro -->
```
oro: docs/book/code/mods/no-member.oro: main, line 5: module geometry has no member volume
```

- **Private is the default.** What a module offers is exactly what it marks `pub`.
- **`pub` is about the outside only.** Inside the module every definition sees every other:
  `perimeter` calls the private `twice`.
- **`pub` and `export` answer different questions.** `pub`: may another file name this?
  `export`: may the world outside the program call this? `main` is `export` and not `pub`.

The idea that a module should *hide* things is younger than modules. In 1972 David Parnas took
one small program, an index of the words in a text, and split it into modules two ways: once by
the steps of the processing, as everyone did, and once so that each module kept one decision to
itself, such as how a line is stored. Then he listed likely changes and counted the modules each
split would force you to edit. The second won every time, and "information hiding" has been the
reason for a `pub`, or for its absence, ever since. Private by default is the same advice made
the easy path.

## 25.4 Folders, and another name

A module in a folder is named by its path, with `/`:

<!-- file docs/book/code/mods/shapes/circle.oro -->
```oro
pub fn area(r) { 3 * r * r }
```

<!-- file docs/book/code/mods/round.oro -->
```oro
use geometry as g
use io
use shapes/circle

export fn main() {
    io.print_int(circle.area(2))
    io.print_int(g.area(2, 2))
}
```

<!-- run go docs/book/code/mods/round.oro -->
```
12
4
```

- **`shapes/circle` is the file `shapes/circle.oro`.** Folders are the only nesting there is.
- **`use shapes/circle` gives the module the name `circle`**, the last part of its path. The path
  is which module it is; the last part is what this file calls it.
- **`use geometry as g` gives it another name**, for this file. Two modules whose paths end
  alike need it: both here have an `area`, and `circle.area` and `g.area` are told apart by the
  name in front.

## 25.5 The file you run, and the files it uses

Any file can be either of two things, and which one is decided by how it was reached. The
**entry file** is the one the compiler was given. A **library file** is one reached from it by
`use`. The program starts at the entry file's `main`, and at no other:

<!-- file docs/book/code/mods/tools.oro -->
```oro
use io

pub fn double(n) { 2 * n }

export fn main() {
    io.print_line("the tools' own main")
}
```

<!-- file docs/book/code/mods/uses-tools.oro -->
```oro
use io
use tools

export fn main() {
    io.print_int(tools.double(21))
}
```

<!-- run go docs/book/code/mods/uses-tools.oro -->
```
42
```

`tools.oro` has a `main`, and it was not run: it is a library here. Run `tools.oro` itself and it
is the entry file, and that line is what prints. **`use` is a dependency, not an inclusion.**
C's `#include` pastes a file in, and everything in it becomes yours. `use` says *this program
needs that module*, and nothing crosses but the definitions you name.

**A module of your own keeps its name.** A file that stands beside your program is found before
one of the same name that came with the compiler. So a new version of the library cannot change
what `use clock` means in a program that has a `clock.oro` of its own. Python reads the other way
round, and it matters: there the folder of the script comes first for every file that asks,
the library's own files included. So a beginner who saves a first program about dice as
`random.py` finds that `import random` means that file, to the program and to every part of the
library that asks for `random`, and is told that the module `random` has no `randint`. The
question was asked for years, and Python 3.13, in October 2024, taught the interpreter to notice
the file and say what to do with it: rename it. Here a name is looked up from where it is
written, so the library's files go on meaning the library's modules, whatever stands beside your
program.

## 25.6 Two modules may use each other

<!-- file docs/book/code/mods/pair/ping.oro -->
```oro
use pair/pong

pub fn start(n) { pong.answer(n) + 1 }

pub fn base(n) { n * 10 }
```

<!-- file docs/book/code/mods/pair/pong.oro -->
```oro
use pair/ping

pub fn answer(n) { ping.base(n) * 2 }
```

<!-- file docs/book/code/mods/both.oro -->
```oro
use io
use pair/ping

export fn main() {
    io.print_int(ping.start(3))
}
```

<!-- run go docs/book/code/mods/both.oro -->
```
61
```

`ping` uses `pong` and `pong` uses `ping`, and nothing objects: 3 times 10, twice, and one. A
file's definitions are a set in any order ([chapter 2](functions.md)), and so are a program's
files. What is still refused is a *function* that comes back to itself: `start` calls `answer`,
which calls `base`, which calls nothing, so there is no circle among the functions. Had `base`
called `start`, the two files together would have been refused as one file would.

## What to remember

- **A file is a module, named by its path.** `use PATH` brings it in under the last part of the
  path; `use PATH as NAME` under another name.
- **`module.name` names a member.** A name from another module is always written with its
  module in front.
- **Private is the default.** `pub` lets another file name a definition; `export` lets the world
  outside call it. They are different questions.
- **The program starts at the `main` of the file you ran.** A library's `main` is not the
  program's.
- **A file of your own is found before the library's of the same name**, and the library's files
  are not affected by yours.
- **Modules may use each other.** Functions may still not call themselves, through one file or
  several.

## Exercises

1. Write a module `money` with one public function, `cents`, which takes whole dollars and the
   cents beside them and answers cents, and one private function that it uses. Write a program
   beside it that prints the cents in 12 dollars and 50 cents.
2. In that program, call the private function by its name. Read the refusal.

### Answers

<!-- file docs/book/code/mods/money.oro -->
```oro
pub fn cents(dollars, rest) { hundred(dollars) + rest }

fn hundred(n) { n * 100 }
```

<!-- file docs/book/code/mods/ex-money.oro -->
```oro
use io
use money

export fn main() {
    io.print_int(money.cents(12, 50))
}
```

<!-- run go docs/book/code/mods/ex-money.oro -->
```
1250
```

`money.hundred(12)` in `main` is refused as `geometry.twice` was: *module money defines hundred
and does not make it `pub`*.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#modules).

Next: [chapter 26](whole.md), a whole program, read line by line.
