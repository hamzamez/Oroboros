// heap by hand: the binary heap of Williams in one table, places ordered by a key elsewhere (oro/heap.oro).
#include "bench.h"

static uint32_t *key;

typedef struct { uint32_t *h; int64_t n; } heap;

static void push(heap *q, uint32_t x) {
	uint32_t *h = q->h;
	h[q->n] = x;
	for (int64_t i = q->n++; i > 0;) {
		int64_t p = (i - 1) / 2;
		if (key[h[i]] >= key[h[p]]) break;
		uint32_t y = h[i]; h[i] = h[p]; h[p] = y;
		i = p;
	}
}

static uint32_t pop(heap *q) {
	uint32_t *h = q->h, x = h[0];
	int64_t m = --q->n;
	h[0] = h[m];
	for (int64_t i = 0; 2 * i + 1 < m;) {
		int64_t j = 2 * i + 1;
		if (j + 1 < m && key[h[j + 1]] < key[h[j]]) j++;
		if (key[h[j]] >= key[h[i]]) break;
		uint32_t y = h[i]; h[i] = h[j]; h[j] = y;
		i = j;
	}
	return x;
}

static void setup(void) { key = numbers(n); }

static int64_t work(int64_t r) {
	key[r % n] = (uint32_t)next(key[r % n]);
	heap q = {room(n * sizeof *q.h), 0};
	for (int64_t i = 0; i < n; i++) push(&q, (uint32_t)i);
	int64_t a = 0;
	for (int64_t i = 0; i < n; i++) a = MOD31(a * 3 + pop(&q));
	free(q.h);
	return a;
}
