# 4. Modules

Two chapters, two bricks. [`fn`](fn.md) makes a function, and a [definition](def.md) gives a
term a name. Everything so far has lived in one file, and every name has been one word.

This chapter is the third brick: **where a name lives.** It adds three words, `use`, `pub` and
`module`, and one character, `.`.

It also answers a question [chapter 3](def.md) left open. [§3.7](def.md#the-target-s-own-beats-a-definition-and-that-is-the-design) said the target's own name beats a
definition, and called that the design. It did not say how a library's definition and a target's
operation can be *the same name* in the first place. This chapter is that mechanism.

The examples are files in [code/](code/), run as before:

```bash
oro stage -target=tutorial area.oro
```

Two targets appear: `tutorial`, from chapters [2](fn.md) and [3](def.md), and `tutorial-native`, which is the same
target with one more declaration; [§4.10](#the-four-cells) is what that declaration does. A file named `no-…` is
meant to be refused. `go run docs/book/check.go docs/book/modules.md` re-runs every block.
Checked 2026-12-23.

---

## 4.1 A file is a module

Here is a file, [code/geometry.oro](code/geometry.oro):

<!-- file docs/book/code/geometry.oro -->
```oro
pub fn area(w, h) { w * h }

pub fn perimeter(w, h) { 2 * (w + h) }

pub fn scale(k, w, h) { area(k * w, k * h) }

fn twice(n) { 2 * n }
```

And another, beside it, that uses it:

<!-- file docs/book/code/area.oro -->
```oro
use geometry

export fn area(u, v) { geometry.area(u, v) }

export fn around(u, v) { geometry.perimeter(u, v) }

export fn scaled(u, v) { geometry.scale(2, u, v) }
```

<!-- oro tutorial docs/book/code/area.oro -->
```oro
area =
fn(u, v) { u * v }
around =
fn(u, v) { 2 * (u + v) }
scaled =
fn(u, v) { 2 * u * (2 * v) }
```

Four things happened.

- **`geometry.oro` is the module `geometry` because that is its name.** It has no header, no
  `package` line and no `module` declaration. A file is a module, named by its path.
- **`use geometry` found the file**, beside the one that asked for it.
- **`geometry.area` names a member of it.** The dot separates a module from one of its
  definitions.
- **The definition unfolded exactly as in [chapter 3](def.md).** δ does not care which file a name came
  from. `scale` calls `area` by its plain name, since inside a module its definitions see each
  other unqualified, and both unfolded.

`area.oro` defines its own `area`, and that is no conflict with `geometry.area`: they are
different names. A module is a namespace.

## 4.2 Paths

A module in a directory is named by its path, with `/`:

<!-- file docs/book/code/shapes/circle.oro -->
```oro
use math/trig

pub fn area(r) { 3 * (r * r) }

pub fn point_at(r, ang) { r * trig.cos(ang) }
```

<!-- file docs/book/code/round.oro -->
```oro
use shapes/circle

export fn run(r) { circle.area(r) }

export fn point(r, a) { circle.point_at(r, a) }
```

<!-- oro tutorial docs/book/code/round.oro -->
```oro
run =
fn(r) { 3 * (r * r) }
point =
fn(r, a) { r * `math/trig`.cos(a) }
```

- **`shapes/circle` is the file `shapes/circle.oro`.** Nesting is directories; the language has
  none of its own.
- **`use shapes/circle` binds the last segment**, `circle`. The path is the module's identity;
  the last segment is the local name it is used by.
- **`/` separates a path's segments, and `.` separates a module from a member.** They are
  different characters doing different jobs, which is why chapters [2](fn.md) and [3](def.md) refused `a.b` as a
  parameter and as a definition's name: it already means *member b of module a*.

One spelling rule, because you will meet it. **A path is a file's name, and a name in a program is
an identifier**, and the two are not the same set: a file's name may hold a hyphen, and a name may
not, since `-` there is subtraction. So the name a `use` gives a module is its path's last segment
with each `-` written `_`:

<!-- file docs/book/code/noisy-prog.oro -->
```oro
use noisy-lib

export fn main() { noisy_lib.k(x()) }
```

<!-- oro tutorial docs/book/code/noisy-prog.oro -->
```oro
main =
fn() { x() * 3 }
```

The `use` spells the path as the file system does, `noisy-lib`; the program calls it `noisy_lib`.

**Name your own files as identifiers**, `noisy_lib.oro`, and the file and the program say the same
thing. The hyphen is allowed for a module you did not name: a path is the name its owner gave it,
and a host's packages have hyphens in theirs, a Go module path or an npm package ([§4.9](#a-module-the-target-provides)'s modules
come from the target, and keep their host's names). [§4.3](#use) shows the one thing the rule can collide
on.

## 4.3 `use`

```oro
use PATH            // binds PATH's last segment
use PATH as NAME    // binds NAME
```

<!-- file docs/book/code/alias.oro -->
```oro
use geometry as g
use geometry

export fn short(u, v) { g.area(u, v) }

export fn either(u, v) { h(geometry.area(u, v), g.perimeter(u, v)) }
```

<!-- oro tutorial docs/book/code/alias.oro -->
```oro
short =
fn(u, v) { u * v }
either =
fn(u, v) { h(u * v, 2 * (u + v)) }
```

Two names for one module are allowed, if a little pointless. Like definitions, the `use` lines are
part of a set, and one may come after the code that needs it:

<!-- file docs/book/code/late.oro -->
```oro
export fn run(u) { geometry.area(u, u) }

use geometry
```

<!-- oro tutorial docs/book/code/late.oro -->
```oro
run =
fn(u) { u * u }
```

**Imports stay qualified.** There is no `from geometry import area`, no `import *`, and no way to
make a bare `area` mean `geometry.area`:

<!-- file docs/book/code/no-unqualified.oro -->
```oro
use geometry

export fn run(u, v) { area(u, v) }
```

<!-- oro tutorial docs/book/code/no-unqualified.oro -->
```
oro: docs/book/code/no-unqualified.oro: in run, line 3: area is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

That is a refusal on purpose. In this language what a name means can already depend on the target
you build for ([§4.10](#the-four-cells)). An unqualified import would add a second, invisible source of the same
dependence: a bare `area` whose meaning changes when a library you use adds a definition.
Qualified, every name says where it came from, at the place it is used.

Forgetting the `use` is an error that names the repair:

<!-- file docs/book/code/no-import.oro -->
```oro
export fn run(u, v) { geometry.area(u, v) }
```

<!-- oro tutorial docs/book/code/no-import.oro -->
```
oro: docs/book/code/no-import.oro: run, line 1: geometry is not imported: add `use geometry` or `use PATH as geometry`
```

And one local name for two modules is one of the two naming conflicts the system can produce (the
other, one path naming two modules, is at the end of [§4.6](#several-modules-in-one-file)):

<!-- file docs/book/code/no-clash.oro -->
```oro
use geometry as g
use shapes/circle as g

export fn run(u) { g.area(u) }
```

<!-- oro tutorial docs/book/code/no-clash.oro -->
```
oro: docs/book/code/no-clash.oro: the program binds g to both geometry and shapes/circle — give one of them a different alias, `use … as …`
```

Both modules really do have an `area`, so `g.area` would have meant whichever import was noticed
first.

[§4.2](#paths)'s spelling rule can make the same conflict by itself. `mod-1.oro` and `mod_1.oro` are two files,
so two modules, and the program would call both `mod_1`:

<!-- file docs/book/code/mod-1.oro -->
```oro
pub fn k(n) { n * 3 }
```

<!-- file docs/book/code/mod_1.oro -->
```oro
pub fn k(n) { n * 5 }
```

<!-- file docs/book/code/no-twins.oro -->
```oro
use mod-1
use mod_1

export fn run(n) { mod_1.k(n) }
```

<!-- oro tutorial docs/book/code/no-twins.oro -->
```
oro: docs/book/code/no-twins.oro: the program binds mod_1 to both mod-1 and mod_1 — give one of them a different alias, `use … as …`
```

`as` gives each its own name, and each is the module its file holds:

<!-- file docs/book/code/twins.oro -->
```oro
use mod-1 as dash
use mod_1 as under

export fn run(n) { dash.k(n) + under.k(n) }
```

<!-- oro tutorial docs/book/code/twins.oro -->
```oro
run =
fn(n) { n * 3 + n * 5 }
```

## 4.4 `pub`: what another module may name

`geometry` defines four things and marks three `pub`. The fourth is private:

<!-- file docs/book/code/no-private.oro -->
```oro
use geometry

export fn run(u) { geometry.twice(u) }
```

<!-- oro tutorial docs/book/code/no-private.oro -->
```
oro: docs/book/code/no-private.oro: run, line 3: module geometry defines twice and does not make it `pub`: a declaration is private to its module unless marked `pub` (ADR 0078)
```

A name that was never there gets a different message, because it is a different mistake:

<!-- file docs/book/code/no-member.oro -->
```oro
use geometry

export fn run(u) { geometry.volume(u, u) }
```

<!-- oro tutorial docs/book/code/no-member.oro -->
```
oro: docs/book/code/no-member.oro: run, line 3: module geometry has no member volume
```

- **Private is the default.** A module's interface is exactly what it marks. `pub` goes on a
  function, a value or a `set`, and on the two kinds of definition that [chapter 20](induction.md) adds for proofs.
- **`pub` controls only the outside view.** Inside the module every definition is in scope: a
  `pub` function may call a private one, and the private one is unfolded into the caller's code
  like any other.
- **Case means nothing.** There is no capital-letter rule as in Go, and no leading underscore as
  in Python.

The idea that a module should *hide* things is younger than modules. In 1972 David Parnas took
one small program, an index of the words in a text, and split it into modules two ways: once by
the steps of the processing, as everyone did, and once so that each module kept one decision to
itself, such as how a line is stored. Then he listed likely changes and counted the modules each
split would force you to edit. The second won every time, and "information hiding" has been the
reason for a `pub` (or its absence) ever since. Private by default is the same advice turned into
the path of least effort.

**`pub` and `export` answer different questions**, and neither implies the other. `pub`: *may
another module name this?* `export`: *does the host get a function for this?* ([§4.5](#the-file-you-run-and-the-files-it-uses)). `box.oro`
exports `box` and does not mark it `pub`:

<!-- file docs/book/code/no-exported.oro -->
```oro
use box

export fn run(u) { box.box(u, u) }
```

<!-- oro tutorial docs/book/code/no-exported.oro -->
```
oro: docs/book/code/no-exported.oro: run, line 3: module box defines box and does not make it `pub`: a declaration is private to its module unless marked `pub` (ADR 0078)
```

## 4.5 The file you run, and the files it uses

Any `.oro` file can be either of two things, and which one is decided by how it was reached:

> The **entry file** is the one named on the command line. A **library file** is one reached from
> it by `use`.

They are roles, not kinds. `geometry.oro` is a library when `area.oro` uses it, and an entry file
when you run it directly; then it has no `export`, and nothing to print.

| | entry file | library file |
|---|---|---|
| found by | being named | its path, from the entry file's directory, then on the search path (`lib/`, or what `-path` names, [chapter 0](compiling.md) [§0.6](compiling.md#a-project-of-your-own)); or as a block of its parent's file ([§4.6](#several-modules-in-one-file)) |
| its `export`s | the program's entry points | not the program's |
| `export fn main()` | where a built program starts | ignored |

The order in "found by" matters once. **A module of your own keeps its name.** If a file
`clock.oro` stands beside your program, `use clock` means that file, whatever the library on the
search path has or gains later under the same name. So a new version of the library cannot
change what a program of yours means by taking a name the program already used.

The library has a module `chars`, of letters and digits. Here is another of that name, ours, with
a program beside it:

<!-- file docs/book/code/own/chars.oro -->
```oro
pub fn dash() { "-" }
```

<!-- file docs/book/code/own/dash.oro -->
```oro
use chars

export fn dash() { chars.dash() }
```

<!-- gen go docs/book/code/own/dash.oro -->
```go
func OwnDash() string {
    return "-"
}
```

The library's `chars` has no `dash`, so that was ours. The rule has a second half, which keeps
the library from us as the first kept us from the library. **A name is looked up from where it
is written.** The library's module `format` says `use chars` too, in its own file, and there the
name means the library's, whatever stands beside your program. In the same folder, a program
that uses `format` and never names `chars`:

<!-- file docs/book/code/own/five.oro -->
```oro
use format

export fn five() { format.repeated("-", 5) }
```

<!-- gen go docs/book/code/own/five.oro -->
```go
func OwnFive() string {
    return "-----"
}
```

`format` was read with the library's `chars`, and our file was not opened. Python reads the
other way round: the folder of the script comes first for every `import`, the library's own
included. So a beginner who saves a first program about dice as `random.py` finds that
`import random` means that file, to the program and to every module of the library that asks for
`random`, and is told that the module `random` has no `randint`. The question was asked for
years, and Python 3.13, in October 2024, taught the interpreter to notice the file and say what to
do with it: rename it.

What cannot be had is both in one program:

<!-- file docs/book/code/own/no-rule.oro -->
```oro
use chars
use format

export fn rule() { format.repeated(chars.dash(), 5) }
```

<!-- gen go docs/book/code/own/no-rule.oro -->
```
oro: docs/book/code/own/no-rule.oro: chars is two modules here: docs/book/code/own/chars.oro, which the program uses, and lib/chars.oro, which the library's module format uses. One path is one module (ADR 0166): give the first another name
```

A module is named by its path ([§4.2](#paths)), and this program would have two under the path `chars`:
ours, which its own first line asks for, and the library's, which `format` cannot do without.
Had the compiler quietly taken one for both, either our `chars.dash` or the names `format`
reads from its `chars` would be unbound, or bound to something else that happens to have the
name. So it names both files and says which one to change: ours, since the library's name is
every program's. Under a name of its own, in the same folder:

<!-- file docs/book/code/own/marks.oro -->
```oro
pub fn dash() { "-" }
```

<!-- file docs/book/code/own/rule.oro -->
```oro
use marks
use format

export fn rule() { format.repeated(marks.dash(), 5) }
```

<!-- gen go docs/book/code/own/rule.oro -->
```go
func OwnRule() string {
    return "-----"
}
```

`chars.oro` is still in that folder, and this program does not ask for it. So the promise above
is to be read exactly. A new version of the library can refuse a program of yours, on the day a
module you use comes to need one whose name you took, and it says so with both files named. It
cannot change what the program answers.

A library with entry points of its own:

<!-- file docs/book/code/lib-main.oro -->
```oro
pub fn k(n) { n }

export fn main() { 1 }

export fn other() { 2 }
```

<!-- file docs/book/code/uses-lib.oro -->
```oro
use lib-main

export fn run() { lib_main.k(5) }
```

<!-- gen go docs/book/code/uses-lib.oro -->
```go
func CodeRun() int {
    return 5
}
```

One Go function, the entry file's. `lib-main`'s `main` and `other` are not there. **`use` is a
dependency, not an inclusion**: C's `#include` pastes a file in and everything in it becomes
yours; `use` says *this program needs that module*, and nothing crosses but the definitions you
name, each unfolded where you named it.

The same rule decides where a program starts. A library's `main` does not give you one:

<!-- file docs/book/code/no-entry.oro -->
```oro
use lib-main

fn unused() { lib_main.k(1) }
```

<!-- build go docs/book/code/no-entry.oro -->
```
oro: the program has no entry point: it needs `export fn main() { … }`
```

Otherwise adding a dependency could change where your program begins.

## 4.6 Several modules in one file

The entry file may hold several modules, each in a `module` block (a file reached by `use` may hold
blocks too, as its children, at the end of this section):

<!-- file docs/book/code/diamond.oro -->
```oro
module left {
    use geometry

    pub fn twice_area(w, h) { 2 * geometry.area(w, h) }
}

module right {
    use geometry

    pub fn half_area(w, h) { geometry.area(w, h) / 2 }
}

module top {
    use left
    use right

    export fn both(w, h) { left.twice_area(w, h) + right.half_area(w, h) }
}
```

<!-- oro tutorial docs/book/code/diamond.oro -->
```oro
top.both =
fn(w, h) { 2 * (w * h) + w * h / 2 }
```

- **Each block is a module like any other**: its own `use` lines, its own `pub` marks, its own
  namespace. `top` must `use left` to name it, although they share a file.
- **An export in a module carries the module's name**, `top.both`.
- **This is a diamond**: `top` reaches `geometry` by two routes. Nothing about that is special.
  There is one `geometry.area`, and two paths to it agree because there is only one thing there.

**A block's scope ends at its brace.** What is written outside every block belongs to the file's
own module, and that module is like any other: it sees a block only by `use`.

<!-- file docs/book/code/after-blocks.oro -->
```oro
module inner {
    pub fn k(u) { h(u, 1) }
}

use inner

export fn run(u) { inner.k(u) }
```

<!-- oro tutorial docs/book/code/after-blocks.oro -->
```oro
run =
fn(u) { h(u, 1) }
```

Without the `use` line, `run` cannot name `inner`, although it is a few lines up in the same file:

<!-- oro tutorial docs/book/code/no-after-blocks.oro -->
```
oro: docs/book/code/no-after-blocks.oro: run, line 5: inner is not imported: add `use inner` or `use PATH as inner`
```

**What a block defines ends at its brace too.** Here a block keeps a number for itself, and the
file's last line reaches for it:

<!-- file docs/book/code/no-block-cap.oro -->
```oro
module inner {
    cap = 5

    pub fn k(u) { h(u, cap) }
}

use inner

export fn run(u) { h(inner.k(u), cap) }
```

<!-- oro tutorial docs/book/code/no-block-cap.oro -->
```
oro: docs/book/code/no-block-cap.oro: in run, line 9: cap is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

`k` reads `cap` and `run` cannot, though the two stand a few lines apart: `cap` was defined
between `inner`'s braces, and there it stays. The file may have a `cap` of its own, and the
block's, once it is `pub`, is reached as any module's member is:

<!-- file docs/book/code/block-cap.oro -->
```oro
cap = 9

module inner {
    pub cap = 5

    pub fn k(u) { h(u, cap) }
}

use inner

export fn run(u) { h(inner.k(u), h(cap, inner.cap)) }
```

<!-- oro tutorial docs/book/code/block-cap.oro -->
```oro
run =
fn(u) { h(h(u, 5), h(9, 5)) }
```

`cap` is written three times and means two things. Between the braces it is the block's 5:
a block's own name hides its file's. After the brace it is the file's 9 again, and the block's
is `inner.cap`. The hiding goes one way only. A name the block does not define is looked for in
its file, so without a `cap` of its own `k` would have read 9; and nothing the block defines
is a bare name outside it.

Two modules may give their members the same name, and nothing needs renaming:

<!-- file docs/book/code/same-name.oro -->
```oro
module alpha {
    pub fn area(n) { n * n }
}

module beta {
    pub fn area(n) { n + n }
}

module top {
    use alpha
    use beta

    export fn both(n) { h(alpha.area(n), beta.area(n)) }
}
```

<!-- oro tutorial docs/book/code/same-name.oro -->
```oro
top.both =
fn(n) { h(n * n, n + n) }
```

That is the whole benefit of qualified names, and it is why the naming conflicts between modules
are only two: [§4.3](#use)'s alias clash, and one path naming two modules, below.

**A block in a library file is a child of the file.** A file reached by `use` is the module its path
names, and a block inside it is that module's child: `module inner { … }` in `holder.oro` is the
module `holder/inner`, one level down the path, as a file `holder/inner.oro` would be.

<!-- file docs/book/code/holder.oro -->
```oro
module inner {
    pub fn k(u) { h(u, 1) }
}
```

Named by its own name it is not found, even after `holder` is read:

<!-- file docs/book/code/no-holder.oro -->
```oro
use holder
use inner

export fn run(u) { inner.k(u) }
```

<!-- oro tutorial docs/book/code/no-holder.oro -->
```
oro: docs/book/code/no-holder.oro: in run, line 4: inner.k is not bound — it is not a parameter, not a definition, and not a primitive on this target
  `use inner` matched no file on the search path; the block `module inner { … }` of holder.oro is the module holder/inner, a child of its file (ADR 0166): write `use holder/inner`.
```

Named by its path it is, and the `use` alone says which file to read:

<!-- file docs/book/code/holder-child.oro -->
```oro
use holder/inner

export fn run(u) { inner.k(u) }
```

<!-- oro tutorial docs/book/code/holder-child.oro -->
```oro
run =
fn(u) { h(u, 1) }
```

The path is what makes this safe. Were the block named `inner` outright, `use inner` would find it
only because `holder` had been read first, and a program that dropped its `use holder` would lose a
module it never named: what a name meant would depend on what else was loaded, which is the thing
qualified names are for preventing. As a child, `holder/inner` names the file to read, whatever else
the program uses. And a path names one module, so a file `holder/inner.oro` beside a block `inner`
in `holder.oro` would be two modules under one path, and the program is refused, naming both. Run
on its own, `holder.oro` is an entry file, and an entry file has no path of its own, so there its
block is the module `inner`.

## 4.7 Modules may use each other

Two modules may each call the other:

<!-- file docs/book/code/cyc/a.oro -->
```oro
use cyc/b

pub fn f(n) { b.g(n) + 1 }

pub fn base(n) { n * 10 }
```

<!-- file docs/book/code/cyc/b.oro -->
```oro
use cyc/a

pub fn g(n) { a.base(n) * 2 }
```

<!-- file docs/book/code/cycle.oro -->
```oro
use cyc/a

export fn run(u) { a.f(u) }
```

<!-- oro tutorial docs/book/code/cycle.oro -->
```oro
run =
fn(u) { u * 10 * 2 + 1 }
```

`cyc/a` uses `cyc/b`, which uses `cyc/a`: `a.f` calls `b.g`, and `b.g` calls `a.base`. Imports are
followed until nothing new is found, and a module already loaded is not read again, so the cycle
ends by itself. There are no header guards, no forward declarations, and no order to get right.

Other languages make you get it right. Go refuses an import cycle outright, and a Go project that
grows one has to move code into a third package to break it. Python allows the cycle and then runs
the two files in whatever order the first import happened to start: the second module sees a
half-made first one, and the error, *cannot import name … from partially initialized module*,
arrives or does not depending on which file the program was started from. Both troubles come from
a module being something that *runs* when it is imported. Here a module is a set of definitions,
nothing in it runs ([§3.1](def.md#naming-a-term)), and so there is no order for a cycle to confuse.

What may not form a cycle is the calls. Two modules can be arranged the same way with the calls
closing on themselves, `a.f` calling `b.g` and `b.g` calling `a.f`:

<!-- file docs/book/code/mutual/a.oro -->
```oro
use mutual/b

pub fn f(n) { b.g(n) }
```

<!-- file docs/book/code/mutual/b.oro -->
```oro
use mutual/a

pub fn g(n) { a.f(n) }
```

<!-- file docs/book/code/no-mutual.oro -->
```oro
use mutual/a

export fn run(u) { a.f(u) }
```

<!-- oro tutorial docs/book/code/no-mutual.oro -->
```
oro: docs/book/code/no-mutual.oro: mutual/a.f, mutual/b.g are mutually recursive, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015)
```

That is recursion ([§3.8](def.md#a-definition-may-not-mention-itself)), whichever modules the definitions live in. So there are two graphs, and
they answer different questions. The graph of `use`s says where names are found, and it may have
cycles. The graph of which definition mentions which says whether unfolding ends, and it may not:
in the first program it is `a.f → b.g → a.base`, which stops, and in the second `a.f → b.g → a.f`,
which does not.

## 4.8 What staging sees: nothing

> **Modules are resolution, not computation.** Before the compiler starts to run the program,
> every name has been replaced by its full, qualified one, and there are no modules left.
> Staging cannot tell that they ever existed.

You have already seen the evidence. `circle.point_at` calls `trig.cos`, and [§4.2](#paths)'s output says:

<!-- oro tutorial docs/book/code/round.oro -->
```oro
point =
fn(r, a) { r * `math/trig`.cos(a) }
```

`` `math/trig`.cos ``: the **full path**, not the `trig` the source wrote. (It is in backquotes
because a path with a `/` is not an identifier.) An alias is a convenience of one file, and
resolution erases it. What the compiler runs is one flat set of fully named definitions, as if
you had written every name out by hand.

This is why chapters [2](fn.md) and [3](def.md) needed nothing added. `geometry.area` unfolds for the reason
`square` does: it is a name with a definition.

## 4.9 A module the target provides

<!-- file docs/book/code/trig.oro -->
```oro
use math/trig

export fn run(u) { trig.sin(u) }
```

<!-- oro tutorial docs/book/code/trig.oro -->
```oro
run =
fn(u) { `math/trig`.sin(u) }
```

There is no `math/trig.oro` anywhere. The `use` found no file, **and that is not an error**:
`math/trig` is a module the *target* supplies. In [targets/tutorial.oro](../../targets/tutorial.oro):

<!-- part targets/tutorial.oro -->
```oro
module math/trig {
    pub fn sin(a ∈ num) (num) pure { host expr "sin(${a})" }
    pub fn cos(a ∈ num) (num) pure { host expr "cos(${a})" }
}
```

Each of those is a declaration with a host's code for a body, which is what a target is made of, and each is `pub`: a
target's module has an interface as yours does, and a member it does not mark is the target's own.
The compiler writes `math/trig.sin` down and goes no further because it is the target's own, [chapter 2](fn.md)'s rule unchanged.
[Chapter 1](tour.md)'s `use go/strings` was this: Go's `strings` package, as a module the `go` target
provides.

But *no file* is also what a typo looks like:

<!-- file docs/book/code/no-typo.oro -->
```oro
use geometrie

export fn run(u) { geometrie.area(u, u) }
```

<!-- oro tutorial docs/book/code/no-typo.oro -->
```
oro: docs/book/code/no-typo.oro: in run, line 3: geometrie.area is not bound — it is not a parameter, not a definition, and not a primitive on this target
  `use geometrie` matched no file on the search path and this target provides no module geometrie either, so every name from it is unbound. Check the path.
```

The first line blames `geometrie.area`; the second says the trouble is the half before the dot. A
module that does exist and lacks the member gets no such hint, because there the first line is
right:

<!-- file docs/book/code/no-tan.oro -->
```oro
use math/trig

export fn run(u) { trig.tan(u) }
```

<!-- oro tutorial docs/book/code/no-tan.oro -->
```
oro: docs/book/code/no-tan.oro: in run, line 3: `math/trig`.tan is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

## 4.10 The four cells

Everything in this chapter has been building one table. A qualified name can be **defined by a
library**, **provided by a target**, both, or neither:

| | the target provides it | the target does not |
|---|---|---|
| **a library defines it** | the target's is used; the definition is the fallback | the definition unfolds |
| **nothing defines it** | it is the target's; the call is written down | **refused**: not bound |

Three of the cells you have seen: `geometry.area` on `tutorial` (top right), `math/trig.sin`
(bottom left), `geometrie.area` (bottom right). The fourth is the one the language is for.
[code/box.oro](code/box.oro) names no target:

<!-- file docs/book/code/box.oro -->
```oro
use geometry

export fn box(w, h) { geometry.area(w, h) }
```

<!-- oro tutorial docs/book/code/box.oro -->
```oro
box =
fn(w, h) { w * h }
```

<!-- oro tutorial-native docs/book/code/box.oro -->
```oro
note: geometry.area is defined here and provided natively by target "tutorial-native"; the target's is used
box =
fn(w, h) { geometry.area(w, h) }
```

One source, two targets, two results: the library's arithmetic on one, a call to the target's own
implementation on the other. The whole difference between the two target files is one
declaration:

<!-- part targets/tutorial-native.oro -->
```oro
module geometry {
    pub fn area(a ∈ num, b ∈ num) (num) pure { host expr "area(${a}, ${b})" }
}
```

That is what [§3.7](def.md#the-target-s-own-beats-a-definition-and-that-is-the-design) promised and could not show, and it works because of a rule this chapter has
assumed throughout:

> **One namespace.** A target and a library name into the *same* space of qualified names. The
> target declares `geometry.area`; the library defines `geometry.area`; they are one name.

Were they separate, no library definition could ever coincide with a target's operation, every
program would quietly get the portable fallback, and no host's own implementation would be
reachable. Everything would still compile and run, and the language would never do the one thing
it exists to do.

The portable libraries are built this way. `io`, from [chapter 1](tour.md), is a module with no definitions of
its own, only what each target provides for it, written beside the library and not in the target:

<!-- part lib/io/go.oro -->
```oro
provides go io {
    use io
…
    pub fn print_line(s ∈ String) () { fmt.Println(s); () }
```

`provides go io { … }` says: *on the target `go`, the module `io` has these.* There is one such
file for each target `io` supports, and a program that says `io.print_line` gets Go's
`fmt.Println` on one and `console.log` on another, having named neither. A name provided this
way may be a definition, as Go's `print_line` is, over Go's own `fmt`, and it may be one over the
others, which is what `use io` inside the block is for: `io.print_int` is defined there as
`io.print_line` of the integer's text.

---

## 4.11 What a module is not

Modules here are much less than the word usually promises, and the gaps hold weight.

### Not a unit of compilation

In Modula-2, Ada and most languages since, a module is something compiled *separately*: compile it
once, ship the result, and a user needs only its interface. That is what modules were invented
for, and this language does not do it.

It cannot. To run a call of `geometry.area` the compiler needs its *body*, and running the
program is the whole compilation strategy; a helper costs nothing because it is run where it is
called. An interface without a body would preserve exactly the call the language exists to
remove, and would hide the lines whose claims each caller is owed.

So compilation is **whole-program**, and that is a real trade: no compiled library to hand
someone, and build time that grows with everything you use. What it buys is [chapter 2](fn.md)'s free
abstraction. It is right *here*, because parity with hand-written code is the requirement.

### Not a value

You cannot pass a module to a function, store one or return one. `use` takes a path written out,
and nothing in a running program can refer to a module, which is [§4.8](#what-staging-sees-nothing) said as a limitation.

### No functors, and none needed

ML's parameterised module is the **functor**: a function from modules to modules, with its own
typing and its own syntax, and a reputation as the hardest part of the language. We cannot have
one, since a module is not a value. But look at what a functor *does*: it takes the operations you
are parameterised over and gives back what you built from them. That is a function returning a
function, and [chapter 2](fn.md) had those.

<!-- file docs/book/code/functor.oro -->
```oro
fn accumulate(combine, unit) {
    fn(a, b, c) { combine(combine(combine(unit, a), b), c) }
}

fn add(p, q) { p + q }

fn mul(p, q) { p * q }

export fn sum(u, v, w) { accumulate(add, 0)(u, v, w) }

export fn product(u, v, w) { accumulate(mul, 1)(u, v, w) }

export fn opaque(u, v, w) { accumulate(h, 0)(u, v, w) }
```

<!-- oro tutorial docs/book/code/functor.oro -->
```oro
sum =
fn(u, v, w) { 0 + u + v + w }
product =
fn(u, v, w) { 1 * u * v * w }
opaque =
fn(u, v, w) { h(h(h(0, u), v), w) }
```

One definition, instantiated at addition, at multiplication, and at an operation the compiler
knows nothing about. In algebra's words, `accumulate` is written over any monoid, and each line
hands it one. **Nothing survives the application**: no dictionary, no table of functions, no
indirection, and no mention of `accumulate`.

A structure with several members works the same way, because [§3.10](def.md#everything-from-nothing)'s Church pair holds as many
things as you like:

<!-- file docs/book/code/vec2.oro -->
```oro
fn add(p, q) { p + q }

fn mul(p, q) { p * q }

fn make_vec2(plus, times) {
    fn(a, b) { fn(sel) { sel(a, b, plus, times) } }
}

fn dot2(v, w) {
    v(fn(a, b, plus, times) {
        w(fn(c, d, _, _) { plus(times(a, c), times(b, d)) })
    })
}

export fn ordinary(p, q, r) { dot2(make_vec2(add, mul)(p, q), make_vec2(add, mul)(r, 4)) }

export fn strange(p, q, r) { dot2(make_vec2(h, mul)(p, q), make_vec2(h, mul)(r, 4)) }
```

<!-- oro tutorial docs/book/code/vec2.oro -->
```oro
ordinary =
fn(p, q, r) { p * r + q * 4 }
strange =
fn(p, q, r) { h(p * r, q * 4) }
```

`make_vec2` takes an addition and a multiplication and gives back a maker of vectors that carry
both; `dot2` is a client of that structure. What is left is a dot product with the arithmetic put
in, and the structure and the parameterisation are gone.

**So what costs ML a second language costs nothing here, because it was already there.** What
modules give that functions cannot is the thing functors were never about: a namespace a target
can also write into. That is [§4.10](#the-four-cells), and it is the reason modules exist.

### Not `import *`, not `#include`, not a package manager

- No unqualified import, by refusal ([§4.3](#use)).
- `use` is a dependency, not a textual inclusion ([§4.5](#the-file-you-run-and-the-files-it-uses)).
- A module is found on a search path, the entry file's own directory and then `lib/` (or what
  `-path` names), and that is all. Versions, fetching and publishing do not exist and are not
  designed.

That last absence is not a boast. A package manager is how real programs get most of their code,
and it brings its own stories: in March 2016 one author, in a dispute over a name, withdrew his
packages from JavaScript's registry, among them `left-pad`, eleven lines that pad a string with
spaces. Thousands of builds around the world stopped within the hour, including those of projects
whose authors had never heard of it; it was a dependency of a dependency. Whatever this language
one day does about sharing code, a program's modules today are files you can see.

---

## What to remember

- **A file is a module, named by its path.** It has no header.
- **`.` separates a module from a member; `/` separates a path's segments.** A `-` in a file's
  name is `_` in the program.
- **`use PATH` binds the last segment; `use PATH as N` binds `N`.** Imports stay qualified, always.
- **`pub` is the interface, and private is the default.** `export` is a different question: what
  the host gets.
- **The entry file is the one you name; a library is one a `use` reached.** Only the entry file's
  exports are the program's, and only its `main` starts it.
- **A name is looked up from where it is written.** A file beside your program is yours, and what
  a library's module uses is the library's. A program that needs both under one path is refused,
  with both files named.
- **The entry file may hold several modules**, each in a `module { … }` block. In a file reached by
  `use`, a block is the file's child: `module inner` in `holder.oro` is `use holder/inner`.
- **What a block defines ends at its brace.** Inside, its own name hides the file's; outside, it
  is `inner.name` where it is `pub`, and no name at all where it is not.
- **Modules may use each other in a cycle.** Definitions still may not.
- **Modules are resolution, not computation.** They are gone before staging starts, and what is
  left shows full paths.
- **A `use` that finds no file names a module the target provides**, and a misspelled path is
  reported as that.
- **One namespace for targets and libraries.** That is what lets a library's definition be the
  fallback for a target's own operation.
- **A functor is a function.** Modules stayed small because `fn` had already done the hard part.

## Not built yet, and the decisions

Not built, and not designed: separate compilation, versions, and fetching a module from anywhere
but the search path ([§4.11](#what-a-module-is-not)). One rule is built and not taught above because a program meets it only
when writing a library for several targets: a `provides TARGET MODULE { … }` block is read only
from a file in that module's own package, the first segment of its path
([ADR 0184](../decisions/0184-a-fragment-is-its-packages.md)).

The decisions behind the chapter, each with what was rejected: modules are resolved before
staging ([ADR 0011](../decisions/0011-modules-add-nothing-to-the-reducer.md)); a module's
interface is what it marks `pub`, and `export` is the host's
([0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md)); a file is a module and a
declaration a header and a body
([0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md)); a
block in a library file is its child
([0166](../decisions/0166-a-block-in-a-library-file-is-its-child.md)); a block's definitions end
with it ([0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md));
a host module keeps its
host's path ([0025](../decisions/0025-a-module-path-is-the-hosts.md)); a name is looked up from
where it is written ([0326](../decisions/0326-the-library-leaves-next.md)); a target and a library write
into one namespace ([0021](../decisions/0021-declarations-are-theories.md),
[0002](../decisions/0002-capability-graph.md)).

---

Next: [choice](choice.md), the first piece of data: a value that is one of two, and what a
program does with it.
