//go:build linux || darwin

package desktop

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type accountTransport struct{ email, expected string }

func (a *accountTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if a.expected != "" && req.Header.Get("Authorization") != "Bearer "+a.expected {
		return nil, errors.New("wrong simulated account")
	}
	if req.Method != "GET" || req.URL.Path != "/drive/v3/about" || req.URL.Query().Get("fields") != "user(emailAddress)" {
		return nil, errors.New("unexpected request")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"user":{"emailAddress":%q}}`, a.email)))}, nil
}
