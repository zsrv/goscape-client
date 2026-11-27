package signlink

import "sync"

var testPumpOnce sync.Once

// StartTestPump starts the signlink pump once per test binary, on an
// in-memory store: the disk store would create .file_store_32 under /tmp or,
// where that is not writable, in the package directory. signlink exposes no
// Stop; the goroutine ends with the test binary.
func StartTestPump() {
	testPumpOnce.Do(func() {
		store = newMemStore()
		go StartPriv()
	})
}
