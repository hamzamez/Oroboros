package build

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// GO'S OWN GOROUTINES AND CHANNELS (ADR 0278): a server answered on a channel it was sent; a channel closed is received from still, and then no more; the four choices of lib/select; a set of a range, held as one value is and not as
// a table's entry; and a table sent and then written, which is refused, as is what goroutines may not share.
func TestGosChannels(t *testing.T) {
	planted.Beside(t)
	const ran = `use go
use go/fmt
use go/time
use select
fn double(in ∈ go.Chan(0..1000), out ∈ go.Chan(go.Chan(Int))) () { case go.receive(go.Chan(Int))(out) { 'none -> (); 'some(r) -> loop {
    case go.receive(0..1000)(in) { 'none -> go.close(Int)(r); 'some(k) -> { go.send(Int)(r, 2 * k); again() } } } } }
fn byte(to ∈ go.Chan(0..255), k ∈ 0..255) () { go.send(0..255)(to, k) }
fn late(to ∈ go.Chan(Int)) () { time.Sleep(400000000); go.send(Int)(to, 1) }
export fn main() () {
    in = go.chan(0..1000)(0)
    to = go.chan(go.Chan(Int))(1)
    go.go(fn() { double(in, to) })
    back = go.chan(Int)(3)
    go.send(go.Chan(Int))(to, back)
    go.send(0..1000)(in, 20)
    go.send(0..1000)(in, 1)
    go.close(0..1000)(in)
    loop { case go.receive(Int)(back) { 'some(k) -> { fmt.Println(k); again() }; 'none -> fmt.Println("end") } }
    one = go.chan(5..9)(1)
    fmt.Println(select.offer(5..9)(one, 5), select.offer(5..9)(one, 6))
    case select.poll(5..9)(one) { select.'now(v) -> case v { 'some(k) -> fmt.Println(100 / k); 'none -> () }; select.'nothing -> () }
    case select.poll(5..9)(one) { select.'now(v) -> (); select.'nothing -> fmt.Println("nothing") }
    go.close(5..9)(one)
    slow = go.chan(Int)(0)
    go.go(fn() { late(slow) })
    case select.either(5..9, Int)(one, slow) { select.'left(v) -> case v { 'some(k) -> fmt.Println(100 / k); 'none -> fmt.Println("closed") }; select.'right(k) -> fmt.Println("late") }
    case select.either(Int, time.Time)(slow, time.After(20000000)) { select.'left(k) -> fmt.Println("in time"); select.'right(_) -> fmt.Println("over") }
    case select.send_or(Int, time.Time)(go.chan(Int)(0), 1, time.After(20000000)) { select.'sent -> fmt.Println("sent"); select.'instead(_) -> fmt.Println("unsent") }
    bytes = go.chan(0..255)(1)
    loop k = 199 { if k >= 200 { byte(bytes, k) } else { again(k + 1) } }
    case go.receive(0..255)(bytes) { 'some(b) -> fmt.Println(b + 100); 'none -> () }
}
`
	const want = "40 2 end true false 20 nothing closed over unsent 300"
	if got, err := runOn(t, ran, "go"); err != nil || strings.Join(strings.Fields(got), " ") != want {
		t.Errorf("%q, want %q: %v", got, want, err)
	}
	refused := []struct{ body, want string }{
		{"c = go.chan(0..9)(1); go.send(0..9)(c, 12)", "go.send(0..9) requires 12 <= 9, which is false here"},
		{"c = go.chan(Array(Int))(2); var b := array { 0 : _ ∈ 0..2 }; go.send(Array(Int))(c, b); b[0] := 8", "after it has already been handed on, to go.send"},
		{"c = go.chan(Int)(1); go.send(Int)(c, 2^70)", "1180591620717411303424"},
		{"ignore(go.chan(bytes.Buffer)(1))", "what more than one goroutine may hold at once"},
		{"ignore(go.chan(Option(Int))(1))", "is given Option(Int), whose value is a tag and what is under it"},
		{"ignore(go.chan(Array(Int, Int))(1))", "Array is of 1 set, and is given 2"},
	}
	said := func(body string) string {
		_, err := runOn(t, "use go\nuse go/bytes\nexport fn main() () { "+body+" }\n", "go")
		if err == nil {
			return ""
		}
		return err.Error()
	}
	for _, c := range refused {
		if got := said(c.body); !strings.Contains(got, c.want) {
			t.Errorf("%s\nwant refused, %q, got %s", c.body, c.want, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"a declaration over sets applied to a name alone": &core.PlantSetsNamedOnly, "a range held as a table's entry": &emit.PlantHeldNarrow,
		"no axiom of a set of sets": &emit.PlantFormersApart} {
		*p = true
		got, err := runOn(t, ran, "go")
		*p = false
		if err == nil && strings.Join(strings.Fields(got), " ") == want {
			t.Errorf("%s: it runs as well", name)
		}
	}
	core.PlantInstanceNamed = true
	got := said(refused[0].body)
	core.PlantInstanceNamed = false
	if !strings.Contains(got, "#[") {
		t.Errorf("with an instance named by the compiler's name for it: %s", got)
	}
}

// examples/os/sums.oro: four goroutines over one channel of names print what one would, in some order, and end.
func TestSumsOfManyFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "sums.exe")
	if err := run("../../targets", "../../examples/os/sums.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	var args, want []string
	for i := range 40 {
		b := bytes.Repeat([]byte{byte(i)}, i*i)
		p := filepath.Join(dir, strconv.Itoa(i))
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		args, want = append(args, p), append(want, fmt.Sprintf("%08x  %s", crc32.ChecksumIEEE(b), p))
	}
	out, err := exec.Command(exe, args...).Output()
	got := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r", "")), "\n")
	slices.Sort(got)
	slices.Sort(want)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%v: %q", err, got)
	}
}
