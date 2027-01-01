package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestForbiddenDriveErrorIncludesReasonWithoutResponseMessage(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		body := `{"error":{"code":403,"message":"PRIVATE_ERROR_MESSAGE","errors":[{"reason":"insufficientFilePermissions"}]}}`
		return &http.Response{StatusCode: http.StatusForbidden, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}, ClientOptions{BaseURL: "https://drive.invalid"})
	_, err := client.request(context.Background(), http.MethodGet, "https://drive.invalid/drive/v3/revisions", url.Values{}, nil, "", true)
	if !errors.Is(err, ErrPermission) || !strings.Contains(err.Error(), "insufficientFilePermissions") || strings.Contains(err.Error(), "PRIVATE_ERROR_MESSAGE") {
		t.Fatalf("forbidden error was not safely diagnosed: %v", err)
	}
}

func TestBadRequestDriveErrorReportsActualStatus(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusBadRequest, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"error":{"message":"private"}}`))}, nil
	})}, ClientOptions{BaseURL: "https://drive.invalid"})
	_, err := client.request(context.Background(), http.MethodGet, "https://drive.invalid/drive/v3/files", url.Values{}, nil, "", true)
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") || strings.Contains(err.Error(), "HTTP 403") || strings.Contains(err.Error(), "private") {
		t.Fatalf("bad request error did not report a safe actual status: %v", err)
	}
}

func TestListAllPages(t *testing.T)       { testPages(t, false, false) }
func TestEmptyPageContinues(t *testing.T) { testPages(t, false, true) }
func TestIncompleteListing(t *testing.T)  { testPages(t, true, false) }
func testPages(t *testing.T, incomplete, empty bool) {
	t.Helper()
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("q") != "'parent' in parents and trashed = false" {
			t.Error("wrong query")
		}
		if r.URL.Query().Get("fields") == "" {
			t.Error("missing selected fields")
		}
		if calls == 1 {
			files := `[{"id":"one","name":"a","mimeType":"text/plain","size":"0","md5Checksum":"d41d8cd98f00b204e9800998ecf8427e","version":"1","ownedByMe":true,"capabilities":{"canDownload":true}}]`
			if empty {
				files = "[]"
			}
			_, _ = io.WriteString(w, `{"files":`+files+`,"nextPageToken":"next","incompleteSearch":`+map[bool]string{true: "true", false: "false"}[incomplete]+`}`)
		} else {
			if r.URL.Query().Get("pageToken") != "next" {
				t.Error("wrong token")
			}
			_, _ = io.WriteString(w, `{"files":[{"id":"two","name":"b","mimeType":"application/vnd.google-apps.folder","ownedByMe":true}]}`)
		}
	}))
	defer s.Close()
	api := NewClient(s.Client(), ClientOptions{BaseURL: s.URL, PageSize: 2})
	got, err := ListAll(context.Background(), api, "'parent' in parents and trashed = false")
	if incomplete {
		if err == nil || calls != 1 {
			t.Fatal("incomplete search accepted")
		}
		return
	}
	want := 2
	if empty {
		want = 1
	}
	if err != nil || len(got) != want || calls != 2 {
		t.Fatalf("pages: %v count %d", err, len(got))
	}
	if !empty && (!got[0].HasSize || got[0].Size != 0 || !got[0].CanDownload) {
		t.Fatal("metadata missing")
	}
}
func TestRepeatedPageToken(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"nextPageToken":"same"}`) }))
	defer s.Close()
	_, err := ListAll(context.Background(), NewClient(s.Client(), ClientOptions{BaseURL: s.URL}), "query")
	if err == nil {
		t.Fatal("accepted repeated token")
	}
}
func TestMediaStreams(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") != "media" {
			t.Error("missing media query")
		}
		_, _ = w.Write([]byte{0, 1, 255})
	}))
	defer s.Close()
	var b bytes.Buffer
	err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Download(context.Background(), "id", &b)
	if err != nil || !bytes.Equal(b.Bytes(), []byte{0, 1, 255}) {
		t.Fatal("wrong media", err)
	}
}
func TestCreateMultipart(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !strings.Contains(r.Header.Get("Content-Type"), "multipart/related") {
			t.Error("wrong create request")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte("payload")) || !bytes.Contains(data, []byte(`"grove_run":"run"`)) {
			t.Error("missing content/ownership")
		}
		_, _ = io.WriteString(w, `{"id":"created","name":"file"}`)
	}))
	defer s.Close()
	api := NewClient(s.Client(), ClientOptions{BaseURL: s.URL})
	f, err := api.Create(context.Background(), Create{Name: "file", MIMEType: "application/octet-stream", ParentID: "root", Properties: map[string]string{"grove_run": "run"}}, strings.NewReader("payload"))
	if err != nil || f.ID != "created" {
		t.Fatal("create failed", err)
	}
}
func TestTrash(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]bool
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Method != "PATCH" || !body["trashed"] {
			t.Error("wrong trash")
		}
		_, _ = io.WriteString(w, `{"trashed":true}`)
	}))
	defer s.Close()
	if err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Trash(context.Background(), "id"); err != nil {
		t.Fatal(err)
	}
}
func TestTrashRejectedResponseIsKnownNotToHaveSucceeded(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer s.Close()
	err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Trash(context.Background(), "id")
	if !errors.Is(err, ErrMutationRejected) {
		t.Fatalf("rejected trash response was not classified: %v", err)
	}
}
func TestNoCreateRetry(t *testing.T) {
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.WriteHeader(500)
		_, _ = io.WriteString(w, "secret-sentinel")
	}))
	defer s.Close()
	_, err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Create(context.Background(), Create{Name: "x"}, nil)
	if err == nil || strings.Contains(err.Error(), "secret-sentinel") || n != 1 {
		t.Fatal("create retry or leaked error")
	}
}
func TestRetryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n++; cancel(); w.WriteHeader(429) }))
	defer s.Close()
	_, err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Get(ctx, "id")
	if err == nil || n != 1 {
		t.Fatal("ignored cancellation")
	}
}
func TestCrossOriginRedirect(t *testing.T) {
	targetCalls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls++ }))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer source.Close()
	var b bytes.Buffer
	err := NewClient(source.Client(), ClientOptions{BaseURL: source.URL}).Download(context.Background(), "id", &b)
	if err == nil || targetCalls != 0 {
		t.Fatal("redirect followed")
	}
}
func TestMetadataFields(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Query().Get("fields"), "headRevisionId") || !strings.Contains(r.URL.Query().Get("fields"), "modifiedTime") || !strings.Contains(r.URL.Query().Get("fields"), "explicitlyTrashed") {
			t.Error("revision metadata was not requested")
		}
		_, _ = io.WriteString(w, `{"id":"f","size":"7","version":"9","modifiedTime":"2026-10-10T10:00:00.000Z","headRevisionId":"revision-9","ownedByMe":true,"trashed":true,"explicitlyTrashed":false,"capabilities":{"canDownload":true}}`)
	}))
	defer s.Close()
	f, err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Get(context.Background(), "f")
	if err != nil || f.Size != 7 || f.Version != "9" || f.ModifiedTime != "2026-10-10T10:00:00.000Z" || f.HeadRevisionID != "revision-9" || !f.OwnedByMe || !f.Trashed || f.ExplicitlyTrashed {
		t.Fatal("metadata lost", err)
	}
}

func TestListDecodesExplicitTrashSeparately(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Query().Get("fields"), "explicitlyTrashed") {
			t.Error("explicit trash metadata was not requested")
		}
		_, _ = io.WriteString(w, `{"files":[{"id":"f","name":"f","mimeType":"text/plain","version":"2","size":"1","md5Checksum":"9dd4e461268c8034f5c8564e155c67a6","trashed":true,"explicitlyTrashed":false}]}`)
	}))
	defer s.Close()
	page, err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).List(context.Background(), "q", "")
	if err != nil || len(page.Files) != 1 || !page.Files[0].Trashed || page.Files[0].ExplicitlyTrashed {
		t.Fatalf("inherited trash flags decoded incorrectly: %+v %v", page, err)
	}
}
func TestErrorsRedacted(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		_, _ = io.WriteString(w, "secret-sentinel")
	}))
	defer s.Close()
	_, err := NewClient(s.Client(), ClientOptions{BaseURL: s.URL}).Get(context.Background(), "private-id")
	if err == nil || strings.Contains(err.Error(), "secret-sentinel") || strings.Contains(err.Error(), "private-id") {
		t.Fatal("unsanitized error")
	}
}

func TestCancellationIdentityIsPrivate(t *testing.T) {
	for _, operation := range []string{"request", "download", "decode", "revision", "create-folder", "pin", "upload-init", "upload-chunk", "upload-completion"} {
		t.Run(operation, func(t *testing.T) {
			client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				if operation == "request" || operation == "upload-init" || operation == "upload-chunk" {
					return nil, context.Canceled
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(cancelReader{})}, nil
			})}, ClientOptions{BaseURL: "https://private.invalid/PRIVATE_ID"})
			var err error
			switch operation {
			case "download":
				err = client.Download(context.Background(), "PRIVATE_ID", io.Discard)
			case "revision":
				err = client.DownloadRevision(context.Background(), "PRIVATE_ID", "PRIVATE_REVISION", io.Discard)
			case "create-folder":
				_, err = client.CreateWithID(context.Background(), "PRIVATE_ID", Create{Name: "folder", MIMEType: FolderMIME}, nil, 0)
			case "pin":
				err = client.SetRevisionKeepForever(context.Background(), "PRIVATE_ID", "PRIVATE_REVISION", true)
			case "upload-init":
				_, err = client.UpdateContent(context.Background(), "PRIVATE_ID", Update{ContentChanged: true}, strings.NewReader("a"), 1)
			case "upload-chunk", "upload-completion":
				_, err = client.sendChunk(context.Background(), "https://private.invalid/PRIVATE_SESSION", "PRIVATE_ID", strings.NewReader("a"), 0, 1, 1, true)
			default:
				_, err = client.Get(context.Background(), "PRIVATE_ID")
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation identity lost: %v", err)
			}
			if strings.Contains(err.Error(), "PRIVATE") || strings.Contains(err.Error(), "private.invalid") {
				t.Fatal("private request detail exposed")
			}
		})
	}
}

type cancelReader struct{}

func (cancelReader) Read([]byte) (int, error) { return 0, context.Canceled }

func TestUnauthorizedDriveError(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 401, Body: io.NopCloser(strings.NewReader("private response"))}, nil
	})}, ClientOptions{})
	if _, err := client.Get(t.Context(), "private-id"); !errors.Is(err, ErrUnauthorized) || strings.Contains(err.Error(), "private") {
		t.Fatal("missing redacted unauthorized error")
	}
}

func TestForbiddenUnknownOrQuotaIsNotPermission(t *testing.T) {
	for _, reason := range []string{"PRIVATE_ID", "rateLimitExceeded"} {
		response := &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(`{"error":{"errors":[{"reason":"` + reason + `"}]}}`))}
		err := accessError(response)
		if err == nil || errors.Is(err, ErrPermission) || strings.Contains(err.Error(), "PRIVATE") {
			t.Fatal("misclassified or exposed reason")
		}
	}
}

func TestUploadRejectionPreservesDiagnosticWithoutRetry(t *testing.T) {
	for _, tc := range []struct {
		status int
		cause  error
	}{{401, ErrUnauthorized}, {403, ErrPermission}} {
		calls := 0
		client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			body := `{"error":{"message":"PRIVATE","errors":[{"reason":"insufficientFilePermissions"}]}}`
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}, ClientOptions{})
		_, err := client.sendUpload(t.Context(), "https://drive.invalid/PRIVATE", "PRIVATE", strings.NewReader("PRIVATE"), 7)
		if calls != 1 || !errors.Is(err, tc.cause) || strings.Contains(err.Error(), "PRIVATE") {
			t.Fatal("unsafe upload diagnostic")
		}
	}
}

func TestExportRejectsIncompleteResponses(t *testing.T) {
	for _, test := range []struct {
		status int
		size   int
	}{{200, 0}, {206, 10}, {200, (10 << 20) + 1}} {
		client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: test.status, ContentLength: -1, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", test.size)))}, nil
		})}, ClientOptions{})
		if data, err := client.Export(t.Context(), "doc", "application/pdf"); err == nil || data != nil {
			t.Fatal("accepted incomplete export")
		}
	}
}

type retryBody struct {
	io.Reader
	closed int
}

func (b *retryBody) Close() error { b.closed++; return nil }

func TestRejectedBodiesClosedBeforeRetry(t *testing.T) {
	for _, tc := range []struct {
		method   string
		attempts int
	}{{"GET", 3}, {"POST", 1}} {
		t.Run(tc.method, func(t *testing.T) {
			var bodies []*retryBody
			client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				if len(bodies) > 0 && bodies[len(bodies)-1].closed != 1 {
					t.Fatal("retried with previous response open")
				}
				body := &retryBody{Reader: strings.NewReader("private")}
				bodies = append(bodies, body)
				return &http.Response{StatusCode: 503, Body: body, Header: make(http.Header)}, nil
			})}, ClientOptions{})
			_, err := client.request(t.Context(), tc.method, client.base, nil, nil, "", tc.method == "GET")
			if err == nil || strings.Contains(err.Error(), "private") || len(bodies) != tc.attempts {
				t.Fatalf("attempts %d, error %v", len(bodies), err)
			}
			if bodies[len(bodies)-1].closed != 1 {
				t.Fatal("final rejection left response open")
			}
		})
	}
}

func TestCancellationDuringDriveBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"30"}}, Body: http.NoBody}, nil
		})}, ClientOptions{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		result := make(chan error, 1)
		go func() {
			_, err := client.request(ctx, http.MethodGet, "https://drive.invalid", nil, nil, "", true)
			result <- err
		}()
		synctest.Wait()
		if calls != 1 || len(result) != 0 {
			t.Fatal("request did not wait for retry")
		}
		cancel()
		if err := <-result; !errors.Is(err, context.Canceled) || calls != 1 {
			t.Fatalf("calls=%d, err=%v", calls, err)
		}
	})
}

func TestShortcutResourceKeyScopedToTraversal(t *testing.T) {
	calls := 0
	client := NewClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		key := r.Header.Get("X-Goog-Drive-Resource-Keys")
		if calls == 2 && key != "folder/example_key" || calls != 2 && key != "" {
			t.Error("wrong resource key scope")
		}
		if !strings.Contains(r.URL.Query().Get("fields"), "shortcutDetails(targetId,targetMimeType,targetResourceKey)") || strings.Contains(r.URL.String(), "example_key") {
			t.Error("shortcut fields or key exposure")
		}
		data := `{"id":"link","shortcutDetails":{"targetId":"folder","targetMimeType":"application/vnd.google-apps.folder","targetResourceKey":"example_key"}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}, ClientOptions{})
	ctx := context.Background()
	link, err := client.Get(ctx, "link")
	if err != nil || link.TargetMIME != FolderMIME {
		t.Fatal("shortcut metadata", err)
	}
	encoded, err := json.Marshal(link)
	if err != nil || bytes.Contains(encoded, []byte("example_key")) {
		t.Fatal("resource key persisted")
	}
	if _, err = client.Get(WithTargetKey(ctx, link), "folder"); err != nil {
		t.Fatal(err)
	}
	if _, err = client.Get(ctx, "other"); err != nil {
		t.Fatal(err)
	}
}

func TestSharedBrowserMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := r.URL.Query().Get("fields")
		if !strings.Contains(fields, "owners(displayName)") || !strings.Contains(fields, "canEdit") || !strings.Contains(fields, "resourceKey") {
			t.Error("missing share metadata")
		}
		_, _ = io.WriteString(w, `{"files":[{"id":"item","name":"Notes","owners":[{"displayName":"Band"}],"capabilities":{"canEdit":true,"canDownload":false},"resourceKey":"private-key"}]}`)
	}))
	defer server.Close()
	page, err := NewClient(server.Client(), ClientOptions{BaseURL: server.URL}).List(t.Context(), "sharedWithMe and trashed = false", "")
	if err != nil || len(page.Files) != 1 {
		t.Fatal(err)
	}
	f := page.Files[0]
	if f.Owner != "Band" || !f.CanEdit || f.CanDownload || f.ResourceKey != "private-key" {
		t.Fatal("incorrect shared permissions")
	}
	data, err := json.Marshal(f)
	if err != nil || bytes.Contains(data, []byte("private-key")) || bytes.Contains(data, []byte("Band")) {
		t.Fatal("persisted private share metadata")
	}
}
