package transport_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/signadot/go-sdk/client"
	"github.com/signadot/go-sdk/client/sandboxes"
	"github.com/signadot/go-sdk/transport"
)

// TestListDecodesAgainstPaginationGatedServer builds the real client+transport
// and calls a list endpoint against a server that only returns the paginated
// ({items,...}) shape when the request carries the opt-in header, and the
// legacy array otherwise. It guards the regression Daniel hit: the generated
// list models can only decode the paginated shape, so if the transport ever
// stops sending signadot-api-opt-in: pagination, the server returns the legacy
// array and ListSandboxes fails with "cannot unmarshal array into ...Response".
// A unit test on the round-tripper alone would not catch that — this exercises
// the full send + decode path.
func TestListDecodesAgainstPaginationGatedServer(t *testing.T) {
	var sawOptIn string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawOptIn = r.Header.Get(transport.APIOptInHeader)
		w.Header().Set("Content-Type", "application/json")
		if sawOptIn == transport.APIOptInPagination {
			_, _ = io.WriteString(w, `{"items":[],"nextCursor":null,"hasMore":false}`)
		} else {
			// legacy shape the regenerated model can no longer decode
			_, _ = io.WriteString(w, `[]`)
		}
	}))
	defer srv.Close()

	tr, err := transport.InitAPITransport(&transport.APIConfig{APIURL: srv.URL, APIKey: "test"})
	if err != nil {
		t.Fatalf("InitAPITransport: %v", err)
	}
	c := client.New(tr, nil)

	_, err = c.Sandboxes.ListSandboxes(
		sandboxes.NewListSandboxesParams().WithOrgName("test-org"), nil)
	if err != nil {
		t.Fatalf("ListSandboxes failed to decode — the transport likely did not send %s: %v",
			transport.APIOptInHeader, err)
	}
	if sawOptIn != transport.APIOptInPagination {
		t.Fatalf("server did not receive %s=%s; got %q",
			transport.APIOptInHeader, transport.APIOptInPagination, sawOptIn)
	}
}
