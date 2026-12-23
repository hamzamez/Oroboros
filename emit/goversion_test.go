package emit

import "testing"

// The `go` line is the declarations' Go, and an older installed one's own (goversion.go).
func TestTheGoLineIsNoNewerThanTheInstalled(t *testing.T) {
	t.Parallel()
	for installed, want := range map[string]string{"go1.27.5": "1.27", "go1.26.3": "1.26", "go1.31": "1.27", "go1.27rc1": "1.27", "": "1.27", "devel go1.28-abc": "1.27"} {
		if got := goLine(installed); got != want {
			t.Errorf("installed %q: the line says %s, want %s", installed, got, want)
		}
	}
	if installedGo() == "" {
		t.Error("the installed Go is not found, and it is running this test")
	}
}
