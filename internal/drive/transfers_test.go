package drive

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type observedBody struct {
	io.Reader
	check func()
}

func (b observedBody) Read(buf []byte) (int, error) {
	b.check()
	return b.Reader.Read(buf)
}

func TestTransferHooksBracketMedia(t *testing.T) {
	active := ""
	starts := 0
	begin := func(kind string) func() func() {
		return func() func() {
			if active != "" {
				t.Fatal("overlapping callbacks")
			}
			active = kind
			starts++
			return func() { active = "" }
		}
	}
	var received, sent int64
	hooks := TransferHooks{Download: begin("download"), Upload: begin("upload"),
		DownloadBytes: func(n int64) { received += n },
		UploadBytes:   func(n int64) { sent += n },
	}
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPut {
			if active != "upload" {
				t.Fatal("missing active upload")
			}
			if _, err := io.CopyN(io.Discard, r.Body, 3); err != nil {
				t.Fatal(err)
			}
			return nil, errors.New("interrupted")
		}
		body := observedBody{Reader: strings.NewReader("bytes"), check: func() {
			if active != "download" {
				t.Fatal("missing active download")
			}
		}}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(body)}, nil
	})
	client := NewClient(&http.Client{Transport: transport}, ClientOptions{Transfers: hooks})
	if err := client.Download(t.Context(), "file", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := client.DownloadRevision(t.Context(), "file", "revision", io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Export(t.Context(), "file", "application/pdf"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.sendUpload(t.Context(), "https://drive.invalid/session", "file", strings.NewReader("bytes"), 5); err == nil {
		t.Fatal("expected interruption")
	}
	if received != 5 || sent != 3 {
		t.Fatalf("ordinary download and partial upload bytes = %d, %d", received, sent)
	}
	if starts != 4 || active != "" {
		t.Fatalf("starts %d, active %q", starts, active)
	}
}
