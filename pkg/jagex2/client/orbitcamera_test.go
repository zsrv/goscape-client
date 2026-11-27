package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/sign/signlink"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
)

// TestUpdateOrbitCameraRethrowsEek: updateOrbitCamera's body is one try
// block whose catch reports "glfc_ex <camera state>" through
// SignLink.reporterror and then throws RuntimeException("eek")
// (Client.java:4392-4470 @01f1608) — whatever went wrong inside leaves the
// method as "eek". The Go port had no handler and let the original panic
// through.
//
// RUN: the reference Client.updateOrbitCamera with no height map
// (NullPointerException inside the try) under JDK 25 ends in
// "java.lang.RuntimeException: eek" (tools/javaref/client244/FollowUp.java).
// The report's text was READ; reporting is switched off here so the test
// makes no request.
func TestUpdateOrbitCameraRethrowsEek(t *testing.T) {
	prev := signlink.ReportError
	signlink.ReportError = false
	t.Cleanup(func() { signlink.ReportError = prev })

	c := NewClient()
	c.LocalPlayer = playerentity.NewClientPlayer()
	c.LocalPlayer.X, c.LocalPlayer.Z = 6464, 6528
	c.OrbitCameraX, c.OrbitCameraZ = 6400, 6500
	c.LevelHeightMap, c.LevelTileFlags = nil, nil // the body fails on its first height lookup

	var got any
	func() {
		defer func() { got = recover() }()
		c.UpdateOrbitCamera()
	}()
	if got != "eek" {
		t.Errorf("UpdateOrbitCamera left with %v, Java throws RuntimeException(\"eek\")", got)
	}
}
