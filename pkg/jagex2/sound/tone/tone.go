package tone

import (
	"math"
	"math/rand"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/envelope"
)

// Java declares these buffers, the phase accumulators and every intermediate
// in Tone.generate as 32-bit int, which wraps at 2^31; Go's int is 64-bit. The
// wrap is load-bearing, not theoretical: the amplitude-modulation product
// `var15 * ((waveFunc(..) >> 1) + 32768) >> 15` (Tone.java:145 @2e62978)
// exceeds 2^31 whenever a loud amplitude envelope meets a deep modulation
// range, and Java then carries on with the wrapped (sign-flipped) amplitude.
// 27 of the 696 sound effects in the 254 cache synthesise differently
// without it. Generate therefore does all sample arithmetic in int32 and
// narrows doubles with javaInt; the exported slices stay []int and only ever
// hold values that fit in 32 bits.
var (
	Buffer       []int
	Noise        []int
	Sin          []int
	TmpPhases    []int = make([]int, 5)
	TmpDelays    []int = make([]int, 5)
	TmpVolumes   []int = make([]int, 5)
	TmpSemitones []int = make([]int, 5)
	TmpStarts    []int = make([]int, 5)
)

type Tone struct {
	FrequencyBase     *envelope.Envelope
	AmplitudeBase     *envelope.Envelope
	FrequencyModRate  *envelope.Envelope
	FrequencyModRange *envelope.Envelope
	AmplitudeModRate  *envelope.Envelope
	AmplitudeModRange *envelope.Envelope
	Release           *envelope.Envelope
	Attack            *envelope.Envelope
	HarmonicVolume    []int
	HarmonicSemitone  []int
	HarmonicDelay     []int
	ReverbDelay       int
	ReverbVolume      int
	Length            int
	Start             int
}

func NewTone() *Tone {
	return &Tone{
		HarmonicVolume:   make([]int, 5),
		HarmonicSemitone: make([]int, 5),
		HarmonicDelay:    make([]int, 5),
		ReverbVolume:     100,
		Length:           500,
	}
}

func Init() {
	Noise = make([]int, 32768)
	for i := range 32768 {
		if rand.Float64() > 0.5 {
			Noise[i] = 1
		} else {
			Noise[i] = -1
		}
	}
	Sin = make([]int, 32768)
	for i := range 32768 {
		Sin[i] = int(math.Sin(float64(i)/5215.1903) * 16384.0)
	}
	Buffer = make([]int, 22050*10)
}

// javaInt narrows a double the way Java's (int) cast does (JLS 5.1.3): NaN
// becomes 0 and out-of-range values saturate. Go's int(float64) is
// implementation-defined out of range.
func javaInt(f float64) int32 {
	switch {
	case f != f:
		return 0
	case f >= math.MaxInt32:
		return math.MaxInt32
	case f <= math.MinInt32:
		return math.MinInt32
	}
	return int32(f)
}

// Generate synthesises `samples` samples of this tone into Buffer.
// Java: generate (Tone.java:96-198 @2e62978). Every local is int32 because
// Java's are int: the products below overflow for real cache data and the
// reference keeps the wrapped value (see the note at the top of this file).
func (t *Tone) Generate(samples, length int) []int {
	for i := range samples {
		Buffer[i] = 0
	}

	if length < 10 {
		return Buffer
	}

	samplesPerStep := float64(samples) / (float64(length) + 0.0)

	t.FrequencyBase.Reset()
	t.AmplitudeBase.Reset()

	var frequencyStart, frequencyDuration, frequencyPhase int32 // Java: var6, var7, var8

	if t.FrequencyModRate != nil {
		t.FrequencyModRate.Reset()
		t.FrequencyModRange.Reset()
		frequencyStart = javaInt(float64(int32(t.FrequencyModRate.End)-int32(t.FrequencyModRate.Start)) * 32.768 / samplesPerStep)
		frequencyDuration = javaInt(float64(t.FrequencyModRate.Start) * 32.768 / samplesPerStep)
	}

	var amplitudeStart, amplitudeDuration, amplitudePhase int32 // Java: var9, var10, var11

	if t.AmplitudeModRate != nil {
		t.AmplitudeModRate.Reset()
		t.AmplitudeModRange.Reset()
		amplitudeStart = javaInt(float64(int32(t.AmplitudeModRate.End)-int32(t.AmplitudeModRate.Start)) * 32.768 / samplesPerStep)
		amplitudeDuration = javaInt(float64(t.AmplitudeModRate.Start) * 32.768 / samplesPerStep)
	}

	for i := range 5 {
		if t.HarmonicVolume[i] != 0 {
			TmpPhases[i] = 0
			TmpDelays[i] = int(javaInt(float64(t.HarmonicDelay[i]) * samplesPerStep))
			TmpVolumes[i] = int((int32(t.HarmonicVolume[i]) << 14) / 100)
			TmpSemitones[i] = int(javaInt(float64(int32(t.FrequencyBase.End)-int32(t.FrequencyBase.Start)) * 32.768 * math.Pow(1.0057929410678534, float64(t.HarmonicSemitone[i])) / samplesPerStep))
			TmpStarts[i] = int(javaInt(float64(t.FrequencyBase.Start) * 32.768 / samplesPerStep))
		}
	}

	for sample := range samples {
		frequency := int32(t.FrequencyBase.Evaluate(samples)) // Java: var14
		amplitude := int32(t.AmplitudeBase.Evaluate(samples)) // Java: var15

		if t.FrequencyModRate != nil {
			rate := int32(t.FrequencyModRate.Evaluate(samples))
			rng := t.FrequencyModRange.Evaluate(samples)
			frequency += waveFunc(t.FrequencyModRate.Form, frequencyPhase, int32(rng)) >> 1
			frequencyPhase += ((rate * frequencyStart) >> 16) + frequencyDuration
		}

		if t.AmplitudeModRate != nil {
			rate := int32(t.AmplitudeModRate.Evaluate(samples))
			rng := t.AmplitudeModRange.Evaluate(samples)
			// Java: Tone.java:145 @2e62978 — this product wraps for real data.
			amplitude = (amplitude * ((waveFunc(t.AmplitudeModRate.Form, amplitudePhase, int32(rng)) >> 1) + 32768)) >> 15
			amplitudePhase += ((rate * amplitudeStart) >> 16) + amplitudeDuration
		}

		for harmonic := range 5 {
			if t.HarmonicVolume[harmonic] != 0 {
				// Java: var13 + fDel[var20] is an int add; fDel can be a
				// saturated cast, so the sum wraps negative and still indexes.
				pos := int(int32(sample) + int32(TmpDelays[harmonic]))
				if pos < samples {
					phase := int32(TmpPhases[harmonic])
					Buffer[pos] = int(int32(Buffer[pos]) + waveFunc(t.FrequencyBase.Form, phase, (amplitude*int32(TmpVolumes[harmonic]))>>15))
					TmpPhases[harmonic] = int(phase + ((frequency * int32(TmpSemitones[harmonic])) >> 16) + int32(TmpStarts[harmonic]))
				}
			}
		}
	}

	if t.Release != nil {
		t.Release.Reset()
		t.Attack.Reset()

		var counter int32 // Java: var22
		muted := true

		releaseStart := int32(t.Release.Start)
		releaseSpan := int32(t.Release.End) - releaseStart

		for sample := range samples {
			releaseValue := int32(t.Release.Evaluate(samples))
			attackValue := int32(t.Attack.Evaluate(samples))

			var threshold int32 // Java: var27
			if muted {
				threshold = releaseStart + ((releaseSpan * releaseValue) >> 8)
			} else {
				threshold = releaseStart + ((releaseSpan * attackValue) >> 8)
			}

			counter += 256
			if counter >= threshold {
				counter = 0
				muted = !muted
			}

			if muted {
				Buffer[sample] = 0
			}
		}
	}

	if t.ReverbDelay > 0 && t.ReverbVolume > 0 {
		start := int(javaInt(float64(t.ReverbDelay) * samplesPerStep))
		for sample := start; sample < samples; sample++ {
			Buffer[sample] = int(int32(Buffer[sample]) + int32(Buffer[sample-start])*int32(t.ReverbVolume)/100)
		}
	}

	for sample := range samples {
		Buffer[sample] = max(Buffer[sample], -32768)

		Buffer[sample] = min(Buffer[sample], 32767)
	}

	return Buffer
}

// waveFunc evaluates one oscillator sample. Java: waveFunc(form, amplitude,
// phase) (Tone.java:201-213 @2e62978), in Java int arithmetic. Form 4
// divides the phase before masking it, so a wrapped phase reads a different
// noise sample than an unwrapped one.
func waveFunc(form int, phase, amplitude int32) int32 {
	switch form {
	case 1:
		if phase&0x7FFF < 16384 {
			return amplitude
		}
		return -amplitude
	case 2:
		return (int32(Sin[phase&0x7FFF]) * amplitude) >> 14
	case 3:
		return (((phase & 0x7FFF) * amplitude) >> 14) - amplitude
	case 4:
		return int32(Noise[(phase/2607)&0x7FFF]) * amplitude
	default:
		return 0
	}
}

// Generate2 is waveFunc under its historical exported name and argument
// order (amplitude, phase, form).
func (t *Tone) Generate2(amplitude, phase, form int) int {
	return int(waveFunc(form, int32(phase), int32(amplitude)))
}

// Unpack
func (t *Tone) Read(buf *io.Packet) {
	t.FrequencyBase = envelope.NewEnvelope()
	t.FrequencyBase.Read(buf)

	t.AmplitudeBase = envelope.NewEnvelope()
	t.AmplitudeBase.Read(buf)

	hasFrequencyMod := buf.G1()
	if hasFrequencyMod != 0 {
		buf.Pos--

		t.FrequencyModRate = envelope.NewEnvelope()
		t.FrequencyModRate.Read(buf)
		t.FrequencyModRange = envelope.NewEnvelope()
		t.FrequencyModRange.Read(buf)
	}

	hasAmplitudeMod := buf.G1()
	if hasAmplitudeMod != 0 {
		buf.Pos--

		t.AmplitudeModRate = envelope.NewEnvelope()
		t.AmplitudeModRate.Read(buf)
		t.AmplitudeModRange = envelope.NewEnvelope()
		t.AmplitudeModRange.Read(buf)
	}

	hasReleaseAttack := buf.G1()
	if hasReleaseAttack != 0 {
		buf.Pos--

		t.Release = envelope.NewEnvelope()
		t.Release.Read(buf)
		t.Attack = envelope.NewEnvelope()
		t.Attack.Read(buf)
	}

	for i := range 10 {
		volume := buf.GSmartS()
		if volume == 0 {
			break
		}

		t.HarmonicVolume[i] = volume
		t.HarmonicSemitone[i] = buf.GSmart()
		t.HarmonicDelay[i] = buf.GSmartS()
	}

	t.ReverbDelay = buf.GSmartS()
	t.ReverbVolume = buf.GSmartS()
	t.Length = buf.G2()
	t.Start = buf.G2()
}
