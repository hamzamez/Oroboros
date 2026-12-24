package build

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// WINDOWS'S FOUR COMPRESSORS (examples/win/squeeze.oro) make a file as small as they make it when Go calls them, and every one is undone: a text, one letter 200,000 times, bytes of no pattern, one byte, and nothing at all, which they do not take.
func TestAFileIsCompressedAndRestored(t *testing.T) {
	dir := t.TempDir()
	text, err := os.ReadFile("../../docs/spec/j.md")
	if err != nil {
		t.Fatal(err)
	}
	noise := make([]byte, 50_000)
	rand.New(rand.NewSource(1)).Read(noise)
	files := map[string][]byte{"text": text, "one letter": []byte(strings.Repeat("a", 200_000)), "noise": noise, "one": {7}, "none": {}}
	cabinet := syscall.NewLazyDLL("cabinet.dll")
	size := func(algorithm uintptr, x []byte) (n uintptr) {
		var h uintptr
		if r, _, err := cabinet.NewProc("CreateCompressor").Call(algorithm, 0, uintptr(unsafe.Pointer(&h))); r == 0 {
			t.Fatal(err)
		}
		defer cabinet.NewProc("CloseCompressor").Call(h)
		z := make([]byte, len(x)*2+4096)
		if r, _, err := cabinet.NewProc("Compress").Call(h, uintptr(unsafe.Pointer(&x[0])), uintptr(len(x)), uintptr(unsafe.Pointer(&z[0])), uintptr(len(z)), uintptr(unsafe.Pointer(&n))); r == 0 {
			t.Fatal(err)
		}
		return n
	}
	for name, x := range files {
		if err := os.WriteFile(filepath.Join(dir, name), x, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, target := range []string{"windows", "windows32"} {
		for name, x := range files {
			want := fmt.Sprintf("%d bytes\n", len(x))
			for i, a := range []string{"mszip", "xpress", "xpress huffman", "lzms"} {
				if len(x) == 0 {
					want += a + " did not\n"
					continue
				}
				want += fmt.Sprintf("%s %d restored\n", a, size(uintptr(i+2), x))
			}
			if got := winRunWith(t, "squeeze", target, dir, name); got != want {
				t.Errorf("%s, %s:\n%s\nwant\n%s", target, name, got, want)
			}
		}
	}
}
