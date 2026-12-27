// sort by hand: the library's merge sort, from the bottom up, of two of one rank the first first (oro/sorting.oro).
#include "bench.h"

#define LOW(x) ((x) & 0xfffff)

static uint32_t *t;

static uint32_t *sorted(void) {
	uint32_t *a = room(n * sizeof *a), *b = room(n * sizeof *b);
	memcpy(a, t, n * sizeof *a);
	for (int64_t w = 1; w < n; w *= 2) {
		for (int64_t lo = 0; lo < n; lo += 2 * w) {
			int64_t mid = lo + w < n ? lo + w : n, hi = mid + w < n ? mid + w : n, i = lo, j = mid;
			for (int64_t k = lo; k < hi; k++) b[k] = i < mid && (j == hi || LOW(a[j]) >= LOW(a[i])) ? a[i++] : a[j++];
		}
		uint32_t *c = a; a = b; b = c;
	}
	free(b);
	return a;
}

static void setup(void) { t = numbers(n); }

static int64_t work(int64_t r) {
	t[r % n] = (uint32_t)next(t[r % n]);
	uint32_t *a = sorted();
	int64_t x = MOD31((int64_t)a[0] + 3 * (int64_t)a[n - 1] + 5 * (int64_t)a[n / 2]);
	free(a);
	return x;
}
