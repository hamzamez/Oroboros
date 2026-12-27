// The grammar of oro/parsing.oro as lib/grammar.oro's combinators make it, read off the program they compile to: the machine by hand runs the same instructions.
// Each is INS(what, a byte or a rule, a class, how far); START(r, where rule r begins); CLASS(c, which bytes are in it, 64 bits at a time).
INS(call, 0, 0, 0) // 0
INS(end, 0, 0, 0) // 1
INS(fail, 0, 0, 0) // 2
INS(call, 1, 0, 0) // 3
INS(call, 2, 0, 0) // 4
INS(call, 1, 0, 0) // 5
INS(ret, 0, 0, 0) // 6
INS(span, 0, 0, 0) // 7
INS(ret, 0, 0, 0) // 8
INS(open, 2, 0, 0) // 9
INS(choice, 0, 0, 4) // 10
INS(call, 1, 0, 0) // 11
INS(call, 3, 0, 0) // 12
INS(commit, 0, 0, 33) // 13
INS(choice, 0, 0, 4) // 14
INS(call, 1, 0, 0) // 15
INS(call, 5, 0, 0) // 16
INS(commit, 0, 0, 29) // 17
INS(choice, 0, 0, 4) // 18
INS(call, 1, 0, 0) // 19
INS(call, 6, 0, 0) // 20
INS(commit, 0, 0, 25) // 21
INS(choice, 0, 0, 4) // 22
INS(call, 1, 0, 0) // 23
INS(call, 9, 0, 0) // 24
INS(commit, 0, 0, 21) // 25
INS(choice, 0, 0, 7) // 26
INS(call, 1, 0, 0) // 27
INS(byte, 116, 0, 0) // 28
INS(next, 114, 0, 0) // 29
INS(next, 117, 0, 0) // 30
INS(next, 101, 0, 0) // 31
INS(commit, 0, 0, 14) // 32
INS(choice, 0, 0, 8) // 33
INS(call, 1, 0, 0) // 34
INS(byte, 102, 0, 0) // 35
INS(next, 97, 0, 0) // 36
INS(next, 108, 0, 0) // 37
INS(next, 115, 0, 0) // 38
INS(next, 101, 0, 0) // 39
INS(commit, 0, 0, 6) // 40
INS(call, 1, 0, 0) // 41
INS(byte, 110, 0, 0) // 42
INS(next, 117, 0, 0) // 43
INS(next, 108, 0, 0) // 44
INS(next, 108, 0, 0) // 45
INS(close, 2, 0, 0) // 46
INS(ret, 0, 0, 0) // 47
INS(open, 3, 0, 0) // 48
INS(call, 1, 0, 0) // 49
INS(byte, 123, 0, 0) // 50
INS(choice, 0, 0, 10) // 51
INS(call, 1, 0, 0) // 52
INS(call, 4, 0, 0) // 53
INS(choice, 0, 0, 6) // 54
INS(call, 1, 0, 0) // 55
INS(byte, 44, 0, 0) // 56
INS(call, 1, 0, 0) // 57
INS(call, 4, 0, 0) // 58
INS(commit, 0, 0, -5) // 59
INS(commit, 0, 0, 1) // 60
INS(call, 1, 0, 0) // 61
INS(byte, 125, 0, 0) // 62
INS(close, 3, 0, 0) // 63
INS(ret, 0, 0, 0) // 64
INS(open, 4, 0, 0) // 65
INS(call, 1, 0, 0) // 66
INS(call, 6, 0, 0) // 67
INS(call, 1, 0, 0) // 68
INS(byte, 58, 0, 0) // 69
INS(call, 1, 0, 0) // 70
INS(call, 2, 0, 0) // 71
INS(close, 4, 0, 0) // 72
INS(ret, 0, 0, 0) // 73
INS(open, 5, 0, 0) // 74
INS(call, 1, 0, 0) // 75
INS(byte, 91, 0, 0) // 76
INS(choice, 0, 0, 10) // 77
INS(call, 1, 0, 0) // 78
INS(call, 2, 0, 0) // 79
INS(choice, 0, 0, 6) // 80
INS(call, 1, 0, 0) // 81
INS(byte, 44, 0, 0) // 82
INS(call, 1, 0, 0) // 83
INS(call, 2, 0, 0) // 84
INS(commit, 0, 0, -5) // 85
INS(commit, 0, 0, 1) // 86
INS(call, 1, 0, 0) // 87
INS(byte, 93, 0, 0) // 88
INS(close, 5, 0, 0) // 89
INS(ret, 0, 0, 0) // 90
INS(open, 6, 0, 0) // 91
INS(byte, 34, 0, 0) // 92
INS(span, 0, 1, 0) // 93
INS(choice, 0, 0, 4) // 94
INS(call, 7, 0, 0) // 95
INS(span, 0, 1, 0) // 96
INS(commit, 0, 0, -3) // 97
INS(byte, 34, 0, 0) // 98
INS(close, 6, 0, 0) // 99
INS(ret, 0, 0, 0) // 100
INS(open, 7, 0, 0) // 101
INS(byte, 92, 0, 0) // 102
INS(choice, 0, 0, 3) // 103
INS(set, 0, 2, 0) // 104
INS(commit, 0, 0, 6) // 105
INS(byte, 117, 0, 0) // 106
INS(call, 8, 0, 0) // 107
INS(call, 8, 0, 0) // 108
INS(call, 8, 0, 0) // 109
INS(call, 8, 0, 0) // 110
INS(close, 7, 0, 0) // 111
INS(ret, 0, 0, 0) // 112
INS(open, 8, 0, 0) // 113
INS(set, 0, 3, 0) // 114
INS(close, 8, 0, 0) // 115
INS(ret, 0, 0, 0) // 116
INS(open, 9, 0, 0) // 117
INS(choice, 0, 0, 3) // 118
INS(byte, 45, 0, 0) // 119
INS(commit, 0, 0, 1) // 120
INS(choice, 0, 0, 3) // 121
INS(byte, 48, 0, 0) // 122
INS(commit, 0, 0, 3) // 123
INS(set, 0, 4, 0) // 124
INS(span, 0, 5, 0) // 125
INS(choice, 0, 0, 7) // 126
INS(byte, 46, 0, 0) // 127
INS(set, 0, 5, 0) // 128
INS(choice, 0, 0, 3) // 129
INS(set, 0, 5, 0) // 130
INS(commit, 0, 0, -2) // 131
INS(commit, 0, 0, 1) // 132
INS(choice, 0, 0, 10) // 133
INS(set, 0, 6, 0) // 134
INS(choice, 0, 0, 3) // 135
INS(set, 0, 7, 0) // 136
INS(commit, 0, 0, 1) // 137
INS(set, 0, 5, 0) // 138
INS(choice, 0, 0, 3) // 139
INS(set, 0, 5, 0) // 140
INS(commit, 0, 0, -2) // 141
INS(commit, 0, 0, 1) // 142
INS(close, 9, 0, 0) // 143
INS(ret, 0, 0, 0) // 144
START(0, 3)
START(1, 7)
START(2, 9)
START(3, 48)
START(4, 65)
START(5, 74)
START(6, 91)
START(7, 101)
START(8, 113)
START(9, 117)
CLASS(0, 0x100002600u, 0x0u, 0x0u, 0x0u)
CLASS(1, 0xfffffffb00000000u, 0xffffffffefffffffu, 0xffffffffffffffffu, 0xffffffffffffffffu)
CLASS(2, 0x800400000000u, 0x14404410000000u, 0x0u, 0x0u)
CLASS(3, 0x3ff000000000000u, 0x7e0000007eu, 0x0u, 0x0u)
CLASS(4, 0x3fe000000000000u, 0x0u, 0x0u, 0x0u)
CLASS(5, 0x3ff000000000000u, 0x0u, 0x0u, 0x0u)
CLASS(6, 0x0u, 0x2000000020u, 0x0u, 0x0u)
CLASS(7, 0x280000000000u, 0x0u, 0x0u, 0x0u)
