package clientextras

import (
	"net/http"
	"os"
	"reflect"
	"testing"
)

// The default must remain a direct os.Exit so the stock client's shutdown
// behavior is unchanged; only embedders (e.g. goscape-singleplayer) replace it.
func TestExitFuncDefaultsToOSExit(t *testing.T) {
	if reflect.ValueOf(ExitFunc).Pointer() != reflect.ValueOf(os.Exit).Pointer() {
		t.Fatal("clientextras.ExitFunc default is not os.Exit")
	}
}

func TestHTTPClientDefaultsToDefaultClient(t *testing.T) {
	if HTTPClient != http.DefaultClient {
		t.Fatalf("HTTPClient = %v, want http.DefaultClient", HTTPClient)
	}
}

func TestTransportInProcIsDistinct(t *testing.T) {
	for _, other := range []TransportKind{TransportTCP, TransportWS, TransportWSS} {
		if TransportInProc == other {
			t.Fatalf("TransportInProc collides with %v", other)
		}
	}
}
