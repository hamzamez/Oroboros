package build

import (
	"net/http"
	"testing"
	"time"
)

// A DISC OF WEBGPU (examples/page/disc.oro). The tests' Chrome has WebGPU and no adapter, and the page says so. With Chrome's own software adapter (--enable-unsafe-webgpu --use-webgpu-adapter=swiftshader --enable-features=Vulkan) each of its 4,096
// pixels was right, run by hand (browser-draw-2026-12-24): inChrome takes no flags. The graphics process answers in
// its own time and the page's runs ahead of it, so the page waits for a file that is slow, and Chrome's time with it.
func TestDiscInABrowser(t *testing.T) {
	t.Parallel()
	has(t, inChrome(t, "disc", `await fetch("/slow")`, map[string]http.HandlerFunc{"/slow": func(http.ResponseWriter, *http.Request) { time.Sleep(2 * time.Second) }}), `<p id="why">no adapter</p>`)
}
