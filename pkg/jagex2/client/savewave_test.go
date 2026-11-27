package client

import "testing"

// TestSaveWaveRejectsOversizeWave: saveWave returns true for a null buffer
// and otherwise the result of SignLink.wavesave, which refuses a length
// over 2,000,000 (Client.java:1467-1473, SignLink.java:299-302 @01f1608).
// updateAudio retries a refused wave once (Client.java:3594-3605). The Go
// port never refused.
//
// Expected values were produced by RUNNING the reference Client.saveWave
// under JDK 25 (tools/javaref/client244/FollowUp.java): (null, 3000000)
// true; (byte[10], 2000001) false; (byte[10], 2000000) true. The length is
// the argument, not the array's: Java never reads the buffer here.
func TestSaveWaveRejectsOversizeWave(t *testing.T) {
	c := NewClient()
	if !c.SaveWave(nil, 3000000) {
		t.Error("SaveWave(nil, 3000000) = false, Java true")
	}
	if c.SaveWave(make([]byte, 10), 2000001) {
		t.Error("SaveWave(buf, 2000001) = true, Java false")
	}
	if !c.SaveWave(make([]byte, 2000000), 2000000) {
		t.Error("SaveWave(buf, 2000000) = false, Java true")
	}
}
