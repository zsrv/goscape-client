package client

import (
	"slices"
	"testing"
)

// TestTitleScreenLoopKeysCountChars drives the login-form key loop of
// TitleScreenLoop (Java: titleScreenLoop, Client.java:2342-2375 @2e62978)
// with the one non-ASCII character CHARSET admits, '£' (U+00A3). Java's
// loginUser/loginPass are UTF-16 strings: length(), the backspace
// substring(0, length()-1) and the 12/20 caps all count chars. The Go
// strings are UTF-8, where '£' is two bytes, so byte-wise len()/slicing
// would leave half a '£' behind on backspace and apply the caps early.
//
// Expected values were produced by RUNNING the Java loop body, lifted
// verbatim from the rev-254 source into a small harness, under JDK 25 (code points of the two
// fields after the key sequence).
func TestTitleScreenLoopKeysCountChars(t *testing.T) {
	rep := func(k, n int, tail ...int) []int {
		return append(slices.Repeat([]int{k}, n), tail...)
	}
	tests := []struct {
		name     string
		keys     []int
		wantUser []rune
		wantPass []rune
		wantSel  int
	}{
		{"pound then backspace", []int{163, 8}, []rune{}, []rune{}, 0},
		{"a pound b backspace", []int{'a', 163, 'b', 8}, []rune{97, 163}, []rune{}, 0},
		{"a pound backspace", []int{'a', 163, 8}, []rune{97}, []rune{}, 0},
		{"user cap 12 pounds", rep(163, 12, 'x'), slices.Repeat([]rune{163}, 12), []rune{}, 0},
		{"user cap 11 a + pound + z", rep('a', 11, 163, 'z'), append(slices.Repeat([]rune{97}, 11), 163), []rune{}, 0},
		{"pass cap 19 p + pound + q", append([]int{9}, rep('p', 19, 163, 'q')...), []rune{}, append(slices.Repeat([]rune{112}, 19), 163), 1},
		{"pass pound pound backspace", []int{9, 'p', 163, 163, 8}, []rune{}, []rune{112, 163}, 1},
		{"CHAR_UNDEFINED is ignored", []int{'a', 65535, 'b'}, []rune{97, 98}, []rune{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewClient()
			c.TitleScreenState = 2
			for _, k := range tt.keys {
				c.KeyQueue[c.KeyQueueWritePos] = k
				c.KeyQueueWritePos = (c.KeyQueueWritePos + 1) & 0x7F
			}
			c.TitleScreenLoop()
			if got := []rune(c.Username); !slices.Equal(got, tt.wantUser) {
				t.Errorf("Username = %v (%q), want %v", got, c.Username, tt.wantUser)
			}
			if got := []rune(c.Password); !slices.Equal(got, tt.wantPass) {
				t.Errorf("Password = %v (%q), want %v", got, c.Password, tt.wantPass)
			}
			if c.TitleLoginField != tt.wantSel {
				t.Errorf("TitleLoginField = %d, want %d", c.TitleLoginField, tt.wantSel)
			}
		})
	}
}
