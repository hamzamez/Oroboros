//go:build windows

package build

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// THE FIFTEENTH STAGE (winfifteen-2026-12-27): C's double and float at a call of Windows', of which oleauto.h has the most, and a text it answers, a BSTR, which has an end. Two programs, dates and amounts as a country writes them, each held to Go's own.

// country is how dates and numbers are written in one: Go's layouts of its dates, and its two marks in a number.
type country struct{ name, date, clock, point, comma string }

var countries = []country{
	{"en-US", "1/2/2006", "3:04:05 PM", ".", ","},
	{"de-DE", "02.01.2006", "15:04:05", ",", "."},
	{"fr-FR", "02/01/2006", "15:04:05", ",", "\u202f"},
	{"sv-SE", "2006-01-02", "15:04:05", ",", "\u00a0"},
}

// serial is how many days t's is after the day a DATE counts from.
func serial(t time.Time) int64 {
	zero := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	return (t.Truncate(24*time.Hour).Unix() - zero.Unix()) / 86400
}

// A DATE IS READ BY ITS COUNTRY'S ORDER, and so is a spreadsheet's number: of dates Go draws between 1900 and 9998, the day, the time, the day of the week and of the year and the days from the one before are Go's, and what Windows writes back is what Go wrote.
func TestADateIsReadAsItsCountryWritesIt(t *testing.T) {
	program := forBoth(t, "dated")
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for _, c := range countries {
		args := []string{c.name}
		want := ""
		var before time.Time
		for i := range 40 {
			d := time.Date(1900+r.Intn(8099), 1, 1+r.Intn(365), r.Intn(24), r.Intn(60), 1+r.Intn(59), 0, time.UTC)
			said := d.Format(c.date + " " + c.clock)
			written := said
			if i%2 == 1 {
				part := float64(d.Hour()*3600+d.Minute()*60+d.Second()) / 86400
				said = "#" + strings.Replace(strconv.FormatFloat(float64(serial(d))+part, 'f', -1, 64), ".", c.point, 1)
			}
			args = append(args, said)
			want += fmt.Sprintf("%s: %s %s, day %d | %s", said, d.Format("2006-01-02 15:04:05"), d.Weekday(), d.YearDay(), written)
			if i > 0 {
				if n := serial(d) - serial(before); n < 0 {
					want += fmt.Sprintf(" | %d days back", -n)
				} else {
					want += fmt.Sprintf(" | %d days on", n)
				}
			}
			want += "\n"
			before = d
		}
		program.says(t, want, args...)
	}
	for _, target := range bothWindows { // the same text in two countries, and what is no date
		for place, day := range map[string]string{"en-US": "2026-03-04", "fr-FR": "2026-04-03"} {
			if got := program.run(t, target, place, "3/4/2026"); !strings.HasPrefix(got, "3/4/2026: "+day+" 00:00:00 ") {
				t.Errorf("%s, %s: %s", target, place, got)
			}
		}
		if out, status := ranThirteen(t, "", program[target], "en-US", "2/30/2026", "soon", "#1e300", "#", "2/28/2026"); status != 1 || strings.Count(out, ": no date there\n") != 4 || !strings.Contains(out, "\n2/28/2026: 2026-02-28 ") {
			t.Errorf("%s: status %d\n%s", target, status, out)
		}
		if out, status := ranThirteen(t, "", program[target], "en-US"); status != 2 {
			t.Errorf("%s: status %d\n%s", target, status, out)
		}
	}
}

// grouped writes n hundredths as a country does.
func (c country) grouped(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := strconv.FormatInt(n/100, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + c.comma + s[i:]
	}
	return sign + s + c.point + fmt.Sprintf("%02d", n%100)
}

// AMOUNTS ARE ADDED TO THE LAST PLACE: the sum of a column of hundredths, written with a country's marks, is the sum of Go's integers, and a double's is not.
func TestAmountsAreAddedExactly(t *testing.T) {
	program := forBoth(t, "amounts")
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for _, c := range countries {
		args := []string{c.name}
		sum := int64(0)
		for range 60 {
			n := r.Int63n(2e14) - 1e14
			sum += n
			args = append(args, c.grouped(n))
		}
		want := new(big.Rat).SetFrac64(sum, 100)
		for _, target := range bothWindows {
			out, status := ranThirteen(t, "", program[target], args...)
			if status != 0 || strings.Count(out, "\n") != 61 {
				t.Fatalf("%s, %s: status %d\n%s", target, c.name, status, out)
			}
			last := strings.TrimSpace(out[strings.LastIndex(out, "| ")+2:])
			if got, ok := new(big.Rat).SetString(last); !ok || got.Cmp(want) != 0 {
				t.Errorf("%s, %s: the sum is %q, and it is %s", target, c.name, last, want.FloatString(2))
			}
		}
	}
	const most = "79228162514264337593543950335" // 2^96 - 1
	for _, target := range bothWindows {
		if out, status := ranThirteen(t, "", program[target], "en-US", most, "1", "a lot"); status != 1 || !strings.Contains(out, "1: the sum is too large with this\n") || !strings.Contains(out, "a lot: no amount there\n") || !strings.HasSuffix(out, "| "+most+"\n") {
			t.Errorf("%s: status %d\n%s", target, status, out)
		}
	}
	program.says(t, "1000.1 | 100 %\n-0.1 | 0 %\nsum 1000 | mean 500 | 1000\n", "en-US", "$1,000.10", "(0.10)")
}

const callsWithDoubles = `use double
use num
use os
use win/print
use windows/d2d1_1
use windows/oleauto
use windows/wingdi
set F32 = float(2, 24, -126, 127)
fn show(x) (String) { case num.of_double(x) { 'some(y) -> double.decimal(y); 'none -> "none" } }
fn told(x, r) (String) { if r < 0 { "failed" } else { show(x) } }
export fn main() {
    n = len(os.Args())
    (p, r1) = oleauto.VarR8Pow(round(F64, n + 0.25), 10)
    (q, r2) = oleauto.VarR8Round(round(F64, n ÷ 7), 3)
    (f, r3) = oleauto.VarR4FromR8(round(F64, n ÷ 10))
    (g, r4) = oleauto.VarR8FromR4(f)
    (c, r5) = oleauto.VarR8FromCy(12345 * n)
    (big, _) = oleauto.VarR8Pow(round(F64, 10 * n), 300)
    (_, r6) = oleauto.VarR4FromR8(big)
    ignore(print.print_str(told(p, r1) ++ " " ++ told(q, r2) ++ " " ++ told(g, r4) ++ " " ++ told(c, r5) ++ " " ++ (if r3 < 0 { "failed" } else { "well" }) ++ " " ++ told(0, r6)))
    ignore(print.print_str(decimal(oleauto.VarR4CmpR8(round(F32, n ÷ 2), 0.5)) ++ decimal(oleauto.VarR4CmpR8(round(F32, n ÷ 2), 7)) ++ decimal(oleauto.VarR4CmpR8(round(F32, n ÷ 2), 0.25))))
    (s, k) = d2d1_1.D2D1SinCos(round(F32, n ÷ 4))
    ignore(print.print_str(show(d2d1_1.D2D1Vec3Length(round(F32, 2 * n), 3, 6)) ++ " " ++ show(d2d1_1.D2D1Tan(round(F32, n ÷ 4))) ++ " " ++ show(s) ++ " " ++ show(k)))
    (m, ok) = wingdi.CombineTransform(record { eM11 : round(F32, 2 * n), eM12 : 3, eM21 : 5, eM22 : 7, eDx : 11, eDy : 13 }, record { eM11 : 17, eM12 : 19, eM21 : 23, eM22 : 29, eDx : 31, eDy : 0.5 })
    ignore(print.print_str(if ok == 0 { "failed" } else { show(m.eM11) ++ " " ++ show(m.eM12) ++ " " ++ show(m.eM21) ++ " " ++ show(m.eM22) ++ " " ++ show(m.eDx) ++ " " ++ show(m.eDy) }))
}
`

// A DOUBLE AND A FLOAT CROSS A CALL OF WINDOWS' AS THEY ARE: given, answered in a register, left at an address and inside a record, on both triples, where a register is another. Each answer is Go's of the same operation, to a float's last places where the host
// has its own sine.
func TestWindowsTakesAndAnswersADouble(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	for _, target := range bothWindows {
		out, err := ran(t, target, callsWithDoubles, "", "")
		if err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
		l := strings.Split(strings.TrimSpace(strings.ReplaceAll(out, "\r", "")), "\n")
		if len(l) != 4 {
			t.Fatalf("%s: %s", target, out)
		}
		// n is 1, the program's own name; 1.25^10 is a double, and 0.1 as a float is the double beside it
		if want := "9.313225746154785 0.143 " + strconv.FormatFloat(float64(float32(0.1)), 'g', -1, 64) + " 1.2345 well failed"; l[0] != want {
			t.Errorf("%s: %q, and not %q", target, l[0], want)
		}
		if l[1] != "102" { // VARCMP_EQ, VARCMP_LT, VARCMP_GT
			t.Errorf("%s: 1/2 beside 0.5, 7 and 0.25: %s", target, l[1])
		}
		var got [4]float64
		if _, err := fmt.Sscan(l[2], &got[0], &got[1], &got[2], &got[3]); err != nil {
			t.Fatalf("%s: %q: %v", target, l[2], err)
		}
		for i, want := range [4]float64{7, math.Tan(0.25), math.Sin(0.25), math.Cos(0.25)} {
			if math.Abs(got[i]-want) > 1e-6 {
				t.Errorf("%s: the %dth is %v, and not %v", target, i+1, got[i], want)
			}
		}
		if want := "103 125 246 298 517 586.5"; l[3] != want { // the first and then the second: rows times columns
			t.Errorf("%s: %q, and not %q", target, l[3], want)
		}
	}
}

const textsAgain = `use os
use win/print
use windows/bstr
use windows/oleauto
use windows/processthreadsapi
use windows/psapi
fn has() { (c, ok) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess()); if ok != 0 { c.PrivateUsage / 1024 } else { 0 } }
fn many(times ∈ 0..1000000) {
    loop i = 0, k = 0 {
        i >= times -> k
        else -> {
            (t, r) = oleauto.VarBstrFromR8(round(F64, i), 1033, 0)
            again(i + 1, if r < 0 { k } else { case t { 'some(b) -> if k < 2^40 { k + bstr.size(b) } else { k }; 'none -> k } })
        }
    }
}
export fn main() {
    one = len(os.Args()) == 1
    ignore(many(if one { 1000 } else { 1 }))
    before = has()
    k = many(if one { 500000 } else { 1 })
    ignore(print.print_str(decimal(k) ++ " " ++ decimal(before) ++ " " ++ decimal(has())))
}
`

// A TEXT OF COM'S THAT A CALL LEAVES IS GIVEN BACK, and the program says nothing: half a million of them hold no more memory than one. Planted, the sentence that it is the program's taken away, each is kept, as each was before this stage. Ended by hand it is ended once,
// by SysFreeString and by no other's end, and not used after.
func TestATextOfAutomationsIsGivenBack(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("programs are built and run; -short skips it")
	}
	units := 0 // two bytes a digit
	for i := range 500000 {
		units += 2 * len(strconv.Itoa(i))
	}
	grew := func(out string) (k, kib int) {
		var before, after int
		if _, err := fmt.Sscan(out, &k, &before, &after); err != nil {
			t.Fatalf("%v: %q", err, out)
		}
		return k, after - before
	}
	for _, target := range bothWindows {
		out, err := ran(t, target, textsAgain, "", "")
		if err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
		if k, kib := grew(out); k != units || kib > 4096 {
			t.Errorf("%s: %d bytes of text, and there are %d; the process holds %d KiB more", target, k, units, kib)
		}
	}
	const free = "oleauto.SysFreeString(b)"
	for _, c := range []struct{ what, body, want string }{
		{"left to the compiler", "ignore(print.print_str(bstr.read(b)))", ""},
		{"ended by the program", "ignore(print.print_str(bstr.read(b))); " + free, ""},
		{"ended twice", free + "; " + free, "SysFreeString takes it, and it is used after"},
		{"read after its end", free + "; ignore(print.print_str(bstr.read(b)))", "SysFreeString takes it, and it is used after"},
		{"given to CloseHandle", "ignore(handleapi.CloseHandle(b))", "windows/bstr`.Text"},
	} {
		got := refusedOf(t, "text", "use win/print\nuse windows/bstr\nuse windows/handleapi\nuse windows/oleauto\nexport fn main() () { (t, r) = oleauto.VarMonthName(3, 0, 0); case t { 'some(b) -> { "+c.body+" }; 'none -> ignore(r) } }\n")
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, and it is to be %q", c.what, got, c.want)
		}
		t.Logf("%s: %s", c.what, filepath.ToSlash(got))
	}
	if !planted.Due(t) {
		return
	}
	if _, kib := grew(ranWith(t, changedTargets(t, "oleauto", " ensure pbstrOut ↦ _ {", " {"), textsAgain)); kib < 8000 {
		t.Errorf("planted, a text that is nobody's: the process holds %d KiB more", kib)
	}
}

const textsNone = `use os
use win/print
use windows/bstr
use windows/oleauto
fn said(t ∈ Option(bstr.Text), r) (String) { decimal(r) ++ " " ++ case t { 'some(b) -> bstr.read(b); 'none -> "none" } }
export fn main() {
    (a, r1) = oleauto.VarMonthName(13, 0, 0)
    (b, r2) = oleauto.VarWeekdayName(9, 0, 1, 0)
    (c, r3) = oleauto.VarBstrFromDate(round(F64, 10000000 * len(os.Args())), 1033, 0)
    ignore(print.print_str(said(a, r1) ++ "; " ++ said(b, r2) ++ "; " ++ said(c, r3)))
}
`

// WHERE A CALL FAILED IT LEFT NO TEXT, which is why one is given without a condition and may be ended on every path: a month and a day of the week there is none of, and a date past the last.
func TestACallThatFailedLeftNoText(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	for _, target := range bothWindows {
		out, err := ran(t, target, textsNone, "", "")
		if want := "-2147024809 none; -2147024809 none; -2147024809 none"; err != nil || strings.TrimSpace(out) != want { // E_INVALIDARG
			t.Errorf("%s: %v %q, and not %q", target, err, out, want)
		}
	}
}
