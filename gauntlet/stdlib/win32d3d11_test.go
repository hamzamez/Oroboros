package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

// TestWhatAMethodLeavesWhereItIsAsked: an object a method leaves through a pointer that may be NULL is answered, and is held with the method's own; and a parameter the header writes as an array, `const FLOAT x[4]`, is a table of as many,
// where one number alone had C read past it. PLANTED: an array of two, one of no length, and a pointer.
func TestWhatAMethodLeavesWhereItIsAsked(t *testing.T) {
	t.Parallel()
	all := func(winhdr.Claim) bool { return true }
	line := drafted(t, func(*winhdr.Row) {}, all)
	for _, c := range [][3]string{
		{"d3d11/ID3D11Device", "CreateRenderTargetView", "(ppRTView ∈ Option(ID3D11RenderTargetView.ID3D11RenderTargetView), r ∈ winnt.HRESULT)"},
		{"d3d11/ID3D11Device", "CreateRenderTargetView", "ppRTView ↦ This"},
		{"d3d11/ID3D11DeviceContext", "ClearRenderTargetView", "ColorRGBA ∈ Array(minwindef.FLOAT)) () where len(ColorRGBA) >= 4"},
		{"d3d11/ID3D11DeviceContext", "ClearRenderTargetView", "ColorRGBA' == ColorRGBA && ColorRGBA' ↦ _"},
		{"d3d11/ID3D11DeviceContext", "RSSetViewports", "pViewports' ↦ _"},
		{"wingdi", "GetCharWidthFloatA", "lpBuffer ∈ Array(minwindef.FLOAT) inout"},
		{"d3d11", "D3D11CreateDevice", "ppDevice ∈ Option(ptr)"}, // a function's, of whose objects COM's rules say nothing
	} {
		if l := line(c[0], c[1]); !strings.Contains(l, c[2]) {
			t.Errorf("%s.%s: %q does not say %q", c[0], c[1], l, c[2])
		}
	}
	for _, c := range [][2]string{{"ColorRGBA[2]", "len(ColorRGBA) >= 2"}, {"ColorRGBA[]", "a table whose length the header does not say"}, {"*ColorRGBA", "ColorRGBA ∈ minwindef.FLOAT inout"}} {
		done := 0
		faulty := drafted(t, func(r *winhdr.Row) {
			if r.Kind == "method" && strings.Contains(r.Text, "_ClearRenderTargetView(") {
				r.Text = strings.Replace(r.Text, "ColorRGBA[4]", c[0], 1)
				done++
			}
		}, all)
		if l := faulty("d3d11/ID3D11DeviceContext", "ClearRenderTargetView"); done != 1 || !strings.Contains(l, c[1]) {
			t.Errorf("planted %d times, %s: %q does not say %q", done, c[0], l, c[1])
		}
	}
}

// handMethods are the methods of Direct3D's that a person declared, each by the name before its `_`, its place in the table and how many arguments C is given, This among them.
func handMethods(text string) (all [][3]string) {
	name := ""
	for _, m := range regexp.MustCompile(`\bfn (\w+)\(|host (?:expr|stmt) call This\[0\]\[(\d+)\]\((.*?)\) stdcall`).FindAllStringSubmatch(text, -1) {
		if m[1] != "" {
			name, _, _ = strings.Cut(m[1], "_")
		} else {
			all = append(all, [3]string{name, m[2], m[3]})
		}
	}
	return all
}

// TestAMethodByHandIsItsPrototypes: a method a person declared is called at the place its prototype has in the SDK's evidence, and is given as many arguments. PLANTED: the next place, and an argument fewer.
func TestAMethodByHandIsItsPrototypes(t *testing.T) {
	t.Parallel()
	rows, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	is := map[string]winhdr.Row{}
	for _, r := range rows {
		if r.Kind == "method" {
			name, _, _ := strings.Cut(strings.TrimPrefix(r.Text[strings.Index(r.Text, "__stdcall ")+10:], " "), "(")
			is[name] = r
		}
	}
	wrong := func(face string, m [3]string) bool {
		r, ok := is[face+"_"+m[0]]
		if !ok {
			return true
		}
		depth, n := 0, 1
		for _, c := range r.Text {
			switch c {
			case '(':
				depth++
			case ')':
				depth--
			case ',':
				if depth == 1 {
					n++
				}
			}
		}
		return r.Facts["place"] != m[1] || n != strings.Count(m[2], ",")+1
	}
	found := 0
	for _, face := range []string{"ID3D10Blob", "ID3D11Buffer", "ID3D11Device", "ID3D11DeviceContext", "ID3D11Texture2D"} {
		b, err := os.ReadFile(filepath.Join(root, "targets", "win32", face+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		hand, _, _ := strings.Cut(string(b), "\n// ---- drafted off")
		for _, m := range handMethods(hand) {
			found++
			if wrong(face, m) {
				t.Errorf("%s.%s is called at %s with (%s), and its prototype is %q", face, m[0], m[1], m[2], is[face+"_"+m[0]].Text)
			}
			if next := [3]string{m[0], m[1] + "1", m[2]}; !wrong(face, next) {
				t.Errorf("planted, %s.%s at another place is its prototype's too", face, m[0])
			}
			if fewer := [3]string{m[0], m[1], m[2][:max(0, strings.LastIndex(m[2], ","))]}; strings.Contains(m[2], ",") && !wrong(face, fewer) {
				t.Errorf("planted, %s.%s with an argument fewer is its prototype's too", face, m[0])
			}
		}
	}
	if found != 12 {
		t.Errorf("%d methods by hand are read, and 12 are there", found)
	}
}
