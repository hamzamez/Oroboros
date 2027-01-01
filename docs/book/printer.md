# 25. A target of your own

[Chapter 24](targets.md) ended its tour of a target's files with a sentence that promised more than it showed:

> A new host is, in principle, a new directory of such files and a printer for its syntax.

The directory of files, anyone can write. [Chapter 24](targets.md) wrote several. The printer was another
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

---

## 25.1 One language in the middle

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

## 25.2 What C has

The host of this chapter is C. It is a real gap: the compiler writes Go, JavaScript, Java and
LLVM's IR, and not C. And everyone has a C compiler.

[Chapter 24](targets.md) added modules to targets that were already there ([§24.3](targets.md#writing-one)). A whole target is one step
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

Most of it is [chapter 24](targets.md)'s. `set Int = host "long long"` says how the host spells an integer, and
`repr -2^63..2^63-1 word` is the word of [§24.7](targets.md#what-else-a-target-says): inside that range C's `long long` computes the
true answer. The nine `fn` lines are declarations of nine things C can do.

**`realize`** is new. The language has a `+`, and so far nothing says that C's `+` is it.
``realize `+` = plus`` does: where a program adds, this target's `plus` is what happens. A target
realizes what it is sure of and nothing else. This one leaves out `/` on purpose. C's division
rounds as the language's does ([§7.2](integers.md#division-and-what-is-left-over)), but C does not say what happens when the divisor is 0, so
its declaration needs a `where` ([§24.2](targets.md#the-anatomy-of-a-declaration)), and a file that left it out would be a lie of the kind
[§24.5](targets.md#a-declaration-is-believed) was about. A program that divides is refused on this target ([§25.12](#what-is-not-here) shows it), which is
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

## 25.3 Naming a printer

One line in the target's file:

<!-- file docs/book/code/printer/step2/step2.oro -->
```oro
glue step1
printer "../print/nobody.oro"
```

`glue step1` takes everything `step1` declares, as `windows` takes Win32's ([§24.8](targets.md#the-four-targets)), so the nine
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

## 25.4 The smallest printer

A printer is a module with one public function, and its header is fixed:

<!-- file docs/book/code/printer/print/seen.oro -->
```oro
use result
pub fn print(ir ∈ String) (result.Result(String, String)) { result.'ok(ir) }
```

It takes a text. It answers a `Result` ([chapter 17](failures.md)): `'ok` with the code, or `'err` with a reason.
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
- **`(hosts)`** is empty here. [§25.9](#the-target-s-own-names) fills it.

What is *not* there is the lesson. There is no `w` and no `h`, no call of anything, no claim to
check, no question of how big a number may get. A printer does not need to know the language. It
needs to know this notation, which is a dozen words.

## 25.5 The text as words

The text is brackets inside brackets. To do anything with it, a program first needs it in pieces:
`(`, `val`, `(`, `%2`, and so on. That is forty lines, they are about bytes ([§14.9](tables.md#bytes-are-a-table)), and nothing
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
words, makes a table that long, and fills it ([§15.3](state.md#building-a-table-in-place)). The module lies in the `print` folder beside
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

## 25.6 One line of C for one `val`

Look at [§25.4](#the-smallest-printer)'s text once more. Each `val` says: *this value is that operation of those values*.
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
did *not* prove, in a program built with `-checked` ([§7.8](integers.md#three-ways-to-clear-a-refusal)), comes without that word.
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
touched. `v3` is a clumsy way to say 1. A C compiler folds it away, and [§25.11](#a-printer-is-a-function-and-it-is-believed) says why the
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

## 25.7 What is open

An `if` is where one line for one `val` stops being enough. Here is what the printer is handed
for `larger`:

<!-- gen seen docs/book/code/printer/larger.oro -->
```
      (val (%2 bool) (lt %0 %1))
      (branch %2
        (region
          (pi %3 (int 0 99) (%0 lt %1))
          (pi %4 (int 1 100) (%1 gt %3))
          (yield %4))
        (region
          (pi %5 (int 0 100) (%0 ge %1))
          (pi %6 (int 0 100) (%1 le %5))
          (val (%7 (int 1 1)) (const 1))
          (val (%8 (int 1 101)) (add exact %5 %7))
          (yield %8))))))
```

A `branch` holds two regions, and a region holds lines, and among them there may be another
`branch`. In C that is `if (v2) { … } else { … }`. The opening parts are easy to write when they
are met. The trouble is the closing ones. When the loop comes to a `)`, which bracket has just
closed? A region wants a `}`. A `val` wants nothing. And the second region of a branch wants an
`else` in front, which the first does not.

(`pi` is new as well. `(pi %3 (int 0 99) (%0 lt %1))` says: *in here, `%0` is known to be less
than `%1`, so call it `%3`, and it lies in 0..99*. It is how what an `if` has learnt reaches the
lines under it ([§7.6](integers.md#a-condition-is-a-fact)). For C it is a new name for an old value, `long long v3 = v0;`.)

**The answer is sixty-five years old.** In the 1950s Friedrich Bauer and Klaus Samelson, in
Munich, were working out how a machine could read a formula such as `a * (b + c)` from left to
right, once, and compute it. The difficulty was the same one: on reaching `)`, the machine must
remember what was left unfinished when the matching `(` went by. Their answer was to keep the
unfinished things in a pile, and to put each new one on top. Whatever closes next is then always
the top one. They called the pile a *Keller*, a cellar, since what goes in last comes out first,
and they published it in 1959 as *sequential formula translation*. In English the cellar became
the **stack**. Bauer was given the Computer Pioneer Award for it in 1988.

So the whole printer keeps a few tables with one entry for each bracket that is open now, and a
number `d`, how deep it stands. The first table holds what to write when that bracket closes:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
    var closing := array { "" : _ ∈ 0..DEEP }                     // what is written when the bracket at this depth closes
```

Opening a region puts `}` there, and writes the brace that opens it, with `else` in front where it
is the second region its parent has had:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
                h == "region" -> {
                    n = regions[d]
                    regions[d] := n + 1
                    closing[d + 1] := "}\n"
                    again(k + 2, d + 1, ind + 1, out ++ (if n == 0 { "{\n" } else { ctext.pad(ind) ++ "else {\n" }), "")
                }
                h == "branch" -> { closing[d + 1] := ""; again(k + 3, d + 1, ind, out ++ ctext.pad(ind) ++ "if (" ++ ctext.name(ctext.w(t, k + 2)) ++ ") ", "") }
```

And a `)` writes what was put there, and goes one up:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
        t[k] == ")"   -> {
            c = closing[d]
            yields[d] := ""; gives[d] := ""; params[d] := 0; regions[d] := 0
            back = if ind > 0 { ind - 1 } else { 0 }
            case {
                d == 0  -> again(k, d, ind, out, "a bracket closes that was not opened")
                c == "" -> again(k + 1, d - 1, ind, out, "")
                else    -> again(k + 1, d - 1, back, out ++ ctext.pad(back) ++ c, "")
            }
        }
```

`ind` is how far the C is indented, which is only there to make it readable. These tables are
`var`s of the printer's own ([§15.3](state.md#building-a-table-in-place)): it makes them, fills them, and they are gone when it has
answered.

The printer with the stack is `toc.oro`, and the target that names it is `c`. Its file is
`step1`'s with the `printer` line on top:

<!-- part docs/book/code/printer/c/c.oro -->
```oro
// C, as a target that somebody makes without the compiler. The next line names the program that writes its code.
printer "../print/toc.oro"
artifact "main.c"
```

<!-- gen c docs/book/code/printer/larger.oro -->
```c
long long printer_larger(long long v0, long long v1) {
    int v2 = v0 < v1;
    if (v2) {
        long long v3 = v0;
        long long v4 = v1;
        return v4;
    }
    else {
        long long v5 = v0;
        long long v6 = v1;
        long long v7 = 1;
        long long v8 = v5 + v7;
        return v8;
    }
}
```

**An `if` that has a value** needs one more table. In `x = if a < b { b } else { a }; x * 2` the
`if` does not end the function. It makes a value that the next line reads. In the text that is a
`val` whose operation is an `if`, and each of its regions ends in a `yield`. C's `if` has no
value, so the printer declares the variable first and has each `yield` assign to it. What a
`yield` does therefore depends on what it is inside: under a function it is `return`, and under
such a `val` it is an assignment. The table `yields` holds which, by depth, and a `yield` looks
down the stack for the nearest entry:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
                        op == "if" -> {
                            closing[d + 1] := ""; closing[d + 2] := ""
                            yields[d + 2] := if v == "" { "-" } else { ctext.name(v) ++ " = " }
                            again(q + 3, d + 2, ind, out ++ named ++ ctext.pad(ind) ++ "if (" ++ ctext.name(ctext.w(t, q + 2)) ++ ") ", "")
                        }
```

<!-- file docs/book/code/printer/twice.oro -->
```oro
export fn twice_larger(a ∈ 0..100, b ∈ 0..100) (Int) { x = if a < b { b } else { a }; x * 2 }
```

<!-- gen c docs/book/code/printer/twice.oro -->
```c
long long printer_twice_larger(long long v0, long long v1) {
    int v2 = v0 < v1;
    long long v3;
    if (v2) {
        long long v4 = v0;
        long long v5 = v1;
        v3 = v5;
    }
    else {
        long long v6 = v0;
        long long v7 = v1;
        v3 = v6;
    }
    long long v8 = 2;
    long long v9 = v3 * v8;
    return v9;
}
```

## 25.8 A loop, and two values that change places

A loop in the text is a `val` too. It says what it begins with, names the values that change
from one round to the next, and inside it a `break` leaves with the answer and a `continue` goes
round again with new values:

<!-- file docs/book/code/printer/swapped.oro -->
```oro
export fn swapped(x ∈ 0..100, y ∈ 0..100, n ∈ 0..10) (Int) { loop i = 0, a = x, b = y { i >= n -> a; else -> again(i + 1, b, a) } }
```

<!-- gen seen docs/book/code/printer/swapped.oro -->
```
      (val (%4 (int 0 100))
        (loop ends (init %3 %0 %1)
          (region
            (params (%5 (int 0 10)) (%6 (int 0 100)) (%7 (int 0 100)))
            (val (%8 bool) (ge %5 %2))
            (branch %8
              (region
                (pi %9 (int 0 10) (%5 ge %2))
                (pi %10 (int 0 10) (%2 le %9))
                (break %6))
              (region
                (pi %11 (int 0 9) (%5 lt %2))
                (pi %12 (int 1 10) (%2 gt %11))
                (val (%13 (int 1 1)) (const 1))
                (val (%14 (int 1 10)) (add exact %11 %13))
                (continue %14 %7 %6))))))
```

`%5`, `%6` and `%7` are `i`, `a` and `b`. They begin as `%3`, `%0` and `%1`. `ends` says the
loop was proven to end ([§13.8](loop.md#does-it-stop)). In C: three variables set before a `for (;;)`, a `break` that
first stores the answer, and a `continue` that first stores the new values. Two more tables on
the stack say which loop a `break` or a `continue` belongs to: `gives`, the value the loop makes,
and `params`, where its three names stand.

Now look at the last line, `(continue %14 %7 %6)`. The new `a` is the old `b`, and the new `b` is
the old `a`. Written the obvious way, one assignment after another, that is

```c
v5 = v14; v6 = v7; v7 = v6;
```

and it is wrong. By the time `v7 = v6` runs, `v6` has already been overwritten. Both end up
holding the old `b`. I compiled exactly that by hand, beside what the printer really writes, and
called both with 3 and 8, for `n` from 0 to 4:

```
3 8 3 8 3
3 8 8 8 8
```

The first row is right: the two values change places at every round. The second row is the
obvious way. It is right twice, and a test with `n` at most 1 would have passed it.

In the IR a `continue` hands over all its values at once. Go can say that, `v5, v6, v7 = v14, v7,
v6`, which is why the compiler's own Go printer never met this. C cannot. So the printer reads
every new value into a temporary before it writes any of them:

<!-- part docs/book/code/printer/print/toc.oro -->
```oro
// the loop goes round with the values that stand from a on: every one is read before any parameter is written
fn turned(t ∈ Words, p ∈ Nat, a ∈ Nat) (String) {
    held = loop q = p + 2, j = a, s = "" invariant q >= 0 && j >= a {
        ctext.w(t, q) != "(" -> s
        else -> again(ctext.past(t, q), j + 1, s ++ ctext.kind(t, q + 2) ++ " t" ++ decimal(j - a) ++ " = " ++ ctext.name(ctext.w(t, j)) ++ "; ")
    }
    loop q = p + 2, j = 0, s = held invariant q >= 0 && j >= 0 {
        ctext.w(t, q) != "(" -> s
        else -> again(ctext.past(t, q), j + 1, s ++ ctext.name(ctext.w(t, q + 1)) ++ " = t" ++ decimal(j) ++ "; ")
    }
}
```

<!-- gen c docs/book/code/printer/swapped.oro -->
```c
long long printer_swapped(long long v0, long long v1, long long v2) {
    long long v3 = 0;
    long long v4;
    long long v5 = v3;
    long long v6 = v0;
    long long v7 = v1;
    for (;;) {
        int v8 = v5 >= v2;
        if (v8) {
            long long v9 = v5;
            long long v10 = v2;
            v4 = v6; break;
        }
        else {
            long long v11 = v5;
            long long v12 = v2;
            long long v13 = 1;
            long long v14 = v11 + v13;
            { long long t0 = v14; long long t1 = v7; long long t2 = v6; v5 = t0; v6 = t1; v7 = t2; }
            continue;
        }
    }
    return v4;
}
```

Keep this section in mind for [§25.11](#a-printer-is-a-function-and-it-is-believed). The compiler had proven `swapped`. The proof was about the
program, and said nothing of a printer that would have written the second row.

## 25.9 The target's own names

`io.print_int` is no operation of the language. It is a name this target declared, with the C to
write for it. The printer is told, after the program:

<!-- file docs/book/code/printer/hello.oro -->
```oro
use io

export fn main() {
    io.print_int(6 * 7)
    io.print_int(2^40)
}
```

<!-- gen seen docs/book/code/printer/hello.oro -->
```
  (func printer-main (params) (results)
    (region
      (val (%0 (int 42 42)) (const 42))
      (val (%1 (int 42 42)) (call io.print-int %0))
      (val (%2 (int 1099511627776 1099511627776)) (const 1099511627776))
      (val (%3 (int 1099511627776 1099511627776)) (call io.print-int %2))
      (yield))))
(hosts
  (io.print-int "printf(\"%lld\\n\", %0)"))
```

`(hosts …)` has one entry for each name of the target's that the program calls: the name, and
its spelling as the target's file gave it, with `%0`, `%1` where the operands go. So `host stmt
"printf(…)"` is written once, in the target's file, and the printer need not know that `printf`
exists. It looks the name up and puts the operands in their places. That is `spelled` and `filled`
in [ctext.oro](code/printer/print/ctext.oro), and one more arm of `line`:

<!-- part docs/book/code/printer/print/ctext.oro -->
```oro
        op == "call" && spelled(t, w(t, q + 2)) > 0
                      -> (if read?(t, e, v) { c ++ " " ++ name(v) ++ " = " } else { "" }) ++ filled(t, spelled(t, w(t, q + 2)), q + 3) ++ ";"
```

A target may have sets of its own too, beside the language's `Int` and `Bool`. One for a language
of shaders, in its module `glsl`, might say `pub set Picture = host "sampler2D"`. Where a value of
the program is in such a set, how the target spells it stands after `(hosts …)`, as
`(types (glsl.Picture "sampler2D"))`. Our C has no set of its own, so nothing is there.

A call whose value nothing reads is written as a statement, and one whose value is read gets a
variable.

<!-- gen c docs/book/code/printer/hello.oro -->
```c
#include <stdio.h>

void printer_main(void) {
    long long v0 = 42;
    printf("%lld\n", v0);
    long long v2 = 1099511627776;
    printf("%lld\n", v2);
    return;
}

int main(void) { printer_main(); return 0; }
```

The last line is the printer's doing: C starts at a function called `main`, so where the program
exports one, the printer writes C's `main` to call it. `6 * 7` and `2^40` were computed while
compiling, as on any target ([chapter 2](fn.md)).

## 25.10 Running it

`oro gen` writes the code. `oro build` writes it too, into the file the target calls its
`artifact`, or wherever `-o` says. Running is another matter:

<!-- norun c docs/book/code/printer/hello.oro -->
```
oro: target "c" has a printer of its own, and nothing here runs what it writes: `oro gen` writes it
```

The compiler knows how to run Go and how to run a Windows program. It has no idea what to do
with a file it did not write. So, by hand:

```bash
oro build -target=c -o=hello.c hello.oro
clang -o hello.exe hello.c
hello.exe
```

```
42
1099511627776
```

That is a program in this language running through a C compiler, and it is the first block of
this book that the compiler could not have produced alone.

**The same program, twice.** Because this target's `io.print_int` has the name that Go's has,
one source file runs on both. Here is one that uses everything the printer knows: a loop in a
loop, the swap, an `if` with a value, an `if` without one, a negative number.

<!-- file docs/book/code/printer/same.oro -->
```oro
use io

fn swapped(x ∈ 0..100, y ∈ 0..100, n ∈ 0..10) (Int) { loop i = 0, a = x, b = y { i >= n -> a; else -> again(i + 1, b, a) } }
fn gap(a ∈ 0..100, b ∈ 0..100) (Int) { if a == b { 0 } else { if a > b { a - b } else { b - a } } }
fn sum(n ∈ 0..100) (Int) { loop i = 0, s = 0 invariant 0 <= s && s <= i * 100 && i <= n { i >= n -> s; else -> again(i + 1, s + i) } }

export fn main() {
    loop k = 0 {
        k > 4 -> ()
        else  -> {
            io.print_int(swapped(3, 8, k))
            io.print_int(gap(k * 20, 50))
            io.print_int(sum(k * 25))
            if k == 2 { io.print_int(-1) } else { () }
            again(k + 1)
        }
    }
}
```

<!-- run go docs/book/code/printer/same.oro -->
```
3
50
0
8
30
300
3
10
1225
-1
8
10
2775
3
30
4950
```

Built for `c`, compiled with clang and run by hand, it printed the same sixteen lines. That
comparison is the only test a printer has, and [§25.11](#a-printer-is-a-function-and-it-is-believed) says why it is worth keeping.

## 25.11 A printer is a function, and it is believed

**It is a function.** The compiler does not merely hope that a printer answers the same code for
the same text. It asks for it, the way [§19.7](proofs.md#claims-about-a-function) asked it of a function handed to another. A printer
that does anything else is refused:

<!-- file docs/book/code/printer/print/loud.oro -->
```oro
use result
use io

pub fn print(ir ∈ String) (result.Result(String, String)) {
    io.print_line("printing")
    result.'ok(ir)
}
```

<!-- gen loud docs/book/code/printer/area.oro -->
```
oro: the printer of target "loud", docs\book\code\printer\print\loud.oro: main, line 19: argument 1 of printed, at its pure arrow f, runs an effect: a pure arrow's argument is a function, which writes no place it captures and runs no effect (ADR 0178)
```

Read it from *runs an effect*. A pure arrow is [§19.7](proofs.md#claims-about-a-function)'s: the compiler takes `print` as a function
that may be relied on to be one.

So a printer cannot read a file, ask the clock, or reach the network. This is not fussiness.
Compiling a program runs whatever printer its target's folder names, and a folder may have been
downloaded from anywhere. A function of a text can do nothing to the machine it runs on. It may
still keep tables of its own, as `toc` keeps its stack: storage that is made, used and dropped
inside the function is nobody else's to see.

It also means the code can be kept. The printer is compiled the first time the target is used,
which took about ten seconds for `toc` here, and after that a `gen` took half a second. It is
compiled again when it changes.

**It is believed.** Everything this book has said about proof stops at the IR. The compiler
proved that `swapped` stays in its ranges, that its loop ends, that every `exact` is exact. Then
it handed the text to fewer than three hundred lines that nobody proved. Had `turned` written its assignments
one after another, the C would have compiled, and `swapped` would have answered 8 where the
program means 3. No refusal, no warning.

This is not a new weakness. The compiler's own four printers are believed in the same way. What
holds them to account is that there are four: the same programs are run on every target, and
their answers compared, at every change to the compiler. A target made outside has that test to
write for itself, and [§25.10](#running-it) was its first line: one source, two targets, the same output.

Three habits follow from being believed, and `toc` keeps them:

- **Refuse what you were not taught.** The last `else` answers `'err`. `flat` did the same.
- **Read the words that carry a proof.** `exact` is permission. Without it, write nothing.
- **Do not improve the program.** `long long v3 = 1;` followed by `v2 + v3` is clumsy, and it is
  plainly the text it came from. A C compiler removes the clumsiness for nothing. Every clever
  thing a printer does is one more thing that is believed.

## 25.12 What is not here

- **Most of the IR.** `toc` knows integers, truth values, `if`, loops and the target's own
  calls. Tables, texts, records, integers past the word and numbers with a point all have forms
  in the text that it refuses. `ir.md`, in the compiler's `docs/spec`, has the whole notation.
- **Two results.** C answers one value:

<!-- gen c docs/book/code/printer/both.oro -->
```
oro: target "c" has no code for this program: a function of two results: C has one
```

- **Division**, left out in [§25.2](#what-c-has):

<!-- gen c docs/book/code/printer/half.oro -->
```
oro: half, line 1: `/` is not bound: it is the language's, which a claim may say anywhere, and this target has no realization of it for what is computed (`realize`, ADR 0088)
```

  Writing it is a declaration with a `where` that keeps the divisor from 0, and a `realize`.
- **A call from one function of the program to another.** Small programs come to the printer as
  one function for each export, with everything else written out inside it. In large ones a
  definition may be kept as a function of its own ([chapter 1](tour.md)), and the text then has a `call` of a
  name that is not the target's. `toc` refuses it.
- **A `build` line.** Go's target says `build "go build -o %s %s"`, and `oro build` runs it. A
  target of your own may say one for its own compiler.
- **Running.** `oro run` has nothing to run it with.

## 25.13 What other languages do

**Most compilers have their printers inside.** GCC has had a new machine described in files of
its own since the 1980s, which was a large part of why it spread, but those files are read when
GCC itself is built. LLVM's backends are C++ in LLVM's tree. A new target for either is a change
to the compiler, reviewed by its owners, and shipped in its next release.

**Writing another language is the old way round that.** Cfront wrote C. So, since, have compilers
for Eiffel, for Scheme, for Haskell in its first years, and Nim does today. Many languages reach
the browser by writing JavaScript. In each case the "printer" is the whole compiler, and the
language underneath is treated as a machine.

**A text in the middle that anyone may read** is UNCOL's idea, and LLVM's IR is the nearest thing
to it that was ever widely used: many languages write it, and many tools read it. What is
different here is which side of the text the proof is on. The ranges, the `exact`, the loop that
`ends` are in the text because they were proven, and a printer may lean on them.

And the printer is a program in the language it prints. That is why the title of this chapter is
honest: making a target takes this book, a file of declarations, and a few hundred lines.

---

## What to remember

- **`printer "../FILE.oro"`** in a target's file names the program that writes its code. It
  stands beside the target's folder, never in it.
- **It is a module with `pub fn print(ir ∈ String) (result.Result(String, String))`**: the code,
  or why there is none, which `oro gen` says as a refusal.
- **It is handed the IR's text**: values made once, each with its proven range, `exact` where an
  operation was proven to fit, and after the program how the target spells each of its own names.
- **A text in brackets is read with a stack**: what is open, and what to write when it closes.
- **Values handed over together are read before any is written.**
- **It is a function**: no file, no clock, no printing. Its own tables are its own.
- **It is believed.** Refuse what you were not taught, read the words that carry a proof, and
  compare your target's answers with another's.

## Not built yet, and the decisions

Not built: a way to run what such a target writes; a library that reads the IR's text into
values, so that a second printer need not begin with its words.

Five things this chapter met are in the [findings](README.md): a target that glues one with a
printer may not name its own (400); the text does not say whether a target's name is a statement
or an expression (401); `%0` marks an operand's place, and so does part of a C format such as
`%05d` (402); the refusal of a printer that is no function names a line of a file the reader has
not seen (403); and a statement's `val` carries the range of its operand (404).

Decisions: a target names its own printer
([0315](../decisions/0315-a-target-names-its-own-printer.md)); the IR's text is the printers'
whole input ([0038](../decisions/0038-the-irs-text-is-read-not-written.md)); a function's
parameter may be a function, and a pure one is asked to be pure
([0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md));
a target states its realization of each language name
([0088](../decisions/0088-a-target-states-its-realization-of-each-language-name.md)). What was
measured is in [ownprinter](../../gauntlet/results/ownprinter-2026-12-29.md).

Sources. Checked: J. Strong, J. Wegstein, A. Tritter, J. Olsztyn, O. Mock and T. Steel, "The
problem of programming communication with changing machines", *Communications of the ACM*, August
and September 1958; K. Samelson and F. L. Bauer, "Sequentielle Formelübersetzung", 1959, in
English as "Sequential formula translation", *Communications of the ACM*, February 1960, and
Bauer's Computer Pioneer Award of 1988; the Pascal-P compiler of Zürich, 1973; Cfront, around
1983, its first commercial release in October 1985. From memory, and not looked up again: the
count of languages that have compiled to C, and what GCC's machine descriptions are. A larger
printer, for the shading language of graphics cards, is in the raylib binding's repository.

---

Next: [chapter 26](memory.md), Memory. Who may write a table, until when it may be read, and
when it is given back.
