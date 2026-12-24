package build

import "testing"

// BARS OF WHAT IS TYPED (examples/page/chart.oro): each is as high as its number's part of the tallest's 180 pixels, read back from the canvas up the middle of its column; and a colour that is none leaves the last, as the standard has it.
func TestChartInABrowser(t *testing.T) {
	t.Parallel()
	const type5 = `const numbers = document.getElementById("numbers"), colour = document.getElementById("colour"), c = document.getElementById("chart").getContext("2d");
const show = (s, rgb, n) => { numbers.value = s; numbers.dispatchEvent(new Event("input")); const step = Math.floor(400 / Math.max(1, n));
	return [...Array(n).keys()].map(i => { const d = c.getImageData(step * i + Math.floor(step / 2), 0, 1, 200).data; let y = 199; while (y >= 0 && d.slice(4 * y, 4 * y + 4).join() === rgb) y--; return 199 - y }).join() + ";" };
const blue = "70,130,180,255";
document.body.append(show("10 20 5", blue, 3), show("4, 4", blue, 2), show("x 0001 2;3", blue, 3), show("none", blue, 1), show("9 " .repeat(30), blue, 24).length);
colour.value = "rgb(200 10 20)"; document.body.append(show("5 10", "200,10,20,255", 2)); colour.value = "no colour"; document.body.append(show("5 10", "200,10,20,255", 2))`
	has(t, inChrome(t, "chart", type5, nil), "90,180,45;180,180;60,120,180;0;96", "90,180;90,180;")
}
