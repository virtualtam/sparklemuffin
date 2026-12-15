// Copyright VirtualTam 2022, 2026
// SPDX-License-Identifier: MIT

package fetching

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cespare/xxhash/v2"
	"github.com/mmcdole/gofeed/v2"

	"github.com/virtualtam/sparklemuffin/internal/http/httpsafe"
)

// A Client performs outgoing HTTP requests to get remote feed data.
//
// It leverages previously saved HTTP headers to perform HTTP conditional requests
// and benefit from remote server caching.
type Client struct {
	httpClient *http.Client
	userAgent  string

	feedParser *gofeed.Parser
}

// NewClient initializes and returns a Client using httpClient to perform requests as-is.
//
// This client must only be used when HTTP/HTTPS traffic goes through a proxy, or for testing.
func NewClient(httpClient *http.Client, userAgent string) *Client {
	return &Client{
		httpClient: httpClient,
		userAgent:  userAgent,
		feedParser: gofeed.NewParser(),
	}
}

// NewSafeClient initializes and returns a Client backed by an SSRF-guarded http.Client.
//
// This client is recommended for production usage, as it will return an error when attempting
// to perform requests to hosts / IP addresses that belong to unroutable address ranges.
//
// It MUST NOT be used when HTTP/HTTPS traffic goes through a proxy (otherwise all requests will be blocked).
func NewSafeClient(userAgent string, timeout time.Duration) (*Client, error) {
	transport, err := httpsafe.NewSafeTransport()
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}

	return NewClient(httpClient, userAgent), nil
}

// Fetch performs an HTTP request to get feed data and parses it.
//
// Adapted from gofeed.Parser.ParseURL with the following modifications:
// - User-Agent header;
// - Use the value of the ETag header to set the If-None-Match header;
// - Use the value of the Last-Modified header to set the If-Modified-Since header.
func (c *Client) Fetch(ctx context.Context, feedURL string, eTag string, lastModified time.Time) (FeedStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return FeedStatus{}, fmt.Errorf("feed: failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)

	if eTag != "" {
		req.Header.Set(HeaderIfNoneMatch, eTag)
	}

	if !lastModified.IsZero() {
		req.Header.Set(HeaderIfModifiedSince, formatLastModified(lastModified))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return FeedStatus{}, fmt.Errorf("feed: failed to perform request: %w", err)
	}

	defer func() {
		ce := resp.Body.Close()
		if ce != nil {
			err = ce
		}
	}()

	respETag := resp.Header.Get(HeaderEntityTag)
	respLastModified := parseLastModified(resp.Header.Get(HeaderLastModified))

	feedStatus := FeedStatus{
		StatusCode:   resp.StatusCode,
		ETag:         respETag,
		LastModified: respLastModified,
	}

	if resp.StatusCode == http.StatusNotModified {
		return feedStatus, nil
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return FeedStatus{}, &gofeed.HTTPError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return FeedStatus{}, fmt.Errorf("feed: failed to read response body: %w", err)
	}

	parsedFeed, err := c.feedParser.ParseString(string(body))
	if err != nil {
		return FeedStatus{}, err
	}

	feedStatus.Feed = parsedFeed
	feedStatus.BodySizeBytes = uint64(len(body))
	feedStatus.Hash = xxhash.Sum64(body)

	return feedStatus, nil
}
