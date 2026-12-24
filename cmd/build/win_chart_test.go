package build

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

// guiRun builds a program of examples/win for a member of the windows family and is a function that runs it, in a directory, with arguments.
func guiRun(t *testing.T, name, target string) func(dir string, args ...string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run("../../targets", "../../examples/win/"+name+".oro", target, exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	return func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command(exe, args...)
		c.Dir = dir
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", target, name, err, b)
		}
		return string(b)
	}
}

// A CHART DRAWN BY WINDOWS (examples/win/chart.oro) IS THE CHART BY ARITHMETIC: each pixel of the file it writes is asked for. A rectangle filled has its left and top edges and not its right and bottom, and a line has not its last point (FillRect's and LineTo's pages).
func TestAChartDrawnInMemoryIsItsNumbers(t *testing.T) {
	const high = 200
	numbers := []int{3, 10, 7, 0, 5, 1000000, 999999}
	for _, target := range []string{"windows", "windows32"} {
		chart := guiRun(t, "chart", target)
		for n := 1; n <= len(numbers); n += 3 {
			dir := t.TempDir()
			args := []string{"out.bmp"}
			top := 0
			for _, v := range numbers[:n] {
				args = append(args, strconv.Itoa(v))
				top = max(top, v)
			}
			wide := 32 * n
			if got, want := chart(dir, args...), "out.bmp: "+strconv.Itoa(wide)+" by 200\n"; got != want {
				t.Fatalf("%s: %q, want %q", target, got, want)
			}
			b, err := os.ReadFile(filepath.Join(dir, "out.bmp"))
			if err != nil {
				t.Fatal(err)
			}
			le := binary.LittleEndian
			if len(b) != 54+4*wide*high || string(b[:2]) != "BM" || int(le.Uint32(b[2:])) != len(b) || le.Uint32(b[10:]) != 54 || le.Uint32(b[14:]) != 40 ||
				int(le.Uint32(b[18:])) != wide || le.Uint32(b[22:]) != high || le.Uint16(b[26:]) != 1 || le.Uint16(b[28:]) != 32 || le.Uint32(b[30:]) != 0 {
				t.Fatalf("%s: %d bytes, headed %v", target, len(b), b[:54])
			}
			wrong := 0
			for y := 0; y < high; y++ {
				for x := 0; x < wide; x++ {
					want := [3]byte{255, 255, 255} // blue, green, red
					if y == 50 || y == 100 || y == 150 {
						want = [3]byte{200, 200, 200}
					}
					if in := x % 32; in >= 4 && in < 28 && y >= high-numbers[x/32]*high/top {
						want = [3]byte{180, 110, 40}
					}
					at := 54 + ((high-1-y)*wide+x)*4
					if got := [3]byte(b[at : at+3]); got != want {
						if wrong++; wrong <= 3 {
							t.Errorf("%s: %d numbers, pixel (%d, %d) is %v, want %v", target, n, x, y, got, want)
						}
					}
				}
			}
		}
	}
}
