package build

import "testing"

// A SHADER IS A TEXT A PERSON TYPES (examples/page/shade.oro): the expression that is one is the picture, over every pixel, and one that is none is said to be, by the browser's compiler, the last picture kept. The picture is read back by the page's
// 2d canvas, in the same turn as it is drawn: at the pixel of column i and row j from the bottom, p is (i + ½, j + ½) / 64.
func TestShadeInABrowser(t *testing.T) {
	t.Parallel()
	const type3 = `const box = document.getElementById("colour"), scene = document.getElementById("scene"), to = document.createElement("canvas").getContext("2d");
const wrong = f => { to.drawImage(scene, 0, 0); const d = to.getImageData(0, 0, 64, 64).data; let n = 0;
	for (let j = 0; j < 64; j++) for (let i = 0; i < 64; i++) { const want = f((i + .5) / 64, (63 - j + .5) / 64); for (let k = 0; k < 3; k++) if (Math.abs(d[4 * (64 * j + i) + k] - 255 * want[k]) > 1) n++ } return n };
const type = (s, f) => { box.value = s; box.dispatchEvent(new Event("input")); return wrong(f) + (document.getElementById("why").textContent.includes("ERROR") ? "no" : "yes") };
document.body.append([type("vec3(p, 0.5)", (x, y) => [x, y, .5]), type("vec3(p, 0.5", (x, y) => [x, y, .5]), type("vec3(p.x * p.y, 1, 0)", (x, y) => [x * y, 1, 0]), type("vec3(p, 0.5)", (x, y) => [y, x, .5]) > "0yes"].join())`
	has(t, inChrome(t, "shade", type3, nil), "0yes,0no,0yes,true")
}
