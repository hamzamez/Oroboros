//go:build windows

package build

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// THE TWELFTH STAGE (wintwelve-2026-12-27): three programs over what had no owner, a process's debug events, a pseudoconsole and a chain of certificates, each held to what the test made itself.

const twelveChild = "OROBOROS_TEST_TWELVE_CHILD"

// TestTwelveChild is a process other tests start, this test's own binary, and no test.
func TestTwelveChild(t *testing.T) {
	switch os.Getenv(twelveChild) {
	case "console": // says whether each of its three is a console, writes 20,000 lines, and ends with 5
		s := ""
		for _, h := range []syscall.Handle{syscall.Stdin, syscall.Stdout, syscall.Stderr} {
			var mode uint32
			s += fmt.Sprint(syscall.GetConsoleMode(h, &mode) == nil, " ")
		}
		fmt.Println("consoles", s+"end")
		for i := range 20000 {
			fmt.Println("line", i, "ends")
		}
		os.Exit(5)
	case "ends":
		os.Exit(9)
	}
}

// ranTwelve runs a program with a child's part in its environment, a minute at most: its output, its errors and its status.
func ranTwelve(t *testing.T, part, exe string, args ...string) (string, string, int) {
	t.Helper()
	c := exec.Command(exe, args...)
	c.Env = append(os.Environ(), twelveChild+"="+part)
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	late := time.AfterFunc(time.Minute, func() { c.Process.Kill() })
	defer late.Stop()
	if err := c.Wait(); err != nil {
		if _, exit := err.(*exec.ExitError); !exit {
			t.Fatal(err)
		}
	}
	return out.String(), errs.String(), c.ProcessState.ExitCode()
}

// A command's processes, by cmd.exe that starts another: each one's program, the libraries each loads and how each ended, the first's status the program's own. A fault nobody caught is told, and the process's end is that fault.
func TestACommandsProcessesAreTraced(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	windows := os.Getenv("SystemRoot")
	for _, target := range bothWindows {
		exe := sysExe(t, "traced", target)
		folder := "System32"
		if target == "windows32" { // which may trace a program of 32 bits alone
			folder = "SysWOW64"
		}
		cmd := filepath.Join(windows, folder, "cmd.exe")
		_, said, status := ranTwelve(t, "", exe, cmd, "/c", cmd, "/c", "exit", "3", "&", "exit", "7")
		if status != 7 {
			t.Fatalf("%s: status %d, and the command's is 7\n%s", target, status, said)
		}
		starts, ends, loads := linesOf(said, `^(\d+) starts (.*)$`), linesOf(said, `^(\d+) ends with (.*)$`), linesOf(said, `^(\d+) loads (.*)$`)
		if len(starts) != 2 || len(ends) != 2 {
			t.Fatalf("%s: two processes, and it says\n%s", target, said)
		}
		first, _, _ := strings.Cut(starts[0], " ")
		second, _, _ := strings.Cut(starts[1], " ")
		for i, who := range []string{first, second} {
			if !strings.EqualFold(starts[i], who+" "+cmd) {
				t.Errorf("%s: %q, and it is %s", target, starts[i], cmd)
			}
			for _, dll := range []string{"ntdll.dll", "kernel32.dll"} {
				if !slices.ContainsFunc(loads, func(l string) bool { return strings.EqualFold(l, who+" "+filepath.Join(windows, folder, dll)) }) {
					t.Errorf("%s: %s of %s is loaded by every process, and not said of %s", target, dll, folder, who)
				}
			}
		}
		if ends[0] != second+" 3" || ends[1] != first+" 7" {
			t.Errorf("%s: %q, and the second ends with 3 before the first with 7", target, ends)
		}
		if _, said, status := ranTwelve(t, "", exe, "no-such-program"); status != 125 || said != "traced: not started, error 2\n" {
			t.Errorf("%s: a command that is not there: %d, %q", target, status, said)
		}
		if target == "windows" {
			crash := filepath.Join(t.TempDir(), "crash.exe")
			src := filepath.Join(t.TempDir(), "crash.c")
			if err := os.WriteFile(src, []byte("int start(void) { return *(volatile int *)16; }\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			clang := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe")
			if out, err := exec.Command(clang, "--target=x86_64-pc-windows-msvc", "-O1", "-fuse-ld=lld", "-nostdlib", "-Wl,-entry:start", "-Wl,-subsystem:console", src, "-o", crash).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			_, said, status := ranTwelve(t, "", exe, crash)
			if !regexp.MustCompile(`(?m)^\d+ stops, 0xc0000005, `).MatchString(said) || uint32(status) != 0xc0000005 {
				t.Errorf("%s: a program that reads what it may not: status %#x\n%s", target, uint32(status), said)
			}
		}
	}
}

// A command on a pseudoconsole: what it takes for its input, output and errors are consoles though this test's are pipes, every line it writes is shown and kept alike, and its status is the program's.
func TestACommandIsRecordedOnAConsole(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	for _, target := range bothWindows {
		exe := sysExe(t, "recorded", target)
		file := filepath.Join(t.TempDir(), "said.txt")
		out, errs, status := ranTwelve(t, "console", exe, file, os.Args[0], "-test.run=^TestTwelveChild$")
		if status != 5 || errs != "" {
			t.Fatalf("%s: status %d, and the command's is 5\n%s", target, status, errs)
		}
		kept, err := os.ReadFile(file)
		if err != nil || string(kept) != out {
			t.Errorf("%s: %d bytes are kept and %d shown (%v)", target, len(kept), len(out), err)
		}
		if !strings.Contains(out, "consoles true true true end") {
			t.Errorf("%s: %.200q", target, out)
		}
		if n := len(regexp.MustCompile(`line \d+ ends`).FindAllString(out, -1)); n != 20000 || !strings.Contains(out, "line 19999 ends") {
			t.Errorf("%s: %d lines of 20000", target, n)
		}
		if _, errs, status := ranTwelve(t, "", exe, file, "no-such-program"); status != 125 || errs != "recorded: not started, error 2\n" {
			t.Errorf("%s: a command that is not there: %d, %q", target, status, errs)
		}
	}
	// the same child without a console, so that the test can tell the two apart
	c := exec.Command(os.Args[0], "-test.run=^TestTwelveChild$")
	c.Env = append(os.Environ(), twelveChild+"=console")
	if out, _ := c.Output(); !bytes.Contains(out, []byte("consoles false false")) {
		t.Errorf("the child's output is a pipe, and it says %.60q", out)
	}
}

// A chain of the test's own making: each certificate's name and days as Go wrote them, the certificate asked about first and its root last; and what is wrong with it. A root of the machine's own, good today, is trusted.
func TestWhoVouchesForACertificateIsWhoSignedIt(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	type made struct {
		cert *x509.Certificate
		key  *ecdsa.PrivateKey
		der  []byte
	}
	now := time.Now().UTC().Truncate(time.Second)
	serial := int64(0)
	make_ := func(name string, ca bool, from, until time.Time, by *made) *made {
		t.Helper()
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		serial++
		c := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: from, NotAfter: until, BasicConstraintsValid: true, IsCA: ca, KeyUsage: x509.KeyUsageDigitalSignature}
		if ca {
			c.KeyUsage = x509.KeyUsageCertSign
		}
		m := &made{c, key, nil}
		if by == nil {
			by = m
		}
		if m.der, err = x509.CreateCertificate(rand.Reader, c, by.cert, &key.PublicKey, by.key); err != nil {
			t.Fatal(err)
		}
		return m
	}
	year := 365 * 24 * time.Hour
	root := make_("Oroboros test root", true, now.Add(-3*year), now.Add(9*year), nil)
	middle := make_("Oroboros test between", true, now.Add(-2*year), now.Add(5*year), root)
	leaf := make_("leaf.example", false, now.Add(-year), now.Add(year), middle)
	old := make_("old.example", false, now.Add(-year), now.Add(-year/2), middle)
	dir := t.TempDir()
	put := func(name string, asPEM bool, cs ...[]byte) string {
		var b bytes.Buffer
		for _, c := range cs {
			if asPEM {
				b.WriteString("a certificate:\r\n")
				pem.Encode(&b, &pem.Block{Type: "CERTIFICATE", Bytes: c})
			} else {
				b.Write(c)
			}
		}
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return f
	}
	line := func(c *x509.Certificate, wrong string) string {
		return c.Subject.CommonName + ", " + c.NotBefore.UTC().Format(time.DateOnly) + " to " + c.NotAfter.UTC().Format(time.DateOnly) + wrong + "\n"
	}
	broken := slices.Clone(leaf.der)
	broken[len(broken)-1] ^= 1
	const strange = ": a root this machine does not trust"
	cases := []struct {
		what, want string
		status     int
		files      []string
	}{
		{"a chain in one file", line(leaf.cert, "") + line(middle.cert, "") + line(root.cert, strange) + "not trusted" + strange + "\n", 1, []string{put("all.pem", true, leaf.der, middle.der, root.der)}},
		{"a chain in three files, not in order", line(leaf.cert, "") + line(middle.cert, "") + line(root.cert, strange) + "not trusted" + strange + "\n", 1, []string{put("leaf.der", false, leaf.der), put("root.der", false, root.der), put("middle.pem", true, middle.der)}},
		{"one whose issuer is not here", line(leaf.cert, "") + "not trusted: who vouches for it is not here\n", 1, []string{put("alone.pem", true, leaf.der)}},
		{"one past its days", line(old.cert, ": not good today") + line(middle.cert, "") + line(root.cert, strange) + "not trusted: not good today, a root this machine does not trust\n", 1, []string{put("old.pem", true, old.der, middle.der, root.der)}},
		{"one that is not as it was signed", line(leaf.cert, ": its signature is not its issuer's") + line(middle.cert, "") + line(root.cert, strange) + "not trusted: its signature is not its issuer's, a root this machine does not trust\n", 1, []string{put("broken.pem", true, broken, middle.der, root.der)}},
		{"no certificate", "", 2, []string{put("none.pem", false, []byte("nothing of the kind"))}},
	}
	// the first of the machine's roots that is good today, signed by itself and named in ASCII
	name, _ := syscall.UTF16PtrFromString("ROOT")
	store, err := syscall.CertOpenSystemStore(0, name)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CertCloseStore(store, 0)
	found := false
	for c, _ := syscall.CertEnumCertificatesInStore(store, nil); c != nil; c, _ = syscall.CertEnumCertificatesInStore(store, c) {
		b := slices.Clone(unsafe.Slice(c.EncodedCert, c.Length))
		x, err := x509.ParseCertificate(b)
		if err != nil || found || x.Subject.CommonName == "" || now.Before(x.NotBefore) || now.After(x.NotAfter) || x.CheckSignature(x.SignatureAlgorithm, x.RawTBSCertificate, x.Signature) != nil {
			continue
		}
		found = true
		cases = append(cases, struct {
			what, want string
			status     int
			files      []string
		}{"a root of this machine's", line(x, "") + "trusted\n", 0, []string{put("ours.der", false, b)}})
	}
	if !found {
		t.Error("this machine has no root good today, so nothing trusted is asked about")
	}
	for _, target := range bothWindows {
		exe := sysExe(t, "vouched", target)
		for _, c := range cases {
			out, errs, status := ranTwelve(t, "", exe, c.files...)
			if status != c.status || c.want != "" && out != c.want {
				t.Errorf("%s, %s: status %d of %d\n%s%swant\n%s", target, c.what, status, c.status, out, errs, c.want)
			}
		}
	}
}

// WHAT IS GIVEN IS GIVEN UP, ONCE (prose_twelve.tsv): each program without one of its ends, or with one too many, is refused, and names what was given or taken. The store is asked of `roots`, whose `main`
// returns: `vouched` ends by ExitProcess of a status it computed, which is read as a stop, and a stop owes nothing (ADR 0302).
func TestAConsoleAChainAndAnEventsFileAreGivenUp(t *testing.T) {
	for _, c := range []struct{ what, name, old, new, want string }{
		{"an event's file left open", "traced", "            ignore(handleapi.CloseHandle(f))\n", "", "file_at"},
		{"a console never closed", "recorded", "        consoleapi.ClosePseudoConsole(pc)\n", "", "CreatePseudoConsole"},
		{"a process on a console never closed", "recorded", "ignore(handleapi.CloseHandle(process)); code }", "code }", "started"},
		{"a chain never freed", "vouched", "            wincrypt.CertFreeCertificateChain(chain)\n", "", "CertGetCertificateChain"},
		{"a certificate never freed", "vouched", "ignore(wincrypt.CertFreeCertificateContext('some(c))); r }", "r }", "CertCreateCertificateContext"},
		{"a store never closed", "roots", "            ignore(wincrypt.CertCloseStore('some(s), 0))\n", "", "CertOpenSystemStoreA"},
		{"a chain read after its end", "vouched", "            (wrong, _) = wincrypt.trust(chain)\n", "            wincrypt.CertFreeCertificateChain(chain)\n            (wrong, _) = wincrypt.trust(chain)\n", "CertFreeCertificateChain"},
		{"a chain's own certificate freed", "vouched", "                (from, until) = wincrypt.validity(c)\n", "                (from, until) = wincrypt.validity(c)\n                ignore(wincrypt.CertFreeCertificateContext('some(c)))\n", "CertFreeCertificateContext"},
	} {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", "win", c.name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(src), c.old); n != 1 {
			t.Fatalf("%s: the line is there %d times", c.what, n)
		}
		at := filepath.Join(t.TempDir(), c.name+".oro")
		if err := os.WriteFile(at, []byte(strings.Replace(string(src), c.old, c.new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		err = run(filepath.Join("..", "..", "targets"), at, "windows", filepath.Join(t.TempDir(), c.name+".exe"), filepath.Join("..", "..", "lib"), false, false, "")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, and it is refused by %s", c.what, err, c.want)
		} else {
			t.Logf("%s: %v", c.what, err)
		}
	}
}
