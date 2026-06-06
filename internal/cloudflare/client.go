// Package cloudflare is a tiny, dependency-free client for the subset of the
// Cloudflare API needed to resolve zones and purge cache.
//
// API reference: https://developers.cloudflare.com/api/
package cloudflare

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiBase = "https://api.cloudflare.com/client/v4"

// maxResponseBytes bounds how much of a response we read into memory. The
// Cloudflare endpoints we use return small JSON payloads; this caps a
// pathological or hostile response from exhausting memory.
const maxResponseBytes = 4 << 20 // 4 MiB

// Client talks to the Cloudflare REST API using a bearer token.
type Client struct {
	token string
	http  *http.Client
}

// New returns a Client with a sane default timeout and a TLS 1.2+ floor.
func New(token string) *Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 30 * time.Second, Transport: transport},
	}
}

// apiError mirrors a single entry in the Cloudflare errors array.
type apiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e apiError) String() string { return fmt.Sprintf("%s (code %d)", e.Message, e.Code) }

// envelope is the standard Cloudflare response wrapper.
type envelope struct {
	Success bool            `json:"success"`
	Errors  []apiError      `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

// Zone is a Cloudflare zone (a registered domain managed by Cloudflare).
type Zone struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// do performs an authenticated request and unwraps the standard envelope,
// returning the raw result payload on success.
func (c *Client) do(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, apiBase+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var env envelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	if !env.Success {
		if len(env.Errors) > 0 {
			msgs := make([]string, len(env.Errors))
			for i, e := range env.Errors {
				msgs[i] = e.String()
			}
			return nil, fmt.Errorf("cloudflare API error: %s", strings.Join(msgs, "; "))
		}
		return nil, fmt.Errorf("cloudflare API returned failure (HTTP %d)", resp.StatusCode)
	}
	return env.Result, nil
}

// VerifyToken checks that the configured token is valid and active.
func (c *Client) VerifyToken(ctx context.Context) error {
	_, err := c.do(ctx, http.MethodGet, "/user/tokens/verify", nil)
	return err
}

// zonesByName looks up zones whose name exactly matches the given value.
func (c *Client) zonesByName(ctx context.Context, name string) ([]Zone, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("status", "active")
	raw, err := c.do(ctx, http.MethodGet, "/zones?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	var zones []Zone
	if err := json.Unmarshal(raw, &zones); err != nil {
		return nil, fmt.Errorf("decode zones: %w", err)
	}
	return zones, nil
}

// ResolveZone finds the Cloudflare zone that owns the given hostname.
//
// A hostname like "zeus.zuselab.dev" may live under the zone "zuselab.dev",
// so we walk the dotted labels from most specific to least specific
// ("zeus.zuselab.dev", then "zuselab.dev", …) and return the first match.
// The bare TLD is never queried.
func (c *Client) ResolveZone(ctx context.Context, host string) (Zone, error) {
	labels := strings.Split(host, ".")
	for i := 0; i+1 < len(labels); i++ {
		candidate := strings.Join(labels[i:], ".")
		zones, err := c.zonesByName(ctx, candidate)
		if err != nil {
			return Zone{}, err
		}
		if len(zones) > 0 {
			return zones[0], nil
		}
	}
	return Zone{}, fmt.Errorf(
		"no active Cloudflare zone found for %q (is the domain on this account and the token scoped to it?)",
		host,
	)
}

// PurgeFiles purges specific URLs from a zone's cache.
func (c *Client) PurgeFiles(ctx context.Context, zoneID string, files []string) error {
	body := map[string]any{"files": files}
	_, err := c.do(ctx, http.MethodPost, "/zones/"+zoneID+"/purge_cache", body)
	return err
}

// PurgeEverything purges the entire cache for a zone.
func (c *Client) PurgeEverything(ctx context.Context, zoneID string) error {
	body := map[string]any{"purge_everything": true}
	_, err := c.do(ctx, http.MethodPost, "/zones/"+zoneID+"/purge_cache", body)
	return err
}
