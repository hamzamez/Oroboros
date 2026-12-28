package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM IS RUN AGAINST A HOST THAT SAYS NO MORE THAN ITS DECLARATIONS DO (ir/hostrun.go), and the run stops where it reads what is gone or a claim taken as proven is false. Each old rule's fault is planted and the states
// are off, so that the run speaks alone; and a host that changes nothing silences it.
func TestAHostSaysNoMore(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	defer func(states, hosts bool) { ir.StatesOn, ir.HostsOn = states, hosts }(ir.StatesOn, ir.HostsOn)
	ir.StatesOn, ir.HostsOn = false, true
	const use = "use go\nuse go/bufio\nuse go/bufio/Reader\nuse go/bytes\nuse go/bytes/Buffer\nuse go/fmt\nuse go/log\nuse go/os as gos\nuse go/os/File\nuse go/strings\nuse io\n"
	compile := func(target, src string) error {
		t.Helper()
		_, err := surfaceGen(t, target, map[string]string{"p.oro": src})
		return err
	}
	const stops = "a run against a host"
	for _, c := range []struct {
		what, target, body string
		old                *bool
	}{
		{"a view read after its object is written", "go", use + "export fn main() {\n    b = bytes.NewBufferString(\"first\")\n    ignore(log.SetOutput(b))\n    v = Buffer.Bytes(b)\n    ignore(log.Output(1, \"hello\"))\n    fmt.Println(go.string_of_bytes(v))\n}\n",
			&ir.PlantWindowOwnerKept},
		{"a view read in the next round", "go", use + "use go/bufio/Scanner\nexport fn main() {\n    s = bufio.NewScanner(gos.Stdin())\n    loop k = 0, prev = utf8_encode(\"\") {\n        k < 100 && Scanner.Scan(s) -> { v = Scanner.Bytes(s); fmt.Println(bytes.Equal(v, prev)); again(k + 1, v) }\n        else -> ()\n    }\n}\n",
			&ir.PlantWindowBackEdge},
		{"a claim of an object written since", "js", "use js/Set as S\nfn needs(s, n) where S.has(s, n) { 1 }\nexport fn g(n ∈ Int) (Int) { s = S.new(); if S.has(s, n) { ignore(S.delete(s, n)); needs(s, n) } else { 0 } }\n",
			&ir.PlantObjectsTimeless},
	} {
		ir.HostsOn = false
		if err := compile(c.target, c.body); err == nil {
			t.Errorf("%s: its rule takes it", c.what)
		}
		ir.HostsOn = true
		*c.old = true
		if err := compile(c.target, c.body); err == nil || !strings.Contains(err.Error(), stops) {
			t.Errorf("%s: its rule silent, want the run to stop, got %v", c.what, err)
		}
		ir.PlantHostKind = true
		if err := compile(c.target, c.body); err != nil {
			t.Errorf("%s: against a host that changes nothing, got %v", c.what, err)
		}
		ir.PlantHostKind = false
		*c.old = false
	}
	// what is told outside is the same with statements taken out, and a function's printing is told
	for _, c := range []struct{ what, body string }{
		{"a call whose function prints", use + "use go/slices\nexport fn f(n ∈ 0..9) (Int) { ignore(slices.EqualFunc(array { 3, 1 }, array { 3, 1 }, fn(x, y) { ignore(fmt.Println(x)); true })); n }\n"},
		{"and one that is read", use + "use go/slices\nexport fn f(n ∈ 0..9) (Int) { d = 0.5 * n; ignore(slices.EqualFunc(array { 3, 1 }, array { 3, 1 }, fn(x, y) { x == y })); if slices.EqualFunc(array { 3, 1 }, array { 3, 1 }, fn(x, y) { ignore(fmt.Println(x)); d > 1 }) { 1 } else { 0 } }\n"},
	} {
		if err := compile("go", c.body); err != nil {
			t.Errorf("%s: a right program is stopped: %v", c.what, err)
		}
	}
	ir.PlantLatentEffectUnread = true
	if err := compile("go", use+"use go/slices\nexport fn f(n ∈ 0..9) (Int) { ignore(slices.EqualFunc(array { 3, 1 }, array { 3, 1 }, fn(x, y) { ignore(fmt.Println(x)); true })); n }\n"); err == nil || !strings.Contains(err.Error(), "with statements taken out") {
		t.Errorf("a call that prints is taken out, want the run to stop, got %v", err)
	}
	ir.PlantLatentEffectUnread = false
	// a statement that writes a table hands back that table, as long as it was
	moves := map[string]string{
		"p.oro":          "use mv\nfn f(n ∈ 0..2^20) (d ∈ Array(0..255)) ensure len(d) == n { var d := array { 1 : _ ∈ 0..n-1 }; mv.fill(d, n); d }\nexport fn g(n ∈ 0..1000) (Int) { d = f(n); if len(d) > 3 { d[3] } else { 0 } }\n",
		"mv/windows.oro": "provides windows mv {\n    use windows/minwindef\n    pub fn fill(d ∈ Array(0..255) inout, n ∈ minwindef.DWORD) () where n <= len(d) ensure d' ↦ _ { host stmt call RtlZeroMemory(d, n) stdcall lib \"kernel32\" }\n}\n",
	}
	if _, err := surfaceGen(t, "windows", moves); err != nil {
		t.Errorf("a statement over a table: a right program is stopped: %v", err)
	}
	ir.PlantStatementsTableIsNew = true
	if _, err := surfaceGen(t, "windows", moves); err == nil || !strings.Contains(err.Error(), stops) {
		t.Errorf("PlantStatementsTableIsNew is not seen: %v", err)
	}
	ir.PlantStatementsTableIsNew = false
	// what the host promises in words the run has no reading for is not taken as unsaid
	text, err := os.ReadFile("../../examples/callbacks/once.oro")
	if err != nil {
		t.Fatal(err)
	}
	once := string(text)
	if err := compile("windows", once); err != nil {
		t.Errorf("a promise unread: %v", err)
	}
	ir.PlantHostsWordProven = true // so that what the host promises of its second call is asked, and not taken
	defer func() { ir.PlantHostWordUnread, ir.PlantHostsWordProven = false, false }()
	if err := compile("windows", once); err != nil {
		t.Errorf("a promise unread, and asked: %v", err)
	}
	ir.PlantHostWordUnread = true
	if err := compile("windows", once); err == nil || !strings.Contains(err.Error(), stops) {
		t.Errorf("PlantHostWordUnread is not seen: %v", err)
	}
}
