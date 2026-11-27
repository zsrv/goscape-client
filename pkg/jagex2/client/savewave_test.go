package client

import "testing"

// TestSaveWaveRejectsOversizeLikeJava: saveWave returns true for a null buffer
// whatever the length, and otherwise what signlink.wavesave returns, which is
// false for a length over 2,000,000 (client.java:5772-5774,
// signlink.java:317-319 @cc3781d); updateGame then retries the wave once
// (client.java:7342-7354). The expected values were produced by RUNNING the
// reference client (tools/javaref/client225/SaveWave.java):
//
//	saveWave(null, 5) = true
//	saveWave(null, 2000001) = true
//	saveWave(2000001 bytes) = false
//	saveWave(2000000 bytes) = true
func TestSaveWaveRejectsOversizeLikeJava(t *testing.T) {
	c := NewClient()
	if !c.SaveWave(nil, 5) {
		t.Error("SaveWave(nil, 5) = false, Java true")
	}
	if !c.SaveWave(nil, 2000001) {
		t.Error("SaveWave(nil, 2000001) = false, Java true: the null test comes before the size test")
	}
	if c.SaveWave(make([]byte, 2000001), 2000001) {
		t.Error("SaveWave(2000001 bytes) = true, Java false")
	}
	if !c.SaveWave(make([]byte, 2000000), 2000000) {
		t.Error("SaveWave(2000000 bytes) = false, Java true")
	}
}
