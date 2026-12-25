package entity

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
)

// TestProjectileEntityJavaRef replays testdata/javaref_proj.txt: 60 projectile
// flights run through the reference ProjectileEntity (constructor,
// updateVelocity, update — ProjectileEntity.java @cc3781d) by
// tools/javaref/followup/ProjRun.java under JDK 25. After every call the state (the eight doubles as raw bits, then yaw
// and pitch) is compared through its Java String.hashCode, so a multiply-add
// that the compiler fuses (arm64, GOAMD64=v3) shows up at once.
//
// The file starts with Java's Math.tan for the 256 launch angles. Go's
// math.Tan is not bit-identical to it (nor is Java's own StrictMath.tan), so a
// flight whose launch angle disagrees is replayed but not compared; the test
// reports how many.
func TestProjectileEntityJavaRef(t *testing.T) {
	prev := spotanimtype.Instances
	t.Cleanup(func() { spotanimtype.Instances = prev })
	spotanimtype.Instances = []*spotanimtype.SpotAnimType{{}} // Java: spotanim.seq == null

	f, err := os.Open("testdata/javaref_proj.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	ints := func(fields []string) []int {
		out := make([]int, len(fields))
		for i, s := range fields {
			v, err := strconv.Atoi(s)
			if err != nil {
				t.Fatalf("bad integer %q", s)
			}
			out[i] = v
		}
		return out
	}
	// hash is Java's String.hashCode of the state line, in hex.
	hash := func(p *ProjectileEntity, tail string) string {
		var sb strings.Builder
		for i, d := range []float64{p.X, p.Z, p.Y, p.VelocityX, p.VelocityZ, p.Velocity, p.VelocityY, p.AccelerationY} {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(strconv.FormatUint(math.Float64bits(d), 16))
		}
		sb.WriteString(tail)
		var h int32
		for _, c := range []byte(sb.String()) {
			h = h*31 + int32(c)
		}
		return strconv.FormatUint(uint64(uint32(h)), 16)
	}

	var p *ProjectileEntity
	tanDiffers := map[int]bool{}
	line, bad, calls, flights, skipped := 0, 0, 0, 0, 0
	skip := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		in, want, _ := strings.Cut(sc.Text(), " => ")
		fields := strings.Fields(in)
		var got string
		switch fields[0] {
		case "tan":
			angle := ints(fields[1:2])[0]
			if strconv.FormatUint(math.Float64bits(math.Tan(float64(angle)*0.02454369)), 16) != fields[2] {
				tanDiffers[angle] = true
			}
			continue
		case "new":
			// Java: new ProjectileEntity(offsetY, peakPitch, srcZ, lastCycle,
			// level, target, startCycle, arc, srcY, spotanim, srcX)
			a := ints(fields[1:])
			p = NewProjectileEntity(a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], a[10])
			skip = tanDiffers[a[1]]
			flights++
			if skip {
				skipped++
			}
			continue
		case "target":
			// Java: updateVelocity(dstY, dstZ, dstX, cycle)
			a := ints(fields[1:])
			p.UpdateVelocity(a[0], a[1], a[2], a[3])
			got = hash(p, "")
		case "move":
			p.Update(ints(fields[1:2])[0])
			got = hash(p, fmt.Sprintf(" %d %d", p.Yaw, p.Pitch))
		default:
			t.Fatalf("line %d: unknown operation %q", line, fields[0])
		}
		if skip {
			continue
		}
		calls++
		if got != want {
			bad++
			if bad <= 5 {
				t.Errorf("line %d: %s: state hash %s, Java %s", line, in, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("math.Tan differs from Java's Math.tan for %d of 256 launch angles; %d of %d flights not compared", len(tanDiffers), skipped, flights)
	if bad > 0 || flights != 60 || flights-skipped < 30 {
		t.Fatalf("%d of %d calls differ from Java in %d compared flights (want 0, and at least 30 flights)", bad, calls, flights-skipped)
	}
}
