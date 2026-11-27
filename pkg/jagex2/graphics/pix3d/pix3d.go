package pix3d

import (
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix8"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

var (
	LowMem             bool         = true // Java: Pix3D.lowMem (was LowDetail)
	LowDetail          bool         = true // Java: Pix3D.lowDetail (was Jagged)
	DivTable           []int        = make([]int, 512)
	DivTable2          []int        = make([]int, 2048)
	SinTable           []int        = make([]int, 2048)
	CosTable           []int        = make([]int, 2048)
	Textures           []*pix8.Pix8 = make([]*pix8.Pix8, 50)
	TextureTranslucent []bool       = make([]bool, 50)
	AverageTextureRGB  []int        = make([]int, 50)
	ActiveTexels       [][]int      = make([][]int, 50)
	TextureCycle       []int        = make([]int, 50)
	ColourTable        []int        = make([]int, 65536)
	TexturePalette     [][]int      = make([][]int, 50)
	Trans              int
	CenterW3D          int
	CenterH3D          int
	TextureCount       int
	PoolSize           int
	Cycle              int
	HClip              bool
	Opaque             bool
	LineOffset         []int
	TexelPool          [][]int
)

func init() {
	for i := 1; i < 512; i++ {
		DivTable[i] = 32768 / i
	}
	for i := 1; i < 2048; i++ {
		DivTable2[i] = 65536 / i
	}
	for i := range 2048 {
		SinTable[i] = int(math.Sin(float64(i)*0.0030679615) * 65536.0)
		CosTable[i] = int(math.Cos(float64(i)*0.0030679615) * 65536.0)
	}
}

// Reset clears every package-level binding to its first-load state. Intended
// for tests that need to start from a clean slate so a previous test's
// configuration can't leak into the next (the rendering pipeline keeps its
// state as package vars by design — see CLAUDE.md "Global State Pattern").
//
// Excluded: DivTable, DivTable2, SinTable, CosTable — const-shaped lookup
// tables populated once at package init().
func Reset() {
	LowMem = true
	LowDetail = true
	Textures = make([]*pix8.Pix8, 50)
	TextureTranslucent = make([]bool, 50)
	AverageTextureRGB = make([]int, 50)
	ActiveTexels = make([][]int, 50)
	TextureCycle = make([]int, 50)
	ColourTable = make([]int, 65536)
	TexturePalette = make([][]int, 50)
	Trans = 0
	CenterW3D = 0
	CenterH3D = 0
	TextureCount = 0
	PoolSize = 0
	Cycle = 0
	HClip = false
	Opaque = false
	LineOffset = nil
	TexelPool = nil
}

func Unload() {
	DivTable = nil
	DivTable = nil
	SinTable = nil
	CosTable = nil
	LineOffset = nil
	Textures = nil
	TextureTranslucent = nil
	AverageTextureRGB = nil
	TexelPool = nil
	ActiveTexels = nil
	TextureCycle = nil
	ColourTable = nil
	TexturePalette = nil
}

func Init2D() {
	LineOffset = make([]int, pix2d.Height2D)
	for i := range pix2d.Height2D {
		LineOffset[i] = pix2d.Width2D * i
	}
	CenterW3D = pix2d.Width2D / 2
	CenterH3D = pix2d.Height2D / 2
}

func Init3D(arg0 int, arg1 int) {
	LineOffset = make([]int, arg0)
	for i := range arg0 {
		LineOffset[i] = arg1 * i
	}
	CenterW3D = arg1 / 2
	CenterH3D = arg0 / 2
}

// ClearTexels readies the texel pool for a fresh scene by reclaiming every
// bound buffer back into the free pool instead of releasing them, so the
// following InitPool can reuse the allocation. The pool's buffers are conserved
// between TexelPool (free) and ActiveTexels (bound), so after this the pool is
// full again (PoolSize == capacity) with no allocation.
func ClearTexels() {
	if TexelPool == nil {
		return
	}
	for i := range ActiveTexels {
		if ActiveTexels[i] != nil {
			TexelPool[PoolSize] = ActiveTexels[i]
			PoolSize++
			ActiveTexels[i] = nil
		}
	}
}

func InitPool(size int) {
	texelLen := 65536
	if LowMem {
		texelLen = 16384
	}
	// Reuse an existing pool only when it already matches the requested slot
	// count and the current detail level's buffer length. Any mismatch (detail
	// change, or a partially drained pool whose slot 0 was popped to nil ->
	// len 0) falls through to (re)allocation, so correctness never depends on
	// the reuse firing. ClearTexels repopulates all slots first in the scene-
	// rebuild path, so this hits the reuse branch.
	if TexelPool != nil && len(TexelPool) == size && len(TexelPool[0]) == texelLen {
		PoolSize = size
		for i := range 50 {
			ActiveTexels[i] = nil
		}
		return
	}
	PoolSize = size
	TexelPool = make([][]int, size)
	for i := range TexelPool {
		TexelPool[i] = make([]int, texelLen)
	}
	for i := range 50 {
		ActiveTexels[i] = nil
	}
}

func UnpackTextures(jag *io.Jagfile) {
	TextureCount = 0
	for i := range 50 {
		// Java: try { textures[var2] = new Pix8(...); ...; textureCount++; }
		// catch (Exception var3) {} (Pix3D.java:145-154) — a bad/missing texture
		// is skipped (TextureCount stays unincremented, inside the closure) and
		// the loop continues, rather than crashing on a corrupt archive entry.
		func() {
			defer func() { _ = recover() }()
			Textures[i] = pix8.NewPix8(jag, strconv.Itoa(i), 0)
			if LowMem && Textures[i].OWi == 128 {
				Textures[i].HalveSize()
			} else {
				Textures[i].Trim()
			}
			TextureCount++
		}()
	}
}

func GetAverageTextureRGB(arg1 int) int {
	if AverageTextureRGB[arg1] != 0 {
		return AverageTextureRGB[arg1]
	}
	var2 := 0
	var3 := 0
	var4 := 0
	var5 := len(TexturePalette[arg1])
	for i := range var5 {
		var2 += (TexturePalette[arg1][i] >> 16) & 0xFF
		var3 += (TexturePalette[arg1][i] >> 8) & 0xFF
		var4 += TexturePalette[arg1][i] & 0xFF
	}
	var7 := ((var2 / var5) << 16) + ((var3 / var5) << 8) + var4/var5
	var7 = SetGamma(var7, 1.4)
	if var7 == 0 {
		var7 = 1
	}
	AverageTextureRGB[arg1] = var7
	return var7
}

func PushTexture(arg0 int) {
	if ActiveTexels[arg0] != nil {
		TexelPool[PoolSize] = ActiveTexels[arg0]
		PoolSize++
		ActiveTexels[arg0] = nil
	}
}

func GetTexels(arg0 int) []int {
	TextureCycle[arg0] = Cycle
	Cycle++
	if ActiveTexels[arg0] != nil {
		return ActiveTexels[arg0]
	}
	var var1 []int
	if PoolSize > 0 {
		PoolSize--
		var1 = TexelPool[PoolSize]
		TexelPool[PoolSize] = nil
	} else {
		var2 := 0
		var3 := -1
		for i := range TextureCount {
			if ActiveTexels[i] != nil && (TextureCycle[i] < var2 || var3 == -1) {
				var2 = TextureCycle[i]
				var3 = i
			}
		}
		var1 = ActiveTexels[var3]
		ActiveTexels[var3] = nil
	}
	ActiveTexels[arg0] = var1
	var6 := Textures[arg0]
	var7 := TexturePalette[arg0]
	// Note: var6.Pixels is []byte (Pix8, unsigned), so the palette index
	// var7[var6.Pixels[i]] zero-extends to 0..255. Java's Pix8.pixels is a
	// signed byte[], so a value >= 128 (a negative Java byte) would sign-extend
	// to a negative index and throw ArrayIndexOutOfBounds. Legitimate texture
	// data only ever stores palette indices < 128, so the two agree; the Go
	// form is deliberately kept (it cannot crash on corrupt data) rather than
	// reproducing Java's out-of-bounds throw — Pix3D.java:219/231/236.
	if LowMem {
		TextureTranslucent[arg0] = false
		for i := range 4096 {
			var1[i] = var7[var6.Pixels[i]] & 0xF8F8FF
			var5 := var1[i]
			if var5 == 0 {
				TextureTranslucent[arg0] = true
			}
			var1[i+4096] = (var5 - (var5 >> 3)) & 0xF8F8FF
			var1[i+8192] = (var5 - (var5 >> 2)) & 0xF8F8FF
			var1[i+12288] = (var5 - (var5 >> 2) - (var5 >> 3)) & 0xF8F8FF
		}
	} else {
		if var6.Wi == 64 {
			for i := range 128 {
				for j := range 128 {
					var1[j+(i<<7)] = var7[var6.Pixels[(j>>1)+((i>>1)<<6)]]
				}
			}
		} else {
			for i := range 16384 {
				var1[i] = var7[var6.Pixels[i]]
			}
		}
		TextureTranslucent[arg0] = false
		for i := range 16384 {
			var1[i] &= 0xF8F8FF
			var8 := var1[i]
			if var8 == 0 {
				TextureTranslucent[arg0] = true
			}
			var1[i+16384] = (var8 - (var8 >> 3)) & 0xF8F8FF
			var1[i+32768] = (var8 - (var8 >> 2)) & 0xF8F8FF
			var1[i+49152] = (var8 - (var8 >> 2) - (var8 >> 3)) & 0xF8F8FF
		}
	}
	return var1
}

// SetBrightness builds the HSL→RGB colour table and the gamma-corrected texture
// palettes. Java: Pix3D.initColourTable (Pix3D.java:260 @01f16088; the Go name
// SetBrightness is pre-244 legacy). The reference client jitters the brightness
// by a random term (rand.Float64()*0.03-0.015, mirroring the Java Math.random()
// jitter) so each run varies slightly; this faithful entry point preserves that.
// The shared, jitter-free body lives in initColourTable.
func SetBrightness(arg1 float64) {
	initColourTable(jitterBrightness(arg1, rand.Float64()))
}

// jitterBrightness is Java's `arg1 + (Math.random() * 0.03D - 0.015D)`
// (Pix3D.java:261 @01f1608) for the random draw r: the two jitter terms are
// combined first and then added — rev 274 drops the parentheses, which rounds
// differently for about one draw in three, so the order here is this
// revision's. The product is rounded before the subtraction (float64
// conversion: no FMA fusion).
func jitterBrightness(arg1, r float64) float64 {
	return arg1 + (float64(r*0.03) - 0.015)
}

// InitColourTableDeterministic builds the same colour table and texture palettes
// as SetBrightness but with NO brightness jitter: the given brightness is used
// verbatim, making the result bit-reproducible. The golden palette.bin pins
// brightness = 0.8 exactly (the reference harness forces its Math.random() jitter
// to zero to obtain the same value — see tools/iconref/java/).
//
// EXTENSION: not present in the Java client — added so the item-icon rasterizer's
// palette and triangle goldens can be pinned deterministically.
func InitColourTableDeterministic(brightness float64) {
	initColourTable(brightness)
}

// initColourTable is the shared body of SetBrightness /
// InitColourTableDeterministic. brightness is the already-resolved gamma exponent
// (jittered by the faithful caller, exact for the deterministic one). Java 244's
// initColourTable has NO transparent-collapse guard on the texture palette (that
// guard is a 274-only addition — Pix3D.java:340-342 @32f30626 — deliberately not
// ported here to stay faithful to the 01f16088 pin).
//
// The float64(...) conversions around products are deliberate: Java rounds
// each product before adding to or subtracting from it (Pix3D.java:263-324
// @01f1608), while the Go compiler may fuse x*y ± z into one FMA instruction
// (arm64, GOAMD64=v3), which skips that rounding; an explicit conversion
// forbids the fusion. Products with a power of two are exact and need none.
func initColourTable(brightness float64) {
	var28 := brightness
	var3 := 0
	for i := range 512 {
		var5 := float64(i/8)/64.0 + 0.0078125
		var7 := float64(i&0x7)/8.0 + 0.0625
		for j := range 128 {
			var10 := float64(j) / 128.0
			var12 := var10
			var14 := var10
			var16 := var10
			if var7 != 0.0 {
				var18 := 0.0
				if var10 < 0.5 {
					var18 = var10 * (var7 + 1.0)
				} else {
					var18 = var10 + var7 - float64(var10*var7)
				}
				var20 := var10*2.0 - var18
				var22 := var5 + 0.3333333333333333
				if var22 > 1.0 {
					var22--
				}
				var26 := var5 - 0.3333333333333333
				if var26 < 0.0 {
					var26++
				}
				if var22*6.0 < 1.0 {
					var12 = var20 + float64((var18-var20)*6.0*var22)
				} else if var22*2.0 < 1.0 {
					var12 = var18
				} else if var22*3.0 < 2.0 {
					var12 = var20 + float64((var18-var20)*(0.6666666666666666-var22)*6.0)
				} else {
					var12 = var20
				}
				if var5*6.0 < 1.0 {
					var14 = var20 + float64((var18-var20)*6.0*var5)
				} else if var5*2.0 < 1.0 {
					var14 = var18
				} else if var5*3.0 < 2.0 {
					var14 = var20 + float64((var18-var20)*(0.6666666666666666-var5)*6.0)
				} else {
					var14 = var20
				}
				if var26*6.0 < 1.0 {
					var16 = var20 + float64((var18-var20)*6.0*var26)
				} else if var26*2.0 < 1.0 {
					var16 = var18
				} else if var26*3.0 < 2.0 {
					var16 = var20 + float64((var18-var20)*(0.6666666666666666-var26)*6.0)
				} else {
					var16 = var20
				}
			}
			var32 := var12 * 256.0
			var19 := var14 * 256.0
			var33 := var16 * 256.0
			var21 := (int(var32) << 16) + (int(var19) << 8) + int(var33)
			var34 := SetGamma(var21, var28)
			ColourTable[var3] = var34
			var3++
		}
	}
	for i := range 50 {
		if Textures[i] != nil {
			var6 := Textures[i].BPal
			TexturePalette[i] = make([]int, len(var6))
			for j := range len(var6) {
				TexturePalette[i][j] = SetGamma(var6[j], var28)
			}
		}
	}
	for i := range 50 {
		PushTexture(i)
	}
}

func SetGamma(arg0 int, arg1 float64) int {
	var3 := float64(arg0>>16) / 256.0
	var5 := float64((arg0>>8)&0xFF) / 256.0
	var7 := float64(arg0&0xFF) / 256.0
	var12 := math.Pow(var3, arg1)
	var13 := math.Pow(var5, arg1)
	var14 := math.Pow(var7, arg1)
	var9 := int(var12 * 256.0)
	var10 := int(var13 * 256.0)
	var11 := int(var14 * 256.0)
	return (var9 << 16) + (var10 << 8) + var11
}

func GouraudTriangle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 int) {
	// Java ints are 32-bit: `(xB - xA) << 16` wraps once an edge spans 32768 px
	// or more, and the x / colour accumulators stepped by these slopes wrap with
	// it (Pix3D.java:369-382 @01f1608). The slopes are therefore divided as
	// int32, and each accumulator is narrowed to int32 where it is handed to
	// gouraudRaster (`int(int32(x))>>16`); the +, -, * in between are the same
	// modulo 2^32 either way.
	var9 := 0
	var10 := 0
	if arg1 != arg0 {
		var9 = int(int32((arg4-arg3)<<16) / int32(arg1-arg0))
		var10 = int(int32((arg7-arg6)<<15) / int32(arg1-arg0))
	}
	var11 := 0
	var12 := 0
	if arg2 != arg1 {
		var11 = int(int32((arg5-arg4)<<16) / int32(arg2-arg1))
		var12 = int(int32((arg8-arg7)<<15) / int32(arg2-arg1))
	}
	var13 := 0
	var14 := 0
	if arg2 != arg0 {
		var13 = int(int32((arg3-arg5)<<16) / int32(arg0-arg2))
		var14 = int(int32((arg6-arg8)<<15) / int32(arg0-arg2))
	}
	if arg0 <= arg1 && arg0 <= arg2 {
		if arg0 < pix2d.ClipMaxY {
			arg1 = min(arg1, pix2d.ClipMaxY)
			arg2 = min(arg2, pix2d.ClipMaxY)
			if arg1 < arg2 {
				arg3 <<= 0x10
				arg5 = arg3
				arg6 <<= 0xF
				arg8 = arg6
				if arg0 < 0 {
					arg5 -= var13 * arg0
					arg3 -= var9 * arg0
					arg8 -= var14 * arg0
					arg6 -= var10 * arg0
					arg0 = 0
				}
				arg4 <<= 0x10
				arg7 <<= 0xF
				if arg1 < 0 {
					arg4 -= var11 * arg1
					arg7 -= var12 * arg1
					arg1 = 0
				}
				if arg0 != arg1 && var13 < var9 || arg0 == arg1 && var13 > var11 {
					arg2 -= arg1
					arg1 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg1--
						if arg1 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg0, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>7, int(int32(arg7))>>7)
								arg5 += var13
								arg4 += var11
								arg8 += var14
								arg7 += var12
								arg0 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg0, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>7, int(int32(arg6))>>7)
						arg5 += var13
						arg3 += var9
						arg8 += var14
						arg6 += var10
						arg0 += pix2d.Width2D
					}
				} else {
					arg2 -= arg1
					arg1 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg1--
						if arg1 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg0, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>7, int(int32(arg8))>>7)
								arg5 += var13
								arg4 += var11
								arg8 += var14
								arg7 += var12
								arg0 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg0, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>7, int(int32(arg8))>>7)
						arg5 += var13
						arg3 += var9
						arg8 += var14
						arg6 += var10
						arg0 += pix2d.Width2D
					}
				}
			} else {
				arg3 <<= 0x10
				arg4 = arg3
				arg6 <<= 0xF
				arg7 = arg6
				if arg0 < 0 {
					arg4 -= var13 * arg0
					arg3 -= var9 * arg0
					arg7 -= var14 * arg0
					arg6 -= var10 * arg0
					arg0 = 0
				}
				arg5 <<= 0x10
				arg8 <<= 0xF
				if arg2 < 0 {
					arg5 -= var11 * arg2
					arg8 -= var12 * arg2
					arg2 = 0
				}
				if arg0 != arg2 && var13 < var9 || arg0 == arg2 && var11 > var9 {
					arg1 -= arg2
					arg2 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg1--
								if arg1 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg0, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>7, int(int32(arg6))>>7)
								arg5 += var11
								arg3 += var9
								arg8 += var12
								arg6 += var10
								arg0 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg0, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>7, int(int32(arg6))>>7)
						arg4 += var13
						arg3 += var9
						arg7 += var14
						arg6 += var10
						arg0 += pix2d.Width2D
					}
				} else {
					arg1 -= arg2
					arg2 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg1--
								if arg1 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg0, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>7, int(int32(arg8))>>7)
								arg5 += var11
								arg3 += var9
								arg8 += var12
								arg6 += var10
								arg0 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg0, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>7, int(int32(arg7))>>7)
						arg4 += var13
						arg3 += var9
						arg7 += var14
						arg6 += var10
						arg0 += pix2d.Width2D
					}
				}
			}
		}
	} else if arg1 <= arg2 {
		if arg1 < pix2d.ClipMaxY {
			arg2 = min(arg2, pix2d.ClipMaxY)
			arg0 = min(arg0, pix2d.ClipMaxY)
			if arg2 < arg0 {
				arg4 <<= 0x10
				arg3 = arg4
				arg7 <<= 0xF
				arg6 = arg7
				if arg1 < 0 {
					arg3 -= var9 * arg1
					arg4 -= var11 * arg1
					arg6 -= var10 * arg1
					arg7 -= var12 * arg1
					arg1 = 0
				}
				arg5 <<= 0x10
				arg8 <<= 0xF
				if arg2 < 0 {
					arg5 -= var13 * arg2
					arg8 -= var14 * arg2
					arg2 = 0
				}
				if arg1 != arg2 && var9 < var11 || arg1 == arg2 && var9 > var13 {
					arg0 -= arg2
					arg2 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg0--
								if arg0 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg1, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>7, int(int32(arg8))>>7)
								arg3 += var9
								arg5 += var13
								arg6 += var10
								arg8 += var14
								arg1 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg1, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>7, int(int32(arg7))>>7)
						arg3 += var9
						arg4 += var11
						arg6 += var10
						arg7 += var12
						arg1 += pix2d.Width2D
					}
				} else {
					arg0 -= arg2
					arg2 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg0--
								if arg0 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg1, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>7, int(int32(arg6))>>7)
								arg3 += var9
								arg5 += var13
								arg6 += var10
								arg8 += var14
								arg1 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg1, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>7, int(int32(arg6))>>7)
						arg3 += var9
						arg4 += var11
						arg6 += var10
						arg7 += var12
						arg1 += pix2d.Width2D
					}
				}
			} else {
				arg4 <<= 0x10
				arg5 = arg4
				arg7 <<= 0xF
				arg8 = arg7
				if arg1 < 0 {
					arg5 -= var9 * arg1
					arg4 -= var11 * arg1
					arg8 -= var10 * arg1
					arg7 -= var12 * arg1
					arg1 = 0
				}
				arg3 <<= 0x10
				arg6 <<= 0xF
				if arg0 < 0 {
					arg3 -= var13 * arg0
					arg6 -= var14 * arg0
					arg0 = 0
				}
				if var9 < var11 {
					arg2 -= arg0
					arg0 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg0--
						if arg0 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg1, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>7, int(int32(arg7))>>7)
								arg3 += var13
								arg4 += var11
								arg6 += var14
								arg7 += var12
								arg1 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg1, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>7, int(int32(arg7))>>7)
						arg5 += var9
						arg4 += var11
						arg8 += var10
						arg7 += var12
						arg1 += pix2d.Width2D
					}
				} else {
					arg2 -= arg0
					arg0 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg0--
						if arg0 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								GouraudRaster(pix2d.Data, arg1, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>7, int(int32(arg6))>>7)
								arg3 += var13
								arg4 += var11
								arg6 += var14
								arg7 += var12
								arg1 += pix2d.Width2D
							}
						}
						GouraudRaster(pix2d.Data, arg1, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>7, int(int32(arg8))>>7)
						arg5 += var9
						arg4 += var11
						arg8 += var10
						arg7 += var12
						arg1 += pix2d.Width2D
					}
				}
			}
		}
	} else if arg2 < pix2d.ClipMaxY {
		arg0 = min(arg0, pix2d.ClipMaxY)
		arg1 = min(arg1, pix2d.ClipMaxY)
		if arg0 < arg1 {
			arg5 <<= 0x10
			arg4 = arg5
			arg8 <<= 0xF
			arg7 = arg8
			if arg2 < 0 {
				arg4 -= var11 * arg2
				arg5 -= var13 * arg2
				arg7 -= var12 * arg2
				arg8 -= var14 * arg2
				arg2 = 0
			}
			arg3 <<= 0x10
			arg6 <<= 0xF
			if arg0 < 0 {
				arg3 -= var9 * arg0
				arg6 -= var10 * arg0
				arg0 = 0
			}
			if var11 < var13 {
				arg1 -= arg0
				arg0 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg0--
					if arg0 < 0 {
						for {
							arg1--
							if arg1 < 0 {
								return
							}
							GouraudRaster(pix2d.Data, arg2, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>7, int(int32(arg6))>>7)
							arg4 += var11
							arg3 += var9
							arg7 += var12
							arg6 += var10
							arg2 += pix2d.Width2D
						}
					}
					GouraudRaster(pix2d.Data, arg2, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>7, int(int32(arg8))>>7)
					arg4 += var11
					arg5 += var13
					arg7 += var12
					arg8 += var14
					arg2 += pix2d.Width2D
				}
			} else {
				arg1 -= arg0
				arg0 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg0--
					if arg0 < 0 {
						for {
							arg1--
							if arg1 < 0 {
								return
							}
							GouraudRaster(pix2d.Data, arg2, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>7, int(int32(arg7))>>7)
							arg4 += var11
							arg3 += var9
							arg7 += var12
							arg6 += var10
							arg2 += pix2d.Width2D
						}
					}
					GouraudRaster(pix2d.Data, arg2, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>7, int(int32(arg7))>>7)
					arg4 += var11
					arg5 += var13
					arg7 += var12
					arg8 += var14
					arg2 += pix2d.Width2D
				}
			}
		} else {
			arg5 <<= 0x10
			arg3 = arg5
			arg8 <<= 0xF
			arg6 = arg8
			if arg2 < 0 {
				arg3 -= var11 * arg2
				arg5 -= var13 * arg2
				arg6 -= var12 * arg2
				arg8 -= var14 * arg2
				arg2 = 0
			}
			arg4 <<= 0x10
			arg7 <<= 0xF
			if arg1 < 0 {
				arg4 -= var9 * arg1
				arg7 -= var10 * arg1
				arg1 = 0
			}
			if var11 < var13 {
				arg0 -= arg1
				arg1 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg1--
					if arg1 < 0 {
						for {
							arg0--
							if arg0 < 0 {
								return
							}
							GouraudRaster(pix2d.Data, arg2, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>7, int(int32(arg8))>>7)
							arg4 += var9
							arg5 += var13
							arg7 += var10
							arg8 += var14
							arg2 += pix2d.Width2D
						}
					}
					GouraudRaster(pix2d.Data, arg2, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>7, int(int32(arg8))>>7)
					arg3 += var11
					arg5 += var13
					arg6 += var12
					arg8 += var14
					arg2 += pix2d.Width2D
				}
			} else {
				arg0 -= arg1
				arg1 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg1--
					if arg1 < 0 {
						for {
							arg0--
							if arg0 < 0 {
								return
							}
							GouraudRaster(pix2d.Data, arg2, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>7, int(int32(arg7))>>7)
							arg4 += var9
							arg5 += var13
							arg7 += var10
							arg8 += var14
							arg2 += pix2d.Width2D
						}
					}
					GouraudRaster(pix2d.Data, arg2, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>7, int(int32(arg6))>>7)
					arg3 += var11
					arg5 += var13
					arg6 += var12
					arg8 += var14
					arg2 += pix2d.Width2D
				}
			}
		}
	}
}

func GouraudRaster(arg0 []int, arg1, arg4, arg5, arg6, arg7 int) {
	var8 := 0
	var9 := 0
	var10 := 0
	var11 := 0
	var17 := 0
	if LowDetail {
		arg3 := 0
		if HClip {
			if arg5-arg4 > 3 {
				var8 = (arg7 - arg6) / (arg5 - arg4)
			} else {
				var8 = 0
			}
			arg5 = min(arg5, pix2d.SafeWidth)
			if arg4 < 0 {
				arg6 -= arg4 * var8
				arg4 = 0
			}
			if arg4 >= arg5 {
				return
			}
			arg1 += arg4
			arg3 = (arg5 - arg4) >> 2
			var8 <<= 0x2
		} else if arg4 < arg5 {
			arg1 += arg4
			arg3 = (arg5 - arg4) >> 2
			if arg3 > 0 {
				// Java: Pix3D.java:889 (pin 01f16088) — 32-bit product wraps before
				// the >>15 (overflows on steep colour deltas over short spans; audit
				// pix3d-B-01, parity backport of rev-254's wrap). Masked for the tri
				// goldens/icons: overflow needs |arg7-arg6| >= 2^31/32768 = 65_536,
				// far above any golden colour delta.
				var8 = int(int32((arg7-arg6)*DivTable[arg3])) >> 15
			} else {
				var8 = 0
			}
		} else {
			return
		}
		var13 := 0
		if Trans == 0 {
			for {
				arg3--
				if arg3 < 0 {
					var17 = (arg5 - arg4) & 0x3
					if var17 > 0 {
						var11 = ColourTable[arg6>>8]
						for ok := true; ok; ok = var17 > 0 {
							arg0[arg1] = var11
							arg1++
							var17--
						}
						return
					}
					break
				}
				var11 = ColourTable[arg6>>8]
				arg6 += var8
				var13 = arg1 + 1
				arg0[arg1] = var11
				var14 := var13 + 1
				arg0[var13] = var11
				var15 := var14 + 1
				arg0[var14] = var11
				arg1 = var15 + 1
				arg0[var15] = var11
			}
		} else {
			var9 = Trans
			var10 = 256 - Trans
			for {
				arg3--
				if arg3 < 0 {
					var17 = (arg5 - arg4) & 0x3
					if var17 > 0 {
						var11 = ColourTable[arg6>>8]
						var11 = ((((var11 & 0xFF00FF) * var10) >> 8) & 0xFF00FF) + ((((var11 & 0xFF00) * var10) >> 8) & 0xFF00)
						for ok := true; ok; ok = var17 > 0 {
							arg1++
							arg0[arg1-1] = var11 + ((((arg0[arg1] & 0xFF00FF) * var9) >> 8) & 0xFF00FF) + ((((arg0[arg1] & 0xFF00) * var9) >> 8) & 0xFF00)
							var17--
						}
					}
					break
				}
				var11 = ColourTable[arg6>>8]
				arg6 += var8
				var11 = ((((var11 & 0xFF00FF) * var10) >> 8) & 0xFF00FF) + ((((var11 & 0xFF00) * var10) >> 8) & 0xFF00)
				var13 = arg1 + 1
				arg0[arg1] = var11 + ((((arg0[var13] & 0xFF00FF) * var9) >> 8) & 0xFF00FF) + ((((arg0[var13] & 0xFF00) * var9) >> 8) & 0xFF00)
				var13++
				arg0[var13-1] = var11 + ((((arg0[var13] & 0xFF00FF) * var9) >> 8) & 0xFF00FF) + ((((arg0[var13] & 0xFF00) * var9) >> 8) & 0xFF00)
				var13++
				arg0[var13-1] = var11 + ((((arg0[var13] & 0xFF00FF) * var9) >> 8) & 0xFF00FF) + ((((arg0[var13] & 0xFF00) * var9) >> 8) & 0xFF00)
				arg1 = var13 + 1
				arg0[var13] = var11 + ((((arg0[arg1] & 0xFF00FF) * var9) >> 8) & 0xFF00FF) + ((((arg0[arg1] & 0xFF00) * var9) >> 8) & 0xFF00)
			}
		}
	} else if arg4 < arg5 {
		var8 = (arg7 - arg6) / (arg5 - arg4)
		if HClip {
			arg5 = min(arg5, pix2d.SafeWidth)
			if arg4 < 0 {
				arg6 -= arg4 * var8
				arg4 = 0
			}
			if arg4 >= arg5 {
				return
			}
		}
		var16 := arg1 + arg4
		var17 = arg5 - arg4
		if Trans == 0 {
			for ok := true; ok; ok = var17 > 0 {
				arg0[var16] = ColourTable[arg6>>8]
				var16++
				arg6 += var8
				var17--
			}
		} else {
			var9 = Trans
			var10 = 256 - Trans
			for ok := true; ok; ok = var17 > 0 {
				var11 = ColourTable[arg6>>8]
				arg6 += var8
				var12 := ((((var11 & 0xFF00FF) * var10) >> 8) & 0xFF00FF) + ((((var11 & 0xFF00) * var10) >> 8) & 0xFF00)
				var16++
				arg0[var16-1] = var12 + ((((arg0[var16] & 0xFF00FF) * var9) >> 8) & 0xFF00FF) + ((((arg0[var16] & 0xFF00) * var9) >> 8) & 0xFF00)
				var17--
			}
		}
	}
}

func FlatTriangle(arg0, arg1, arg2, arg3, arg4, arg5, arg6 int) {
	// 32-bit slopes and int32-narrowed hand-offs to flatRaster, as in
	// GouraudTriangle (Pix3D.java:984-992 @01f1608).
	var7 := 0
	if arg1 != arg0 {
		var7 = int(int32((arg4-arg3)<<16) / int32(arg1-arg0))
	}
	var8 := 0
	if arg2 != arg1 {
		var8 = int(int32((arg5-arg4)<<16) / int32(arg2-arg1))
	}
	var9 := 0
	if arg2 != arg0 {
		var9 = int(int32((arg3-arg5)<<16) / int32(arg0-arg2))
	}
	if arg0 <= arg1 && arg0 <= arg2 {
		if arg0 < pix2d.ClipMaxY {
			arg1 = min(arg1, pix2d.ClipMaxY)
			arg2 = min(arg2, pix2d.ClipMaxY)
			if arg1 < arg2 {
				arg3 <<= 0x10
				arg5 = arg3
				if arg0 < 0 {
					arg5 -= var9 * arg0
					arg3 -= var7 * arg0
					arg0 = 0
				}
				arg4 <<= 0x10
				if arg1 < 0 {
					arg4 -= var8 * arg1
					arg1 = 0
				}
				if arg0 != arg1 && var9 < var7 || arg0 == arg1 && var9 > var8 {
					arg2 -= arg1
					arg1 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg1--
						if arg1 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg5))>>16, int(int32(arg4))>>16)
								arg5 += var9
								arg4 += var8
								arg0 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg5))>>16, int(int32(arg3))>>16)
						arg5 += var9
						arg3 += var7
						arg0 += pix2d.Width2D
					}
				} else {
					arg2 -= arg1
					arg1 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg1--
						if arg1 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg4))>>16, int(int32(arg5))>>16)
								arg5 += var9
								arg4 += var8
								arg0 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg3))>>16, int(int32(arg5))>>16)
						arg5 += var9
						arg3 += var7
						arg0 += pix2d.Width2D
					}
				}
			} else {
				arg3 <<= 0x10
				arg4 = arg3
				if arg0 < 0 {
					arg4 -= var9 * arg0
					arg3 -= var7 * arg0
					arg0 = 0
				}
				arg5 <<= 0x10
				if arg2 < 0 {
					arg5 -= var8 * arg2
					arg2 = 0
				}
				if arg0 != arg2 && var9 < var7 || arg0 == arg2 && var8 > var7 {
					arg1 -= arg2
					arg2 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg1--
								if arg1 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg5))>>16, int(int32(arg3))>>16)
								arg5 += var8
								arg3 += var7
								arg0 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg4))>>16, int(int32(arg3))>>16)
						arg4 += var9
						arg3 += var7
						arg0 += pix2d.Width2D
					}
				} else {
					arg1 -= arg2
					arg2 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg1--
								if arg1 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg3))>>16, int(int32(arg5))>>16)
								arg5 += var8
								arg3 += var7
								arg0 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg0, arg6, int(int32(arg3))>>16, int(int32(arg4))>>16)
						arg4 += var9
						arg3 += var7
						arg0 += pix2d.Width2D
					}
				}
			}
		}
	} else if arg1 <= arg2 {
		if arg1 < pix2d.ClipMaxY {
			arg2 = min(arg2, pix2d.ClipMaxY)
			arg0 = min(arg0, pix2d.ClipMaxY)
			if arg2 < arg0 {
				arg4 <<= 0x10
				arg3 = arg4
				if arg1 < 0 {
					arg3 -= var7 * arg1
					arg4 -= var8 * arg1
					arg1 = 0
				}
				arg5 <<= 0x10
				if arg2 < 0 {
					arg5 -= var9 * arg2
					arg2 = 0
				}
				if arg1 != arg2 && var7 < var8 || arg1 == arg2 && var7 > var9 {
					arg0 -= arg2
					arg2 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg0--
								if arg0 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg3))>>16, int(int32(arg5))>>16)
								arg3 += var7
								arg5 += var9
								arg1 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg3))>>16, int(int32(arg4))>>16)
						arg3 += var7
						arg4 += var8
						arg1 += pix2d.Width2D
					}
				} else {
					arg0 -= arg2
					arg2 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg0--
								if arg0 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg5))>>16, int(int32(arg3))>>16)
								arg3 += var7
								arg5 += var9
								arg1 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg4))>>16, int(int32(arg3))>>16)
						arg3 += var7
						arg4 += var8
						arg1 += pix2d.Width2D
					}
				}
			} else {
				arg4 <<= 0x10
				arg5 = arg4
				if arg1 < 0 {
					arg5 -= var7 * arg1
					arg4 -= var8 * arg1
					arg1 = 0
				}
				arg3 <<= 0x10
				if arg0 < 0 {
					arg3 -= var9 * arg0
					arg0 = 0
				}
				if var7 < var8 {
					arg2 -= arg0
					arg0 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg0--
						if arg0 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg3))>>16, int(int32(arg4))>>16)
								arg3 += var9
								arg4 += var8
								arg1 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg5))>>16, int(int32(arg4))>>16)
						arg5 += var7
						arg4 += var8
						arg1 += pix2d.Width2D
					}
				} else {
					arg2 -= arg0
					arg0 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg0--
						if arg0 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg4))>>16, int(int32(arg3))>>16)
								arg3 += var9
								arg4 += var8
								arg1 += pix2d.Width2D
							}
						}
						FlatRaster(pix2d.Data, arg1, arg6, int(int32(arg4))>>16, int(int32(arg5))>>16)
						arg5 += var7
						arg4 += var8
						arg1 += pix2d.Width2D
					}
				}
			}
		}
	} else if arg2 < pix2d.ClipMaxY {
		arg0 = min(arg0, pix2d.ClipMaxY)
		arg1 = min(arg1, pix2d.ClipMaxY)
		if arg0 < arg1 {
			arg5 <<= 0x10
			arg4 = arg5
			if arg2 < 0 {
				arg4 -= var8 * arg2
				arg5 -= var9 * arg2
				arg2 = 0
			}
			arg3 <<= 0x10
			if arg0 < 0 {
				arg3 -= var7 * arg0
				arg0 = 0
			}
			if var8 < var9 {
				arg1 -= arg0
				arg0 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg0--
					if arg0 < 0 {
						for {
							arg1--
							if arg1 < 0 {
								return
							}
							FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg4))>>16, int(int32(arg3))>>16)
							arg4 += var8
							arg3 += var7
							arg2 += pix2d.Width2D
						}
					}
					FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg4))>>16, int(int32(arg5))>>16)
					arg4 += var8
					arg5 += var9
					arg2 += pix2d.Width2D
				}
			} else {
				arg1 -= arg0
				arg0 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg0--
					if arg0 < 0 {
						for {
							arg1--
							if arg1 < 0 {
								return
							}
							FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg3))>>16, int(int32(arg4))>>16)
							arg4 += var8
							arg3 += var7
							arg2 += pix2d.Width2D
						}
					}
					FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg5))>>16, int(int32(arg4))>>16)
					arg4 += var8
					arg5 += var9
					arg2 += pix2d.Width2D
				}
			}
		} else {
			arg5 <<= 0x10
			arg3 = arg5
			if arg2 < 0 {
				arg3 -= var8 * arg2
				arg5 -= var9 * arg2
				arg2 = 0
			}
			arg4 <<= 0x10
			if arg1 < 0 {
				arg4 -= var7 * arg1
				arg1 = 0
			}
			if var8 < var9 {
				arg0 -= arg1
				arg1 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg1--
					if arg1 < 0 {
						for {
							arg0--
							if arg0 < 0 {
								return
							}
							FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg4))>>16, int(int32(arg5))>>16)
							arg4 += var7
							arg5 += var9
							arg2 += pix2d.Width2D
						}
					}
					FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg3))>>16, int(int32(arg5))>>16)
					arg3 += var8
					arg5 += var9
					arg2 += pix2d.Width2D
				}
			} else {
				arg0 -= arg1
				arg1 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg1--
					if arg1 < 0 {
						for {
							arg0--
							if arg0 < 0 {
								return
							}
							FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg5))>>16, int(int32(arg4))>>16)
							arg4 += var7
							arg5 += var9
							arg2 += pix2d.Width2D
						}
					}
					FlatRaster(pix2d.Data, arg2, arg6, int(int32(arg5))>>16, int(int32(arg3))>>16)
					arg3 += var8
					arg5 += var9
					arg2 += pix2d.Width2D
				}
			}
		}
	}
}

func FlatRaster(arg0 []int, arg1, arg2, arg4, arg5 int) {
	if HClip {
		arg5 = min(arg5, pix2d.SafeWidth)
		arg4 = max(arg4, 0)
	}
	if arg4 >= arg5 {
		return
	}
	arg1 += arg4
	var15 := (arg5 - arg4) >> 2
	var8 := 0
	if Trans == 0 {
		for {
			var15--
			if var15 < 0 {
				var15 = (arg5 - arg4) & 0x3
				for {
					var15--
					if var15 < 0 {
						return
					}
					arg0[arg1] = arg2
					arg1++
				}
			}
			var8 = arg1 + 1
			arg0[arg1] = arg2
			arg0[var8] = arg2
			var8++
			arg0[var8] = arg2
			var8++
			arg1 = var8 + 1
			arg0[var8] = arg2
		}
	}
	var6 := Trans
	var7 := 256 - Trans
	var10 := ((((arg2 & 0xFF00FF) * var7) >> 8) & 0xFF00FF) + ((((arg2 & 0xFF00) * var7) >> 8) & 0xFF00)
	for {
		var15--
		if var15 < 0 {
			var15 = (arg5 - arg4) & 0x3
			for {
				var15--
				if var15 < 0 {
					return
				}
				arg1++
				arg0[arg1-1] = var10 + ((((arg0[arg1] & 0xFF00FF) * var6) >> 8) & 0xFF00FF) + ((((arg0[arg1] & 0xFF00) * var6) >> 8) & 0xFF00)
			}
		}
		var8 = arg1 + 1
		arg0[arg1] = var10 + ((((arg0[var8] & 0xFF00FF) * var6) >> 8) & 0xFF00FF) + ((((arg0[var8] & 0xFF00) * var6) >> 8) & 0xFF00)
		var9 := var8 + 1
		arg0[var8] = var10 + ((((arg0[var9] & 0xFF00FF) * var6) >> 8) & 0xFF00FF) + ((((arg0[var9] & 0xFF00) * var6) >> 8) & 0xFF00)
		var11 := var9 + 1
		arg0[var9] = var10 + ((((arg0[var11] & 0xFF00FF) * var6) >> 8) & 0xFF00FF) + ((((arg0[var11] & 0xFF00) * var6) >> 8) & 0xFF00)
		arg1 = var11 + 1
		arg0[var11] = var10 + ((((arg0[arg1] & 0xFF00FF) * var6) >> 8) & 0xFF00FF) + ((((arg0[arg1] & 0xFF00) * var6) >> 8) & 0xFF00)
	}
}

func TextureTriangle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15, arg16, arg17, arg18 int) {
	var19 := GetTexels(arg18)
	Opaque = !TextureTranslucent[arg18]
	// Java: Pix3D.java:1452-1460 (pin 01f16088) — the u/v/w gradient
	// cross-products and their per-scanline accumulation are 32-bit int
	// arithmetic in Java (wrap mod 2^32). Typed int32 here so Go reproduces the
	// wrap; sign-extended back to int at the textureRaster hand-off (audit
	// pix3d-2-01, backport for the F2 overflow golden: the uStride var21<<8 =
	// 2_457_600_000 exceeds int32 max and Java folds it to a negative int32).
	var36 := int32(arg9 - arg10)
	var38 := int32(arg12 - arg13)
	var40 := int32(arg15 - arg16)
	var37 := int32(arg11 - arg9)
	var39 := int32(arg14 - arg12)
	var41 := int32(arg17 - arg15)
	var20 := (var37*int32(arg12) - var39*int32(arg9)) << 14
	var21 := (var39*int32(arg15) - var41*int32(arg12)) << 8
	var22 := (var41*int32(arg9) - var37*int32(arg15)) << 5
	var23 := (var36*int32(arg12) - var38*int32(arg9)) << 14
	var24 := (var38*int32(arg15) - var40*int32(arg12)) << 8
	var25 := (var40*int32(arg9) - var36*int32(arg15)) << 5
	var26 := (var38*var37 - var36*var39) << 14
	var27 := (var40*var39 - var38*var41) << 8
	var28 := (var36*var41 - var40*var37) << 5
	// 32-bit slopes and int32-narrowed hand-offs to textureRaster, as in
	// GouraudTriangle (Pix3D.java:1464-1477 @01f1608).
	var29 := 0
	var30 := 0
	if arg1 != arg0 {
		var29 = int(int32((arg4-arg3)<<16) / int32(arg1-arg0))
		var30 = int(int32((arg7-arg6)<<16) / int32(arg1-arg0))
	}
	var31 := 0
	var32 := 0
	if arg2 != arg1 {
		var31 = int(int32((arg5-arg4)<<16) / int32(arg2-arg1))
		var32 = int(int32((arg8-arg7)<<16) / int32(arg2-arg1))
	}
	var33 := 0
	var34 := 0
	if arg2 != arg0 {
		var33 = int(int32((arg3-arg5)<<16) / int32(arg0-arg2))
		var34 = int(int32((arg6-arg8)<<16) / int32(arg0-arg2))
	}
	var35 := int32(0)
	if arg0 <= arg1 && arg0 <= arg2 {
		if arg0 < pix2d.ClipMaxY {
			arg1 = min(arg1, pix2d.ClipMaxY)
			arg2 = min(arg2, pix2d.ClipMaxY)
			if arg1 < arg2 {
				arg3 <<= 0x10
				arg5 = arg3
				arg6 <<= 0x10
				arg8 = arg6
				if arg0 < 0 {
					arg5 -= var33 * arg0
					arg3 -= var29 * arg0
					arg8 -= var34 * arg0
					arg6 -= var30 * arg0
					arg0 = 0
				}
				arg4 <<= 0x10
				arg7 <<= 0x10
				if arg1 < 0 {
					arg4 -= var31 * arg1
					arg7 -= var32 * arg1
					arg1 = 0
				}
				var35 = int32(arg0 - CenterH3D)
				var20 += var22 * var35
				var23 += var25 * var35
				var26 += var28 * var35
				if arg0 != arg1 && var33 < var29 || arg0 == arg1 && var33 > var31 {
					arg2 -= arg1
					arg1 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg1--
						if arg1 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg5 += var33
								arg4 += var31
								arg8 += var34
								arg7 += var32
								arg0 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg5 += var33
						arg3 += var29
						arg8 += var34
						arg6 += var30
						arg0 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				} else {
					arg2 -= arg1
					arg1 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg1--
						if arg1 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg5 += var33
								arg4 += var31
								arg8 += var34
								arg7 += var32
								arg0 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg5 += var33
						arg3 += var29
						arg8 += var34
						arg6 += var30
						arg0 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				}
			} else {
				arg3 <<= 0x10
				arg4 = arg3
				arg6 <<= 0x10
				arg7 = arg6
				if arg0 < 0 {
					arg4 -= var33 * arg0
					arg3 -= var29 * arg0
					arg7 -= var34 * arg0
					arg6 -= var30 * arg0
					arg0 = 0
				}
				arg5 <<= 0x10
				arg8 <<= 0x10
				if arg2 < 0 {
					arg5 -= var31 * arg2
					arg8 -= var32 * arg2
					arg2 = 0
				}
				var35 = int32(arg0 - CenterH3D)
				var20 += var22 * var35
				var23 += var25 * var35
				var26 += var28 * var35
				if (arg0 == arg2 || var33 >= var29) && (arg0 != arg2 || var31 <= var29) {
					arg1 -= arg2
					arg2 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg1--
								if arg1 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg5 += var31
								arg3 += var29
								arg8 += var32
								arg6 += var30
								arg0 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg4 += var33
						arg3 += var29
						arg7 += var34
						arg6 += var30
						arg0 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				} else {
					arg1 -= arg2
					arg2 -= arg0
					arg0 = LineOffset[arg0]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg1--
								if arg1 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg5 += var31
								arg3 += var29
								arg8 += var32
								arg6 += var30
								arg0 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg0, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg4 += var33
						arg3 += var29
						arg7 += var34
						arg6 += var30
						arg0 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				}
			}
		}
	} else if arg1 <= arg2 {
		if arg1 < pix2d.ClipMaxY {
			arg2 = min(arg2, pix2d.ClipMaxY)
			arg0 = min(arg0, pix2d.ClipMaxY)
			if arg2 < arg0 {
				arg4 <<= 0x10
				arg3 = arg4
				arg7 <<= 0x10
				arg6 = arg7
				if arg1 < 0 {
					arg3 -= var29 * arg1
					arg4 -= var31 * arg1
					arg6 -= var30 * arg1
					arg7 -= var32 * arg1
					arg1 = 0
				}
				arg5 <<= 0x10
				arg8 <<= 0x10
				if arg2 < 0 {
					arg5 -= var33 * arg2
					arg8 -= var34 * arg2
					arg2 = 0
				}
				var35 = int32(arg1 - CenterH3D)
				var20 += var22 * var35
				var23 += var25 * var35
				var26 += var28 * var35
				if arg1 != arg2 && var29 < var31 || arg1 == arg2 && var29 > var33 {
					arg0 -= arg2
					arg2 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg0--
								if arg0 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg3 += var29
								arg5 += var33
								arg6 += var30
								arg8 += var34
								arg1 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg3 += var29
						arg4 += var31
						arg6 += var30
						arg7 += var32
						arg1 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				} else {
					arg0 -= arg2
					arg2 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg2--
						if arg2 < 0 {
							for {
								arg0--
								if arg0 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg3 += var29
								arg5 += var33
								arg6 += var30
								arg8 += var34
								arg1 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg3 += var29
						arg4 += var31
						arg6 += var30
						arg7 += var32
						arg1 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				}
			} else {
				arg4 <<= 0x10
				arg5 = arg4
				arg7 <<= 0x10
				arg8 = arg7
				if arg1 < 0 {
					arg5 -= var29 * arg1
					arg4 -= var31 * arg1
					arg8 -= var30 * arg1
					arg7 -= var32 * arg1
					arg1 = 0
				}
				arg3 <<= 0x10
				arg6 <<= 0x10
				if arg0 < 0 {
					arg3 -= var33 * arg0
					arg6 -= var34 * arg0
					arg0 = 0
				}
				var35 = int32(arg1 - CenterH3D)
				var20 += var22 * var35
				var23 += var25 * var35
				var26 += var28 * var35
				if var29 < var31 {
					arg2 -= arg0
					arg0 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg0--
						if arg0 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg3 += var33
								arg4 += var31
								arg6 += var34
								arg7 += var32
								arg1 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg5 += var29
						arg4 += var31
						arg8 += var30
						arg7 += var32
						arg1 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				} else {
					arg2 -= arg0
					arg0 -= arg1
					arg1 = LineOffset[arg1]
					for {
						arg0--
						if arg0 < 0 {
							for {
								arg2--
								if arg2 < 0 {
									return
								}
								TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
								arg3 += var33
								arg4 += var31
								arg6 += var34
								arg7 += var32
								arg1 += pix2d.Width2D
								var20 += var22
								var23 += var25
								var26 += var28
							}
						}
						TextureRaster(pix2d.Data, var19, 0, 0, arg1, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
						arg5 += var29
						arg4 += var31
						arg8 += var30
						arg7 += var32
						arg1 += pix2d.Width2D
						var20 += var22
						var23 += var25
						var26 += var28
					}
				}
			}
		}
	} else if arg2 < pix2d.ClipMaxY {
		arg0 = min(arg0, pix2d.ClipMaxY)
		arg1 = min(arg1, pix2d.ClipMaxY)
		if arg0 < arg1 {
			arg5 <<= 0x10
			arg4 = arg5
			arg8 <<= 0x10
			arg7 = arg8
			if arg2 < 0 {
				arg4 -= var31 * arg2
				arg5 -= var33 * arg2
				arg7 -= var32 * arg2
				arg8 -= var34 * arg2
				arg2 = 0
			}
			arg3 <<= 0x10
			arg6 <<= 0x10
			if arg0 < 0 {
				arg3 -= var29 * arg0
				arg6 -= var30 * arg0
				arg0 = 0
			}
			var35 = int32(arg2 - CenterH3D)
			var20 += var22 * var35
			var23 += var25 * var35
			var26 += var28 * var35
			if var31 < var33 {
				arg1 -= arg0
				arg0 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg0--
					if arg0 < 0 {
						for {
							arg1--
							if arg1 < 0 {
								return
							}
							TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg4))>>16, int(int32(arg3))>>16, int(int32(arg7))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
							arg4 += var31
							arg3 += var29
							arg7 += var32
							arg6 += var30
							arg2 += pix2d.Width2D
							var20 += var22
							var23 += var25
							var26 += var28
						}
					}
					TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
					arg4 += var31
					arg5 += var33
					arg7 += var32
					arg8 += var34
					arg2 += pix2d.Width2D
					var20 += var22
					var23 += var25
					var26 += var28
				}
			} else {
				arg1 -= arg0
				arg0 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg0--
					if arg0 < 0 {
						for {
							arg1--
							if arg1 < 0 {
								return
							}
							TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg3))>>16, int(int32(arg4))>>16, int(int32(arg6))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
							arg4 += var31
							arg3 += var29
							arg7 += var32
							arg6 += var30
							arg2 += pix2d.Width2D
							var20 += var22
							var23 += var25
							var26 += var28
						}
					}
					TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
					arg4 += var31
					arg5 += var33
					arg7 += var32
					arg8 += var34
					arg2 += pix2d.Width2D
					var20 += var22
					var23 += var25
					var26 += var28
				}
			}
		} else {
			arg5 <<= 0x10
			arg3 = arg5
			arg8 <<= 0x10
			arg6 = arg8
			if arg2 < 0 {
				arg3 -= var31 * arg2
				arg5 -= var33 * arg2
				arg6 -= var32 * arg2
				arg8 -= var34 * arg2
				arg2 = 0
			}
			arg4 <<= 0x10
			arg7 <<= 0x10
			if arg1 < 0 {
				arg4 -= var29 * arg1
				arg7 -= var30 * arg1
				arg1 = 0
			}
			var35 = int32(arg2 - CenterH3D)
			var20 += var22 * var35
			var23 += var25 * var35
			var26 += var28 * var35
			if var31 < var33 {
				arg0 -= arg1
				arg1 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg1--
					if arg1 < 0 {
						for {
							arg0--
							if arg0 < 0 {
								return
							}
							TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg4))>>16, int(int32(arg5))>>16, int(int32(arg7))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
							arg4 += var29
							arg5 += var33
							arg7 += var30
							arg8 += var34
							arg2 += pix2d.Width2D
							var20 += var22
							var23 += var25
							var26 += var28
						}
					}
					TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg3))>>16, int(int32(arg5))>>16, int(int32(arg6))>>8, int(int32(arg8))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
					arg3 += var31
					arg5 += var33
					arg6 += var32
					arg8 += var34
					arg2 += pix2d.Width2D
					var20 += var22
					var23 += var25
					var26 += var28
				}
			} else {
				arg0 -= arg1
				arg1 -= arg2
				arg2 = LineOffset[arg2]
				for {
					arg1--
					if arg1 < 0 {
						for {
							arg0--
							if arg0 < 0 {
								return
							}
							TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg5))>>16, int(int32(arg4))>>16, int(int32(arg8))>>8, int(int32(arg7))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
							arg4 += var29
							arg5 += var33
							arg7 += var30
							arg8 += var34
							arg2 += pix2d.Width2D
							var20 += var22
							var23 += var25
							var26 += var28
						}
					}
					TextureRaster(pix2d.Data, var19, 0, 0, arg2, int(int32(arg5))>>16, int(int32(arg3))>>16, int(int32(arg8))>>8, int(int32(arg6))>>8, int(var20), int(var23), int(var26), int(var21), int(var24), int(var27))
					arg3 += var31
					arg5 += var33
					arg6 += var32
					arg8 += var34
					arg2 += pix2d.Width2D
					var20 += var22
					var23 += var25
					var26 += var28
				}
			}
		}
	}
}

func TextureRaster(arg0 []int, arg1 []int, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14 int) {
	if arg5 >= arg6 {
		return
	}
	var15 := 0
	var16 := 0
	if HClip {
		var15 = (arg8 - arg7) / (arg6 - arg5)
		arg6 = min(arg6, pix2d.SafeWidth)
		if arg5 < 0 {
			arg7 -= arg5 * var15
			arg5 = 0
		}
		if arg5 >= arg6 {
			return
		}
		var16 = (arg6 - arg5) >> 3
		var15 <<= 0xC
		arg7 <<= 0x9
	} else {
		if arg6-arg5 > 7 {
			var16 = (arg6 - arg5) >> 3
			// Java: Pix3D.java:2076 (pin 01f16088) — 32-bit product wraps before
			// the >>6 (overflows on bright wide textured triangles; audit
			// pix3d-3-03, backport of 0700e33 audit G3). Masked for the tri
			// goldens/icons: overflow needs |arg8-arg7|*DivTable[var16] >= 2^31,
			// i.e. |arg8-arg7| >= 65_536 at DivTable max 32768; the goldens'
			// shade span (<= 200<<8 = 51_200) stays below it.
			var15 = int(int32((arg8-arg7)*DivTable[var16])) >> 6
		} else {
			var16 = 0
			var15 = 0
		}
		arg7 <<= 0x9
	}
	arg4 += arg5
	var17 := 0
	var18 := 0
	var19 := 0
	var20 := 0
	var21 := 0
	var22 := 0
	var23 := 0
	var25 := 0
	var32 := 0
	var33 := 0
	var34 := 0
	if LowMem {
		var17 = 0
		var18 = 0
		var20 = arg5 - CenterW3D
		// Java: Pix3D.java:2262-2264 (pin 01f16088) — perspective numerators are
		// 32-bit int products that wrap mod 2^32 (audit pix3d-C-01). Masked by the
		// arg2 clamp on the F2 overflow golden, but wrapped for Java parity with
		// rev-254/274; the following P6 sums depend on the wrapped value.
		var32 = int(int32(arg9 + (arg12>>3)*var20))
		var33 = int(int32(arg10 + (arg13>>3)*var20))
		var34 = int(int32(arg11 + (arg14>>3)*var20))
		var19 = var34 >> 12
		if var19 != 0 {
			arg2 = var32 / var19
			arg3 = var33 / var19
			if arg2 < 0 {
				arg2 = 0
			} else if arg2 > 4032 {
				arg2 = 4032
			}
		}
		// Java: Pix3D.java:2275-2277 (pin 01f16088) — int sums wrap mod 2^32
		// before the >>12 divisor (backport of rev-274 audit P6 family).
		arg9 = int(int32(var32 + arg12))
		arg10 = int(int32(var33 + arg13))
		arg11 = int(int32(var34 + arg14))
		var19 = arg11 >> 12
		if var19 != 0 {
			var17 = arg9 / var19
			var18 = arg10 / var19
			if var17 < 7 {
				var17 = 7
			} else if var17 > 4032 {
				var17 = 4032
			}
		}
		var21 = (var17 - arg2) >> 3
		var22 = (var18 - arg3) >> 3
		arg2 += (arg7 >> 3) & 0xC0000
		// Java: Pix3D.java — `var23 = arg7 >> 23` is then used as a shift
		// count for `arg1[...] >> var23` (six sites in this function).
		// Java implicitly masks shift counts to 5 bits for int shifts, so
		// negative values from `arg7 >> 23` (which Java's int32 produces
		// once arg7 overflows past bit 31 through arg7 += var15 over many
		// pixels) silently become valid 0..31 shift counts. Go's int64
		// shift panics on negative counts and doesn't mask. Explicit
		// `& 0x1F` reproduces Java's behavior bit-for-bit: bits 23-27 of
		// arg7 are preserved through additive arithmetic regardless of
		// 32-vs-64-bit width, so masking the result of `arg7 >> 23` to
		// the low 5 bits matches Java's effective shift count exactly.
		var23 = (arg7 >> 23) & 0x1F
		if Opaque {
			for ; var16 > 0; var16-- {
				var25 = arg4 + 1
				arg0[arg4] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				arg2 += var21
				arg3 += var22
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				var25++
				arg2 += var21
				arg3 += var22
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				var25++
				arg2 += var21
				arg3 += var22
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				var25++
				arg2 += var21
				arg3 += var22
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				var25++
				arg2 += var21
				arg3 += var22
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				var25++
				arg2 += var21
				arg3 += var22
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				var25++
				arg2 += var21
				arg3 += var22
				arg4 = var25 + 1
				arg0[var25] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				arg2 = var17
				arg3 = var18
				// Java: Pix3D.java:2318-2320 (pin 01f16088) — int += wraps
				// mod 2^32 before the >>12 divisor (backport of rev-274 audit P6).
				arg9 = int(int32(arg9 + arg12))
				arg10 = int(int32(arg10 + arg13))
				arg11 = int(int32(arg11 + arg14))
				var19 = arg11 >> 12
				if var19 != 0 {
					var17 = arg9 / var19
					var18 = arg10 / var19
					if var17 < 7 {
						var17 = 7
					} else if var17 > 4032 {
						var17 = 4032
					}
				}
				var21 = (var17 - arg2) >> 3
				var22 = (var18 - arg3) >> 3
				arg7 += var15
				arg2 += (arg7 >> 3) & 0xC0000
				var23 = (arg7 >> 23) & 0x1F
			}
			var16 = (arg6 - arg5) & 0x7
			for ; var16 > 0; var16-- {
				arg0[arg4] = arg1[(arg3&0xFC0)+(arg2>>6)] >> var23
				arg4++
				arg2 += var21
				arg3 += var22
			}
		} else {
			for ; var16 > 0; var16-- {
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[arg4] = v
				}
				var25 = arg4 + 1
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				var25++
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				var25++
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				var25++
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				var25++
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				var25++
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				var25++
				arg2 += var21
				arg3 += var22
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[var25] = v
				}
				arg4 = var25 + 1
				arg2 = var17
				arg3 = var18
				// Java: Pix3D.java:2402-2404 (pin 01f16088) — int += wraps
				// mod 2^32 before the >>12 divisor (backport of rev-274 audit P6).
				arg9 = int(int32(arg9 + arg12))
				arg10 = int(int32(arg10 + arg13))
				arg11 = int(int32(arg11 + arg14))
				var19 = arg11 >> 12
				if var19 != 0 {
					var17 = arg9 / var19
					var18 = arg10 / var19
					if var17 < 7 {
						var17 = 7
					} else if var17 > 4032 {
						var17 = 4032
					}
				}
				var21 = (var17 - arg2) >> 3
				var22 = (var18 - arg3) >> 3
				arg7 += var15
				arg2 += (arg7 >> 3) & 0xC0000
				var23 = (arg7 >> 23) & 0x1F
			}
			var16 = (arg6 - arg5) & 0x7
			for ; var16 > 0; var16-- {
				if v := arg1[(arg3&0xFC0)+(arg2>>6)] >> var23; v != 0 {
					arg0[arg4] = v
				}
				arg4++
				arg2 += var21
				arg3 += var22
			}
		}
		return
	}
	var17 = 0
	var18 = 0
	var20 = arg5 - CenterW3D
	// Java: Pix3D.java:2088-2090 (pin 01f16088) — perspective numerators are
	// 32-bit int products that wrap mod 2^32 (audit pix3d-C-01). Masked by the
	// arg2 clamp on the F2 overflow golden, but wrapped for Java parity with
	// rev-254/274; the following P6 sums depend on the wrapped value.
	var32 = int(int32(arg9 + (arg12>>3)*var20))
	var33 = int(int32(arg10 + (arg13>>3)*var20))
	var34 = int(int32(arg11 + (arg14>>3)*var20))
	var19 = var34 >> 14
	if var19 != 0 {
		arg2 = var32 / var19
		arg3 = var33 / var19
		if arg2 < 0 {
			arg2 = 0
		} else if arg2 > 16256 {
			arg2 = 16256
		}
	}
	// Java: Pix3D.java:2101-2103 (pin 01f16088) — int sums wrap mod 2^32
	// before the >>14 divisor (backport of rev-274 audit P6 family).
	arg9 = int(int32(var32 + arg12))
	arg10 = int(int32(var33 + arg13))
	arg11 = int(int32(var34 + arg14))
	var19 = arg11 >> 14
	if var19 != 0 {
		var17 = arg9 / var19
		var18 = arg10 / var19
		if var17 < 7 {
			var17 = 7
		} else if var17 > 16256 {
			var17 = 16256
		}
	}
	var21 = (var17 - arg2) >> 3
	var22 = (var18 - arg3) >> 3
	arg2 += arg7 & 0x600000
	var23 = (arg7 >> 23) & 0x1F
	if Opaque {
		for ; var16 > 0; var16-- {
			var25 = arg4 + 1
			arg0[arg4] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			var26 := var25 + 1
			arg0[var25] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			var27 := var26 + 1
			arg0[var26] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			var28 := var27 + 1
			arg0[var27] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			var29 := var28 + 1
			arg0[var28] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			var30 := var29 + 1
			arg0[var29] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			var31 := var30 + 1
			arg0[var30] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 += var21
			arg3 += var22
			arg4 = var31 + 1
			arg0[var31] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg2 = var17
			arg3 = var18
			// Java: Pix3D.java:2144-2146 (pin 01f16088) — int += wraps
			// mod 2^32 before the >>14 divisor (backport of rev-274 audit P6).
			arg9 = int(int32(arg9 + arg12))
			arg10 = int(int32(arg10 + arg13))
			arg11 = int(int32(arg11 + arg14))
			var19 = arg11 >> 14
			if var19 != 0 {
				var17 = arg9 / var19
				var18 = arg10 / var19
				if var17 < 7 {
					var17 = 7
				} else if var17 > 16256 {
					var17 = 16256
				}
			}
			var21 = (var17 - arg2) >> 3
			var22 = (var18 - arg3) >> 3
			arg7 += var15
			arg2 += arg7 & 0x600000
			var23 = (arg7 >> 23) & 0x1F
		}
		var16 = (arg6 - arg5) & 0x7
		for ; var16 > 0; var16-- {
			arg0[arg4] = arg1[(arg3&0x3F80)+(arg2>>7)] >> var23
			arg4++
			arg2 += var21
			arg3 += var22
		}
		return
	}
	for ; var16 > 0; var16-- {
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[arg4] = v
		}
		var25 = arg4 + 1
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		var25++
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		var25++
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		var25++
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		var25++
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		var25++
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		var25++
		arg2 += var21
		arg3 += var22
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[var25] = v
		}
		arg4 = var25 + 1
		arg2 = var17
		arg3 = var18
		// Java: Pix3D.java:2227-2229 (pin 01f16088) — int += wraps
		// mod 2^32 before the >>14 divisor (backport of rev-274 audit P6).
		arg9 = int(int32(arg9 + arg12))
		arg10 = int(int32(arg10 + arg13))
		arg11 = int(int32(arg11 + arg14))
		var19 = arg11 >> 14
		if var19 != 0 {
			var17 = arg9 / var19
			var18 = arg10 / var19
			if var17 < 7 {
				var17 = 7
			} else if var17 > 16256 {
				var17 = 16256
			}
		}
		var21 = (var17 - arg2) >> 3
		var22 = (var18 - arg3) >> 3
		arg7 += var15
		arg2 += arg7 & 0x600000
		var23 = (arg7 >> 23) & 0x1F
	}
	var16 = (arg6 - arg5) & 0x7
	for ; var16 > 0; var16-- {
		if v := arg1[(arg3&0x3F80)+(arg2>>7)] >> var23; v != 0 {
			arg0[arg4] = v
		}
		arg4++
		arg2 += var21
		arg3 += var22
	}
}
