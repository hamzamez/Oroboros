package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A HANDLE A HOST WRITES IS A RESULT, AND MAY BE NONE (windows-2026-12-24): CreatePipe answers its two ends, each written by `&r`, and what is put in one comes out of the other; DuplicateHandle of what is no handle of the process writes none. A cell starts NULL, and NULL is no handle, so the
// result is an Option(HANDLE). THE PLANTED FAULT reads what was written as a handle, whatever it is, and the second answers a handle.
func TestAHandleAHostWritesMayBeNone(t *testing.T) {
	src := "use io\nuse windows/namedpipeapi\nuse windows/fileapi\nuse windows/handleapi\nuse windows/processthreadsapi\n\n" +
		`export fn main() (Int) {
    (from, to, ok) = namedpipeapi.CreatePipe('none, 0)
    expect 'some(r) = from else "no pipe"
    expect 'some(w) = to else "no pipe"
    (sent, a) = fileapi.WriteFile(w, array { 7, 8, 9 })
    var b := array { 0 : _ ∈ 0..15 }
    (got, c) = fileapi.ReadFile(r, b)
    ignore(io.print_int(ok * a * c * (sent * 1000 + got * 100 + b[2])))
    ignore(handleapi.CloseHandle(w))
    expect 'some(p) = processthreadsapi.GetCurrentProcess() else "no process"
    ignore(handleapi.CloseHandle(r))
    (copy, d) = handleapi.DuplicateHandle(p, r, p, 0, 0, 2)
    io.print_int(case copy { 'none -> d; 'some(_) -> 50 + d })
}
`
	run := func() string {
		out, err := buildAndRun(t, src, "windows", "")
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return strings.Join(strings.Fields(out), " ")
	}
	if got := run(); got != "3309 0" {
		t.Errorf("a pipe's ends, and a handle of nothing: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantOutHandleNeverNull = true
	defer func() { eval.PlantOutHandleNeverNull = false }()
	if out, err := buildAndRun(t, src, "windows", ""); err == nil && strings.Contains(out, "3309\n0") {
		t.Errorf("PlantOutHandleNeverNull: %q still says none, so the test cannot fail", out)
	}
}
