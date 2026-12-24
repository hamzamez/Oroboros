package build

import "testing"

// THE MANDELBROT SET (examples/page/mandel.oro) as first drawn, and after each of two presses, each of its 16,384 points against the same steps in JavaScript's integers of any size.
func TestMandelInABrowser(t *testing.T) {
	t.Parallel()
	const look = `const k = document.getElementById("plane"), c = k.getContext("2d"), N = 128, one = 1n << 22n;
const steps = (a, b) => { let x = 0n, y = 0n, n = 0; while (n < 100 && x * x + y * y <= 4n * one * one) { [x, y] = [(x * x - y * y) / one + a, 2n * x * y / one + b]; n++ } return n };
const wrong = (u, v, near) => { const d = c.getImageData(0, 0, N, N).data; let bad = 0, kinds = new Set;
	for (let j = 0; j < N; j++) for (let i = 0; i < N; i++) { const n = steps(u + BigInt(i - 64) * near, v + BigInt(j - 64) * near), o = 4 * (N * j + i); kinds.add(n);
		if ([d[o], d[o + 1], d[o + 2], d[o + 3]].join() !== (n === 100 ? [0, 0, 0, 255] : [255 - 2 * n, 255 - n, 255, 255]).join()) bad++ }
	return bad + " wrong of " + (kinds.size > 20 && kinds.has(100) ? "many kinds" : "few kinds") };
let u = -2097152n, v = 0n, near = 98304n; const said = [wrong(u, v, near)];
for (const [i, j] of [[88, 40], [60, 90]]) {
	const at = k.getBoundingClientRect();
	k.dispatchEvent(new MouseEvent("click", { clientX: at.left + i, clientY: at.top + j }));
	u += BigInt(i - 64) * near; v += BigInt(j - 64) * near; near /= 2n; said.push(wrong(u, v, near));
}
document.body.append(said.join("; "))`
	has(t, inChrome(t, "mandel", look, nil), "0 wrong of many kinds; 0 wrong of many kinds; 0 wrong of many kinds</body>")
}
