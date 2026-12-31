// ways by hand: Floyd's three loops, a way that is none left out (oro/ways.oro).
#include "bench.h"

#define FAR 0x7fffffffu

static uint32_t *tail, *head, *cost;
static int64_t m;

static uint32_t *of(void) {
	uint32_t *d = room(n * n * sizeof *d);
	for (int64_t p = 0; p < n * n; p++) d[p] = p % (n + 1) ? FAR : 0;
	for (int64_t e = 0; e < m; e++) {
		uint32_t *p = d + tail[e] * n + head[e];
		if (cost[e] < *p) *p = cost[e];
	}
	return d;
}

static uint32_t *closed(const uint32_t *e) {
	uint32_t *d = room(n * n * sizeof *d);
	memcpy(d, e, n * n * sizeof *d);
	for (int64_t k = 0; k < n; k++)
		for (int64_t i = 0; i < n; i++) {
			uint32_t a = d[i * n + k];
			if (a == FAR) continue;
			for (int64_t j = 0; j < n; j++) {
				uint32_t b = a + d[k * n + j];
				if (b < d[i * n + j]) d[i * n + j] = b;
			}
		}
	return d;
}

static uint32_t *below(int64_t s, int64_t up, int64_t q) {
	uint32_t *t = room(m * sizeof *t);
	for (int64_t e = 0; e < m; e++) t[e] = (uint32_t)(up + (s = next(s)) % q);
	return t;
}

static void setup(void) { m = 5 * n, tail = below(1, 0, n), head = below(2, 0, n), cost = below(3, 1, 1000); }

static int64_t work(int64_t r) {
	cost[r % m] = 1 + (cost[r % m] + 7) % 1000;
	uint32_t *e = of(), *d = closed(e);
	int64_t a = MOD31((int64_t)d[r % (n * n)] + d[r * 7919 % (n * n)]);
	free(e), free(d);
	return a;
}
