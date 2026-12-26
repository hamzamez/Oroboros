//go:build windows

package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// THE SIXTH STAGE'S PROGRAMS (winsix-2026-12-26): what Windows answers in a block of its own, copied out and freed. Each is built for both windows and run, its answer held to Go's own, or to Windows' own program.

// Go takes its command line apart by code of its own (runtime's os_windows), which is asked by starting this test's program with the line and having it say what it got.
func init() {
	if os.Getenv("ORO_SAYS_ITS_ARGUMENTS") != "" {
		json.NewEncoder(os.Stdout).Encode(os.Args)
		os.Exit(0)
	}
}

func TestACommandLineIsTakenApartAsGoDoes(t *testing.T) {
	program := forBoth(t, "argued")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`prog`, `prog a "b c" d\\\"e "" é`, `prog a\\b "c\\" "d\\\\" e\"f`, `"C:\a b\x.exe"  -a	-b `, `prog "a""b" c`, `p "𝄞 x" 'y z'`, `p "unclosed one`} {
		c := exec.Command(self)
		c.Env = append(os.Environ(), "ORO_SAYS_ITS_ARGUMENTS=1")
		c.SysProcAttr = &syscall.SysProcAttr{CmdLine: line}
		b, err := c.Output()
		var parts []string
		if err != nil || json.Unmarshal(b, &parts) != nil {
			t.Fatalf("%v: %q", err, b)
		}
		want := ""
		for i, p := range parts {
			want += fmt.Sprintf("%d [%s]\n", i, p)
		}
		if len(parts) == 1 {
			want += "1 part\n"
		} else {
			want += fmt.Sprintf("%d parts\n", len(parts))
		}
		program.says(t, want, line)
	}
}

// Windows' tables before IPv6, asked by Go with a buffer of its own, and Go's own list of this machine's addresses. A machine near comes and goes between two questions, so each is asked three times before it is wrong.
func TestTheTablesOfTheNetworksAreTheOldOnes(t *testing.T) {
	program := forBoth(t, "routes")
	dll := syscall.NewLazyDLL("iphlpapi.dll")
	old := func(fn string, words int, say func([]uint32) string) (out []string) {
		n := uint32(1 << 20)
		b := make([]uint32, n/4)
		if r, _, _ := dll.NewProc(fn).Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)), 0); r != 0 {
			t.Fatalf("%s: %d", fn, r)
		}
		for i := range int(b[0]) {
			out = append(out, say(b[1+i*words:1+(i+1)*words]))
		}
		slices.Sort(out)
		return out
	}
	ip := func(w uint32) string { return net.IPv4(byte(w), byte(w>>8), byte(w>>16), byte(w>>24)).String() }
	ways := func() []string {
		return old("GetIpForwardTable", 14, func(r []uint32) string {
			bits, _ := net.IPv4Mask(byte(r[1]), byte(r[1]>>8), byte(r[1]>>16), byte(r[1]>>24)).Size()
			by := "0.0.0.0" // MIB_IPROUTE_TYPE_DIRECT: the old table has this machine's own address there
			if r[5] != 3 {
				by = ip(r[3])
			}
			return fmt.Sprintf("%s/%d by %s on %d", ip(r[0]), bits, by, r[4])
		})
	}
	near := func() []string {
		return old("GetIpNetTable", 6, func(r []uint32) string {
			b := unsafe.Slice((*byte)(unsafe.Pointer(&r[2])), 8)[:r[1]]
			link := strings.ReplaceAll(net.HardwareAddr(b).String(), ":", "-")
			if link == "" {
				link = "-"
			}
			return fmt.Sprintf("%s %s on %d", ip(r[4]), link, r[0])
		})
	}
	own := func() (out []string) {
		is, err := net.Interfaces()
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range is {
			as, _ := i.Addrs()
			for _, a := range as {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
					out = append(out, fmt.Sprintf("%s on %d", n, i.Index))
				}
			}
		}
		slices.Sort(out)
		return out
	}
	for _, target := range bothWindows {
		for _, c := range []struct {
			args []string
			want func() []string
		}{{nil, ways}, {[]string{"near"}, near}, {[]string{"own"}, own}} {
			var got, want []string
			for range 3 {
				want, got = c.want(), nil
				lines := strings.Split(strings.TrimSpace(program.run(t, target, c.args...)), "\n")
				for _, l := range lines[:len(lines)-1] {
					l, _, _ = strings.Cut(l, " cost ")
					on, _ := strconv.Atoi(l[strings.LastIndex(l, " ")+1:])
					i, err := net.InterfaceByIndex(on)
					down := err != nil || i.Flags&net.FlagUp == 0 // whose routes the old table leaves out
					if !strings.Contains(strings.Fields(l)[0], ":") && !(down && c.args == nil) {
						got = append(got, l)
					}
				}
				slices.Sort(got)
				if !strings.HasPrefix(lines[len(lines)-1], fmt.Sprint(len(lines)-1)+" ") {
					t.Errorf("%s: %d lines, and it counts %q", target, len(lines)-1, lines[len(lines)-1])
				}
				if slices.Equal(got, want) {
					break
				}
			}
			if !slices.Equal(got, want) || len(got) == 0 {
				t.Errorf("%s: %q is\n%q and not\n%q", target, c.args, got, want)
			}
		}
	}
}

// Go's os/user finds each group by its name, and `net localgroup` says who is in the administrators'.
func TestTheGroupsOfThisMachineAreItsOwn(t *testing.T) {
	program := forBoth(t, "members")
	g, err := user.LookupGroupId("S-1-5-32-544")
	if err != nil {
		t.Fatal(err)
	}
	_, admins, found := strings.Cut(g.Name, `\`)
	if !found {
		admins = g.Name
	}
	listed := func(args ...string) (out []string) {
		b, err := exec.Command("net", append([]string{"localgroup"}, args...)...).Output()
		if err != nil {
			t.Skip("net says nothing here: ", err)
		}
		lines, in := strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n"), false
		for _, l := range lines {
			switch {
			case strings.HasPrefix(l, "-----"):
				in = true
			case in && args == nil && strings.HasPrefix(l, "*"):
				out = append(out, strings.TrimSpace(l[1:]))
			case in && args != nil && l != "":
				out = append(out, strings.TrimSpace(l))
			}
		}
		if args != nil && len(out) > 0 {
			out = out[:len(out)-1] // the command completed successfully
		}
		slices.Sort(out)
		return out
	}
	groups, people := listed(), listed(admins)
	for _, target := range bothWindows {
		var got []string
		for _, l := range strings.Split(program.run(t, target), "\n") {
			if n, _, ok := strings.Cut(l, ": "); ok && !strings.HasPrefix(l, "  ") {
				got = append(got, n)
				if _, err := user.LookupGroup(n); err != nil {
					t.Errorf("%s: %q is no group: %v", target, n, err)
				}
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, groups) || len(got) == 0 {
			t.Errorf("%s: the groups are %q and not %q", target, got, groups)
		}
		lines, in := strings.Split(strings.TrimSpace(program.run(t, target, admins)), "\n"), []string{}
		for _, l := range lines {
			n, _, _ := strings.Cut(strings.TrimSpace(l), ", ")
			if host, _ := os.Hostname(); strings.HasPrefix(strings.ToLower(n), strings.ToLower(host)+`\`) {
				n = n[len(host)+1:] // net says a name of this machine without it
			}
			in = append(in, n)
		}
		slices.Sort(in)
		if !slices.Equal(in, people) {
			t.Errorf("%s: in %s are %q and not %q", target, admins, in, people)
		}
		if got := program.run(t, target, "no such group here"); got != "  not told: error 1376\n" && got != "  not told: error 2220\n" {
			t.Errorf("%s: a group that is none: %q", target, got)
		}
	}
}

// What one keeps Go reads by CredReadW, and what is forgotten is there for nobody: the list is left as it was.
func TestASecretIsKeptAndForgotten(t *testing.T) {
	program := forBoth(t, "keeper")
	dll := syscall.NewLazyDLL("advapi32.dll")
	type credential struct {
		flags, kind   uint32
		name, comment *uint16
		written       syscall.Filetime
		size          uint32
		blob          *byte
		persist, n    uint32
		attributes    uintptr
		alias, user   *uint16
	}
	read := func(name string) (who string, secret []byte, persist uint32, ok bool) {
		p, _ := syscall.UTF16PtrFromString(name)
		var c *credential
		if r, _, _ := dll.NewProc("CredReadW").Call(uintptr(unsafe.Pointer(p)), 1, 0, uintptr(unsafe.Pointer(&c))); r == 0 {
			return "", nil, 0, false
		}
		defer dll.NewProc("CredFree").Call(uintptr(unsafe.Pointer(c)))
		for _, u := range unsafe.Slice(c.user, 1<<9) {
			if u == 0 {
				break
			}
			who += string(rune(u))
		}
		return who, bytes.Clone(unsafe.Slice(c.blob, c.size)), c.persist, true
	}
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	for _, target := range bothWindows {
		name := fmt.Sprintf("oroboros test é %d %s", os.Getpid(), target)
		gone := func() {
			p, _ := syscall.UTF16PtrFromString(name)
			dll.NewProc("CredDeleteW").Call(uintptr(unsafe.Pointer(p)), 1, 0)
		}
		defer gone()
		for _, secret := range [][]byte{[]byte("one\x00two\xff"), bytes.Repeat([]byte{7, 0, 200, 9, 255}, 512), {}} {
			if err := os.WriteFile(in, secret, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := program.run(t, target, "keep", name, "zoé", in); got != "kept for zoé\n" {
				t.Fatalf("%s: %q", target, got)
			}
			if who, had, persist, ok := read(name); !ok || who != "zoé" || !bytes.Equal(had, secret) || persist != 1 {
				t.Errorf("%s: Go reads %q, %d bytes, persist %d, %v", target, who, len(had), persist, ok)
			}
			got := program.run(t, target, "tell", name, out)
			if b, err := os.ReadFile(out); err != nil || !bytes.Equal(b, secret) || got != fmt.Sprintf("%d bytes of zoé\n", len(secret)) {
				t.Errorf("%s: %q, and %d bytes of %d, %v", target, got, len(b), len(secret), err)
			}
		}
		if got := program.run(t, target, "forget", name); got != "forgotten\n" {
			t.Errorf("%s: %q", target, got)
		}
		if _, _, _, ok := read(name); ok {
			t.Errorf("%s: it is there still", target)
		}
		b, err := exec.Command(program[target], "tell", name, out).CombinedOutput()
		if err == nil || !strings.Contains(string(b), "nothing is kept of") {
			t.Errorf("%s: what is forgotten is told: %q", target, b)
		}
	}
}

// Windows' own program for its logs, wevtutil, is asked for the same events; one may come between the two questions, so each is asked three times.
func TestALogsEventsAreWevtutils(t *testing.T) {
	program := forBoth(t, "events")
	plain := func(s string) string { return strings.Join(strings.Fields(s), "") }
	for _, target := range bothWindows {
		for _, c := range [][3]string{{"System", "7", "*"}, {"Application", "3", "*[System[Level=2 or Level=4]]"}, {"System", "2", "*[System[EventID=65535]]"}} {
			var got, want string
			n := 0
			for range 3 {
				b, err := exec.Command("wevtutil", "qe", c[0], "/c:"+c[1], "/rd:true", "/f:xml", "/q:"+c[2]).Output()
				if err != nil {
					t.Skip("wevtutil says nothing here: ", err)
				}
				n = strings.Count(string(b), "<Event ")
				got, want = program.run(t, target, c[0], c[1], c[2]), string(b)
				if n == 1 {
					want += "1 event"
				} else {
					want += fmt.Sprintf("%d events", n)
				}
				if plain(got) == plain(want) {
					break
				}
			}
			if plain(got) != plain(want) {
				t.Errorf("%s: %q: %d events, %d characters, and wevtutil's %d", target, c, n, len(plain(got)), len(plain(want)))
			}
		}
	}
}

// This process's own session is among them, and its user is this one's.
func TestThisSessionIsAmongTheSessions(t *testing.T) {
	program := forBoth(t, "sessions")
	var id uint32
	if r, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("ProcessIdToSessionId").Call(uintptr(os.Getpid()), uintptr(unsafe.Pointer(&id))); r == 0 {
		t.Fatal(err)
	}
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		got := program.run(t, target)
		lines := strings.Split(strings.TrimSpace(got), "\n")
		found := id == 0 // a service's has no person
		for _, l := range lines {
			found = found || strings.HasPrefix(l, fmt.Sprintf("%d ", id)) && strings.HasSuffix(strings.ToLower(l), " "+strings.ToLower(u.Username))
		}
		if !found || !strings.HasPrefix(lines[len(lines)-1], fmt.Sprintf("%d session", len(lines)-1)) {
			t.Errorf("%s: session %d of %s is not in %q", target, id, u.Username, got)
		}
	}
}

// Go asks the same function with a buffer of its own, and a number that is no reason is refused.
func TestAReasonIsSaidInWords(t *testing.T) {
	program := forBoth(t, "wireless")
	ask := syscall.NewLazyDLL("wlanapi.dll").NewProc("WlanReasonCodeToString")
	if ask.Find() != nil {
		t.Skip("no wlanapi here")
	}
	var codes []string
	want := ""
	for _, c := range []uint32{0, 1, 163851, 229377, 294929, 4294967295} {
		b := make([]uint16, 1024)
		r, _, _ := ask.Call(uintptr(c), 1024, uintptr(unsafe.Pointer(&b[0])), 0)
		said := syscall.UTF16ToString(b)
		if r != 0 {
			said = fmt.Sprintf("error %d", r)
		}
		codes = append(codes, fmt.Sprint(c))
		want += fmt.Sprintf("%d: %s\n", c, said)
	}
	program.says(t, want, codes...)
}

// PowerShell is asked of the same files: one of Windows' own as it is, the same with one byte of its text changed, and one nobody signed.
func TestASignatureIsWhatPowerShellSays(t *testing.T) {
	program := forBoth(t, "signed")
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"))
	if err != nil {
		t.Skip(err)
	}
	changed := bytes.Clone(b)
	changed[len(b)/3] ^= 1
	self, _ := os.Executable()
	mine, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]string{"Valid": "good", "HashMismatch": "changed since it was signed", "NotSigned": "no signature"}
	want, paths := "", []string{}
	for _, f := range []struct {
		name string
		b    []byte
	}{{"as it is é.exe", b}, {"changed.exe", changed}, {"mine.exe", mine}} {
		path := filepath.Join(dir, f.name)
		if err := os.WriteFile(path, f.b, 0o600); err != nil {
			t.Fatal(err)
		}
		c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", "(Get-AuthenticodeSignature -LiteralPath $env:ORO_ASKED).Status")
		c.Env = append(os.Environ(), "ORO_ASKED="+path, "PSModulePath=") // Windows PowerShell's own modules, and not another's
		out, err := c.Output()
		status := strings.TrimSpace(string(out))
		if err != nil || said[status] == "" {
			t.Skipf("PowerShell says %q, %v", status, err)
		}
		want += path + ": " + said[status] + "\n"
		paths = append(paths, path)
	}
	program.says(t, want, paths...)
}

// Each server speaks only when it is told to, so the order is known: two that are open at once are heard as they speak, and one that ends does not end the others.
func TestSeveralServersAreHeardAsTheySpeak(t *testing.T) {
	program := forBoth(t, "gather")
	for _, target := range bothWindows {
		turn := []chan string{make(chan string), make(chan string), make(chan string)}
		var ports []string
		var all sync.WaitGroup
		for i := range turn {
			l, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			_, port, _ := net.SplitHostPort(l.Addr().String())
			ports = append(ports, port)
			all.Add(1)
			go func() {
				c, err := l.Accept()
				all.Done()
				if err != nil {
					return
				}
				for s := range turn[i] {
					c.Write([]byte(s))
				}
				c.Close()
			}()
		}
		c := exec.Command(program[target], ports...)
		out, err := c.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		late := time.AfterFunc(time.Minute, func() { c.Process.Kill() })
		all.Wait()
		heard := func(want string) {
			b := make([]byte, len(want))
			if _, err := io.ReadFull(out, b); err != nil || string(b) != want {
				t.Errorf("%s: heard %q and not %q, %v", target, b, want, err)
			}
		}
		for _, s := range []struct {
			who  int
			says string
		}{{2, "third"}, {0, "first é"}, {2, "again"}, {1, ""}, {0, "last"}, {2, ""}, {0, ""}} {
			if s.says == "" {
				close(turn[s.who])
				heard(ports[s.who] + " ended\n")
			} else {
				turn[s.who] <- s.says
				heard(ports[s.who] + ": " + s.says + "\n")
			}
		}
		if err := c.Wait(); err != nil {
			t.Errorf("%s: %v", target, err)
		}
		late.Stop()
	}
}
