package client

import "testing"

// TestSaveWaveNilBufferWins: saveWave is `arg0 == null ? true :
// signlink.wavesave(arg0, arg1)` (Client.java:1451-1453 @2e62978), so a
// null buffer reports success whatever the length; only a real buffer
// reaches wavesave's reject of more than 2,000,000 bytes
// (signlink.java:255-257). Expected values were produced by RUNNING the
// unmodified rev-254 Client.saveWave under JDK 25: (null, 3000000) -> true,
// (null, 10) -> true, (4 bytes, 3000000) -> false.
func TestSaveWaveNilBufferWins(t *testing.T) {
	c := NewClient()
	if !c.SaveWave(nil, 3000000) {
		t.Error("SaveWave(nil, 3000000) = false, Java true")
	}
	if !c.SaveWave(nil, 10) {
		t.Error("SaveWave(nil, 10) = false, Java true")
	}
	if c.SaveWave(make([]byte, 4), 3000000) {
		t.Error("SaveWave(4 bytes, 3000000) = true, Java false")
	}
}
