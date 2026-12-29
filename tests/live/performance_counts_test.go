package live

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/torfstack/grove/internal/drive"
)

type retrySequence struct{ codes []int }

func (s *retrySequence) RoundTrip(req *http.Request) (*http.Response, error) {
	code := s.codes[0]
	s.codes = s.codes[1:]
	time.Sleep(time.Duration(code) * time.Microsecond)
	return &http.Response{StatusCode: code, Request: req, Body: io.NopCloser(strings.NewReader(`{"id":"test"}`))}, nil
}

func TestPerformanceRetryCounts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &requestCounts{base: &retrySequence{codes: []int{503, 200, 200, 429, 200, 503, 429, 200, 200}}}
		api := drive.NewClient(&http.Client{Transport: c}, drive.ClientOptions{})
		if _, err := api.List(t.Context(), "", ""); err != nil {
			t.Fatal(err)
		}
		if _, err := api.Get(t.Context(), "root"); err != nil {
			t.Fatal(err)
		}
		if err := api.Download(t.Context(), "test", io.Discard); err != nil {
			t.Fatal(err)
		}
		for i := range 2 {
			if _, err := api.Get(t.Context(), "test"); err != nil {
				t.Fatal(err)
			}
			if c.initialRefreshes(1) != int64(i) {
				t.Fatal("metadata retry counted as a refresh")
			}
		}
		if c.listRetries.Load() != 1 || c.mediaRetries.Load() != 1 || c.metadataRetries.Load() != 2 || c.lists.Load() != 2 || c.media.Load() != 2 || c.metadata.Load() != 5 {
			t.Fatal("incorrect retry accounting")
		}
		if time.Duration(c.maxMedia.Load()) != 429*time.Microsecond || time.Duration(c.maxMetadata.Load()) != 503*time.Microsecond {
			t.Fatal("unexpected maximum request duration")
		}
	})
}
