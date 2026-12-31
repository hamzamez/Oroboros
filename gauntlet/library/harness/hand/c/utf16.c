// utf16 by hand: a text's bytes made units of 16 bits and the units bytes, and both back (oro/utf16.oro).
#include "bench.h"

static uint8_t *s;
static int64_t len;

static int64_t put(uint8_t *b, uint32_t c) {
	if (c < 0x80) return b[0] = (uint8_t)c, 1;
	if (c < 0x800) return b[0] = (uint8_t)(0xC0 | c >> 6), b[1] = (uint8_t)(0x80 | (c & 63)), 2;
	if (c < 0x10000) return b[0] = (uint8_t)(0xE0 | c >> 12), b[1] = (uint8_t)(0x80 | (c >> 6 & 63)), b[2] = (uint8_t)(0x80 | (c & 63)), 3;
	return b[0] = (uint8_t)(0xF0 | c >> 18), b[1] = (uint8_t)(0x80 | (c >> 12 & 63)), b[2] = (uint8_t)(0x80 | (c >> 6 & 63)), b[3] = (uint8_t)(0x80 | (c & 63)), 4;
}

static uint16_t *encode(const uint8_t *b, int64_t m, int64_t *many) {
	uint16_t *u = room(m * sizeof *u);
	int64_t p = 0;
	for (int64_t i = 0; i < m;) {
		uint32_t x = b[i];
		if (x < 0x80) u[p++] = (uint16_t)x, i++;
		else if (x >= 0xF0) {
			uint32_t c = ((x & 7) << 18 | (b[i + 1] & 63) << 12 | (b[i + 2] & 63) << 6 | (b[i + 3] & 63)) - 0x10000;
			u[p++] = (uint16_t)(0xD800 + (c >> 10)), u[p++] = (uint16_t)(0xDC00 + (c & 1023)), i += 4;
		} else if (x >= 0xE0) u[p++] = (uint16_t)((x & 15) << 12 | (b[i + 1] & 63) << 6 | (b[i + 2] & 63)), i += 3;
		else u[p++] = (uint16_t)((x & 31) << 6 | (b[i + 1] & 63)), i += 2;
	}
	*many = p;
	return u;
}

// 0 where a surrogate stands alone
static uint8_t *decode(const uint16_t *u, int64_t m, int64_t *many) {
	uint8_t *b = room(3 * m);
	int64_t p = 0;
	for (int64_t i = 0; i < m; i++) {
		uint32_t c = u[i];
		if (c >= 0xD800 && c <= 0xDFFF) {
			if (c > 0xDBFF || i + 1 >= m || u[i + 1] >> 10 != 0x37) return free(b), (uint8_t *)0;
			c = 0x10000 + ((c - 0xD800) << 10) + u[++i] - 0xDC00;
		}
		p += put(b + p, c);
	}
	*many = p;
	return b;
}

static void setup(void) {
	uint32_t *x = numbers(n);
	s = room(4 * n);
	for (int64_t i = 0; i < n; i++) {
		static const uint32_t from[8] = {0, 0, 0, 0, 0, 0x100, 0x3000, 0x1F600};
		len += put(s + len, from[x[i] % 8] + x[i] / 1024 % 128);
	}
	free(x);
}

static int64_t work(int64_t r) {
	int64_t m, c;
	uint16_t *u = encode(s, len, &m), *v = room(2 * m);
	uint8_t *b = room(2 * m);
	for (int64_t i = 0; i < m; i++) b[2 * i] = (uint8_t)u[i], b[2 * i + 1] = (uint8_t)(u[i] >> 8);
	for (int64_t i = 0; i < m; i++) v[i] = (uint16_t)(b[2 * i] | b[2 * i + 1] << 8);
	uint8_t *t = decode(v, m, &c);
	int64_t a = t ? MOD31(m * 7 + b[r % (2 * m)] * 1000 + c + t[r % c]) : -1;
	free(u), free(v), free(b), free(t);
	return a;
}
