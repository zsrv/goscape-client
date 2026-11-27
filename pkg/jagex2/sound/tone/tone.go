package tone

import (
	"math"
	"math/rand"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/envelope"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/filter"
)

// Java declares these buffers, the phase accumulators and every intermediate
// in Tone.generate as 32-bit int, which wraps at 2^31; Go's int is 64-bit. The
// wrap is load-bearing, not theoretical: the amplitude-modulation product
// `var15 * ((waveFunc(..) >> 1) + 32768) >> 15` (Tone.java:151 @32f3062)
// exceeds 2^31 whenever a loud amplitude envelope meets a deep modulation
// range, and Java then carries on with the wrapped (sign-flipped) amplitude.
// 40 of the 912 sound effects in the 274 cache synthesise differently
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
	Filter            *filter.Filter     // Java: filter — NEW in 274
	FilterRange       *envelope.Envelope // Java: filterRange — NEW in 274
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
// Java: generate (Tone.java:102-265 @32f3062). Every local is int32 because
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

	t.FrequencyBase.GenInit()
	t.AmplitudeBase.GenInit()

	var frequencyStart, frequencyDuration, frequencyPhase int32 // Java: var6, var7, var8

	if t.FrequencyModRate != nil {
		t.FrequencyModRate.GenInit()
		t.FrequencyModRange.GenInit()
		frequencyStart = javaInt(float64(int32(t.FrequencyModRate.End)-int32(t.FrequencyModRate.Start)) * 32.768 / samplesPerStep)
		frequencyDuration = javaInt(float64(t.FrequencyModRate.Start) * 32.768 / samplesPerStep)
	}

	var amplitudeStart, amplitudeDuration, amplitudePhase int32 // Java: var9, var10, var11

	if t.AmplitudeModRate != nil {
		t.AmplitudeModRate.GenInit()
		t.AmplitudeModRange.GenInit()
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
		frequency := int32(t.FrequencyBase.GenNext(samples)) // Java: var14
		amplitude := int32(t.AmplitudeBase.GenNext(samples)) // Java: var15

		if t.FrequencyModRate != nil {
			rate := int32(t.FrequencyModRate.GenNext(samples))
			rng := t.FrequencyModRange.GenNext(samples)
			frequency += waveFunc(t.FrequencyModRate.Form, frequencyPhase, int32(rng)) >> 1
			frequencyPhase += ((rate * frequencyStart) >> 16) + frequencyDuration
		}

		if t.AmplitudeModRate != nil {
			rate := int32(t.AmplitudeModRate.GenNext(samples))
			rng := t.AmplitudeModRange.GenNext(samples)
			// Java: Tone.java:151 @32f3062 — this product wraps for real data.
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
		t.Release.GenInit()
		t.Attack.GenInit()

		var counter int32 // Java: var22
		muted := true

		releaseStart := int32(t.Release.Start)
		releaseSpan := int32(t.Release.End) - releaseStart

		for sample := range samples {
			releaseValue := int32(t.Release.GenNext(samples))
			attackValue := int32(t.Attack.GenNext(samples))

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

	// NEW in 274 (Tone.java:194-255 @32f3062): per-tone IIR filter pass.
	// The feedforward taps read ahead by numFeedforward samples, so the pass
	// runs in three windows: a warm-up while the output history is shorter
	// than the feedback order, 128-sample chunks with the coefficients
	// re-interpolated from filterRange between chunks, and a tail where the
	// forward taps would run past the buffer. Java widens each product to
	// (long), shifts, and narrows the result back to (int) — tap() — and
	// accumulates in int.
	if t.Filter.Pairs[0] > 0 || t.Filter.Pairs[1] > 0 {
		t.FilterRange.GenInit()
		scale := t.FilterRange.GenNext(samples + 1)                           // Java: var30
		numFeedforward := t.Filter.CalculateCoeffs(0, float32(scale)/65536.0) // Java: var31
		numFeedback := t.Filter.CalculateCoeffs(1, float32(scale)/65536.0)    // Java: var32
		if samples >= numFeedforward+numFeedback {
			sample := 0          // Java: var33
			limit := numFeedback // Java: var34
			if numFeedback > samples-numFeedforward {
				limit = samples - numFeedforward
			}
			for sample < limit {
				filtered := tap(Buffer[sample+numFeedforward], filter.ReduceCoeffInt) // Java: var35
				for i := 0; i < numFeedforward; i++ {                                 // Java: var36
					filtered += tap(Buffer[sample+numFeedforward-i-1], filter.CoeffInt[0][i])
				}
				for i := 0; i < sample; i++ { // Java: var37
					filtered -= tap(Buffer[sample-i-1], filter.CoeffInt[1][i])
				}
				Buffer[sample] = int(filtered)
				scale = t.FilterRange.GenNext(samples + 1)
				sample++
			}
			chunkSize := 128        // Java: var38
			chunkLimit := chunkSize // Java: var39
			for {
				if chunkLimit > samples-numFeedforward {
					chunkLimit = samples - numFeedforward
				}
				for sample < chunkLimit {
					filtered := tap(Buffer[sample+numFeedforward], filter.ReduceCoeffInt) // Java: var40
					for i := 0; i < numFeedforward; i++ {                                 // Java: var41
						filtered += tap(Buffer[sample+numFeedforward-i-1], filter.CoeffInt[0][i])
					}
					for i := 0; i < numFeedback; i++ { // Java: var42
						filtered -= tap(Buffer[sample-i-1], filter.CoeffInt[1][i])
					}
					Buffer[sample] = int(filtered)
					scale = t.FilterRange.GenNext(samples + 1)
					sample++
				}
				if sample >= samples-numFeedforward {
					for sample < samples {
						var filtered int32                                                    // Java: var43
						for i := sample + numFeedforward - samples; i < numFeedforward; i++ { // Java: var44
							filtered += tap(Buffer[sample+numFeedforward-i-1], filter.CoeffInt[0][i])
						}
						for i := 0; i < numFeedback; i++ { // Java: var45
							filtered -= tap(Buffer[sample-i-1], filter.CoeffInt[1][i])
						}
						Buffer[sample] = int(filtered)
						t.FilterRange.GenNext(samples + 1)
						sample++
					}
					break
				}
				numFeedforward = t.Filter.CalculateCoeffs(0, float32(scale)/65536.0)
				numFeedback = t.Filter.CalculateCoeffs(1, float32(scale)/65536.0)
				chunkLimit += chunkSize
			}
		}
	}

	for sample := range samples {
		Buffer[sample] = max(Buffer[sample], -32768)

		Buffer[sample] = min(Buffer[sample], 32767)
	}

	return Buffer
}

// tap is one filter tap: Java `(int) ((long) buf[i] * (long) coeff >> 16)`
// (Tone.java:206 @32f3062) — a 64-bit product narrowed back to int.
func tap(sample int, coeff int32) int32 {
	return int32((int64(sample) * int64(coeff)) >> 16)
}

// waveFunc evaluates one oscillator sample. Java: waveFunc(form, phase,
// amplitude) (Tone.java:268-284 @32f3062), in Java int arithmetic. Form 4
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

// Java: load (Tone.java:287-332 @32f3062); was unpack in ≤254. The smart
// reads keep Go's 254-era names — 274 swapped the gsmart/gsmarts NAME roles
// in Packet (274 gsmart=unsigned ≡ Go GSmartS, 274 gsmarts=signed ≡ Go
// GSmart); semantics at every site below are unchanged.
func (t *Tone) Load(buf *io.Packet) {
	t.FrequencyBase = envelope.NewEnvelope()
	t.FrequencyBase.Load(buf)

	t.AmplitudeBase = envelope.NewEnvelope()
	t.AmplitudeBase.Load(buf)

	hasFrequencyMod := buf.G1()
	if hasFrequencyMod != 0 {
		buf.Pos--

		t.FrequencyModRate = envelope.NewEnvelope()
		t.FrequencyModRate.Load(buf)
		t.FrequencyModRange = envelope.NewEnvelope()
		t.FrequencyModRange.Load(buf)
	}

	hasAmplitudeMod := buf.G1()
	if hasAmplitudeMod != 0 {
		buf.Pos--

		t.AmplitudeModRate = envelope.NewEnvelope()
		t.AmplitudeModRate.Load(buf)
		t.AmplitudeModRange = envelope.NewEnvelope()
		t.AmplitudeModRange.Load(buf)
	}

	hasReleaseAttack := buf.G1()
	if hasReleaseAttack != 0 {
		buf.Pos--

		t.Release = envelope.NewEnvelope()
		t.Release.Load(buf)
		t.Attack = envelope.NewEnvelope()
		t.Attack.Load(buf)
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

	// NEW in 274 (Tone.java:329-331 @32f3062): every tone carries a filter;
	// Filter.load reads the filterRange points only when the filter migrates.
	t.Filter = filter.NewFilter()
	t.FilterRange = envelope.NewEnvelope()
	t.Filter.Load(buf, t.FilterRange)
}
