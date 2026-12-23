package build

import (
	"fmt"
	"math/cmplx"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// examples/text/mixed.oro SAYS THE WORDS OF TWO SCRIPTS (golib-text-2026-12-22): on random words of six scripts, marks, digits, spaces and bytes that are no text, the lines are those
// of a set of the scripts' names here, and a word of one script or of Japanese's is none.
func TestMixedSaysTheWordsOfTwoScripts(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/mixed.oro")
	of := func(r rune) string {
		for n, tab := range unicode.Scripts {
			if unicode.Is(tab, r) {
				switch n {
				case "Common", "Inherited":
					return ""
				case "Hiragana", "Katakana", "Hangul", "Bopomofo":
					return "Han"
				}
				return n
			}
		}
		return ""
	}
	letters := [][]rune{[]rune("abzé"), []rune("абя"), []rune("αω"), []rune("日本"), []rune("ごカ"), []rune("한"), []rune("\u0301٣7"), []rune(" .\n\u0378")}
	r := rand.New(rand.NewPCG(3, 4))
	var in strings.Builder
	for range 4000 {
		main := letters[r.IntN(6)]
		for range r.IntN(6) {
			if r.IntN(8) == 0 {
				main = letters[r.IntN(len(letters))]
			}
			in.WriteRune(main[r.IntN(len(main))])
		}
		in.WriteString([]string{" ", "\n", "\xff", "-", "_"}[r.IntN(5)])
	}
	want, mixed := "", 0
	for i, l := range strings.Split(in.String(), "\n") {
		for _, w := range strings.FieldsFunc(l, func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsMark(c) && !unicode.IsDigit(c) }) {
			var names []string
			for _, c := range w {
				if n := of(c); n != "" && !slices.Contains(names, n) {
					names = append(names, n)
				}
			}
			if len(names) > 1 {
				want += fmt.Sprintf("%d\t%s\t%s\n", i+1, w, strings.Join(names, ", "))
				mixed++
			}
		}
	}
	out, says, code := ranOver(t, exe, in.String())
	if out != want || code != 1 || says != "" || mixed < 100 {
		t.Errorf("status %d, %q, %d mixed words, %d lines written\n%.500s\nwant\n%.500s", code, says, mixed, strings.Count(out, "\n"), out, want)
	}
	if out, _, code := ranOver(t, exe, "naïve 日本ごカ слово a\u0301 α1\n"); out != "" || code != 0 {
		t.Errorf("words of one script each: status %d, %q", code, out)
	}
}

// examples/lines/wide.oro READS A LINE PAST THE SCANNER'S OWN BOUND, 64 KiB: BufferOf moved it.
func TestWideReadsALinePastTheScannersBound(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "lines/wide.oro")
	lines := []string{"", strings.Repeat("é", 100), strings.Repeat("x", 101), strings.Repeat("a", 1<<16), strings.Repeat("b", 5_000_000), "end"}
	want := ""
	for i, l := range lines {
		if n := utf8.RuneCountInString(l); n > 100 {
			want += fmt.Sprintf("%d\t%d\n", i+1, n)
		}
	}
	if out, says, code := ranOver(t, exe, strings.Join(lines, "\n"), "100"); out != want || code != 1 || says != "" {
		t.Errorf("status %d, %q, %q, want %q", code, says, out, want)
	}
	if out, _, code := ranOver(t, exe, "a\nb\n", "100"); out != "" || code != 0 {
		t.Errorf("no wide line: status %d, %q", code, out)
	}
	if _, says, code := ranOver(t, exe, "", "many"); code != 2 || says == "" {
		t.Errorf("a length that is none: status %d, %q", code, says)
	}
}

// examples/num/iq.oro SUMS COMPLEX NUMBERS, parsed and written by Go's strconv, their parts the doubles Go's complex128 holds.
func TestIqSumsComplexNumbers(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "num/iq.oro")
	r := rand.New(rand.NewPCG(5, 6))
	for _, zs := range [][]complex128{{0.5 - 0.25i, 1 + 1i, 3}, nil, {cmplx.Inf(), 1}, {complex(1e300, -1e-300), 2i}} {
		if zs == nil {
			for range 1000 {
				zs = append(zs, complex(r.NormFloat64(), r.NormFloat64()))
			}
		}
		var in strings.Builder
		re, im, power := 0.0, 0.0, 0.0
		for i, z := range zs {
			s := strconv.FormatComplex(z, 'g', -1, 128)
			if i%2 == 1 {
				s = "\n " + strings.Trim(s, "()")
			}
			in.WriteString(s + "\n")
			re, im, power = re+real(z), im+imag(z), power+float64(float64(real(z)*real(z))+float64(imag(z)*imag(z)))
		}
		d := float64(len(zs))
		want := fmt.Sprintf("samples %d\nmean    %v\npower   %v\n", len(zs), strconv.FormatComplex(complex(re/d, im/d), 'g', -1, 128), strconv.FormatFloat(power/d, 'g', -1, 64))
		if out, says, code := ranOver(t, exe, in.String()); out != want || code != 0 || says != "" {
			t.Errorf("%d samples: status %d, %q, %q, want %q", len(zs), code, says, out, want)
		}
	}
	if out, says, code := ranOver(t, exe, "1\n\n1+j\n"); out != "" || code != 1 || !strings.Contains(says, "line 3") {
		t.Errorf("a line that is none: status %d, %q, %q", code, says, out)
	}
	if _, _, code := ranOver(t, exe, "\n"); code != 1 {
		t.Errorf("no sample: status %d", code)
	}
}

// LONGEST CHANGES THE REGEXP AND NO MATCH ALREADY MADE: a match is pure, read where it stands, and one before the change is not moved past it. UnmarshalText the same, and a
// text that is no pattern leaves the Regexp as it was. Peek of a Buffer consumes nothing.
func TestARegexpChangedInPlaceIsReadWhereTheMatchStands(t *testing.T) {
	t.Parallel()
	src := fileOf(t, "p.oro", `use go
use go/bytes
use go/bytes/Buffer
use go/fmt
use go/io
use go/regexp
use go/regexp/Regexp
use result

fn said(r) { case r { result.'err(e) -> "refused"; result.'ok(u) -> "taken" } }

export fn main() {
    case regexp.Compile("a(|b)") {
        result.'err(e) -> ()
        result.'ok(re) -> {
            first = Regexp.FindString(re, "ab")
            Regexp.Longest(re)
            longest = Regexp.FindString(re, "ab")
            bad = said(Regexp.UnmarshalText(re, go.bytes_of_string("(")))
            still = Regexp.FindString(re, "ab")
            good = said(Regexp.UnmarshalText(re, go.bytes_of_string("b")))
            ignore(fmt.Println(first, longest, bad, still, good, Regexp.FindString(re, "ab")))
        }
    }
    b = bytes.NewBufferString("abc")
    (t, r) = Buffer.Peek(b, 2)
    ignore(fmt.Println(len(t), said(r), Buffer.String(b)))
    (u, q) = Buffer.Peek(b, 9)
    ignore(fmt.Println(len(u), said(q), Buffer.String(b)))
}
`)
	exe := fileOf(t, "p.exe", "")
	if err := run("../../targets", src, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	if out, says, code := ranOver(t, exe, ""); out != "a ab refused ab taken b\n2 taken abc\n3 refused abc\n" || code != 0 {
		t.Errorf("status %d, %q, %q", code, says, out)
	}
}
