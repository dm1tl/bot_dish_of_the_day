package gigachat

import (
	"net/http"
	"strings"
)

type compatTransport struct {
	base http.RoundTripper
}

func newCompatTransport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return compatTransport{base: base}
}

func (t compatTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req != nil && req.URL != nil && req.URL.Host == "api.giga.chat" && strings.HasPrefix(req.URL.Path, "/api/v1/") {
		cloned := req.Clone(req.Context())
		urlCopy := *req.URL
		urlCopy.Path = strings.TrimPrefix(req.URL.Path, "/api")
		cloned.URL = &urlCopy
		req = cloned
	}
	return t.base.RoundTrip(req)
}
