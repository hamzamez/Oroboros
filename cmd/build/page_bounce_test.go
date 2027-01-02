package build

import (
	"strings"
	"testing"
)

// A GAME (examples/page/bounce.oro): after two seconds, what is drawn is where the same rules, written apart, have the ball and the bat after some number of steps, and the counts beside it are that step's. The bat is pushed by a gamepad, one made up,
// which no person holds, the browser asked for it at each step; and by an arrow held, which goes before it.
// Chrome's own time in a test draws one frame and no more, so a frame is given as a turn of the page: by a script that is no module, which runs before the game, as it asks for its first frame when it begins.
func TestBounceInABrowser(t *testing.T) {
	t.Parallel()
	const look = `</script><script>
window.requestAnimationFrame = f => setTimeout(() => f(performance.now()), 0);
const pad = v => Object.create(Gamepad.prototype, { axes: { value: [v, 0] } });
navigator.getGamepads = () => [null, pad(STICK)];
</script><script type=module>
if (HELD) window.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight" }));
const text = id => +document.getElementById(id).textContent;
setTimeout(() => {
	const d = document.getElementById("field").getContext("2d").getImageData(0, 0, 320, 200).data, ink = (i, j) => d[4 * (320 * j + i) + 3] > 0;
	let left = 999, top = 999, bat = -1;
	for (let j = 0; j < 196; j++) for (let i = 0; i < 320; i++) if (ink(i, j)) { left = Math.min(left, i); top = Math.min(top, j) }
	for (let i = 319; i >= 0; i--) if (ink(i, 199) && ink((i + 47) % 320, 199)) bat = i;
	const drawn = [left + 6, top + 6, bat, text("score"), text("missed")].join();
	let x = 40, y = 40, dx = 3, dy = 2, at = 0, kept = 0, missed = 0, n = 0, found = 0;
	while (n++ < 1000 && !found) {
		at = Math.max(0, Math.min(272, at + 4));
		if (x + dx < 6 || x + dx > 314) dx = -dx;
		if (y + dy < 6) dy = -dy;
		if (y + dy > 194) { if (at <= x && x <= at + 48) kept++; else missed++; dy = -dy }
		x += dx; y += dy;
		if (drawn === [x, y, at, kept, missed].join()) found = n;
	}
	document.body.append(found > 90 && found < 200 ? "as the rules say" : drawn + " at no step, " + found);
}, 2000)`
	for how, run := range map[string][2]string{"a stick": {"1", "false"}, "an arrow, against a stick": {"-1", "true"}} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			has(t, inChrome(t, "bounce", replaced(look, "STICK", run[0], "HELD", run[1]), nil), "as the rules say</body>")
		})
	}
}

func replaced(s string, of ...string) string { return strings.NewReplacer(of...).Replace(s) }
