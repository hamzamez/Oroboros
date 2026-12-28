//go:build windows

package build

import (
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// THE TENTH STAGE (winten-2026-12-26): four programs a person asks for and a Windows tool answers, each held to the tool, and the fold of what is in the cache.

// exampleOf builds a program of examples/win over targets, with one text of a header's in place of another where the fault is planted, and gives what it says for its arguments. It may answer that something is wrong by its exit code.
func exampleOf(t *testing.T, target, name string, fault [3]string) func(args ...string) string {
	t.Helper()
	at := filepath.Join("..", "..", "targets")
	if fault[0] != "" {
		at = changedTargets(t, fault[0], fault[1], fault[2])
	}
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run(at, filepath.Join("..", "..", "examples", "win", name+".oro"), target, exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
		t.Fatal(err)
	}
	return func(args ...string) string {
		t.Helper()
		out, err := exec.Command(exe, args...).Output()
		if _, exit := err.(*exec.ExitError); err != nil && !exit {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(out), "\r", "")
	}
}

// lines are the lines of a text a pattern finds, each as its groups say.
func linesOf(text, pattern string) (out []string) {
	for _, m := range regexp.MustCompile("(?m)"+pattern).FindAllStringSubmatch(strings.ReplaceAll(text, "\r", ""), -1) {
		out = append(out, strings.Join(m[1:], " "))
	}
	return out
}

func tool(t *testing.T, name string, args ...string) string {
	t.Helper()
	b, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Skipf("%s says nothing here: %v", name, err)
	}
	return string(b)
}

// The way to this machine is itself; the first machine of the way to anywhere is the one tracert names, and an address kept for documents, RFC 5737's, is not come to.
func TestTheHopsAreTracerts(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const hop = `^ *(\d+) .* (\d+\.\d+\.\d+\.\d+) *$`
	first := linesOf(tool(t, "tracert", "-d", "-h", "1", "-w", "1000", "192.0.2.1"), hop)
	for _, target := range bothWindows {
		hops := exampleOf(t, target, "hops", [3]string{})
		if got, want := hops("127.0.0.1"), "1 127.0.0.1\n1 away\n"; got != want {
			t.Errorf("%s: of itself %q, and not %q", target, got, want)
		}
		if len(first) == 0 {
			t.Log("tracert names no first machine here")
			continue
		}
		if got, want := hops("192.0.2.1", "1"), first[0]+"\nhops: not come to\n"; got != want {
			t.Errorf("%s: %q, and tracert has %q", target, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: the time to live where the kind of service is
	if got := exampleOf(t, "windows", "hops", [3]string{"ipexport", "c(Ttl, Tos, Flags, OptionsSize", "c(Tos, Ttl, Flags, OptionsSize"})("192.0.2.1", "1"); len(first) > 0 && strings.Contains(got, first[0]) {
		t.Errorf("a record that says the time to live elsewhere is not seen: %q", got)
	}
}

// Of a file and a folder of the test's own, whose lists are given an entry that denies, one of nobody's SID, and those that are inherited.
func TestWhoIsAllowedIsIcaclss(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	dir := filepath.Join(t.TempDir(), "d")
	file := filepath.Join(dir, "f.txt")
	if err := os.Mkdir(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("x"), 0o666); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{dir, "/grant", "*S-1-5-32-546:(OI)(CI)(RX)", "*S-1-5-32-545:(OI)(IO)(NP)(M)", "*S-1-5-32-552:(OI)(CI)(IO)(DE,GR,GW,GE)", "*S-1-5-32-551:(OI)(CI)(IO)(GA)", "*S-1-5-32-547:(OI)(CI)(IO)(GR,GE)"},
		{file, "/deny", "*S-1-5-32-546:(W)", "/grant", "*S-1-15-3-65536-1-2-3-4294967295-5-6-7-8:(R)", "*S-1-5-32-547:(RX,W)", "*S-1-5-32-551:(WDAC,DE,RD)", "*S-1-5-32-552:(D)"},
	} {
		if out, err := exec.Command("icacls", args...).CombinedOutput(); err != nil {
			t.Fatalf("icacls %q: %v\n%s", args, err, out)
		}
	}
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	entries := func(path string) (out []string) {
		text := strings.ReplaceAll(tool(t, "icacls", path), path, "")
		return linesOf(text, `^ *(\S.*:\([^ ]*\))$`)
	}
	want := [][]string{entries(dir), entries(file)}
	if len(want[0]) < 3 || len(want[1]) < 4 {
		t.Fatalf("icacls says less than was asked for: %q", want)
	}
	said := func(target string, fault [3]string) (out [][]string, owners []string) {
		text := exampleOf(t, target, "allowed", fault)(dir, file)
		a, b, ok := strings.Cut(text, "\n"+file+"\n")
		if !ok {
			t.Fatalf("%s: %q", target, text)
		}
		for _, s := range []string{a, b} {
			out = append(out, linesOf(s, `^  (\S.*:\([^ ]*\))(?: \*)?$`))
		}
		return out, linesOf(text, `^  owner (.*)$`)
	}
	for _, target := range bothWindows {
		got, owners := said(target, [3]string{})
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: %q\nand icacls has %q", target, got, want)
		}
		for _, o := range owners {
			if !strings.EqualFold(o, me.Username) && o != `BUILTIN\Administrators` {
				t.Errorf("%s: the owner is %q, and not %q", target, o, me.Username)
			}
		}
		if len(owners) != 2 {
			t.Errorf("%s: %d owners", target, len(owners))
		}
	}
	if got := exampleOf(t, "windows", "allowed", [3]string{})(filepath.Join(dir, "none")); !strings.Contains(got, "not told, error 2") {
		t.Errorf("of a file there is none of, %q", got)
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: the mask read where the entry's kind is
	if got, _ := said("windows", [3]string{"securitybaseapi", "mask : held.number(held.past(p, 4))", "mask : held.number(p)"}); fmt.Sprint(got) == fmt.Sprint(want) {
		t.Error("a mask read elsewhere is not seen")
	}
}

// Each process both tasklists have, before and after, has the name they give it; this one is this person's, and has worked for as long as the kernel says.
func TestTheTasksAreTasklists(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	list := func() map[string]string {
		rows, err := csv.NewReader(strings.NewReader(tool(t, "tasklist", "/fo", "csv", "/nh"))).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, r := range rows {
			out[r[1]] = r[0]
		}
		return out
	}
	worked := func() float64 {
		var made, ended, kernel, user syscall.Filetime
		h, err := syscall.GetCurrentProcess()
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.GetProcessTimes(h, &made, &ended, &kernel, &user); err != nil {
			t.Fatal(err)
		}
		// a duration, and not a date, in units of 100 ns
		return float64(uint64(kernel.HighDateTime)<<32+uint64(kernel.LowDateTime)+uint64(user.HighDateTime)<<32+uint64(user.LowDateTime)) / 1e7
	}
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); { // so that there are seconds to compare
	}
	self := strconv.Itoa(os.Getpid())
	row := regexp.MustCompile(`(?m)^ *(\d+) +(\d+) +(\d+) +(\d+) +(\d+) +(\d+)  (.{34,}?)  (.*)$`)
	wrong := func(target string, fault [3]string) (bad []string) {
		program := exampleOf(t, target, "tasks", fault)
		before, from := list(), worked()
		text := program()
		after, to := list(), worked()
		names := map[string]string{}
		for _, m := range row.FindAllStringSubmatch(text, -1) {
			names[m[1]] = m[8]
			if m[1] == self {
				if a := strings.TrimSpace(m[7]); !strings.EqualFold(a, me.Username) {
					bad = append(bad, fmt.Sprintf("this process is %q's", a))
				}
				if s, _ := strconv.ParseFloat(m[6], 64); s < from-2 || s > to+1 {
					bad = append(bad, fmt.Sprintf("this process has worked %v s, and the kernel says %v and then %v", s, from, to))
				}
			}
		}
		if names[self] == "" {
			bad = append(bad, "this process is not told of")
		}
		seen := 0
		for id, name := range before {
			if after[id] != name || id == "0" { // the idle process has a name of tasklist's own
				continue
			}
			if seen++; names[id] != name {
				bad = append(bad, fmt.Sprintf("%s is %q, and tasklist has %q", id, names[id], name))
			}
		}
		if seen < 20 {
			bad = append(bad, "tasklist says of few")
		}
		return bad
	}
	for _, target := range bothWindows {
		if bad := wrong(target, [3]string{}); len(bad) > 0 {
			t.Errorf("%s: %d wrong, %q", target, len(bad), bad[:min(len(bad), 5)])
		}
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: rows as long as the shorter structure's
	if bad := wrong("windows", [3]string{"wtsapi32", "pCount, 2 * basetsd.POINTER_BYTES + 48", "pCount, 2 * basetsd.POINTER_BYTES + 40"}); len(bad) == 0 {
		t.Error("rows of another length are not seen")
	}
}

// What nslookup asks the same server. Where there is no answer there is nothing to compare; an answer may change between the two, so a difference is asked for again.
func TestTheRecordsAreNslookups(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const of = `^\S+ (.*), for \d+ s$`
	programs := map[string]func(...string) string{}
	for _, target := range bothWindows {
		programs[target] = exampleOf(t, target, "records", [3]string{})
	}
	for _, c := range []struct{ name, kind, theirs string }{
		{"gmail.com", "mx", `^gmail\.com\s+MX preference = (\d+), mail exchanger = (\S+)$`},
		{"example.com", "ns", `^example\.com\s+nameserver = (\S+)$`},
		{"1.1.1.1", "ptr", `^1\.1\.1\.1\.in-addr\.arpa\s+name = (\S+)$`},
	} {
		fits := func(program func(...string) string) (got, want []string, ok bool) {
			for range 3 {
				b, _ := exec.Command("nslookup", "-type="+c.kind, c.name).Output()
				want = linesOf(string(b), c.theirs)
				got = linesOf(program(c.name, c.kind), of)
				slices.Sort(want)
				slices.Sort(got)
				if len(want) > 0 && slices.Equal(got, want) {
					return got, want, true
				}
			}
			return got, want, false
		}
		for _, target := range bothWindows {
			if got, want, ok := fits(programs[target]); len(want) == 0 {
				t.Logf("nslookup says nothing of %s %s here", c.name, c.kind)
			} else if !ok {
				t.Errorf("%s: %s %s is %q, and nslookup has %q", target, c.name, c.kind, got, want)
			}
		}
		// PLANTED: a server's preference read where its name is
		if c.kind == "mx" && planted.Due(t) {
			if _, want, ok := fits(exampleOf(t, "windows", "records", [3]string{"windns", "held.number(held.past(d, basetsd.POINTER_BYTES)) mod 65536", "held.number(d) mod 65536"})); ok && len(want) > 0 {
				t.Error("a preference read elsewhere is not seen")
			}
		}
	}
	if got := programs["windows"]("example.com", "ptr"); got != "records: no name, or no address\n" {
		t.Errorf("of a name that is no address, %q", got)
	}
}

// The fold of the cache comes to its end, 0, and has as many as the two functions called by hand.
func TestTheCacheIsFoldedToItsEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const src = `use win/print
use windows/wininet
fn raw(pattern ∈ String) where nulfree(pattern) {
    var b := array { 0 : _ ∈ 0..65535 }
    var n := 65536
    case wininet.FindFirstUrlCacheEntryA(pattern, b, n) {
        'none -> 0
        'some(h) -> {
            k = loop k = 1 { k >= 2^30 -> k; else -> { n := 65536; if wininet.FindNextUrlCacheEntryA(h, b, n) == 0 { k } else { again(k + 1) } } }
            ignore(wininet.FindCloseUrlCache(h))
            k
        }
    }
}
fn both(pattern ∈ String) where nulfree(pattern) {
    (bad, n) = wininet.cached(pattern, 0, fn(n, e) { if e.url != "" && n < 2^30 { n + 1 } else { n } })
    ignore(print.print_str(decimal(bad) ++ " " ++ (if n == raw(pattern) { "alike" } else { "apart" }) ++ " " ++ (if n > 2 { "some" } else { "few" })))
}
export fn main() { both("*.*"); both("visited:") }
`
	at := filepath.Join("..", "..", "targets")
	for _, target := range bothWindows {
		got, err := ran(t, target, src, "", "")
		if got = strings.Join(strings.Fields(got), " "); err != nil || !regexp.MustCompile(`^0 alike (some|few) 0 alike (some|few)$`).MatchString(got) {
			t.Errorf("%s: %v %q", target, err, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	if !strings.Contains(ranWith(t, at, src), "some") {
		t.Skip("the cache of this machine holds nothing to tell a fault by")
	}
	// PLANTED: the room not said again, which the entry before had made its own length
	if got := ranWith(t, changedTargets(t, "wininet", "r = step(acc, entry(p)); n := 65536; again", "r = step(acc, entry(p)); again"), src); strings.HasPrefix(got, "0 alike") {
		t.Errorf("a room not said again is not seen: %q", got)
	}
}
