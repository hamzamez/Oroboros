// table by hand (../table.oro). FORM: queue, a table made for each message and freed by who adds it up; calls, one table filled again each time.
#include "queue.h"

enum { LEN = 1000 };
static __declspec(noinline) void fill(uint32_t *t, int64_t x) {
	for (int j = 0; j < LEN; j++) t[j] = (uint32_t)(x + j);
}
static __declspec(noinline) int64_t total(const uint32_t *t) {
	int64_t s = 0;
	for (int j = 0; j < LEN; j++) s += t[j];
	return s;
}
static uint32_t *made(int64_t x) {
	uint32_t *t = malloc(LEN * sizeof *t);
	if (!t) abort();
	fill(t, x);
	return t;
}

static int64_t queue(int64_t n) {
	enum { MAIN, ADDER };
	int64_t i = 0, x = 1;
	if (i < n) send(ADDER, MAIN, 0, made(x));
	while (head != tail) {
		msg m = next();
		switch (m.to) {
		case ADDER:
			x = total(m.p) % 1000003;
			free(m.p);
			send(m.from, ADDER, x, 0);
			break;
		case MAIN:
			x = m.x;
			if (++i < n) send(ADDER, MAIN, 0, made(x));
			break;
		}
	}
	return x;
}

static int64_t calls(int64_t n) {
	static uint32_t t[LEN];
	int64_t x = 1;
	for (int64_t i = 0; i < n; i++) {
		fill(t, x);
		x = total(t) % 1000003;
	}
	return x;
}

int main(int argc, char **argv) { return run((form[]){{"queue", queue}, {"calls", calls}, {0}}, argc, argv); }
