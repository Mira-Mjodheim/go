package pagination

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
)

// RequestOptions represents the options for an HTTP request.
type RequestOptions struct {
	QueryParams  url.Values
	Headers      http.Header
	PathParams   map[string]string
	Body         interface{}
	PageSize     int
	PageNumber   int
	SortBy       string
	FilterBy     string
}

// ETagCache stores ETags for given request options.
type ETagCache struct {
	etags map[string]string
}

// NewETagCache returns a new ETagCache instance.
func NewETagCache() *ETagCache {
	return &ETagCache{etags: make(map[string]string)}
}

// GetETag returns the ETag for the given request options if it exists.
func (c *ETagCache) GetETag(options RequestOptions) (string, bool) {
	key := c.getKey(options)
	etag, ok := c.etags[key]
	return etag, ok
}

// SetETag stores the ETag for the given request options.
func (c *ETagCache) SetETag(options RequestOptions, etag string) {
	key := c.getKey(options)
	c.etags[key] = etag
}

// getKey generates a unique key for the given request options.
func (c *ETagCache) getKey(options RequestOptions) string {
	hasher := md5.New()
	hasher.Write([]byte(options.QueryParams.Encode()))
	hasher.Write([]byte(options.Headers.Encode()))
	hasher.Write([]byte(fmt.Sprintf("%v", options.PathParams)))
	hasher.Write([]byte(fmt.Sprintf("%v", options.Body)))
	hasher.Write([]byte(fmt.Sprintf("%d%d%s%s", options.PageSize, options.PageNumber, options.SortBy, options.FilterBy)))
	return hex.EncodeToString(hasher.Sum(nil))
}

// PaginationHelper handles pagination with ETag caching.
type PaginationHelper struct {
	cache *ETagCache
}

// NewPaginationHelper returns a new PaginationHelper instance.
func NewPaginationHelper() *PaginationHelper {
	return &PaginationHelper{cache: NewETagCache()}
}

// FetchPage fetches a page of data with the given request options.
func (h *PaginationHelper) FetchPage(options RequestOptions) (*http.Response, error) {
	etag, ok := h.cache.GetETag(options)
	req, err := http.NewRequest("GET", options.QueryParams.Encode(), nil)
	if err != nil {
		return nil, err
	}

	if ok {
		req.Header.Set("If-None-Match", etag)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotModified {
		// Handle 304 Not Modified
		return resp, nil
	} else if resp.StatusCode == http.StatusOK {
		etag := resp.Header.Get("ETag")
		h.cache.SetETag(options, etag)
	}

	return resp, nil
}

// HasRequestOptionsChanged checks if the request options have changed.
func HasRequestOptionsChanged(prev, curr RequestOptions) bool {
	return !reflect.DeepEqual(prev, curr)
}
