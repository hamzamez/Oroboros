//go:build windows

package build

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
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
	"time"
	"unicode/utf16"
	"unsafe"
)

// THE FOURTH STAGE'S PROGRAMS (winfour-2026-12-24): a text Windows takes and answers in UTF-16, and areas no program had used. Each is built for both windows and run, its answer held to something that is
// not the program, as winthree's are.

// forWindows is a program built once for each windows, run as often as is asked.
type forWindows map[string]string

func forBoth(t *testing.T, name string) forWindows {
	t.Helper()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	b := forWindows{}
	at := func(p string) string { return filepath.Join("..", "..", p) }
	for _, target := range bothWindows {
		b[target] = filepath.Join(t.TempDir(), name+".exe")
		if err := Run(Options{Targets: at("targets"), Path: at("lib"), Src: at("examples/win/" + name + ".oro"), Target: target, Out: b[target], Notes: io.Discard}); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func (b forWindows) run(t *testing.T, target string, args ...string) string {
	t.Helper()
	c := exec.Command(b[target], args...)
	c.Dir = t.TempDir()
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", target, err, out)
	}
	return string(out)
}

func (b forWindows) says(t *testing.T, want string, args ...string) {
	t.Helper()
	for _, target := range bothWindows {
		if got := b.run(t, target, args...); got != want {
			t.Errorf("%s: of %q it says\n%s\nand not\n%s", target, args, got, want)
		}
	}
}

func unitsOf(s string) string {
	var b []string
	for _, u := range utf16.Encode([]rune(s)) {
		b = append(b, fmt.Sprintf("%04X", u))
	}
	return strings.Join(b, " ")
}

// Two spellings of é (UAX 15's own example) are one text in form C, a capital apart is told, and a letter past U+FFFF is two units.
func TestTwoSpellingsAreOneText(t *testing.T) {
	program := forBoth(t, "alike")
	one, two := "\u00e9\U0001d11e.txt", "e\u0301\U0001d11e.txt"
	for _, c := range []struct{ a, b, ca, cb, verdict string }{
		{one, two, one, one, "one text, spelled in two ways"},
		{one, one, one, one, "one name"},
		{two, strings.ToUpper(one), one, strings.ToUpper(one), "one text but for its capitals"},
		{one, "e.txt", one, "e.txt", "two texts"},
	} {
		program.says(t, fmt.Sprintf("the first: %s\nthe second: %s\ncomposed: %s\ncomposed: %s\n%s\n", unitsOf(c.a), unitsOf(c.b), unitsOf(c.ca), unitsOf(c.cb), c.verdict), c.a, c.b)
	}
}

// The names are IANA's test domain and Punycode's usual example; a space is in no name of a host.
func TestADomainsNameIsItsAsciiAndBack(t *testing.T) {
	program := forBoth(t, "domain")
	program.says(t, "b\u00fccher.example: asked for as xn--bcher-kva.example, shown as b\u00fccher.example\n"+
		"xn--bcher-kva.example: asked for as xn--bcher-kva.example, shown as b\u00fccher.example\n"+
		"\u4f8b\u3048.\u30c6\u30b9\u30c8: asked for as xn--r8jz45g.xn--zckzah, shown as \u4f8b\u3048.\u30c6\u30b9\u30c8\n"+
		"example.com: asked for as example.com, shown as example.com\n"+
		"a b: no name of a domain, error 123\n",
		"b\u00fccher.example", "xn--bcher-kva.example", "\u4f8b\u3048.\u30c6\u30b9\u30c8", "example.com", "a b")
}

// The order is one whatever order the names are given in.
func TestNamesAreInExplorersOrder(t *testing.T) {
	program := forBoth(t, "natural")
	want := []string{"a", "\u00e9clair", "Part 1.txt", "part 2.txt", "part 10.txt", "part 100.txt", "z"}
	back := slices.Clone(want)
	slices.Reverse(back)
	for _, given := range [][]string{want, back, {"z", "part 10.txt", "a", "part 100.txt", "\u00e9clair", "part 2.txt", "Part 1.txt"}} {
		program.says(t, strings.Join(want, "\n")+"\n", given...)
	}
}

// Go asks the same of the host by itself, for each identifier.
func TestAPersonsFoldersAreTheHosts(t *testing.T) {
	program := forBoth(t, "folders")
	ask, free := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath"), syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")
	want := ""
	for _, f := range []struct{ name, id string }{
		{"Desktop", "B4BFCC3A-DB2C-424C-B029-7FE99A87C641"}, {"Documents", "FDD39AD0-238F-46AF-ADB4-6C85480369C7"}, {"Downloads", "374DE290-123F-4565-9164-39C4925E467B"},
		{"Pictures", "33E28130-4E1E-4676-835A-98395C3BC3BB"}, {"a program's own files", "F1B32785-6FBA-4FCF-9D55-7B8E7F157091"}, {"every person's", "62AB5D82-FDC1-4DC3-A9DD-070D1D495D97"},
		{"fonts", "FD228CB7-AE11-4AE3-864C-16F3910AB8FE"}, {"Windows", "F38BF404-1D43-42F2-9305-67DE0B28FC23"}, {"a folder of no name", "00000000-0000-0000-0000-000000000001"},
	} {
		b, err := hex.DecodeString(strings.ReplaceAll(f.id, "-", ""))
		if err != nil {
			t.Fatal(err)
		}
		slices.Reverse(b[0:4])
		slices.Reverse(b[4:6])
		slices.Reverse(b[6:8])
		var p *uint16
		r, _, _ := ask.Call(uintptr(unsafe.Pointer(&b[0])), 0, 0, uintptr(unsafe.Pointer(&p)))
		if r != 0 {
			want += fmt.Sprintf("%s: nowhere, %d\n", f.name, int32(r))
			continue
		}
		u := unsafe.Slice(p, 32768)
		want += f.name + ": " + syscall.UTF16ToString(u[:slices.Index(u, 0)]) + "\n"
		free.Call(uintptr(unsafe.Pointer(p)))
	}
	if !strings.Contains(want, "Windows: "+os.Getenv("SystemRoot")) {
		t.Fatalf("Go's own reading is wrong:\n%s", want)
	}
	program.says(t, want)
}

// Three links are made in the test's own directory, one of them in another alphabet, and one file has one name.
func TestAFilesNamesAreItsLinks(t *testing.T) {
	program := forBoth(t, "names")
	d := t.TempDir()
	at := func(s string) string { return filepath.Join(d, s) }
	for _, s := range []string{"a.txt", "alone.txt"} {
		if err := os.WriteFile(at(s), []byte("hi"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []string{"b.txt", "\u65e5\u672c.txt"} {
		if err := os.Link(at("a.txt"), at(s)); err != nil {
			t.Skip(err) // a volume of another kind has no links
		}
	}
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSuffix(program.run(t, target, at("a.txt"), at("alone.txt"), at("none")), "\n"), "\n")
		want := []string{at("a.txt") + ":", "  a.txt", "  b.txt", "  \u65e5\u672c.txt", "3 names of one file", at("alone.txt") + ":", "  alone.txt", "one name", at("none") + ":", "no such file"}
		for i, s := range got {
			if strings.HasPrefix(s, `  \`) {
				got[i] = "  " + filepath.Base(strings.TrimSpace(s))
			}
		}
		if len(got) > 4 {
			slices.Sort(got[1:4]) // the volume's order is its own
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: names says\n%q\nand not\n%q", target, got, want)
		}
	}
}

// Go writes the streams, `file:name` being a file's name to CreateFile.
func TestAFilesStreamsAreWhatWasWritten(t *testing.T) {
	program := forBoth(t, "streams")
	p := filepath.Join(t.TempDir(), "setup.exe")
	for _, f := range []struct{ name, text string }{{p, "twelve bytes"}, {p + ":Zone.Identifier", "[ZoneTransfer]\r\nZoneId=3\r\n"}, {p + ":\u00e9", strings.Repeat("x", 70000)}} {
		if err := os.WriteFile(f.name, []byte(f.text), 0o600); err != nil {
			t.Skip(err) // a volume of another kind has none
		}
	}
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSuffix(program.run(t, target, p), "\n"), "\n")
		slices.Sort(got[min(2, len(got)):])
		want := []string{p + ":", "  ::$DATA 12 bytes", "  :Zone.Identifier:$DATA 26 bytes, from the web", "  :\u00e9:$DATA 70000 bytes"}
		if !slices.Equal(got, want) {
			t.Errorf("%s: streams says\n%q\nand not\n%q", target, got, want)
		}
	}
}

// A picture, a document and a page under names that say otherwise, by the first bytes their formats begin with.
func TestAFileIsWhatItsBytesAre(t *testing.T) {
	program := forBoth(t, "sniff")
	d, want, args := t.TempDir(), "", []string(nil)
	for i, f := range []struct{ bytes, says string }{
		{"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x00\x00\x00\x00", "image/png"},
		{"%PDF-1.4\n", "application/pdf"},
		{"GIF89a\x01\x00\x01\x00", "image/gif"},
		{"<html><body>" + strings.Repeat("x", 5000), "text/html"},
		{"some words\n", "text/plain"},
		{"\x01\x02\x03", "application/octet-stream"},
		{"", "empty"},
	} {
		p := filepath.Join(d, fmt.Sprintf("%d.txt", i))
		if err := os.WriteFile(p, []byte(f.bytes), 0o600); err != nil {
			t.Fatal(err)
		}
		args, want = append(args, p), want+p+": "+f.says+"\n"
	}
	args, want = append(args, d), want+d+": cannot be read\n"
	program.says(t, want, args...)
}

// PBKDF2 is Go's too, and an empty salt is a salt.
func TestAStretchedPasswordIsGosKey(t *testing.T) {
	program := forBoth(t, "stretch")
	for _, c := range []struct {
		password, salt string
		n              int
	}{{"password", "salt", 1}, {"password", "salt", 4096}, {"p\u00e4ssword", "", 1000}} {
		k, err := pbkdf2.Key(sha256.New, c.password, []byte(c.salt), c.n, 32)
		if err != nil {
			t.Fatal(err)
		}
		program.says(t, hex.EncodeToString(k)+"\n", c.password, c.salt, fmt.Sprint(c.n))
	}
	program.says(t, "a password, a salt and a count from 1 to 99999999, please\n", "password", "salt", "many")
}

// Go's own zones, IANA's, answer the same for the zones both have, by half hours and quarters, in summer and in winter; and a day that is none is none everywhere.
func TestNoonInGreenwichElsewhere(t *testing.T) {
	program := forBoth(t, "zones")
	zones := map[string]string{"Tokyo Standard Time": "Asia/Tokyo", "Romance Standard Time": "Europe/Paris", "Eastern Standard Time": "America/New_York", "India Standard Time": "Asia/Kolkata",
		"Nepal Standard Time": "Asia/Kathmandu", "AUS Eastern Standard Time": "Australia/Sydney", "Hawaiian Standard Time": "Pacific/Honolulu", "UTC": "UTC"}
	for _, day := range []time.Time{time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC), time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)} {
		for _, target := range bothWindows {
			got := strings.Split(strings.TrimSuffix(program.run(t, target, fmt.Sprint(day.Year()), fmt.Sprint(int(day.Month())), fmt.Sprint(day.Day())), "\n"), "\n")
			if n := len(got) - 1; n < 100 || got[n] != fmt.Sprintf("%d zones", n) {
				t.Errorf("%s: zones ends in %q after %d lines", target, got[n], n)
			}
			for key, name := range zones {
				l, err := time.LoadLocation(name)
				if err != nil {
					t.Skip(err)
				}
				if want := key + ": " + day.In(l).Format("2006-01-02 15:04"); !slices.Contains(got, want) {
					t.Errorf("%s: zones does not say %q", target, want)
				}
			}
		}
	}
	got := program.run(t, "windows", "2026", "2", "30")
	if n := strings.Count(got, "\n") - 1; strings.Count(got, ": no such day\n") != n {
		t.Errorf("30 February is a day:\n%s", got)
	}
}

// A publisher's identifier is the first 65 bits of the SHA-256 of its name in UTF-16, five by five in Crockford's alphabet: Microsoft's is reckoned here.
func TestAPackagesNameIsTakenApart(t *testing.T) {
	program := forBoth(t, "package")
	h := sha256.New()
	for _, u := range utf16.Encode([]rune("CN=Microsoft Corporation, O=Microsoft Corporation, L=Redmond, S=Washington, C=US")) {
		h.Write([]byte{byte(u), byte(u >> 8)})
	}
	id := base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding).EncodeToString(append(h.Sum(nil)[:8], 0))[:13]
	full := "Microsoft.WindowsCalculator_11.2210.0.0_x64__" + id
	program.says(t, full+"\n  family: Microsoft.WindowsCalculator_"+id+"\n  name: Microsoft.WindowsCalculator\n  publisher: "+id+"\nnothing: no package's name, error 87\n", full, "nothing")
}

// In a font of one width a text is as wide as its letters, an accent or not.
func TestATextIsAsWideAsItsLetters(t *testing.T) {
	program := forBoth(t, "measure")
	for _, target := range bothWindows {
		var one, high int
		if _, err := fmt.Sscanf(program.run(t, target, "Courier New", "20", "h"), "h: %d by %d\n", &one, &high); err != nil || one == 0 || high < 20 {
			t.Fatalf("%s: %d by %d, %v", target, one, high, err)
		}
		want := ""
		texts := []string{"hello", "h\u00e9llo", "\u0416\u0443\u043a"}
		for _, s := range texts {
			want += fmt.Sprintf("%s: %d by %d\n", s, one*len([]rune(s)), high)
		}
		if got := program.run(t, target, append([]string{"Courier New", "20"}, texts...)...); got != want {
			t.Errorf("%s: measure says\n%s\nand not\n%s", target, got, want)
		}
	}
}

// The server is this test's, on the loopback, and is asked for its headers alone; the port of one that is closed answers nobody (ERROR_WINHTTP_CANNOT_CONNECT, 12029).
func TestAServersReplyIsItsHeaders(t *testing.T) {
	program := forBoth(t, "reply")
	method := make(chan string, 1)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method <- r.Method + " " + r.URL.Path + " " + r.UserAgent()
		w.Header().Set("X-Told", "yes")
		w.WriteHeader(http.StatusTeapot)
	}))
	defer s.Close()
	host, port, _ := net.SplitHostPort(s.Listener.Addr().String())
	for _, target := range bothWindows {
		got := strings.Split(strings.TrimSuffix(program.run(t, target, host, port, "/a/page"), "\n"), "\r\n")
		if m := <-method; m != "HEAD /a/page reply" {
			t.Errorf("%s: the server was asked %q", target, m)
		}
		if got[0] != "HTTP/1.1 418 I'm a teapot" || !slices.Contains(got, "X-Told: yes") || slices.Contains(got, "") {
			t.Errorf("%s: reply says %q", target, got)
		}
	}
	s.Close()
	program.says(t, "not sent, error 12029\n", host, port, "/")
}
