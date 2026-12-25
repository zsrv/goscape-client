package world3d

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/typ"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// groundRand is tools/javaref/gfx/Fz.java: the 32-bit xorshift the harnesses
// draw from.
type groundRand struct{ s uint32 }

func (z *groundRand) next() int {
	z.s ^= z.s << 13
	z.s ^= z.s >> 17
	z.s ^= z.s << 5
	return int(int32(z.s))
}

// replayGround replays a tools/javaref/gfx/FuzzGround.java script: every line
// is one direct call of World3D.drawTileUnderlay ("u") or drawTileOverlay
// ("o") on a 512x334 frame, with the frame hash, the clicked tile and the
// exception class that the Java classes produced. It returns the number of
// lines replayed and the lines where Go differs.
func replayGround(t *testing.T, path string, seed uint32) (int, []string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	pix3d.Reset()
	pix2d.Reset()
	savedLow, savedInput := LowMemory, TakingInput
	t.Cleanup(func() {
		pix3d.Reset()
		pix2d.Reset()
		LowMemory, TakingInput = savedLow, savedInput
		ClickTileX, ClickTileZ = -1, -1
	})
	const w, h = 512, 334
	buf := make([]int, w*h)
	pix2d.SetPixels(w, buf, h)
	pix3d.Init2D()
	z := &groundRand{seed}
	for i := range 65536 {
		pix3d.ColourTable[i] = z.next() & 0xFFFFFF
	}
	for tex := range 4 {
		pix3d.ActiveTexels[tex] = make([]int, 65536)
		for i := range 65536 {
			if z.next()&0x7 == 0 {
				pix3d.ActiveTexels[tex][i] = 0
			} else {
				pix3d.ActiveTexels[tex][i] = z.next() & 0xF8F8FF
			}
		}
		pix3d.TextureTranslucent[tex] = tex&1 == 1
	}
	pix3d.LowMem = false
	pix3d.LowDetail = false // Java 244: Pix3D.jagged

	hm := [][][]int{make([][]int, 5)}
	for i := range hm[0] {
		hm[0][i] = make([]int, 5)
	}
	scene := NewWorld3D(hm, 4, 1, 4)

	var bad []string
	n := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		op, want, ok := strings.Cut(line, " => ")
		if !ok {
			t.Fatalf("bad fixture line %q", line)
		}
		fields := strings.Fields(op)
		pos := 1
		str := func() string { pos++; return fields[pos-1] }
		num := func() int {
			v, err := strconv.Atoi(str())
			if err != nil {
				t.Fatalf("bad fixture line %q: %v", line, err)
			}
			return v
		}
		EyeX, EyeY, EyeZ = num(), num(), num()
		pitch, yaw := num(), num()
		LowMemory = str() == "true"
		TakingInput = true
		MouseX, MouseY = num(), num()
		ClickTileX, ClickTileZ = -1, -1
		tx, tz := num(), num()
		sp, cp, sy, cy := pix3d.SinTable[pitch], pix3d.CosTable[pitch], pix3d.SinTable[yaw], pix3d.CosTable[yaw]
		for i := range buf {
			buf[i] = int(uint32(i) * 0x9E3779B1 >> 8)
		}
		exc := ""
		func() {
			defer func() {
				if r := recover(); r != nil {
					exc = fmt.Sprint(r)
					if e, ok := r.(runtime.Error); ok {
						exc = "IDX"
						if strings.Contains(e.Error(), "divide") {
							exc = "DIV"
						}
					}
				}
			}()
			if fields[0] == "u" {
				hm[0][tx][tz], hm[0][tx+1][tz], hm[0][tx+1][tz+1], hm[0][tx][tz+1] = num(), num(), num(), num()
				sw, se, ne, nw, tex := num(), num(), num(), num(), num()
				q := typ.NewQuickGround(sw, se, ne, nw, tex, 0, str() == "true")
				// Java: drawTileUnderlay(quickGround, level, sinEyePitch, cosEyePitch,
				// sinEyeYaw, cosEyeYaw, tileX, tileZ) (World3D.java:1311 @01f1608).
				scene.DrawTileUnderlay(q, 0, sp, cp, sy, cy, tx, tz)
				return
			}
			g := &typ.Ground{Flat: str() == "true"}
			for range num() {
				g.VertexX = append(g.VertexX, num())
				g.VertexY = append(g.VertexY, num())
				g.VertexZ = append(g.VertexZ, num())
			}
			for range num() {
				g.TriangleVertexA = append(g.TriangleVertexA, num())
				g.TriangleVertexB = append(g.TriangleVertexB, num())
				g.TriangleVertexC = append(g.TriangleVertexC, num())
				g.TriangleColorA = append(g.TriangleColorA, num())
				g.TriangleColorB = append(g.TriangleColorB, num())
				g.TriangleColorC = append(g.TriangleColorC, num())
				if tex := str(); tex != "~" {
					v, _ := strconv.Atoi(tex)
					g.TriangleTextureIDs = append(g.TriangleTextureIDs, v)
				}
			}
			// Java: drawTileOverlay(tileX, sinEyePitch, sinEyeYaw, cosEyeYaw, ground,
			// cosEyePitch, tileZ) (World3D.java:1307 @01f1608); the Go parameters
			// keep the order of the call at world3d.go's drawTile.
			scene.DrawTileOverlay(sy, tz, g, tx, cp, sp, cy)
		}()
		hash := int32(17)
		for _, v := range buf {
			hash = hash*31 + int32(v)
		}
		got := fmt.Sprintf("h=%d click=%d,%d e=%s", hash, ClickTileX, ClickTileZ, exc)
		if got != want {
			bad = append(bad, fmt.Sprintf("%s\n  Go:   %s\n  Java: %s", op, got, want))
		}
		n++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return n, bad
}

// TestGroundJavaRef replays testdata/javaref_ground.txt: 300 direct calls of
// the two ground draw routines with the eye 150-3000 units from the tile
// (tools/javaref/gfx/FuzzGround.java, RUN against World3D.java @01f1608).
func TestGroundJavaRef(t *testing.T) {
	n, bad := replayGround(t, "testdata/javaref_ground.txt", 0x3456789)
	for _, b := range bad {
		t.Errorf("Go differs from Java: %s", b)
	}
	if n != 300 {
		t.Fatalf("replayed %d fixture lines, want 300", n)
	}
}

// TestGroundExtremeJavaRef replays testdata/javaref_ground_extreme.txt: the
// same with the eye 1400-65535 units away. A cutscene camera's height is an
// unsigned short (Client.java:8125, 8314: `in.g2()`), and from
// 32768 units up `(tileY - eyeY) * sin/cos` passes 2^31: Java projects the
// tile from the wrapped int products (World3D.java:1718-1871 @01f1608), so
// ground is drawn — and clicked — where the exact result puts nothing.
func TestGroundExtremeJavaRef(t *testing.T) {
	n, bad := replayGround(t, "testdata/javaref_ground_extreme.txt", 204)
	for _, b := range bad {
		t.Errorf("Go differs from Java: %s", b)
	}
	if n != 300 {
		t.Fatalf("replayed %d fixture lines, want 300", n)
	}
}

// TestGroundFullJavaRef replays an arbitrary FuzzGround script
// (GROUND_SCRIPT, GROUND_SEED); skipped without them.
func TestGroundFullJavaRef(t *testing.T) {
	path := os.Getenv("GROUND_SCRIPT")
	if path == "" {
		t.Skip("GROUND_SCRIPT not set")
	}
	seed, _ := strconv.Atoi(os.Getenv("GROUND_SEED"))
	n, bad := replayGround(t, path, uint32(seed))
	t.Logf("replayed %d lines, %d differ", n, len(bad))
	for i, b := range bad {
		if i == 5 {
			break
		}
		t.Errorf("Go differs from Java: %s", b)
	}
	if len(bad) != 0 {
		t.Fail()
	}
}
