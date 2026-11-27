package world3d

import (
	"strconv"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
)

// What the map-build test (package world3d_test, which may import the map
// loader, package world) needs of this package's reference interpreter.

// SceneHash is the harness's wdump over a 104x104 scene, with sourceHash
// standing in for the script's model slots.
func SceneHash(w *World3D, sourceHash func(entity.ModelSource) int32) string {
	in := &refInterp{w: w, n: 104, sourceHash: sourceHash}
	return in.wdump()
}

// ModelHash is Java's FuzzModel.dump(m, true).hashCode() (refModelDump gives
// it in hex, as the script's mdump lines have it).
func ModelHash(m *model.Model) int32 {
	h, err := strconv.ParseUint(refModelDump(m), 16, 32)
	if err != nil {
		panic(err)
	}
	return int32(uint32(h))
}
