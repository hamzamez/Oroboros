package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

// A TEXT IS NOT GIVEN TO A FUNCTION THAT READS IT IN ANOTHER CODE PAGE (winseven-2026-12-26 §2): a program's text is UTF-8, and where a page says that an A form's is the console's code page's or a language's, `apart code page`, a
// `String` in its declaration claims of é what is false. The draft refuses such a form; this asks every declaration of every layer a windows program loads, a person's too, and what a record they take holds.
func misread(coded map[string]bool, texts map[string]string) (bad []string) {
	sets := map[string]string{}
	reSet := regexp.MustCompile(`(?m)^\s*(?:pub )?set (\w+) = ([^\n]*)`)
	for name, s := range texts {
		mod := strings.TrimSuffix(filepath.Base(name), ".oro")
		for _, g := range reSet.FindAllStringSubmatch(s, -1) {
			sets[mod+"."+g[1]] = g[2]
		}
	}
	reLetters := regexp.MustCompile(`\bString\b|\bHostText\b`)
	reName := regexp.MustCompile(`\b(?:(\w+)\.)?([A-Za-z_]\w*)\b`)
	var letters func(mod, set string, deep int) bool
	letters = func(mod, set string, deep int) bool {
		if reLetters.MatchString(set) {
			return true
		}
		if deep > 8 {
			return false
		}
		for _, g := range reName.FindAllStringSubmatch(set, -1) {
			m := g[1]
			if m == "" {
				m = mod
			}
			if s, ok := sets[m+"."+g[2]]; ok && letters(m, s, deep+1) {
				return true
			}
		}
		return false
	}
	reFn := regexp.MustCompile(`(?s)(?:^|\n)\s*(?:pub )?fn (\w+)(\([^\n]*?)\{\s*host \w+ call (\w+)`)
	for name, s := range texts {
		mod := strings.TrimSuffix(filepath.Base(name), ".oro")
		for _, g := range reFn.FindAllStringSubmatch(s, -1) {
			if head, _, _ := strings.Cut(g[2], " where "); coded[g[3]] && letters(mod, head, 0) {
				bad = append(bad, name+": "+g[1]+" calls "+g[3])
			}
		}
	}
	return bad
}

func TestNoTextIsReadInAnotherCodePage(t *testing.T) {
	t.Parallel()
	claims, err := winhdr.ReadClaims(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	coded := map[string]bool{}
	for _, c := range claims {
		if c.Says != "apart" {
			continue
		}
		_, fn, _ := strings.Cut(c.Name, ".")
		switch c.Arg {
		case "code page":
			coded[strings.TrimSuffix(fn, "W")+"A"] = true
		case "less":
		default:
			t.Errorf("%s is apart, and %q says not why: `code page`, or `less`", c.Name, c.Arg)
		}
	}
	if len(coded) < 20 {
		t.Fatalf("%d functions of another code page, fewer than there are", len(coded))
	}
	texts := map[string]string{}
	for _, dir := range []string{"targets/win32", "targets/windows", "targets/windows32", "targets/windows-v3", "targets/llvm", "lib"} {
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(dir)), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".oro") {
				return err
			}
			b, err := os.ReadFile(p)
			texts[p] = string(b)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range misread(coded, texts) {
		t.Errorf("%s, whose page says that its text is in another code page than a program's: declare its UTF-16 form", b)
	}
	// planted: the three that shipped, a text given, a format of two lines written by hand, and a record that holds one
	for _, s := range []string{
		"    pub fn SetConsoleTitleA(lpConsoleTitle ∈ String) (r ∈ minwindef.BOOL) where nulfree(lpConsoleTitle) { host expr call SetConsoleTitleA stdcall lib \"kernel32\" }\n",
		"    pub fn GetDateFormatA(l ∈ winnt.LCID, p ∈ String, b ∈ Array(0..255) inout) (r ∈ minwindef.INT) where nulfree(p) {\n        host expr call GetDateFormatA stdcall lib \"kernel32\"\n    }\n",
		"    pub set NUMBERFMTA = record { NumDigits ∈ minwindef.UINT, lpDecimalSep ∈ Option(String) }\n    pub fn numbered(f ∈ NUMBERFMTA, b ∈ Array(0..255) inout) (r ∈ minwindef.INT) { host expr call GetNumberFormatA(1033, 0, NULL, &f, b, len(b)) stdcall lib \"kernel32\" }\n",
	} {
		if len(misread(coded, map[string]string{"planted.oro": s})) != 1 {
			t.Errorf("planted, and it is not seen:\n%s", s)
		}
	}
	if bad := misread(coded, map[string]string{"bytes.oro": "    pub fn GetConsoleTitleA(b ∈ Array(0..255) inout) (r ∈ minwindef.DWORD) { host expr call GetConsoleTitleA(b, len(b)) stdcall lib \"kernel32\" }\n"}); len(bad) != 0 {
		t.Errorf("a form over bytes says nothing of letters, and is refused: %v", bad)
	}
}
