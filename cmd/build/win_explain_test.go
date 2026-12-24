package build

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"testing"
)

// WHAT AN ERROR'S NUMBER SAYS (examples/win/explain.oro) is what Go's syscall says of the same Errno, whose texts are FormatMessageW's too. The errors asked are of files and handles, whose texts are ASCII in English; a number Windows has no words
// for, one past a DWORD and a word that is no number are each told.
func TestAnErrorIsExplainedAsWindowsDoes(t *testing.T) {
	ids := []string{"0", "2", "5", "6", "32", "87", "183", "4294967295", "4294967296", "2x"}
	var want []string
	for _, id := range ids {
		var n uint32
		if _, err := fmt.Sscan(id, &n); err != nil || fmt.Sprint(n) != id {
			want = append(want, id+": no number")
			continue
		}
		s := strings.TrimSpace(syscall.Errno(n).Error())
		if strings.HasPrefix(s, "winapi error #") {
			s = "Windows has no words for it"
		}
		want = append(want, id+": "+s)
	}
	for _, target := range []string{"windows", "windows32"} {
		b, err := exec.Command(sysExe(t, "explain", target), ids...).CombinedOutput()
		if err != nil {
			t.Fatal(target, err)
		}
		if got := strings.TrimSpace(string(b)); got != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, strings.Join(want, "\n"))
		}
	}
}
