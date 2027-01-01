package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TransferHooks bracket media I/O and return a completion callback.
// Multiple transfers can overlap.
type TransferHooks struct {
	Download, Upload func() func()
	// Count file bodies after pacing. Exports and historical revisions are outside the file plan.
	DownloadBytes, UploadBytes func(int64)
}

type ClientOptions struct {
	Transfers TransferHooks
	Bandwidth *Bandwidth
	BaseURL   string
	PageSize  int
}
type Client struct {
	transfers TransferHooks
	bandwidth *Bandwidth
	http      *http.Client
	base      string
	pageSize  int
}

func NewClient(client *http.Client, opts ClientOptions) *Client {
	if opts.BaseURL == "" {
		opts.BaseURL = "https://www.googleapis.com/drive/v3"
	}
	if opts.PageSize == 0 {
		opts.PageSize = 100
	}
	httpClient := *client
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return errors.New("redirect refused") }
	return &Client{transfers: opts.Transfers, bandwidth: opts.Bandwidth, http: &httpClient, base: strings.TrimRight(opts.BaseURL, "/"), pageSize: opts.PageSize}
}

const fields = "id,name,mimeType,parents,size,md5Checksum,version,modifiedTime,headRevisionId,driveId,ownedByMe,trashed,explicitlyTrashed,appProperties,owners(displayName),resourceKey,capabilities(canEdit,canDownload,canModifyContent,canAddChildren),shortcutDetails(targetId,targetMimeType,targetResourceKey)"

var ErrUnauthorized = errors.New("drive request rejected with HTTP 401")
var ErrPermission = errors.New("drive permission denied")
var ErrNotFound = errors.New("drive object is missing")
var ErrMutationRejected = errors.New("drive mutation was rejected")

func (c *Client) request(ctx context.Context, method, path string, q url.Values, data []byte, contentType string, readOnly bool) (*http.Response, error) {
	attempts := 1
	if readOnly {
		attempts = 3
	}
	for n := 0; n < attempts; n++ {
		req, err := http.NewRequestWithContext(ctx, method, path+"?"+q.Encode(), bytes.NewReader(data))
		if err != nil {
			return nil, errors.New("cannot build Drive request")
		}
		if key, ok := ctx.Value(resourceKey{}).(string); ok && method == http.MethodGet {
			req.Header.Set("X-Goog-Drive-Resource-Keys", key)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, privateError{"drive request failed or cancelled", err}
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}
		if err := rejectResponse(resp, readOnly && n+1 < attempts); err != nil {
			return nil, err
		}
		if err := waitForRetry(ctx, resp.Header, n); err != nil {
			return nil, err
		}
	}
	return nil, errors.New("drive request failed")
}

func rejectResponse(resp *http.Response, retry bool) error {
	defer func() { _ = resp.Body.Close() }()
	if err := accessError(resp); err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if retry && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) {
		return nil
	}
	return errors.New("drive request rejected with HTTP " + strconv.Itoa(resp.StatusCode))
}

func waitForRetry(ctx context.Context, header http.Header, n int) error {
	delay := time.Duration(n+1) * 100 * time.Millisecond
	if seconds, err := strconv.Atoi(header.Get("Retry-After")); err == nil && seconds > 0 {
		if seconds > 2 {
			seconds = 2
		}
		delay = time.Duration(seconds) * time.Second
	}
	timer := time.NewTimer(delay)
	select {
	case <-ctx.Done():
		timer.Stop()
		return privateError{"drive request cancelled", ctx.Err()}
	case <-timer.C:
	}
	return nil

}

func accessError(resp *http.Response) error {
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusForbidden, http.StatusBadRequest:
	default:
		return nil
	}
	message := "drive request rejected with HTTP " + strconv.Itoa(resp.StatusCode)
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	var payload struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	if err == nil && json.Unmarshal(body, &payload) == nil {
		for _, item := range payload.Error.Errors {
			switch item.Reason {
			case "insufficientFilePermissions", "insufficientPermissions", "appNotAuthorizedToFile", "teamDriveMembershipRequired":
				return privateError{message + " (" + item.Reason + ")", ErrPermission}
			case "rateLimitExceeded", "userRateLimitExceeded", "storageQuotaExceeded", "dailyLimitExceeded":
				return errors.New(message + " (" + item.Reason + ")")
			}
		}
	}
	return errors.New(message)
}

func decode(resp *http.Response, target any) error {
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(target); err != nil {
		return privateError{"invalid Drive response", err}
	}
	return nil
}
func (c *Client) Get(ctx context.Context, id string) (File, error) {
	resp, err := c.request(ctx, "GET", c.base+"/files/"+url.PathEscape(id), url.Values{"fields": {fields}}, nil, "", true)
	if err != nil {
		return File{}, err
	}
	var w wireFile
	if err = decode(resp, &w); err != nil {
		return File{}, err
	}
	if w.ID == "" {
		return File{}, errors.New("missing Drive identity")
	}
	return w.file(), nil
}
func (c *Client) List(ctx context.Context, query, token string) (Page, error) {
	resp, err := c.request(ctx, "GET", c.base+"/files", url.Values{"q": {query}, "pageToken": {token}, "pageSize": {strconv.Itoa(c.pageSize)}, "spaces": {"drive"}, "corpora": {"user"}, "fields": {"nextPageToken,incompleteSearch,files(" + fields + ")"}}, nil, "", true)
	if err != nil {
		return Page{}, err
	}
	var w struct {
		Files      []wireFile `json:"files"`
		Next       string     `json:"nextPageToken"`
		Incomplete bool       `json:"incompleteSearch"`
	}
	if err = decode(resp, &w); err != nil {
		return Page{}, err
	}
	p := Page{NextToken: w.Next, Incomplete: w.Incomplete}
	for _, f := range w.Files {
		if f.ID == "" {
			return Page{}, errors.New("missing Drive identity")
		}
		p.Files = append(p.Files, f.file())
	}
	return p, nil
}
func ListAll(ctx context.Context, api API, query string) ([]File, error) {
	var result []File
	token := ""
	seen := map[string]bool{}
	for {
		page, err := api.List(ctx, query, token)
		if err != nil {
			return nil, err
		}
		if page.Incomplete {
			return nil, errors.New("drive listing is incomplete")
		}
		result = append(result, page.Files...)
		if page.NextToken == "" {
			return result, nil
		}
		if seen[page.NextToken] || len(page.NextToken) > 4096 || strings.ContainsAny(page.NextToken, "\r\n\x00") {
			return nil, errors.New("invalid Drive pagination")
		}
		seen[page.NextToken] = true
		token = page.NextToken
	}
}
func ChildrenQuery(id string) string {
	return "'" + EscapeQuery(id) + "' in parents and trashed = false"
}
func EscapeQuery(value string) string {
	return strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(value)
}

type privateError struct {
	message string
	cause   error
}

func (e privateError) Error() string { return e.message }
func (e privateError) Unwrap() error { return e.cause }

func (c *Client) AccountEmail(ctx context.Context) (string, error) {
	resp, err := c.request(ctx, http.MethodGet, c.base+"/about", url.Values{"fields": {"user(emailAddress)"}}, nil, "", true)
	if err != nil {
		return "", err
	}
	var about struct{ User struct{ EmailAddress string } }
	if err = decode(resp, &about); err != nil {
		return "", err
	}
	email := strings.TrimSpace(about.User.EmailAddress)
	if !strings.Contains(email, "@") || strings.ContainsAny(email, "\r\n") {
		return "", errors.New("missing Drive account email")
	}
	return email, nil
}
