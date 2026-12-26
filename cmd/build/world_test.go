package build

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// THE WORLD OUTSIDE (lib/next: path, calendar, files, console), each held to what its file says of itself. The judge is Go's library, or the law, and for the files the disk, looked at by Go.

// calendarLaw prints a sum over days A, A + 1, … before B, each with a time of day of its own, of everything `of` answers, and counts the days whose way back is another moment, or whose `days` is not
// the day, or that `real` denies.
const calendarLaw = `use io
use next/calendar

export fn main() {
    (sum, bad) = loop d = A, sum = 0, bad = 0 invariant A <= d && 0 <= sum && sum < 1000000007 && 0 <= bad {
        d >= B || bad > 1000 -> (sum, bad)
        else -> {
            t = d * 86400000 + (d - A) * 7919 % 86400000
            m = calendar.of(t)
            s = (((((((sum * 31 + m.year) % 1000000007 * 31 + m.month) % 1000000007 * 31 + m.day) % 1000000007 * 31 + m.weekday) % 1000000007 * 31 + m.hour) % 1000000007 * 31 + m.minute) % 1000000007 * 31 + m.second) % 1000000007
            ok = calendar.moment(m) == t && calendar.days(m.year, m.month, m.day) == d && calendar.real(m.year, m.month, m.day) && m.ms == t % 1000 + (if t % 1000 < 0 { 1000 } else { 0 })
            again(d + 1, s, if ok { bad } else { bad + 1 })
        }
    }
    // the numbers that are a day, of the first of the years: each is made to be one and no other is
    n = loop y = 1601, n = 0 invariant 1601 <= y && 0 <= n {
        y > 2001 -> n
        else -> {
            k = loop i = 0, k = 0 invariant 0 <= i && 0 <= k && k <= i { i >= 14 * 33 -> k; else -> again(i + 1, if calendar.real(y, i / 33, i % 33) { k + 1 } else { k }) }
            again(y + 1, n + k)
        }
    }
    ignore(io.print_line(decimal(sum) ++ " " ++ decimal(bad) ++ " " ++ decimal(n)))
    ignore(io.print_line(calendar.text(calendar.of(951782400000)) ++ " " ++ calendar.text(calendar.of(calendar.FIRST)) ++ " " ++ calendar.text(calendar.of(calendar.LAST))))
}
`

// EVERY DAY FROM 1601 TO 9999 is the date that Go says it is, and the way back is the way back: 3,067,671 days, so of the date nothing is left to chance. Of the times of a day, one each day.
func TestTheCalendarIsGos(t *testing.T) {
	planted.Beside(t)
	const first, last = -134774, 2932896
	sum := int64(0)
	for d := int64(first); d <= last; d++ {
		m := time.UnixMilli(d*86400000 + (d-first)*7919%86400000).UTC()
		for _, v := range []int{m.Year(), int(m.Month()), m.Day(), (int(m.Weekday())+6)%7 + 1, m.Hour(), m.Minute(), m.Second()} {
			sum = (sum*31 + int64(v)) % 1000000007
		}
	}
	// 401 years from 1601, of which 97 are leap ones
	want := fmt.Sprintf("%d 0 %d\n2000-02-29 00:00:00 1601-01-01 00:00:00 9999-12-31 23:59:59\n", sum, 401*365+97)
	src := strings.ReplaceAll(strings.ReplaceAll(calendarLaw, "A", fmt.Sprint(first)), "B", fmt.Sprint(last+1))
	for _, target := range codecTargets() {
		p, err := nextProgram(t, "../../lib", src, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if got := p(); got != want {
			t.Errorf("%s: %q, and Go says %q", target, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{
		{"every hundredth year a leap one", "y % 4 == 0 && (y % 100 != 0 || y % 400 == 0)", "y % 4 == 0"},
		{"the week begun a day late", "weekday : z % 7 + 1", "weekday : (z + 1) % 7 + 1"},
		{"the last century of the 400 years no longer than another", "x == 3 && (q != 24 || c == 3)", "x == 3 && q != 24"},
	} {
		p, err := nextProgram(t, changedLibrary(t, "calendar.oro", f[1], f[2]), src, "go")
		if err == nil && p() == want {
			t.Errorf("%s is not seen", f[0])
		}
	}
}

// pathLaw asks of each text it is given what next/path says of it, one line each.
const pathLaw = `use io
use next/path
use os

fn yes(b ∈ Bool) (String) { if b { "1" } else { "0" } }

export fn main() {
    a = os.Args()
    loop i = 1 {
        i >= len(a) -> ()
        else -> {
            s = a[i]
            t = path.names(s)
            whole = if path.all_one(t) { path.of(t) } else { "?" }
            n = path.names(whole)
            same = if len(n) != len(t) { false } else { loop j = 0 { j >= len(t) || j >= len(n) -> true; n[j] == t[j] -> again(j + 1); else -> false } }
            ignore(io.print_line(yes(path.one(s)) ++ yes(path.windows(s)) ++ yes(path.portable(s)) ++ yes(path.inside(s)) ++ yes(same) ++ " " ++ decimal(len(t)) ++ " " ++ whole ++ "|" ++ path.last(s) ++ "|" ++ path.ending(s) ++ "|"))
            again(i + 1)
        }
    }
}
`

// the same answers by hand, from what path.oro says and not from its code
func pathSays(s string) string {
	yes := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	names := strings.Split(s, "/")
	one := func(n string) bool { return n != "" && n != "." && n != ".." && !strings.ContainsAny(n, "/\\") }
	keeps := func(n string) bool {
		if strings.ContainsAny(n, "<>:\"/\\|?*") || strings.IndexFunc(n, func(r rune) bool { return r < 32 }) >= 0 || strings.HasSuffix(n, ".") || strings.HasSuffix(n, " ") || n == "" {
			return false
		}
		stem, _, _ := strings.Cut(n, ".")
		stem = strings.ToUpper(strings.TrimRight(stem, " "))
		switch stem {
		case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
			return false
		}
		for _, d := range []string{"COM", "LPT"} {
			if rest, ok := strings.CutPrefix(stem, d); ok && slices.Contains([]string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³"}, rest) {
				return false
			}
		}
		return true
	}
	all, whole := !slices.ContainsFunc(names, func(n string) bool { return !one(n) }), "?"
	if all {
		whole = s
	}
	last, end := "", ""
	if i := strings.LastIndexAny(s, "/\\"); i < len(s)-1 {
		last = s[i+1:]
		if j := strings.LastIndexByte(last, '.'); j > 0 {
			end = last[j:]
		}
	}
	return yes(one(s)) + yes(keeps(s)) + yes(one(s) && keeps(s) && len(s) <= 255) + yes(all) + yes(all) + fmt.Sprintf(" %d %s|%s|%s|", len(names), whole, last, end)
}

func TestAPathIsItsNames(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	texts := []string{"a", ".", "..", "...", "a/b", "a//b", "/a", "a/", `a\b`, "a.", "a ", "nul", "NUL.txt", "com1", "COM¹.x", "com0", "com10", "console", ".profile", "a.tar.gz", "a.b/c", "x/.git", "é.jpg", "a:b", "a?b",
		"nul .txt", "conin$", "aux/b", strings.Repeat("a", 255), strings.Repeat("a", 256), strings.Repeat("é", 128), " a"}
	pieces := []string{"/", "/", "\\", ".", "..", "a", "b", "nul", "com", "1", " ", "é", "😀", "|", "lpt9", "$"}
	for len(texts) < 160 {
		s := ""
		for n := 1 + r.Intn(7); n > 0; n-- {
			s += pieces[r.Intn(len(pieces))]
		}
		texts = append(texts, s)
	}
	wrong := func(target, lib string) []string {
		p, err := nextProgram(t, lib, pathLaw, target)
		if err != nil {
			return []string{err.Error()}
		}
		got := strings.Split(strings.TrimSuffix(p(texts...), "\n"), "\n")
		if len(got) != len(texts) {
			return []string{fmt.Sprintf("%d lines for %d texts: %q", len(got), len(texts), got[0])}
		}
		var out []string
		for i, s := range texts {
			if want := pathSays(s); got[i] != want {
				out = append(out, fmt.Sprintf("%s: %q: %q, and it is %q", target, s, got[i], want))
			}
		}
		return out
	}
	for _, target := range []string{"go", "windows"} {
		for _, w := range wrong(target, "../../lib") {
			t.Error(w)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{
		{"a folder's own name one that can be inside", "i < 2 || b[i - 1] == 47 || b[i - 1] == 92 -> \"\"", "i < 1 -> \"\""},
	} {
		if len(wrong("go", changedLibrary(t, "path.oro", f[1], f[2]))) == 0 {
			t.Errorf("%s is not seen", f[0])
		}
	}
}
