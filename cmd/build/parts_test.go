package build

import (
	"archive/zip"
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// AN ARCHIVE IN PIECES (readerat-2026-12-24): Go's archive/zip reads by position through a ReadAt of the program's, over the pieces a file was cut into, at places a piece of one byte, an empty one
// and the bytes of one entry in three. Every entry is read to its end, so its sum is Go's. Pieces in another order, one left out and none are said.
func TestAnArchiveInPieces(t *testing.T) {
	exe := builtExample(t, "io/parts.oro")
	dir := t.TempDir()
	var whole bytes.Buffer
	var want strings.Builder
	z, r := zip.NewWriter(&whole), rand.New(rand.NewSource(1))
	for i := range 6 {
		b := make([]byte, i*7001)
		r.Read(b)
		w, err := z.Create(fmt.Sprintf("f%d", i))
		if err != nil {
			t.Fatal(err)
		}
		w.Write(b)
		fmt.Fprintf(&want, "%d f%d ", len(b), i)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	b, pieces := whole.Bytes(), []string{}
	for i, n := range []int{1000, 1, 30000, 7, 0, len(b)} {
		p := filepath.Join(dir, fmt.Sprint("p", i))
		n = min(n, len(b))
		if err := os.WriteFile(p, b[:n], 0o644); err != nil {
			t.Fatal(err)
		}
		b, pieces = b[n:], append(pieces, p)
	}
	say := func(args ...string) string {
		out, _ := program(exe, args...).CombinedOutput()
		return strings.Join(strings.Fields(string(out)), " ")
	}
	if got := say(pieces...); got != strings.TrimSpace(want.String()) {
		t.Errorf("the pieces in order: %q, want %q", got, want.String())
	}
	if got := say(pieces[0], pieces[2], pieces[1], pieces[3], pieces[4], pieces[5]); !strings.HasPrefix(got, "0 f0 parts: ") {
		t.Errorf("two pieces exchanged: %q", got)
	}
	if got := say(pieces[:3]...); got != "parts: zip: not a valid zip file" {
		t.Errorf("the last left out: %q", got)
	}
	if got := say(filepath.Join(dir, "none")); !strings.HasPrefix(got, "parts: ") {
		t.Errorf("no such piece: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	src, err := os.ReadFile("../../examples/io/parts.oro")
	if err != nil {
		t.Fatal(err)
	}
	emit.PlantMethodAsHeld = true
	defer func() { emit.PlantMethodAsHeld = false }()
	if _, err := buildOnly(t, string(src), "go"); err == nil || !strings.Contains(err.Error(), "go build") {
		t.Errorf("PlantMethodAsHeld: %v, so the test cannot see a method of other types", err)
	}
}
