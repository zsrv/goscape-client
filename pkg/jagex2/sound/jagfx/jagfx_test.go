package jagfx

import (
	"encoding/binary"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/tone"
)

// The tests in this file synthesise small hand-built sound definitions and
// compare the result with what the Java client produces for the same bytes.
// Expected values were taken by RUNNING jagex2.sound.JagFX / Tone
// (Client-Java @32f3062, JDK 25) over the output of trackBytes, with
// Tone.noise overwritten by the same generator as seedNoise.

// env is one Envelope as Envelope.load reads it (Envelope.java:43-59).
type env struct {
	form       int
	start, end int32
	points     [][2]int // {shapeDelta, shapePeak}
}

// harmonic is one entry of Tone.load's harmonic loop (Tone.java:316-324).
type harmonic struct{ volume, semitone, delay int }

// filterDef is Filter.load's payload (Filter.java:91-122). pairs[ch] entries
// of {frequency, range} per endpoint; a set migrated bit makes endpoint 1 of
// that pair distinct.
type filterDef struct {
	unity    [2]int
	migrated int
	from     [2][][2]int
	to       [2][][2]int
	points   [][2]int
}

type toneDef struct {
	frequencyBase, amplitudeBase      env
	frequencyModRate, frequencyModRng *env
	amplitudeModRate, amplitudeModRng *env
	release, attack                   *env
	harmonics                         []harmonic
	reverbDelay, reverbVolume         int
	length, start                     int
	filter                            *filterDef
}

type builder struct{ b []byte }

func (w *builder) g1(v int) { w.b = append(w.b, byte(v)) }
func (w *builder) g2(v int) { w.b = binary.BigEndian.AppendUint16(w.b, uint16(v)) }
func (w *builder) g4(v int32) {
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(v))
}

// usmart writes Java 274's Packet.gsmart operand (g1 below 128, else
// g2-32768); ssmart writes gsmarts (g1-64, else g2-49152).
func (w *builder) usmart(v int) {
	if v < 128 {
		w.g1(v)
	} else {
		w.g2(v + 32768)
	}
}

func (w *builder) ssmart(v int) {
	if v >= -64 && v < 64 {
		w.g1(v + 64)
	} else {
		w.g2(v + 49152)
	}
}

func (w *builder) points(p [][2]int) {
	w.g1(len(p))
	for _, pt := range p {
		w.g2(pt[0])
		w.g2(pt[1])
	}
}

func (w *builder) env(e env) {
	w.g1(e.form)
	w.g4(e.start)
	w.g4(e.end)
	w.points(e.points)
}

func (w *builder) envPair(a, b *env) {
	if a == nil {
		w.g1(0)
		return
	}
	w.env(*a)
	w.env(*b)
}

func (w *builder) tone(t toneDef) {
	w.env(t.frequencyBase)
	w.env(t.amplitudeBase)
	w.envPair(t.frequencyModRate, t.frequencyModRng)
	w.envPair(t.amplitudeModRate, t.amplitudeModRng)
	w.envPair(t.release, t.attack)
	for _, h := range t.harmonics {
		w.usmart(h.volume)
		w.ssmart(h.semitone)
		w.usmart(h.delay)
	}
	w.usmart(0)
	w.usmart(t.reverbDelay)
	w.usmart(t.reverbVolume)
	w.g2(t.length)
	w.g2(t.start)
	f := t.filter
	if f == nil {
		w.g1(0)
		return
	}
	w.g1(len(f.from[0])<<4 | len(f.from[1]))
	w.g2(f.unity[0])
	w.g2(f.unity[1])
	w.g1(f.migrated)
	for ch := range 2 {
		for _, p := range f.from[ch] {
			w.g2(p[0])
			w.g2(p[1])
		}
	}
	for ch := range 2 {
		for pair, p := range f.to[ch] {
			if f.migrated&(1<<(ch*4)<<pair) != 0 {
				w.g2(p[0])
				w.g2(p[1])
			}
		}
	}
	if f.migrated != 0 || f.unity[0] != f.unity[1] {
		w.points(f.points)
	}
}

// trackBytes packs the given single-tone tracks as sounds.dat: track i gets
// id i and its tone in slot 0.
func trackBytes(tones []toneDef) []byte {
	var w builder
	for id, t := range tones {
		w.g2(id)
		w.tone(t)
		for range 9 {
			w.g1(0)
		}
		w.g2(0) // loopBegin
		w.g2(0) // loopEnd
	}
	w.g2(0xFFFF)
	return w.b
}

// seedNoise replaces the random noise table with a reproducible one.
func seedNoise() {
	var s int32 = 12345
	for i := range tone.Noise {
		s = s*1103515245 + 12345
		if (uint32(s)>>16)&1 == 1 {
			tone.Noise[i] = 1
		} else {
			tone.Noise[i] = -1
		}
	}
}

// javaHash folds values the way the reference harness does:
// `long h = 17; for (v : values) h = h * 31 + v;`.
func javaHash[T int | byte](values []T, signed func(T) int64) int64 {
	var h int64 = 17
	for _, v := range values {
		h = h*31 + signed(v)
	}
	return h
}

func flat(peak int) [][2]int { return [][2]int{{0, peak}, {65535, peak}} }

type parityCase struct {
	name string
	tone toneDef
	// Java results for this tone: samples generated, hash of Tone.buf[0:n],
	// length and hash of the WAV bytes JagFX.generate(id, 0) returns.
	n        int
	bufHash  int64
	waveLen  int
	waveHash int64
}

func runParity(t *testing.T, cases []parityCase) {
	t.Helper()
	tones := make([]toneDef, len(cases))
	for i, c := range cases {
		tones[i] = c.tone
	}
	clear(Tracks)
	clear(Delay)
	Init(io.NewPacket(trackBytes(tones)))
	seedNoise()
	for id, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tn := Tracks[id].Tones[0]
			n := tn.Length * 22050 / 1000
			buf := tn.Generate(n, tn.Length)
			if n != c.n {
				t.Fatalf("sample count = %d, Java %d", n, c.n)
			}
			if got := javaHash(buf[:n], func(v int) int64 { return int64(v) }); got != c.bufHash {
				t.Errorf("Tone.Generate buffer hash = %d, Java %d", got, c.bufHash)
			}
			wave := Generate(id, 0)
			if wave.Pos != c.waveLen {
				t.Fatalf("wave length = %d, Java %d", wave.Pos, c.waveLen)
			}
			if got := javaHash(wave.Data[:wave.Pos], func(v byte) int64 { return int64(int8(v)) }); got != c.waveHash {
				t.Errorf("wave hash = %d, Java %d", got, c.waveHash)
			}
		})
	}
}

// TestGenerateWrapsLikeJavaInt covers Tone.generate's int arithmetic
// (Tone.java:102-265 @32f3062): each tone drives one product or sum past
// 2^31, where Java continues with the wrapped value.
func TestGenerateWrapsLikeJavaInt(t *testing.T) {
	sine := env{form: 2, start: 200, end: 1200, points: [][2]int{{0, 20000}, {65535, 40000}}}
	loud := env{form: 1, points: [][2]int{{0, 0}, {8000, 62000}, {65535, 55000}}}
	runParity(t, []parityCase{
		{
			// Tone.java:151 — amplitude 62000 * (13500 + 32768) > 2^31.
			name: "amplitude modulation product, square",
			tone: toneDef{
				frequencyBase: sine, amplitudeBase: loud,
				amplitudeModRate: &env{form: 1, start: 5, end: 40, points: flat(32768)},
				amplitudeModRng:  &env{form: 1, points: flat(27000)},
				harmonics:        []harmonic{{100, 0, 0}},
				reverbVolume:     100, length: 200,
			},
			n: 4410, bufHash: -7536018073276897968, waveLen: 4454, waveHash: 7256368272273940110,
		},
		{
			name: "amplitude modulation product, noise",
			tone: toneDef{
				frequencyBase: sine, amplitudeBase: loud,
				amplitudeModRate: &env{form: 4, start: 0, end: 100, points: flat(32768)},
				amplitudeModRng:  &env{form: 1, points: [][2]int{{0, 0}, {45000, 5000}, {65535, 27000}}},
				harmonics:        []harmonic{{75, 0, 0}},
				reverbVolume:     100, length: 100,
			},
			n: 2205, bufHash: 4556396887993578999, waveLen: 2249, waveHash: -1902039274738787131,
		},
		{
			// Tone.java:159,280 — the form-4 phase passes 2^31 after ~52000
			// samples and is divided by 2607 before it is masked.
			name: "noise phase accumulator",
			tone: toneDef{
				frequencyBase: env{form: 4, start: 20000, end: 30000, points: flat(50000)},
				amplitudeBase: env{form: 1, points: flat(30000)},
				harmonics:     []harmonic{{100, 0, 0}},
				reverbVolume:  100, length: 4000,
			},
			n: 88200, bufHash: -7911645219793475791, waveLen: 88244, waveHash: -8131141438584070413,
		},
		{
			// Tone.java:191 — a 400% echo every 30 ms.
			name: "reverb feedback",
			tone: toneDef{
				frequencyBase: env{form: 1, start: 100, end: 400, points: flat(30000)},
				amplitudeBase: env{form: 1, points: [][2]int{{0, 65535}, {65535, 0}}},
				harmonics:     []harmonic{{100, 0, 0}},
				reverbDelay:   30, reverbVolume: 400, length: 1500,
			},
			n: 33075, bufHash: 6548495542253476285, waveLen: 33119, waveHash: -2854624142628161825,
		},
		{
			// Tone.java:158 — var15 * fAmp with harmonic volumes far above 100.
			name: "harmonic volume product",
			tone: toneDef{
				frequencyBase: env{form: 3, start: 300, end: 900, points: [][2]int{{0, 10000}, {65535, 60000}}},
				amplitudeBase: env{form: 1, points: [][2]int{{0, 60000}, {65535, 20000}}},
				harmonics:     []harmonic{{3000, 7, 5}, {2500, -12, 40}},
				reverbVolume:  100, length: 300,
			},
			n: 6615, bufHash: -2196253372387475158, waveLen: 6659, waveHash: 9072492717529357760,
		},
		{
			// Tone.java:135 — pow(1.0057929410678534, 16383) pushes the
			// (int) cast into saturation; -16384 underflows it to 0.
			name: "semitone cast saturation",
			tone: toneDef{
				frequencyBase: sine,
				amplitudeBase: env{form: 1, points: flat(40000)},
				harmonics:     []harmonic{{100, 16383, 0}, {60, -16384, 3}, {80, 5, 0}},
				reverbVolume:  100, length: 250,
			},
			n: 5512, bufHash: -8759648035410634665, waveLen: 5556, waveHash: 3832369434690794627,
		},
		{
			// Tone.java:174,176 — (end - start) * envelope value > 2^31.
			name: "release gate threshold",
			tone: toneDef{
				frequencyBase: env{form: 2, start: 400, end: 800, points: flat(32768)},
				amplitudeBase: env{form: 1, points: flat(50000)},
				release:       &env{form: 1, start: 300, end: 70000, points: [][2]int{{0, 100}, {65535, 65535}}},
				attack:        &env{form: 1, points: [][2]int{{0, 65535}, {65535, 300}}},
				harmonics:     []harmonic{{100, 0, 0}},
				reverbVolume:  100, length: 400,
			},
			n: 8820, bufHash: -2612094200942990270, waveLen: 8864, waveHash: 6038870441602243280,
		},
		{
			// Tone.java:206-244 — the filter taps narrow a long product to
			// int and accumulate in int; an overdriven input wraps both.
			name: "filter taps",
			tone: toneDef{
				frequencyBase: env{form: 1, start: 150, end: 2500, points: [][2]int{{0, 5000}, {65535, 65535}}},
				amplitudeBase: env{form: 1, points: flat(65535)},
				harmonics:     []harmonic{{20000, 0, 0}, {15000, 12, 9}},
				reverbDelay:   11, reverbVolume: 120, length: 350,
				filter: &filterDef{
					unity:    [2]int{0, 9000},
					migrated: 0x13,
					from:     [2][][2]int{{{20000, 3000}, {41000, 900}}, {{30000, 2500}}},
					to:       [2][][2]int{{{26000, 4200}, {35000, 1500}}, {{33000, 600}}},
					points:   [][2]int{{0, 0}, {30000, 65535}, {65535, 20000}},
				},
			},
			n: 7717, bufHash: -5319968147798351793, waveLen: 7761, waveHash: 7207815939627962179,
		},
	})
}

// TestEnvelopeStartEndAreSigned covers Envelope.load (Envelope.java:43-48
// @32f3062): start and end are g4() values, signed in Java. A descending or
// negative frequency range is read back as a value above 2^31 if the sign is
// dropped.
func TestEnvelopeStartEndAreSigned(t *testing.T) {
	runParity(t, []parityCase{
		{
			name: "negative frequency start",
			tone: toneDef{
				frequencyBase: env{form: 2, start: -3000, end: 4000, points: [][2]int{{0, 10000}, {65535, 50000}}},
				amplitudeBase: env{form: 1, points: flat(30000)},
				harmonics:     []harmonic{{100, 0, 0}},
				reverbVolume:  100, length: 200,
			},
			n: 4410, bufHash: -7052143945470373108, waveLen: 4454, waveHash: -191014841263445009,
		},
		{
			name: "negative modulation rate and release bounds",
			tone: toneDef{
				frequencyBase:    env{form: 3, start: 600, end: 100, points: flat(32768)},
				amplitudeBase:    env{form: 1, points: flat(30000)},
				frequencyModRate: &env{form: 2, start: -40, end: -5, points: flat(40000)},
				frequencyModRng:  &env{form: 1, points: flat(9000)},
				amplitudeModRate: &env{form: 1, start: -2, end: 30, points: flat(20000)},
				amplitudeModRng:  &env{form: 1, points: flat(8000)},
				release:          &env{form: 1, start: -500, end: 6000, points: [][2]int{{0, 3000}, {65535, 60000}}},
				attack:           &env{form: 1, points: [][2]int{{0, 60000}, {65535, 2000}}},
				harmonics:        []harmonic{{100, 0, 0}},
				reverbVolume:     100, length: 300,
			},
			n: 6615, bufHash: -5124447763169677901, waveLen: 6659, waveHash: 4431217083184994770,
		},
	})
	if got := Tracks[0].Tones[0].FrequencyBase.Start; got != -3000 {
		t.Errorf("FrequencyBase.Start = %d, Java -3000", got)
	}
}
