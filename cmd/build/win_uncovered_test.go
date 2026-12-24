package build

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// WHAT THE BOXES LEAVE BARE (examples/win/uncovered.oro) IS A SET OF POINTS, and the same as the one found by asking each point of the page: Windows' regions are a boolean algebra of sets of points, and the rectangles it answers are its disjoint parts.
func TestWhatIsUncoveredIsAskedOfEachPoint(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for _, target := range []string{"windows", "windows32"} {
		uncovered := guiRun(t, "uncovered", target)
		for n := 0; n < 12; n++ {
			w, h := 1+r.Intn(90), 1+r.Intn(70)
			var bare [90][70]bool
			left := 0
			for x := 0; x < w; x++ {
				for y := 0; y < h; y++ {
					bare[x][y] = true
				}
			}
			args := []string{fmt.Sprint(w), fmt.Sprint(h)}
			for k := 0; k < n; k++ {
				x, y, cx, cy := r.Intn(100), r.Intn(80), r.Intn(40), r.Intn(40)
				args = append(args, fmt.Sprintf("%d,%d,%dx%d", x, y, cx, cy))
				for i := x; i < x+cx && i < w; i++ {
					for j := y; j < y+cy && j < h; j++ {
						bare[i][j] = false
					}
				}
			}
			for x := 0; x < w; x++ {
				for y := 0; y < h; y++ {
					if bare[x][y] {
						left++
					}
				}
			}
			lines := strings.Split(strings.TrimSpace(uncovered(".", args...)), "\n")
			if got, want := lines[len(lines)-1], fmt.Sprintf("%d of %d bare", left, w*h); got != want {
				t.Errorf("%s %v: %q, want %q", target, args, got, want)
			}
			for _, l := range lines[:len(lines)-1] {
				var x, y, cx, cy int
				if _, err := fmt.Sscanf(l, "%d,%d,%dx%d", &x, &y, &cx, &cy); err != nil || x < 0 || y < 0 || cx <= 0 || cy <= 0 || x+cx > w || y+cy > h {
					t.Fatalf("%s %v: %q is no part of the page (%v)", target, args, l, err)
				}
				for i := x; i < x+cx; i++ {
					for j := y; j < y+cy; j++ {
						if !bare[i][j] {
							t.Fatalf("%s %v: (%d, %d) of %q is covered, or is in two of them", target, args, i, j, l)
						}
						bare[i][j] = false
						left--
					}
				}
			}
			if left != 0 {
				t.Errorf("%s %v: %d points bare are in none of them", target, args, left)
			}
		}
		if got := uncovered(".", "4", "4", "1,1,2"); got != "not a box: 1,1,2\n0,0,4x4\n16 of 16 bare\n" {
			t.Errorf("%s: a box that is none: %q", target, got)
		}
	}
}
