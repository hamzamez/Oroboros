package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A BUFFER ONLY READ IS A VALUE AT THE CALL (callbacks-buffer-research §3.6,
// step 3): a λ the host applies during the call that reads a buffer and writes
// nothing reads the buffer's version at the call, which no store reaches while
// the host runs, so its body is pure and sound under any host (Theorem D),
// with no order and no count. Go's strings.IndexFunc promises neither; the
// first delimiter of a string by a class table built by stores is 3, and -1
// where none is. On windows, EnumWindows's λ reads a table from its
// environment: 0 1 0 1, then 4. A λ that writes the buffer under the same host
// stays refused by R3. THE PLANTED FAULT refuses the read by R3 again.
func TestABufferOnlyReadIsAValueAtTheCall(t *testing.T) {
	const delim = "use io\nuse go\nuse go/strings\n\n" +
		"fn first_delim(s ∈ go.bytestring) (Int) {\n" +
		"    var class := array { 0 : _ ∈ 0..255 }\n" +
		"    class[44] := 1\n    class[59] := 1\n    class[58] := 1\n" +
		"    strings.IndexFunc(s, fn(r) { 0 <= r && r < 256 && class[r] == 1 })\n}\n\n" +
		"export fn main() {\n    io.print_int(first_delim(\"abc;de,f\"))\n    io.print_int(first_delim(\"no delimiter\"))\n}\n"
	if out, err := buildAndRun(t, delim, "go", ""); err != nil || strings.Join(strings.Fields(out), " ") != "3 -1" {
		t.Errorf("the first delimiter: %q, %v; want 3 -1", out, err)
	}
	const enum = "use win/print\nuse windows/winuser\n\n" +
		"export fn main() {\n    var t := array { 0 : _ ∈ 0..3 }\n    t[1] := 1\n    t[3] := 1\n" +
		"    loop i = 0 {\n        i < 4 -> {\n            r = winuser.EnumWindows(fn(h) { t[i] })\n" +
		"            print.print_int(if r != 0 { 1 } else { 0 })\n            again(i + 1)\n        }\n" +
		"        else -> print.print_int(i)\n    }\n}\n"
	for _, target := range []string{"windows", "windows32"} {
		if out, err := buildAndRun(t, enum, target, ""); err != nil || strings.Join(strings.Fields(out), " ") != "0 1 0 1 4" {
			t.Errorf("%s: a table read by EnumWindows's λ: %q, %v; want 0 1 0 1 4", target, out, err)
		}
	}
	writes := strings.Replace(delim, "class[r] == 1 })", "class[r] == 1 && { class[0] := 1; true } })", 1)
	if _, err := buildAndRunNoExec(t, writes, "go"); !says(err, "R3: the buffer class is mentioned by a function|writes a place, and the host does not promise the order") {
		t.Errorf("a λ writing the buffer under an unordered host should be refused by R3: %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantBufferReadRefused = true
	if _, err := buildAndRunNoExec(t, delim, "go"); err == nil || !strings.Contains(err.Error(), "R3: the buffer class is mentioned by a function") {
		t.Errorf("with the read refused the delimiter search should be refused by R3 again: %v", err)
	}
	core.PlantBufferReadRefused = false
}
