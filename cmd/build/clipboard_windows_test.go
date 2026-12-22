package build

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// A BLOCK LENT FROM ITS LOCK TO ITS UNLOCK (ADR 0261 item 6): examples/clip/paste.oro reads the clipboard's text. The person at the machine has a clipboard, which a test neither reads nor writes, so the program
// runs in a window station of the test's own, whose clipboard is another (Window Stations, learn.microsoft.com). A process has one station, so the test asks another process, this test binary run again, to make
// it; and that process touches a clipboard only once Windows says its station is not the person's, WinSta0. The program is started in it by name, never by what a child inherits.
func TestTheClipboardIsReadBetweenItsLockAndUnlock(t *testing.T) {
	if exe := os.Getenv("ORO_CLIPBOARD_PROGRAM"); exe != "" {
		inOwnStation(t, exe)
		return
	}
	exe := filepath.Join(t.TempDir(), "paste.exe")
	if err := run("../../targets", "../../examples/clip/paste.oro", "windows", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	c := program(os.Args[0], "-test.run=^TestTheClipboardIsReadBetweenItsLockAndUnlock$", "-test.v")
	c.Env = append(os.Environ(), "ORO_CLIPBOARD_PROGRAM="+exe)
	out, err := c.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "pasted in a station of its own") {
		t.Errorf("%v\n%s", err, out)
	}
}

func inOwnStation(t *testing.T, exe string) {
	user, kernel := syscall.NewLazyDLL("user32.dll"), syscall.NewLazyDLL("kernel32.dll")
	call := func(d *syscall.LazyDLL, name string, args ...uintptr) uintptr {
		t.Helper()
		r, _, err := d.NewProc(name).Call(args...)
		if r == 0 {
			t.Fatalf("%s: %v", name, err)
		}
		return r
	}
	// A CLIPBOARD IS HELD BY A THREAD, and a thread is on one desktop: a goroutine moved to another thread held nothing, or was on the person's desktop still. One thread, on the desktop made below.
	runtime.LockOSThread()
	// ONE RUN AT A TIME: an unnamed station is named by Windows for the logon, `Service-0x0-…$`, so two runs of this test are in one (eight at once read each other's text), and naming one takes an administrator.
	mutex, _ := syscall.UTF16PtrFromString(`Local\oroboros-clipboard-test`)
	turn := call(kernel, "CreateMutexW", 0, 0, uintptr(unsafe.Pointer(mutex)))
	if r, _, _ := kernel.NewProc("WaitForSingleObject").Call(turn, 60000); r != 0 && r != 0x80 /* WAIT_ABANDONED, its holder ended */ {
		t.Fatalf("another run of this test has the station: %#x", r)
	}
	defer kernel.NewProc("ReleaseMutex").Call(turn)
	const all = 0x37F // WINSTA_ALL_ACCESS
	station := call(user, "CreateWindowStationW", 0, 0, all, 0)
	call(user, "SetProcessWindowStation", station)
	var buf [256]uint16
	var n uint32
	const nameOf = 2 // UOI_NAME
	call(user, "GetUserObjectInformationW", call(user, "GetProcessWindowStation"), nameOf, uintptr(unsafe.Pointer(&buf[0])), unsafe.Sizeof(buf), uintptr(unsafe.Pointer(&n)))
	name := syscall.UTF16ToString(buf[:])
	if name == "" || strings.EqualFold(name, "WinSta0") {
		t.Fatalf("the station is %q, and a clipboard there may be the person's: nothing was read or written", name)
	}
	desk, _ := syscall.UTF16PtrFromString("oroboros")
	call(user, "SetThreadDesktop", call(user, "CreateDesktopW", uintptr(unsafe.Pointer(desk)), 0, 0, 0, 0x10000000 /* GENERIC_ALL */, 0))

	put := func(text string) {
		t.Helper()
		// refused while another has it open (OpenClipboard, learn.microsoft.com), as another program of the logon's station may for a moment: the check met it once, `Access is denied`
		for tries := 0; ; tries++ {
			if r, _, err := user.NewProc("OpenClipboard").Call(0); r != 0 {
				break
			} else if err != syscall.ERROR_ACCESS_DENIED || tries == 200 {
				t.Fatalf("OpenClipboard: %v, asked %d times", err, tries+1)
			}
			time.Sleep(10 * time.Millisecond)
		}
		call(user, "EmptyClipboard")
		if text != "" {
			b := append([]byte(text), 0)
			h := call(kernel, "GlobalAlloc", 2 /* GMEM_MOVEABLE */, uintptr(len(b)))
			p := call(kernel, "GlobalLock", h)
			kernel.NewProc("RtlMoveMemory").Call(p, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
			kernel.NewProc("GlobalUnlock").Call(h)
			call(user, "SetClipboardData", 1 /* CF_TEXT */, h)
		}
		call(user, "CloseClipboard")
	}
	for _, text := range []string{"what was copied\r\nand its second line", strings.Repeat("0123456789", 3000), ""} {
		put(text)
		got, code := startedIn(t, name+`\oroboros`, exe)
		want := uint32(0)
		if text == "" {
			want = 1
		}
		if got != text || code != want {
			t.Errorf("%d bytes and code %d, want %d bytes and code %d", len(got), code, len(text), want) // and not the bytes: were the station the wrong one, they would be the person's
		}
	}
	t.Log("pasted in a station of its own")
}

// startedIn is what a program writes and its exit code, started on a desktop by its name.
func startedIn(t *testing.T, desktop, exe string) (string, uint32) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out")
	p16, _ := syscall.UTF16PtrFromString(path)
	sa := syscall.SecurityAttributes{InheritHandle: 1}
	sa.Length = uint32(unsafe.Sizeof(sa))
	out, err := syscall.CreateFile(p16, syscall.GENERIC_WRITE, 0, &sa, syscall.CREATE_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	e16, _ := syscall.UTF16PtrFromString(exe)
	d16, _ := syscall.UTF16PtrFromString(desktop)
	si := syscall.StartupInfo{Desktop: d16, Flags: syscall.STARTF_USESTDHANDLES, StdOutput: out, StdErr: out}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	const noWindow = 0x08000000
	err = syscall.CreateProcess(e16, nil, nil, nil, true, noWindow, nil, nil, &si, &pi)
	syscall.CloseHandle(out)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(pi.Process)
	defer syscall.CloseHandle(pi.Thread)
	if ev, err := syscall.WaitForSingleObject(pi.Process, 20000); err != nil || ev != 0 {
		syscall.TerminateProcess(pi.Process, 99)
		t.Fatalf("the program did not end: %d, %v", ev, err)
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(pi.Process, &code); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), code
}
