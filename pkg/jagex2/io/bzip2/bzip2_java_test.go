package bzip2

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The streams in testdata were made with Python's bz2.compress(data, 1) and
// stripped of the 4-byte "BZh1" magic, which is the form the cache stores.
// Each was decompressed by the reference BZip2 class (jagex2/io/BZip2.java
// @cc3781d, compiled unmodified, RUN under JDK 25): the return value and the
// SHA-256 of its output are the expected values below.
//
//   - noise: 1500 pseudo-random bytes — a full 256-symbol alphabet, so the
//     MTF decode takes its general (list-of-lists) path.
//   - runs: runs of 1..1000 equal bytes, straddling the 4+255 run-length cap.
//   - multiblock: 250000 bytes, three 100k blocks.
//
// The same class and the Go port were also run over every bzip2 stream in
// the 225 cache (the eight archives and their entries, every map and every
// midi file): identical output.
func TestRead_MatchesJava(t *testing.T) {
	lcg := func(n int, seed int32) []byte {
		b := make([]byte, n)
		x := seed
		for i := range b {
			x = x*1103515245 + 12345
			b[i] = byte(x >> 16)
		}
		return b
	}
	var runs []byte
	for i, n := range []int{1, 2, 3, 4, 5, 255, 256, 258, 259, 260, 263, 264, 1000, 4, 4, 3} {
		runs = append(runs, bytes.Repeat([]byte{byte(65 + i%7)}, n)...)
	}
	var multi []byte
	for i := 0; len(multi) < 250000; i++ {
		multi = fmt.Appendf(multi, "line %d of the multi-block fixture; ", i%977)
	}
	multi = multi[:250000]

	cases := []struct {
		file    string
		plain   []byte
		javaN   int
		javaSHA string
	}{
		{"noise.bin", lcg(1500, 7), 1500, "3cf741c2ecb25c5ad7af6952f80a7c46185e77d53d00772b9a92721942debc60"},
		{"runs.bin", runs, 2841, "89382d882b4401d0a83d90e57ef83da0ce16f747a88c66bdc9a2852fa4b65d29"},
		{"multiblock.bin", multi, 250000, "62988e8e138d471633270b5b04b8744936164548f5181d526647e0274468900c"},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			stream, err := os.ReadFile(filepath.Join("testdata", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			out := make([]byte, len(tc.plain))
			n := Read(out, len(out), stream, len(stream), 0)
			if n != tc.javaN {
				t.Errorf("Read returned %d, Java returned %d", n, tc.javaN)
			}
			sum := sha256.Sum256(out)
			if got := hex.EncodeToString(sum[:]); got != tc.javaSHA {
				t.Errorf("output SHA-256 %s, Java produced %s", got, tc.javaSHA)
			}
			if !bytes.Equal(out, tc.plain) {
				t.Error("output differs from the data that was compressed")
			}
		})
	}
}
