package client

import "testing"

// TestSaveWaveRejectsOversizeLikeJava: saveWave returns true for a null
// buffer and otherwise what signlink.wavesave returns, which is false for a
// length over 2,000,000 (Client.java:1453-1459, signlink.java:255-257
// @176a85f); the caller then retries the wave once (updateAudio,
// Client.java:3607-3622). Expected values were produced by RUNNING the
// reference Client (tools/javaref/client245/CrownStrip.java): "saveWave(null)
// =true saveWave(2000001 bytes)=false saveWave(2000000 bytes)=true".
func TestSaveWaveRejectsOversizeLikeJava(t *testing.T) {
	c := NewClient()
	if !c.SaveWave(nil, 5) {
		t.Error("SaveWave(nil) = false, Java true")
	}
	if c.SaveWave(make([]byte, 2000001), 2000001) {
		t.Error("SaveWave(2000001 bytes) = true, Java false")
	}
	if !c.SaveWave(make([]byte, 2000000), 2000000) {
		t.Error("SaveWave(2000000 bytes) = false, Java true")
	}
}
