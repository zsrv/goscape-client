package signlink

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// OpenURL must fetch through clientextras.HTTPClient, so an embedder can
// point it at an in-process transport.
func TestOpenURLUsesInjectedHTTPClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/crc" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte("crc-body"))
	}))
	t.Cleanup(srv.Close)

	prevClient, prevBase := clientextras.HTTPClient, clientextras.OndemandBaseURL
	t.Cleanup(func() {
		clientextras.HTTPClient, clientextras.OndemandBaseURL = prevClient, prevBase
	})

	var used bool
	clientextras.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			used = true
			return http.DefaultTransport.RoundTrip(r)
		}),
	}
	clientextras.OndemandBaseURL = srv.URL

	// signlink exposes no Stop; the pump goroutine ends with the test binary.
	// It resolves the cache store on start-up, so give it a volatile one
	// first: the disk store would create .file_store_32 under /tmp or, where
	// that is not writable, in the package directory. Not restored — the
	// pump keeps using it.
	store = newMemStore()
	go StartPriv()

	deadline := time.Now().Add(5 * time.Second)
	var body []byte
	var err error
	for time.Now().Before(deadline) {
		body, err = OpenURL("crc")
		if err == nil {
			break
		}
	}
	if err != nil {
		t.Fatalf("OpenURL: %v", err)
	}
	if string(body) != "crc-body" {
		t.Fatalf("body = %q, want %q", body, "crc-body")
	}
	if !used {
		t.Fatal("OpenURL did not go through clientextras.HTTPClient")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
