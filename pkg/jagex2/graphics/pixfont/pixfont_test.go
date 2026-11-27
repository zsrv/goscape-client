package pixfont

import (
	"math/rand"
	"testing"
)

// TestStringWidthLatin1 exercises the rune-iteration fix in StringWidth: a
// string containing '£' (UTF-8 0xC2 0xA3) must hit the '£' glyph slot once,
// not "two unrelated bytes". With a synthetic DrawWidth table where each
// table index returns its own ordinal, we can verify the per-character width
// sum matches the rune-by-rune expectation rather than the byte-by-byte one.
//
// The bug this guards against: byte-indexing `str[i]` against CHAR_LOOKUP
// would see UTF-8 continuation bytes (0xC2, 0xA3) instead of the codepoint
// 0xA3, producing two distinct lookups summed together — and would also
// PANIC if the underlying CHAR_LOOKUP/DrawWidth arrays were not sized 256.
func TestStringWidthLatin1(t *testing.T) {
	// Save and restore the package-level CHAR_LOOKUP so we can install a
	// deterministic table for the test.
	saved := make([]int, 256)
	copy(saved, CHAR_LOOKUP)
	t.Cleanup(func() { copy(CHAR_LOOKUP, saved) })
	for i := range CHAR_LOOKUP {
		CHAR_LOOKUP[i] = i // identity, just so it stays in range
	}

	p := &PixFont{
		DrawWidth: make([]int, 256),
	}
	// Every codepoint claims width = codepoint value. So a string's total
	// width equals the sum of its codepoints.
	for i := range p.DrawWidth {
		p.DrawWidth[i] = i
	}

	cases := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"ascii", "ab", int('a') + int('b')},
		// "£" is codepoint 0xA3 (163). Byte-indexing UTF-8 would give
		// DrawWidth[0xC2] + DrawWidth[0xA3] = 0xC2 + 0xA3 = 0x165 instead
		// of the correct 0xA3.
		{"pound-only", "£", 0xA3},
		{"mixed", "5gp £", int('5') + int('g') + int('p') + int(' ') + 0xA3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := p.StringWidth(tc.in)
			if got != tc.want {
				t.Fatalf("StringWidth(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

// TestStringWidthTagSkip confirms the `@xxx@` tag skip still works after the
// rune conversion — five runes ('@' + 3 tag chars + '@') must be consumed
// without contributing width, regardless of whether the tag interior is
// ASCII.
func TestStringWidthTagSkip(t *testing.T) {
	saved := make([]int, 256)
	copy(saved, CHAR_LOOKUP)
	t.Cleanup(func() { copy(CHAR_LOOKUP, saved) })
	for i := range CHAR_LOOKUP {
		CHAR_LOOKUP[i] = i
	}

	p := &PixFont{DrawWidth: make([]int, 256)}
	for i := range p.DrawWidth {
		p.DrawWidth[i] = 1 // every char contributes 1
	}

	// "@red@ab" → tag (5 runes, contributes 0) + "ab" (2 runes, contributes 2).
	if got := p.StringWidth("@red@ab"); got != 2 {
		t.Fatalf("@red@ab width = %d, want 2", got)
	}
	// Bare "@" (no closing) — counts as a normal char (width 1).
	if got := p.StringWidth("@"); got != 1 {
		t.Fatalf("@ width = %d, want 1", got)
	}
}

func TestRandReseedMatchesFreshSource(t *testing.T) {
	// The DrawStringTooltip optimization reseeds a reused *rand.Rand instead of
	// allocating a new source each call. This pins the stdlib guarantee that
	// makes that behavior-preserving: Seed(seed) yields the same stream as
	// New(NewSource(seed)).
	const seed = int64(0x5eed)
	fresh := rand.New(rand.NewSource(seed))
	reused := rand.New(rand.NewSource(1))
	reused.Seed(seed)
	for i := range 10 {
		if a, b := fresh.Int(), reused.Int(); a != b {
			t.Fatalf("draw %d: fresh=%d reused=%d (reseed diverges from fresh source)", i, a, b)
		}
	}
}

// TestDrawMaskAlphaWrapsLikeJavaInt pins the alpha blend of
// plotLetterTransInner (PixFont.java:392, 405 @01f1608): both the colour term
// and the per-pixel sum are Java ints shifted right arithmetically, so a
// result that reaches bit 31 is stored with its top byte set, and the final
// sum wraps. The expected pixels were taken by RUNNING the unmodified method
// (tools/javaref/followup/BlendWrap.java) on a one-pixel glyph.
func TestDrawMaskAlphaWrapsLikeJavaInt(t *testing.T) {
	p := &PixFont{}
	for _, c := range []struct{ colour, dst, alpha, want int }{
		{16711680, 16777215, 128, 16678783},
		{16711680, 0, 256, -65536},
		{8388608, 8388608, 128, 8388608},
		{8323072, 8323327, 128, 8257663},
		{16777215, 16777215, 255, -65794},
		{1193046, 16702650, 1, -140359},
		{65280, 255, 200, 50999},
		{16777215, 0, 0, 0},
		{16777215, -15584170, 64, 5006975},
		{-8388608, 8453888, 77, 8368640},
	} {
		buf := []int{c.dst}
		// DrawMaskAlpha(h, dstOff, w, dst, mask, alpha, srcOff, dstStep, srcStep, colour)
		p.DrawMaskAlpha(1, 0, 1, buf, []int8{1}, c.alpha, 0, 0, 0, c.colour)
		if buf[0] != c.want {
			t.Errorf("colour %#x over %#x at alpha %d = %d, Java stores %d", c.colour, c.dst, c.alpha, buf[0], c.want)
		}
	}
}
