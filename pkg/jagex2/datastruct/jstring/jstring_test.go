package jstring

import "testing"

// TestHashCodeMatchesJava pins JString.hashCode (JString.java:50-58
// @2e62978). Expected values were taken by RUNNING the Java method (JDK 25)
// on the same strings.
func TestHashCodeMatchesJava(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"", 0},
		{"a", 33},
		{"miscgraphics", 51683952659336789},
		{"staticons2", 30015903403926966},
		{"combaticons3,7", 52172401711211845},
		{"a long name with spaces 0123456789 _-.", 61938408752179318},
		// Java's toUpperCase expands 'ß' to "SS".
		{"Straße", 2672158075405},
		{"STRASSE", 2672158075405},
		{"ß", 3162},
		// 'ÿ' -> U+0178 and 'µ' -> U+039C leave Latin-1 in both languages.
		{"ÿµé", 1334605},
	}
	for _, c := range cases {
		if got := HashCode(c.in); got != c.want {
			t.Errorf("HashCode(%q) = %d, Java %d", c.in, got, c.want)
		}
	}

	// Every Latin-1 character between two letters, folded the way the
	// reference harness did: h = 17; h = h * 31 + hashCode("x" + c + "y").
	var h int64 = 17
	for c := range rune(256) {
		h = h*31 + HashCode("x"+string(c)+"y")
	}
	if want := int64(2906286312747308032); h != want {
		t.Errorf("Latin-1 sweep = %d, Java %d", h, want)
	}
}
