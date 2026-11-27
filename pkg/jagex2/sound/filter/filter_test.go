package filter

import "testing"

// TestCalculateCoeffsMatchesJava pins Filter.calculateCoeffs (Filter.java:54-89
// @32f3062) to the reference's single-precision arithmetic. Expected values
// were taken by RUNNING jagex2.sound.Filter (JDK 25) with the same fields
// and scale. Each row was picked because a build that fuses `x*y + z` into
// one FMA instruction (arm64; amd64 with GOAMD64=v3) gets at least one
// coefficient wrong by one when the float32 conversions in filter.go are
// removed; on builds without FMA the rows pass either way.
func TestCalculateCoeffsMatchesJava(t *testing.T) {
	// Field layout: [channel][endpoint][pair].
	cases := []struct {
		pairs       [2]int
		unities     [2]int
		frequencies [2][2][4]int
		ranges      [2][2][4]int
		scale       int // calculateCoeffs is called with (float) scale / 65536.0F
		n           [2]int
		reduce      int32
		coeff       [2][8]int32
	}{
		{
			pairs: [2]int{4, 2}, unities: [2]int{696, 1381},
			frequencies: [2][2][4]int{{{40764, 46154, 8466, 65306}, {30690, 48978, 36990, 20495}}, {{14287, 44652, 60546, 56938}, {28797, 9750, 59593, 17993}}},
			ranges:      [2][2][4]int{{{3888, 1185, 1104, 4902}, {6285, 7788, 4837, 5694}}, {{5581, 1572, 2071, 4526}, {6728, 6689, 5644, 696}}},
			scale:       12114, n: [2]int{8, 4}, reduce: 49086,
			coeff: [2][8]int32{{-130157, 165037, -130713, 69444, -24674, 5603, -732, 41}, {-129186, 93229, -29261, 3414, 0, 0, 0, 0}},
		},
		{
			pairs: [2]int{2, 1}, unities: [2]int{15253, 19323},
			frequencies: [2][2][4]int{{{9709, 40305, 10074, 50950}, {1073, 25692, 62886, 1637}}, {{6850, 7242, 31203, 3821}, {53729, 22733, 32988, 14727}}},
			ranges:      [2][2][4]int{{{2400, 5385, 4858, 7460}, {487, 2011, 7832, 1315}}, {{6029, 6500, 5893, 3504}, {7862, 4225, 611, 7982}}},
			scale:       29954, n: [2]int{4, 2}, reduce: 160,
			coeff: [2][8]int32{{-230, 120, -26, 2, 0, 0, 0, 0}, {-91365, 32176, 0, 0, 0, 0, 0, 0}},
		},
		{
			pairs: [2]int{4, 4}, unities: [2]int{9360, 10388},
			frequencies: [2][2][4]int{{{40457, 26796, 55501, 41988}, {36538, 47807, 54124, 19088}}, {{52232, 38248, 2764, 1695}, {29689, 12554, 55854, 32526}}},
			ranges:      [2][2][4]int{{{7806, 6261, 6963, 6228}, {3947, 5883, 3341, 6020}}, {{1620, 4112, 5745, 2451}, {5005, 7512, 5354, 6702}}},
			scale:       35900, n: [2]int{8, 8}, reduce: 2005,
			coeff: [2][8]int32{{-8988, 18041, -21334, 16363, -8377, 2801, -558, 50}, {-297720, 591728, -672175, 477437, -217205, 61836, -10077, 720}},
		},
		{
			pairs: [2]int{3, 4}, unities: [2]int{8918, 15751},
			frequencies: [2][2][4]int{{{62696, 30018, 23967, 1525}, {4870, 51426, 36191, 55781}}, {{2931, 15467, 63750, 17345}, {60808, 16770, 5457, 35406}}},
			ranges:      [2][2][4]int{{{6103, 1794, 6845, 1541}, {7280, 7136, 2346, 1700}}, {{6771, 283, 4922, 6097}, {1944, 7030, 4839, 7443}}},
			scale:       28341, n: [2]int{6, 8}, reduce: 1011,
			coeff: [2][8]int32{{-3518, 5131, -4013, 1775, -421, 41, 0, 0}, {-293025, 572678, -638924, 445029, -198131, 55048, -8724, 603}},
		},
		{
			pairs: [2]int{4, 4}, unities: [2]int{16829, 16596},
			frequencies: [2][2][4]int{{{25899, 49397, 47622, 26668}, {36649, 29715, 4409, 202}}, {{61250, 12044, 65399, 20885}, {35089, 24207, 16970, 51980}}},
			ranges:      [2][2][4]int{{{6726, 1693, 7484, 4321}, {1915, 5677, 6578, 2797}}, {{3069, 5578, 5508, 3634}, {1569, 5840, 6696, 2098}}},
			scale:       25672, n: [2]int{8, 8}, reduce: 183,
			coeff: [2][8]int32{{-794, 1506, -1628, 1099, -474, 128, -19, 1}, {-247485, 412998, -397693, 241888, -95429, 23973, -3530, 234}},
		},
		{
			pairs: [2]int{2, 4}, unities: [2]int{16478, 13997},
			frequencies: [2][2][4]int{{{36718, 42870, 47665, 17548}, {46830, 13746, 36130, 62356}}, {{16580, 41939, 57173, 16229}, {33602, 28433, 46848, 52845}}},
			ranges:      [2][2][4]int{{{7133, 2363, 2244, 5862}, {5338, 6347, 3129, 3195}}, {{3939, 6664, 6984, 5478}, {2937, 6756, 4465, 5557}}},
			scale:       947, n: [2]int{4, 8}, reduce: 203,
			coeff: [2][8]int32{{-415, 312, -101, 12, 0, 0, 0, 0}, {-268891, 507600, -583269, 448591, -235100, 80793, -16352, 1469}},
		},
		{
			pairs: [2]int{2, 4}, unities: [2]int{4654, 14270},
			frequencies: [2][2][4]int{{{45108, 18631, 14240, 25797}, {33066, 49694, 41367, 48231}}, {{49240, 32296, 3797, 40538}, {110, 5490, 36407, 9720}}},
			ranges:      [2][2][4]int{{{4871, 5695, 5820, 239}, {3079, 2581, 4858, 3128}}, {{1312, 3179, 700, 4102}, {4830, 4959, 4960, 3771}}},
			scale:       59968, n: [2]int{4, 8}, reduce: 580,
			coeff: [2][8]int32{{-896, 541, -151, 16, 0, 0, 0, 0}, {-282173, 531814, -573043, 386102, -166568, 44930, -6928, 467}},
		},
		{
			pairs: [2]int{4, 2}, unities: [2]int{13288, 4714},
			frequencies: [2][2][4]int{{{4400, 33688, 53729, 30633}, {39022, 43859, 59044, 18296}}, {{36859, 59803, 19564, 41499}, {62594, 50625, 64367, 56827}}},
			ranges:      [2][2][4]int{{{5340, 4596, 6082, 7981}, {2654, 5476, 1191, 2812}}, {{143, 5950, 1398, 4961}, {6880, 5550, 1472, 6319}}},
			scale:       28909, n: [2]int{8, 4}, reduce: 2322,
			coeff: [2][8]int32{{-9077, 15806, -16197, 10812, -4864, 1445, -258, 21}, {-89161, 68490, -26594, 4727, 0, 0, 0, 0}},
		},
	}
	for i, c := range cases {
		f := NewFilter()
		f.Pairs = c.pairs
		f.Unities = c.unities
		f.Frequencies = c.frequencies
		f.Ranges = c.ranges
		Coeff = [2][8]float32{}
		CoeffInt = [2][8]int32{}
		scale := float32(c.scale) / 65536.0
		n := [2]int{f.CalculateCoeffs(0, scale), f.CalculateCoeffs(1, scale)}
		if n != c.n {
			t.Errorf("case %d: coefficient counts = %v, Java %v", i, n, c.n)
		}
		if ReduceCoeffInt != c.reduce {
			t.Errorf("case %d: ReduceCoeffInt = %d, Java %d", i, ReduceCoeffInt, c.reduce)
		}
		if CoeffInt != c.coeff {
			t.Errorf("case %d: CoeffInt =\n %v, Java\n %v", i, CoeffInt, c.coeff)
		}
	}
}
