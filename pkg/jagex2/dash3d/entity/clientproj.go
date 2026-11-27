package entity

import (
	"math"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
)

// ClientProj
type ClientProj struct {
	SourceBase // Java: ClientProj extends ModelSource

	SpotAnim      *spotanimtype.SpotAnimType
	Level         int
	SrcX          int
	SrcZ          int
	SrcY          int
	OffsetY       int
	StartCycle    int
	LastCycle     int
	PeakPitch     int
	Arc           int
	Target        int
	Mobile        bool
	X             float64
	Z             float64
	Y             float64
	VelocityX     float64
	VelocityZ     float64
	Velocity      float64
	VelocityY     float64
	AccelerationY float64
	Yaw           int
	Pitch         int
	SeqFrame      int
	SeqCycle      int
}

func NewClientProj(offsetY, peakPitch, srcZ, lastCycle, level, target, startCycle, arc, srcY, arg10, srcX int) *ClientProj {
	return &ClientProj{
		SpotAnim:   spotanimtype.Instances[arg10],
		Level:      level,
		SrcX:       srcX,
		SrcZ:       srcZ,
		SrcY:       srcY,
		StartCycle: startCycle,
		LastCycle:  lastCycle,
		PeakPitch:  peakPitch,
		Arc:        arc,
		Target:     target,
		OffsetY:    offsetY,
		Mobile:     false,
	}
}

// The float64(...) conversions around products in UpdateVelocity and Update
// are deliberate: Java rounds every product to a double before adding it
// (ClientProj.java:101-135 @01f1608), while the Go compiler may fuse x*y + z
// into one FMA instruction (arm64, GOAMD64=v3, ...), which skips that
// rounding; an explicit conversion forbids the fusion (Go spec,
// "Floating-point operators"). The state is carried from frame to frame and
// truncated to ints for drawing, so the low bits matter.
func (e *ClientProj) UpdateVelocity(arg0, arg1, arg2, arg4 int) {
	if !e.Mobile {
		// Java: double var6 = arg2 - srcX — a double, so var6*var6 is a double
		// multiply. Kept as float64 to match Java's arithmetic exactly.
		var6 := float64(arg2 - e.SrcX)
		var8 := float64(arg1 - e.SrcZ)
		var10 := math.Sqrt(float64(var6*var6) + float64(var8*var8))
		e.X = float64(e.SrcX) + var6*float64(e.Arc)/var10
		e.Z = float64(e.SrcZ) + var8*float64(e.Arc)/var10
		e.Y = float64(e.SrcY)
	}
	// Java: double var6 = lastCycle + 1 - arg4 (double, so var6*var6 below is a double multiply).
	var6 := float64(e.LastCycle + 1 - arg4)
	e.VelocityX = (float64(arg2) - e.X) / var6
	e.VelocityZ = (float64(arg1) - e.Z) / var6
	e.Velocity = math.Sqrt(float64(e.VelocityX*e.VelocityX) + float64(e.VelocityZ*e.VelocityZ))
	if !e.Mobile {
		// DEVIATION: Java's `-velocity * Math.tan((double) angle *
		// 0.02454369D)` (ClientProj.java:117 @01f1608) is not reproducible
		// to the last bit. Math.tan is specified to within 1 ulp only, and
		// Go's math.Tan is a different implementation: for the 256 possible
		// launch angles it gives a result 1 ulp away from JDK 25's Math.tan
		// (x86-64) for 78 on plain amd64 and for 76 on GOAMD64=v3, where
		// the standard library's own polynomial is compiled with fused
		// multiply-adds. Java disagrees with itself in the same way:
		// StrictMath.tan differs from Math.tan for 7 of the 256 angles (and
		// Math.sin / cos from StrictMath for about 3.4% of random
		// arguments). So the projectile's vertical velocity, and the
		// doubles derived from it, can be 1 ulp off a given JVM's; that
		// reaches the screen only when a truncated coordinate sits on an
		// integer boundary. Math.atan2 in Update is open to the same in
		// principle (yaw and pitch matched Java in every replayed flight).
		// Left as is; TestClientProjJavaRef skips flights whose angle
		// disagrees and logs the count.
		e.VelocityY = -e.Velocity * math.Tan(float64(e.PeakPitch)*0.02454369)
	}
	e.AccelerationY = (float64(arg0) - e.Y - float64(e.VelocityY*var6)) * 2.0 / (var6 * var6)
}

func (e *ClientProj) Update(arg1 int) {
	e.Mobile = true
	e.X += float64(e.VelocityX * float64(arg1))
	e.Z += float64(e.VelocityZ * float64(arg1))
	e.Y += float64(float64(e.VelocityY*float64(arg1)) + float64(e.AccelerationY*0.5*float64(arg1)*float64(arg1)))
	e.VelocityY += float64(e.AccelerationY * float64(arg1))
	e.Yaw = (int(math.Atan2(e.VelocityX, e.VelocityZ)*325.949) + 0x400) & 0x7FF
	e.Pitch = int(math.Atan2(e.VelocityY, e.Velocity)*325.949) & 0x7FF
	if e.SpotAnim.Seq == nil {
		return
	}
	e.SeqCycle += arg1
	for e.SeqCycle > e.SpotAnim.Seq.GetFrameDuration(e.SeqFrame) {
		e.SeqCycle -= e.SpotAnim.Seq.GetFrameDuration(e.SeqFrame) + 1
		e.SeqFrame++
		if e.SeqFrame >= e.SpotAnim.Seq.FrameCount {
			e.SeqFrame = 0
		}
	}
}

func (e *ClientProj) GetModel() *model.Model {
	var2 := e.SpotAnim.GetModel()
	// Java: ClientProj.java:147-149 — nil while the spotanim model faults in.
	if var2 == nil {
		return nil
	}
	var3 := model.NewModel4(var2, true, !e.SpotAnim.AnimHasAlpha, false)
	if e.SpotAnim.Seq != nil {
		var3.CreateLabelReferences()
		var3.ApplyTransform(e.SpotAnim.Seq.Frames[e.SeqFrame])
		var3.LabelFaces = nil
		var3.LabelVertices = nil
	}
	if e.SpotAnim.ResizeH != 128 || e.SpotAnim.ResizeV != 128 {
		var3.Scale(e.SpotAnim.ResizeH, e.SpotAnim.ResizeV, e.SpotAnim.ResizeH)
	}
	var3.RotateX(e.Pitch)
	var3.CalculateNormals(e.SpotAnim.Ambient+64, e.SpotAnim.Contrast+850, -30, -50, -30, true)
	return var3
}
