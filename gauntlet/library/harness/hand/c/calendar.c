// calendar by hand: the days counted from the year 1, in 400, 100, 4 and 1 years, as the library does (oro/calendar.oro).
#include "bench.h"

typedef struct { int year, month, day, weekday, hour, minute, second, ms; } Moment;

static bool leap(int y) { return y % 4 == 0 && (y % 100 != 0 || y % 400 == 0); }
static int length(int y, int m) { return m == 2 ? 28 + leap(y) : m == 4 || m == 6 || m == 9 || m == 11 ? 30 : 31; }
static int least(int a, int b) { return a < b ? a : b; }

static Moment of(int64_t t) {
	int64_t s = t + 719162LL * 86400000;
	int z = (int)(s / 86400000), r = (int)(s % 86400000);
	int a = z / 146097, e = z % 146097, c = least(e / 36524, 3), f = e - 36524 * c, q = f / 1461, g = f % 1461, x = least(g / 365, 3);
	int d = g - 365 * x, l = x == 3 && (q != 24 || c == 3), k = d < 59 + l ? d : d + 2 - l, m = (12 * k + 6) / 367 + 1;
	return (Moment){1 + 400 * a + 100 * c + 4 * q + x, m, k - (367 * m - 362) / 12 + 1, z % 7 + 1, r / 3600000, r / 60000 % 60, r / 1000 % 60, r % 1000};
}

static int weekday(int y, int m, int d) {
	int n = y - 1;
	return (365 * n + n / 4 - n / 100 + n / 400 + (367 * m - 362) / 12 - (m <= 2 ? 0 : 2 - leap(y)) + d - 1) % 7 + 1;
}

static void two(char *b, int n) { b[0] = (char)('0' + n / 10), b[1] = (char)('0' + n % 10); }

static char *text(Moment m) {
	char *b = room(20);
	memcpy(b, "0000-00-00 00:00:00", 20);
	two(b, m.year / 100), two(b + 2, m.year % 100), two(b + 5, m.month), two(b + 8, m.day), two(b + 11, m.hour), two(b + 14, m.minute), two(b + 17, m.second);
	return b;
}

static int number(const char *s, int n) {
	int x = 0;
	for (int i = 0; i < n; i++) {
		if (s[i] < '0' || s[i] > '9') return -1;
		x = x * 10 + s[i] - '0';
	}
	return x;
}

static bool read(const char *s, Moment *q) {
	size_t n = strlen(s);
	if ((n != 10 && n != 19) || s[4] != '-' || s[7] != '-') return false;
	*q = (Moment){number(s, 4), number(s + 5, 2), number(s + 8, 2)};
	if (n == 19) {
		if (s[10] != ' ' || s[13] != ':' || s[16] != ':') return false;
		q->hour = number(s + 11, 2), q->minute = number(s + 14, 2), q->second = number(s + 17, 2);
	}
	if (q->year < 1 || q->month < 1 || q->month > 12 || q->day < 1 || q->day > length(q->year, q->month) || q->hour < 0 || q->hour > 23 || q->minute < 0 || q->minute > 59 || q->second < 0 || q->second > 59) return false;
	q->weekday = weekday(q->year, q->month, q->day);
	return true;
}

static void setup(void) {}

static int64_t work(int64_t r) {
	int64_t s = 1 + r % 1000, a = 0;
	for (int64_t i = 0; i < n; i++) {
		s = next(s);
		Moment m = of(-62135596800000LL + s * 146000 + s % 1000), q;
		char *b = text(m);
		bool ok = read(b, &q);
		free(b);
		if (!ok) return -1;
		a = MOD31(a * 3 + ((q.year * 12 + q.month) * 31 + q.day) * 7 + q.weekday + q.hour + q.minute + q.second + m.ms);
	}
	return a;
}
