// Does GDI read an array after the call it was given to has answered? Each function is given its array alone at the end of a page; the page is then overwritten, and made unreadable, before anything flushes.
// The picture must be the one of the same call whose array was left alone until after GdiFlush. No window, no printer: pictures in memory, a path, a metafile.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#define W 200
typedef struct { HDC dc; HBITMAP bm; uint32_t *bits; } Pic;
static int n; static HDC src; static int late;
static POINT *keptAt; static int keptN; // the planted keeper
static uint32_t rnd = 1; static int draw(int m) { rnd = rnd * 1664525u + 1013904223u; return (int)((rnd >> 8) % (unsigned)m); }

enum { POLYGON, POLYLINETO, POLYBEZIER, POLYBEZIERTO, POLYDRAW, PLGBLT, REGION, DIBCOLORS, PALETTE, ANIMATE, KEEPER, MANY };
static const char *name[] = {"Polygon", "PolylineTo", "PolyBezier", "PolyBezierTo", "PolyDraw", "PlgBlt", "CreatePolygonRgn", "SetDIBColorTable", "SetPaletteEntries", "AnimatePalette", "(a planted keeper)"};

static int count(int f) { return f == PLGBLT ? 3 : f == POLYBEZIER ? 3 * n + 1 : f == POLYBEZIERTO || f == POLYDRAW ? 3 * n : f == DIBCOLORS || f == PALETTE || f == ANIMATE ? 256 : n + 2; }
static size_t bytes(int f) { return f == DIBCOLORS || f == PALETTE || f == ANIMATE ? 1024 : count(f) * sizeof(POINT) + (f == POLYDRAW ? count(f) : 0); }

static void fill(int f, void *p, uint32_t seed) {
	rnd = seed;
	if (f == DIBCOLORS || f == PALETTE || f == ANIMATE) { for (int i = 0; i < 256; i++) ((uint32_t *)p)[i] = (uint32_t)draw(1 << 24) | (f == ANIMATE ? (uint32_t)PC_RESERVED << 24 : 0); return; }
	POINT *q = p;
	for (int i = 0; i < count(f); i++) q[i].x = draw(W), q[i].y = draw(W);
	if (f == POLYDRAW) memset(q + count(f), PT_BEZIERTO, count(f));
}

static HGDIOBJ made; // what a call made, used after the array is gone
static HBITMAP eight; static uint8_t *eightBits; static HDC eightDc;

static BOOL call(int f, HDC dc, void *p) {
	POINT *q = p; int m = count(f);
	switch (f) {
	case POLYGON: return Polygon(dc, q, m);
	case POLYLINETO: return PolylineTo(dc, q, m);
	case POLYBEZIER: return PolyBezier(dc, q, m);
	case POLYBEZIERTO: return PolyBezierTo(dc, q, m);
	case POLYDRAW: return PolyDraw(dc, q, (BYTE *)(q + m), m);
	case PLGBLT: return PlgBlt(dc, q, src, 0, 0, W, W, 0, 0, 0);
	case REGION: made = CreatePolygonRgn(q, m, WINDING); return made != 0;
	case DIBCOLORS: return SetDIBColorTable(eightDc, 0, 256, p) == 256;
	case PALETTE: return SetPaletteEntries(made, 0, 256, p) == 256;
	case ANIMATE: return AnimatePalette(made, 0, 256, p);
	case KEEPER: keptAt = q, keptN = m; return TRUE;
	}
	return FALSE;
}
// what shows what the call was given, after the array is gone
static void after(int f, HDC dc) {
	if (f == REGION) { HBRUSH b = CreateSolidBrush(RGB(10, 200, 30)); FillRgn(dc, made, b); GdiFlush(); DeleteObject(b); DeleteObject(made); }
	if (f == DIBCOLORS) BitBlt(dc, 0, 0, W, W, eightDc, 0, 0, SRCCOPY);
	if (f == PALETTE || f == ANIMATE) { PALETTEENTRY e[256]; GetPaletteEntries(made, 0, 256, e); for (int i = 0; i < 256; i++) SetPixel(dc, i % W, i / W, RGB(e[i].peRed, e[i].peGreen, e[i].peBlue)); GdiFlush(); DeleteObject(made); }
	if (f == KEEPER) Polygon(dc, keptAt, keptN);
}

static Pic picture(int dib) {
	Pic p; HDC s = GetDC(0); p.dc = CreateCompatibleDC(s); p.bits = 0;
	BITMAPINFO i = {{sizeof(BITMAPINFOHEADER), W, -W, 1, 32, BI_RGB}};
	p.bm = dib ? CreateDIBSection(s, &i, DIB_RGB_COLORS, (void **)&p.bits, 0, 0) : CreateCompatibleBitmap(s, W, W);
	ReleaseDC(0, s); SelectObject(p.dc, p.bm); PatBlt(p.dc, 0, 0, W, W, WHITENESS); return p;
}

// where: 0 a DIB section, 1 the screen's kind of bitmap, 2 a path, 3 a metafile. spoil: the array is overwritten and made unreadable at once
static BOOL shot(int f, int where, uint32_t seed, int spoil, int calls, uint32_t *out) {
	Pic p = picture(where != 1); HDC dc = p.dc; HDC meta = 0; BOOL ok = TRUE;
	if (where == 3) dc = meta = CreateEnhMetaFileA(0, 0, 0, 0);
	SelectObject(dc, GetStockObject(DC_BRUSH)); SetDCBrushColor(dc, RGB(200, 60, 20)); MoveToEx(dc, 5, 5, 0);
	void *page[64]; size_t len = bytes(f), room = (len + 4095) & ~(size_t)4095;
	if (where == 2) BeginPath(dc);
	for (int c = 0; c < calls; c++) {
		if (f == PALETTE || f == ANIMATE) { static struct { WORD v, n; PALETTEENTRY e[256]; } l; l.v = 0x300, l.n = 256; memset(l.e, 0, sizeof l.e); for (int i = 0; i < 256; i++) l.e[i].peFlags = PC_RESERVED; made = CreatePalette((LOGPALETTE *)&l); }
		page[c] = VirtualAlloc(0, room, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);
		void *at = (char *)page[c] + (room - len) / 8 * 8;
		fill(f, at, seed + c);
		ok &= call(f, dc, at);
		if (spoil) { DWORD o; fill(f, at, seed + 7919 + c); if (f != KEEPER) VirtualProtect(page[c], room, PAGE_NOACCESS, &o); }
		if (f >= REGION) after(f, dc);
	}
	if (where == 2) { EndPath(dc); StrokeAndFillPath(dc); }
	if (where == 3) { HENHMETAFILE h = CloseEnhMetaFile(meta); RECT r = {0, 0, W, W}; PlayEnhMetaFile(p.dc, h, &r); DeleteEnhMetaFile(h); }
	GdiFlush();
	BITMAPINFO i = {{sizeof(BITMAPINFOHEADER), W, -W, 1, 32, BI_RGB}};
	HDC s = GetDC(0); GetDIBits(s, p.bm, 0, W, out, &i, DIB_RGB_COLORS); ReleaseDC(0, s); // (selected still, which a memory DC allows for reading its bits of a DIB)
	if (p.bits) memcpy(out, p.bits, W * W * 4);
	else { HBITMAP none = CreateBitmap(1, 1, 1, 1, 0); SelectObject(p.dc, none); s = GetDC(0); GetDIBits(s, p.bm, 0, W, out, &i, DIB_RGB_COLORS); ReleaseDC(0, s); }
	for (int c = 0; c < calls; c++) VirtualFree(page[c], 0, MEM_RELEASE);
	DeleteDC(p.dc); DeleteObject(p.bm); return ok;
}

int main(void) { setvbuf(stdout, 0, _IONBF, 0);
	static uint32_t a[W * W], b[W * W], w[W * W]; static const char *in[] = {"DIB", "screen's bitmap", "path", "metafile"};
	Pic s = picture(1); src = s.dc; for (int i = 0; i < W * W; i++) s.bits[i] = (uint32_t)draw(1 << 24);
	struct { BITMAPINFOHEADER h; RGBQUAD q[256]; } e = {{sizeof(BITMAPINFOHEADER), W, -W, 1, 8, BI_RGB}}; HDC d = GetDC(0); eightDc = CreateCompatibleDC(d);
	eight = CreateDIBSection(d, (BITMAPINFO *)&e, DIB_RGB_COLORS, (void **)&eightBits, 0, 0); ReleaseDC(0, d); SelectObject(eightDc, eight); for (int i = 0; i < W * W; i++) eightBits[i] = (uint8_t)i;
	GdiSetBatchLimit(1000); int bad = 0;
	for (int f = 0; f < MANY; f++) {
		int same = 0, differ = 0, failed = 0, blank = 0, seen = 0;
		for (int where = 0; where < 4; where++) {
			if (where == 2 && (f == PLGBLT || f >= REGION)) continue;               // no part of a path
			if (where == 3 && (f == REGION || f >= DIBCOLORS)) continue;            // drawn from outside the metafile
			static const int sizes[] = {1, 10, 100, 700};
			for (int k = 0; k < 4; k++) for (int calls = 1; calls <= 12; calls += 11) for (uint32_t seed = 1; seed <= 2; seed++) {
				n = sizes[k]; if (count(f) == 3 && k || count(f) == 256 && k) continue;
				if (n * calls > 1200) continue;
				BOOL x = shot(f, where, seed, 0, calls, a), y = shot(f, where, seed, 1, calls, b); shot(f, where, seed + 7919, 0, calls, w);
				if (!x || !y) { failed++; continue; }
				int white = 1; for (int i = 0; i < W * W; i++) white &= (a[i] & 0xffffff) == 0xffffff; blank += white;
				seen += memcmp(a, w, sizeof a) != 0;                             // other points give another picture, or it says nothing
				if (memcmp(a, b, sizeof a)) differ++; else same++;
			}
		}
		printf("%-20s same %3d  differ %3d  refused %2d  blank %d  tells others apart %d\n", name[f], same, differ, failed, blank, seen); bad += f != KEEPER && differ;
	}
	(void)in; return bad != 0;
}
