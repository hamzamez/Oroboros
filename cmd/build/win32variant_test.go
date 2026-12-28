//go:build windows

package build

import (
	"fmt"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A VARIANT OWNS WHAT ITS VALUE OWNS, AND A SAFEARRAY ITS ELEMENTS (winvar-2026-12-28). One program, a sheet of cells of any kind, held to Go's own arithmetic; what a program may not write, each with its reason; and what is given back.

// written is a number of hundredths as Windows writes a decimal: no zeros at its end, and no mark where nothing follows it.
func hundredths(n int64, point string) string {
	s := new(big.Rat).SetFrac64(n, 100).FloatString(2)
	return strings.Replace(strings.TrimRight(strings.TrimRight(s, "0"), "."), ".", point, 1)
}

// EACH CELL IS WHAT ITS COUNTRY'S WRITING MAKES OF IT, and its column's sum and greatest are Go's: over sheets that Go draws, of one to four columns, the last row ragged, each cell a number, a date, a truth, a text, or nothing.
func TestASheetHoldsWhatEachCellIs(t *testing.T) {
	program := forBoth(t, "sheet")
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for _, c := range []country{countries[0], countries[2]} { // en-US and fr-FR
		for range 6 {
			cols, cells := 1+r.Intn(4), 0
			rows := 1 + r.Intn(8)
			cells = cols*rows - r.Intn(cols)
			args, shown := []string{c.name, strconv.Itoa(cols)}, make([]string, cols*rows)
			sum, any := make([]int64, cols), make([]bool, cols)
			kind, most, great := make([]string, cols), make([]string, cols), make([]int64, cols)
			for i := range cells {
				k, k0 := i%cols, r.Intn(5)
				if i < cols { // what is greatest is asked of the first one's kind, and two truths or two nothings are not told apart by it
					k0 = r.Intn(3)
				}
				said, is, weight := "", "", int64(0)
				switch k0 {
				case 0:
					n := r.Int63n(2000000) - 1000000
					said, is, weight = hundredths(n, c.point), "number", n
					sum[k], any[k] = sum[k]+n, true
				case 1:
					d := time.Date(1950+r.Intn(70), 1, 1+r.Intn(365), 0, 0, 0, 0, time.UTC)
					said, is, weight = d.Format(c.date), "date", d.Unix()
				case 2:
					is = "text" // letters whose order is the same in both
					for range 4 {
						l := r.Intn(4)
						said, weight = said+string("bfgk"[l]), 4*weight+int64(l)
					}
				case 3:
					said, is = []string{"True", "False"}[r.Intn(2)], "truth"
				}
				args, shown[i] = append(args, said), said
				if i < cols || is == kind[k] && weight > great[k] {
					kind[k], most[k], great[k] = is, said, weight
				}
			}
			want := ""
			for i := range rows {
				want += " | " + strings.Join(shown[i*cols:(i+1)*cols], " | ") + "\n"
			}
			sums := make([]string, cols)
			for k := range sums {
				if any[k] {
					sums[k] = hundredths(sum[k], c.point)
				}
			}
			want += "sum | " + strings.Join(sums, " | ") + "\nmost | " + strings.Join(most, " | ") + "\n"
			program.says(t, want, args...)
		}
	}
	program.says(t, " | thé | 2,5\n | è | True\nsum |  | 2,5\nmost | thé | 2,5\n", "fr-FR", "2", "thé", "2,5", "è", "true")
	for _, target := range bothWindows {
		for _, bad := range [][]string{{}, {"en-US"}, {"nowhere at all", "2", "a"}, {"en-US", "0", "a"}, {"en-US", "two", "a"}} {
			if out, status := ranThirteen(t, "", program[target], bad...); status != 2 {
				t.Errorf("%s: of %q status %d\n%s", target, bad, status, out)
			}
		}
	}
	// PLANTED: bstr.from as it was, a unit for each byte of UTF-8, so é is one and a zero after it
	was := exampleOf(t, "windows", "sheet", [3]string{"bstr", "of(w[0 : 2 * stringapiset.units(w)])", "if len(w) % 2 == 0 { of(w[0 : len(w) - 2]) } else { 'none }"})
	if got := was("fr-FR", "1", "thé"); !strings.Contains(got, "thé\x00") {
		t.Errorf("planted, a text as long as its bytes: %q", got)
	}
}

const uses = `use double
use num
use os
use win/print
use windows/bstr
use windows/oaidl
use windows/oleauto
use windows/safearray
use windows/stringapiset
use windows/variant
`

const arrayTold = uses + `
fn say(s) { ignore(print.print_str(s)) }
fn text(b ∈ Option(bstr.Text)) (String) { case b { 'some(b) -> bstr.read(b); 'none -> "none" } }
fn cell(c, r) { record { first : c, second : r } }
export fn main() {
    n = len(os.Args())
    // two by three of 32-bit numbers, each put where its two indices say: the first index moves fastest in memory
    case oleauto.SafeArrayCreate_2(variant.INT, record { first : safearray.bound(1 + n, 10), second : safearray.bound(3, 0) }) {
        'none -> say("no array")
        'some(a) -> {
            if oleauto.SafeArrayGetElemsize(a) <= 4 {
                loop i = 0 { i >= 6 -> (); else -> { ignore(oleauto.SafeArrayPutElement_2(a, cell(10 + i % 2, i / 2), array { i + 1, 0, 0, 0 })); again(i + 1) } }
                say("out " ++ decimal(oleauto.SafeArrayPutElement_2(a, cell(12, 0), array { 9, 0, 0, 0 })))
            } else { () }
            (lo, _) = oleauto.SafeArrayGetLBound(a, 1)
            (hi, _) = oleauto.SafeArrayGetUBound(a, 1)
            (vt, _) = oleauto.SafeArrayGetVartype(a)
            say(decimal(lo) ++ ".." ++ decimal(hi) ++ " of " ++ decimal(vt) ++ ", " ++ decimal(oleauto.SafeArrayGetDim(a)) ++ " dimensions")
            (k, _) = oleauto.SafeArrayAccessData(a)
            case k {
                'none -> say("not lent")
                'some(k) -> {
                    m = safearray.size(a, k)
                    if m <= 1000 {
                        var d := array { 0 : _ ∈ 0..m-1 }
                        safearray.read(k, d, m)
                        say(loop i = 0, s = decimal(m) ++ ":" { i >= m -> s; else -> again(i + 4, s ++ " " ++ decimal(d[i])) })
                    } else { () }
                    say("lent, redim " ++ decimal(oleauto.SafeArrayRedim(a, safearray.bound(1, 0))))
                    ignore(oleauto.SafeArrayUnaccessData(a, k))
                }
            }
            say("redim " ++ decimal(oleauto.SafeArrayRedim(a, safearray.bound(5, 0))))
            (last, _) = oleauto.SafeArrayGetUBound(a, 2)
            say("to " ++ decimal(last))
            (l, _) = oleauto.SafeArrayLock(a)
            case l { 'none -> (); 'some(l) -> { say("locked, redim " ++ decimal(oleauto.SafeArrayRedim(a, safearray.bound(1, 0)))); ignore(oleauto.SafeArrayUnlock(a, l)) } }
            (d, p, _) = oleauto.SafeArrayAddRef(a)
            v = variant.of_array(a, variant.INT)
            say("in a variant " ++ decimal(v.vt) ++ ", cleared " ++ decimal(oleauto.VariantClear(v)))
            case d { 'some(d) -> oleauto.SafeArrayReleaseData(d); 'none -> say("no data") }
            case p { 'some(p) -> oleauto.SafeArrayReleaseDescriptor(p); 'none -> say("no pin") }
        }
    }
    // a format read once, and what it makes of a number; and the same format read at each call
    f = stringapiset.wide("0.00;(0.00)")
    var t := array { 0 : _ ∈ 0..254 }
    var at := 0
    v = variant.int(-n)
    if oleauto.VarTokenizeFormatString(f, t, 1, 1, 1033, at) >= 0 { (b, _) = oleauto.VarFormatFromTokens(v, f, t, 0, 1033); say(text(b)) } else { say("no tokens") }
    (b, _) = oleauto.VarFormat(v, f, 1, 1, 0)
    say(text(b))
    // a number and a text together, a text, taken out of its variant
    case bstr.from("7") {
        'none -> ignore(oleauto.VariantClear(v))
        'some(seven) -> {
            s = variant.text(seven)
            (joined, r) = oleauto.VarCat(v, s)
            (sum, _) = oleauto.VarAdd(v, s)
            say(if sum.vt == variant.REAL { case num.of_double(variant.to_real(sum)) { 'some(x) -> double.decimal(x); 'none -> "none" } } else { "vt " ++ decimal(sum.vt) })
            ignore(oleauto.VariantClear(sum))
            ignore(oleauto.VariantClear(s))
            ignore(oleauto.VariantClear(v))
            if joined.vt == variant.TEXT { say(text(variant.taken(joined))) } else { say(decimal(r)); ignore(oleauto.VariantClear(joined)) }
        }
    }
}
`

// AN ARRAY IS WHERE ITS INDICES SAY, by its elements and by its memory; it does not change while it is locked; and one put in a VARIANT ends with it, what was pinned of it kept.
func TestASafeArrayIsWhereItsIndicesSay(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const locked, bad = "-2147352563", "-2147352565" // DISP_E_ARRAYISLOCKED, DISP_E_BADINDEX
	want := "out " + bad + "\n10..11 of 3, 2 dimensions\n24: 1 2 3 4 5 6\nlent, redim " + locked + "\nredim 0\nto 4\nlocked, redim " + locked + "\nin a variant 8195, cleared 0\n(1.00)\n(1.00)\n6\n-17\n"
	for _, target := range bothWindows {
		out, err := ran(t, target, arrayTold, "", "")
		if out = strings.ReplaceAll(out, "\r", ""); err != nil || out != want {
			t.Errorf("%s: %v\n%s\nand not\n%s", target, err, out, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: the two indices the other way round, as the page's words have them
	if got := ranWith(t, changedTargets(t, "safearray", "repr LONG_2 c(first, second)", "repr LONG_2 c(second, first)"), arrayTold); strings.Contains(got, "24: 1 2 3 4 5 6") {
		t.Errorf("planted, the last index first: %s", got)
	}
}

const sheetsMade = `use os
use win/print
use windows/bstr
use windows/oleauto
use windows/processthreadsapi
use windows/psapi
use windows/safearray
use windows/variant
fn has() { (c, ok) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess()); if ok != 0 { c.PrivateUsage / 1024 } else { 0 } }
fn many(times ∈ 0..1000000) {
    loop i = 0 {
        i >= times -> ()
        else -> {
            case oleauto.SafeArrayCreateVector(variant.ANY, 0, 2) {
                'none -> ()
                'some(a) -> case bstr.from("a text of no great length") {
                    'none -> ()
                    'some(b) -> {
                        v = variant.text(b)
                        ignore(oleauto.SafeArrayPutElement_variant(a, record { first : 1, second : 0 }, v))
                        (u, _) = oleauto.SafeArrayGetElement_variant(a, record { first : 1, second : 0 })
                        ignore(oleauto.VariantClear(v))
                        ignore(oleauto.VariantClear(u))
                    }
                }
            }
            again(i + 1)
        }
    }
}
export fn main() {
    one = len(os.Args()) == 1
    many(if one { 1000 } else { 1 })
    before = has()
    many(if one { 100000 } else { 1 })
    ignore(print.print_str(decimal(before) ++ " " ++ decimal(has())))
}
`

// WHAT A VARIANT AND AN ARRAY HOLD IS GIVEN BACK: a hundred thousand arrays, each with a text, and as many texts got out of them, hold no more memory than none. Planted, the sentence that what is got out is the program's taken away, a program that does not end it is accepted, and keeps each.
func TestAVariantAndAnArrayAreGivenBack(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("programs are built and run; -short skips it")
	}
	grew := func(out string) int {
		var before, after int
		if _, err := fmt.Sscan(out, &before, &after); err != nil || before == 0 {
			t.Fatalf("%v: %q", err, out)
		}
		return after - before
	}
	for _, target := range bothWindows {
		out, err := ran(t, target, sheetsMade, "", "")
		if err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
		if kib := grew(out); kib > 4096 {
			t.Errorf("%s: the process holds %d KiB more", target, kib)
		}
	}
	const its = "ensure psa' ↦ _ && pv.held ↦ _ && pv.vt"
	left := strings.Replace(sheetsMade, "                        ignore(oleauto.VariantClear(u))\n", "", 1)
	if kib := grew(ranWith(t, changedTargets(t, "oleauto", its, "ensure psa' ↦ _ && pv.vt"), left)); kib < 4096 {
		t.Errorf("planted, a value got out that is nobody's: the process holds %d KiB more", kib)
	}
	if got := refusedOf(t, "left", left); !strings.Contains(got, "is not given up on every path") {
		t.Errorf("a value got out and not ended: %q", got)
	}
}

// EACH IS USED IN ITS STATE: a VARIANT is ended once, by what its kind says, and an array not while it is locked. Each body is a program's own, the first of a kind the right one, and what is wrong with each other is said.
func TestAVariantAndAnArrayAreUsedInTheirStates(t *testing.T) {
	planted.Beside(t)
	const clear, end = "ignore(oleauto.VariantClear(v))", "ignore(oleauto.SafeArrayDestroy(a))"
	array := func(vt, body string) string {
		return "case oleauto.SafeArrayCreateVector(" + vt + ", 0, 2) { 'none -> (); 'some(a) -> { " + body + " } }"
	}
	lent := func(body string) string {
		return array("3", "(k, _) = oleauto.SafeArrayAccessData(a); case k { 'none -> (); 'some(k) -> { "+body+" } }")
	}
	held := func(body string) string {
		return array("3", "(k, _) = oleauto.SafeArrayLock(a); case k { 'none -> (); 'some(k) -> { "+body+" } }")
	}
	const at = "record { first : 0, second : 0 }"
	const undo, unlock = "ignore(oleauto.SafeArrayUnaccessData(a, k))", "ignore(oleauto.SafeArrayUnlock(a, k))"
	for _, c := range []struct{ what, body, want string }{
		{"a variant ended", "v = variant.int(1); " + clear, ""},
		{"a variant left", "v = variant.int(1); say(decimal(v.vt))", "is not given up on every path"},
		{"a variant ended twice", "v = variant.int(1); " + clear + "; " + clear, "VariantClear, which takes it"},
		{"a variant read after its end", "v = variant.int(1); " + clear + "; (u, _) = oleauto.VarNeg(v); ignore(oleauto.VariantClear(u))", "VariantClear, which takes it"},
		{"a number said to be a text", "v = variant.int(1) with { vt : 8 }; " + clear, "requires 8 == `windows/variant`.kind"},
		{"a number taken for a text", "v = variant.int(1); case variant.taken(v) { 'some(b) -> say(bstr.read(b)); 'none -> () }", "v.vt == 8"},
		{"an array left to the compiler", array("3", "say(decimal(oleauto.SafeArrayGetDim(a)))"), ""},
		{"an array ended by the program", array("3", end), ""},
		{"an array ended twice", array("3", end+"; "+end), "is used after"},
		{"an array in a variant", array("3", "v = variant.of_array(a, 3); "+clear), ""},
		{"an array in a variant and ended too", array("3", "v = variant.of_array(a, 3); "+clear+"; "+end), "is used after"},
		{"an array in a variant of another kind", array("3", "v = variant.of_array(a, 8); "+clear), "vartype"},
		{"memory lent", lent(undo), ""},
		{"memory lent and kept", lent("say(\"x\")"), "gives that up before `windows/oleauto`.SafeArrayUnaccessData"},
		{"an array ended while lent", lent(end + "; " + undo), "is used after"},
		{"memory written after it is given back", lent(undo + "; safearray.write(k, array { 1, 2 }, 2)"), "SafeArrayUnaccessData, which takes it"},
		{"more written than there is", lent("safearray.write(k, array { 1, 2 }, 2); " + undo), "extent(k)"},
		{"an array locked", held(unlock), ""},
		{"an array locked and left so", held("say(\"x\")"), "gives that up before `windows/oleauto`.SafeArrayUnlock"},
		{"an array ended while locked", held(end + "; " + unlock), "is used after"},
		{"another array unlocked", held(array("3", unlock)), "is not known to be the same one"},
		{"a text got of numbers", array("3", "(b, _) = oleauto.SafeArrayGetElement_text(a, "+at+"); case b { 'some(b) -> say(bstr.read(b)); 'none -> () }"), "vartype"},
		{"numbers put as texts", array("8", "if oleauto.SafeArrayGetElemsize(a) <= 4 { ignore(oleauto.SafeArrayPutElement_2(a, "+at+", array { 1, 0, 0, 0 })) } else { () }"), "vartype(psa) != 8"},
		{"numbers put as numbers", array("3", "if oleauto.SafeArrayGetElemsize(a) <= 4 { ignore(oleauto.SafeArrayPutElement_2(a, "+at+", array { 1, 0, 0, 0 })) } else { () }"), ""},
		{"numbers put, of a size unasked", array("3", "ignore(oleauto.SafeArrayPutElement_2(a, "+at+", array { 1, 0, 0, 0 }))"), "elemsize"},
		{"data copied to its kind", array("3", "case oleauto.SafeArrayCreateVector(3, 0, 2) { 'none -> (); 'some(b) -> ignore(oleauto.SafeArrayCopyData(a, b)) }"), ""},
		{"numbers copied to texts", array("3", "case oleauto.SafeArrayCreateVector(8, 0, 2) { 'none -> (); 'some(b) -> ignore(oleauto.SafeArrayCopyData(a, b)) }"), "vartype"},
		{"tokens that nothing read", "f = stringapiset.wide(\"0\"); v = variant.int(1); (b, _) = oleauto.VarFormatFromTokens(v, f, array { 0 : _ ∈ 0..254 }, 0, 0); case b { 'some(b) -> say(bstr.read(b)); 'none -> () }; " + clear, "tokens"},
	} {
		got := refusedOf(t, "states", uses+"fn say(s) { ignore(print.print_str(s)) }\nexport fn main() () { "+c.body+" }\n")
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, and it is to be %q", c.what, got, c.want)
		}
		t.Logf("%s: %s", c.what, strings.Split(got, "\n")[0])
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: the clause that keeps numbers from being taken for the addresses of texts, taken out
	from, to := "where safearray.vartype(psaSource) == safearray.vartype(psaTarget) ensure psaSource'", "ensure psaSource'"
	src := uses + "export fn main() () { " + array("3", "case oleauto.SafeArrayCreateVector(8, 0, 2) { 'none -> (); 'some(b) -> ignore(print.print_str(decimal(oleauto.SafeArrayCopyData(a, b)))) }") + " }\n"
	if got := ranWith(t, changedTargets(t, "oleauto", from, to), src); got != "0" {
		t.Errorf("planted, numbers copied to texts: Windows answers %s", got)
	}
}
