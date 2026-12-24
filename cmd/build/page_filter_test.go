package build

import "testing"

// A PICTURE'S PIXELS (examples/page/filter.oro), read, changed and put back by each button in turn, are what the same changes, written apart over the page's own reading, give: the drawn photograph first, which is of more than one colour, then its
// blur, its negative and its grey, each of the one before it.
func TestFilterInABrowser(t *testing.T) {
	t.Parallel()
	const look = `const W = 64, H = 48, c = document.getElementById("picture").getContext("2d"), read = () => [...c.getImageData(0, 0, W, H).data];
const at = (p, x, y, k) => p[4 * (W * Math.max(0, Math.min(H - 1, y)) + Math.max(0, Math.min(W - 1, x))) + k];
const ways = {
	blur: p => p.map((_, i) => { let s = 0; for (let dy = -1; dy < 2; dy++) for (let dx = -1; dx < 2; dx++) s += at(p, (i >> 2) % W + dx, ((i >> 2) / W | 0) + dy, i & 3); return Math.floor((s + 4) / 9) }),
	negative: p => p.map((v, i) => i % 4 == 3 ? v : 255 - v),
	grey: p => p.map((v, i) => { const o = i - i % 4; return i % 4 == 3 ? v : Math.floor((299 * p[o] + 587 * p[o + 1] + 114 * p[o + 2]) / 1000) }),
};
window.addEventListener("load", () => {
	let p = read();
	const said = [new Set(p).size > 6 ? "a photograph" : "nothing"];
	for (const how in ways) {
		const want = ways[how](p); document.getElementById(how).click(); const got = read();
		said.push(how + " " + want.filter((v, i) => v !== got[i]).length + " wrong, " + (want.join() !== p.join() ? "changed" : "the same")); p = got;
	}
	document.body.append(said.join("; "));
})`
	has(t, inChrome(t, "filter", look, nil), "a photograph; blur 0 wrong, changed; negative 0 wrong, changed; grey 0 wrong, changed</body>")
}
