package build

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// winRunWith is winRun for a program that is given arguments.
func winRunWith(t *testing.T, name, target, dir string, args ...string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run("../../targets", "../../examples/win/"+name+".oro", target, exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, args...)
	c.Dir = dir
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", target, err, b)
	}
	return string(b)
}

// peSum is an executable's checksum, computed here: its 16-bit words added with their carries, the checksum's own four bytes left out, and its length added; and where those four bytes are.
func peSum(b []byte) (sum uint32, at int) {
	at = int(binary.LittleEndian.Uint32(b[0x3c:])) + 4 + 20 + 64
	n := len(b)
	if n%2 == 1 {
		b = append(b[:n:n], 0)
	}
	for i := 0; i+1 < len(b); i += 2 {
		if i == at || i == at+2 {
			continue
		}
		sum += uint32(binary.LittleEndian.Uint16(b[i:]))
		sum = sum&0xffff + sum>>16
	}
	return sum + uint32(n), at
}

// AN EXECUTABLE'S CHECKSUM (examples/win/sums.oro) is the one computed from its bytes: of one that says none, of one that says the right one, of one changed after, and of what is no file.
func TestAProgramsChecksumIsItsBytes(t *testing.T) {
	dir := t.TempDir()
	me, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(me)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 1<<20 {
		b = b[:1<<20] // its headers are whole, and the rest is not asked for
	}
	n := uint32(len(b))
	_, at := peSum(b)
	put := func(name string, sum uint32) {
		binary.LittleEndian.PutUint32(b[at:], sum)
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	has, _ := peSum(b)
	put("none.exe", 0)
	put("right.exe", has)
	b[n-1] ^= 0x55
	put("changed.exe", has)
	now, _ := peSum(b)
	want := fmt.Sprintf("none.exe says none, has %d\nright.exe %d\nchanged.exe says %d, has %d\nnowhere cannot be opened\n", has, has, has, now)
	for _, target := range []string{"windows", "windows32"} {
		if got := winRunWith(t, "sums", target, dir, "none.exe", "right.exe", "changed.exe", "nowhere"); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want)
		}
	}
}
