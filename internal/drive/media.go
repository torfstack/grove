package drive

import (
	"context"
	"errors"
	"io"
	"net/url"
)

func (c *Client) Download(ctx context.Context, id string, dst io.Writer) error {
	resp, err := c.request(ctx, "GET", c.base+"/files/"+url.PathEscape(id), url.Values{"alt": {"media"}}, nil, "", true)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if c.transfers.Download != nil {
		defer c.transfers.Download()()
	}
	if _, err = io.Copy(dst, observeBytes(c.bandwidth.reader(ctx, resp.Body, false), c.transfers.DownloadBytes)); err != nil {
		return privateError{"drive download failed", err}
	}
	return nil
}

func (c *Client) Export(ctx context.Context, id, format string) ([]byte, error) {
	resp, err := c.request(ctx, "GET", c.base+"/files/"+url.PathEscape(id)+"/export", url.Values{"mimeType": {format}}, nil, "", true)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	const limit = 10 << 20
	if resp.StatusCode != 200 || resp.ContentLength > limit {
		return nil, errors.New("invalid Drive export response")
	}
	if c.transfers.Download != nil {
		defer c.transfers.Download()()
	}
	data, err := io.ReadAll(io.LimitReader(c.bandwidth.reader(ctx, resp.Body, false), limit+1))
	if err != nil || len(data) == 0 || len(data) > limit {
		return nil, errors.New("incomplete or oversized Drive export")
	}
	return data, nil
}

type observedReader struct {
	source io.Reader
	report func(int64)
}

func observeBytes(source io.Reader, report func(int64)) io.Reader {
	if report == nil {
		return source
	}
	return observedReader{source, report}
}

func (r observedReader) Read(buf []byte) (int, error) {
	n, err := r.source.Read(buf)
	if n > 0 {
		r.report(int64(n))
	}
	return n, err
}
