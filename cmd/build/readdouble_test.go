package build

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A DECIMAL IS READ TO THE DOUBLE NEAREST IT (lib/double.oro), the even one of two as near, on every target: by one operation where both its parts are doubles, by the host elsewhere, and on Windows by whole numbers of any size
// (lib/double/exact.oro). The judge is strconv. A number halfway between two doubles, written in full, and one a digit away from it are where a reader that rounds twice is wrong.
func TestADecimalIsReadToItsDouble(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	texts := []string{"0", "-0", "00.10", "5e-324", "2.4703282292062327e-324", "2.4703282292062328e-324", "1.7976931348623157e308", "1.7976931348623158e308", "1.7976931348623159e308", "9007199254740993", "9007199254740993.0000000000000000000000001",
		"1e22", "1e23", "9007199254740991e22", "1e999999999999999999999", "-1e-999999999999999999999", "0e999999999999999999999", "0." + strings.Repeat("0", 500) + "1e501", "1" + strings.Repeat("0", 500) + "e-500",
		"", "-", ".5", "5.", "1e", "1e+", "e5", "1.2.3", "+1", "1 ", "0x10", "inf", "1_0", "--1"}
	digits := func(n int) string {
		b := []byte{byte('1' + r.Intn(9))}
		for len(b) < n {
			b = append(b, byte('0'+r.Intn(10)))
		}
		return string(b)
	}
	for range 25 {
		x := math.Float64frombits(r.Uint64())
		if math.IsNaN(x) || math.IsInf(x, 0) {
			continue
		}
		texts = append(texts, strconv.FormatFloat(x, 'e', -1, 64))
	}
	for range 25 {
		texts = append(texts, fmt.Sprintf("%s.%se%d", digits(1+r.Intn(4)), digits(1+r.Intn(20)), r.Intn(60)-30))
	}
	for range 12 { // the halfway number between x and the next, exactly, and a digit more
		x := math.Ldexp(float64(1<<52+r.Int63n(1<<52)), r.Intn(160)-130)
		h := new(big.Rat).Add(new(big.Rat).SetFloat64(x), new(big.Rat).SetFloat64(math.Nextafter(x, math.Inf(1))))
		h.Quo(h, big.NewRat(2, 1))
		s := h.FloatString(200)
		if strings.Contains(s, ".") {
			s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		}
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		texts = append(texts, s, s+"0000001")
	}
	// halfway between 1 and the next, with a digit past the 800th, and the least half, written by its digits and its power of ten, with one more
	texts = append(texts, "1.00000000000000011102230246251565404236316680908203125"+strings.Repeat("0", 800)+"1", "1.00000000000000011102230246251565404236316680908203125"+strings.Repeat("0", 800)+"0")
	least := new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 1075)).FloatString(1075)
	texts = append(texts, least, least+"1")
	var table strings.Builder
	for i, s := range texts {
		if i > 0 {
			table.WriteString(", ")
		}
		table.WriteString(strconv.Quote(s))
	}
	src := `use io
use time
use double
export fn main() () {
    t = array { ` + table.String() + ` }
    loop i = if time.unix() < 0 { 1 } else { 0 } invariant 0 <= i { i >= len(t) -> (); else -> { io.print_line(case double.read(t[i]) { 'some(x) -> double.decimal(x); 'none -> "none" }); again(i + 1) } }
}
`
	wrong := func(out string) string {
		lines := strings.Split(strings.TrimRight(strings.ReplaceAll(out, "\r", ""), "\n"), "\n")
		if len(lines) != len(texts) {
			return fmt.Sprintf("%d lines of %d", len(lines), len(texts))
		}
		for i, s := range texts {
			want, err := strconv.ParseFloat(s, 64)
			shape := s != "" && strings.Trim(s, "0123456789.e+-") == "" && !strings.HasPrefix(s, "+") && !strings.HasPrefix(s, ".") && !strings.HasSuffix(s, ".")
			if err != nil || !shape {
				if lines[i] != "none" {
					return fmt.Sprintf("%q is %s, and is no double", s, lines[i])
				}
				continue
			}
			got, err := strconv.ParseFloat(lines[i], 64)
			if err != nil || got != want {
				return fmt.Sprintf("%q is %s, want %v", s, lines[i], want)
			}
		}
		return ""
	}
	write := func(path string) {
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	on := func(target, lib string) string {
		dir := t.TempDir()
		path := filepath.Join(dir, "p.oro")
		write(path)
		art, mk := artifact(dir, target)
		cmd, err := built(mk, func() error { return run("../../targets", path, target, art, lib, false, false, "") })
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		return wrong(string(out))
	}
	for _, target := range []string{"go", "windows", "browser", "java"} {
		if w := on(target, "../../lib"); w != "" {
			t.Errorf("%s: %s", target, w)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct{ target, file, old, new string }{
		{"windows", "double/exact.oro", "(c % 2 == 1 || rest || ", "(true || rest || "},             // up at every half
		{"windows", "double/exact.oro", "c % 2 == 1 || rest || any", "c % 2 == 1 || any"},           // what a division dropped is forgotten
		{"windows", "double/exact.oro", "more || d > 0", "more"},                                    // and the digits past the 800th
		{"go", "double.oro", "n < 2^53 && -22 <= x && x <= 22", "n < 2^53 && -22 <= x && x <= 400"}, // a power that is no double: refused, or read wrong
	} {
		if f.target == "go" {
			dir := libWith(t, f.file, f.old, f.new)
			p := filepath.Join(t.TempDir(), "p.oro")
			write(p)
			art, mk := artifact(t.TempDir(), "go")
			if _, err := built(mk, func() error { return run("../../targets", p, "go", art, dir, false, false, "") }); err == nil {
				t.Errorf("a power past 22 is taken for a double's")
			}
			continue
		}
		if w := on(f.target, libWith(t, f.file, f.old, f.new)); w == "" {
			t.Errorf("%s: with %q every number is read right", f.file, f.new)
		}
	}
}
