package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A KIND THAT IS GIVEN HAS AN END (win32/README.md, "What another function ends"): what a declaration of `targets/win32` gives of a kind of prose_kinds.tsv's or prose_gdi.tsv's, another takes, of that kind or of one it is in. Without one no program could use it.
// And no kind of these is a HANDLE, which CloseHandle takes.
func TestEveryKindGivenHasItsEnd(t *testing.T) {
	t.Parallel()
	var rows []byte
	for _, f := range []string{"prose_kinds.tsv", "prose_gdi.tsv"} {
		b, err := os.ReadFile(filepath.Join("win32", f))
		if err != nil {
			t.Fatal(err)
		}
		rows = append(append(rows, b...), '\n')
	}
	kinds := map[string]bool{} // `module.K`
	for _, l := range strings.Split(string(rows), "\n") {
		f := strings.Split(l, "\t")
		if len(f) != 4 {
			continue
		}
		mod, name, _ := strings.Cut(f[0], ".")
		switch f[1] {
		case "handle":
			kinds[f[0]] = true
		case "kind":
			_, k, _ := strings.Cut(f[2], " ")
			if !strings.Contains(k, ".") {
				k = mod + "." + k
			}
			kinds[k] = true
		case "sub":
			kinds[mod+"."+name] = true
		}
	}
	if len(kinds) < 100 {
		t.Fatalf("%d kinds are read, and there are more", len(kinds))
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "targets", "win32", "*.oro"))
	if err != nil || len(files) == 0 {
		t.Fatal(err, "no declarations")
	}
	fn := regexp.MustCompile(`^\s*(?:pub )?fn (\w+)\((.*?)\) \((.*?)\)(?: where (.*?))?(?: ensure (.*?))? \{`)
	part := regexp.MustCompile(`(\w+) ∈ (?:Option\()?([\w.]+)`)
	axiom := regexp.MustCompile("^\\s*axiom (?:`windows/(\\w+)`\\.)?(\\w+) ⊆ (?:`windows/(\\w+)`\\.)?(\\w+)")
	given, taken, in := map[string]string{}, map[string]bool{}, map[string][]string{}
	for _, f := range files {
		mod := strings.TrimSuffix(filepath.Base(f), ".oro")
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		full := func(k string) string {
			if strings.Contains(k, ".") {
				return k
			}
			return mod + "." + k
		}
		for _, l := range strings.Split(string(src), "\n") {
			if a := axiom.FindStringSubmatch(l); a != nil {
				of, sup := mod, mod
				if a[1] != "" {
					of = a[1]
				}
				if a[3] != "" {
					sup = a[3]
				}
				in[of+"."+a[2]] = append(in[of+"."+a[2]], sup+"."+a[4])
			}
			m := fn.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			for _, p := range part.FindAllStringSubmatch(m[2], -1) {
				if strings.Contains(m[4], p[1]+" ↦ _") {
					taken[full(p[2])] = true
				}
			}
			for _, r := range part.FindAllStringSubmatch(m[3], -1) {
				if regexp.MustCompile(`\b` + r[1] + ` ↦ _`).MatchString(m[5]) {
					given[full(r[2])] = mod + "." + m[1]
				}
			}
		}
	}
	n := 0
	for k := range kinds {
		for _, s := range in[k] {
			taken[k] = taken[k] || taken[s]
		}
		if by, ok := given[k]; ok {
			n++
			if !taken[k] {
				t.Errorf("%s gives a %s, and nothing takes it", by, k)
			}
		}
		if in := in[k]; len(in) > 0 && strings.Contains(strings.Join(in, " "), "winnt.HANDLE") {
			t.Errorf("%s is a HANDLE, which CloseHandle takes", k)
		}
	}
	if n < 70 {
		t.Errorf("%d kinds are given, and there are more", n)
	}
	t.Logf("%d kinds, %d of them given", len(kinds), n)
}
