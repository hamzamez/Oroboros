package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// targetPubFrag is a fragment of module hx on Go: a host operation in its interface, a definition that is the target's
// own, and a definition in the interface that calls it.
const targetPubFrag = "provides go hx {\n" +
	"    pub fn twice(n ∈ 0..100) (0..200) pure { host expr \"(2 * ${n})\" }\n" +
	"    fn raw(n ∈ 0..100) (0..300) { 3 * n }\n" +
	"    pub fn thrice(n ∈ 0..100) (0..300) { raw(n) }\n" +
	"}\n"

// A TARGET MODULE'S INTERFACE IS WHAT IT MARKS `pub` (ADR 0078, set-aside-2026-12-07 item 1): a program names what a
// target module makes `pub`, a definition of the module uses what it does not, and a program naming that is refused as
// a program module's private name is. THE PLANTED FAULT reads no target's interface, and the private name compiles.
func TestATargetModulesInterfaceIsWhatItMarksPub(t *testing.T) {
	ok := "use io\nuse hx\n\nexport fn main() {\n    io.print_int(hx.twice(4) + hx.thrice(5))\n}\n"
	got, err := runFrag(t, targetPubFrag, ok, "go")
	if err != nil || got != "23" {
		t.Fatalf("its interface, and a definition using the target's own: got %q, %v; want 23", got, err)
	}
	private := "use io\nuse hx\n\nexport fn main() {\n    io.print_int(hx.raw(4))\n}\n"
	_, err = runFrag(t, targetPubFrag, private, "go")
	if err == nil || !strings.Contains(err.Error(), "does not make it `pub`") || !strings.Contains(err.Error(), "raw") {
		t.Errorf("a program naming the target's own: want it refused naming raw, got %v", err)
	}
	emit.PlantTargetPubUnread = true
	got, err = runFrag(t, targetPubFrag, private, "go")
	emit.PlantTargetPubUnread = false
	if err != nil || got != "12" {
		t.Errorf("with no target's interface read, the private name should compile, the fault seen: got %q, %v", got, err)
	}
	// a module that marks nothing hides every member, as a program's library does (ADR 0078's closed hole)
	none := "provides go hx {\n    fn twice(n ∈ 0..100) (0..200) pure { host expr \"(2 * ${n})\" }\n}\n"
	_, err = runFrag(t, none, "use io\nuse hx\n\nexport fn main() {\n    io.print_int(hx.twice(4))\n}\n", "go")
	if err == nil || !strings.Contains(err.Error(), "does not make it `pub`") {
		t.Errorf("a module marking nothing: want its member refused, got %v", err)
	}
}
