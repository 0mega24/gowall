package templates

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct{ name, header, want string }{
		{"good", "name = 'test'\ndescription = 'test colours'\ntarget = '$XDG_CONFIG_HOME/test'\ninclude = 'include test'\nrequires = ['ansi', 'special']", ""},
		{"unknown key", "name = 'test'\ntargte = 'bad'", "unknown"},
		{"name mismatch", "name = 'other'", "name"},
		{"bad variable", "name = 'test'\ntarget = '$PATH/test'", "PATH"},
		{"braced variable", "name = 'test'\ntarget = '${HOME}/test'", ""},
		{"malformed variable", "name = 'test'\ntarget = '${HOME/test'", "target"},
		{"bad requirement", "name = 'test'\nrequires = ['ansii']", "ansii"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse("/templates/test.tmpl", []byte("{{/* gowall\n"+tc.header+"\n*/}}\n{{.bg.hex}}"))
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("Parse error = %v, want %q", err, tc.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != "test" || got.Path != "/templates/test.tmpl" {
				t.Fatalf("Parse = %+v", got)
			}
			if tc.name == "good" {
				target, err := got.ExpandTarget(func(key string) string {
					if key == "XDG_CONFIG_HOME" {
						return "/config"
					}
					return ""
				})
				if err != nil || target != "/config/test" {
					t.Fatalf("ExpandTarget = %q, %v", target, err)
				}
			}
		})
	}
	for _, source := range []string{"body", "{{/* gowall\nname='test'", "{{/* other */}}"} {
		if _, err := Parse("test.tmpl", []byte(source)); err == nil {
			t.Errorf("Parse(%q) accepted missing header", source)
		}
	}
}
