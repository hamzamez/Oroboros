//go:build windows

package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A SHORTCUT IS MADE AND READ, by one object's two interfaces (examples/win/lnk.oro): what it made is read by Windows' own scripting host and by itself, on both triples, a name with letters past ASCII among them; and what
// is no shortcut is an error.
func TestAShortcutIsMadeAndRead(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"windows", "windows32"} {
		dir := t.TempDir()
		exe := filepath.Join(dir, "lnk.exe")
		if err := run("../../targets", "../../examples/win/lnk.oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		say := func(args ...string) string {
			b, err := program(exe, args...).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", target, err, b)
			}
			return strings.TrimSpace(string(b))
		}
		to, at := filepath.Join(dir, "été.txt"), filepath.Join(dir, "à lire.lnk")
		if err := os.WriteFile(to, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := say(at, to); got != at {
			t.Fatalf("%s: making it says %q", target, got)
		}
		if got := say(at); got != to {
			t.Errorf("%s: it points to %q, want %q", target, got, to)
		}
		if target == "windows" {
			ps := exec.Command("powershell", "-NoProfile", "-Command", "[Console]::OutputEncoding = [Text.Encoding]::UTF8; (New-Object -ComObject WScript.Shell).CreateShortcut($env:ORO_LNK).TargetPath")
			ps.Env = append(os.Environ(), "ORO_LNK="+at)
			if b, err := ps.Output(); err != nil || strings.TrimSpace(string(b)) != to {
				t.Errorf("Windows' scripting host reads %q, %v; want %q", b, err, to)
			}
		}
		if got := say(filepath.Join(dir, "none.lnk")); got != "lnk: error -2147024894" { // ERROR_FILE_NOT_FOUND as an HRESULT
			t.Errorf("%s: of a file there is none of it says %q", target, got)
		}
	}
}

// THE SCHEDULED TASKS ARE THOSE schtasks LISTS (examples/win/schedule.oro): four interfaces the generator drafted, names left as BSTRs and places given as VARIANTs by value, which each triple passes in its own way. A task
// may come or go between the two, so a difference is asked again.
func TestTheScheduledTasksAreListed(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"windows", "windows32"} {
		exe := filepath.Join(t.TempDir(), "schedule.exe")
		if err := run("../../targets", "../../examples/win/schedule.oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		var apart []string
		for range 3 {
			b, err := program(exe).Output()
			if err != nil {
				t.Fatalf("%s: %v", target, err)
			}
			ours := map[string]bool{}
			ls := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r", "")), "\n")
			for _, l := range ls[:len(ls)-1] {
				at, state, ok := strings.Cut(l, "  ")
				if !ok || !slices.Contains([]string{"Disabled", "Queued", "Ready", "Running"}, state) {
					t.Fatalf("%s: the line %q is no task and its state", target, l)
				}
				ours[at] = true
			}
			b, err = exec.Command("schtasks", "/query", "/fo", "csv", "/nh").Output()
			if err != nil {
				t.Fatal(err)
			}
			theirs := map[string]bool{}
			for _, l := range strings.Split(string(b), "\n") {
				if at, _, ok := strings.Cut(strings.TrimPrefix(l, `"`), `","`); ok {
					theirs[at] = true
				}
			}
			if len(theirs) < 20 {
				t.Fatalf("schtasks lists %d tasks, and Windows has more of its own", len(theirs))
			}
			apart = nil
			for at := range theirs {
				if !ours[at] && !strings.ContainsFunc(at, func(r rune) bool { return r > 126 }) { // it writes the console's code page
					apart = append(apart, "not listed: "+at)
				}
			}
			if len(ours) != len(theirs) {
				apart = append(apart, fmt.Sprintf("%d listed, and schtasks lists %d", len(ours), len(theirs)))
			}
			if len(apart) == 0 {
				break
			}
		}
		if len(apart) > 0 {
			t.Errorf("%s: %s", target, strings.Join(apart[:min(len(apart), 10)], "; "))
		}
	}
}

// EACH REFERENCE IS GIVEN BACK ONCE, where it is used last: the count of an object, asked by a second owner made and ended, is one after three of its interfaces were asked for and dropped, on both triples. The count is
// the test's own declaration, as a program's file has it: the kind's AddRef and Release, answering the count.
func TestAnObjectsCountIsItsOwners(t *testing.T) {
	const decl = `module counted {
    use windows/shobjidl_core/IShellLinkW as link
    fn up(p ∈ link.IShellLinkW) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][1](p) stdcall }
    fn down(p ∈ link.IShellLinkW) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][2](p) stdcall }
    pub fn owners(p ∈ link.IShellLinkW) (0..2^32-1) { ignore(up(p)); down(p) }
}
`
	const src = `use io
use counted
use result
use windows/com
use windows/objidl/IPersistFile
use windows/shobjidl_core/ShellLink

fn asked(link) (0..9) { case IPersistFile.of(link) { result.'ok(f) -> 1; result.'err(_) -> 0 } }

export fn main() () {
    case com.enter() {
        result.'err(_) -> io.print_line("no apartment")
        result.'ok(a) -> loop i = 0 {
            i >= 2 -> ()
            else -> {
                case ShellLink.new(a) {
                    result.'err(_) -> io.print_line("none")
                    result.'ok(k) -> {
                        before = counted.owners(k)
                        n = asked(k) + asked(k) + asked(k)
                        io.print_line(decimal(before) ++ " " ++ decimal(n) ++ " " ++ decimal(counted.owners(k)))
                    }
                }
                again(i + 1)
            }
        }
    }
}
`
	for _, target := range []string{"windows", "windows32"} {
		out, err := bothTriples(t, decl, src, target)
		if err != nil || strings.Join(strings.Fields(out), " ") != "1 3 1 1 3 1" {
			t.Errorf("%s: owners before, interfaces asked for, owners after: %q, %v; want 1 3 1, twice", target, out, err)
		}
	}
}
