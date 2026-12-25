package build

import (
	"bytes"
	"encoding/binary"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// inMedia is inChrome for a page whose work is a device's or a codec's, which takes time of its own that Chrome's virtual time does not wait for: the page is held from being loaded by an image that comes when
// the script has ended, 20 seconds at the most. The script writes what it found in `out`, whose items are the answer, and has `id`, `wait` and `until`. The camera and the microphone are Chrome's own fake
// ones, always, and no sound leaves it.
func inMedia(t *testing.T, name, script string, flags []string, handle map[string]http.HandlerFunc) string {
	t.Helper()
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("Chrome is not installed")
	}
	dir := t.TempDir()
	mod := filepath.Join(dir, name+".mjs")
	if err := run("../../targets", "../../examples/page/"+name+".oro", "browser", mod, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../../examples/page/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	load := `<script type="module" src="` + name + `.mjs"></script>`
	if !strings.Contains(string(page), load) {
		t.Fatalf("%s.html does not load %s.mjs", name, name)
	}
	text := strings.Replace(string(page), load, `<img src="/held">`+load+`
<script type=module>
const out = [], id = x => document.getElementById(x), wait = ms => new Promise(r => setTimeout(r, ms)), until = async f => { for (let i = 0; i < 400 && !f(); i++) await wait(20) };
try {
`+script+`
} catch (e) { out.push("threw " + e) }
document.body.append("ZZ" + out.join("; ") + "ZZ");
fetch("/ended");
</script>`, 1)
	ended := make(chan struct{})
	var once sync.Once
	mux := http.NewServeMux()
	for p, h := range handle {
		mux.HandleFunc(p, h)
	}
	mux.HandleFunc("/held", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-ended:
		case <-time.After(20 * time.Second):
		}
		w.WriteHeader(404)
	})
	mux.HandleFunc("/ended", func(w http.ResponseWriter, r *http.Request) { once.Do(func() { close(ended) }) })
	mux.HandleFunc("/"+name+".mjs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		http.ServeFile(w, r, mod)
	})
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(text)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	chromes <- struct{}{}
	defer func() { <-chromes }()
	args := append([]string{"--mute-audio", "--use-fake-device-for-media-stream"}, flags...)
	s := chromeOf(t, chrome, dir, srv.URL+"/", args...)
	i := strings.LastIndex(s, "ZZ")
	if none := i < 0 || strings.LastIndex(s[:i], "</script>") > strings.LastIndex(s[:i], "ZZ"); none { // no answer, which a wrong one is not: asked once more, and a page that never ends does not end twice
		t.Logf("the page came to no end, and is asked again")
		ended, once = make(chan struct{}), sync.Once{}
		s = chromeOf(t, chrome, filepath.Join(dir, "again"), srv.URL+"/", args...)
		i = strings.LastIndex(s, "ZZ")
	}
	if i < 0 || strings.LastIndex(s[:i], "</script>") > strings.LastIndex(s[:i], "ZZ") {
		t.Fatalf("the page came to no end:\n%s", s)
	}
	return html.UnescapeString(s[strings.LastIndex(s[:i], "ZZ")+2 : i])
}

func is(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// A TONE (examples/page/tone.oro): the browser's oscillator, rendered and packed as a WAV file, is the sine the test works out, within one part in five thousand of the whole, at each of two notes; and the head says what the file is.
func TestToneInABrowser(t *testing.T) {
	t.Parallel()
	is(t, inMedia(t, "tone", `for (const hz of [440, 659]) {
	await until(() => id("state").textContent.startsWith(hz));
	const b = new Uint8Array(await (await fetch(id("keep").href)).arrayBuffer()), v = new DataView(b.buffer), text = (i, n) => new TextDecoder().decode(b.slice(i, i + n));
	let off = 0;
	for (let i = 0; i < 44100; i++) off = Math.max(off, Math.abs(v.getInt16(44 + 2 * i, true) - 32767 * 0.5 * Math.sin(2 * Math.PI * hz * i / 44100)));
	out.push(id("state").textContent, text(0, 4) + text(8, 8) + text(36, 4), [4, 16, 24, 28, 40].map(i => v.getUint32(i, true)), [20, 22, 32, 34].map(i => v.getUint16(i, true)), b.length, off < 65536 / 5000);
	id("note").value = "659"; id("note").dispatchEvent(new Event("change"));
}
const m = id("play"); await until(() => m.readyState > 0 || m.error); out.push(m.duration);`, nil, nil),
		"440 Hz, 44100 samples; RIFFWAVEfmt data; 88236,16,44100,88200,88200; 1,1,2,16; 88244; true; 659 Hz, 44100 samples; RIFFWAVEfmt data; 88236,16,44100,88200,88200; 1,1,2,16; 88244; true; 1")
}

// A TRANSCRIPT (examples/page/transcript.oro): each cue of a WebVTT file is a line, its marks gone and what is no cue skipped; a click on one is its time; and a file that is not there is said so.
func TestTranscriptInABrowser(t *testing.T) {
	t.Parallel()
	const read = `await until(() => id("state").textContent !== "");
out.push(id("state").textContent, ...[...document.querySelectorAll("#lines li")].map(x => x.textContent));
document.querySelectorAll("#lines li")[1]?.click(); out.push(id("film").currentTime);`
	is(t, inMedia(t, "transcript", read, nil, map[string]http.HandlerFunc{"/film.vtt": func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/vtt")
		w.Write([]byte("WEBVTT\n\n1\n00:01.000 --> 00:03.500\nWhere were you?\n\nNOTE nobody reads this\n\n00:00:59.000 --> 00:01:02.000 align:start\n<v Anna>In the <i>garden</i> &amp; alone.\n\nno --> cue\nat all\n\n01:07.250 --> 01:09.000\nAll night?\n"))
	}}), "3 lines; 0:01 Where were you?; 0:59 In the garden & alone.; 1:07 All night?; 59")
	is(t, inMedia(t, "transcript", read, nil, map[string]http.HandlerFunc{"/film.vtt": http.NotFound}), "no subtitles; 0")
}

// A MIRROR (examples/page/mirror.oro): Chrome's fake camera is shown, named and photographed; and refused, the page says so and takes no photograph.
func TestMirrorInABrowser(t *testing.T) {
	t.Parallel()
	const look = `await until(() => id("size").textContent !== "" || id("state").textContent.startsWith("you"));
id("film").click();
const c = id("photo"), d = c.getContext("2d").getImageData(0, 0, c.width, c.height).data;
out.push(id("state").textContent, id("size").textContent, c.width + "x" + c.height, d.some((x, i) => i % 4 < 3 && x > 0));`
	is(t, inMedia(t, "mirror", look, []string{"--use-fake-ui-for-media-stream"}, nil), "fake_device_0; 640 by 480; 640x480; true")
	is(t, inMedia(t, "mirror", look, []string{"--deny-permission-prompts"}, nil), "you have not let this page use the camera; ; 300x150; false")
}

// HOW FAR (examples/page/far.oro): a place that is refused is said so; and of a place the test gives, the distance is the one the law of cosines gives, on a sphere of the same size.
func TestFarInABrowser(t *testing.T) {
	t.Parallel()
	is(t, inMedia(t, "far", `const ask = async () => { id("ask").click(); await until(() => id("far").textContent !== "asking"); return id("far").textContent }, g = navigator.geolocation;
out.push(await ask());
const r = x => x * Math.PI / 180, metres = (f, l) => 6371000 * Math.acos(Math.sin(r(f)) * Math.sin(r(48.8584)) + Math.cos(r(f)) * Math.cos(r(48.8584)) * Math.cos(r(l - 2.2945)));
for (const [latitude, longitude] of [[51.5007, -0.1246], [-33.8568, 151.2153], [40.6892, -74.0445]]) {
	g.getCurrentPosition = ok => ok({coords: {latitude, longitude, accuracy: 20.4}, timestamp: 0});
	out.push(Math.abs(parseInt(await ask()) - metres(latitude, longitude)) < 2, id("far").textContent.replace(/^[0-9]+/, "N"));
}
g.getCurrentPosition = (ok, no, o) => no({code: o.timeout === 10000 ? 3 : 2});
out.push(await ask());`, []string{"--deny-permission-prompts"}, nil),
		"you have not said where you are; true; N m, give or take 20; true; N m, give or take 20; true; N m, give or take 20; nothing knew where you are in time")
}

// A RECORDING (examples/page/record.oro): a second of the canvas is a film of its size, whose picture has the square; which it was is the browser's choice of what it writes.
func TestRecordInABrowser(t *testing.T) {
	t.Parallel()
	is(t, inMedia(t, "record", `const b = id("record"), v = id("film");
b.click(); out.push(b.textContent); await wait(1000); b.click(); out.push(b.textContent);
await until(() => v.readyState >= 2 || v.error);
v.currentTime = 0.5; await until(() => !v.seeking);
const c = document.createElement("canvas"); c.width = 160; c.height = 120; const g = c.getContext("2d"); g.drawImage(v, 0, 0);
const d = g.getImageData(0, 0, 160, 120).data; let red = 0;
for (let i = 0; i < d.length; i += 4) if (d[i] > 150 && d[i + 1] < 120) red++;
out.push(v.videoWidth, v.videoHeight, red > 250 && red < 500, /^[0-9]+ bytes of video/.test(id("state").textContent), (await (await fetch(id("keep").href)).blob()).size === parseInt(id("state").textContent));`, nil, nil),
		"Stop; Record; 160; 120; true; true; true")
}

// A METRONOME (examples/page/metronome.oro): at 240 beats a minute each beat is handed over for a quarter of a second after the one before, exactly, whenever the page's timer came; every fourth is higher; and stopped, none more.
func TestMetronomeInABrowser(t *testing.T) {
	t.Parallel()
	is(t, inMedia(t, "metronome", `const at = [], hz = [], P = AudioScheduledSourceNode.prototype, start = P.start;
P.start = function (t) { at.push(t); hz.push(this.frequency.value); return start.call(this, t) };
id("pace").value = "240"; id("go").click(); out.push(id("go").textContent);
await until(() => at.length >= 6); id("go").click(); out.push(id("go").textContent);
const n = at.length; await wait(500);
out.push(at.length === n, hz.slice(0, 6), Math.max(...at.map((t, k) => Math.abs(t - at[0] - k / 4))) < 1e-9);`, []string{"--autoplay-policy=no-user-gesture-required"}, nil),
		"Stop; Start; true; 1500,1000,1000,1000,1500,1000; true")
}

// THE CODECS (examples/page/codecs.oro): each of three writes the second in some hundreds or thousands of bytes, the flush having waited for all of it; and one no browser has is said so.
func TestCodecsInABrowser(t *testing.T) {
	t.Parallel()
	is(t, inMedia(t, "codecs", `const cells = [...document.querySelectorAll("td")];
await until(() => cells.every(c => c.textContent !== ""));
out.push(...cells.map(c => { const n = Number(c.textContent); return c.id + " " + (n > 100 && n < 100000 || c.textContent) }));`, nil, nil),
		"vp8 true; vp9 true; av1 true; theora not here")
}

// A PLAYER (examples/page/player.oro): its button is what the music does, asked by a person or refused where nobody touched the page; its clock is the file's, and a dash of one that is no file.
func TestPlayerInABrowser(t *testing.T) {
	t.Parallel()
	const listen = `const m = id("music"); await until(() => m.readyState > 0 && id("time").textContent !== "" || m.error && id("why").textContent !== ""); await wait(50);
out.push(id("time").textContent, id("why").textContent, navigator.mediaSession.metadata.title);
if (!m.error) {
	id("go").click(); await until(() => id("why").textContent !== "" || m.currentTime > 0.1); out.push(id("go").textContent, id("why").textContent);
	if (!m.paused) { id("go").click(); await until(() => id("go").textContent === "Play"); out.push(id("go").textContent) }
	m.currentTime = 64; await until(() => !m.seeking); await wait(50); out.push(id("time").textContent);
}`
	var wav bytes.Buffer // 187 seconds of silence, 3,000 bytes a second
	wav.WriteString("RIFF")
	binary.Write(&wav, binary.LittleEndian, uint32(36+187*3000))
	wav.WriteString("WAVEfmt ")
	binary.Write(&wav, binary.LittleEndian, []uint32{16, 1<<16 | 1, 3000, 3000, 8<<16 | 1})
	wav.WriteString("data")
	binary.Write(&wav, binary.LittleEndian, uint32(187*3000))
	wav.Write(bytes.Repeat([]byte{128}, 187*3000))
	serve := func(b []byte) map[string]http.HandlerFunc {
		return map[string]http.HandlerFunc{"/tune.wav": func(w http.ResponseWriter, r *http.Request) {
			http.ServeContent(w, r, "tune.wav", time.Time{}, bytes.NewReader(b))
		}}
	}
	is(t, inMedia(t, "player", listen, []string{"--autoplay-policy=no-user-gesture-required"}, serve(wav.Bytes())), "0:00 of 3:07; ; A tune; Pause; ; Play; 1:04 of 3:07")
	is(t, inMedia(t, "player", listen, nil, serve(wav.Bytes())), "0:00 of 3:07; ; A tune; Play; press the button to hear it; 1:04 of 3:07")
	is(t, inMedia(t, "player", listen, nil, serve([]byte("no sound"))), "0:00 of -; no sound this browser reads; A tune")
}
