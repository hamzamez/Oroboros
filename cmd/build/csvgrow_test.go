package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// csvGrown reads sheets of more fields and more rows than decode has room for at first, each field empty or one letter that says where it stands, and prints how many fields there are and how many are not what was written.
const csvGrown = `use io
use os
use next/csv
use result

fn letter(i, j) { 97 + (i * 7 + j * 3) % 26 }

// a row of one text of so many letters, where there are any, and h rows of w fields, one letter in every m-th field and nothing in the others
fn wrong(h ∈ 1..4000, w ∈ 1..4000, m ∈ 1..9, long ∈ 0..3000) {
    var b := array { if k < long { 122 } else { 10 } : k ∈ 0..2 * h * w + long }
    from = if long > 0 { long + 1 } else { 0 }
    o = if long > 0 { 1 } else { 0 }
    n = loop i = 0, p = from invariant 0 <= i && 0 <= p && p <= 2 * i + long + 1 {
        i >= h * w || p >= len(b) - 1 -> p
        else -> {
            q = if i % m == 0 { b[p] := letter(i / w, i % w); p + 1 } else { p }
            b[q] := if i % w == w - 1 { 10 } else { 44 }
            again(i + 1, q + 1)
        }
    }
    case csv.decode(b[0:n]) {
        result.'err(e) -> csv.said(e)
        result.'ok(t) -> {
            (all, bad) = loop i = 0, all = 0, bad = 0 {
                i + o >= csv.rows(t) || i > 4000 -> (all, bad)
                else -> {
                    (a, c) = loop j = 0, c = 0 {
                        j >= csv.width(t, i + o) || j > 4000 -> (j, c)
                        else -> again(j + 1, if csv.text(t, i + o, j) == (if (i * w + j) % m == 0 { string_of(letter(i, j)) } else { "" }) { c } else { c + 1 })
                    }
                    again(i + 1, all + a, bad + c)
                }
            }
            decimal(csv.rows(t) - o) ++ " " ++ decimal(all) ++ " " ++ decimal(bad)
        }
    }
}

export fn main() {
    one = 1 + (len(os.Args()) + 1) % 2
    io.print_line(wrong(one, 2000 * one, 5, 0))
    io.print_line(wrong(2000 * one, one, 1, 0))
    io.print_line(wrong(40 * one, 40, 3, 0))
    io.print_line(wrong(16 * one, 1, 1, 0))
    io.print_line(wrong(17 * one, 1, 1, 0))
    io.print_line(wrong(one, 2000 * one, 5, 1100 * one))
    io.print_line(wrong(2000 * one, one, 1, 1100 * one))
}
`

// A SHEET OF MORE FIELDS OR ROWS THAN THERE WAS ROOM FOR reads as a small one: the tables of places are exchanged for longer ones, and nothing of them is lost. How much room there is is told by the first 1024 bytes, so two of the sheets begin with one long text. The claims say only that the places are in order,
// which a table of zeros is too.
func TestASheetOfManyFieldsKeepsThemAll(t *testing.T) {
	planted.Beside(t)
	want := ""
	for _, s := range [][2]int{{1, 2000}, {2000, 1}, {40, 40}, {16, 1}, {17, 1}, {1, 2000}, {2000, 1}} {
		want += fmt.Sprintf("%d %d 0\n", s[0], s[0]*s[1])
	}
	for _, target := range []string{"go", "windows"} {
		p, err := nextProgram(t, "../../lib", csvGrown, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
		} else if got := p(); got != want {
			t.Errorf("%s:\n%s\nand it is\n%s", target, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the places of the fields lost as their table grows, which every claim allows
	p, err := nextProgram(t, changedLibrary(t, "csv.oro", "if u < k { ends[u] } else { 0 }", "if u < 0 { ends[u] } else { 0 }"), csvGrown, "go")
	if err != nil {
		t.Errorf("places lost are refused, and are to be seen here: %v", err)
	} else if got := p(); got == want {
		t.Error("the places of the fields are lost, and nothing is seen")
	}
	// and of the rows, which are said to hold a field each: refused
	if _, err := nextProgram(t, changedLibrary(t, "csv.oro", "if u < r { rows[u] } else { 0 }", "0"), csvGrown, "go"); err == nil || !strings.Contains(err.Error(), "1 <= result.`t.rows`(k)") {
		t.Errorf("the places of the rows are lost: %v", err)
	}
}
