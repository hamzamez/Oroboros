package build

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// fewest is how many bits any code at all needs for letters that come as often as `often` says, no letter's code beginning another's. It knows nothing of
// Huffman: a code is a tree, and it is chosen level by level. Of the letters sorted, the most frequent first, i are placed and s places are free at this level; j of them
// are taken by the next letters, the others branch into two, and every letter not placed yet pays one bit more. The least of all choices, by all choices.
func fewest(often []int) int {
	sorted := append([]int{}, often...)
	for i := range sorted { // the greatest first
		for k := i; k > 0 && sorted[k] > sorted[k-1]; k-- {
			sorted[k], sorted[k-1] = sorted[k-1], sorted[k]
		}
	}
	n := len(sorted)
	if n == 0 {
		return 0
	}
	rest := make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		rest[i] = rest[i+1] + sorted[i]
	}
	if n == 1 { // the empty row could be told from nothing: one bit is what the program writes
		return rest[0]
	}
	least := make([][]int, n+1) // least[i][s], s cut at n: more places than letters are no use
	for i := n; i >= 0; i-- {
		least[i] = make([]int, n+1)
		for s := n; s >= 1; s-- {
			if i == n {
				continue
			}
			best := -1
			for j := min(s, n-i); j >= 0; j-- { // by falling j: with j = 0 the places double, and s of n stays
				next := min(2*(s-j), n)
				if i+j < n && (next == 0 || j == 0 && next == s) {
					continue
				}
				if c := rest[i+j] + least[i+j][next]; best < 0 || c < best {
					best = c
				}
			}
			least[i][s] = best
		}
	}
	return least[0][1]
}

// asCode reads what codefile printed: how often each letter comes, its code, and the bits it says the text takes.
func asCode(out string) (often map[int]int, code map[int]string, bits int, err error) {
	often, code = map[int]int{}, map[int]string{}
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(out, "\r\n", "\n"), "\n"), "\n")
	for _, l := range lines[:len(lines)-1] {
		f := strings.Fields(l)
		if len(f) != 3 {
			return nil, nil, 0, fmt.Errorf("not a letter, how often and its code: %q", l)
		}
		b := int(f[0][0])
		if len(f[0]) > 1 {
			if b, err = strconv.Atoi(f[0][1:]); err != nil {
				return nil, nil, 0, err
			}
		}
		if often[b], err = strconv.Atoi(f[1]); err != nil {
			return nil, nil, 0, err
		}
		code[b] = f[2]
	}
	f := strings.Fields(lines[len(lines)-1])
	if len(f) != 9 {
		return nil, nil, 0, fmt.Errorf("the last line is %q", lines[len(lines)-1])
	}
	bits, err = strconv.Atoi(f[3])
	return often, code, bits, err
}

// wrongCode says what is wrong with what was printed of a text, or nothing: each letter is counted, the text written in the code is read back from its
// bits alone, and there are as few of them as there can be.
func wrongCode(text []byte, out string) string {
	often, code, bits, err := asCode(out)
	if err != nil {
		return err.Error()
	}
	there := map[int]int{}
	for _, b := range text {
		there[int(b)]++
	}
	var counts []int
	for b, n := range there {
		counts = append(counts, n)
		if often[b] != n {
			return fmt.Sprintf("the letter %d is there %d times, and it says %d", b, n, often[b])
		}
	}
	if len(often) != len(there) {
		return fmt.Sprintf("%d letters are there, and it has %d", len(there), len(often))
	}
	letter := map[string]int{}
	for b, c := range code {
		letter[c] = b
	}
	written := 0
	at, got := "", 0
	for _, b := range text {
		written += len(code[int(b)])
		for _, bit := range code[int(b)] {
			at += string(bit)
			if x, ok := letter[at]; ok {
				if got >= len(text) || int(text[got]) != x {
					return fmt.Sprintf("the %d-th letter is read back as %d", got, x)
				}
				at, got = "", got+1
			}
		}
	}
	if got != len(text) || at != "" {
		return fmt.Sprintf("%d letters of %d are read back", got, len(text))
	}
	if least := fewest(counts); written != bits || written != least {
		return fmt.Sprintf("the text is %d bits in this code, it says %d, and a code of %d there is", written, bits, least)
	}
	return ""
}

// huffmanTexts are drawn, but for four: of all bytes, of one letter only, of none, and of counts that go as Fibonacci's numbers, whose codes are the longest.
func huffmanTexts(seed int64) map[string][]byte {
	r := rand.New(rand.NewSource(seed))
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	var fib []byte
	for i, a, b := 0, 1, 1; i < 16; i, a, b = i+1, b, a+b {
		fib = append(fib, []byte(strings.Repeat(string(rune('a'+i)), a))...)
	}
	texts := map[string][]byte{"every byte once": all, "one letter": []byte("aaaaa"), "nothing": {}, "Fibonacci's counts": fib}
	for k := 0; k < 12; k++ {
		letters := 1 + r.Intn(1+[]int{4, 30, 255}[k%3])
		b := make([]byte, 1+r.Intn(3000))
		for i := range b {
			b[i] = byte(min(r.Intn(letters), r.Intn(letters)))
		}
		texts[fmt.Sprintf("drawn %d", k)] = b
	}
	return texts
}

func TestTheCodeOfAFileIsTheShortest(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program on two targets")
	}
	seed := planted.Seed(t)
	texts := huffmanTexts(seed)
	said := map[string]string{}
	for _, target := range []string{"go", "windows"} {
		dir := t.TempDir()
		art, _ := artifact(dir, target)
		if err := run("../../targets", "../../examples/codec/codefile.oro", target, art, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		for name, text := range texts {
			file := filepath.Join(dir, "text")
			if err := os.WriteFile(file, text, 0o644); err != nil {
				t.Fatal(err)
			}
			b, err := program(art, file).Output()
			out := strings.ReplaceAll(string(b), "\r\n", "\n")
			if err != nil {
				t.Errorf("%s on %s, seed %d: %v", name, target, seed, err)
			} else if wrong := wrongCode(text, out); wrong != "" {
				t.Errorf("%s on %s, seed %d: %s", name, target, seed, wrong)
			}
			if first, ok := said[name]; ok && first != out {
				t.Errorf("%s: %s says\n%s\nand go\n%s", name, target, out, first)
			}
			said[name] = out
		}
	}
}

// huffmanPage is a program that has the text itself, built from the example's own file, changed where `of` is given, and run.
func huffmanPage(t *testing.T, target string, text []byte, of, to string) string {
	t.Helper()
	dir := t.TempDir()
	src, err := os.ReadFile("../../examples/codec/huffman.oro")
	if err != nil {
		t.Fatal(err)
	}
	if of != "" && strings.Count(string(src), of) != 1 {
		t.Fatalf("huffman.oro has %q %d times", of, strings.Count(string(src), of))
	}
	if err := os.WriteFile(filepath.Join(dir, "huffman.oro"), []byte(strings.Replace(string(src), of, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	p := "use huffman\nuse time\nuse io\nexport fn main() () { n = if time.unix() < 0 { 0 } else { " + fmt.Sprint(len(text)) + " }; t = alloc(array { " +
		strings.Trim(strings.Join(strings.Fields(fmt.Sprint(text)), ", "), "[]") + " }); io.print_line(huffman.table(t[0:n])) }\n"
	path := filepath.Join(dir, "page.oro")
	if err := os.WriteFile(path, []byte(p), 0o644); err != nil {
		t.Fatal(err)
	}
	art, mk := artifact(t.TempDir(), target)
	cmd, err := built(mk, func() error { return run("../../targets", path, target, art, "../../lib", false, false, "") })
	if err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	return string(b)
}

var huffmanLine = []byte("the least of what is there, again and again, while more is put in")

// In the browser's engine too, where no file is read.
func TestTheCodeOfATextInThePage(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program for the browser")
	}
	if wrong := wrongCode(huffmanLine, strings.TrimRight(huffmanPage(t, "browser", huffmanLine, "", ""), "\r\n")); wrong != "" {
		t.Error(wrong)
	}
}

// WHAT THE TEST SAYS CAN BE FALSE: a heap whose order is turned round gives a code that reads back and is too long, and a bit forgotten one that does not read back.
func TestACodeThatIsNotTheShortestIsSeen(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds two programs")
	}
	for _, c := range []struct{ of, to, why string }{
		{"fn(x, y) { x - y }", "fn(x, y) { y - x }", "a code of"},
		{"        bit[b mod NODES] := 1\n", "        bit[b mod NODES] := 0\n", "read back"},
	} {
		if wrong := wrongCode(huffmanLine, strings.TrimRight(huffmanPage(t, "go", huffmanLine, c.of, c.to), "\r\n")); !strings.Contains(wrong, c.why) {
			t.Errorf("with %q the test says %q, want %q in it", c.to, wrong, c.why)
		}
	}
}
