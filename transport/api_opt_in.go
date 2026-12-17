package transport

import "net/http"

// apiOptIn sets APIOptInHeader on every request so the SDK always receives the
// paginated ({items, nextCursor, hasMore}) response shape its generated models
// decode. Without it the server returns the legacy shape and the list
// endpoints fail to unmarshal (or, for events, decode into an empty result).
// It only fills the header when the caller has not set one, so an explicit
// opt-in value still wins.
type apiOptIn struct {
	inner http.RoundTripper
}

func (o *apiOptIn) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Header.Get(APIOptInHeader) == "" {
		r.Header.Set(APIOptInHeader, APIOptInPagination)
	}
	return o.inner.RoundTrip(r)
}
