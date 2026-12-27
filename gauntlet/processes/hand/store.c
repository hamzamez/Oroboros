// store by hand (../store.oro), a hundred that ask. FORM: queue, their records and the store's steps on one thread's queue; calls, the store asked by a hundred in turn.
#include "queue.h"

// a map of keys above -1, open addressing in 2^17 places, less than half of them ever full
enum { BITS = 17, PLACES = 1 << BITS };
typedef struct { uint32_t key1, count; } place; // the key and one; 0 is an empty place
static place places[PLACES];
static __declspec(noinline) int64_t count(uint32_t key) {
	uint32_t i = (key * 2654435769u) >> (32 - BITS);
	while (places[i].key1 != key + 1) {
		if (!places[i].key1) {
			places[i].key1 = key + 1;
			break;
		}
		i = (i + 1) & (PLACES - 1);
	}
	return places[i].count = (places[i].count + 1) % 1000003;
}

typedef struct { int64_t left, r, sum; } client;
static uint32_t drawn(client *c) {
	c->r = c->r * 48271 % 2147483647;
	return (uint32_t)(c->r % 50000 * 40009);
}

static int64_t queue(int64_t n) {
	enum { STORE = 100 };
	static client cs[100];
	int64_t sum = 0;
	for (uint32_t c = 0; c < 100; c++) {
		cs[c] = (client){n / 100, c + 1, 0};
		if (cs[c].left) send(STORE, c, drawn(&cs[c]), 0);
	}
	while (head != tail) {
		msg m = next();
		if (m.to == STORE) send(m.from, STORE, count((uint32_t)m.x), 0);
		else {
			client *c = &cs[m.to];
			c->sum = (c->sum + m.x) % 1000003;
			if (--c->left) send(STORE, m.to, drawn(c), 0);
			else sum = (sum + c->sum) % 1000003;
		}
	}
	return sum;
}

static int64_t calls(int64_t n) {
	static client cs[100];
	int64_t sum = 0;
	for (int c = 0; c < 100; c++) cs[c].r = c + 1;
	for (int64_t i = 0; i < n / 100; i++)
		for (int c = 0; c < 100; c++) sum = (sum + count(drawn(&cs[c]))) % 1000003;
	return sum;
}

int main(int argc, char **argv) { return run((form[]){{"queue", queue}, {"calls", calls}, {0}}, argc, argv); }
