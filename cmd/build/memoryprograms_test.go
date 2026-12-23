package build

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE PROGRAMS OF THE MEMORY MODEL ANSWER WHAT GO WRITTEN BY HAND DOES (ADR 0261), of random inputs of a fresh seed: occur, each place of a word by its line, overlapping ones too; longest, a line kept while the rest is read; postings, sorted numbers through their gaps' varints and back.
func TestTheMemoryModelsProgramsRun(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	built := func(src string) string {
		exe := filepath.Join(dir, strings.TrimSuffix(filepath.Base(src), ".oro")+".exe")
		if err := run("../../targets", "../../examples/"+src, "go", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		return exe
	}
	says := func(exe, in, want string, args ...string) {
		t.Helper()
		c := exec.Command(exe, args...)
		c.Stdin = strings.NewReader(in)
		out, err := c.Output()
		if err != nil || string(out) != want {
			t.Fatalf("seed %d: %s %q of %q: %v, %q; by hand %q", seed, filepath.Base(exe), args, in, err, out, want)
		}
	}
	text := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = "aab \n"[r.Intn(5)]
		}
		return string(b)
	}

	occur := built("lines/occur.oro")
	file := filepath.Join(dir, "in.txt")
	for round := 0; round < 12; round++ {
		in := text(round * 9)
		if err := os.WriteFile(file, []byte(in), 0o644); err != nil {
			t.Fatal(err)
		}
		words := []string{"a", "aa", "ab a", "zz", "b\n"}
		var want strings.Builder
		for _, w := range words {
			var at []int
			for i := 0; i+len(w) <= len(in); i++ {
				if in[i:i+len(w)] == w {
					at = append(at, i)
				}
			}
			fmt.Fprintf(&want, "%s: %d\n", w, len(at))
			for _, i := range at {
				lo := strings.LastIndexByte(in[:i], '\n') + 1
				line, _, _ := strings.Cut(in[lo:], "\n")
				fmt.Fprintf(&want, "  %d:%d: %s\n", strings.Count(in[:i], "\n")+1, i-lo+1, line)
			}
		}
		says(occur, "", want.String(), append([]string{file}, words...)...)
	}

	longest := built("lines/longest.oro")
	for round := 0; round < 12; round++ {
		in, best := text(round*20), ""
		for _, l := range strings.Split(in, "\n") {
			if len(l) > len(best) {
				best = l
			}
		}
		says(longest, in, best+"\n")
	}

	postings := built("codec/postings.oro")
	for round := 0; round < 12; round++ {
		var in []string
		var ids []int
		for i := 0; i < round*7; i++ {
			switch v := int(r.Int63() >> r.Intn(63)); r.Intn(8) {
			case 0:
				in = append(in, "x", "-3", "99999999999999999999")
			case 1:
				in, ids = append(in, "9223372036854775807", "0"), append(ids, 1<<63-1, 0)
			default:
				in, ids = append(in, strconv.Itoa(v)), append(ids, v)
			}
		}
		slices.Sort(ids)
		var b, want bytes.Buffer
		prev := 0
		for _, v := range ids {
			b.Write(binary.AppendUvarint(nil, uint64(v-prev)))
			prev = v
			fmt.Fprintln(&want, v)
		}
		fmt.Fprintln(&want, b.Len())
		says(postings, strings.Join(in, " "), want.String())
	}
}
