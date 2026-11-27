package signlink

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// TestReportErrorSendsNothing: the standalone reference client prints the
// error and never reaches a server — nothing assigns signlink.mainapp there,
// so the signlink thread's `new URL(mainapp.getCodeBase(), urlreq)` fails
// before connecting (signlink.java:68,160,357-371 @cc3781d).
//
// Expected values from RUNNING the Java (JDK 25) beside an HTTP server that
// counts requests: stdout "Error: T2 - 1,2,3 - x:y@z&w#v", zero requests,
// reporterror back after 100 ms.
func TestReportErrorSendsNothing(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(srv.Close)

	prevClient, prevBase, prevReport, prevName := clientextras.HTTPClient, clientextras.OndemandBaseURL, ReportError, ErrorName
	prevStdout := os.Stdout
	t.Cleanup(func() {
		clientextras.HTTPClient, clientextras.OndemandBaseURL, ReportError, ErrorName = prevClient, prevBase, prevReport, prevName
		os.Stdout = prevStdout
	})
	clientextras.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			hits.Add(1)
			return http.DefaultTransport.RoundTrip(r)
		}),
	}
	clientextras.OndemandBaseURL = srv.URL
	ReportError = true
	ErrorName = "tester"

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	// No signlink pump is needed: nothing is requested. (Had a request been
	// queued, this would either reach the server or wait for a pump forever.)
	done := make(chan struct{})
	go func() {
		ReportErrorFunc("T2 - 1,2,3 - x:y@z&w#v")
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("ReportErrorFunc is waiting on a URL request; Java sends none")
	}
	_ = w.Close()
	out, _ := io.ReadAll(r)

	if got, want := string(out), "Error: T2 - 1,2,3 - x:y@z&w#v\n"; got != want {
		t.Errorf("stdout = %q, Java prints %q", got, want)
	}
	mu.Lock()
	pending := URLReq
	mu.Unlock()
	if pending != "" || hits.Load() != 0 {
		t.Errorf("error report queued %q and made %d HTTP request(s); Java makes none", pending, hits.Load())
	}

	// Java: `if (!reporterror ...) return;` — nothing printed either.
	r2, w2, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w2
	ReportError = false
	ReportErrorFunc("quiet")
	_ = w2.Close()
	if out, _ := io.ReadAll(r2); len(out) != 0 {
		t.Errorf("ReportError=false printed %q", out)
	}
}

// initialDNS is DNS before any test has run.
var initialDNS = DNS

// Java: `public static String dns = null` (signlink.java:24 @cc3781d); the
// welcome screen concatenates it (client.java:5717), so until the first
// dnslookup it reads "null".
func TestDNSConcatenatesAsNullBeforeFirstLookup(t *testing.T) {
	if got := "from: " + initialDNS; got != "from: null" {
		t.Fatalf("initial DNS concatenates as %q, Java \"from: null\"", got)
	}
}
