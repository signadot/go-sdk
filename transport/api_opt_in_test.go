package transport

import (
	"net/http"
	"testing"
)

type captureRT struct{ got http.Header }

func (c *captureRT) RoundTrip(r *http.Request) (*http.Response, error) {
	c.got = r.Header.Clone()
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: make(http.Header)}, nil
}

func TestAPIOptInSetsPaginationHeaderWhenAbsent(t *testing.T) {
	cap := &captureRT{}
	rt := &apiOptIn{inner: cap}
	req, _ := http.NewRequest(http.MethodGet, "https://example/x", nil)
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatal(err)
	}
	if got := cap.got.Get(APIOptInHeader); got != APIOptInPagination {
		t.Fatalf("%s = %q, want %q", APIOptInHeader, got, APIOptInPagination)
	}
}

func TestAPIOptInKeepsCallerValue(t *testing.T) {
	cap := &captureRT{}
	rt := &apiOptIn{inner: cap}
	req, _ := http.NewRequest(http.MethodGet, "https://example/x", nil)
	req.Header.Set(APIOptInHeader, "pagination,somethingelse")
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatal(err)
	}
	if got := cap.got.Get(APIOptInHeader); got != "pagination,somethingelse" {
		t.Fatalf("overwrote caller value: got %q", got)
	}
}
