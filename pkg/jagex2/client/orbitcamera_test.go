package client

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/sign/signlink"
)

// TestUpdateOrbitCameraRethrowsEek: followCamera's body is one try block
// whose catch reports "glfc_ex <camera state>" through signlink.reporterror
// and then throws RuntimeException("eek") (Client.java:10082-10150 @32f3062)
// — whatever went wrong inside leaves the method as "eek".
//
// RUN: tools/javaref/followup/OrbitHeight.java calls the unmodified
// followCamera in the state set up below, with no height map (a
// NullPointerException inside the try), and prints
//
//	followCamera printed [Error: glfc_ex 6464,6528,6404,6501,400,401,3152,3160] and threw java.lang.RuntimeException: eek
//
// (the camera has already moved a sixteenth of the way to the player when the
// height lookup fails).
func TestUpdateOrbitCameraRethrowsEek(t *testing.T) {
	prevReport, prevOut := signlink.ReportError, os.Stdout
	t.Cleanup(func() { signlink.ReportError, os.Stdout = prevReport, prevOut })
	signlink.ReportError = true
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	c := NewClient()
	c.LocalPlayer = playerentity.NewClientPlayer()
	c.LocalPlayer.X, c.LocalPlayer.Z = 6464, 6528
	c.OrbitCameraX, c.OrbitCameraZ = 6400, 6500
	c.SceneCenterZoneX, c.SceneCenterZoneZ = 400, 401
	c.SceneBaseTileX, c.SceneBaseTileZ = 3152, 3160
	c.LevelHeightMap, c.LevelTileFlags = nil, nil // the body fails on its first height lookup

	var got any
	func() {
		defer func() { got = recover() }()
		c.UpdateOrbitCamera()
	}()
	_ = w.Close()
	os.Stdout = prevOut
	printed, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if got != "eek" {
		t.Errorf("UpdateOrbitCamera left with %v, Java throws RuntimeException(\"eek\")", got)
	}
	if got, want := strings.TrimSpace(string(printed)), "Error: glfc_ex 6464,6528,6404,6501,400,401,3152,3160"; got != want {
		t.Errorf("reported %q, Java %q", got, want)
	}
}
