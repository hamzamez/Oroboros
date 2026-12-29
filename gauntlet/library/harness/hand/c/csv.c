// csv by hand, as the library does it: the fields' bytes one after another, where each ends, and up to which field each row goes; written with
// quotes only where they are needed (oro/csv.oro).
#include "bench.h"

typedef struct { uint8_t *bytes; int64_t len, *ends, fields, *rows, count; } table;

static uint8_t *f;
static int64_t w;

static int64_t occurs(const uint8_t *b, int64_t m, uint8_t c) {
	int64_t k = 0;
	for (int64_t i = 0; i < m; i++) k += b[i] == c;
	return k;
}

// whether b is UTF-8 (RFC 3629)
static bool utf8(const uint8_t *b, int64_t m) {
	for (int64_t i = 0; i < m;) {
		uint8_t c = b[i++], lo = 0x80, hi = 0xbf;
		if (c < 0x80) continue;
		int more = c >= 0xc2 && c <= 0xdf ? 1 : c >= 0xe0 && c <= 0xef ? 2 : c >= 0xf0 && c <= 0xf4 ? 3 : 0;
		if (!more) return false;
		if (c == 0xe0) lo = 0xa0;
		if (c == 0xed) hi = 0x9f;
		if (c == 0xf0) lo = 0x90;
		if (c == 0xf4) hi = 0x8f;
		for (; more; more--, lo = 0x80, hi = 0xbf) {
			if (i == m || b[i] < lo || b[i] > hi) return false;
			i++;
		}
	}
	return true;
}

static int64_t *wider(int64_t *t, int64_t size) {
	if (!(t = realloc(t, size * sizeof *t))) { fputs("no memory\n", stderr); exit(2); }
	return t;
}

static bool decode(const uint8_t *b, int64_t m, uint8_t sep, table *t) {
	int64_t p = 0, k = 0, r = 0, most = m / 16 + 16, lines = m / 64 + 16; // nobody counts the fields first: the tables of places grow
	uint8_t *out = room(m);
	int64_t *ends = room(most * sizeof *ends), *rows = room(lines * sizeof *rows);
	*t = (table){out, 0, ends, 0, rows, 0};
	bool more = false;
	for (int64_t i = 0; i < m || more;) {
		if (k == most) ends = wider(ends, most *= 2);
		if (r == lines) rows = wider(rows, lines *= 2);
		if (i < m && b[i] == '"') {
			for (i++;; i++) {
				if (i == m) return false;
				if (b[i] == '"' && (++i == m || b[i] != '"')) break;
				out[p++] = b[i];
			}
		} else {
			while (i < m && b[i] != sep && b[i] != '\n' && b[i] != '\r' && b[i] != '"') out[p++] = b[i++];
		}
		ends[k++] = p;
		more = false;
		if (i == m) rows[r++] = k;
		else if (b[i] == sep) i++, more = true;
		else if (b[i] == '\n') rows[r++] = k, i++;
		else if (b[i] == '\r' && i + 1 < m && b[i + 1] == '\n') rows[r++] = k, i += 2;
		else return false;
	}
	*t = (table){out, p, ends, k, rows, r};
	return utf8(b, m);
}

static uint8_t *encode(const table *t, uint8_t sep, int64_t *len) {
	const uint8_t *b = t->bytes;
	uint8_t *out = room(t->len + occurs(b, t->len, '"') + 3 * t->fields + t->count);
	int64_t k = 0, a = 0, p = 0;
	for (int64_t r = 0; r < t->count; r++) {
		int64_t end = t->rows[r], first = k;
		for (; k < end; k++) {
			int64_t h = t->ends[k], from = p;
			bool asks = end - first == 1 && a == h;
			for (int64_t i = a; i < h; i++) {
				uint8_t c = b[i];
				if (c == sep || c == '\n' || c == '\r' || c == '"') { asks = true; break; }
				out[p++] = c;
			}
			if (asks) {
				p = from;
				out[p++] = '"';
				for (int64_t i = a; i < h; i++) {
					if (b[i] == '"') out[p++] = '"';
					out[p++] = b[i];
				}
				out[p++] = '"';
			}
			a = h;
			if (k + 1 < end) out[p++] = sep;
		}
		out[p++] = '\r', out[p++] = '\n';
	}
	*len = p;
	return out;
}

static void setup(void) {
	const char *row = "000000,word,\"a \"\"b\"\", c\",7,2026-12-27\r\n";
	w = (int64_t)strlen(row);
	f = room(n * w);
	int64_t s = 1;
	for (int64_t i = 0; i < n; i++) {
		memcpy(f + i * w, row, w);
		s = next(s);
		int64_t x = s;
		for (int k = 0; k < 6; k++, x /= 10) f[i * w + k] = (uint8_t)('0' + x % 10);
	}
}

static int64_t work(int64_t r) {
	int64_t at = r % n * w, len;
	f[at] = (uint8_t)('0' + (f[at] + 3) % 10);
	table t;
	if (!decode(f, n * w, ',', &t)) return -1;
	uint8_t *b = encode(&t, ',', &len);
	int64_t a = MOD31(len + 100 * t.count + b[len / 2]);
	free(b), free(t.bytes), free(t.ends), free(t.rows);
	return a;
}
