package winhdr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// WriteEvidence reads the SDK and writes the rows, what no import library has, and nothing else.
func WriteEvidence(dir, targets string) error {
	clang, err := Clang()
	if err != nil {
		return err
	}
	sdk, err := NewestSDK()
	if err != nil {
		return err
	}
	units, err := Units(filepath.Join(dir, "headers.txt"))
	if err != nil {
		return err
	}
	lk, lk86, err := Libraries(sdk, filepath.Join(dir, "dlls.txt"))
	if err != nil {
		return err
	}
	claims, err := ReadClaims(dir)
	if err != nil {
		return err
	}
	coms, err := ReadWanted(dir)
	if err != nil {
		return err
	}
	rows, unlinked, macros, err := Gather(units, func(u Unit, t string) (*Header, error) { return ReadUnit(clang, sdk, Triples[t], u) }, lk, lk86, TypesSaid(claims), coms)
	if err != nil {
		return err
	}
	// the constants of the headers a program calls a function of, those a person wrote, and winerror.h's, which are what GetLastError answers
	hand, err := ReadHand(targets)
	if err != nil {
		return err
	}
	m := NewModel(rows, claims, hand)
	m.Draft()
	want := map[string]bool{"winerror": true}
	for h := range hand {
		want[h] = true
	}
	for h := range m.fns {
		want[h] = true
	}
	var of func(mod string)
	of = func(mod string) {
		if !want["of "+mod] {
			want["of "+mod], want[mod] = true, true
			for up := range m.uses[mod] {
				of(up)
			}
		}
	}
	for _, r := range rows { // and of each interface asked for, and of what its methods' sets are of: dcommon.h declares no function, and D2D1_ALPHA_MODE is its
		if r.Kind == "interface" {
			of(r.Header)
		}
	}
	consts, not, err := Constants(clang, sdk, units, macros, want)
	if err != nil {
		return err
	}
	fmt.Printf("%d constants, and %d other names\n", len(consts), not)
	rows = append(rows, consts...)
	old, _ := filepath.Glob(filepath.Join(dir, "*.tsv"))
	for _, f := range old {
		if b := filepath.Base(f); !strings.HasPrefix(b, "prose") && b != "lends.tsv" { // a person's
			os.Remove(f)
		}
	}
	for h, text := range FileRows(rows) {
		if err := os.WriteFile(filepath.Join(dir, h+".tsv"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	by := map[string][]string{}
	for _, r := range unlinked {
		k := r.Header + "\t" + r.Facts["no"]
		by[k] = append(by[k], r.Name)
	}
	var b strings.Builder
	b.WriteString("# What a header declares and no DLL has by the SDK's import libraries: COM's proxies, inline work of the compiler's, a function a program itself defines. The header, why, the functions.\n")
	for _, k := range sorted(by) {
		sort.Strings(by[k])
		b.WriteString(k + "\t" + strings.Join(by[k], " ") + "\n")
	}
	return os.WriteFile(filepath.Join(dir, "unlinked.tsv"), []byte(b.String()), 0o644)
}

// Libraries reads the import libraries of both machines, a person's choice among DLLs applied.
func Libraries(sdk, dlls string) (x64, x86 *Linkage, err error) {
	x64 = &Linkage{}
	if x64.Idx, x64.Bind, x64.DLLs, x64.NLib, err = LibIndex(sdk); err != nil {
		return nil, nil, err
	}
	x86 = &Linkage{}
	if x86.Idx, x86.Bind, x86.DLLs, x86.NLib, err = LibIndexOf(sdk, "x86"); err != nil {
		return nil, nil, err
	}
	if err := x64.Overruled(dlls); err != nil {
		return nil, nil, err
	}
	x64.NameNumbered(filepath.Join(os.Getenv("SystemRoot"), "System32"))
	return x64, x86, nil
}

// DraftOf is the draft of the evidence, over what a person wrote.
func DraftOf(dir, targets string) (*Model, map[string]string, error) {
	rows, err := ReadRows(dir)
	if err != nil {
		return nil, nil, err
	}
	claims, err := ReadClaims(dir)
	if err != nil {
		return nil, nil, err
	}
	hand, err := ReadHand(targets)
	if err != nil {
		return nil, nil, err
	}
	m := NewModel(rows, claims, hand)
	if len(m.R.Bad) > 0 {
		return nil, nil, fmt.Errorf("a row is not read: %s", m.R.Bad[0])
	}
	m.Draft()
	return m, m.Files(), nil
}

// Merge puts a module's draft below what a person wrote of it.
func Merge(path, draft string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		h := strings.TrimSuffix(filepath.Base(path), ".oro")
		if m := regexp.MustCompile(`(?m)^module windows/(\w+)/`).FindStringSubmatch(draft); m != nil { // COM's
			return "// COM's " + h + ", as the Windows SDK 10.0.26100.0 declares it in " + m[1] + ".h: each method's place and prototype are its line of gauntlet/stdlib/win32/" + m[1] + ".tsv (docs/com-research.md §4).\n" + draft
		}
		return "// " + h + ".h (ADR 0126), as the Windows SDK 10.0.26100.0 declares it: each function's prototype is its line of gauntlet/stdlib/win32/" + h + ".tsv.\n" + draft
	}
	hand, _, _ := strings.Cut(string(b), Mark)
	return strings.TrimRight(hand, "\n") + "\n" + draft
}

// OnlyDraft says a file holds nothing a person wrote.
func OnlyDraft(path string) bool {
	b, err := os.ReadFile(path)
	hand, _, drafted := strings.Cut(string(b), Mark)
	return err == nil && drafted && !strings.Contains(hand, "module ")
}

// Reason is a reason without what it is of, for counting.
func Reason(why string) string {
	for _, k := range []string{"a table of", "SAL says", "it is in several DLLs", "a count written", "its convention", "an address, ", "it is in "} {
		if strings.HasPrefix(why, k) {
			return k + " …"
		}
	}
	if a, b, ok := strings.Cut(why, ": "); ok && !strings.Contains(a, " ") {
		if strings.HasPrefix(b, "its field") {
			switch {
			case strings.Contains(b, "is an array of"):
				return "a record with an array of what is no byte"
			case strings.Contains(b, " is a "):
				return "a record in a record that has no set"
			}
			return "a record with a field that has no set"
		}
		for _, k := range []string{"has a field of bits", "is as long as the rest of it", "by value, and"} {
			if strings.Contains(b, k) {
				return "a record: … " + k
			}
		}
		return "a record: " + b
	}
	return why
}
