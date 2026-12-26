package stdlib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A RECORD IS AS LONG AS IT IS, AND THE HOST IS TOLD NO MORE (winsix-2026-12-26). Two ways a draft let Windows read or write past a record a program gave, each of which shipped:
//
//   - a field of the record says how long it is, and a program could write any number there: dwSize, dmSize. The layout writes it (the claim `size`);
//   - a cell beside the record says how long its memory is, and a program could write any number there: RasEnumDevicesW(&a1, &a2, &a3), told of 65536 bytes, wrote nine records over the memory of one.
//
// Read off the declarations' text, of the functions a program may call.
var (
	reRecord  = regexp.MustCompile(`(?m)^\s*(?:pub )?set (\w+) = record \{ (.*) \}$`)
	reByAddr  = regexp.MustCompile(`(?m)^\s*pub fn (\w+)\((.*?)\) \((.*?)\)(.*?)\{ host \w+ call \w+\((.*)\)`)
	reOwnSize = regexp.MustCompile(`^(cb|cb(Size|Struct|Structure)|[a-z]*[sS]ize[oO]f[sS]truct|(dw|n|ul|u|l|dm|lcs|ph)?Size|[a-z]*Struct(ure)?Size|dw(OS)?VersionInfoSize|CD_ulSize|(c|n|dw)Length|dmDriverExtra)$`)
	reCount   = regexp.MustCompile(`^(minwindef\.|basetsd\.)?(DWORD|UINT|ULONG|WORD|USHORT|INT|LONG|UINT32|SIZE_T)$`)
)

// The sizes that are not the record's own, or that a condition of the function's bounds.
var notItsOwnSize = map[string]string{
	"mmeapi.WAVEFORMATEX.cbSize":             "how much follows it, and each function asks for 0",
	"icm.PROFILEHEADER.phSize":               "the profile's, of which this is the head, and it is only answered",
	"winnt.PERFORMANCE_DATA.Size":            "only answered",
	"vfw.ICINFO.dwSize":                      "only answered",
	"winddi.EMFINFO.nSize":                   "only answered",
	"msdelta.DELTA_HASH.HashSize":            "of the hash, and only answered",
	"processthreadsapi.STARTUPINFOW.cb":      "only answered",
	"winbase.MEMORYSTATUS.dwLength":          "only answered",
	"ual.UAL_DATA_BLOB.Size":                 "it has no page to say whose it is",
	"consoleapi2.CONSOLE_CURSOR_INFO.dwSize": "how much of a cell the cursor fills, in hundredths",
}

// The cells beside a record that are no size of it.
var notItsRoom = map[string]string{
	"clusapi.ClusterRegQueryInfoKey": "each is one number answered", "imm.ImmGetCandidateWindow": "an index",
	"powrprof.WritePwrScheme": "the scheme's number, answered", "securitybaseapi.MapGenericMask": "the mask that is mapped",
	"shlwapi.SHFormatDateTimeA": "flags", "wlanapi.WlanGetProfile": "flags", "qos2.QOSAddSocketToFlow": "a flow's number",
	"winuser.BroadcastSystemMessageExA": "which kinds of receiver", "peerdist.PeerDistServerPublishStream": "",
}

func pastARecord(files map[string]string) (bad []string, records, cells int) {
	fields := map[string][][2]string{}
	for mod, text := range files {
		for _, m := range reRecord.FindAllStringSubmatch(text, -1) {
			for _, f := range strings.Split(m[2], ", ") {
				if n, s, ok := strings.Cut(f, " ∈ "); ok {
					fields[mod+"."+m[1]] = append(fields[mod+"."+m[1]], [2]string{n, s})
				}
			}
		}
	}
	said := map[string]bool{}
	for mod, text := range files {
		for _, m := range reByAddr.FindAllStringSubmatch(text, -1) {
			fn, dom, args := mod+"."+m[1], strings.Split(m[4], " ensure ")[0], ", "+m[5]+", "
			base := strings.Split(m[1], "_")[0]
			rec, cell := "", ""
			for _, p := range strings.Split(m[2]+", "+m[3], ", ") {
				n, s, _ := strings.Cut(p, " ∈ ")
				if !strings.Contains(args, ", &"+n+", ") {
					continue
				}
				s, wrote := strings.CutSuffix(s, " inout")
				if wrote && reCount.MatchString(s) && !regexp.MustCompile(`\b`+n+`\b`).MatchString(dom) {
					cell = n
				}
				if !strings.Contains(s, ".") {
					s = mod + "." + s
				}
				if fields[s] == nil {
					continue
				}
				records++
				if wrote {
					rec = n
				}
				for _, f := range fields[s] {
					k := s + "." + f[0]
					if reOwnSize.MatchString(f[0]) && reCount.MatchString(f[1]) && notItsOwnSize[k] == "" && !said[k] {
						said[k] = true
						bad = append(bad, fmt.Sprintf("%s: a program writes how long the record is, and %s believes it", k, fn))
					}
				}
			}
			if rec != "" && cell != "" {
				cells++
				if _, ok := notItsRoom[mod+"."+base]; !ok {
					bad = append(bad, fmt.Sprintf("%s: nothing bounds %s, and beside it %s is one record", fn, cell, rec))
				}
			}
		}
	}
	return bad, records, cells
}

func TestARecordIsAsLongAsTheHostIsTold(t *testing.T) {
	t.Parallel()
	paths, err := filepath.Glob("../../targets/win32/*.oro")
	if err != nil || len(paths) < 200 {
		t.Fatalf("%d files: %v", len(paths), err)
	}
	files := map[string]string{}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		files[strings.TrimSuffix(filepath.Base(p), ".oro")] = string(b)
	}
	bad, records, _ := pastARecord(files)
	for _, b := range bad {
		t.Error(b)
	}
	if records < 800 {
		t.Errorf("%d records by address: the pattern reads nothing", records)
	}
	// what shipped, and what is right
	was := "    pub set RASDEVINFOW = record { dwSize ∈ minwindef.DWORD, szDeviceName ∈ Array(0..255) }\n" +
		"    pub fn RasEnumDevicesW_a1(a1 ∈ RASDEVINFOW inout, a2 ∈ minwindef.DWORD inout) (a3 ∈ minwindef.DWORD, r ∈ minwindef.DWORD) { host expr call RasEnumDevicesW(&a1, &a2, &a3) stdcall lib \"rasapi32\" }\n"
	is := "    pub set WINDOWINFO = record { dwStyle ∈ minwindef.DWORD }\n" +
		"    pub fn GetWindowInfo(h ∈ windef.HWND, pwi ∈ WINDOWINFO inout) (r ∈ minwindef.BOOL) { host expr call GetWindowInfo(h, &pwi) stdcall lib \"user32\" }\n"
	if bad, _, _ := pastARecord(map[string]string{"ras": was, "winuser": is}); len(bad) != 2 {
		t.Errorf("the declaration that shipped is not refused twice: %q", bad)
	}
}
