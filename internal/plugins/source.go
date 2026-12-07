// Package plugins pins GitHub data files and verifies the local cache.
package plugins

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type Source struct{ Owner, Repo, Ref, Path string }

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func ValidName(name string) bool { return namePattern.MatchString(name) }

func ParseLink(link string) (Source, error) {
	u, err := url.Parse(link)
	if err != nil {
		return Source{}, fmt.Errorf("invalid GitHub link: %w", err)
	}
	if u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Source{}, fmt.Errorf("link must be an https://github.com file link")
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	if len(parts) >= 3 && parts[2] == "tree" {
		return Source{}, fmt.Errorf("folder links are not supported yet")
	}
	if len(parts) < 5 || parts[2] != "blob" {
		return Source{}, fmt.Errorf("link must use /owner/repo/blob/ref/path")
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, "\\\x00") {
			return Source{}, fmt.Errorf("invalid link path")
		}
	}
	return Source{parts[0], parts[1], parts[3], strings.Join(parts[4:], "/")}, nil
}
