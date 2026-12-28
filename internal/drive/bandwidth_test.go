package drive

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestBandwidthAggregate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBandwidth(Limits{UploadKiB: 2, DownloadKiB: 1}, nil)
		start := time.Now()
		var wg sync.WaitGroup
		for _, upload := range []bool{false, true} {
			for range 4 {
				wg.Go(func() {
					size := 256
					if upload {
						size = 512
					}
					n, err := io.Copy(io.Discard, b.reader(t.Context(), bytes.NewReader(make([]byte, size)), upload))
					if err != nil || n != int64(size) {
						t.Errorf("bytes %d err %v", n, err)
					}
				})
			}
		}
		wg.Wait()
		if d := time.Since(start); d != time.Second {
			t.Fatalf("aggregate elapsed %v", d)
		}
		b.Set(Limits{})
		start = time.Now()
		for _, up := range []bool{false, true} {
			if _, err := io.Copy(io.Discard, b.reader(t.Context(), bytes.NewReader(make([]byte, 128<<10)), up)); err != nil {
				t.Fatal(err)
			}
		}
		if time.Since(start) != 0 {
			t.Fatal("unlimited transfer waited")
		}
	})
}

func TestBandwidthMediaAndRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		payload := strings.Repeat("x", 1024)
		transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
			response := &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}
			switch r.Method {
			case "GET":
				response.Body = io.NopCloser(strings.NewReader(payload))
			case "PATCH", "POST":
				response.Header.Set("Location", "https://example.test/session")
			case "PUT":
				data, err := io.ReadAll(r.Body)
				if err != nil {
					return nil, err
				}
				if string(data) != payload || r.ContentLength != 1024 {
					t.Fatal("wrong upload body")
				}
				response.Body = io.NopCloser(strings.NewReader(`{"id":"id"}`))
			default:
				t.Fatal("unexpected method")
			}
			return response, nil
		})
		b := NewBandwidth(Limits{UploadKiB: 1, DownloadKiB: 1}, nil)
		open := func() *Client {
			return NewClient(&http.Client{Transport: transport}, ClientOptions{BaseURL: "https://example.test/drive/v3", Bandwidth: b})
		}
		start := time.Now()
		timed, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
		defer cancel()
		if err := open().Download(timed, "id", io.Discard); !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 10*time.Millisecond {
			t.Fatalf("deadline: %v", err)
		}
		var dst bytes.Buffer
		if err := open().Download(ctx, "id", &dst); err != nil {
			t.Fatal(err)
		}
		if err := open().DownloadRevision(ctx, "id", "rev", &dst); err != nil {
			t.Fatal(err)
		}
		if dst.String() != payload+payload || time.Since(start) != 2*time.Second {
			t.Fatalf("download and retry: %s", time.Since(start))
		}
		start = time.Now()
		if _, err := open().CreateWithID(ctx, "id", Create{Name: "test", MIMEType: "text/plain"}, strings.NewReader(payload), 1024); err != nil {
			t.Fatal(err)
		}
		if _, err := open().UpdateContent(ctx, "id", Update{ContentChanged: true}, strings.NewReader(payload), 1024); err != nil {
			t.Fatal(err)
		}
		if time.Since(start) != 1900*time.Millisecond {
			t.Fatalf("upload after idle: %s", time.Since(start))
		}
	})
}

func TestBandwidthChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limits := Limits{DownloadKiB: 1}
		b := NewBandwidth(limits, func() (Limits, error) { return limits, nil })
		start := time.Now()
		limits.DownloadKiB = 0
		if _, err := io.Copy(io.Discard, b.reader(t.Context(), strings.NewReader(strings.Repeat("x", 4096)), false)); err != nil {
			t.Fatal(err)
		}
		if d := time.Since(start); d < time.Second || d > 1050*time.Millisecond {
			t.Fatalf("change not picked up mid-transfer %v", d)
		}
		limits.DownloadKiB = 2
		time.Sleep(time.Second)
		start = time.Now()
		if _, err := io.Copy(io.Discard, b.reader(t.Context(), strings.NewReader(strings.Repeat("x", 1024)), false)); err != nil {
			t.Fatal(err)
		}
		if time.Since(start) != 500*time.Millisecond {
			t.Fatalf("re-enabled cap %v", time.Since(start))
		}
	})
}
