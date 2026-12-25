// WHAT OF THE PAGE'S DECLARATIONS THROWS, asked of the browser (browserthrows_test.go; Pacheco and others 2007, feedback-directed random testing). The declarations are a signature, sets and typed operations, and its terms are the calls a program can
// write: a term of each set is generated on demand, from an edge value, a seed below, or the result of another operation, and each operation is applied to such terms. What throws is kept with the JavaScript
// that shows it, made again out of nothing. Nothing outside a parameter's set is given, so a TypeError here is one a program can meet.
//
// The page is the driver: a frame a module, which is thrown away. `parent.S` holds the declarations; where a call navigates or hangs, the next frame goes on after it.
"use strict";

const TAGS = "a abbr address area article aside audio b base bdi bdo blockquote body br button canvas caption cite code col colgroup data datalist dd del details dfn dialog div dl dt em embed fencedframe fieldset figcaption figure font footer form frame frameset h1 head header hr html i iframe img input ins label legend li link main map marquee menu meta meter nav noscript object ol optgroup option output p param picture pre progress q s script search section select slot small source span strong style sub summary sup table tbody td template textarea tfoot th thead time title tr track u ul var video wbr".split(" ");
const SVG = "a animate animateMotion animateTransform circle clipPath defs desc ellipse feBlend feColorMatrix feComponentTransfer feComposite feConvolveMatrix feDiffuseLighting feDisplacementMap feDistantLight feDropShadow feFlood feFuncA feFuncB feFuncG feFuncR feGaussianBlur feImage feMerge feMergeNode feMorphology feOffset fePointLight feSpecularLighting feSpotLight feTile feTurbulence filter foreignObject g image line linearGradient marker mask metadata mpath path pattern polygon polyline radialGradient rect script set stop style svg switch symbol text textPath title tspan use view".split(" ");
const RULES = {CSSStyleRule: "a { color: red }", CSSMediaRule: "@media all { a { color: red } }", CSSSupportsRule: "@supports (color: red) { a { color: red } }", CSSKeyframesRule: "@keyframes a { from { top: 0 } to { top: 1px } }", CSSFontFaceRule: "@font-face { font-family: a; src: url(a) }", CSSPageRule: "@page { margin: 1px }",
	CSSNamespaceRule: "@namespace a url(b)", CSSCounterStyleRule: "@counter-style a { system: cyclic; symbols: 'x' }", CSSContainerRule: "@container (width > 1px) { a { color: red } }", CSSLayerBlockRule: "@layer a { a { color: red } }", CSSLayerStatementRule: "@layer a, b", CSSPropertyRule: "@property --a { syntax: '*'; inherits: false }",
	CSSFontFeatureValuesRule: "@font-feature-values a { @styleset { b: 1 } }", CSSFontPaletteValuesRule: "@font-palette-values --a { font-family: b }", CSSScopeRule: "@scope (a) { b { color: red } }", CSSStartingStyleRule: "@starting-style { a { color: red } }", CSSViewTransitionRule: "@view-transition { navigation: auto }", CSSPositionTryRule: "@position-try --a { top: 1px }"};
const canvas = 'document.createElement("canvas")', idb = body => `await new Promise((k, no) => { const r = indexedDB.open("d" + Math.random()); r.onupgradeneeded = () => r.result.createObjectStore("a").createIndex("i", "x"); r.onsuccess = () => k(${body}); r.onerror = no })`;
const FOREIGN = 'const i = new Image(); i.src = URL.createObjectURL(new Blob(["<svg xmlns=\'http://www.w3.org/2000/svg\' width=\'9\' height=\'9\'><foreignObject/></svg>"], {type: "image/svg+xml"})); await i.decode()'; // a picture that is not this site's
const SEEDS = {
	Node: ['document.createTextNode("ab")', 'document.createElement("div")', "document", 'document.body.appendChild(document.createElement("div"))', "document.createDocumentFragment()"], Element: ['document.createElement("div")', 'document.body.appendChild(document.createElement("div"))', "document.documentElement"],
	Text: ['document.createTextNode("ab")'], Comment: ['document.createComment("ab")'], CDATASection: ['new DOMParser().parseFromString("<a/>", "text/xml").createCDATASection("ab")'], ProcessingInstruction: ['document.createProcessingInstruction("a", "b")'], DocumentType: ["document.doctype"], Attr: ['document.createAttribute("a")'],
	Document: ["document", 'new DOMParser().parseFromString("<a/>", "text/xml")', 'document.implementation.createHTMLDocument("a")'], DocumentFragment: ["document.createDocumentFragment()"], ShadowRoot: ['document.createElement("div").attachShadow({mode: "open"})'], Window: ["window"], Range: ["document.createRange()", "(() => { const r = document.createRange(); r.selectNodeContents(document.body); return r })()"],
	AbstractRange: ["document.createRange()"], StaticRange: ["new StaticRange({startContainer: document.body, startOffset: 0, endContainer: document.body, endOffset: 0})"], Selection: ["getSelection()"], ElementInternals: ['(() => { const n = "x-" + Math.random().toString(36).slice(2); customElements.define(n, class extends HTMLElement {}); return document.createElement(n).attachInternals() })()'],
	XPathResult: ['document.evaluate("//p", document)', 'document.evaluate("count(//p)", document)', 'document.evaluate("//p", document, null, 7)'], XPathExpression: ['document.createExpression("//p")'], NodeIterator: ["document.createNodeIterator(document)"], TreeWalker: ["document.createTreeWalker(document)"], NamedNodeMap: ["document.body.attributes"],
	Response: ['new Response("{}")', 'await fetch("/x")', "Response.error()"], Request: ['new Request("/x")', 'new Request("/x", {method: "POST", body: "a"})'], Headers: ["new Headers()", 'new Request("/x").headers', '(await fetch("/x")).headers'], ReadableStream: ["new ReadableStream()", 'new Response("ab").body', '(() => { const s = new Response("ab").body; s.getReader(); return s })()'], WritableStream: ["new WritableStream()"],
	ReadableStreamDefaultController: ["(() => { let c; new ReadableStream({start(x) { c = x }}); return c })()", "(() => { let c; new ReadableStream({start(x) { c = x }}); c.close(); return c })()"], ReadableByteStreamController: ['(() => { let c; new ReadableStream({type: "bytes", start(x) { c = x }}); return c })()'], TransformStreamDefaultController: ["(() => { let c; new TransformStream({start(x) { c = x }}); return c })()"], WritableStreamDefaultController: ["(() => { let c; new WritableStream({start(x) { c = x }}); return c })()"],
	ReadableStreamDefaultReader: ['new Response("ab").body.getReader()'], ReadableStreamBYOBReader: ['new ReadableStream({type: "bytes"}).getReader({mode: "byob"})'], WritableStreamDefaultWriter: ["new WritableStream().getWriter()"],
	Blob: ['new Blob(["ab"])'], File: ['new File(["ab"], "a")'], FileList: ['(() => { const d = new DataTransfer(); d.items.add(new File(["a"], "b")); return d.files })()'], DataTransferItem: ['new DataTransfer().items.add("a", "text/plain")'], DataTransfer: ["new DataTransfer()"], FormData: ["new FormData()"],
	Storage: ["localStorage", "sessionStorage"], Cache: ['await caches.open("a")'], CryptoKey: ['await crypto.subtle.generateKey({name: "AES-GCM", length: 128}, true, ["encrypt", "decrypt"])'], FileSystemDirectoryHandle: ["await navigator.storage.getDirectory()"], FileSystemFileHandle: ['await (await navigator.storage.getDirectory()).getFileHandle("a", {create: true})'],
	FileSystemWritableFileStream: ['await (await (await navigator.storage.getDirectory()).getFileHandle("a", {create: true})).createWritable()'],
	IDBDatabase: [idb("r.result")], IDBTransaction: [idb('r.result.transaction("a", "readwrite")')], IDBObjectStore: [idb('r.result.transaction("a", "readwrite").objectStore("a")')], IDBIndex: [idb('r.result.transaction("a").objectStore("a").index("i")')], IDBRequest: [idb('r.result.transaction("a").objectStore("a").get(1)')], IDBOpenDBRequest: ['indexedDB.open("a")'], IDBKeyRange: ["IDBKeyRange.only(1)"],
	CanvasRenderingContext2D: [`${canvas}.getContext("2d")`], OffscreenCanvasRenderingContext2D: ['new OffscreenCanvas(10, 10).getContext("2d")'], ImageBitmapRenderingContext: [`${canvas}.getContext("bitmaprenderer")`], WebGLRenderingContext: [`${canvas}.getContext("webgl")`], WebGL2RenderingContext: [`${canvas}.getContext("webgl2")`], ImageBitmap: [`await createImageBitmap(${canvas})`, `await (async () => { const b = await createImageBitmap(${canvas}); b.close(); return b })()`],
	ImageData: ["new ImageData(2, 2)"], Path2D: ["new Path2D()"], CanvasGradient: [`${canvas}.getContext("2d").createLinearGradient(0, 0, 1, 1)`], CanvasPattern: [`${canvas}.getContext("2d").createPattern(${canvas}, "repeat")`], VideoFrame: ["new VideoFrame(new OffscreenCanvas(10, 10).transferToImageBitmap(), {timestamp: 0})", "(() => { const f = new VideoFrame(new Uint8Array(400), {format: \"RGBA\", codedWidth: 10, codedHeight: 10, timestamp: 0}); f.close(); return f })()"],
	HTMLCanvasElement: [canvas, `Object.assign(${canvas}, {width: 0})`, `(() => { const c = ${canvas}; c.getContext("2d"); return c })()`, `(() => { const c = ${canvas}; c.transferControlToOffscreen(); return c })()`], OffscreenCanvas: ["new OffscreenCanvas(10, 10)"],
	AudioData: ['new AudioData({format: "f32", sampleRate: 44100, numberOfFrames: 4, numberOfChannels: 1, timestamp: 0, data: new Float32Array(4)})'], EncodedVideoChunk: ['new EncodedVideoChunk({type: "key", timestamp: 0, data: new Uint8Array(4)})'], EncodedAudioChunk: ['new EncodedAudioChunk({type: "key", timestamp: 0, data: new Uint8Array(4)})'], VideoColorSpace: ["new VideoColorSpace()"],
	BaseAudioContext: ["new OfflineAudioContext(1, 8, 44100)"], OfflineAudioContext: ["new OfflineAudioContext(1, 8, 44100)"], AudioContext: ["new AudioContext()"], AudioBuffer: ["new AudioBuffer({length: 4, sampleRate: 44100})"], AudioNode: ["new OfflineAudioContext(1, 8, 44100).createGain()", "new OfflineAudioContext(1, 8, 44100).destination"], AudioParam: ["new OfflineAudioContext(1, 8, 44100).createGain().gain"], AudioScheduledSourceNode: ["new OfflineAudioContext(1, 8, 44100).createOscillator()"], AudioListener: ["new OfflineAudioContext(1, 8, 44100).listener"],
	MediaStream: ["new MediaStream()", `(() => { const c = ${canvas}; c.getContext("2d"); return c.captureStream() })()`, "await navigator.mediaDevices.getUserMedia({audio: true, video: true})"], MediaStreamTrack: [`(() => { const c = ${canvas}; c.getContext("2d"); return c.captureStream().getTracks()[0] })()`, "(await navigator.mediaDevices.getUserMedia({audio: true})).getTracks()[0]"], MediaDeviceInfo: ["(await navigator.mediaDevices.enumerateDevices())[0]"],
	MediaRecorder: ["new MediaRecorder(await navigator.mediaDevices.getUserMedia({audio: true}))"], ImageCapture: ["new ImageCapture((await navigator.mediaDevices.getUserMedia({video: true})).getTracks()[0])"],
	MediaSource: ["new MediaSource()"], SourceBuffer: ['await new Promise(k => { const m = new MediaSource(), v = document.createElement("video"); m.onsourceopen = () => k(m.addSourceBuffer("video/webm; codecs=vp8")); v.src = URL.createObjectURL(m) })'], MediaKeySystemAccess: ['await navigator.requestMediaKeySystemAccess("org.w3.clearkey", [{initDataTypes: ["keyids"], videoCapabilities: [{contentType: "video/webm; codecs=vp8"}]}])'],
	MediaKeys: ['await (await navigator.requestMediaKeySystemAccess("org.w3.clearkey", [{initDataTypes: ["keyids"], videoCapabilities: [{contentType: "video/webm; codecs=vp8"}]}])).createMediaKeys()'], TextTrack: ['document.createElement("video").addTextTrack("subtitles")'], VTTCue: ['new VTTCue(0, 1, "a")'], TextTrackCueList: ['document.createElement("video").addTextTrack("subtitles", "a", "en").cues ?? (() => { const t = document.createElement("video").addTextTrack("subtitles"); t.mode = "hidden"; return t.cues })()'],
	RTCPeerConnection: ["new RTCPeerConnection()", "(() => { const p = new RTCPeerConnection(); p.close(); return p })()"], RTCDataChannel: ['new RTCPeerConnection().createDataChannel("a")', '(() => { const d = new RTCPeerConnection().createDataChannel("a"); d.close(); return d })()'], RTCRtpTransceiver: ['new RTCPeerConnection().addTransceiver("audio")', '(() => { const p = new RTCPeerConnection(), t = p.addTransceiver("audio"); p.close(); return t })()'], RTCRtpSender: ['new RTCPeerConnection().addTransceiver("audio").sender'], RTCRtpReceiver: ['new RTCPeerConnection().addTransceiver("audio").receiver'], RTCDTMFSender: ['new RTCPeerConnection().addTransceiver("audio").sender.dtmf'], RTCCertificate: ['await RTCPeerConnection.generateCertificate({name: "ECDSA", namedCurve: "P-256"})'], RTCIceCandidate: ['new RTCIceCandidate({candidate: "", sdpMid: "0"})'],
	Worker: ['new Worker("data:text/javascript,")'], SharedWorker: ['new SharedWorker("data:text/javascript,")'], ServiceWorkerRegistration: ['await navigator.serviceWorker.register("/sw.js")'], ServiceWorker: ['await (async () => { const r = await navigator.serviceWorker.register("/sw.js"); return r.active ?? r.waiting ?? r.installing })()'], MessagePort: ["new MessageChannel().port1", "(() => { const p = new MessageChannel().port1; p.close(); return p })()"], BroadcastChannel: ['new BroadcastChannel("a")', '(() => { const b = new BroadcastChannel("a"); b.close(); return b })()'],
	WebSocket: ['new WebSocket("ws://127.0.0.1:1/")', '(() => { const s = new WebSocket("ws://127.0.0.1:1/"); s.close(); return s })()'], EventSource: ['new EventSource("/x")'], XMLHttpRequest: ["new XMLHttpRequest()", '(() => { const x = new XMLHttpRequest(); x.open("GET", "/x"); return x })()', '(() => { const x = new XMLHttpRequest(); x.open("GET", "/x"); x.send(); return x })()', '(() => { const x = new XMLHttpRequest(); x.open("GET", "/x", false); x.send(); return x })()'], WebTransport: ['new WebTransport("https://127.0.0.1:1/")'],
	Animation: ["document.body.animate([], 100)", "new Animation()"], KeyframeEffect: ["new KeyframeEffect(document.body, [], 100)"], DOMRectList: ["document.body.getClientRects()"], DOMRect: ["new DOMRect()"], DOMMatrix: ["new DOMMatrix()"], DOMMatrixReadOnly: ["new DOMMatrixReadOnly()"], DOMPoint: ["new DOMPoint()"], DOMQuad: ["new DOMQuad()"],
	CSSStyleSheet: ["new CSSStyleSheet()", '(() => { const s = new CSSStyleSheet(); s.insertRule("a { color: red }"); return s })()', '(() => { const e = document.createElement("style"); e.textContent = "a { color: red }"; document.head.append(e); return e.sheet })()'], CSSStyleDeclaration: ["document.body.style", "getComputedStyle(document.body)"], StylePropertyMap: ["document.body.attributeStyleMap"], StylePropertyMapReadOnly: ["document.body.computedStyleMap()"], CSSNumericValue: ["CSS.px(1)", "CSS.percent(1)"], CSSUnparsedValue: ['CSSStyleValue.parse("--a", "b var(--c)")'], CSSTransformValue: ["new CSSTransformValue([new CSSTranslate(CSS.px(1), CSS.px(1))])"], CSSStyleValue: ['CSSStyleValue.parse("color", "red")'], FontFace: ['new FontFace("a", "url(b)")', 'new FontFace("a", new Uint8Array(4))'], FontFaceSet: ["document.fonts"], MediaQueryList: ['matchMedia("print")'], MediaList: ["new CSSStyleSheet().media"],
	GPUDevice: ["await (await navigator.gpu.requestAdapter()).requestDevice()"], GPUAdapter: ["await navigator.gpu.requestAdapter()"], GPUCanvasContext: [`${canvas}.getContext("webgpu")`], GPUBuffer: ["(await (await navigator.gpu.requestAdapter()).requestDevice()).createBuffer({size: 16, usage: 12})", "(await (await navigator.gpu.requestAdapter()).requestDevice()).createBuffer({size: 16, usage: 12, mappedAtCreation: true})"], GPUTexture: ['(await (await navigator.gpu.requestAdapter()).requestDevice()).createTexture({size: [4, 4], format: "rgba8unorm", usage: 31})'],
	Performance: ["performance"], PerformanceEntry: ['performance.mark("a")'], MutationObserver: ["new MutationObserver(() => {})"], IntersectionObserver: ["new IntersectionObserver(() => {})"], ResizeObserver: ["new ResizeObserver(() => {})"], PerformanceObserver: ["new PerformanceObserver(() => {})"], ReportingObserver: ["new ReportingObserver(() => {})"], Event: ['new Event("a")', 'document.createEvent("Event")'], MouseEvent: ['new MouseEvent("a")'], NavigateEvent: ['new NavigateEvent("navigate", {destination: await new Promise(k => { navigation.addEventListener("navigate", e => k(e.destination), {once: true}); location.hash = "#" + Math.random() }), signal: new AbortController().signal})'],
	CustomElementRegistry: ["customElements"], AbortSignal: ["new AbortController().signal", "AbortSignal.abort()"], Notification: ['new Notification("a")'], SpeechSynthesisUtterance: ["new SpeechSynthesisUtterance()"], PaymentRequest: ['new PaymentRequest([{supportedMethods: "https://a.test/"}], {total: {label: "a", amount: {currency: "USD", value: "1"}}})'], CryptoKeyPair: ['await crypto.subtle.generateKey({name: "ECDSA", namedCurve: "P-256"}, true, ["sign"])'], URLPattern: ["new URLPattern()"], URL: ['new URL("http://a.test/")'], Lock: ['await new Promise(k => navigator.locks.request("a" + Math.random(), l => k(l)))'], Highlight: ["new Highlight()"], ViewTransition: ["document.startViewTransition()"], Sanitizer: ["new Sanitizer()"], TrustedTypePolicy: ['trustedTypes.createPolicy("a" + Math.random(), {createHTML: s => s})'],
	PerformanceResourceTiming: ['performance.getEntriesByType("resource")[0]'], PerformanceNavigationTiming: ['performance.getEntriesByType("navigation")[0]'], MutationRecord: ['(() => { const m = new MutationObserver(() => {}), e = document.createElement("div"); m.observe(e, {childList: true}); e.append("a"); return m.takeRecords()[0] })()'],
	CSSRotate: ["new CSSRotate(CSS.deg(1))"], CSSTranslate: ["new CSSTranslate(CSS.px(1), CSS.px(1))"], CSSSkew: ["new CSSSkew(CSS.deg(1), CSS.deg(1))"], CSSSkewX: ["new CSSSkewX(CSS.deg(1))"], CSSSkewY: ["new CSSSkewY(CSS.deg(1))"], CSSPerspective: ["new CSSPerspective(CSS.px(1))"], CSSVariableReferenceValue: ['new CSSVariableReferenceValue("--a")'],
	CSSImportRule: ['(() => { const e = document.createElement("style"); e.textContent = "@import url(/x)"; document.head.append(e); return e.sheet.cssRules[0] })()'], IDBCursor: ['await new Promise((k, no) => { const r = indexedDB.open("d" + Math.random()); r.onupgradeneeded = () => r.result.createObjectStore("a").put("b", 1); r.onsuccess = () => { r.result.transaction("a", "readwrite").objectStore("a").openCursor().onsuccess = e => k(e.target.result) }; r.onerror = no })'],
	RTCSctpTransport: ['await (async () => { const p = new RTCPeerConnection(); p.createDataChannel("a"); await p.setLocalDescription(); return p.sctp })()'], RTCDtlsTransport: ['await (async () => { const p = new RTCPeerConnection(), t = p.addTransceiver("audio"); await p.setLocalDescription(); return t.sender.transport })()'], RTCIceTransport: ['await (async () => { const p = new RTCPeerConnection(), t = p.addTransceiver("audio"); await p.setLocalDescription(); return t.sender.transport.iceTransport })()'],
	OES_vertex_array_object: [`${canvas}.getContext("webgl").getExtension("OES_vertex_array_object")`], ANGLE_instanced_arrays: [`${canvas}.getContext("webgl").getExtension("ANGLE_instanced_arrays")`], WEBGL_draw_buffers: [`${canvas}.getContext("webgl").getExtension("WEBGL_draw_buffers")`], WEBGL_lose_context: [`${canvas}.getContext("webgl").getExtension("WEBGL_lose_context")`], WEBGL_multi_draw: [`${canvas}.getContext("webgl2").getExtension("WEBGL_multi_draw")`], OES_draw_buffers_indexed: [`${canvas}.getContext("webgl2").getExtension("OES_draw_buffers_indexed")`], WEBGL_debug_shaders: [`${canvas}.getContext("webgl2").getExtension("WEBGL_debug_shaders")`],
	GPURenderBundleEncoder: ['(await (await navigator.gpu.requestAdapter()).requestDevice()).createRenderBundleEncoder({colorFormats: ["rgba8unorm"]})'], GPURenderPassEncoder: ['(async d => d.createCommandEncoder().beginRenderPass({colorAttachments: [{view: d.createTexture({size: [4, 4], format: "rgba8unorm", usage: 16}).createView(), loadOp: "clear", storeOp: "store"}]}))(await (await navigator.gpu.requestAdapter()).requestDevice())'].map(x => "await " + x), GPUComputePassEncoder: ["(await (await navigator.gpu.requestAdapter()).requestDevice()).createCommandEncoder().beginComputePass()"],
	IntersectionObserverEntry: ["await new Promise(k => new IntersectionObserver(e => k(e[0])).observe(document.body))"], ResizeObserverEntry: ["await new Promise(k => new ResizeObserver(e => k(e[0])).observe(document.body))"], CompressionStream: ['new CompressionStream("gzip")'], MIDIAccess: ["await navigator.requestMIDIAccess()"], PermissionStatus: ['await navigator.permissions.query({name: "geolocation"})'], SpeechSynthesisVoice: ["speechSynthesis.getVoices()[0]"],
	GeolocationPosition: ["await new Promise((k, no) => navigator.geolocation.getCurrentPosition(k, no))"], HTMLAllCollection: ["document.all"], ViewTimeline: ["new ViewTimeline({subject: document.body})"], WebGLShader: [`${canvas}.getContext("webgl2").createShader(35633)`], WebGLSync: [`${canvas}.getContext("webgl2").fenceSync(37143, 0)`], SpeechGrammar: ["(() => { const l = new SpeechGrammarList(); l.addFromString(\"a\"); return l[0] })()"], RadioNodeList: ['(() => { const f = document.createElement("form"); f.innerHTML = "<input type=radio name=a><input type=radio name=a>"; return f.elements.namedItem("a") })()'],
};
for (const t of TAGS) SEEDS["tag " + t] = [`document.createElement("${t}")`, `document.body.appendChild(document.createElement("${t}"))`];
for (const t of SVG) SEEDS["svg " + t] = [`document.createElementNS("http://www.w3.org/2000/svg", "${t}")`, `document.body.appendChild(document.createElementNS("http://www.w3.org/2000/svg", "svg")).appendChild(document.createElementNS("http://www.w3.org/2000/svg", "${t}"))`];
const MATHML = "annotation annotation-xml maction math merror mfrac mi mmultiscripts mn mo mover mpadded mphantom mprescripts mroot mrow ms mspace msqrt mstyle msub msubsup msup mtable mtd mtext mtr munder munderover none semantics".split(" ");
for (const t of MATHML) SEEDS["math " + t] = [`document.createElementNS("http://www.w3.org/1998/Math/MathML", "${t}")`];
for (const t of "input:text input:number input:date input:color input:file input:checkbox input:range input:email input:button".split(" ")) SEEDS["tag " + t] = [`Object.assign(document.createElement("input"), {type: "${t.slice(6)}"})`];
SEEDS["tag dialog open"] = ['(() => { const d = document.body.appendChild(document.createElement("dialog")); d.showModal(); return d })()'];
SEEDS["tag img of nothing"] = ['await (async () => { const i = new Image(); i.src = "/x"; await i.decode().catch(() => 0); return i })()', `await (async () => { ${FOREIGN}; return i })()`];
SEEDS["tag canvas of another"] = [`await (async () => { ${FOREIGN}; const c = ${canvas}; c.getContext("2d").drawImage(i, 0, 0); return c })()`];
SEEDS["tag popover"] = ['document.body.appendChild(Object.assign(document.createElement("div"), {popover: "auto"}))', '(() => { const d = document.body.appendChild(Object.assign(document.createElement("div"), {popover: "auto"})); d.showPopover(); return d })()'];
for (const r in RULES) SEEDS[r] = [`(() => { const s = new CSSStyleSheet(); s.insertRule(${JSON.stringify(RULES[r])}); return s.cssRules[0] })()`];
SEEDS.CSSKeyframeRule = [SEEDS.CSSKeyframesRule[0] + ".cssRules[0]"];

// A text that a parameter of a name is asked with, beside the edges every text parameter is: the first is the one a call is most often right with.
const NAMED = {url: ["/x", "http://[", "http://u:p@a.test/", "https://other.test/", ""], scriptURL: ["/sw.js", "http://[", "https://other.test/x.js"], contextId: ["2d", "webgl2", "bitmaprenderer"], tagName: ["div", "1x", ""], localName: ["div", "1x", ""], qualifiedName: ["a", "a:b", "1x", "", "xmlns:a"], qualifiedname: ["a", "1x"], namespace: ["http://a.test/", ""], position: ["beforeend", "beforebegin"], where: ["beforeend", "beforebegin"], selectors: ["p", "li["], method: ["GET", "CONNECT", "a b"], name: ["a", "a b", "", "x-a", "--a", "color"], value: ["a", "", "\u0100", "1px", "a\nb"], type: ["text/plain", "a", "text/html", "video/webm; codecs=vp8", "2d"], mode: ["readwrite", "a", "open"], key: ["a", "Enter"], text: ["a", "{}", "<a/>"], rule: ["a { color: red }", "a[", ""], expression: ["//p", "//["], unit: ["px", "a"], format: ["raw", "a"], family: ["a", ""], source: ["url(a)", ""], font: ["1px a", "a"], property: ["color", "--a", "a", "color x"], cssText: ["1px", "red", "a", ""], repetition: ["repeat", "a", ""], tag: ["a"], eventInterface: ["Event", "a"], interface_: ["Event", "a"], string: ["PT1S", "<a/>", "a"], startToStart: [], label: ["a"], event: ["mark"], measureName: ["a"], markName: ["a", "navigationStart"], filename: ["a"], color: ["red", "a"], syntax: ["*", "a("], keySystem: ["org.w3.clearkey", ""], tones: ["1", "x"], kind: ["audio", "a"], protocol: ["a", "a b", "ws://["], scheme: ["mailto", "a", "web+a"], state: ["open"], command: ["bold"], commandId: ["bold"], title: ["a"], data: ["a", "a b", "?>", "]]>"], target: ["a", "1x", "xml"]};
const TEXTS = ["a", "", "a b", "li[", "1", "<p>x</p>", "\u0000", "\u0100", "\ud800", "/x", "http://["];
const PLAIN = ["1", "null", '"a"', "[]", "{}", "true", "document", "({a: () => 1})"];
const BLOCKS = /\.(alert|confirm|prompt|print|stop|close|open|moveTo|resizeTo|reload|debugger)\(/;

function frame() { // runs in a frame: the declarations of one module, from the index the driver says
	const S = parent.S, from = parent.FROM, to = parent.TO, only = parent.ONLY;
	const AsyncF = Object.getPrototypeOf(async function () {}).constructor;
	let state = (S.seed * 2654435761 + from * 40503 + 1) >>> 0;
	const rand = n => { state ^= state << 13; state >>>= 0; state ^= state >>> 17; state ^= state << 5; state >>>= 0; return state % n };
	const later = (p, ms) => Promise.race([p, new Promise((_, no) => setTimeout(() => no(new Error("LATE")), ms))]);
	// one device of WebGPU a frame, and not one a term: Chrome keeps each, and forty of them held 3 GB
	const DEVICE = "await (await navigator.gpu.requestAdapter()).requestDevice()";
	const value = x => later(new AsyncF("return (" + x.replaceAll(DEVICE, "await (window.DEVICE ??= (async () => " + DEVICE + ")())") + "\n)")(), 3000);
	const pool = {}, next = {}, bad = new Set();
	const isA = (v, set) => { const c = window[set]; return typeof c === "function" ? v instanceof c : typeof v === "object" && v !== null };
	const bare = s => s.replace(/^browser\./, "");
	const below = set => S.below[set] || [set];
	const keep = (set, e) => { const p = pool[set] ||= []; if (p.length < 8) p.push(e); return e };
	const lit = x => ({x, v: undefined, lit: true});

	// num gives the integers of lo..hi worth asking, the ones near its ends and the small ones.
	const num = s => { const n = t => t === "" ? NaN : t.includes("^") ? Number(eval(t.replace(/^-(\d+)\^/, "-1*$1^").replace("^", "**"))) : Number(t); return n(s) };
	const ends = set => { const m = /^(-?[\dxA-Fa-f^+\-]*?)\.\.(-?[\dxA-Fa-f^+\-]*)$/.exec(set); if (!m) return null; const lo = m[1] === "" ? -9007199254740991 : num(m[1]), hi = m[2] === "" ? 9007199254740991 : num(m[2]); return [lo, hi] };
	const ints = ([lo, hi]) => [...new Set([1, 0, 2, -1, 3, 4, 7, 100, 255, 256, 65536, hi, lo])].filter(n => n >= lo && n <= hi).concat(lo > 1 ? [lo] : []);
	const TYPED = [[0, 255, "Uint8Array"], [-128, 127, "Int8Array"], [0, 65535, "Uint16Array"], [-32768, 32767, "Int16Array"], [0, 4294967295, "Uint32Array"], [-2147483648, 2147483647, "Int32Array"]];

	// edges are the terms of a set that need no other: null where it is made of others.
	function edges(set, name) {
		switch (set) {
		case "js.DOMString": case "String": case "DOMString": case "js.USVString": {
			const own = NAMED[name] || [], all = [...new Set([...own, ...TEXTS])];
			return all.filter(t => set !== "String" || t !== "\ud800").map(t => JSON.stringify(t).replace(/[\ud800\u0100]/g, c => "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0")));
		}
		case "F64": return ["1", "0", "-1", "0.5", "2", "1e300", "-1e300", "5e-324", "100"];
		case "js.number": case "number": return ["1", "0", "-1", "0.5", "NaN", "Infinity", "-Infinity", "1e300", "2"];
		case "Bool": return ["true", "false"];
		case "Int": case "Word": return GPU ? ["1", "0", "-1", "256"] : ["1", "0", "-1", "9007199254740991"];
		case "big": return ["1n", "0n", "-1n", "18446744073709551616n"];
		case "Any": case "browser.Value": return PLAIN;
		case "browser.Record": return ['{a: "b"}', "{}", '{"a b": "c"}', '{a: "\\u0100"}'];
		case "browser.ArrayBuffer": return ["new ArrayBuffer(8)", "new ArrayBuffer(0)"];
		case "browser.SharedArrayBuffer": return ["new ArrayBuffer(8)"];
		case "browser.DataView": return ["new DataView(new ArrayBuffer(8))"];
		case "js.Error": return ['new TypeError("a")', 'new DOMException("a", "AbortError")'];
		case "()": return ["undefined"];
		}
		const r = ends(set);
		if (r) return ints(r).filter(x => !GPU || x <= 256 || x === r[0]).map(String);
		const vals = S.enums[bare(set)];
		if (vals) return vals.map(v => JSON.stringify(v));
		return null;
	}
	// gen makes a term of a set: how many-th edge, or of an interface one kept, a seed or another call's answer.
	async function gen(set, name, deep, which) {
		set = set.trim().replace(/^\w+ ∈ /, "").replace(/ (inout|optional)$/, "");
		if (S.alias[bare(set)]) set = S.alias[bare(set)];
		const es = edges(set, name);
		if (es) return lit(es[which < es.length ? which : rand(es.length)]);
		let m;
		if (m = /^Option\((.*)\)$/.exec(set)) return which === 1 || deep > 5 ? lit("null") : await gen(m[1], name, deep, which && which - 1) ?? lit("null");
		if (m = /^result\.Result\((.*), js\.Error\)$/.exec(set)) return gen(m[1], name, deep, which);
		if (m = /^browser\.Promise\((.*)\)$/.exec(set)) { const e = await gen(m[1], name, deep + 1, which); return e && {x: `Promise.resolve(${e.x})`, v: e.lit ? undefined : Promise.resolve(e.v), lit: e.lit} }
		if (m = /^Array\((.*)\)$/.exec(set)) {
			const n = [1, 0, 2, 4, 16, 3][which < 6 ? which : rand(6)], of = m[1], xs = [], vs = [];
			let all = true;
			for (let i = 0; i < n; i++) { const e = await gen(of, name, deep + 1, i === 0 ? which > 5 ? which - 5 : 0 : rand(3)); if (!e) { if (n) return lit("[]"); break } xs.push(e.x); vs.push(e.v); all &&= e.lit }
			const r = ends(of), t = r && TYPED.find(([lo, hi]) => lo <= r[0] && r[1] <= hi), x = t ? `new ${t[2]}([${xs.join(", ")}])` : `[${xs.join(", ")}]`;
			return all ? lit(x) : {x, v: vs};
		}
		if (/^fn\(/.test(set)) {
			const r = S.arrow[set] ?? /\) \((.*)\)( ordered| pure)*$/.exec(set)?.[1] ?? "";
			const e = r === "" ? lit("{}") : /^browser\.Promise/.test(r) ? lit("Promise.resolve()") : (edges(r) ? lit(edges(r)[0]) : lit("null"));
			return lit(`() => ${e.x === "{}" && r !== "" ? "({})" : e.x}`);
		}
		const n = bare(set);
		if (S.records[n]) return record(n, deep, which);
		return object(n, deep, which);
	}
	// record is a dictionary: what it must have, and some of what it may.
	async function record(n, deep, which) {
		const d = S.records[n], parts = [], vals = {};
		let all = true;
		const put = async (k, s, w, where) => { const e = await gen(s, k, deep + 1, w); if (!e || where && !new Function("value", "return " + where)(await real(e))) return false; parts.push([k, e]); all &&= e.lit; return true };
		for (const [k, s, w] of d.must) if (!await put(k, s, which, w)) return null;
		if (deep < 4) for (const [k, s, w] of d.may) if (which > 0 && rand(d.may.length) < 2) await put(k, s, rand(3) ? 0 : rand(12), w);
		const x = "{" + parts.map(([k, e]) => `${JSON.stringify(k)}: ${e.x}`).join(", ") + "}";
		if (all) return lit(x);
		for (const [k, e] of parts) vals[k] = await real(e);
		return {x, v: vals};
	}
	// real is a term's value: a literal is evaluated each time it is given, so nothing it holds is shared.
	const real = async e => e.lit ? await value(e.x) : e.v;

	async function object(n, deep, which) {
		if (deep > 5) return (pool[n] || [])[0] ?? null;
		const have = below(n).flatMap(k => pool[k] || []);
		if (have.length > 2 && which < 6 && rand(3)) return have[rand(have.length)];
		const ways = below(n).flatMap(k => [...(S.tagged[k] || []), ...(SEEDS[k] || [])].map(s => [k, s])).concat(below(n).flatMap(k => (S.makes[k] || []).map(i => [k, i])));
		if (!ways.length) return have[0] ?? null;
		const start = next[n] ??= 0;
		for (let t = 0; t < Math.min(ways.length, 12); t++) {
			const at = (start + t) % ways.length, [k, w] = ways[at];
			next[n] = at + 1;
			if (bad.has(n + at)) continue;
			try {
				if (typeof w === "string") {
					const v = await value(w);
					if (isA(v, n)) return keep(k, {x: /^await /.test(w) ? `(${w})` : w, v, log: []});
				} else {
					const c = await call(S.decls[w], deep + 1, rand(2) ? 0 : rand(4));
					if (c && !c.threw && c.v != null) {
						let v = c.v, x = c.x;
						if (v instanceof Promise) { v = await later(v, 1500); x = `(await ${x})` }
						if (Array.isArray(v) && v.length) { v = v[0]; x = `${x}[0]` }
						if (isA(v, n)) return keep(k, {x, v, log: []});
					}
				}
			} catch (e) { }
			bad.add(n + at);
		}
		return have[0] ?? null;
	}

	const from0 = d => S.span[d.mod][0];
	const simple = x => /^[\w.$]+$|^"[^"]*"$|^\[.*\]$|^(\w|\.)+\([^()]*\)$|^\(.*\)$/.test(x) ? x : `(${x})`;
	const fill = (d, xs) => { let f = d.form; for (let i = d.params.length - 1; i >= xs.length; i--) f = f.replace(new RegExp(`(, )?\\$\\{${d.params[i][0]}\\}`), ""); return f.replace(/\$\{(\w+)\}/g, (_, n) => { const i = d.params.findIndex(p => p[0] === n); const x = xs[i]; return i === 0 && n === "self" ? simple(x) : /^\(\) =>/.test(x) && !/^\w*\(/.test(f) ? x : x }) };
	const compiled = new Map();
	const run = d => { let f = compiled.get(d); if (!f) { const args = d.params.map((_, i) => "$a" + i); f = []; for (let k = d.least; k <= args.length; k++) { const body = fill(d, args.slice(0, k)); f[k] = new Function(...args, d.stmt ? body : "return (" + body + ")") } compiled.set(d, f) } return f };
	// call applies a declaration to terms: the answer or what is thrown, and the text of the call.
	const conjuncts = w => { let depth = 0, from = 0, out = []; for (let i = 0; i < w.length; i++) { if (w[i] === "(") depth++; else if (w[i] === ")") depth--; else if (!depth && w.startsWith(" && ", i)) { out.push(w.slice(from, i)); from = i + 4 } } return [...out, w.slice(from)] };
	// GPU says that a declaration of WebGPU is being called: its sizes are drawn up to 256, since the drawing done in software takes what it is asked for, a texture of 65536 by 65536 is 16 GB, and one refused is never heard of again.
	let GPU = false;
	async function call(d, deep, which, vary, self) {
		const was = GPU;
		GPU = /^GPU/.test(d.name);
		try { return await calls(d, deep, which, vary, self) } finally { GPU = was }
	}
	async function calls(d, deep, which, vary, self) {
		const es = [], n = d.least + (which ? rand(d.params.length - d.least + 1) : 0);
		for (let i = 0; i < n; i++) { const e = i === 0 && self ? self : await gen(d.params[i][1], d.params[i][0], deep, vary === undefined ? which : vary === i ? which : 0); if (!e) return null; es.push(e) }
		const vs = [];
		for (const e of es) vs.push(await real(e));
		if (d.params.length && d.params[0][0] === "self" && vs[0] == null) return null;
		if (d.where && !(d.test ||= [])[n]) d.test[n] = new Function(...d.params.map(p => p[0]), "return " + (conjuncts(d.where).filter(c => !d.params.slice(n).some(p => new RegExp("\\b" + p[0] + "\\b").test(c))).join(" && ") || "true")); // what names an argument left out is not asked
		if (d.where && !d.test[n](...vs)) return null; // its caller proves it
		const x = fill(d, es.map(e => e.x)), c = {x, es};
		try { c.v = run(d)[n](...vs) } catch (e) { c.threw = e }
		if (c.v && typeof c.v.then === "function" && c.v instanceof Promise) c.v.catch(() => {});
		if (c.v instanceof Promise && c.v.ready) c.v.ready.catch(() => {});
		if (es[0]?.log && d.params[0][0] === "self") { const own = fill(d, ["$o", ...es.slice(1).map(e => e.x)]); c.log = es[0].log.slice(); c.own = own; if (es[0].log.length < 12) es[0].log.push(own) }
		return c;
	}
	const nameOf = async x => { try { await value(x); return null } catch (e) { return e?.message === "LATE" ? null : String(e?.name) } };
	// shows gives the shortest text found that throws the same out of nothing: the call alone, after one of what was done to its object, or after all of it.
	async function shows(c, stmt) {
		const name = String(c.threw?.name), wrap = (pre, own) => `(async () => { const $o = ${c.es[0].x}; ${pre.map(p => p + "; ").join("")}${stmt ? own : "return " + own} })()`;
		if (await nameOf(stmt ? `(() => { ${c.x} })()`.replace("(() => { ", /await /.test(c.x) ? "await (async () => { " : "(() => { ") : c.x) === name) return stmt ? c.x : c.x;
		if (!c.log) return "";
		for (const p of c.log) if (await nameOf(wrap([p], c.own)) === name) return wrap([p], c.own);
		return c.log.length > 1 && await nameOf(wrap(c.log, c.own)) === name ? wrap(c.log, c.own) : "";
	}
	(async () => {
		window.onerror = () => true;
		const made = [], close = () => { while (made.length > 40) made.shift().close() }; // Chrome makes no more than 500 of them
		window.RTCPeerConnection = new Proxy(window.RTCPeerConnection, {construct(t, a) { const p = Reflect.construct(t, a); made.push(p); close(); return p }});
		window.onunhandledrejection = e => e.preventDefault();
		window.alert = window.confirm = window.prompt = window.print = window.open = () => null;
		for (let i = from; i < to; i++) {
			const d = S.decls[i];
			if (d.skip || only && !only.has(i)) continue;
			parent.at(i);
			const seen = {}, t0 = performance.now();
			let calls = 0;
			const plan = [[0, 0]];
			for (let p = 0; p < d.params.length; p++) for (let w = 1; w < 14; w++) plan.push([w, p]);
			for (let r = 0; r < S.random; r++) plan.push([1 + rand(13), undefined]);
			for (const [w, p] of plan) {
				if (performance.now() - t0 > S.limit) break;
				// a random call is made of an object that another of its module's was made of just before, half the time: closed, begun, taken
				let self;
				if (p === undefined && d.params[0]?.[0] === "self" && rand(2)) {
					const o = S.decls[from0(d) + rand(S.span[d.mod][1] - S.span[d.mod][0])];
					if (o.params[0]?.[0] === "self") self = (await call(o, 0, rand(3) ? 0 : 1).catch(() => null))?.es[0];
				}
				const c = await call(d, 0, w, p, self).catch(e => ({harness: String(e)}));
				if (!c || c.harness) continue;
				calls++;
				if (!c.threw) continue;
				const name = String(c.threw?.name), k = name;
				if ((seen[k] ||= 0) >= 2) continue;
				seen[k]++;
				parent.found(i, name, String(c.threw?.message).slice(0, 200), c.x, await shows(c, d.stmt), c.es.length);
			}
			parent.asked(i, calls);
			for (const k of Object.keys(pool)) if (pool[k].length > 6) pool[k].splice(0, 3);
		}
		for (const p of made) p.close();
		parent.done();
	})();
}

async function drive() {
	const S = window.S = await (await fetch("/data")).json();
	S.tagged = {};
	for (const k of Object.keys(SEEDS)) if (/^(tag|svg|math) /.test(k)) { const c = (await new (async () => 0).constructor("return " + SEEDS[k][0])()).constructor.name; (S.tagged[c] ||= []).push(...SEEDS[k]) }
	S.alias = S.alias || {}; S.arrow = {}; S.span = {};
	for (const [a, b] of S.modules) S.span[S.decls[a].mod] = [a, b];
	window.ONLY = S.only && new Set(S.only);
	const send = (path, o) => { const x = new XMLHttpRequest(); x.open("POST", path, false); x.send(JSON.stringify(o)) };
	let AT = -1, end;
	window.at = i => { AT = i; send("/at", i) };
	window.found = (i, name, message, x, shown, n) => send("/found", {i, name, message, x, shown, n});
	window.asked = (i, n) => send("/asked", {i, n});
	window.done = () => end("done");
	for (const [a, b] of S.modules) {
		let i = Math.max(a, S.from);
		while (i < b) {
			window.FROM = i; window.TO = b; AT = i;
			const f = document.createElement("iframe");
			f.src = "/frame"; f.style = "width: 600px; height: 400px";
			const how = await new Promise(k => { end = k; let loads = 0; f.onload = () => { if (++loads > 1) setTimeout(() => k("left"), 50) }; const watch = setInterval(() => { if (window.LAST !== AT) { window.LAST = AT; window.SINCE = Date.now() } else if (Date.now() - window.SINCE > 20000) { k("stuck") } if (!f.isConnected) clearInterval(watch) }, 500); document.body.append(f) });
			if (how !== "done") send("/left", {i: AT, how});
			f.remove();
			i = how === "done" ? b : AT + 1;
		}
	}
	send("/end", {});
}
if (location.pathname === "/frame") frame(); else drive();
