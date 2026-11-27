package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io/ondemand"
)

// TestUnloadReleasesOnDemand: unload stops the on-demand loader and drops
// it (Client.java:2040-2041 @01f1608: `this.onDemand.stop(); this.onDemand
// = null;`). The Go port, carried over from rev-225 where there is no
// on-demand loader, left it running and referenced. Checked by READING the
// Java; the Go side is run here.
func TestUnloadReleasesOnDemand(t *testing.T) {
	c := NewClient()
	od := &ondemand.OnDemand{}
	c.OnDemand = od
	c.Unload()
	if c.OnDemand != nil {
		t.Errorf("OnDemand still set after Unload")
	}

	// Unload before load created the loader must not panic.
	c = NewClient()
	c.Unload()
}
