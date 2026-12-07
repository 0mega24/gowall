package plugins

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const maxSize = 1 << 20

var (
	commitPattern = regexp.MustCompile(`^[a-fA-F0-9]{40}$`)
	hashPattern   = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
)

type Client struct {
	HTTP     *http.Client
	API, Raw string
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second, CheckRedirect: sameOrigin}, API: "https://api.github.com", Raw: "https://raw.githubusercontent.com"}
}

// sameOrigin keeps a redirect from sending a request to another host or scheme.
func sameOrigin(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("stopped after 5 redirects")
	}
	if req.URL.Scheme != via[0].URL.Scheme || req.URL.Host != via[0].URL.Host {
		return fmt.Errorf("redirect to %s://%s refused", req.URL.Scheme, req.URL.Host)
	}
	return nil
}

func (c *Client) read(ctx context.Context, address, accept string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	response, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %s", address, response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s: response exceeds %d bytes", address, limit)
	}
	return data, nil
}

func (c *Client) Resolve(ctx context.Context, s Source) (string, error) {
	address := strings.TrimRight(c.API, "/") + "/repos/" + url.PathEscape(s.Owner) + "/" + url.PathEscape(s.Repo) + "/commits/" + url.PathEscape(s.Ref)
	data, err := c.read(ctx, address, "application/vnd.github.sha", 128)
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(data))
	if !commitPattern.MatchString(commit) {
		return "", fmt.Errorf("%s: invalid commit SHA", address)
	}
	return strings.ToLower(commit), nil
}

func (c *Client) Fetch(ctx context.Context, s Source, commit string) ([]byte, error) {
	if !commitPattern.MatchString(commit) {
		return nil, fmt.Errorf("invalid commit SHA %q", commit)
	}
	parts := strings.Split(s.Path, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	address := strings.TrimRight(c.Raw, "/") + "/" + url.PathEscape(s.Owner) + "/" + url.PathEscape(s.Repo) + "/" + commit + "/" + strings.Join(parts, "/")
	return c.read(ctx, address, "", maxSize)
}
