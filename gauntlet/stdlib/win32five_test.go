package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// WHAT FREES IS GIVEN WHAT THE HOST MADE. A function that frees is told where a piece of memory is, and Windows' header may call that piece a text, as WerFreeString's does and FreeEnvironmentStringsW's: a draft
// that lent it a program's own table had the host free memory of the program (winfive-2026-12-26). So no public function that frees takes a table or a text. The word is asked for as Win32 writes it, `Free` with
// a capital or nothing after it, and four names that hold it free nothing they are given.
var frees = regexp.MustCompile(`pub fn (\w*(?:Free|Dealloc|Release)(?:[A-Z]\w*)?)\(([^{]*?)\) \(`)

var freesNothingGiven = map[string]string{
	"GetDiskFreeSpaceA": "the free space of a disk", "GetDiskFreeSpaceExA": "the free space of a disk", "SHGetDiskFreeSpaceExA": "the free space of a disk",
	"FreeUrlCacheSpaceA":            "space of the cache, by its path",
	"CM_Query_Arbitrator_Free_Data": "it asks what is free", "CM_Query_Arbitrator_Free_Data_Ex": "it asks what is free",
	"CM_Query_Arbitrator_Free_Size": "it asks what is free", "CM_Query_Arbitrator_Free_Size_Ex": "it asks what is free",
}

func freesTheirs(file, text string) []string {
	var bad []string
	for _, m := range frees.FindAllStringSubmatch(text, -1) {
		if (strings.Contains(m[2], "Array(") || strings.Contains(m[2], "∈ String")) && freesNothingGiven[strings.TrimSuffix(m[1], "_null")] == "" {
			bad = append(bad, file+"."+m[1])
		}
	}
	return bad
}

func TestWhatFreesTakesNoTable(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../targets/win32/*.oro")
	if err != nil || len(files) < 200 {
		t.Fatalf("%d files: %v", len(files), err)
	}
	seen := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		seen += len(frees.FindAll(b, -1))
		for _, bad := range freesTheirs(strings.TrimSuffix(filepath.Base(f), ".oro"), string(b)) {
			t.Errorf("%s frees, and takes a program's table or text", bad)
		}
	}
	if seen < 60 {
		t.Errorf("%d functions that free: the pattern reads nothing", seen)
	}
	// the declaration that shipped, and one that is right
	was := "    pub fn WerFreeString(pwszStr ∈ Array(0..255)) () where len(pwszStr) >= 2 { host stmt call WerFreeString lib \"wer\" }\n"
	is := "    pub fn LocalFree(m ∈ minwindef.HLOCAL) (r ∈ minwindef.HLOCAL) { host expr call LocalFree lib \"kernel32\" }\n"
	if bad := freesTheirs("werapi", was+is); len(bad) != 1 || bad[0] != "werapi.WerFreeString" {
		t.Errorf("the declaration that shipped is not refused: %q", bad)
	}
}

// WHAT A PERSON KEEPS PRIVATE IS DRAFTED INTO NOTHING. A record is written by hand and private where its fields are the host's addresses, read as integers: the generator knows a record that has a set, so with
// CRYPT_OID_INFO written for `oids` it drafted CryptRegisterOIDInfo, which would have had Windows read a text at any number a program gave.
var privateSet = regexp.MustCompile(`(?m)^    set (\w+) = `)

func takesAPrivateSet(text string) []string {
	hand, drafted, _ := strings.Cut(text, "// ---- drafted")
	var bad []string
	for _, m := range privateSet.FindAllStringSubmatch(hand, -1) {
		takes := regexp.MustCompile(`(?m)^ +pub fn (\w+)\([^{]*∈ (?:Option\()?` + m[1] + `\b`)
		for _, f := range takes.FindAllStringSubmatch(drafted, -1) {
			bad = append(bad, f[1])
		}
	}
	return bad
}

func TestADraftTakesNoPrivateSet(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../targets/win32/*.oro")
	if err != nil || len(files) < 200 {
		t.Fatalf("%d files: %v", len(files), err)
	}
	seen := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		hand, _, _ := strings.Cut(string(b), "// ---- drafted")
		seen += len(privateSet.FindAllString(hand, -1))
		for _, bad := range takesAPrivateSet(string(b)) {
			t.Errorf("%s.%s is drafted, and takes a set the hand part keeps private", strings.TrimSuffix(filepath.Base(f), ".oro"), bad)
		}
	}
	if seen < 5 {
		t.Errorf("%d private sets: the pattern reads nothing", seen)
	}
	was := "    set CRYPT_OID_INFO = record { pszOID ∈ basetsd.ULONG_PTR }\n}\n// ---- drafted off x\n    pub fn CryptUnregisterOIDInfo(pInfo ∈ CRYPT_OID_INFO) (r ∈ minwindef.BOOL) { host expr call CryptUnregisterOIDInfo(&pInfo) }\n"
	if bad := takesAPrivateSet(was); len(bad) != 1 {
		t.Errorf("the draft that was is not refused: %q", bad)
	}
}
