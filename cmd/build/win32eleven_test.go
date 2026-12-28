//go:build windows

package build

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/hamzamez/oroboros/planted"
)

// THE ELEVENTH STAGE (wineleven-2026-12-26): three programs that call what a header gives a pointer and no direction, each held to what Windows keeps, to a recommendation, or to a server of the test's own.

// registry gives a key's values, each a text or a number, and the names of the keys within.
func registry(t *testing.T, path string) (texts map[string]string, numbers map[string]uint32, keys []string) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	var k syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, name, 0, syscall.KEY_READ|syscall.KEY_WOW64_64KEY, &k); err != nil {
		t.Skipf("%s: %v", path, err)
	}
	defer syscall.RegCloseKey(k)
	texts, numbers = map[string]string{}, map[string]uint32{}
	for _, v := range []string{"Name", "NameResourceId", "CountryCode", "InternationalRule"} {
		p, _ := syscall.UTF16PtrFromString(v)
		var kind uint32
		b := make([]uint16, 512)
		n := uint32(2 * len(b))
		if err := syscall.RegQueryValueEx(k, p, nil, &kind, (*byte)(unsafe.Pointer(&b[0])), &n); err != nil {
			continue
		}
		if kind == syscall.REG_DWORD {
			numbers[v] = uint32(b[0]) | uint32(b[1])<<16
		} else {
			texts[v] = syscall.UTF16ToString(b[:n/2])
		}
	}
	for i := uint32(0); ; i++ {
		b := make([]uint16, 256)
		n := uint32(len(b))
		if err := syscall.RegEnumKeyEx(k, i, &b[0], &n, nil, nil, nil, nil); err != nil {
			return texts, numbers, keys
		}
		keys = append(keys, syscall.UTF16ToString(b[:n]))
	}
}

// Each country and region of the registry's list, its code and what is dialled there for abroad, and no other; the words and numbers asked for find those of them they should.
func TestTheCountriesAreTheRegistrys(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const list = `SOFTWARE\Microsoft\Windows\CurrentVersion\Telephony\Country/region List`
	type country struct {
		code uint32
		line string
	}
	// a country's name is a text of the telephone service's own, by its number, and the registry's where it has none
	load, text := syscall.NewLazyDLL("kernel32.dll").NewProc("LoadLibraryExW"), syscall.NewLazyDLL("user32.dll").NewProc("LoadStringW")
	dll, _ := syscall.UTF16PtrFromString("tapisrv.dll")
	const asData, ofSystem = 2, 0x800
	service, _, _ := load.Call(uintptr(unsafe.Pointer(dll)), 0, asData|ofSystem)
	var all []country
	_, _, ids := registry(t, list)
	for _, id := range ids {
		texts, numbers, _ := registry(t, list+`\`+id)
		name, b := texts["Name"], make([]uint16, 200)
		if n, _, _ := text.Call(service, uintptr(numbers["NameResourceId"]), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b))); service != 0 && n > 0 {
			name = syscall.UTF16ToString(b)
		}
		c := country{numbers["CountryCode"], fmt.Sprintf("+%d %s", numbers["CountryCode"], name)}
		before, _, _ := strings.Cut(strings.NewReplacer("F", "E", "G", "E").Replace(texts["InternationalRule"]), "E")
		if digits := strings.Map(func(r rune) rune {
			if r < '0' || r > '9' {
				return -1
			}
			return r
		}, before); digits != "" {
			c.line += ", dials " + digits + " for abroad"
		}
		all = append(all, c)
	}
	if len(all) < 200 {
		t.Skipf("the registry has %d countries", len(all))
	}
	want := func(of func(country) bool) (out []string) {
		for _, c := range all {
			if of(c) {
				out = append(out, c.line)
			}
		}
		slices.Sort(out)
		return out
	}
	told := func(text string) []string {
		out := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		slices.Sort(out)
		return out
	}
	every := want(func(country) bool { return true })
	for _, target := range bothWindows {
		dial := exampleOf(t, target, "dial", [3]string{})
		if got := told(dial()); !slices.Equal(got, every) {
			t.Errorf("%s: %q\nand the registry has %q", target, got, every)
		}
		if got, w := told(dial("LAND")), want(func(c country) bool { return strings.Contains(strings.ToLower(c.line[1:]), "land") }); !slices.Equal(got, w) {
			t.Errorf("%s: of land %q, and the registry has %q", target, got, w)
		}
		if got, w := told(dial("+3512123")), want(func(c country) bool { return c.code == 351 }); !slices.Equal(got, w) || len(w) == 0 {
			t.Errorf("%s: of +3512123 %q, and the registry has %q", target, got, w)
		}
		for _, none := range []string{"+0", "+", "+999", "nowhere"} {
			if got := dial(none); got != "dial: no such country\n" {
				t.Errorf("%s: of %s %q", target, none, got)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: the rule for a call far off read where the rule for one abroad is
	if got := told(exampleOf(t, "windows", "dial", [3]string{"tapi", "abroad : said(t, number(t, p + 40), number(t, p + 36))", "abroad : said(t, number(t, p + 32), number(t, p + 28))"})()); slices.Equal(got, every) {
		t.Error("a rule read elsewhere is not seen")
	}
	// PLANTED: a list that is not asked for again, with the room it needs
	if got := told(exampleOf(t, "windows", "dial", [3]string{"tapi", "room(65536)", "room(4096)"})()); slices.Equal(got, every) {
		t.Error("a list there is no room for is not seen")
	}
}

// ulaw and alaw are what the ITU's recommendation G.711 says a byte of each law is, at 16 bits.
func ulaw(b byte) int16 {
	b = ^b
	v := (int(b&15)<<3 + 132) << (b >> 4 & 7)
	if b&128 != 0 {
		return int16(132 - v)
	}
	return int16(v - 132)
}

func alaw(b byte) int16 {
	b ^= 0x55
	v, s := int(b&15)<<4+8, b>>4&7
	if s > 0 {
		v = (v + 256) << (s - 1)
	}
	if b&128 != 0 {
		return int16(v)
	}
	return int16(-v)
}

// wavOf is a wave file: a kind, channels at 8,000 a second, the bits of one, with a chunk nobody reads before the sound.
func wavOf(kind, channels, bits int, sound []byte) []byte {
	var f, b bytes.Buffer
	block := channels * bits / 8
	binary.Write(&f, binary.LittleEndian, []uint16{uint16(kind), uint16(channels)})
	binary.Write(&f, binary.LittleEndian, []uint32{8000, uint32(8000 * block)})
	binary.Write(&f, binary.LittleEndian, []uint16{uint16(block), uint16(bits)})
	chunk := func(name string, data []byte) {
		b.WriteString(name)
		binary.Write(&b, binary.LittleEndian, uint32(len(data)))
		b.Write(data)
		if len(data)%2 != 0 {
			b.WriteByte(0)
		}
	}
	b.WriteString("WAVE")
	chunk("fmt ", f.Bytes())
	chunk("LIST", []byte("odd"))
	chunk("data", sound)
	return append(binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(b.Len())), b.Bytes()...)
}

// readWav gives a wave file's kind, its bits and its sound, and holds each length it says to the file.
func readWav(t *testing.T, path string) (kind, bits int, sound []byte) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" || int(binary.LittleEndian.Uint32(b[4:])) != len(b)-8 {
		t.Fatalf("%s is no wave file: %x", path, b[:min(len(b), 60)])
	}
	for i := 12; i < len(b); {
		n := int(binary.LittleEndian.Uint32(b[i+4:]))
		data := b[i+8 : i+8+n]
		switch string(b[i : i+4]) {
		case "fmt ":
			kind, bits = int(binary.LittleEndian.Uint16(data)), int(binary.LittleEndian.Uint16(data[14:]))
		case "data":
			sound = data
		}
		i += 8 + n + n%2
	}
	return kind, bits, sound
}

// The 256 bytes of each law become the waves G.711 says, and those waves become the bytes again, each byte or the one other that is the same wave; a sound of 3 MB, in two channels, is whole.
func TestAVoiceIsG711s(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	dir := t.TempDir()
	in, out, back := filepath.Join(dir, "in.wav"), filepath.Join(dir, "out.wav"), filepath.Join(dir, "back.wav")
	every := make([]byte, 256)
	for i := range every {
		every[i] = byte(i)
	}
	long := bytes.Repeat(every, 12000)
	laws := []struct {
		name string
		kind int
		of   func(byte) int16
	}{{"alaw", 6, alaw}, {"ulaw", 7, ulaw}}
	waves := func(sound []byte, of func(byte) int16) (out []byte) {
		for _, b := range sound {
			out = binary.LittleEndian.AppendUint16(out, uint16(of(b)))
		}
		return out
	}
	// wrong is whether what a program makes of a sound of one law is not what G.711 says
	wrong := func(voice func(...string) string, kind, channels int, sound []byte, of func(byte) int16) string {
		if err := os.WriteFile(in, wavOf(kind, channels, 8, sound), 0o666); err != nil {
			t.Fatal(err)
		}
		os.Remove(out)
		said := voice(in, out, "pcm")
		if said != fmt.Sprintf("%d bytes of sound are %d\n", len(sound), 2*len(sound)) {
			return said
		}
		if k, bits, got := readWav(t, out); k != 1 || bits != 16 || !bytes.Equal(got, waves(sound, of)) {
			return fmt.Sprintf("kind %d of %d bits, %d bytes that are not G.711's", k, bits, len(got))
		}
		return ""
	}
	for _, target := range bothWindows {
		voice := exampleOf(t, target, "voice", [3]string{})
		for _, law := range laws {
			if bad := wrong(voice, law.kind, 1, every, law.of); bad != "" {
				t.Errorf("%s, %s: %s", target, law.name, bad)
			}
			if said := voice(out, back, law.name); said != "512 bytes of sound are 256\n" {
				t.Errorf("%s, back to %s: %q", target, law.name, said)
			}
			if k, bits, got := readWav(t, back); k != law.kind || bits != 8 || !bytes.Equal(waves(got, law.of), waves(every, law.of)) {
				t.Errorf("%s, back to %s: kind %d of %d bits, %x", target, law.name, k, bits, got)
			}
			if bad := wrong(voice, law.kind, 2, long, law.of); bad != "" {
				t.Errorf("%s, %s at length: %s", target, law.name, bad)
			}
		}
		if got := voice(in, out, "mp3"); got != "voice: no kind mp3\n" {
			t.Errorf("%s: of a kind there is none of, %q", target, got)
		}
		if err := os.WriteFile(in, []byte("RIFF\x04\x00\x00\x00WAVE"), 0o666); err != nil {
			t.Fatal(err)
		}
		if got := voice(in, out, "pcm"); got != "voice: it is no wave file\n" {
			t.Errorf("%s: of no wave file, %q", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: what was converted copied from where the sound is
	if wrong(exampleOf(t, "windows", "voice", [3]string{"msacm", "winnt.Copy(b, llvm.offset(p, to), n)", "winnt.Copy(b, llvm.offset(p, at), n)"}), 7, 1, every, ulaw) == "" {
		t.Error("a sound that is not what was converted is not seen")
	}
}

// berOf is a BER element: its tag, its length and its bytes.
func berOf(tag byte, parts ...[]byte) []byte {
	b := bytes.Join(parts, nil)
	return append([]byte{tag, 0x84, byte(len(b) >> 24), byte(len(b) >> 16), byte(len(b) >> 8), byte(len(b))}, b...)
}

// berRead gives the element b begins with and what is after it, or ok false where it is not all there.
func berRead(b []byte) (tag byte, body, rest []byte, ok bool) {
	if len(b) < 2 {
		return 0, nil, nil, false
	}
	n, at := int(b[1]), 2
	if n >= 128 {
		k := n - 128
		if len(b) < 2+k {
			return 0, nil, nil, false
		}
		for n = 0; at < 2+k; at++ {
			n = n<<8 | int(b[at])
		}
	}
	if len(b) < at+n {
		return 0, nil, nil, false
	}
	return b[0], b[at : at+n], b[at+n:], true
}

type attribute struct {
	name   string
	values []string
}
type person struct {
	dn string
	of []attribute
}

// directory is a server of LDAP (RFC 4511) on this machine: it lets anybody in, and answers a search with its people whose names have the text the filter ends in, or with the error 32 where the place asked is not its own.
func directory(t *testing.T, base string, people []person) (at string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	serve := func(c net.Conn) {
		defer c.Close()
		var got []byte
		b := make([]byte, 4096)
		for {
			n, err := c.Read(b)
			if err != nil {
				return
			}
			got = append(got, b[:n]...)
			for {
				_, message, rest, ok := berRead(got)
				if !ok {
					break
				}
				got = rest
				_, id, message, _ := berRead(message)
				op, body, _, _ := berRead(message)
				answer := func(op []byte) { c.Write(berOf(0x30, berOf(2, id), op)) }
				text := func(s string) []byte { return berOf(4, []byte(s)) }
				done := func(op, code byte) { answer(berOf(op, berOf(10, []byte{code}), text(""), text(""))) }
				switch op {
				case 0x60: // bind
					done(0x61, 0)
				case 0x63: // search: the place, how deep, …, the filter
					_, place, _, _ := berRead(body)
					if string(place) != base {
						done(0x65, 32)
						continue
					}
					for _, p := range people {
						if i := bytes.LastIndex(body, []byte("uid=")); i >= 0 && !strings.Contains(p.dn, string(body[i:i+7])) {
							continue
						}
						var of [][]byte
						for _, a := range p.of {
							var values [][]byte
							for _, v := range a.values {
								values = append(values, text(v))
							}
							of = append(of, berOf(0x30, text(a.name), berOf(0x31, values...)))
						}
						answer(berOf(0x64, text(p.dn), berOf(0x30, of...)))
					}
					done(0x65, 0)
				}
			}
		}
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(c)
		}
	}()
	return "127.0.0.1:" + strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// A server of the test's own tells its people, and the program writes them as RFC 2849 does: a value of any bytes, one of 100,000, a name out of ASCII, an attribute with no value and somebody with none.
func TestWhoADirectoryHasIsWritten(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	var bytes256 strings.Builder
	for i := range 256 {
		bytes256.WriteByte(byte(i))
	}
	people := []person{
		{"uid=ann,dc=example", []attribute{{"cn", []string{"Ann Ölund"}}, {"mail", []string{"ann@example.com", "a@example.com"}}, {"photo", []string{bytes256.String(), strings.Repeat("x", 100000)}}}},
		{"uid=bob,dc=example", []attribute{{"empty", nil}, {"description", []string{" begins with a space", "ends with one ", ":", "<", "", "two\nlines", "a: b"}}}},
		{"uid=nil,dc=example", nil},
		{"uid=zoë,dc=example", []attribute{{"sn", []string{"Z"}}}},
	}
	line := func(name, v string) string {
		plain := v == "" || v[0] != ' ' && v[0] != ':' && v[0] != '<' && v[len(v)-1] != ' '
		for i := range len(v) {
			plain = plain && v[i] != 0 && v[i] != '\n' && v[i] != '\r' && v[i] < 128
		}
		if plain {
			return name + ": " + v + "\n"
		}
		return name + ":: " + base64.StdEncoding.EncodeToString([]byte(v)) + "\n"
	}
	ldif := func(people ...person) string {
		var out []string
		for _, p := range people {
			s := line("dn", p.dn)
			for _, a := range p.of {
				for _, v := range a.values {
					s += line(a.name, v)
				}
			}
			out = append(out, s)
		}
		return strings.Join(out, "\n")
	}
	at := directory(t, "dc=example", people)
	nobody := directory(t, "dc=example", nil)
	for _, target := range bothWindows {
		entries := exampleOf(t, target, "entries", [3]string{})
		if got, want := entries(at, "dc=example"), ldif(people...); got != want {
			t.Errorf("%s: %q\nand it is %q", target, got, want)
		}
		if got, want := entries(nobody, "dc=example"), "entries: nobody\n"; got != want {
			t.Errorf("%s: of a server with nobody %q", target, got)
		}
		if got, want := entries(at, "dc=elsewhere"), "entries: the server says no, or not all, error 32\n"; got != want {
			t.Errorf("%s: of another place %q", target, got)
		}
		if got, want := entries("127.0.0.1:99999", "dc=example"), "entries: no server's name, or no port\n"; got != want {
			t.Errorf("%s: of no port %q", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED: half of each value
	if got := exampleOf(t, "windows", "entries", [3]string{"winldap", "held.number(v))", "held.number(v) / 2)"})(at, "dc=example"); got == ldif(people...) {
		t.Error("half of a value is not seen")
	}
}
