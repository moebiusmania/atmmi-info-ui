// Package atm fetches the ATM homepage and the giromilano JSON API, and holds the HTTP client
// shared by every upstream request.
package atm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	Website = "https://www.atm.it/it/Pagine/default.aspx"
	API     = "https://giromilano.atm.it/proxy.tpportal/api/tpPortal/tpl/atm"

	// UserAgent is sent on every upstream request: www.atm.it answers HTTP 500 to Go's default
	// "Go-http-client/1.1".
	UserAgent = "atmmi-info-ui (+https://github.com/moebiusmania/atmmi-info-ui)"

	// MaxBodySize caps upstream response bodies, so a broken or hostile upstream cannot exhaust
	// memory. The ATM homepage is ~60 KB and the ARPA query ~200 KB.
	MaxBodySize = 8 << 20
)

var client = &http.Client{Timeout: 20 * time.Second}

// Get fetches url and returns its body; label prefixes the errors.
func Get(ctx context.Context, url, label string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("%s: HTTP %d", label, res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, MaxBodySize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > MaxBodySize {
		return nil, fmt.Errorf("%s: response larger than %d bytes", label, MaxBodySize)
	}
	return body, nil
}

// GetJSON fetches url and decodes its JSON body into v; label prefixes the errors.
func GetJSON(ctx context.Context, url, label string, v any) error {
	body, err := Get(ctx, url, label)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

// GetPage fetches the ATM homepage HTML.
func GetPage(ctx context.Context) (string, error) {
	body, err := Get(ctx, Website, "getPage")
	return string(body), err
}

// GetAPI fetches a giromilano API resource and decodes its JSON into v.
func GetAPI(ctx context.Context, resource string, v any) error {
	return GetJSON(ctx, API+"/"+resource, fmt.Sprintf("getApi(%s)", resource), v)
}
