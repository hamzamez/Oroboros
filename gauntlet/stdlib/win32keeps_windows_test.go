package stdlib

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

// RULE T, TESTED (win32/README.md, "What is lent"; ADR 0327). win32/keeps.c gives each function a table at the end of a page, and the moment the call has answered writes other values over it and makes the page unreadable. What was drawn or made must be what the
// same call makes of a table left alone. A keeper is planted among them and must be seen; and each function's pictures must tell other points apart, or they would say nothing.

var reKept = regexp.MustCompile(`(?m)^(.+?) +same +(\d+)  differ +(\d+)  refused +(\d+)  blank \d+  tells others apart (\d+)`)

func TestWhatIsLentIsNotReadAfterTheCall(t *testing.T) {
	installed(t)
	clang, err := winhdr.Clang()
	if err != nil {
		t.Skip(err)
	}
	tested := testedKept(t)
	for _, triple := range []string{"x86_64-pc-windows-msvc", "i686-pc-windows-msvc"} {
		t.Run(triple, func(t *testing.T) {
			t.Parallel()
			exe := filepath.Join(t.TempDir(), "keeps.exe")
			if out, err := exec.Command(clang, "-O1", "-target", triple, "-o", exe, filepath.Join(win32Dir(), "keeps.c"), "-lgdi32", "-luser32").CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", triple, err, out)
			}
			out, err := exec.Command(exe).CombinedOutput()
			seen := map[string]bool{}
			for _, m := range reKept.FindAllStringSubmatch(string(out), -1) {
				n := func(i int) (k int) { k, _ = strconv.Atoi(m[i]); return }
				same, differ, refused, apart := n(2), n(3), n(4), n(5)
				seen[m[1]] = true
				if m[1] == "(a planted keeper)" {
					if differ == 0 {
						t.Errorf("%s: a function that keeps its table is not seen", triple)
					}
					continue
				}
				if differ > 0 || same == 0 || refused > 0 || apart == 0 {
					t.Errorf("%s: %s", triple, m[0])
				}
			}
			for f := range tested {
				if !seen[f] {
					t.Errorf("%s: %s says nothing of %s", triple, exe, f)
				}
			}
			if !seen["(a planted keeper)"] || err != nil {
				t.Errorf("%s: %v\n%s", triple, err, out)
			}
		})
	}
	if len(tested) < 10 {
		t.Errorf("the functions keeps.c asks: %v", tested)
	}
}
