//go:build windows

package build

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// THE FOURTEENTH STAGE (winfourteen-2026-12-27): the printers, whose handles are of their own kinds, and the three numbers CryptQueryObject writes. Nothing here prints, and no printer is changed.

// registered is a printer's value of the registry, where the spooler keeps what each one is.
func registered(t *testing.T, printer, value string) string {
	t.Helper()
	at, err := syscall.UTF16PtrFromString(`SYSTEM\CurrentControlSet\Control\Print\Printers\` + printer)
	if err != nil {
		t.Fatal(err)
	}
	var k syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, at, 0, syscall.KEY_READ, &k); err != nil {
		t.Fatal(err)
	}
	defer syscall.RegCloseKey(k)
	name, _ := syscall.UTF16PtrFromString(value)
	var b [1024]uint16
	n := uint32(len(b) * 2)
	if err := syscall.RegQueryValueEx(k, name, nil, nil, (*byte)(unsafe.Pointer(&b[0])), &n); err != nil {
		t.Fatal(err)
	}
	return syscall.UTF16ToString(b[:n/2])
}

// local is the names of the printers of this machine, by the registry.
func local(t *testing.T) (names []string) {
	t.Helper()
	at, _ := syscall.UTF16PtrFromString(`SYSTEM\CurrentControlSet\Control\Print\Printers`)
	var k syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, at, 0, syscall.KEY_READ, &k); err != nil {
		t.Skip("this Windows has no list of printers: ", err)
	}
	defer syscall.RegCloseKey(k)
	for i := uint32(0); ; i++ {
		var b [256]uint16
		n := uint32(len(b))
		if err := syscall.RegEnumKeyEx(k, i, &b[0], &n, nil, nil, nil, nil); err != nil {
			return names
		}
		names = append(names, syscall.UTF16ToString(b[:n]))
	}
}

// Each printer the registry has is told, by the driver and at the port it has there; one there is none of is said to be none, and is the status.
func TestThePrintersAreTheRegistrys(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	names := local(t)
	if len(names) == 0 {
		t.Skip("this machine has no printer")
	}
	for _, target := range bothWindows {
		exe := sysExe(t, "printers", target)
		out, status := ranThirteen(t, "", exe)
		if status != 0 {
			t.Fatalf("%s: status %d\n%s", target, status, out)
		}
		told := map[string][]string{}
		name := ""
		for _, l := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
			if !strings.HasPrefix(l, " ") {
				name = l
				told[name] = []string{}
			} else {
				told[name] = append(told[name], l)
			}
		}
		for _, n := range names {
			l := told[n]
			if len(l) < 4 {
				t.Fatalf("%s: %q is not told\n%s", target, n, out)
			}
			if by := "  by " + registered(t, n, "Printer Driver"); l[0] != by && !strings.HasPrefix(l[0], by+", version ") {
				t.Errorf("%s: %s: %q, and it is %q", target, n, l[0], by)
			}
			if at := "  at " + registered(t, n, "Port"); l[1] != at && !strings.HasPrefix(l[1], at+", ") {
				t.Errorf("%s: %s: %q, and it is %q", target, n, l[1], at)
			}
			if !strings.HasSuffix(l[len(l)-1], " bytes") && !strings.HasSuffix(l[3], " waiting") {
				t.Errorf("%s: %s: %q says nothing of its queue", target, n, l[3])
			}
		}
		if out, status := ranThirteen(t, "", exe, "no such printer", names[0]); status != 1 || !strings.HasPrefix(out, "no such printer: there is none\n"+names[0]+"\n  by ") {
			t.Errorf("%s: status %d\n%s", target, status, out)
		}
	}
}

// refusedOf compiles a program, and is what refuses it, "" where nothing does.
func refusedOf(t *testing.T, name, src string) string {
	t.Helper()
	at := filepath.Join(t.TempDir(), name+".oro")
	if err := os.WriteFile(at, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(filepath.Join("..", "..", "targets"), at, "windows", filepath.Join(t.TempDir(), name+".exe"), filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
		return err.Error()
	}
	return ""
}

// A PRINTER, A WATCH OVER ONE AND ITS SPOOL FILE ARE GIVEN UP, EACH BY ITS OWN FUNCTION, ONCE, AND THE LAST TWO BEFORE THE PRINTER (prose_kinds.tsv). The programs that do so compile, and each of the others is refused, by what it did.
func TestAPrinterAWatchAndASpoolFileAreGivenUp(t *testing.T) {
	const end, watch, file = "ignore(winspool.ClosePrinter(h))", "ignore(winspool.FindClosePrinterChangeNotification(w))", "ignore(winspool.CloseSpoolFileHandle(h, f))"
	over := func(some, none string) string {
		return "case winspool.FindFirstPrinterChangeNotification(h, winspool.PRINTER_CHANGE_JOB, 0) { 'some(w) -> { " + some + " }; 'none -> { " + none + " } }"
	}
	spool := func(some, none string) string {
		return "case winspool.GetSpoolFileHandle(h) { 'some(f) -> { " + some + " }; 'none -> { " + none + " } }"
	}
	wait := "ignore(synchapi.WaitForSingleObject_any(w, 0)); "
	for _, c := range []struct{ what, body, want string }{
		{"a printer closed", end, ""},
		{"a watch waited for and closed, then its printer", over(wait+watch, "()") + "; " + end, ""},
		{"a spool file closed, then its printer", spool(file, "()") + "; " + end, ""},
		{"a printer never closed", "()", "OpenPrinterA gives is not given up on every path"},
		{"a printer given to CloseHandle", "ignore(handleapi.CloseHandle(h))", "PRINTER"},
		{"a printer closed twice", end + "; " + end, "given up again"},
		{"a watch never closed", over(wait+"()", "()") + "; " + end, "ensure k ↦ hPrinter"},
		{"a watch given to FindCloseChangeNotification", over("ignore(fileapi.FindCloseChangeNotification(w))", "()") + "; " + end, "PRINTERCHANGE"},
		{"a watch closed after its printer", over(end+"; "+watch, end), "before"},
		{"a spool file never closed", spool("()", "()") + "; " + end, "GetSpoolFileHandle"},
		{"a spool file closed after its printer", spool(end+"; "+file, end), "after"},
	} {
		src := "use windows/fileapi\nuse windows/handleapi\nuse windows/synchapi\nuse windows/winspool\nexport fn main() () { (h0, r) = winspool.OpenPrinterA(\"Fax\", 'none); if r == 0 { () } else { case h0 { 'some(h) -> { " + c.body + " }; 'none -> () } } }\n"
		got := refusedOf(t, "handles", src)
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, and it is to be %q", c.what, got, c.want)
		}
		t.Logf("%s: %s", c.what, got)
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "examples", "win", "printers.oro"))
	if err != nil {
		t.Fatal(err)
	}
	line := "                ignore(winspool.ClosePrinter(h))\n"
	if n := strings.Count(string(src), line); n != 1 {
		t.Fatalf("the line is there %d times", n)
	}
	if got := refusedOf(t, "printers", strings.Replace(string(src), line, "", 1)); !strings.Contains(got, "OpenPrinterA") {
		t.Errorf("printers.oro without its ClosePrinter: %q", got)
	}
}

const asksWhat = `use os
use win/print
use windows/stringapiset
use windows/wincrypt
export fn main() {
    a = os.Args()
    if len(a) < 2 { () } else { p = a[1]; if !nulfree(p) { () } else {
        (enc, kind, form, store, message, ok) = wincrypt.CryptQueryObject_file(wincrypt.CERT_QUERY_OBJECT_FILE, stringapiset.wide(p), wincrypt.CERT_QUERY_CONTENT_FLAG_PKCS7_SIGNED_EMBED | wincrypt.CERT_QUERY_CONTENT_FLAG_PKCS7_SIGNED, wincrypt.CERT_QUERY_FORMAT_FLAG_ALL, 0)
        ignore(print.print_str(decimal(enc) ++ " " ++ decimal(kind) ++ " " ++ decimal(form) ++ " " ++ decimal(ok)))
        if ok == 0 { () } else { ignore(wincrypt.CryptMsgClose(message)); ignore(wincrypt.CertCloseStore(store, 0)) }
    } }
}
`

// The three numbers CryptQueryObject writes beside the store and the message, read by an Oroboros program and by a call of Go's: of a program that is signed, and of a file that is not, where they are 0.
func TestWhatCryptQueryObjectFoundIsSaid(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	at := filepath.Join(t.TempDir(), "asks.oro")
	if err := os.WriteFile(at, []byte(asksWhat), 0o644); err != nil {
		t.Fatal(err)
	}
	signed, plain := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), at
	query := syscall.NewLazyDLL("crypt32.dll").NewProc("CryptQueryObject")
	for _, target := range bothWindows {
		exe := filepath.Join(t.TempDir(), "asks.exe")
		if err := run(filepath.Join("..", "..", "targets"), at, target, exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{signed, plain} {
			p, err := syscall.UTF16PtrFromString(file)
			if err != nil {
				t.Fatal(err)
			}
			var enc, kind, form uint32
			r, _, _ := query.Call(1, uintptr(unsafe.Pointer(p)), 1024|256, 14, 0, uintptr(unsafe.Pointer(&enc)), uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&form)), 0, 0, 0)
			if (r != 0) != (file == signed) || r != 0 && enc == 0 {
				t.Fatalf("%s: %d %d %d %d by Go's call", file, enc, kind, form, r)
			}
			out, _ := ranThirteen(t, "", exe, file)
			if want := fmt.Sprintf("%d %d %d %d", enc, kind, form, r); strings.TrimSpace(out) != want {
				t.Errorf("%s: %s: %q, and it is %q", target, file, out, want)
			}
		}
	}
}

const readsOne = `use os
use result
use win/print
use windows/minwindef
use windows/wincrypt
fn at(years) (minwindef.FILETIME) { n = 116444736000000000 + years * 315576000000000; record { dwLowDateTime : n mod 2^32, dwHighDateTime : n / 2^32 mod 2^32 } }
export fn main() {
    a = os.Args()
    if len(a) < 2 { () } else { case os.ReadFile(a[1]) {
        result.'err(_) -> ()
        result.'ok(der) -> if len(der) > 65536 { () } else { case wincrypt.CertCreateCertificateContext(wincrypt.X509_ASN_ENCODING, der) {
            'none -> ()
            'some(c) -> {
                (bad, use) = wincrypt.key_usage(c)
                ignore(print.print_str("use " ++ decimal(bad) ++ " " ++ case use { 'none -> "none"; 'some(n) -> decimal(n) }))
                ignore(print.print_str("days " ++ decimal(wincrypt.valid_at(c, 'none)) ++ " " ++ decimal(wincrypt.valid_at(c, 'some(at(20)))) ++ " " ++ decimal(wincrypt.valid_at(c, 'some(at(230))))))
                case wincrypt.extension(c, "1.2.3.4") {
                    'none -> ignore(print.print_str("no such extension"))
                    'some(e) -> { (critical, b) = e; ignore(print.print_str((if critical { "critical " } else { "extension " }) ++ (loop i = 0, s = "" { i >= len(b) -> s; else -> again(i + 1, s ++ decimal(b[i]) ++ " ") }))) }
                }
                ignore(wincrypt.CertFreeCertificateContext('some(c)))
            }
        } }
    } }
}
`

// What a certificate's key is for, whether it is good at a time, and an extension of it, of certificates Go makes: one of two bytes of uses and a critical extension, one of one byte and one that need not be known, and one that says neither.
func TestWhatACertificateSaysOfItsKey(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	made := func(use x509.KeyUsage, more ...pkix.Extension) string {
		c := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: use, ExtraExtensions: more}
		der, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
		if err != nil {
			t.Fatal(err)
		}
		at := filepath.Join(t.TempDir(), "one.der")
		if err := os.WriteFile(at, der, 0o644); err != nil {
			t.Fatal(err)
		}
		return at
	}
	own := asn1.ObjectIdentifier{1, 2, 3, 4}
	at := filepath.Join(t.TempDir(), "reads.oro")
	if err := os.WriteFile(at, []byte(readsOne), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		exe := filepath.Join(t.TempDir(), "reads.exe")
		if err := run(filepath.Join("..", "..", "targets"), at, target, exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct{ der, want string }{
			{made(x509.KeyUsageKeyAgreement|x509.KeyUsageDecipherOnly, pkix.Extension{Id: own, Critical: true, Value: []byte{5, 0}}), "use 0 32776\ndays 0 -1 1\ncritical 5 0 \n"},
			{made(x509.KeyUsageDigitalSignature|x509.KeyUsageCertSign, pkix.Extension{Id: own, Value: []byte{4, 1, 9}}), "use 0 132\ndays 0 -1 1\nextension 4 1 9 \n"},
			{made(0), "use 0 none\ndays 0 -1 1\nno such extension\n"},
		} {
			if out, _ := ranThirteen(t, "", exe, c.der); out != c.want {
				t.Errorf("%s: %q, and it is %q", target, out, c.want)
			}
		}
	}
}

// Which of this machine's own groups the process acts for is what Windows says of a duplicate of its token to Go, and each group is told by its number; the status says it of the first, the administrators.
func TestWhichGroupsAProcessActsForIsSaid(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	api := syscall.NewLazyDLL("advapi32.dll")
	member := func(n uint32) bool {
		sid, err := syscall.StringToSid(fmt.Sprintf("S-1-5-32-%d", n))
		if err != nil {
			t.Fatal(err)
		}
		var is int32
		if r, _, err := api.NewProc("CheckTokenMembership").Call(0, uintptr(unsafe.Pointer(sid)), uintptr(unsafe.Pointer(&is))); r == 0 {
			t.Fatal(err)
		}
		return is != 0
	}
	for _, target := range bothWindows {
		out, status := ranThirteen(t, "", sysExe(t, "belongs", target))
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if len(lines) < 3 || (status == 0) != member(544) || status > 1 {
			t.Fatalf("%s: status %d\n%s", target, status, out)
		}
		for _, l := range lines {
			_, l, _ = strings.Cut(l, ", S-1-5-32-")
			var n uint32
			var is string
			if _, err := fmt.Sscanf(l, "%d: %s", &n, &is); err != nil || is != map[bool]string{true: "yes", false: "no"}[member(n)] {
				t.Errorf("%s: %q, and it is %v", target, l, member(n))
			}
		}
		if !strings.Contains(out, "S-1-5-32-545: yes\n") { // whoever runs this is a user
			t.Errorf("%s: %s", target, out)
		}
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "examples", "win", "belongs.oro"))
	if err != nil {
		t.Fatal(err)
	}
	const end = "r = f(s); securitybaseapi.FreeSid(s); r"
	if n := strings.Count(string(src), end); n != 1 {
		t.Fatalf("the line is there %d times", n)
	}
	for new, want := range map[string]string{
		"f(s)":                             "AllocateAndInitializeSid gives is not given up on every path",
		"securitybaseapi.FreeSid(s); f(s)": "after",
		"r = f(s); securitybaseapi.FreeSid(s); securitybaseapi.FreeSid(s); r": "given up again",
	} {
		if got := refusedOf(t, "belongs", strings.Replace(string(src), end, new, 1)); !strings.Contains(got, want) {
			t.Errorf("%s: %q, and it is to be %q", new, got, want)
		}
	}
}

const readsAList = `use win/print
use windows/sddl
use windows/securitybaseapi
fn told(text ∈ String) where nulfree(text) {
    (made, _, ok) = sddl.ConvertStringSecurityDescriptorToSecurityDescriptorA(text, 1)
    if ok == 0 { ignore(print.print_str("no descriptor")) } else { case made {
        'none -> ()
        'some(d) -> {
            (bad, listed, s) = securitybaseapi.dacl(d, "", fn(s, e) { s ++ " " ++ decimal(e.kind) ++ "/" ++ decimal(e.mask) ++ "/" ++ case e.sid { 'none -> "?"; 'some(b) -> sddl.sid(b) } })
            ignore(print.print_str(decimal(bad) ++ (if listed { " a list" ++ s } else { " no list" })))
        }
    } }
}
export fn main() { told("D:(D;;FR;;;BG)(A;;FA;;;SY)"); told("D:"); told("O:SY") }
`

// The access list in a descriptor, read there: its entries in their order, one of none, which lets nobody in, and none at all, which lets everybody.
func TestTheListInADescriptorIsRead(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	at := filepath.Join(t.TempDir(), "list.oro")
	if err := os.WriteFile(at, []byte(readsAList), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		exe := filepath.Join(t.TempDir(), "list.exe")
		if err := run(filepath.Join("..", "..", "targets"), at, target, exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
			t.Fatal(err)
		}
		if out, _ := ranThirteen(t, "", exe); out != "0 a list 1/1179785/S-1-5-32-546 0/2032127/S-1-5-18\n0 a list\n0 no list\n" {
			t.Errorf("%s: %q", target, out)
		}
	}
}
