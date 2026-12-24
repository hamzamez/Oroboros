package build

import "testing"

// A TRIANGLE OF WEBGL (examples/page/triangle.oro), Chrome's in software here: half of the square of 64, its diagonal's pixels with it, 64 · 65 / 2, as the program counts them by readPixels, which writes a table of the program's own; and
// read again, before the page is shown and the drawing let go, each pixel is of its side of the diagonal, or half on it.
func TestTriangleInABrowser(t *testing.T) {
	t.Parallel()
	const look = `const g = document.getElementById("scene").getContext("webgl"), px = new Uint8Array(4 * 4096);
g.readPixels(0, 0, 64, 64, g.RGBA, g.UNSIGNED_BYTE, px);
let wrong = 0;
for (let j = 0; j < 64; j++) for (let i = 0; i < 64; i++) { const want = i + j < 63 ? [255, 128, 0] : i + j > 63 ? [0, 0, 0] : [128, 64, 0]; for (let k = 0; k < 3; k++) if (Math.abs(px[4 * (64 * j + i) + k] - want[k]) > 1) wrong++ }
document.body.append(wrong + " wrong, " + g.getError())`
	has(t, inChrome(t, "triangle", look, nil), `<span id="covered">2080</span> of 4096`, "0 wrong, 0</body>")
}
