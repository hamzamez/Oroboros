# The browser's drawing: canvas, WebGL, WebGPU, SVG (2026-12-24)

The standards: html_canvas, webgl1, webgl2 and WebGL's extensions, webgpu, svg, svg_paths,
svg_animations, filter_effects, image_capture, gamepad. No file is made for WebXR, for
compute pressure or for an extension whose interface no declaration has.

## The programs

Eight pages, each with its test in headless Chrome, whose drawing is in software.

| page | what it does | compared with |
|---|---|---|
| `chart` | bars and their mean from typed numbers, on a 2d context | pixels at each bar |
| `filter` | a picture's pixels read, made grey, negative or blurred, put back | each byte of 64 × 48 × 4, by the same changes in JavaScript |
| `mandel` | the Mandelbrot set, a press brings a point to the middle, twice as near | each of 16,384 points, three times, by integers of any size |
| `bounce` | a game: a ball, a bat, keys and a gamepad | the drawn ball, bat and counts are the rules', written apart, at some step |
| `shade` | a colour typed as GLSL, drawn by WebGL 2, and what the compiler says of a wrong one | pixels |
| `triangle` | a triangle in WebGL, its pixels counted by `readPixels` | 2,080 of 4,096, each on its side of the diagonal |
| `ring` | a table of the page drawn as a ring in SVG | the colour at 80 angles, and what each slice says |
| `disc` | a disc drawn by WebGPU | the test's Chrome has no adapter, and the page says so |

`disc` was run by hand with Chrome's software adapter (`--enable-unsafe-webgpu
--use-webgpu-adapter=swiftshader --enable-features=Vulkan`): 0 of 4,096 pixels wrong. The
test cannot, `inChrome` taking no flags.

`mandel` and `filter` prove every index and every product of theirs inside the word.

## What is said, and how it is known

125 rows in `prose_draw.tsv`: 116 shown by an expression Chrome runs, 9 read in a standard.

| | throws | promises |
|---|---:|---:|
| html_canvas | 21 | |
| webgl1 | 10 | 9 |
| webgl2 | 30 | 49 |
| webgpu | 1 | |
| svg, svg_animations | 5 | |

- **Throws, on a page that is right**: a colour a person typed (`addColorStop`); a picture that
  could not be read (`drawImage`, `createPattern`); another site's picture (`getImageData`, a
  texture made of an image, a canvas, a bitmap or a video, `importExternalTexture`); a length or
  an angle typed (`valueAsString`); a point along an empty path; an animation's start before it
  has begun and a length it does not have.
- **Promises**: what WebGL is given it copies, so the table is the program's again after the
  call (52 calls); `readPixels` and `getBufferSubData` write the table they are given, `inout`
  (6). Each upload is shown by changing the table after the call and reading the upload back.
- **Where**, twelve, which need no row: `getImageData` and `createImageData` of a width and a
  height that are not 0; an `ImageData` of 1 or more, and of `4 * (sw * sh)` bytes where all
  three are given.
- **Constants**: 1,118 numbers an interface has by name, 856 of them WebGL's, are asked of
  Chrome in one test, `TestTheBrowsersConstantsAreTheirValues`. Each is its value, but
  `SVGMarkerElement.SVG_MARKER_ORIENT_AUTO_START_REVERSE`, which Chrome does not have.
- Nothing is said to be pure: a canvas, a context and an element change.

Each file begins with what it is, its laws, and what is not said and why.

## What failed first

- A host's parameter named `buffer` could not be called; a throwing call that answers nothing was
  refused; an integer given to a double broke the IR; a table a call writes was refused by the
  checker. All four are mended in `next`.
- `ImageData`'s pixels were a `Uint8Array`, which Chrome refuses, and could not be read; a
  `Float64Array` was a plain array; every element had a constructor that always throws. Mended.
- Chrome's time in a test draws one frame and no more, so `bounce`'s test gives a frame as a turn
  of the page.

## Walls

1. **A function cannot ask for itself again** (ADR 0014), so there is no loop of
   `requestAnimationFrame`: `fn tick(t ∈ F64) () { ignore(window.requestAnimationFrame(tick)) }`
   is "tick is recursive: it is defined in terms of itself". `setInterval` is the way today, with a
   frame asked at each step (`bounce`). Set aside as a design question.
2. **A host's double cannot be compared, nor made an integer**: `Gamepad.axes(g)[0] > 0.5` "reads
   a double a host computed", and `MouseEvent.offsetX(m)` "is N, but -2^31..2^31-1 is required".
   `bounce` compares by js's own `>`. `mandel` takes `clientX`, an integer, less `offsetLeft`, which
   is right only where the page is not scrolled. It stops arithmetic on every measure: a text's
   width, a rectangle, a point of a path, a touch.
3. **Of a cell that a kept function reads nothing is known**, not even where every write is a
   number written out:

   ```oro
   var near := 8
   ignore(window.setInterval(fn() { near := 3; f(near) }))      // fn f(n ∈ 1..8)
   ```

   is "f's parameter n is in 1..8, which is not proven here". `mandel` and `bounce` ask it again.
4. **A guard does not prove a `where` on a double**: with `where 0 <= radius` on `arc`, neither
   `if q >= 0 { … }` nor `round(F64, r ÷ 3)` was enough, so negative radii are left to the sentence.
   And `0 <= offset && offset <= 1` of a double made its set the integers 0 and 1, refusing 0.5.
5. **An `ArrayBuffer` cannot be read**, so what WebGPU computes cannot be: `getMappedRange` answers
   one, and `browser.bytes` asks for a table.
6. **A buffer is bytes alone**: no table of floats, shorts or 32-bit integers goes to `bufferData`,
   `writeBuffer`, `texImage2D` or `readPixels`, so a mesh of floats cannot be drawn.

## What the generator gets wrong, still

- A dictionary's constructor takes only the first arm of a union it needs:
  `GPUBindGroupEntry.new(binding, resource ∈ GPUSampler)`, so an entry of a buffer is made with a
  sampler and then changed; `GPUComputePipelineDescriptor.new` and the render pipeline's have no
  `layout: "auto"`, the commonest.
- The checker says nothing of an interface's member that one above it has too:
  `SVGPathElement.getPointAtLength` may say anything, `SVGGeometryElement`'s being compared.
- `HTMLCanvasElement.toDataURL` and `toBlob`, another's file, throw a SecurityError where another
  site's picture was drawn.

## Not done

- No program uses `filter_effects`, `image_capture`, `svg_animations` or a WebGL extension; their
  members are compared with the interfaces and no more.
- `copyExternalImageToTexture`, `configure`, `getCurrentTexture`, `writeBuffer`, `writeTexture` and
  `setBindGroup`: what they throw and keep could not be read in the standard, so nothing is said.
- `mapAsync` and a compute pass: wall 5.
