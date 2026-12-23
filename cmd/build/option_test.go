package build

import (
	"strings"
	"testing"
)

// shellExecute is a program that starts `cmd.exe` hidden through
// SHELLEXECUTEINFOA with the mask and parameters given, and prints what
// ShellExecuteExA answered, then the handle's wait, the exit code's success
// and the code, or −1 where hProcess came back 'none.
func shellExecute(mask, params string) string {
	return `use win/print
use windows/shellapi
use windows/synchapi
use windows/processthreadsapi
use windows/handleapi

export fn main() {
    var e := record { fMask : ` + mask + `, hwnd : 'none, lpVerb : 'none, lpFile : "cmd.exe",
        lpParameters : ` + params + `, lpDirectory : 'none, nShow : 0, hProcess : 'none }
    ignore(print.print_int(shellapi.ShellExecuteExA(e)))
    case e.hProcess {
        'some(h) -> {
            ignore(print.print_int(synchapi.WaitForSingleObject(h, 10000)))
            (code, ok) = processthreadsapi.GetExitCodeProcess(h)
            ignore(print.print_int(ok))
            ignore(print.print_int(code))
            ignore(print.print_int(handleapi.CloseHandle(h)))
        }
        'none -> ignore(print.print_int(-1))
    }
}
`
}

// AN OPTION AT A POINTER FIELD IS A NICHE AT NULL (ADR 0164). SHELLEXECUTEINFOA's
// window, verb, parameters and directory are Options the call writes, the
// section s(none) = NULL, s(some(x)) = x's pointer, the strings `const char *`
// claimed NUL-free; hProcess is an Option the host writes, read back by the
// retraction r(NULL) = none, r(h) = some(h). `cmd.exe /c exit 3`, started
// hidden with SEE_MASK_NOCLOSEPROCESS, answers through the handle the host
// wrote: waited for (0), its exit code 3, on both triples; without the mask
// the host writes no handle, and the field reads back 'none. The faults: none
// encoded as the slot's unset value, not NULL (the call fails or the program
// stops); the retraction without its niche (NULL read as a handle); a part
// holding a NUL refused, and accepted with its claim dropped; the projection
// of the `inout` struct's reference unresolved (its `where` undecided).
func TestAnOptionAtAPointerFieldIsANicheAtNull(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("starts processes on two triples")
	}
	run := shellExecute("1344", `'some("/c exit 3")`)
	for _, target := range []string{"windows", "windows32"} {
		if n := numbers(t, run, target, 5); n[0] != 1 || n[1] != 0 || n[2] != 1 || n[3] != 3 || n[4] != 1 {
			t.Errorf("%s: ShellExecuteExA %d, the wait %d, GetExitCodeProcess %d, the code %d, CloseHandle %d",
				target, n[0], n[1], n[2], n[3], n[4])
		}
	}
	// no SEE_MASK_NOCLOSEPROCESS: the host writes no handle, NULL is 'none
	noHandle := shellExecute("1280", `'some("/c exit 3")`)
	if n := numbers(t, noHandle, "windows", 2); n[0] != 1 || n[1] != -1 {
		t.Errorf("without the mask ShellExecuteExA %d, hProcess %d, want 'none (-1)", n[0], n[1])
	}
	bad := shellExecute("1344", `'some("/c exit 3\u{0}x")`)
	if _, err := buildAndRunNoExec(t, bad, "windows"); err == nil || !strings.Contains(err.Error(), "nulfree") {
		t.Errorf("an optional string holding a NUL: %v, want a refusal naming nulfree", err)
	}
}

// AN `_In_` STRUCT'S OPTION IS ITS SECTION TOO (ADR 0164): WNDCLASSA, passed by
// its fresh copy, is encoded by the same s as a cell. A class registered under
// 'some(h), kernel32's module, is found by UnregisterClassA under h, and then
// under none no more: 1 1 0, on both triples. Registered under NULL it is the
// other way, 1 0 1, which the fault that writes NULL for some must give; and
// the copy's Option passed raw, its tag and slot, does not lower.
func TestAnInStructsOptionIsItsSection(t *testing.T) {
	t.Parallel()
	const src = `use win/print
use windows/winuser
use windows/libloaderapi

export fn main() {
    case libloaderapi.LoadLibraryA("kernel32.dll") {
        'some(h) -> {
            wc = record { style : 0, lpfnWndProc : winuser.DefWindowProcA, cbClsExtra : 0, cbWndExtra : 0,
                hInstance : 'some(h), hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroOptClass" }
            a = winuser.RegisterClassA(wc)
            ignore(print.print_int(if a > 0 { 1 } else { 0 }))
            ignore(print.print_int(winuser.UnregisterClassA("OroOptClass", 'some(h))))
            ignore(print.print_int(winuser.UnregisterClassA("OroOptClass", 'none)))
        }
        'none -> ignore(print.print_int(-1))
    }
}
`
	for _, target := range []string{"windows", "windows32"} {
		if n := numbers(t, src, target, 3); n[0] != 1 || n[1] != 1 || n[2] != 0 {
			t.Errorf("%s: RegisterClassA %d, UnregisterClassA under the instance %d, under none %d, want 1 1 0", target, n[0], n[1], n[2])
		}
	}
}
