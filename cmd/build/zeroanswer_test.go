package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// zeroAnswered answers a table on some calls and 'none on the others, by a function that is called.
const zeroAnswered = `use io
use time


fn squares(n ∈ 0..1000, most ∈ 0..1000) (Option(Array(0..2^40))) {
    var t := array { 0 : _ ∈ 0..1000 }
    m = loop i = 0, k = 0 invariant 0 <= k && k <= i {
        i >= n -> k
        else -> { t[k] := i * i; again(i + 1, if i % 3 == 0 { k + 1 } else { k }) }
    }
    if m > most { 'none } else { 'some(array { t[j] : j ∈ 0..m - 1 }) }
}

export fn main() {
    z = if time.unix() < 0 { 1 } else { 0 }
    s = loop i = 0, s = 0 invariant 0 <= i && 0 <= s && s <= i * 1000 {
        i >= 300 -> s
        else -> {
            case squares(i + z, 50 + z) {
                'some(a) -> again(i + 1, s + len(a))
                'none -> again(i + 1, s + 1000)
            }
        }
    }
    io.print_line(decimal(s))
}
`

// A SLOT NO TAG SELECTS IS NOBODY'S (ir/share.go, shared). A function that answers 'none answers beside the tag the zero table, which lies in the program's image, and its caller gave it back to the heap as a table made there:
// `next/rules` asked of more facts than it had room for broke the heap of a Windows program, 0xc0000374. It is given back by the release that asks whose it is, as a literal is.
func TestAnAnsweredZeroIsNobodys(t *testing.T) {
	closing(t)
	answersOn(t, zeroAnswered, "152825", "go", "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantZeroGivenBack = false }()
	was := eval.Bodies.Opened.Get()
	answersOn(t, zeroAnswered, "152825", "windows")
	sound := eval.Bodies.Opened.Get() - was
	ir.PlantZeroGivenBack = true
	if answersOn(t, zeroAnswered, "152825", "windows"); eval.Bodies.Opened.Get()-was <= 2*sound {
		t.Error("the zero given back as made is refused by nobody, and W11 is to refuse the bodies apart, which are then opened in their callers")
	}
}

// A FUNCTION THAT HANDS ON WHAT ANOTHER ANSWERED did not make it where the other did not: what may be the zero is so two calls away and more. It said that it had made what came from a call, so the image was given to the heap, and `win/tasks`
// stopped at the first process that has no owner (zerohanded-2027-01-02).
func TestAnAnsweredZeroIsNobodysTwoCallsAway(t *testing.T) {
	closing(t)
	program := strings.Replace(zeroAnswered, "case squares(", "case asked(", 1)
	program = strings.Replace(program, "export fn main()", `fn told(n ∈ 0..1000, most ∈ 0..1000) (Option(Array(0..2^40))) {
    if n % 100 == 50 { io.print_line("") } else { () }
    squares(n, most)
}

fn asked(n ∈ 0..1000, most ∈ 0..1000) (Option(Array(0..2^40))) {
    if n % 100 == 50 { io.print_line("") } else { () }
    told(n, most)
}

export fn main()`, 1)
	answersOn(t, program, "152825", "go", "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	ir.PlantZeroHandedOnIsMade = true
	defer func() { ir.PlantZeroHandedOnIsMade = false }()
	if got, err := runOnMayFail(t, program, "windows"); err == nil && strings.Contains(got, "152825") {
		t.Error("PlantZeroHandedOnIsMade: the image is given to the heap, and the program answers as before")
	}
}

// inArms answers in each of its functions' arms what is made there or is nobody's: a literal, a constant table, the zero of a slot no tag selects.
const inArms = `use io
use result
use time
use windows/heapapi
use windows/psapi
use windows/processthreadsapi
fn has() { (c, ok) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess()); if ok != 0 { c.PrivateUsage / 1024 } else { 0 } }
fn grown(n ∈ 0..1000) (String) { loop i = 0, s = "" { i >= n -> s; else -> again(i + 1, s ++ "ab") } }
fn f0(n ∈ 0..100) (Option(String)) { if n % 3 == 0 { 'none } else { 'some(grown(n)) } }
fn many0(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = case f0(z + i % 90) { 'some(s) -> len(utf8_encode(s)); 'none -> 1 }; again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
fn f1(n ∈ 0..100) (String) { if n % 3 == 0 { "none" } else { grown(n) } }
fn many1(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = len(utf8_encode(f1(z + i % 90))); again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
fn f2(n ∈ 0..100) ((String, String)) { if n % 3 == 0 { ("", grown(n + 1)) } else { (grown(n), "b") } }
fn many2(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = { (s, t) = f2(z + i % 90); len(utf8_encode(s)) + len(utf8_encode(t)) }; again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
fn f3(n ∈ 0..100) (Option(Array(0..2^40))) { if n % 3 == 0 { 'none } else { 'some(array { k * n : k ∈ 0..n }) } }
fn many3(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = case f3(z + i % 90) { 'some(t) -> t[0] + len(t); 'none -> 1 }; again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
fn f4(n ∈ 0..100) (Array(0..2^40)) { if n % 3 == 0 { array { 1, 2, 3 } } else { array { k * n : k ∈ 0..n } } }
fn many4(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = len(f4(z + i % 90)); again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
fn f5(n ∈ 0..100) (result.Result(Array(0..2^40), String)) { if n % 3 == 0 { result.'err(grown(n)) } else if n % 3 == 1 { result.'err("bad") } else { result.'ok(array { k * n : k ∈ 0..n }) } }
fn many5(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = case f5(z + i % 90) { result.'ok(t) -> len(t); result.'err(s) -> len(utf8_encode(s)) }; again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
fn f6(n ∈ 0..100) ((Bool, Array(0..2^40), Option(String))) { if n % 3 == 0 { (true, array { k : k ∈ 0..n }, 'none) } else { (false, array { 7 }, 'some(grown(n))) } }
fn many6(times ∈ 0..1000000, z ∈ 0..1) (Int) { loop i = 0, k = 0 { i >= times -> k; else -> { d = { (b, t, o) = f6(z + i % 90); len(t) + (case o { 'some(s) -> len(utf8_encode(s)); 'none -> 1 }) }; again(i + 1, if d > 0 && k < 2^40 { k + 1 } else { k }) } } }
export fn main() {
    z = if time.unix() < 0 { 1 } else { 0 }
    ignore(many0(1000, z))
    b0 = has()
    k0 = many0(30000, z)
    a0 = has()
    io.print_line(decimal(k0) ++ (if a0 - b0 > 1500 { " kept" } else { "" }))
    ignore(many1(1000, z))
    b1 = has()
    k1 = many1(30000, z)
    a1 = has()
    io.print_line(decimal(k1) ++ (if a1 - b1 > 1500 { " kept" } else { "" }))
    ignore(many2(1000, z))
    b2 = has()
    k2 = many2(30000, z)
    a2 = has()
    io.print_line(decimal(k2) ++ (if a2 - b2 > 1500 { " kept" } else { "" }))
    ignore(many3(1000, z))
    b3 = has()
    k3 = many3(30000, z)
    a3 = has()
    io.print_line(decimal(k3) ++ (if a3 - b3 > 1500 { " kept" } else { "" }))
    ignore(many4(1000, z))
    b4 = has()
    k4 = many4(30000, z)
    a4 = has()
    io.print_line(decimal(k4) ++ (if a4 - b4 > 1500 { " kept" } else { "" }))
    ignore(many5(1000, z))
    b5 = has()
    k5 = many5(30000, z)
    a5 = has()
    io.print_line(decimal(k5) ++ (if a5 - b5 > 1500 { " kept" } else { "" }))
    ignore(many6(1000, z))
    b6 = has()
    k6 = many6(30000, z)
    a6 = has()
    io.print_line(decimal(k6) ++ (if a6 - b6 > 1500 { " kept" } else { "" }))
    io.print_line(if heapapi.HeapValidate(heapapi.GetProcessHeap(), 0, 'none) != 0 { "whole" } else { "broken" })
}
`

// WHAT AN ARM ANSWERS IS ITS CALLER'S TO GIVE BACK, and what is nobody's in another arm is no reason to keep it: a million texts in an Option's payload stayed until the program ended, 185 MB (closedwin-2026-12-27). Each function is
// called thirty thousand times, and what the process holds is read before and after.
func TestATextAnsweredInAnArmIsGivenBack(t *testing.T) {
	closing(t)
	const want = "30000 30000 30000 30000 30000 29666 30000 whole"
	answersOn(t, inArms, want, "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	ir.PlantAnsweredLiteralKept = true
	defer func() { ir.PlantAnsweredLiteralKept = false }()
	if got, _ := answeredOn(t, inArms, want, "windows"); !strings.Contains(got, "kept") {
		t.Errorf("PlantAnsweredLiteralKept: the texts are given back all the same: %.200s", got)
	}
}
