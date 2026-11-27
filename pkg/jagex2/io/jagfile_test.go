package io

import "testing"

// TestJagfileReadNameHash pins the entry-name hash of Jagfile.read
// (Jagfile.java:68-73 @01f1608): 61-multiplier over toUpperCase(), wrapped to
// a Java int, compared with the signed g4 word of the index. Java's
// toUpperCase turns 'ß' into "SS", which strings.ToUpper does not.
//
// Expected hashes from RUNNING the Java (JDK 25: the loop, and the unmodified
// Jagfile.read finding an entry stored under each hash;
// tools/javaref/followup/JagHash.java).
func TestJagfileReadNameHash(t *testing.T) {
	for _, tc := range []struct {
		name string
		hash int
	}{
		{"title.dat", -566502255},
		{"index.dat", -1929337337},
		{"logo", 10164477},
		{"straße.dat", -1456955528},
		{"ß", 3162},
		{"été.dat", 62186297},
		{"ÿ.dat", 471315763},
		{"µ", 892},
	} {
		jf := &Jagfile{
			Buffer:           []byte("xyz"),
			FileCount:        2,
			FileHash:         []int{tc.hash ^ 1, tc.hash},
			FileUnpackedSize: []int{1, 2},
			FilePackedSize:   []int{1, 2},
			FileOffset:       []int{0, 1},
			Unpacked:         true,
		}
		if got := string(jf.Read(tc.name, nil)); got != "yz" {
			t.Errorf("Read(%q) = %q; the entry with Java's hash %d was not found", tc.name, got, tc.hash)
		}
	}
}
