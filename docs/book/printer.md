# 70. A target of your own

[Chapter 69](target-says.md) ended its tour of a target's files with a sentence that promised more than it showed:

> A new host is, in principle, a new directory of such files and a printer for its syntax.

The directory of files, anyone can write. [Chapter 65](targets.md) wrote several. The printer was another
matter. [Chapter 0](compiling.md) counted four of them, for Go, JavaScript, Java and LLVM, and all four are inside
the compiler, written in Go. So a fifth host meant changing the compiler: learning its code,
rebuilding it, and persuading its owner to take the change.

So the question of this chapter is: **can a target be made by someone who never opens the
compiler?**

The answer is two sentences.

> **A target's file may name its printer: a program in this language.** It is handed the
> compiled program as a text, and answers the host's code, or the reason there is none.
>
> **The printer is a function, and it is believed.** The compiler proves the program. Nobody
> proves what the printer makes of it.

Along the way: a plan of 1958 to put one language between all languages and all machines, why
the first C++ compiler wrote C, a cellar in Munich, a loop whose two values change places, and a
whole target for C in under three hundred lines.

The examples are in [code/printer/](code/printer/). `go run docs/book/check.go
docs/book/printer.md` re-runs every block that has a directive. The C that the printer writes
was also compiled with clang 23.1.4 and run, by hand, on 2026-12-29: those blocks say so, and the
checker does not repeat them.


## 70.1 One language in the middle

In 1958 there were a handful of programming languages and a growing number of machines, no two
alike. A language that was to run on a machine needed a compiler for that pair. Five languages on
six machines was thirty compilers, and every new machine meant five more.

That summer a committee of the American users' groups wrote down a way out. Put one language in
the middle. Every programming language is translated into it, once. Every machine translates from
it, once. Five languages and six machines are then eleven translators, and a new machine costs
one. They called the middle language UNCOL, the *universal computer-oriented language*, and
described it in two issues of the *Communications of the ACM*.

UNCOL was never built. Nobody could design one language that suited every language above it and
every machine below. But the sum that replaces the product was too good to forget, and it has been
built many times since, each time for fewer languages or fewer machines:

- In 1973 a group in Zürich shipped a Pascal compiler that produced code for a machine that did
  not exist, a simple one they called the P-machine. Whoever wanted Pascal on a real machine wrote
  a small program that acted as the P-machine. Pascal spread to dozens of machines that way.
- In 1983 Bjarne Stroustrup needed his new language to run everywhere at once. His compiler,
  Cfront, did not produce machine code at all. It wrote C, and left the rest to the C compiler
  that every machine already had. C++ went wherever C was, from its first day.
- Java's bytecode and LLVM's IR are the same idea, and [chapter 0](compiling.md) showed that this compiler has
  one too: the IR, which is the same text whichever target was asked for.

That text is where a target made from outside comes in. Everything before it is the compiler's
work: reading, checking, proving, choosing how each number is held. Everything after it is
spelling.

## 70.2 What C has

The host of this chapter is C. It is a real gap: the compiler writes Go, JavaScript, Java and
LLVM's IR, and not C. And everyone has a C compiler.

[Chapter 65](targets.md) added modules to targets that were already there ([§65.3](targets.md#writing-one)). A whole target is one step
more: a folder with the target's name, lying beside the programs that use it, and in it a file of
the same name. Here is that file, without anything that writes code yet:

<!-- file docs/book/code/printer/step1/step1.oro -->
```oro
// C, as a target that somebody makes without the compiler: what C has, and nothing yet that writes it.
artifact "main.c"

set Int = host "long long"
set Bool = host "int"
repr -2^63..2^63-1 word

fn plus(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} + ${b}" }
fn minus(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} - ${b}" }
fn times(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} * ${b}" }
fn less(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} < ${b}" }
fn atmost(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} <= ${b}" }
fn more(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} > ${b}" }
fn atleast(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} >= ${b}" }
fn same(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} == ${b}" }
fn differs(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} != ${b}" }
realize `+` = plus
realize `-` = minus
realize `*` = times
realize `<` = less
realize `<=` = atmost
realize `>` = more
realize `>=` = atleast
realize `=` = same
realize `!=` = differs

module io {
    pub fn print_int(n ∈ Int) () { host stmt "printf(\"%lld\\n\", ${n})" }
}
```

Most of it is [chapter 65](targets.md)'s. `set Int = host "long long"` says how the host spells an integer, and
`repr -2^63..2^63-1 word` is the word of [§69.1](target-says.md#what-else-a-target-says): inside that range C's `long long` computes the
true answer. The nine `fn` lines are declarations of nine things C can do.

**`realize`** is new. The language has a `+`, and so far nothing says that C's `+` is it.
``realize `+` = plus`` does: where a program adds, this target's `plus` is what happens. A target
realizes what it is sure of and nothing else. This one leaves out `/` on purpose. C's division
rounds as the language's does ([§5.2](integers.md#division-and-what-is-left-over)), but C does not say what happens when the divisor is 0, so
its declaration needs a `where` ([§65.2](targets.md#the-anatomy-of-a-declaration)), and a file that left it out would be a lie of the kind
[§66.1](declarations.md#a-declaration-is-believed) was about. A program that divides is refused on this target ([§71.6](printer-more.md#what-is-not-here) shows it), which is
the right answer until somebody writes the division down carefully.

The `module io` at the end gives C the one name of `io` this chapter uses. A program that says
`use io` and `io.print_int(n)` then means `printf` here and whatever it meant before on Go.

Now ask for code:

<!-- file docs/book/code/printer/area.oro -->
```oro
export fn area(w ∈ 0..100, h ∈ 0..100) (Int) { w * h + 1 }
```

<!-- gen step1 docs/book/code/printer/area.oro -->
```
oro: target "step1" does not say which backend compiles it, and its name is not one, so it cannot emit code.
  Add `backend NAME` to the target file, where NAME is one of: go, js, java, llvm
  Or `printer "../FILE.oro"`, a program in the language, beside the target's folder, that writes the code from the IR's text.
```

The program was read, checked and proven. Then the compiler looked for somebody to write it down
and found nobody. `backend go` would lend this target the compiler's Go printer, which suits a
target that only renames Go's things. C has no such printer to borrow. The last line of the
refusal is the other way.

(Each step of this chapter is a target folder of its own, `step1`, `step2`, `seen`, `flat` and at
last `c`, so that every step can still be run. Yours would be one folder that you go on editing.)

## 70.3 Naming a printer

One line in the target's file:

<!-- file docs/book/code/printer/step2/step2.oro -->
```oro
glue step1
printer "../print/nobody.oro"
```

`glue step1` takes everything `step1` declares, as `windows` takes Win32's ([§66.2](declarations.md#the-four-targets)), so the nine
operations are not written twice. `printer` names a file, and the path is from the file that says it: up out of the target's
folder, then into a folder `print`.

<!-- gen step2 docs/book/code/printer/area.oro -->
```
oro: docs\book\code\printer\step2\step2.oro: `printer "../print/nobody.oro"`: there is no program of the language at docs\book\code\printer\print\nobody.oro
```

It says where it looked. There is no such file yet.

The printer may not live *in* the target's folder. Every file there declares the target, so a
program put there is read as declarations and refused, with a hint: *a program, as its printer is,
stands beside the folder*.

## 70.4 The smallest printer

A printer is a module with one public function, and its header is fixed:

<!-- file docs/book/code/printer/print/seen.oro -->
```oro
use result
pub fn print(ir ∈ String) (result.Result(String, String)) { result.'ok(ir) }
```

It takes a text. It answers a `Result` ([chapter 23](failures.md)): `'ok` with the code, or `'err` with a reason.
This one answers the text it was given, which makes it the right first printer, because it shows
what a printer is handed.

<!-- file docs/book/code/printer/seen/seen.oro -->
```oro
glue step1
printer "../print/seen.oro"
```

<!-- gen seen docs/book/code/printer/area.oro -->
```
(ir 1
  (target seen)
  (stage P)
  (ops const add mul yield)
  (func printer-area (params (%0 (int 0 100)) (%1 (int 0 100))) (results int)
    (region
      (val (%2 (int 0 10000)) (mul exact %0 %1))
      (val (%3 (int 1 1)) (const 1))
      (val (%4 (int 1 10001)) (add exact %2 %3))
      (yield %4))))
(hosts)
```

`oro gen -target=seen` compiled `seen.oro`, ran it on the program, and wrote down what it
answered. This is [chapter 0](compiling.md)'s IR, and it is worth reading slowly once, because it is everything a
printer ever sees.

- **`(func printer-area (params …) (results int)`**: the exported function, its two parameters
  and the kind of its answer. `printer` is the folder the source is in.
- **`%0`, `%1`, `%2`**: values. Each is made once and never changed. `%0` and `%1` are `w` and
  `h`.
- **`(val (%2 (int 0 10000)) (mul exact %0 %1))`**: the value `%2` is `%0` times `%1`. It is an
  integer, and it lies between 0 and 10000. That range is not a hope. The compiler proved it.
- **`exact`** says the product is the true product: it was proven to fit the word this target
  declared. A printer that reads `exact` may write the host's plain multiplication and know that
  nothing overflows. In C that matters more than anywhere, since C does not say what a `long long`
  that overflows does.
- **`(yield %4)`** is the region's answer.
- **`(ops const add mul yield)`** lists every kind of thing the program does, before the
  program. A printer can look there first and decline early.
- **`(hosts)`** is empty here. [§71.3](printer-more.md#the-target-s-own-names) fills it.

**Two things a printer may rely on.** The first is the exported function's name: it is the
build's name, a hyphen, and the function's own. `oro gen -name=printer` and `export fn area` make
`printer-area`, and where no `-name` is given the build's name is the program's file's. So a
printer that must find one function among several, or must write a name the host will call, can
look for it by that spelling. The name of any other function in the text is the compiler's, and
may change from one version to the next.

The second is the order of a record's parts. A record ([chapter 13](records.md)) reaches a printer as its parts,
and they come in the order of their labels' spellings, never in the order they were written in:

<!-- file docs/book/code/printer/order.oro -->
```oro
export fn area(r ∈ record { w ∈ 0..100, h ∈ 0..50 }) (Int) { r.w * r.h + 1 }
```

<!-- gen seen docs/book/code/printer/order.oro -->
```
(ir 1
  (target seen)
  (stage P)
  (ops const add mul yield)
  (func printer-area (params (%0 (int 0 50)) (%1 (int 0 100))) (results int)
    (region
      (val (%2 (int 0 5000)) (mul exact %1 %0))
      (val (%3 (int 1 1)) (const 1))
      (val (%4 (int 1 5001)) (add exact %2 %3))
      (yield %4))))
(hosts)
```

`w` was written first, and `%0` is `h`: its range, 0 to 50, says so, and `h` is spelled before
`w`. The product is `(mul exact %1 %0)`, `w` times `h`, as the program wrote it. It is the same
in a function's results and in a table's columns, so a printer that gives a C function a struct
knows which field each value is without being told.

What is *not* there is the lesson. There is no `w` and no `h`, no call of anything, no claim to
check, no question of how big a number may get. A printer does not need to know the language. It
needs to know this notation, which is a dozen words.

**A printer may answer bytes.** C is a text, and so is most code. A Java class file is not, and
neither is a WebAssembly module: they are bytes, many of which are no letter. For such a target
`print` has a second header, with a table of bytes where the text was:

<!-- file docs/book/code/printer/print/raw.oro -->
```oro
use result
pub fn print(ir ∈ String) (result.Result(Array(0..255), String)) {
    result.'ok(array { 0x4F, 0x4B, 0x0A })
}
```

<!-- file docs/book/code/printer/raw/raw.oro -->
```oro
glue step1
printer "../print/raw.oro"
```

<!-- gen raw docs/book/code/printer/area.oro -->
```
OK
```

Three bytes, which happen to be the letters O and K and the end of a line, so that a page can
show them. `oro gen` wrote them to the file as they are, and did nothing else to them. Each must
be a byte: a table with 300 in it is refused, since the header says `0..255` and a header is a
claim.

## 70.5 The text as words

The text is brackets inside brackets. To do anything with it, a program first needs it in pieces:
`(`, `val`, `(`, `%2`, and so on. That is forty lines, they are about bytes ([§15.2](table-work.md#bytes-are-a-table)), and nothing
in them is about C:

<!-- file docs/book/code/printer/print/words.oro -->
```oro
// words: a text in brackets, as a table of its words. A bracket is a word, a text between quotes is one, and so is anything else up to a blank or a bracket.

set Bytes = Array(0..255)

fn blank(c ∈ 0..255) (Bool) { c == 32 || c == 10 || c == 13 || c == 9 }
fn bracket(c ∈ 0..255) (Bool) { c == 40 || c == 41 }

// where the word that begins at i ends
fn ends(b ∈ Bytes, i ∈ Nat) (r ∈ Nat) where i < len(b) ensure r > i && r <= len(b) {
    if bracket(b[i]) { i + 1 } else {
        loop j = i + 1 invariant i < j && j <= len(b) {
            j >= len(b)                      -> j
            b[i] == 34 && b[j] == 92 && j + 1 < len(b) -> again(j + 2)        // in quotes, a backslash and what it guards
            b[i] == 34                       -> if b[j] == 34 { j + 1 } else { again(j + 1) }
            blank(b[j]) || bracket(b[j])     -> j
            else                             -> again(j + 1)
        }
    }
}

// the bytes from i up to j, as a text
fn part(b ∈ Bytes, i ∈ Nat, j ∈ Nat) (String) {
    if i < j && j <= len(b) { f = alloc(b[i:j]); if utf8_valid(f) { utf8_decode(f) } else { "?" } } else { "" }
}

fn count(b ∈ Bytes) (Nat) {
    loop i = 0, n = 0 invariant 0 <= i && 0 <= n && n <= i {
        i >= len(b) -> n
        blank(b[i]) -> again(i + 1, n)
        else        -> again(ends(b, i), n + 1)
    }
}

pub fn of(s ∈ String) (Array(String)) {
    b = utf8_encode(s)
    n = count(b)
    var t := array { "" : _ ∈ 0..n - 1 }
    loop i = 0, k = 0 invariant 0 <= i && 0 <= k {
        i >= len(b) || k >= n -> ()
        blank(b[i])           -> again(i + 1, k)
        else                  -> { e = ends(b, i); t[k] := part(b, i, e); again(e, k + 1) }
    }
    t
}
```

`words.of(ir)` is a table of texts: `"("`, `"ir"`, `"1"`, `"("`, `"target"`, … It counts the
words, makes a table that long, and fills it ([§19.1](buffers.md#building-a-table-in-place)). The module lies in the `print` folder beside
the printers, and a printer says `use words` like any program.

Two small functions over that table do most of the walking, and every printer below uses them:

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
pub fn w(t ∈ Words, k ∈ Nat) (String) { if k < len(t) { t[k] } else { "" } }

// the word behind the one at k, or behind everything its bracket holds
pub fn past(t ∈ Words, k ∈ Nat) (r ∈ Nat) ensure r > k {
    if w(t, k) != "(" { k + 1 } else {
        loop j = k + 1, d = 1 invariant j > k && d >= 1 {
            j >= len(t) -> j
            t[j] == "(" -> again(j + 1, d + 1)
            t[j] == ")" -> if d == 1 { j + 1 } else { again(j + 1, d - 1) }
            else        -> again(j + 1, d)
        }
    }
}
```

`w(t, k)` is the word at `k`, or nothing where there is none, so that no index has to be proven
at every use. `past(t, k)` steps over one thing: a word, or a whole bracket with all it holds. It
counts brackets going in and coming out, and stops when the count is back where it started.

## 70.6 One line of C for one `val`

Look at [§70.4](#the-smallest-printer)'s text once more. Each `val` says: *this value is that operation of those values*.
C says the same thing as `long long v2 = v0 * v1;`. So a `val` is one line of C, and the work is
three small translations.

**A name.** `%2` is no name in C, and `printer-area` is not either:

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
// %12 is v12, and area-of is area_of: every byte that C would not have in a name becomes an underscore
pub fn name(s ∈ String) (String) {
    b = utf8_encode(s)
    if len(b) > 1 && b[0] == 37 { "v" ++ part(b, 1, len(b)) } else {
        f = alloc(array { if b[i] >= 48 && b[i] <= 57 || b[i] >= 65 && b[i] <= 90 || b[i] >= 97 && b[i] <= 122 { b[i] } else { 95 } : i ∈ 0..len(b) - 1 })
        part(f, 0, len(f))
    }
}
```

**A type.** The text says `bool` or `(int 0 100)`, and C says `int` or `long long`:

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
pub fn kind(t ∈ Words, k ∈ Nat) (String) { if w(t, k) == "bool" { "int" } else { "long long" } }
```

**An operation.** `add` is `+`, `lt` is `<`. Then the line:

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
fn sign(op ∈ String) (String) {
    case {
        op == "add" -> "+"; op == "sub" -> "-"; op == "mul" -> "*"
        op == "lt" -> "<"; op == "le" -> "<="; op == "gt" -> ">"; op == "ge" -> ">="; op == "eq" -> "=="; op == "ne" -> "!="
        else -> ""
    }
}
```

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
// The `val` whose operation opens at q makes the value v, of the C type c. Its line of C, or "" where there is none.
pub fn line(t ∈ Words, q ∈ Nat, v ∈ String, c ∈ String) (String) {
    op = w(t, q + 1)
    e = past(t, q)
    case {
        op == "const" -> c ++ " " ++ name(v) ++ " = " ++ (case { w(t, q + 2) == "true" -> "1"; w(t, q + 2) == "false" -> "0"; else -> w(t, q + 2) }) ++ ";"
        sign(op) != "" && e >= 3 && (w(t, q + 2) == "exact" || e == q + 5)
                      -> c ++ " " ++ name(v) ++ " = " ++ name(w(t, e - 3)) ++ " " ++ sign(op) ++ " " ++ name(w(t, e - 2)) ++ ";"
```

The second arm is the one to read. It writes `+`, `-` or `*` only where the text says `exact`. A
comparison has no such word to wait for, since it cannot overflow. An addition that the compiler
did *not* prove, in a program built with `-checked` ([§6.6](refusals.md#three-ways-to-clear-a-refusal)), comes without that word.
This printer then has no line for it and says so. That is the honest answer: it could write `+`
all the same, and the C would compile, and be wrong once in a billion runs.

With these, a printer for functions that only compute is thirty lines:

<!-- file docs/book/code/printer/print/flat.oro -->
```oro
// flat: a printer for functions that only compute, one line after another. Anything else it has no C for, and says so.
use result
use words
use ctext

pub fn print(ir ∈ String) (result.Result(String, String)) {
    t = words.of(ir)
    loop k = 0, out = "", why = "" invariant k >= 0 {
        why != ""   -> result.'err(why)
        k >= len(t) -> result.'ok(out)
        t[k] == ")" -> again(k + 1, out, "")
        else -> {
            h = ctext.w(t, k + 1)                                  // the word behind the bracket says what this is
            case {
                h == "ir"     -> again(k + 3, out, "")
                h == "target" || h == "stage" || h == "ops" || h == "hosts" -> again(ctext.past(t, k), out, "")
                h == "func"   -> again(ctext.past(t, ctext.past(t, k + 3)), out ++ ctext.header(t, k), "")
                h == "region" -> again(k + 2, out ++ "{\n", "")
                h == "yield"  -> again(ctext.past(t, k), out ++ "    return " ++ ctext.name(ctext.w(t, k + 2)) ++ ";\n}\n", "")
                h == "val"    -> {
                    q = ctext.past(t, k + 2)                       // where its operation opens, behind `(%4 (int 1 10001))`
                    c = ctext.line(t, q, ctext.w(t, k + 3), ctext.kind(t, k + 4))
                    if c == "" { again(k, out, "no C for `" ++ ctext.w(t, q + 1) ++ "`") } else { again(ctext.past(t, k), out ++ "    " ++ c ++ "\n", "") }
                }
                else          -> again(k, out, "no C for `" ++ h ++ "`")
            }
        }
    }
}
```

It is one loop over the words. `k` is where it stands, `out` is the C so far, and `why` is empty
until something goes wrong. At each bracket it reads the word behind it and does one of seven
things. Four of them write C: a function's first line, an opening brace, a `return`, and a line
for a `val`. The others step over what C has no use for.

<!-- gen flat docs/book/code/printer/area.oro -->
```c
long long printer_area(long long v0, long long v1) {
    long long v2 = v0 * v1;
    long long v3 = 1;
    long long v4 = v2 + v3;
    return v4;
}
```

That is C, from a language whose compiler has never heard of C, and nothing in the compiler was
touched. `v3` is a clumsy way to say 1. A C compiler folds it away, and [§71.5](printer-more.md#a-printer-is-a-function-and-it-is-believed) says why the
printer should not try.

**And it can say no.** A program with an `if` in it has a `branch` in its text, which `flat`
never learned:

<!-- file docs/book/code/printer/larger.oro -->
```oro
export fn larger(a ∈ 0..100, b ∈ 0..100) (Int) { if a < b { b } else { a + 1 } }
```

<!-- gen flat docs/book/code/printer/larger.oro -->
```
oro: target "flat" has no code for this program: no C for `branch`
```

The printer answered `'err("no C for `branch`")`, and `oro gen` made a refusal of it, like any
other. A target need not be finished to be used. It has to know what it cannot do, and say it.
The last `else` of the loop is what makes that true: whatever this printer was not taught, it
refuses. A printer that skipped what it did not know would write C with a piece missing.

## What to remember

- **`printer "../FILE.oro"`** in a target's file names the program that writes its code. It
  stands beside the target's folder, never in it.
- **It is a module with `pub fn print(ir ∈ String) (result.Result(String, String))`**: the code,
  or why there is none, which `oro gen` says as a refusal. Where the code is no text, the answer
  is `result.Result(Array(0..255), String)`, its bytes.
- **It is handed the IR's text**: values made once, each with its proven range, `exact` where an
  operation was proven to fit, and after the program how the target spells each of its own names.
- **It may rely on two things of that text**: an exported function is named by the build's name,
  a hyphen and its own, and a record's parts come in the order of their labels' spellings.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#a-target-of-your-own). What other languages do about it is in [Coming from another language](languages.md#a-target-of-your-own).

Next: [chapter 71](printer-more.md), The printer, finished.
