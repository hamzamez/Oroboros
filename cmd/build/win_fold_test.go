package build

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// advances reads a TrueType file and answers how far a character moves the pen, in 2048ths of an em: the glyph by cmap's table of format 4, and the glyph's advance by hmtx (the OpenType specification).
func advances(t *testing.T, file string) func(rune) int {
	b, err := os.ReadFile(file)
	if err != nil {
		t.Skip(err)
	}
	u16 := func(at int) int { return int(binary.BigEndian.Uint16(b[at:])) }
	u32 := func(at int) int { return int(binary.BigEndian.Uint32(b[at:])) }
	table := map[string]int{}
	for k := 0; k < u16(4); k++ {
		table[string(b[12+16*k:16+16*k])] = u32(12 + 16*k + 8)
	}
	if em := u16(table["head"] + 18); em != 2048 {
		t.Fatalf("%s: an em of %d", file, em)
	}
	cmap, hmtx, long := table["cmap"], table["hmtx"], u16(table["hhea"]+34)
	f := 0
	for k := 0; k < u16(cmap+2); k++ {
		if at := cmap + u32(cmap+4+8*k+4); u16(at) == 4 {
			f = at
		}
	}
	if f == 0 {
		t.Fatalf("%s: no cmap of format 4", file)
	}
	segs := u16(f + 6)
	return func(c rune) int {
		for k := 0; k < segs; k += 2 {
			end, start := u16(f+14+k), u16(f+16+segs+k)
			if int(c) > end || int(c) < start {
				continue
			}
			delta, at := u16(f+16+2*segs+k), f+16+3*segs+k
			g := int(c)
			if off := u16(at); off != 0 {
				g = u16(at + off + 2*(int(c)-start))
			}
			return u16(hmtx + 4*min((g+delta)&0xffff, long-1))
		}
		t.Fatalf("%s has no %q", file, c)
		return 0
	}
}

// LINES FOLDED BY WINDOWS' MEASURE (examples/win/fold.oro) ARE THE FONT FILE'S: a text's extent at 2048 a font's height is the sum of its characters' advances, and the lines are the greedy ones. The texts that are not ASCII are what gdi32's UTF-16 forms are for: its other forms measured é as two characters.
func TestLinesFoldedAreTheFontFilesWidths(t *testing.T) {
	texts := []string{
		"The quick brown fox jumps over the lazy dog, and the cafe's kind owner says nothing of it: 1234567890 times (at least).",
		"WWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW iiii", "one", "a  b", "", "café", "Ωμέγα και άλφα", "Съешь ещё этих мягких французских булок, да выпей чаю."}
	fonts := filepath.Join(os.Getenv("SystemRoot"), "Fonts")
	for _, target := range []string{"windows", "windows32"} {
		fold := guiRun(t, "fold", target)
		for face, file := range map[string]string{"Arial": "arial.ttf", "Times New Roman": "times.ttf", "Courier New": "cour.ttf"} {
			advance := advances(t, filepath.Join(fonts, file))
			extent := func(s string) (w int) {
				for _, c := range s {
					w += advance(c)
				}
				return w
			}
			for _, wide := range []int{12000, 30000, 1000000} {
				want := ""
				for _, s := range texts {
					for s != "" {
						room, w := len(s), 0
						for i, c := range s {
							if w += advance(c); w > wide {
								room = i
								break
							}
						}
						end, next := room, room
						if room < len(s) {
							if i := strings.LastIndex(s[:room+1], " "); i > 0 {
								end, next = i, i+1
							}
						}
						want += fmt.Sprintf("%d %s\n", extent(s[:end]), s[:end])
						s = s[next:]
					}
				}
				if got := fold(".", append([]string{face, fmt.Sprint(wide)}, texts...)...); got != want {
					t.Errorf("%s: %s in %d:\n%s\nwant\n%s", target, face, wide, got, want)
				}
			}
		}
	}
}
