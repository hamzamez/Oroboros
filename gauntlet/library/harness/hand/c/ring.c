// ring by hand: a queue in a table whose places come round again (oro/ring.oro).
#include "bench.h"

typedef struct { uint32_t *items; int64_t cap, head, n; } ring;

static void put(ring *q, uint32_t x) {
	int64_t k = q->head + q->n;
	if (k >= q->cap) k -= q->cap;
	q->items[k] = x;
	q->n++;
}
static uint32_t take(ring *q) {
	uint32_t x = q->items[q->head];
	if (++q->head == q->cap) q->head = 0;
	q->n--;
	return x;
}

static void setup(void) {}

static int64_t work(int64_t r) {
	ring q = {room(n * sizeof *q.items), n, 0, 0};
	int64_t s = 1 + r % 1000, a = 0;
	for (int64_t i = 0; i < n; i++) put(&q, (uint32_t)(s = next(s)));
	for (int64_t i = 0; i < 16 * n; i++) {
		int64_t x = take(&q);
		put(&q, (uint32_t)MOD31(x * 5 + i));
		a = MOD31(a + x);
	}
	free(q.items);
	return a;
}
