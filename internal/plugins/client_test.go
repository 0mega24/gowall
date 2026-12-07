package plugins

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient(t *testing.T) {
	sha := strings.Repeat("a", 40)
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/o/r/commits/main" || r.Header.Get("Accept") != "application/vnd.github.sha" {
			t.Errorf("resolve request = %s %v", r.URL, r.Header)
		}
		if _, err := fmt.Fprint(w, sha); err != nil {
			t.Error(err)
		}
	})
	rawHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body string
		switch r.URL.Path {
		case "/o/r/" + sha + "/a.tmpl":
			body = "template"
		case "/o/r/" + sha + "/big":
			body = strings.Repeat("x", (1<<20)+1)
		default:
			http.NotFound(w, r)
			return
		}
		if _, err := fmt.Fprint(w, body); err != nil {
			t.Error(err)
		}
	})
	t.Run("in-process", func(t *testing.T) {
		c := &Client{API: "https://api.test", Raw: "https://raw.test", HTTP: &http.Client{Transport: clientTransport(func(r *http.Request) (*http.Response, error) {
			w := httptest.NewRecorder()
			if r.URL.Host == "api.test" {
				apiHandler.ServeHTTP(w, r)
			} else {
				rawHandler.ServeHTTP(w, r)
			}
			return w.Result(), nil
		})}}
		checkClient(t, c, sha)
	})
	t.Run("servers", func(t *testing.T) {
		api := httptest.NewServer(apiHandler)
		defer api.Close()
		raw := httptest.NewServer(rawHandler)
		defer raw.Close()
		checkClient(t, &Client{HTTP: api.Client(), API: api.URL, Raw: raw.URL}, sha)
	})
}

type clientTransport func(*http.Request) (*http.Response, error)

func (f clientTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func checkClient(t *testing.T, c *Client, sha string) {
	t.Helper()
	s := Source{"o", "r", "main", "a.tmpl"}
	got, err := c.Resolve(context.Background(), s)
	if err != nil || got != sha {
		t.Fatalf("Resolve = %q, %v", got, err)
	}
	data, err := c.Fetch(context.Background(), s, sha)
	if err != nil || string(data) != "template" {
		t.Fatalf("Fetch = %q, %v", data, err)
	}
	for _, path := range []string{"big", "missing"} {
		s.Path = path
		_, err := c.Fetch(context.Background(), s, sha)
		if err == nil || !strings.Contains(err.Error(), c.Raw) {
			t.Fatalf("Fetch(%s) = %v", path, err)
		}
	}
}

func TestRedirectOtherHost(t *testing.T) {
	hit := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer other.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/x", http.StatusFound)
	}))
	defer api.Close()
	c := NewClient()
	c.API = api.URL
	if _, err := c.Resolve(context.Background(), Source{"o", "r", "main", "a.tmpl"}); err == nil || hit {
		t.Fatalf("redirect to %s = %v, hit %v", other.URL, err, hit)
	}
}
