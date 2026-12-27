// matrix by hand: rows one after another in one table, the product by i, k, j (oro/matrix.oro).
#include "bench.h"

enum { P = 1000003 };

static uint32_t *t;

static uint32_t *times(const uint32_t *a, const uint32_t *b) {
	uint32_t *c = zeros(n * n, sizeof *c);
	for (int64_t i = 0; i < n; i++)
		for (int64_t k = 0; k < n; k++) {
			uint64_t x = a[i * n + k];
			const uint32_t *bk = b + k * n;
			uint32_t *ci = c + i * n;
			for (int64_t j = 0; j < n; j++) ci[j] = (uint32_t)((ci[j] + x * bk[j]) % P);
		}
	return c;
}

static void setup(void) {
	t = numbers(n * n);
	for (int64_t i = 0; i < n * n; i++) t[i] %= P;
}

static int64_t work(int64_t r) {
	t[r % n] = (uint32_t)(next(t[r % n] + 1) % P);
	uint32_t *a = room(n * n * sizeof *a), *b = room(n * n * sizeof *b);
	memcpy(a, t, n * n * sizeof *a);
	for (int64_t i = 0; i < n; i++)
		for (int64_t j = 0; j < n; j++) b[i * n + j] = t[j * n + i];
	uint32_t *c = times(a, b);
	int64_t x = 0;
	for (int64_t k = 0; k < n * n; k++) x = MOD31(x * 3 + c[k]);
	free(a), free(b), free(c);
	return x;
}
