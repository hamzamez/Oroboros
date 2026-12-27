// union by hand: links to a thing no greater, the way halved at each find (oro/union.oro).
#include "bench.h"

static uint32_t *a, *b;

static uint32_t find(uint32_t *p, uint32_t x) {
	for (;;) {
		uint32_t y = p[x], z = p[y];
		if (z == y) return y;
		p[x] = z;
		x = z;
	}
}
static bool join(uint32_t *p, uint32_t x, uint32_t y) {
	uint32_t u = find(p, x), v = find(p, y);
	if (u < v) p[v] = u;
	else if (v < u) p[u] = v;
	else return false;
	return true;
}

static void setup(void) {
	a = room(2 * n * sizeof *a);
	b = room(2 * n * sizeof *b);
	int64_t s = 1;
	for (int64_t i = 0; i < 2 * n; i++) {
		int64_t x = next(s);
		s = next(x);
		a[i] = (uint32_t)(x % n);
		b[i] = (uint32_t)(s % n);
	}
}

static int64_t work(int64_t r) {
	a[r % n] = (uint32_t)(next(a[r % n] + 1) % n);
	uint32_t *net = room(n * sizeof *net);
	for (int64_t i = 0; i < n; i++) net[i] = (uint32_t)i;
	int64_t c = 0;
	for (int64_t i = 0; i < 2 * n; i++) c += join(net, a[i], b[i]);
	for (int64_t i = 0; i < n; i++) c = MOD31(c * 3 + find(net, (uint32_t)i));
	free(net);
	return c;
}
