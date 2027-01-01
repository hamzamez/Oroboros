//go:build windows

package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE NINTH STAGE (winnine-2026-12-26): each function that answers 0 for the end and for a failure has a fold beside it, and what a person reads of a service, a held file, a log and a program's version.

// TestAFoldSaysWhyItEnded holds the folds of this stage to `(bad, r)`: Windows' error where it could not go on, and 0 where it came to the end, of a list of nothing too.
func TestAFoldSaysWhyItEnded(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const uses = "use win/print\nuse windows/bluetoothapis\nuse windows/psapi\nuse windows/setupapi\nuse windows/sfc\nuse windows/stringapiset\nuse windows/userenv\nuse windows/winbase\nuse windows/wincrypt\n" +
		"use windows/winevt\nuse windows/winnls\nuse windows/winsvc\n" +
		"fn told(r) { (bad, n) = r; ignore(print.print_str(decimal(bad) ++ (if n > 0 { \" some\" } else { \" none\" }))) }\n" +
		"fn one(n) { if n < 2^30 { n + 1 } else { n } }\n"
	query := func(provider string) string { // two logs' events, those of a query, of which there are none, waited for as long as Windows takes: on a busy machine 5 s were not enough, and the fold said so, 1460
		return "    case winevt.EvtQuery('none, stringapiset.wide(\"System\"), stringapiset.wide(\"*[System[Provider[@Name='" + provider + "']]]\"), 1) { 'none -> (); 'some(q) -> { told(winevt.events(q, 4294967295, 0, fn(n, e) { one(n) })); ignore(winevt.EvtClose(q)) } }\n"
	}
	const (
		mounted = "    told(winbase.mount_points(\"Q:\\\\nothing\\\\\", 0, fn(n, s) { one(n) }))\n" // a volume there is none of
		wrong   = "    case winevt.EvtOpenPublisherEnum('none, 0) { 'none -> (); 'some(q) -> { told(winevt.events(q, 1000, 0, fn(n, e) { one(n) })); told(winevt.metadata(q, 0, fn(n, e) { one(n) })); ignore(winevt.EvtClose(q)) } }\n"
		radio   = "    told(bluetoothapis.devices(record { fReturnAuthenticated : 1, fReturnRemembered : 1, fReturnUnknown : 0, fReturnConnected : 1, fIssueInquiry : 1, cTimeoutMultiplier : 200, hRadio : 'none }, 0, fn(n, d) { one(n) }))\n"
		places  = "    told(winnls.places(16, 0, fn(n, g) { one(n) }))\n    told(winnls.places(77, 0, fn(n, g) { one(n) }))\n"
		pages   = "    told(winnls.code_pages(1, 0, fn(n, s) { one(n) }))\n    told(winnls.code_pages(99, 0, fn(n, s) { one(n) }))\n"
		makers  = "    told(wincrypt.providers(0, fn(n, s, k) { one(n) }))\n    told(wincrypt.provider_types(0, fn(n, s, k) { one(n) }))\n"
		shut    = "    case winsvc.OpenSCManagerA_null(1) { 'none -> (); 'some(m) -> { told(winsvc.services(m, 48, 3, 0, fn(n, s) { one(n) })); ignore(winsvc.CloseServiceHandle(m)) } }\n" // a manager that may not be asked for the list
		rest    = "    told(winevt.channels('none, 0, fn(n, s) { one(n) }))\n    told(winevt.publishers('none, 0, fn(n, s) { one(n) }))\n    told(psapi.page_files(0, fn(n, s, a, b, c) { 1 }))\n    told(userenv.environment('none, 0, 0, fn(n, s) { one(n) }))\n"
		none    = "    told(sfc.protected(0, fn(n, s) { 0 }))\n" // Windows 11 keeps a list of none
		drivers = "    case setupapi.SetupDiGetClassDevsA_null('none, 'none, 6) { 'none -> (); 'some(s) -> {\n" +
			"        told(setupapi.devices(s, 0, fn(n, d) { (bad, k) = setupapi.drivers(s, d, 77, n, fn(m, e) { one(m) }); bad })) ignore(setupapi.SetupDiDestroyDeviceInfoList(s)) } }\n"
	)
	at := filepath.Join("..", "..", "targets")
	asked := mounted + wrong + radio + places + pages + makers + shut + rest + none + strings.ReplaceAll(drivers, "})) ignore", "}))\n        ignore") + query("no such one")
	want := "3 none 6 none 6 none 87 none 0 some 1004 none 0 some 1004 none 0 some 0 some 5 none 0 some 0 some 0 some 0 some 0 none 0 some 0 none"
	if got := ranWith(t, at, uses+"export fn main() {\n"+asked+"}\n"); got != want && got != strings.Replace(want, "0 some 0 some 0 some 0 some 0 none", "0 some 0 some 0 none 0 some 0 none", 1) { // a machine of no page file
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: a failure told as the end, and the end told as a failure
	for _, c := range []struct{ header, from, to, asked, want, faulty string }{
		{"winevt", "errhandlingapi.ended(259)", "0", wrong, "6 none 6 none", "0 none 6 none"}, // the first of the two alone is changed,
		{"winevt", "errhandlingapi.ended(259)", "errhandlingapi.ended(18)", query("no such one"), "0 none", "259 none"},
		{"winbase", "errhandlingapi.ended(18)", "0", mounted, "3 none", "0 none"},
		{"wincrypt", "errhandlingapi.ended(259)", "errhandlingapi.ended(18)", makers, "0 some 0 some", "259 some 259 some"},
	} {
		src := uses + "export fn main() {\n" + c.asked + "}\n"
		if got := ranWith(t, at, src); got != c.want {
			t.Errorf("%s: got %q, and not %q", c.header, got, c.want)
		}
		if got := ranWith(t, changedTargets(t, c.header, c.from, c.to), src); got != c.faulty {
			t.Errorf("planted in %s, and it says %q, and not %q: the test sees nothing", c.header, got, c.faulty)
		}
	}
}

// TestAnErrorIsNoHandle asks what answered a number or another thing in a handle's place, and was a handle to a program until 2026-12-26: FindExecutableA of a file that is not there says 2, which is an error, and no instance.
func TestAnErrorIsNoHandle(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const src = "use win/print\nuse windows/shellapi\nuse windows/winuser\nexport fn main() {\n    var b := array { 0 : _ ∈ 0..259 }\n" +
		"    ignore(print.print_str(decimal(shellapi.FindExecutableA_null(\"C:\\\\no\\\\such\\\\place.txt\", b))))\n" +
		"    case shellapi.ExtractIconA(\"C:\\\\no\\\\such\\\\place.exe\", 0) { 'none -> ignore(print.print_str(\"none\")); 'some(i) -> { ignore(print.print_str(\"an icon\")); ignore(winuser.DestroyIcon(i)) } }\n}\n"
	if got := ranWith(t, filepath.Join("..", "..", "targets"), src); got != "2 none" {
		t.Errorf("a file that is not there: %q", got)
	}
}

// running are the services that run, `PID NAME`, as sc says them.
func running(t *testing.T) map[string]bool {
	b, err := exec.Command("sc", "queryex", "type=", "service", "state=", "all", "bufsize=", "262144").Output()
	if err != nil {
		t.Skip("sc says nothing here: ", err)
	}
	out := map[string]bool{}
	name, state := "", ""
	for _, l := range strings.Split(string(b), "\n") {
		if n, ok := strings.CutPrefix(l, "SERVICE_NAME: "); ok {
			name = strings.TrimSpace(n)
		}
		if f := strings.Fields(l); len(f) > 2 && f[0] == "STATE" {
			state = f[2]
		} else if len(f) == 3 && f[0] == "PID" && state == "4" {
			out[f[2]+" "+name] = true
		}
	}
	return out
}

func TestTheServicesAreWhatScSays(t *testing.T) {
	program := forBoth(t, "services")
	for _, target := range bothWindows {
		before := running(t)
		got := program.run(t, target)
		after := running(t)
		if len(before) < 20 {
			t.Skipf("sc names %d services", len(before))
		}
		ls := strings.Split(strings.TrimSpace(got), "\n")
		seen := map[string]bool{}
		for _, l := range ls[:len(ls)-1] {
			name, _, _ := strings.Cut(l, " | ")
			if seen[name] = true; !before[name] && !after[name] {
				t.Errorf("%s: %q runs, and sc has it not", target, name)
			}
		}
		for n := range before {
			if after[n] && !seen[n] {
				t.Errorf("%s: %q runs, and it is not told", target, n)
			}
		}
		if last := strings.TrimSpace(ls[len(ls)-1]); last != fmt.Sprintf("%d running", len(ls)-1) {
			t.Errorf("%s: %q after %d", target, last, len(ls)-1)
		}
		// what one is, beside what sc says of it
		one := strings.Fields(program.run(t, target, "EventLog", "NoSuchService"))
		b, err := exec.Command("sc", "qc", "EventLog").Output()
		if err != nil {
			t.Fatal(err)
		}
		field := func(name string) string {
			_, v, _ := strings.Cut(string(b), name)
			_, v, _ = strings.Cut(v, ":")
			v, _, _ = strings.Cut(v, "\r\n")
			return strings.Join(strings.Fields(v), " ")
		}
		for _, w := range []string{"EventLog: " + field("DISPLAY_NAME"), field("BINARY_PATH_NAME"), "as " + field("SERVICE_START_NAME"), "running, started with Windows", "NoSuchService: there is none"} {
			if !strings.Contains(strings.Join(one, " "), w) {
				t.Errorf("%s: %q does not say %q", target, one, w)
			}
		}
	}
}

// Who holds a file is who opened it: this process, while it has it, and nobody after.
func TestAFileIsHeldByWhoOpenedIt(t *testing.T) {
	program := forBoth(t, "holders")
	p := filepath.Join(t.TempDir(), "é held.txt")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "free.txt")
	if err := os.WriteFile(other, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		held := program.run(t, target, other, p)
		if want := strconv.Itoa(os.Getpid()) + " "; !strings.HasPrefix(held, want) || !strings.Contains(held, "held by 1") {
			t.Errorf("%s: this process, %s, has it open, and it says %q", target, want, held)
		}
		f.Close()
		if got := strings.TrimSpace(program.run(t, target, p)); got != "held by none" {
			t.Errorf("%s: nobody has it open, and it says %q", target, got)
		}
		b, err := exec.Command(program[target], p+".no").CombinedOutput()
		if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 1 || !strings.Contains(string(b), "error "+strconv.Itoa(int(syscall.ERROR_FILE_NOT_FOUND))) {
			t.Errorf("%s: a file that is not there: %q, %v", target, b, err)
		}
	}
}

func TestTheLogsAreWevtutils(t *testing.T) {
	program := forBoth(t, "logs")
	list, err := exec.Command("wevtutil", "el").Output()
	if err != nil {
		t.Skip("wevtutil says nothing here: ", err)
	}
	names := len(strings.Fields(regexp.MustCompile(`[^\r\n]+`).ReplaceAllString(string(list), "x")))
	many := func() int {
		b, err := exec.Command("wevtutil", "gli", "System").Output()
		if err != nil {
			t.Skip("wevtutil says nothing of System: ", err)
		}
		m := regexp.MustCompile(`numberOfLogRecords: (\d+)`).FindStringSubmatch(string(b))
		n, _ := strconv.Atoi(m[1])
		return n
	}
	for _, target := range bothWindows {
		before := many()
		got := program.run(t, target, "1")
		after := many()
		if !strings.Contains(got, fmt.Sprintf("%d logs, ", names)) {
			t.Errorf("%s: %q, and wevtutil has %d", target, got[max(0, len(got)-60):], names)
		}
		m := regexp.MustCompile(`(?m)^(\d+) System\r?$`).FindStringSubmatch(got)
		if m == nil {
			t.Errorf("%s does not tell of System", target)
			continue
		}
		if n, _ := strconv.Atoi(m[1]); n < min(before, after) || n > max(before, after) {
			t.Errorf("%s: System has %d events, and wevtutil says %d and then %d", target, n, before, after)
		}
	}
}

// What is read by its address: a program's version, a service's port, the proxies, and what an administrator alone may do, asked of what there is none of, so that nothing is made whoever asks.
func TestWhatIsReadByItsAddress(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const src = "use win/print\nuse windows/errhandlingapi\nuse windows/handleapi\nuse windows/lmaccess\nuse windows/lmshare\nuse windows/stringapiset\nuse windows/winbase\nuse windows/winhttp\nuse windows/winsock2\nuse windows/winver\n" +
		"fn say(s) { ignore(print.print_str(s)) }\nfn or(o) { case o { 'none -> \"none\"; 'some(s) -> s } }\nfn shut(h) { case h { 'some(x) -> ignore(handleapi.CloseHandle(x)); 'none -> () } }\nfn refused(n) { if n == 0 { \"done\" } else { \"refused\" } }\n" +
		"export fn main() {\n    say(or(winver.value(\"C:\\\\Windows\\\\System32\\\\cmd.exe\", \"CompanyName\")))\n    say(or(winver.value(\"C:\\\\Windows\\\\System32\\\\cmd.exe\", \"NoSuchName\")))\n    say(or(winver.value(\"C:\\\\Windows\\\\win.ini\", \"CompanyName\")))\n" +
		"    say(or(winsock2.service_name(53, \"udp\")))\n" + // before Winsock is started
		"    var w := array { 0 : _ ∈ 0..407 }\n    ignore(winsock2.WSAStartup(514, w))\n    say(or(winsock2.service_name(53, \"udp\")))\n    say(case winsock2.service_port(\"https\", \"tcp\") { 'none -> \"none\"; 'some(n) -> decimal(n) })\n" +
		"    say(case winsock2.service_port(\"no such service\", \"tcp\") { 'none -> \"none\"; 'some(n) -> decimal(n) })\n" +
		"    (a, u) = winhttp.person()\n    (b, m) = winhttp.machine()\n    say(decimal(a) ++ decimal(b) ++ (if m.access == 1 || m.access == 3 { \" known\" } else { \" unknown\" }))\n" +
		"    var c := stringapiset.wide(\"cmd /c exit\")\n    (p, ok) = winbase.CreateProcessWithLogonW_null(stringapiset.wide(\"no such person\"), stringapiset.wide(\".\"), stringapiset.wide(\"x\"), 0, c, 0)\n    say(decimal(ok) ++ \" \" ++ decimal(errhandlingapi.GetLastError()))\n    if ok != 0 { shut(p.hProcess); shut(p.hThread) } else { () }\n" +
		"    e = stringapiset.wide(\"\")\n    (_, r1) = lmaccess.NetUserAdd_1(e, e, e, 1)\n    (_, r2) = lmaccess.NetLocalGroupAdd_1(e, e)\n    (_, r3) = lmshare.NetShareAdd_2(e, stringapiset.wide(\"C:\\\\no such folder\"), e, 1)\n" +
		"    say(refused(r1) ++ \" \" ++ refused(r2) ++ \" \" ++ refused(r3) ++ \" \" ++ refused(lmaccess.NetLocalGroupAddMembers_3(stringapiset.wide(\"no such group\"), stringapiset.wide(\"no such person\"))))\n}\n"
	want := "Microsoft Corporation none none none domain 443 none 00 known 0 1326 refused refused refused refused"
	for _, target := range bothWindows {
		out, err := ran(t, target, src, "", "")
		if got := strings.Join(strings.Fields(out), " "); err != nil || got != want {
			t.Errorf("%s: %v\ngot  %q\nwant %q", target, err, got, want)
		}
	}
}
