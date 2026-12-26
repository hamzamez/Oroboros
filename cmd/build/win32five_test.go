//go:build windows

package build

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE FIFTH STAGE'S PROGRAMS (winfive-2026-12-26): what a library of files, processes and sockets wants of Windows and no draft could say. Each is built for both windows and run, its answer held to Go's own.

// A half is n/2 numbers, and each is summed in a process of its own.
func TestTwoProcessesShareATable(t *testing.T) {
	program := forBoth(t, "relay")
	sum := func(n int64) int64 { return n * (n + 1) / 2 }
	for _, n := range []int64{0, 1, 2, 1000001, 1 << 24} {
		a, b := sum(n/2), sum(n)-sum(n/2)
		program.says(t, fmt.Sprintf("1 to %d: %d\nto %d: %d\nall: %d\n", n/2, a, n, b, a+b), fmt.Sprint(n))
	}
}

// The variables are the ones given, a drive's directory among them, whose name begins with '=', a name of no ASCII and an empty value; and a name is asked for without its capitals.
func TestTheEnvironmentIsWhatWasGiven(t *testing.T) {
	program := forBoth(t, "environ")
	given := []string{"=Q:=Q:\\here", "beta=2=3", "ALPHA=one", "\u00e9t\u00e9=\U0001d11e", "SystemRoot=" + os.Getenv("SystemRoot")}
	for _, target := range bothWindows {
		for _, c := range []struct{ asked, want []string }{{nil, given}, {[]string{"alpha", "\u00c9T\u00c9", "gamma"}, []string{"ALPHA=one", "\u00e9t\u00e9=\U0001d11e"}}} {
			r := exec.Command(program[target], c.asked...)
			r.Env = given // no compiler: the program that was built
			out, err := r.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", target, err, out)
			}
			got, want := strings.Split(strings.TrimSpace(string(out)), "\n"), append(slices.Clone(c.want), fmt.Sprintf("%d variables", len(c.want)))
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s: of %q the environment is %q and not %q", target, c.asked, got, want)
			}
		}
	}
}

// Go's resolver is asked for the same name, and nothing leaves the machine: a name of this machine, and addresses, which no one is asked about.
func TestANamesAddressesAreGos(t *testing.T) {
	program := forBoth(t, "lookup")
	full := func(s string) string {
		ip := net.ParseIP(s)
		if ip.To4() != nil {
			return ip.String()
		}
		var parts []string
		for i := 0; i < 16; i += 2 {
			parts = append(parts, fmt.Sprintf("%x", int(ip[i])<<8+int(ip[i+1])))
		}
		return strings.Join(parts, ":")
	}
	ips, err := net.DefaultResolver.LookupHost(context.Background(), "localhost")
	if err != nil {
		t.Skip("localhost is no name here: ", err)
	}
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSpace(program.run(t, target, "localhost", "http")), "\n")
		want := []string{}
		for _, ip := range ips {
			want = append(want, full(ip)+" port 80")
		}
		slices.Sort(want)
		slices.Sort(got[:len(got)-1])
		if !slices.Equal(got[:len(got)-1], want) || !strings.HasPrefix(got[len(got)-1], fmt.Sprintf("localhost: %d address", len(want))) {
			t.Errorf("%s: localhost is %q and not %q", target, got, want)
		}
	}
	for _, a := range []string{"127.0.0.1", "::1", "2001:db8::a:ffff", "fedc:ba98:7654:3210:fedc:ba98:7654:3210"} {
		program.says(t, full(a)+" port 65535\n"+a+": 1 address\n", "digits", a, "65535")
	}
	program.says(t, "nobody: no such name\n", "digits", "nobody", "80")
}

// What the server had is what the program sent, and what the program wrote is what the server said, with no byte and with more than one read's.
func TestAPageIsFetchedAndSent(t *testing.T) {
	program := forBoth(t, "fetch")
	big := bytes.Repeat([]byte("0123456789\x00\xff"), 200000)
	var had []byte
	var how string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		had, _ = io.ReadAll(r.Body)
		how = r.Method + " " + r.URL.String() + " " + r.UserAgent()
		if r.URL.Path == "/none" {
			w.WriteHeader(404)
			return
		}
		w.Write(big)
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.WriteFile(in, big[1:], 0o600); err != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		for _, c := range []struct {
			path, how, says string
			args            []string
			sent, back      []byte
		}{
			{"/a?b=c%20d", "GET /a?b=c%20d fetch.oro", fmt.Sprintf("status 200, %d bytes\n", len(big)), nil, nil, big},
			{"/none", "GET /none fetch.oro", "status 404, 0 bytes\n", nil, nil, nil},
			{"/post", "POST /post fetch.oro", fmt.Sprintf("status 200, %d bytes\n", len(big)), []string{in}, big[1:], big},
		} {
			got := program.run(t, target, append([]string{host, port, c.path, out}, c.args...)...)
			b, err := os.ReadFile(out)
			if err != nil || got != c.says || how != c.how || !bytes.Equal(had, c.sent) || !bytes.Equal(b, c.back) {
				t.Errorf("%s: %s says %q (%v); the server saw %q and %d bytes, the file has %d", target, c.path, got, err, how, len(had), len(b))
			}
		}
	}
	server.Close()
	for _, target := range bothWindows {
		if b, err := exec.Command(program[target], host, port, "/", out).CombinedOutput(); err == nil || string(b) != "fetch: no connection, error 12029\n" {
			t.Errorf("%s: a server that is gone: %v, %q", target, err, b)
		}
	}
}

// Go holds the lock, of one kind and then the other, and the program is told what it may have beside it.
func TestALockIsToldAtOnce(t *testing.T) {
	program := forBoth(t, "turn")
	path := filepath.Join(t.TempDir(), "notes.txt")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	kernel := syscall.NewLazyDLL("kernel32.dll")
	for _, c := range []struct {
		held        uintptr
		read, write string
	}{{0, "yes\n", "yes\n"}, {1, "yes\n", "not now\n"}, {3, "not now\n", "not now\n"}, {0, "yes\n", "yes\n"}} {
		var o syscall.Overlapped
		if c.held != 0 {
			if ok, _, err := kernel.NewProc("LockFileEx").Call(f.Fd(), c.held, 0, 100, 0, uintptr(unsafe.Pointer(&o))); ok == 0 {
				t.Fatal(err)
			}
		}
		program.says(t, c.read, "read", path)
		program.says(t, c.write, "write", path)
		if c.held != 0 {
			if ok, _, err := kernel.NewProc("UnlockFileEx").Call(f.Fd(), 0, 100, 0, uintptr(unsafe.Pointer(&o))); ok == 0 {
				t.Fatal(err)
			}
		}
	}
}

// The program sees itself among what this test started, by a name of no ASCII and past U+FFFF.
func TestAProcessIsNamedInUTF16(t *testing.T) {
	program := forBoth(t, "kin")
	for _, target := range bothWindows {
		exe, err := os.ReadFile(program[target])
		if err != nil {
			t.Fatal(err)
		}
		as := filepath.Join(t.TempDir(), "\u00e9\u65e5\U0001d11e.exe")
		if err := os.WriteFile(as, exe, 0o700); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(as, fmt.Sprint(os.Getpid()))
		out, err := c.CombinedOutput()
		if want := fmt.Sprintf("%d %s\n", c.ProcessState.Pid(), filepath.Base(as)); err != nil || !strings.Contains("\n"+string(out), "\n"+want) {
			t.Errorf("%s: %v: of %q\n%s", target, err, want, out)
		}
	}
}

// A command is taken apart as Go's own LookPath finds it: a program of the system by its name, one by its whole path with a space in it, and one that is nowhere.
func TestACommandsProgramIsFound(t *testing.T) {
	program := forBoth(t, "whereis")
	where, err := exec.LookPath("cmd.exe")
	if err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(t.TempDir(), "a b.exe")
	if exe, err := os.ReadFile(program["windows"]); err != nil || os.WriteFile(mine, exe, 0o700) != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		got := program.run(t, target, "cmd.exe /c dir", `"`+mine+`" one two`, "no-such-program.exe one")
		want := fmt.Sprintf("cmd.exe /c dir: %s\n\"%s\" one two: %s\nno-such-program.exe one: no program\n", where, mine, mine)
		if !strings.EqualFold(got, want) { // the directory's name is said in its own capitals
			t.Errorf("%s: it says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// The user's own default is his: a locale named is one whatever he has. French has twelve months and Windows' own pictures; and every name of a locale is a name to LocaleNameToLCID's kin.
func TestALocalesWaysAreWindows(t *testing.T) {
	program := forBoth(t, "ways")
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSpace(program.run(t, target, "fr-FR")), "\n")
		months := []string{"janvier", "f\u00e9vrier", "mars", "avril", "mai", "juin", "juillet", "ao\u00fbt", "septembre", "octobre", "novembre", "d\u00e9cembre"}
		if len(got) < 16 || !slices.Equal(got[:12], months) || got[12] != "dddd d MMMM yyyy" || !slices.Contains(got, "HH:mm") {
			t.Errorf("%s: French is written %q", target, got)
		}
		all := strings.Split(strings.TrimSpace(program.run(t, target)), "\n")
		valid := syscall.NewLazyDLL("kernel32.dll").NewProc("IsValidLocaleName")
		speaks := 0
		for _, n := range all {
			n, is := strings.CutPrefix(n, "speaks ")
			if is {
				speaks++
			}
			u, err := syscall.UTF16PtrFromString(n)
			if ok, _, _ := valid.Call(uintptr(unsafe.Pointer(u))); err != nil || ok == 0 {
				t.Errorf("%s: %q is no locale", target, n)
			}
		}
		if len(all) < 200 || speaks == 0 || !slices.Contains(all, "fr-FR") || !slices.Contains(all, "ja-JP") {
			t.Errorf("%s: %d locales, %d spoken", target, len(all), speaks)
		}
	}
}

// What is hidden is not in the file, is shown again to the same word by either member of the family, and to no other word, and not with a byte changed.
func TestASecretIsShownToItsWordAlone(t *testing.T) {
	program := forBoth(t, "secret")
	dir := t.TempDir()
	plain, hidden, back := filepath.Join(dir, "plain"), filepath.Join(dir, "hidden"), filepath.Join(dir, "back")
	refused := "secret: not this user's, or not the word, or not what was hidden\n"
	for _, text := range [][]byte{[]byte("a password, \u00e9"), nil, bytes.Repeat([]byte("0123456789"), 100000)} {
		if err := os.WriteFile(plain, text, 0o600); err != nil {
			t.Fatal(err)
		}
		for i, target := range bothWindows {
			other := bothWindows[1-i]
			program.run(t, target, "hide", plain, hidden, "w\u00f6rd")
			b, err := os.ReadFile(hidden)
			if err != nil || len(text) > 0 && bytes.Contains(b, text) {
				t.Fatalf("%s: %v: the text is in what hides it", target, err)
			}
			program.run(t, other, "show", hidden, back, "w\u00f6rd")
			if got, err := os.ReadFile(back); err != nil || !bytes.Equal(got, text) {
				t.Errorf("%s hid %d bytes, and %s shows %d (%v)", target, len(text), other, len(got), err)
			}
			if out, err := exec.Command(program[target], "show", hidden, back, "word").CombinedOutput(); err == nil || string(out) != refused {
				t.Errorf("%s: another word: %v, %q", target, err, out)
			}
			b[len(b)/2] ^= 1
			if err := os.WriteFile(hidden, b, 0o600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command(program[target], "show", hidden, back, "w\u00f6rd").CombinedOutput(); err == nil || string(out) != refused {
				t.Errorf("%s: a byte changed: %v, %q", target, err, out)
			}
		}
	}
}

// The numbers are X.520's and PKCS #1's; the stores are the ones every user has.
func TestAnObjectIdentifierIsNamed(t *testing.T) {
	program := forBoth(t, "oid")
	program.says(t, "2.5.4.3 CN, group 5\n2.5.4.3 Common Name, group 6\n1.2.840.113549.1.1.11 sha256RSA, group 4\nno such: not known\n", "2.5.4.3", "sha256RSA", "no such")
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSpace(program.run(t, target)), "\n")
		for _, s := range []string{"My", "Root", "CA", "Trust"} {
			if !slices.Contains(got, s) {
				t.Errorf("%s: the user's stores are %q, and %s is not there", target, got, s)
			}
		}
	}
}

// A process has its program, first, and the library every process has; and of a process Go started, the same.
func TestAProcessIsMadeOfItsFiles(t *testing.T) {
	program := forBoth(t, "loaded")
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSpace(program.run(t, target)), "\n")
		if !strings.HasSuffix(strings.ToLower(got[0]), strings.ToLower(filepath.Base(program[target]))) || !strings.Contains(strings.ToLower(strings.Join(got, "\n")), `\ntdll.dll`) {
			t.Errorf("%s: it is made of\n%s", target, strings.Join(got, "\n"))
		}
		if last := got[len(got)-1]; last != fmt.Sprintf("%d files", len(got)-1) {
			t.Errorf("%s: %d lines, and it says %q", target, len(got), last)
		}
	}
	mine, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got := program.run(t, "windows", fmt.Sprint(os.Getpid())); !strings.Contains(strings.ToLower(got), strings.ToLower(filepath.Base(mine))) {
		t.Errorf("this test's process is made of\n%s", got)
	}
}

// Arial and Courier New are in every Windows; the station is the one Go's own call names, and none is a desktop.
func TestTheScreensFacesAreNamed(t *testing.T) {
	program := forBoth(t, "faces")
	user32 := syscall.NewLazyDLL("user32.dll")
	h, _, _ := user32.NewProc("GetProcessWindowStation").Call()
	var name [128]uint16
	if ok, _, err := user32.NewProc("GetUserObjectInformationW").Call(h, 2, uintptr(unsafe.Pointer(&name)), 256, 0); ok == 0 {
		t.Skip("no window station: ", err)
	}
	station := syscall.UTF16ToString(name[:])
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSpace(program.run(t, target)), "\n")
		for _, s := range []string{"Arial", "Courier New", "station " + station} {
			if !slices.Contains(got, s) {
				t.Errorf("%s: %q is not among %d lines", target, s, len(got))
			}
		}
		if slices.Contains(got, "desktop "+station) || !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "desktop ") }) {
			t.Errorf("%s: the desktops are %q", target, got[len(got)-3:])
		}
	}
}

// A program of this language carries its manifest and nothing else; Windows' own command interpreter carries what the SDK's functions find in it, asked one by one.
func TestAProgramsResourcesAreTold(t *testing.T) {
	program := forBoth(t, "carried")
	program.says(t, "#24 #1 1033\n1 resources\n")
	kernel := syscall.NewLazyDLL("kernel32.dll")
	cmd, err := exec.LookPath("cmd.exe")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := syscall.UTF16PtrFromString(cmd)
	m, _, err := kernel.NewProc("LoadLibraryExW").Call(uintptr(unsafe.Pointer(p)), 0, 2+32)
	if m == 0 {
		t.Fatal(err)
	}
	defer kernel.NewProc("FreeLibrary").Call(m)
	got := strings.Split(strings.TrimSpace(program.run(t, "windows", cmd)), "\n")
	kinds := map[string]bool{}
	for _, l := range got[:len(got)-1] {
		f := strings.Fields(l)
		if len(f) != 3 {
			t.Fatalf("a line of %q", l)
		}
		kinds[f[0]] = true
		var lang int
		fmt.Sscan(f[2], &lang)
		kind, _ := syscall.UTF16PtrFromString(f[0])
		name, _ := syscall.UTF16PtrFromString(f[1])
		if r, _, _ := kernel.NewProc("FindResourceExW").Call(m, uintptr(unsafe.Pointer(kind)), uintptr(unsafe.Pointer(name)), uintptr(lang)); r == 0 {
			t.Errorf("%s has no resource %s", cmd, l)
		}
	}
	if !kinds["#16"] || !kinds["#24"] || got[len(got)-1] != fmt.Sprintf("%d resources", len(got)-1) {
		t.Errorf("%s: %d lines, of kinds %v, and %q", cmd, len(got), kinds, got[len(got)-1])
	}
}
