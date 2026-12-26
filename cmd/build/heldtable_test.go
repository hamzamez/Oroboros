package build

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SOUND IS GIVEN BACK AFTER WHAT PLAYS IT ENDS, AND THEN IT IS (ADR 0292), seen by running: windows/wave's own declarations over a driver of the test's, which reads the header it is given as Windows' does and plays nothing. waveOutWrite answers the device in the header, the sound's
// first byte and its last, and waveOutUnprepareHeader says twice that the sound is still played. A thousand sounds are played, each over a block of its size full of 255 made while it is held, and the process's heap holds no more after them than before.
func TestAHeldTableIsGivenBackAfterItsHolder(t *testing.T) {
	planted.Beside(t)
	targets := filepath.Join(t.TempDir(), "targets")
	if err := os.CopyFS(targets, os.DirFS("../../targets")); err != nil {
		t.Fatal(err)
	}
	mm := filepath.Join(targets, "win32", "wave.oro")
	b, err := os.ReadFile(mm)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for call, by := range map[string]string{
		"waveOutPrepareHeader": `"%f${#} = getelementptr i8, ${pwh}, i64 24\nstore i32 16, ptr %f${#}\n${r} = add i64 0, 0"`,
		"waveOutWrite": `"%s${#} = load ptr, ${pwh}\n%a${#} = load volatile i8, ptr %s${#}\n%m${#} = getelementptr i8, ${pwh}, i64 8\n%n${#} = load i32, ptr %m${#}\n%o${#} = sub i32 %n${#}, 1\n%p${#} = getelementptr i8, ptr %s${#}, i32 %o${#}\n` +
			`%b${#} = load volatile i8, ptr %p${#}\n%c${#} = zext i8 %a${#} to i32\n%d${#} = zext i8 %b${#} to i32\n%e${#} = mul i32 %d${#}, 256\n%g${#} = add i32 %c${#}, %e${#}\n%h${#} = ptrtoint ${hwo} to i32\n%i${#} = mul i32 %h${#}, 65536\n%j${#} = add i32 %g${#}, %i${#}\n${r} = zext i32 %j${#} to i64"`,
		"waveOutUnprepareHeader": `"%f${#} = getelementptr i8, ${pwh}, i64 24\n%n${#} = load i32, ptr %f${#}\n%m${#} = add i32 %n${#}, 1\nstore i32 %m${#}, ptr %f${#}\n%c${#} = icmp slt i32 %n${#}, 18\n${r} = select i1 %c${#}, i64 33, i64 0"`,
	} {
		old := "host expr call " + call + ` stdcall lib "winmm"`
		if strings.Count(src, old) != 1 {
			t.Fatalf("%s is not declared as this test reads it", call)
		}
		src = strings.Replace(src, old, "host expr "+by, 1)
	}
	if err := os.WriteFile(mm, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(targets, "win32", "probe.oro"), []byte("module windows/probe {\n    use windows/mmeapi\n    pub fn device(n ∈ 1..99) (w ∈ mmeapi.HWAVEOUT) { host expr \"inttoptr ${n} to ptr\" }\n    pub fn ends() (0..2^63-1) { host expr \"load i64, ptr @probe.ends\" import \"@probe.ends = internal global i64 0\" }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	program := func(end string) string {
		return `use io
use int
use windows/heapapi
use windows/mmeapi
use windows/probe
use windows/wave
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn noise(n ∈ 1..99999) (0..255) { t = alloc(array { 255 : k ∈ 0..n - 1 }); t[n / 2] }
fn once(w ∈ mmeapi.HWAVEOUT, i ∈ 0..999) (0..2^32-1) {
    n = 5000 + i
    sound = alloc(array { (i + k) mod 251 : k ∈ 0..n - 1 })
    (o, r) = wave.prepare(w, sound)
    case o {
        'some(k) -> {
            x = noise(n)
            y = wave.play(k) + (if wave.playing(k) { 0 } else { 1000 })
            ` + end + `
            (y + x - 255) mod 2^32
        }
        'none -> 0
    }
}
export fn main() () {
    w = probe.device(7)
    ignore(once(w, 1))
    a = live()
    s = loop i = 0, s = 0 { i >= 1000 -> s; else -> again(i + 1, (s * 31 + once(w, i)) mod 1000003) }
    b = live()
    ignore(io.print_line(int.decimal(s) ++ (if b - a > 10000 { ", lost" } else { ", kept none" })))
}
`
	}
	run := func(src string) string {
		dir := t.TempDir()
		path := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		art, mk := artifact(dir, "windows")
		cmd, err := built(mk, func() error { return run(targets, path, "windows", art, "../../lib", false, false, "") })
		if err != nil {
			return "refused: " + err.Error()
		}
		out, err := cmd.Output()
		if err != nil {
			return "stopped: " + err.Error()
		}
		return strings.TrimSpace(string(out))
	}
	sum := 0
	for i := range 1000 {
		n := 5000 + i
		sum = (sum*31 + i%251 + (i+n-1)%251*256 + 7*65536) % 1000003
	}
	const end = "wave.unprepare(k)"
	want := strconv.Itoa(sum) + ", kept none"
	if got := run(program(end)); got != want {
		t.Errorf("want %q, got %q", want, got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHeldTableLent = true
	if got := run(program(end)); got == want {
		t.Error("PlantHeldTableLent: the sound is given back while it is played, and the driver reads the same")
	}
	ir.PlantHeldTableLent = false
	// what W19 refuses, let through: each is what it is for, seen in the heap
	ir.PlantTakenIsKept = true
	if got := run(program("")); got != strconv.Itoa(sum)+", lost" {
		t.Errorf("a sound never given back: want it lost, got %q", got)
	}
	ir.PlantTakenIsKept = false
	// one given back twice stops the process, so its headers are not given to the heap here and are counted in one of them: more ends than sounds
	const free = `host expr call HeapFree stdcall lib "kernel32"`
	if strings.Count(src, free) != 1 {
		t.Fatal("the header is not given back as this test reads it")
	}
	src = strings.Replace(src, free, `host expr "%c${#} = atomicrmw add ptr @probe.ends, i64 1 monotonic\n${r} = add i64 1, 0" import "@probe.ends = internal global i64 0"`, 1)
	if err := os.WriteFile(filepath.Join(targets, "win32", "wave.oro"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	counted := func(end string) string {
		return strings.Replace(program(end), "int.decimal(s)", "int.decimal(probe.ends())", 1)
	}
	if got := run(counted(end)); got != "1001, lost" {
		t.Errorf("ends counted: want one a sound, got %q", got)
	}
	ir.PlantTakenIsRead = true
	if got := run(counted(end + "\n            " + end)); got != "2002, lost" {
		t.Errorf("a sound given back twice: want two ends a sound, got %q", got)
	}
	ir.PlantTakenIsRead = false
}
