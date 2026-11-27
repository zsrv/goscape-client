package wordfilter

import "testing"

// TestFirstFragmentIDJavaRef: WordFilter.firstFragmentId (WordFilter.java:
// 1047-1064 @cc3781d) folds up to six characters into an int with `* 38`,
// which passes 2^31 for six characters from the upper end of the alphabet and
// wraps. Expected values from RUNNING the method
// (tools/javaref/followup/BlendRun.java, JDK 25).
func TestFirstFragmentIDJavaRef(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"", 0}, {"a", 1}, {"z", 26}, {"abc", 4409}, {"zzz", 38558}, {"9'9", 54491},
		{"abcd", 223897}, {"zzzz", 1465230}, {"abcde", 10649577}, {"zzzzz", 55678766},
		{"abcdef", 486060585}, {"zzzzzz", 2115793134},
		{"999999", -1284030913}, {"''''''", -2097797503},
		{"a\x00b", 77}, {"ab-", 0}, {"abcdefg", 0},
	} {
		if got := FirstFragmentID([]rune(tc.in)); got != tc.want {
			t.Errorf("FirstFragmentID(%q) = %d, Java %d", tc.in, got, tc.want)
		}
	}
}
