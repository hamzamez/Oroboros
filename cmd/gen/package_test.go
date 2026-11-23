package main

import (
	"strings"
	"testing"
)

// THE GO PACKAGE IS THE CALLER'S (-package). gen wrote `package gauntlet`, the
// benchmark package's name, whatever the file was for, so a Go project using
// the file had to put it in a directory named gauntlet (the book's §0.5). The
// default stays gauntlet, which every recorded emission declares; a name Go
// cannot declare is refused, and so is the flag on a target whose backend is
// not Go, where it would name nothing.
func TestTheGoPackageIsTheCallers(t *testing.T) {
	const src = "export fn twice_plus(n ∈ 0..100) (Int) { n * 2 + 1 }\n"
	set := func(name string, given bool) func() {
		old, oldSet := goPackage, packageSet
		goPackage, packageSet = name, given
		return func() { goPackage, packageSet = old, oldSet }
	}
	if code, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil || !strings.Contains(code, "\npackage gauntlet\n") {
		t.Errorf("by default the file declares package gauntlet: %v\n%s", err, code)
	}
	restore := set("calc", true)
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	restore()
	if err != nil || !strings.Contains(code, "\npackage calc\n") {
		t.Errorf("-package calc should declare package calc: %v\n%s", err, code)
	}
	for _, bad := range []string{"1x", "func", "_", "a-b", ""} {
		restore := set(bad, true)
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		restore()
		if err == nil || !strings.Contains(err.Error(), "is not a Go package name") {
			t.Errorf("-package %q should be refused as no Go package name, got %v", bad, err)
		}
	}
	for _, target := range []string{"js", "java", "windows"} {
		restore := set("calc", true)
		_, err := surfaceGen(t, target, map[string]string{"p.oro": src})
		restore()
		if err == nil || !strings.Contains(err.Error(), "-package names the Go package") {
			t.Errorf("-package on %s should be refused, its file has no package: %v", target, err)
		}
	}
}
