package build

import "testing"

// A RING OF A TABLE'S NUMBERS IN SVG (examples/page/ring.oro): the drawing, painted on a canvas, has round the ring at each of 80 angles the colour of the row whose share of the sum is there, counted apart; and each slice says its own.
func TestRingInABrowser(t *testing.T) {
	t.Parallel()
	const look = `const ring = document.getElementById("ring"), image = new Image();
image.src = "data:image/svg+xml," + encodeURIComponent(new XMLSerializer().serializeToString(ring));
image.decode().then(() => {
	const canvas = document.createElement("canvas"); canvas.width = canvas.height = 200;
	const c = canvas.getContext("2d"); c.drawImage(image, 0, 0);
	const rows = [[38, 0], [25, 72], [12, 216], [5, 288]];
	let wrong = 0;
	for (let i = 0; i < 80; i++) {
		const a = (i + 0.5) / 80 * 2 * Math.PI, d = c.getImageData(100 + 80 * Math.cos(a), 100 + 80 * Math.sin(a), 1, 1).data;
		let left = i, k = 0; while (left >= rows[k][0]) left -= rows[k++][0];
		c.fillStyle = "hsl(" + rows[k][1] + " 70% 50%)"; c.fillRect(0, 0, 1, 1);
		if ([...c.getImageData(0, 0, 1, 1).data].some((v, j) => Math.abs(v - d[j]) > 2)) wrong++;
	}
	document.body.append(wrong + " wrong; " + [...ring.querySelectorAll("title")].map(t => t.textContent).join("; "));
})`
	has(t, inChrome(t, "ring", look, nil), "0 wrong; Coal: 38 of 80, 48%; Wind: 25 of 80, 31%; Sun: 12 of 80, 15%; Water: 5 of 80, 6%</body>")
}
