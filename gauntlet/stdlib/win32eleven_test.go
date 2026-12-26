package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// THE ELEVENTH STAGE (wineleven-2026-12-26): a text whose length is said apart from it.
//
// A text ends at its zero, so the host may read len + 1 bytes of it. Where the host is told a length n besides, it reads n, whatever the zero says, and n <= len is owed: a declaration that takes a text and, right after it,
// a count that nothing holds lets Windows read past the end. So the two are one table and its length, or a line here says what the number is.

// apart are the numbers right after a text that are not its length, each with what it is.
var apart = map[string]string{
	"cimfs.CimCreateAlternateStream streamSize":             "of the stream that is made",
	"clusapi.SetClusterQuorumResource dwMaxQuoLogSize":      "of the log of the quorum, at most",
	"clusapi.SetClusterQuorumResourceEx dwMaxQuorumLogSize": "of the log of the quorum, at most",
	"imagehlp.EnumDirTree cb":                               "a function that is called back, or none, and no number",
	"imagehlp.EnumDirTreeW cb":                              "a function that is called back, or none, and no number",
	"setupapi.SetupAddToDiskSpaceListA FileSize":            "of the file that is to be put there",
	"winbase.CreateMailslotA nMaxMessageSize":               "of a message, at most",
	"wininet.CreateUrlCacheEntryA dwExpectedFileSize":       "of the file that is to be kept",
	"winineti.CreateUrlCacheEntryExW dwExpectedFileSize":    "of the file that is to be kept",
	"winineti.FreeUrlCacheSpaceA dwSize":                    "how many percent of the cache are to be freed, and not of the path",
}

var (
	reTaken  = regexp.MustCompile(`(?m)^    pub fn (\S+?)\((.*?)\) \(.*?\)(?: where (.*?))?(?: ensure .*?)? \{ host`)
	reLength = regexp.MustCompile(`(?i)^(cch|cb)|(size|len|len_|length|chars|bytes)$`)
)

// lengthsApart gives each count right after a text, in a header's declarations, that no condition holds.
func lengthsApart(header, src string) (out []string) {
	for _, m := range reTaken.FindAllStringSubmatch(src, -1) {
		ps := strings.Split(m[2], ", ")
		for i := range len(ps) - 1 {
			text, set, _ := strings.Cut(ps[i], " ∈ ")
			count, of, _ := strings.Cut(ps[i+1], " ∈ ")
			if set != "String" && !strings.Contains(m[3], text+"[len("+text+")-1] == 0") || !reLength.MatchString(count) || strings.HasPrefix(of, "Array") || of == "String" {
				continue
			}
			if !regexp.MustCompile(`\b` + count + `\b`).MatchString(m[3]) {
				fn, _, _ := strings.Cut(m[1], "_null") // its forms with a text left out say no more
				if f := header + "." + fn + " " + count; !slices.Contains(out, f) {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

func TestATextsLengthIsNotSaidApart(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join(root, "targets", "win32", "*.oro"))
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	read := 0
	var found []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		read += len(reTaken.FindAllString(string(b), -1))
		found = append(found, lengthsApart(strings.TrimSuffix(filepath.Base(f), ".oro"), string(b))...)
	}
	if read < 7000 {
		t.Errorf("%d declarations read, and there are above 7,000", read)
	}
	for _, f := range found {
		if apart[f] == "" {
			t.Errorf("%s: a number right after a text, which nothing holds to it: the host may read so many bytes, and past the end", f)
		}
	}
	for f := range apart {
		if !slices.Contains(found, f) {
			t.Errorf("%s is said to be no length, and is not there", f)
		}
	}
	// PLANTED: phoneSetDisplay as it was drafted until this stage, and a wide one
	for _, was := range []string{
		"    pub fn phoneSetDisplay(hPhone ∈ HPHONE, lpsDisplay ∈ String, dwSize ∈ minwindef.DWORD) (r ∈ winnt.LONG) where nulfree(lpsDisplay) { host expr call phoneSetDisplay stdcall lib \"tapi32\" }",
		"    pub fn GetStringScripts(lpString ∈ Array(0..255), cchString ∈ minwindef.INT) (r ∈ minwindef.INT) where lpString[len(lpString)-1] == 0 ensure lpString' ↦ _ { host expr call GetStringScripts stdcall lib \"kernel32\" }",
	} {
		if len(lengthsApart("was", was)) != 1 {
			t.Errorf("not seen: %s", was)
		}
	}
}
