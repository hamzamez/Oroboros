package emit

import (
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// THE GO A PROGRAM IS (goline-2026-12-22). A module's `go` line says which release of Go it was written for, and Go gives it that release's behaviour, by the defaults of GODEBUG as by the language: written 1.21, ServeMux read its patterns as 1.21's did and TLS took what
// 1.21's took, where every declaration in targets/go says what 1.27's do. So the line is the Go the declarations are read from, or the installed one where that is older, which has no later behaviour to give.

// DeclaredGo is the Go targets/go is read from and checked against (gauntlet/stdlib's measuredOn, TestTheGoLineIsTheDeclarationsGo).
const DeclaredGo = "go1.27"

// goLine is the line for an installed Go, "" or no release where it is not known.
func goLine(installed string) string {
	if PlantOldGoLine {
		return "1.21"
	}
	v := DeclaredGo
	if l := version.Lang(installed); l != "" && version.Compare(l, v) < 0 {
		v = l
	}
	return strings.TrimPrefix(v, "go")
}

// PlantOldGoLine writes the line of a Go long past, as before (TestAProgramRunsAsTheGoItsDeclarationsSay).
var PlantOldGoLine bool

// installedGo is the version of the `go` a build runs: the VERSION file beside it, or its own answer where there is none.
func installedGo() string {
	bin, err := exec.LookPath("go")
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(bin); err == nil {
		bin = real
	}
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(bin)), "VERSION")); err == nil {
		first, _, _ := strings.Cut(string(b), "\n")
		if first = strings.TrimSpace(first); version.IsValid(first) {
			return first
		}
	}
	out, err := exec.Command(bin, "env", "GOVERSION").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
