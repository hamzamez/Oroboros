//go:build windows

package stdlib

import (
	"cmp"
	"debug/pe"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/hamzamez/oroboros/cmd/build"
)

// THE THIRD STAGE'S PROGRAMS (winthree-2026-12-24): each family of functions a person's rows opened has a console program in examples/win, built for both windows and run, its answer held to
// something that is not the program: Go's own calls, a law, or a count by hand.
func ranWin(t *testing.T, name, target string, args ...string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	exe := filepath.Join(t.TempDir(), name+".exe")
	at := func(p string) string { return filepath.Join(root, p) }
	if err := build.Run(build.Options{Targets: at("targets"), Path: at("lib"), Src: at("examples/win/" + name + ".oro"), Target: target, Out: exe, Notes: io.Discard}); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, args...)
	c.Dir = t.TempDir()
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", target, err, b)
	}
	return string(b)
}

var bothWindows = []string{"windows", "windows32"}

// A descriptor read and written again is itself, its SIDs are of the accounts Go says, and its length is its layout's: 20 bytes, 8 and 4 for each part of a SID, and a list's 8 and its entry's 8 and a SID.
func TestAnOwnerIsGosAccount(t *testing.T) {
	account := func(s string) string {
		sid, err := syscall.StringToSid(s)
		if err != nil {
			t.Fatal(err)
		}
		name, domain, _, err := sid.LookupAccount("")
		if err != nil {
			t.Fatal(err)
		}
		return s + ", " + domain + `\` + name
	}
	const all, none = "O:BAG:SYD:(A;;FA;;;WD)", "O:S-1-5-21-1-2-3-4D:"
	want := fmt.Sprintf("%d bytes, revision 1, control 32772, length %[1]d\nowner: %s\ngroup: %s\nwritten: %s\n", 20+16+12+8+8+12, account("S-1-5-32-544"), account("S-1-5-18"), all) +
		fmt.Sprintf("%d bytes, revision 1, control 32772, length %[1]d\nowner: S-1-5-21-1-2-3-4, an account of nobody\ngroup: none\nwritten: %s\n", 20+28+8, none) + "nonsense: no descriptor\n"
	for _, target := range bothWindows {
		if got := ranWin(t, "owner", target, all, none, "nonsense"); got != want {
			t.Errorf("%s:\n%s\nand not\n%s", target, got, want)
		}
	}
}

// GDI's pixels are counted by hand: a rectangle's sides, 1 + 2 + … + 40 for the triangle, and half of the bitmap.
func TestInkIsItsShapesArea(t *testing.T) {
	want := fmt.Sprintf("a rectangle of 30 by 20: %[1]d\na triangle whose legs are 40: %[2]d\nthe same by its three points: %[2]d\nthe half that is not clipped: %[3]d\nthe modes: map 1, polygon 1, raster 13\nnearest to dark red, dark blue and gray: 1, 2, 0\n", 30*20, 40*41/2, 50*80)
	for _, target := range bothWindows {
		if got := ranWin(t, "ink", target); got != want {
			t.Errorf("%s:\n%s\nand not\n%s", target, got, want)
		}
	}
}

// What the host spells: a UUID and a binding are what they were made of, SHA-1's identifier is RFC 3279's, and LDAP's 0 and 49 are RFC 4511's success and invalidCredentials.
func TestWhatWindowsSpells(t *testing.T) {
	const uuid = "6b29fc40-ca47-1067-b31d-00dd010662da"
	want := "a UUID: " + uuid + "\na binding: " + uuid + "@ncacn_ip_tcp:127.0.0.1[135]\nSHA-256: none\nSHA-1: 1.3.14.3.2.26\nLDAP's 0: Success\nLDAP's 49: Invalid Credentials\na name: CN=JeffSmith, OU=Sales, O=Fabrikam\n"
	for _, target := range bothWindows {
		if got := ranWin(t, "spelled", target); got != want {
			t.Errorf("%s:\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestWhatWindowsAnswersOfANumber runs functions whose directions and counts a person read on their pages: each answer is reckoned here.
func TestWhatWindowsAnswersOfANumber(t *testing.T) {
	const m = 1<<31 - 1
	var converters uint32 // ACM_METRIC_COUNT_DRIVERS, 1: the count itself, where the program is called with each
	if r, _, _ := syscall.NewLazyDLL("msacm32.dll").NewProc("acmMetrics").Call(0, 1, uintptr(unsafe.Pointer(&converters))); r != 0 {
		t.Fatalf("acmMetrics: %d", r)
	}
	lehmer := (1*0x7FFFFFED + 0x7FFFFFC3) % m // RtlUniform's, its page: D.H. Lehmer's of 1948
	want := fmt.Sprintf("seconds since 1970: 1\nafter 1: %d\nalike to: 20\nhidden, alike to a zero-based count: 0\nshown, the last byte: 31\na color: %d\nbytes a second: %d\nconverters: %d\nbytes of a picture: %d\nletters of its folder: %d\nhas a heap: 1\n", lehmer, 0x123456, 44100*1*8/8, converters, 4*3*4, len(os.Getenv("SystemRoot")))
	for _, target := range bothWindows {
		if got := ranWin(t, "asked", target); got != want {
			t.Errorf("%s: asked says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestTheMachinesOwnAddressIsGos holds records with fields of bits and addresses in unions to Go's reading of the same interface; a DCB's bits are what its words ask, fOutxCtsFlow the third and fDtrControl
// the fifth and sixth (winbase.h).
func TestTheMachinesOwnAddressIsGos(t *testing.T) {
	one, err := net.InterfaceByIndex(1)
	if err != nil {
		t.Skip(err)
	}
	as, err := one.Addrs()
	if err != nil {
		t.Fatal(err)
	}
	prefix := -1
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(net.IPv4(127, 0, 0, 1)) {
			prefix, _ = n.Mask.Size()
		}
	}
	const loopback = 24 // IF_TYPE_SOFTWARE_LOOPBACK, IANA's softwareLoopback
	want := fmt.Sprintf("its kind: %d\nits name: loopback_0\n127.0.0.1's prefix: %d\nbits a second: 9600\nbits a byte: 7\nparity, 2 even: 2\n", loopback, prefix) +
		"held by the other end, bit 2: 1\ntold by a character, bit 8: 0\nits own end ready, bits 4 and 5: 1\n"
	for _, target := range bothWindows {
		if got := ranWin(t, "loopback", target); got != want {
			t.Errorf("%s: loopback says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestAPictureIsItsDots puts a picture on a bitmap and reads it back: x over 16 columns, y over 12 rows and x·y sum to 12·T(15), 16·T(11) and T(15)·T(11), and each four times where it is drawn twice as large.
func TestAPictureIsItsDots(t *testing.T) {
	tri := func(n int) int { return n * (n + 1) / 2 }
	b, g, r := 12*tri(15), 16*tri(11), tri(15)*tri(11)
	want := fmt.Sprintf("rows set: 12\nrows read: 12\n  blue: %d\n  green: %d\n  red: %d\nrows drawn: 12\nrows read: 24\n  blue: %d\n  green: %d\n  red: %d\n", b, g, r, 4*b, 4*g, 4*r)
	for _, target := range bothWindows {
		if got := ranWin(t, "picture", target); got != want {
			t.Errorf("%s: picture says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestAScreenGivesBackWhatIsWritten writes a console's second buffer, which no one sees, and reads it.
func TestAScreenGivesBackWhatIsWritten(t *testing.T) {
	want := fmt.Sprintf("written: 8\nthe cursor's column: 8\nread: oroboros\na box written: 1\na box read: 1\nits letters: %d\nits colors: %d\n", 12*'A'+66, 12*16+66)
	for _, target := range bothWindows {
		if got := ranWin(t, "screen", target); got == "no console\n" {
			t.Skip("no console")
		} else if got != want {
			t.Errorf("%s: screen says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestTheDisplaysAreAsTheyAreLit holds the first display's picture, read out of the bytes QueryDisplayConfig fills, to what the screen's own device context says of its dots.
func TestTheDisplaysAreAsTheyAreLit(t *testing.T) {
	user, gdi := syscall.NewLazyDLL("user32.dll"), syscall.NewLazyDLL("gdi32.dll")
	dc, _, _ := user.NewProc("GetDC").Call(0)
	if dc == 0 {
		t.Skip("no screen")
	}
	defer user.NewProc("ReleaseDC").Call(0, dc)
	caps := gdi.NewProc("GetDeviceCaps")
	w, _, _ := caps.Call(dc, 118) // DESKTOPHORZRES and DESKTOPVERTRES, wingdi.h: dots, whatever a process is told of its scale
	h, _, _ := caps.Call(dc, 117)
	want := fmt.Sprintf("a picture of %dx%d at 0,0\n", w, h)
	for _, target := range bothWindows {
		if got := ranWin(t, "displays", target); strings.HasPrefix(got, "no answer") {
			t.Skip(got) // a session with no display of its own
		} else if !strings.Contains(got, want) {
			t.Errorf("%s: displays says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestWhatIsWellFormedIsGos asks Go's reader of XML of the same four texts; that an attribute is written once, a constraint of XML 1.0 (3.1), Go's reader does not ask, and it is asked here.
func TestWhatIsWellFormedIsGos(t *testing.T) {
	want := ""
	for _, s := range []string{"<a><b c='1'>x</b></a>", "<a><b>x</a></b>", "<a>&amp;&#233;</a>", "<a c='1' c='2'/>"} {
		says := "well-formed"
		for d := xml.NewDecoder(strings.NewReader(s)); ; {
			k, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				says = "refused"
				break
			}
			if e, ok := k.(xml.StartElement); ok {
				seen := map[xml.Name]bool{}
				for _, a := range e.Attr {
					if seen[a.Name] {
						says = "refused"
					}
					seen[a.Name] = true
				}
			}
		}
		want += s + ": " + says + "\n"
	}
	for _, target := range bothWindows {
		if got := ranWin(t, "wellformed", target); got != want {
			t.Errorf("%s: wellformed says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestALesserTokenKeepsOnePrivilege holds the count of a process's privileges to Go's own reading of its token; DISABLE_MAX_PRIVILEGE leaves one, SeChangeNotifyPrivilege, 23, which every account has on, and none but the system's has SeTcbPrivilege, 7.
func TestALesserTokenKeepsOnePrivilege(t *testing.T) {
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatal(err)
	}
	defer tok.Close()
	b := make([]byte, 4096)
	var n uint32
	if err := syscall.GetTokenInformation(tok, 3, &b[0], uint32(len(b)), &n); err != nil { // TokenPrivileges
		t.Fatal(err)
	}
	want := fmt.Sprintf("this process: %d, through folders 1, as the system 0\nthe lesser token: 1, through folders 1, as the system 0\n", b[0])
	for _, target := range bothWindows {
		if got := ranWin(t, "lesser", target); got != want {
			t.Errorf("%s: lesser says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// TestAQuestionsAnswerIsItsRows asks ODBC's driver for text files, where the machine has it, of a file written here: the rows a filter and an order of Go's choose.
func TestAQuestionsAnswerIsItsRows(t *testing.T) {
	type person struct {
		name, town string
		age        int
	}
	folk := []person{{"Ada", "London", 36}, {"Alan", "Wilmslow", 41}, {"Emmy", "", 53}, {"Kurt", "Princeton", 71}, {"Zoë", "Köln", 44}}
	file, dir := "name,age,town\r\n", t.TempDir()
	for _, p := range folk {
		file += fmt.Sprintf("%s,%d,%s\r\n", p.name, p.age, p.town)
	}
	if err := os.WriteFile(filepath.Join(dir, "people.csv"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "schema.ini"), []byte("[people.csv]\r\nFormat=CSVDelimited\r\nCharacterSet=65001\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(folk, func(a, b person) int { return b.age - a.age })
	want, n := "", 0
	for _, p := range folk {
		if p.age > 40 {
			n++
			want += fmt.Sprintf("%s|%d|%s\n", p.name, p.age, cmp.Or(p.town, "null"))
		}
	}
	want += fmt.Sprintf("%d rows\n", n)
	asked := 0
	for _, target := range bothWindows {
		got := ranWin(t, "query", target, "Driver={Microsoft Access Text Driver (*.txt, *.csv)};Dbq="+dir+";Extensions=csv;", "select name, age, town from people.csv where age > 40 order by age desc")
		if strings.Contains(got, "no default driver specified") { // a driver is of one word's size, and Office brings one
			continue
		}
		asked++
		if got != want {
			t.Errorf("%s: query says\n%s\nand not\n%s", target, got, want)
		}
	}
	if asked == 0 {
		t.Skip("no driver of text files")
	}
}

// TestAnImageInMemoryIsItsFile holds the headers a program reads out of its own memory to those Go reads in the file it was started from, and who began it to this process.
func TestAnImageInMemoryIsItsFile(t *testing.T) {
	for _, target := range bothWindows {
		got := ranWin(t, "image", target)
		path, rest, _ := strings.Cut(got, "\n")
		f, err := pe.Open(path)
		if err != nil {
			t.Errorf("%s: %v\n%s", target, err, got)
			continue
		}
		var entry uint32
		switch h := f.OptionalHeader.(type) {
		case *pe.OptionalHeader64:
			entry = h.AddressOfEntryPoint
		case *pe.OptionalHeader32:
			entry = h.AddressOfEntryPoint
		}
		want := fmt.Sprintf("bytes read: 1024\nmachine: %d\nsections: %d\nlinked at: %d\nwhere it begins: %d\nread at 0: 0\nthis process: 1\nbegun by: %d\n", f.Machine, len(f.Sections), f.TimeDateStamp, entry, os.Getpid())
		f.Close()
		if rest != want {
			t.Errorf("%s: image says\n%s\nand not\n%s", target, rest, want)
		}
	}
}

// TestTheWayThereIsGos asks Go which address a socket bound to each destination speaks from, for which nothing is sent, and which interface has it. 192.0.2.1 is TEST-NET-1 (RFC 5737), of nobody.
func TestTheWayThereIsGos(t *testing.T) {
	to := []string{"127.0.0.1", "192.0.2.1", "::1", "no address of any"}
	want := ""
	for _, a := range to {
		says := "no address"
		if net.ParseIP(a) != nil {
			says = "no way there"
			if c, err := net.Dial("udp", net.JoinHostPort(a, "9")); err == nil {
				ip := c.LocalAddr().(*net.UDPAddr).IP
				c.Close()
				is, err := net.Interfaces()
				if err != nil {
					t.Fatal(err)
				}
				for _, i := range is {
					as, _ := i.Addrs()
					for _, x := range as {
						if n, ok := x.(*net.IPNet); ok && n.IP.Equal(ip) {
							says = fmt.Sprintf("%s by %d", ip, i.Index)
						}
					}
				}
			}
		}
		want += a + ": " + says + "\n"
	}
	for _, target := range bothWindows {
		if got := ranWin(t, "route", target, to...); got != want {
			t.Errorf("%s: route says\n%s\nand not\n%s", target, got, want)
		}
	}
}
