package planted

import "testing"

// A test's faults are due in a plain run, in an incremental one where its file is edited,
// and not otherwise.
func TestAFaultIsDueWhereItsTestIsEdited(t *testing.T) {
	t.Setenv("ORO_FAULTS", "")
	if !Due(t) {
		t.Error("a run from scratch asks for every fault")
	}
	t.Setenv("ORO_FAULTS", "edited")
	t.Setenv("ORO_FAULT_FILES", "cmd/build/absent_test.go;ir/ir_test.go")
	if Due(t) {
		t.Error("an incremental run, this file not edited: its faults are not due")
	}
	t.Setenv("ORO_FAULT_FILES", "ir/ir_test.go;planted/planted_test.go")
	if !Due(t) {
		t.Error("an incremental run, this file edited: its faults are due")
	}
	for _, c := range []struct {
		file, list string
		want       bool
	}{
		{"/d/oroboros/cmd/build/a_test.go", "cmd/build/a_test.go", true},
		{"/d/oroboros/cmd/build/aa_test.go", "cmd/build/a_test.go", false},
		{"/d/oroboros/xcmd/build/a_test.go", "cmd/build/a_test.go", false},
		{"/d/oroboros/cmd/build/a_test.go", "", false},
	} {
		if Edited(c.file, c.list) != c.want {
			t.Errorf("%s of %q: want %v", c.file, c.list, c.want)
		}
	}
}
