package plugins

import (
	"strings"
	"testing"
)

func TestParseLink(t *testing.T) {
	for _, tc := range []struct{ link, wantErr string }{
		{"https://github.com/owner/repo/blob/main/dir/waybar.css.tmpl", ""},
		{"https://github.com/owner/repo/tree/main/dir", "folder links are not supported yet"},
		{"http://github.com/owner/repo/blob/main/a", "https"},
		{"https://example.com/owner/repo/blob/main/a", "github.com"},
		{"https://github.com/owner/repo/blob/main/../a", "path"},
		{"https://github.com/owner/repo/blob/main/%2e%2e/a", "path"},
		{"https://github.com/owner/repo/blob/main/a?raw=1", "link"},
	} {
		t.Run(tc.link, func(t *testing.T) {
			s, err := ParseLink(tc.link)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("ParseLink = %+v, %v; want %s", s, err, tc.wantErr)
				}
				return
			}
			if err != nil || s != (Source{"owner", "repo", "main", "dir/waybar.css.tmpl"}) {
				t.Fatalf("ParseLink = %+v, %v", s, err)
			}
		})
	}
}
