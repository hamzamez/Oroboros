# 77. Structs and tables that C writes

[Chapter 76](structs.md) handed C a struct to read. This chapter is about what C hands back or writes: a
struct it answers, its `float`, and a table, which is C's array, of numbers or of structs.

The examples are in [code/c/](code/c/). `go run docs/book/check.go docs/book/c-tables.md` re-runs every block.

## 77.1 A struct C answers

So far a struct went *in*, by its address. C also lets a function *return* one, whole, and the
best known such function in the standard library is a division.

In the C of 1989, `-17 / 5` had two right answers. A compiler could round the quotient toward zero and say
−3, or downward and say −4, whichever the machine's divide instruction did, and the remainder followed. A
program that had to know called `div`, which was added for that: it always rounds toward zero, and since
a divide instruction usually makes the quotient and the remainder together, it hands back both, in a struct.
(Ten years later the standard fixed `/` to round toward zero as well, and `div` has been a curiosity
since.) It is in the C library of every Windows, and nothing in the target's files declares it. A folder and a file do, as [§65.3](targets.md#writing-one) did for Go's clock:

<!-- file docs/book/code/c/crt/windows.oro -->
```oro
provides windows crt {
    use llvm
    pub set Div = record { quot ∈ -2^31..2^31-1, rem ∈ -2^31..2^31-1 }
    repr Div c(quot, rem)
    pub set LLDiv = record { quot ∈ -2^63..2^63-1, rem ∈ -2^63..2^63-1 }
    repr LLDiv c(quot, rem)
    pub fn div(a ∈ -2^31..2^31-1, b ∈ -2^31..2^31-1) (Div) pure where b != 0 { host expr call div(a, b) lib "ucrtbase" }
    pub fn lldiv(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (LLDiv) pure where b != 0 { host expr call lldiv(a, b) lib "ucrtbase" }
    pub fn sqrtf(x ∈ llvm.float) (llvm.float) pure { host expr call sqrtf(x) lib "ucrtbase" }
}
```

`Div` is C's `div_t`, two `int`s, and `LLDiv` is `lldiv_t`, two `long long`s. The result's set is the
record, and that is all that says a struct comes back. The `where` is the C standard's own sentence: a
division by zero is undefined, which in practice is a crash. And both are `pure`: the same two numbers
in, the same two out, and nothing else touched. Below, one of them answers by writing into memory the
caller lends it, and it is pure all the same. `pure` is said of the function as a program sees it, and
how the answer travels is the processor's business.

<!-- file docs/book/code/c/no-div.oro -->
```oro
use crt
use win/print

export fn main() {
    d = crt.div(17, 0)
    print.print_int(d.quot)
}
```

<!-- build windows docs/book/code/c/no-div.oro -->
```
oro: main, line 5: crt.div's `where` is false at a call: crt.div requires b != 0, which is false, with b = 0
```

<!-- file docs/book/code/c/div.oro -->
```oro
use crt
use win/print

export fn main() {
    d = crt.div(17, 5)
    print.print_int(d.quot)
    print.print_int(d.rem)
    e = crt.div(-17, 5)
    print.print_int(e.quot)
    print.print_int(e.rem)
    w = crt.lldiv(10^18, 7)
    print.print_int(w.quot)
    print.print_int(w.rem)
}
```

<!-- run windows docs/book/code/c/div.oro -->
```
3
2
-3
-2
142857142857142857
1
```

The answer is a record like any other: `d.quot`, `d.rem`. How it travelled is another matter, and the
two calls did it two ways:

<!-- gen windows docs/book/code/c/div.oro -->
```llvm
declare dllimport i64 @div(i32, i32)
…
declare dllimport void @lldiv(ptr sret([16 x i8]) align 8, i64, i64)
```

A `div_t` is eight bytes, and on this processor a struct of one, two, four or eight bytes comes back in
a register, as if it were one integer: `div` answers an `i64` with the quotient in its low half. An
`lldiv_t` is sixteen, too many, so the *caller* makes room and passes its address as a hidden first
argument, and the function answers nothing. That is the processor's rule, the same one [§75.2](c.md#the-declaration) said nobody
writes, and both declarations above are one line of the same shape. In C the rule is equally invisible,
until someone declares the function by hand with the wrong size.

## 77.2 C's `float`

The third declaration takes and answers a `float`, [chapter 7](numbers.md)'s `num.F32`. Its sets are not written
`num.F32`, though. They are `llvm.float`, the *host's* float, which is a little larger: C's `float` also holds NaN
and the two infinities, which are no numbers ([§69.1](target-says.md#what-else-a-target-says)). Every `num.F32` is an `llvm.float`, so a number
goes in as it is. What comes out may be no number, and is read as [chapter 65](targets.md) read Go's double.

First what is owed going in:

<!-- file docs/book/code/c/no-root.oro -->
```oro
use crt

export fn main() {
    ignore(crt.sqrtf(0.1))
}
```

<!-- build windows docs/book/code/c/no-root.oro -->
```
oro: main, line 4: crt.sqrtf's parameter x is declared in float(2, 24, -126, 127), and 0.1 is not in it
```

A tenth is not a float ([§40.2](doubles.md#doubles)). C would narrow it and call. Here the program says the rounding, or gives
a number that needs none:

<!-- file docs/book/code/c/root.oro -->
```oro
use crt
use double
use io
use num

fn show(x) () {
    case num.of_double(x) {
        'some(y) -> io.print_line(double.decimal(y))
        'none -> io.print_line("no number")
    }
}

export fn main() {
    show(crt.sqrtf(2))
    show(crt.sqrtf(round(num.F32, 0.1)))
    show(crt.sqrtf(-1))
}
```

<!-- run windows docs/book/code/c/root.oro -->
```
1.4142135381698608
0.3162277638912201
no number
```

The first line is the float nearest to √2, printed with a double's digits. The third is C's answer to the
root of −1, a NaN, which `num.of_double` turned into `'none`: it reads C's `float` as it reads C's `double`.

And here is where a float is four bytes. In the program it was a double all along ([§40.2](doubles.md#doubles)), and at the
call, and only there, it is narrowed and widened again:

<!-- gen windows docs/book/code/c/root.oro -->
```llvm
declare dllimport float @sqrtf(float)
…
  %.c1 = fptrunc double 0x4000000000000000 to float
  %.c2 = call float @sqrtf(float %.c1)
  %v1 = fpext float %.c2 to double
```

`fptrunc` of a number that is a float loses nothing, which is what the refusal above protected, and
`fpext` never loses anything. A field of a struct is the same: declare it `llvm.float` and it is four
bytes in the layout, a `num.F32` going in and something to read coming out.

## 77.3 A table is C's array

C has no table. A function that takes many of something takes the address of the first and a count,
`const POINT *pptl, int cPoint`, and trusts the two to agree. [§75.2](c.md#the-declaration) made the pair one table, and every
table since has been a table of bytes. It need not be. A table whose elements are of a C type is
already what C calls an array of them: the same elements, one after another, each at C's width.

The function to try it on makes a *region*. A region is how Windows describes an area that need not
be a rectangle, to draw only inside it or to give a window its shape, and `CreatePolygonRgn` makes
one from a polygon's corners. `PtInRegion` then answers whether a point lies in it. The question is
older than Windows. In August 1962 the *Communications of the ACM* printed M. Shimrat's Algorithm
112, *Position of point relative to polygon*: go along the horizontal line through the point, and
flip a yes-or-no at each side of the polygon it crosses. Richard Hacker's certification of it, with
a correction, was printed that December: the first printed answer needed a second.

The target declares `CreatePolygonRgn` over a table of `POINT`s:

<!-- part targets/win32/wingdi.oro -->
```oro
    pub fn CreatePolygonRgn(pptl ∈ Array(windef.POINT), iMode ∈ minwindef.INT) (r ∈ Option(minwindef.HRGN)) where len(pptl) <= 2^31-1 ensure pptl' == pptl && pptl' ↦ _ && r ↦ _ { host expr call CreatePolygonRgn(pptl, len(pptl), iMode) stdcall lib "gdi32" niche NULL }
```

`pptl ∈ Array(windef.POINT)` is C's `const POINT *`, and where C wants the count, the call gives the
table's length, so a program has no count to get wrong. This section wants to show a wrong count
refused, so its own declaration keeps the count a parameter, as C has it. A folder and a file of our
own, as `crt` was made above:

<!-- file docs/book/code/c/region/windows.oro -->
```oro
provides windows region {
    use windows/minwindef
    use windows/windef
    pub fn polygon(corners ∈ Array(windef.POINT), n ∈ minwindef.INT, mode ∈ minwindef.INT) (r ∈ Option(minwindef.HRGN)) where 2 <= n && n <= len(corners) && 1 <= mode && mode <= 2 ensure corners' == corners && corners' ↦ _ && r ↦ _ { host expr call CreatePolygonRgn(corners, n, mode) stdcall lib "gdi32" niche NULL }
    pub fn holds(rg ∈ minwindef.HRGN, x ∈ minwindef.INT, y ∈ minwindef.INT) (r ∈ minwindef.BOOL) ensure rg' ↦ _ { host expr call PtInRegion(rg, x, y) stdcall lib "gdi32" }
    pub fn close(rg ∈ minwindef.HRGN) (r ∈ minwindef.BOOL) where rg ↦ _ { host expr call DeleteObject(rg) stdcall lib "gdi32" }
}
```

`len(corners)` counts points, not bytes, and `n <= len(corners)` is the agreement C leaves to the
programmer. The rest has been met: the corners are as they were after the call and Windows keeps
nothing of them, and a region is given, `r ↦ _`, which `close` takes ([§79.1](windows-text.md#text-from-windows)). C's header says nothing
of that: it is on the page of `CreatePolygonRgn`, and the target's line above says it too.

First the count that C would have believed:

<!-- file docs/book/code/c/no-corner.oro -->
```oro
use region
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case region.polygon(corners, 4, 1) {
        'some(r) -> ignore(region.close(r))
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- build windows docs/book/code/c/no-corner.oro -->
```
oro: main, line 6: region.polygon's `where` is false at a call: region.polygon requires n <= len(corners), which is false, with corners = a table, n = 4
```

In C this call builds, and the fourth corner is whatever lies after the third. With three:

<!-- file docs/book/code/c/triangle.oro -->
```oro
use region
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case region.polygon(corners, 3, 1) {
        'some(r) -> {
            print.print_int(region.holds(r, 2, 2))
            print.print_int(region.holds(r, 8, 8))
            ignore(region.close(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- run windows docs/book/code/c/triangle.oro -->
```
1
0
```

(2, 2) is in the triangle and (8, 8) is not. And this is what Windows was handed:

<!-- gen windows docs/book/code/c/triangle.oro -->
```llvm
@orotbl8c0823c995eb3f57_i32 = private unnamed_addr constant { i64, [6 x i32] } { i64 6, [6 x i32] [i32 0, i32 0, i32 10, i32 0, i32 0, i32 10] }, align 8
…
declare dllimport ptr @CreatePolygonRgn(ptr, i32, i32)
…
  %.agg1 = call { i64, ptr } @c_region_polygon(i64 3, i64 1)
…
define internal { i64, ptr } @c_region_polygon(i64 range(i64 3, 4) %v0, i64 range(i64 1, 2) %v1) #0 {
…
  %.c1 = getelementptr inbounds i8, ptr @orotbl8c0823c995eb3f57_i32, i64 8
  %.c2 = trunc i64 %v0 to i32
  %.c3 = trunc i64 %v1 to i32
  %v17 = call ptr @CreatePolygonRgn(ptr %.c1, i32 %.c2, i32 %.c3)
```

Six 32-bit integers, an x and a y three times over: C's `POINT[3]`. The address given is eight bytes
in, past the length that the program keeps in front of every table and C knows nothing of. The
declaration is a function of its own here, `c_region_polygon`, as [chapter 1](tour.md) said a definition may be
in a program of some size. `main` calls it with the count 3 and the mode 1, and its header says, in
LLVM's half-open ranges, that this program gives it no other.

One thing happened on the way. A program holds a table of records as its parts, one table for each
([§17.1](rows.md#lists-records-and-grids-from-tables)): here a table of x's and a table of y's. C wants each point's two numbers side by side, in
the order the layout says, `repr POINT c(x, y)`. So the parts are laid side by side for the call.
This table was written out, and was laid out while compiling, into the constant above. One that is
computed is laid out at the call, in one pass, and the copy is given back after a call that keeps
nothing. A table of plain integers or of floats has nothing to lay out, and is given where it
stands.

**A part of a table** is given the same way, as [§75.2](c.md#the-declaration)'s two parts of one buffer were:

<!-- file docs/book/code/c/two-triangles.oro -->
```oro
use region
use win/print

fn inside(corners, x, y) () {
    case region.polygon(corners, 3, 1) {
        'some(r) -> {
            print.print_int(region.holds(r, x, y))
            ignore(region.close(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}

export fn main() {
    two = array {
        record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 },
        record { x : 20, y : 20 }, record { x : 30, y : 20 }, record { x : 20, y : 30 }
    }
    inside(two[0:3], 22, 22)
    inside(two[3:6], 22, 22)
}
```

<!-- run windows docs/book/code/c/two-triangles.oro -->
```
0
1
```

`two[3:6]` is the address of the fourth point, three points long, and `n <= len(corners)` is asked of
the part.

**Which points are inside** is less plain than a triangle makes it look, which is what the third
argument is for. Draw a five-pointed star without lifting the pen, and ask about its centre:

<!-- file docs/book/code/c/star.oro -->
```oro
use region
use win/print

fn centre(corners, mode) () {
    case region.polygon(corners, len(corners), mode) {
        'some(r) -> {
            print.print_int(region.holds(r, 0, 0))
            ignore(region.close(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}

export fn main() {
    // a five-pointed star, drawn without lifting the pen
    star = array {
        record { x : 0, y : -100 }, record { x : 59, y : 81 }, record { x : -95, y : -31 },
        record { x : 95, y : -31 }, record { x : -59, y : 81 }
    }
    centre(star, 1)   // ALTERNATE
    centre(star, 2)   // WINDING
}
```

<!-- run windows docs/book/code/c/star.oro -->
```
0
1
```

The same five corners, and the centre is outside one region and inside the other. Mode 1 counts
crossings: a line from the centre outward crosses the outline twice, an even number, so the centre
is out. Mode 2 counts turns: the outline goes twice round the centre, which is not zero, so it is in.
The points of the star are in under both.

**With the target's own declarations** the triangle needs no folder, and there is no count to give:

<!-- file docs/book/code/c/own-region.oro -->
```oro
use windows/wingdi
use windows/windowsx
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case wingdi.CreatePolygonRgn(corners, 1) {
        'some(r) -> {
            print.print_int(wingdi.PtInRegion(r, 2, 2))
            print.print_int(wingdi.PtInRegion(r, 8, 8))
            ignore(windowsx.DeleteRgn(r))
        }
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- run windows docs/book/code/c/own-region.oro -->
```
1
0
```

The count C is handed is `len(corners)`, by the line shown at the start. `windowsx.DeleteRgn` is the
SDK's own name for `DeleteObject` of a region, from its header `windowsx.h`. And it is asked for, by
the line's `r ↦ _`. Leave it out:

<!-- file docs/book/code/c/no-region-kept.oro -->
```oro
use windows/wingdi
use windows/windowsx
use win/print

export fn main() {
    corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
    case wingdi.CreatePolygonRgn(corners, 1) {
        'some(r) -> ignore(print.print_int(wingdi.PtInRegion(r, 2, 2)))
        'none -> ignore(print.print_str("no region"))
    }
}
```

<!-- build windows docs/book/code/c/no-region-kept.oro -->
```
oro: main: what `windows/wingdi`.CreatePolygonRgn gives is not given up on every path: region.close or `windows/windowsx`.DeleteRgn or `windows/wingdi`.DeleteObject or `windows/winuser`.GetDCEx or `windows/winuser`.SetWindowRgn takes it, `where p ↦ _` (ADR 0261)
```

A region is one of the objects Windows draws with, and so are a pen, a brush, a font, a bitmap and a
palette. A program that makes one owes its `DeleteObject`, on every path and once. C builds the
program that forgets, and one that forgets at each repaint stops drawing after some hours, when
Windows, which allows a process ten thousand of them, gives it no more.

**A table of floats** goes the same way, and brings the section before with it. Direct2D, the
drawing library of Windows since Windows 7, keeps a move of the plane, a turn, a stretch or a slide,
as six floats. C declares the six as a struct, `D2D1_MATRIX_3X2_F`; six fields of one type have no
gaps between them, so they are also a table of six. Two of the library's helpers need no window. One
answers whether a move can be undone, and one makes a turn:

<!-- file docs/book/code/c/d2d/windows.oro -->
```oro
provides windows d2d {
    use llvm
    use windows/minwindef
    pub set Point = record { x ∈ llvm.float, y ∈ llvm.float }
    repr Point c(x, y)
    pub fn invertible(m ∈ Array(llvm.float)) (r ∈ minwindef.BOOL) where len(m) == 6 ensure m' == m && m' ↦ _ { host expr call D2D1IsMatrixInvertible(m) stdcall lib "d2d1" }
    pub fn rotation(angle ∈ llvm.float, centre ∈ Point, m ∈ Array(llvm.float) inout) () where len(m) == 6 { host stmt call D2D1MakeRotateMatrix(angle, centre, m) stdcall lib "d2d1" }
}
```

The elements are `llvm.float`, the host's float. Going in, a number that is a float is given as it
is, and whole numbers are floats. But *where* the whole numbers are matters:

<!-- file docs/book/code/c/no-whole.oro -->
```oro
use d2d
use win/print

export fn main() {
    var m := array { 0 : _ ∈ 0..5 }
    m[0] := 1
    m[3] := 1
    ignore(print.print_int(d2d.invertible(m)))
}
```

<!-- build windows docs/book/code/c/no-whole.oro -->
```
oro: main, line 8: in argument 1 of d2d.invertible: m is Array(Int), but Array(llvm.float) is required here: it is held as whole numbers, which is what the program stores in it or compares it with, and a table of them as the host's floats is `array { round(num.F32, m[i]) : i ∈ 0..len(m) - 1 }`
```

A `var` is storage ([chapter 18](state.md)), and its six integers are already there, at an integer's width. To
hand C floats, another table would have to be made, and the language makes no table the program did
not write. A table that is *written*, entry by entry or by a rule, is still a function ([chapter 14](tables.md)),
and its values are taken for the floats they are:

<!-- file docs/book/code/c/invertible.oro -->
```oro
use d2d
use win/print

export fn main() {
    print.print_int(d2d.invertible(array { 1, 0, 0, 1, 0, 0 }))
    print.print_int(d2d.invertible(array { 1, 2, 2, 4, 0, 0 }))
    print.print_int(d2d.invertible(array { 0.5, 0, 0, 0.25, 30, 40 }))
}
```

<!-- run windows docs/book/code/c/invertible.oro -->
```
1
0
1
```

The first moves nothing, and can be undone. The second sends every point onto one line (1 × 4 − 2 ×
2 is 0), and no move brings a line back to a plane. The third halves, quarters and slides. A half
and a quarter are floats. A tenth is not, as it was not at `sqrtf`:

<!-- file docs/book/code/c/no-tenth.oro -->
```oro
use d2d
use win/print

export fn main() {
    ignore(print.print_int(d2d.invertible(array { 0.1, 0, 0, 1, 0, 0 })))
}
```

<!-- build windows docs/book/code/c/no-tenth.oro -->
```
oro: main, line 5: 0.1 is not a double, and a numeral is exact (ADR 0086): no representation holds it at a double; round it, `round(F64, 0.1)`, or `round(num.F32, 0.1)` in a table given where the host reads llvm.float
```

The second of the two is this table's, and the program says which float it means:

<!-- file docs/book/code/c/tenth.oro -->
```oro
use d2d
use num
use win/print

export fn main() {
    ignore(print.print_int(d2d.invertible(array { round(num.F32, 0.1), 0, 0, 1, 0, 0 })))
}
```

<!-- run windows docs/book/code/c/tenth.oro -->
```
1
```

**What C writes** is the other direction, and the reason the set is the host's. `rotation` takes
its table `inout`, [chapter 18](state.md)'s mode, and C fills it. The first thing a program would do with it then
is read an entry:

<!-- file docs/book/code/c/no-read.oro -->
```oro
use d2d
use double
use io

export fn main() {
    var m := array { 0 : _ ∈ 0..5 }
    d2d.rotation(90, record { x : 0, y : 0 }, m)
    io.print_line(double.decimal(m[1]))
}
```

<!-- build windows docs/book/code/c/no-read.oro -->
```
oro: main, line 8: double.decimal's x: m[1] is the host's llvm.float, which may be NaN or an infinity and is no number until it is read as one: `num.of_double` of the entry, or `num.numbers` of the whole table, each an Option (ADR 0322)
```

From the call on, `m` is a table of C's floats, whatever it held first, and C's floats may be no
numbers. Each is read as the section before read one, `num.of_double(m[1])`, or the whole table at
once by `num.numbers(S, t)`, which answers `'some(t)`, a table of numbers of S with nothing left to
ask, or `'none` where one of them is no number:

<!-- file docs/book/code/c/turn.oro -->
```oro
use d2d
use double
use io
use num

fn show(m) () {
    case num.numbers(num.F32, m) {
        'some(t) -> loop i = 0, s = "" {
            i < len(t) -> again(i + 1, s ++ " " ++ double.decimal(t[i]))
            else -> io.print_line(s)
        }
        'none -> io.print_line(" one of them is no number")
    }
}

export fn main() {
    var m := array { 0 : _ ∈ 0..5 }
    d2d.rotation(90, record { x : 0, y : 0 }, m)
    show(m)
    d2d.rotation(90, record { x : 10, y : 0 }, m)
    show(m)
    d2d.rotation(180, record { x : 2^127, y : 0 }, m)
    show(m)
}
```

<!-- run windows docs/book/code/c/turn.oro -->
```
 0 1 -1 0 0 0
 0 1 -1 0 10 -10
 one of them is no number
```

The first line is a quarter turn: 0, 1, −1, 0, and nothing to slide. The second is the same turn
about the point (10, 0), which is a turn and a slide of (10, −10). The third is a half turn about a
point 2¹²⁷ to the right. Its slide would be 2¹²⁸, which is past every float, and what C wrote there
is no number. C would have gone on drawing with it.

**A table of structs that C writes** goes as the floats did. A device context keeps an origin, the
place on the device where its point (0, 0) lands, and `LPtoDP` says where a list of points lands by
writing over them. Its line in the target:

<!-- part targets/win32/wingdi.oro -->
```oro
    pub fn LPtoDP(hdc ∈ windef.HDC, lppt ∈ Array(windef.POINT) inout) (r ∈ minwindef.BOOL) where len(lppt) <= 2^31-1 ensure hdc' ↦ _ { host expr call LPtoDP(hdc, lppt, len(lppt)) stdcall lib "gdi32" }
```

`lppt ∈ Array(windef.POINT) inout` is C's `POINT *` that is written through. The table is lent for
the call and is the program's again after it, changed. So it has to be one that can change, a `var`,
and a table that is a value is refused:

<!-- file docs/book/code/c/no-lent-table.oro -->
```oro
use windows/wingdi
use win/print

export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(dc) -> {
            (was, ok) = wingdi.SetViewportOrgEx(dc, 100, 50)
            corners = array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
            ignore(wingdi.LPtoDP(dc, corners))
            ignore(print.print_int(corners[1].x))
            ignore(print.print_int(corners[2].y))
            ignore(wingdi.DeleteDC(dc))
        }
        'none -> ignore(print.print_str("no context"))
    }
}
```

<!-- build windows docs/book/code/c/no-lent-table.oro -->
```
oro: main, line 9: argument 2 of `windows/wingdi`.LPtoDP is a buffer it is lent, and takes a `var`; a table is none
```

With `var`:

<!-- file docs/book/code/c/moved.oro -->
```oro
use windows/wingdi
use win/print

export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(dc) -> {
            (was, ok) = wingdi.SetViewportOrgEx(dc, 100, 50)
            var corners := array { record { x : 0, y : 0 }, record { x : 10, y : 0 }, record { x : 0, y : 10 } }
            ignore(wingdi.LPtoDP(dc, corners))
            ignore(print.print_int(corners[1].x))
            ignore(print.print_int(corners[2].y))
            ignore(wingdi.DeleteDC(dc))
        }
        'none -> ignore(print.print_str("no context"))
    }
}
```

<!-- run windows docs/book/code/c/moved.oro -->
```
110
60
```

The context here is one that nobody sees: `CreateCompatibleDC`, given no context to be like, makes
one in memory that is like the screen's. Its origin is moved to (100, 50), and the three corners come back moved by
as much. For the call the table was laid out as three `POINT`s side by side, as C has them, and after
it each was read back into its record. `SetViewportOrgEx` answers the origin that was, a struct C
answers, which this program does not read.

The last line is owed. What `CreateCompatibleDC` gives is a `wingdi.MADEDC`, a context the program
made, drawn on as any `HDC` and ended by `DeleteDC`. Leave that line out and the program is refused
in the words the region's was, *what `windows/wingdi`.CreateCompatibleDC gives is not given up on
every path*; write it twice and it is refused as *given up again*.

## What to remember

- **A table of a C type's elements is C's array of them**: integers of C's widths, floats, doubles,
  and records whose fields are of one C type, `Array(POINT)`. Whole numbers written in a table are
  floats where C wants floats; a table C fills is of C's floats, read whole by `num.numbers(S, t)`.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#calling-c).

Next: [chapter 78](windows-calls.md), Functions Windows calls.
