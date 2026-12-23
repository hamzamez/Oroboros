package build

import "testing"

// An index whose sum's interval passes the word, and which is proven inside its table (cmd/gen's TestAnIndexIsAWordByItsObligation), reads what it says, at the table's last entry and past it, of
// arguments known only when it runs.
func TestAnIndexPastTheWordsIntervalIsRead(t *testing.T) {
	t.Parallel()
	const src = `use io
export fn main() {
    b = array { 7 * k mod 256 : k ∈ 0..99 }
    loop i = 0, at = 90 {
        i > 3 -> ()
        else -> {
            ignore(io.print_int(if at <= len(b) && 3 * i < len(b) - at { b[at + 3 * i] } else { 1000 + i }))
            again(i + 1, if i == 2 { 2^63 - 1 } else { at + i })
        }
    }
}
`
	// entries 90, 90 + 3 and 91 + 6 of the table, and none at 2^63 - 1 + 9
	for _, target := range []string{"go", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != "118 139 167 1003" {
			t.Errorf("%s: got %q, %v", target, out, err)
		}
	}
}
