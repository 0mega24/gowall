package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/internal/plugins"
	"github.com/0mega24/gowall/v3/theme"
)

func TestPlanPlugins(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	source := "https://github.com/o/r/blob/main/a.tmpl"
	body := []byte("{{/* gowall\nname = 'a'\ntarget = '/untrusted'\n*/}}\n{{.mode}} {{.image}}")
	entry := plugins.Entry{Source: source, Commit: strings.Repeat("a", 40), SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
	if err := plugins.Store(cache, entry, body); err != nil {
		t.Fatal(err)
	}
	lock := plugins.Lock{Plugins: map[string]plugins.Entry{"a": entry}}
	if err := plugins.WriteLock(filepath.Join(dir, "gowall.lock"), lock); err != nil {
		t.Fatal(err)
	}
	e := New(filepath.Join(dir, "config.toml"), filepath.Join(dir, "state"), cache, func(string) string { return dir })
	for _, tc := range []struct{ name, target, wantErr string }{{"ok", "$HOME/output", ""}, {"missing target", "", "plugin a has no target; set it in the config"}, {"mismatch", "$HOME/output", "plugin fetch"}} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "mismatch" {
				if err := os.WriteFile(filepath.Join(cache, "plugins", entry.Commit, "a.tmpl"), []byte("bad"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			f := config.File{Plugins: map[string]config.Plugin{"a": {Source: source, Target: tc.target, Enabled: true}}}
			writes, err := e.Plan(Result{File: f, ImagePath: "/forest.png"}, theme.Dark)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Plan = %+v, %v; want %s", writes, err, tc.wantErr)
				}
				return
			}
			if err != nil || len(writes) != 1 || writes[0].Template != "plugin:a" || writes[0].Target != filepath.Join(dir, "output") || string(writes[0].Data) != "dark forest.png" {
				t.Fatalf("Plan = %+v, %v", writes, err)
			}
		})
	}
}

func TestGenerateLinkedConfig(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	base, err := config.Load("../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	base.Process.Seed = 123
	var encoded bytes.Buffer
	if err := config.Encode(&encoded, base); err != nil {
		t.Fatal(err)
	}
	body := encoded.Bytes()
	source := "https://github.com/o/r/blob/main/base.toml"
	entry := plugins.Entry{Source: source, Commit: strings.Repeat("a", 40), SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
	if err := plugins.Store(cache, entry, body); err != nil {
		t.Fatal(err)
	}
	if err := plugins.WriteLock(filepath.Join(dir, "gowall.lock"), plugins.Lock{Plugins: map[string]plugins.Entry{"base": entry}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, fmt.Appendf(nil, "extends = %q\n", source), 0o600); err != nil {
		t.Fatal(err)
	}
	image := filepath.Join(dir, "forest.png")
	if err := writeWallpaper(image); err != nil {
		t.Fatal(err)
	}
	e := New(path, filepath.Join(dir, "state"), cache, func(string) string { return dir })
	result, err := e.Generate(context.Background(), image)
	if err != nil || result.File.Process.Seed != 123 {
		t.Fatalf("Generate = %+v, %v", result.File.Process, err)
	}
}

func TestPlanPluginAliases(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	source := "https://github.com/o/r/blob/main/a.tmpl"
	lock := plugins.Lock{Plugins: make(map[string]plugins.Entry)}
	for _, v := range []struct{ name, commit, body string }{{"z", strings.Repeat("a", 40), "old"}, {"a", strings.Repeat("b", 40), "new"}} {
		body := fmt.Appendf(nil, "{{/* gowall\nname = 'a'\ntarget = '/ignored'\n*/}}\n%s", v.body)
		entry := plugins.Entry{Source: source, Commit: v.commit, SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
		lock.Plugins[v.name] = entry
		if err := plugins.Store(cache, entry, body); err != nil {
			t.Fatal(err)
		}
	}
	if err := plugins.WriteLock(filepath.Join(dir, "gowall.lock"), lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "templates"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "templates", "local.tmpl"), []byte("{{/* gowall\nname = 'local'\ntarget = '$HOME/local'\n*/}}\nlocal"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := config.File{Templates: config.Templates{Enabled: []string{"local"}}, Plugins: map[string]config.Plugin{
		"z":        {Source: source, Target: "$HOME/z", Enabled: true},
		"a":        {Source: source, Target: "$HOME/a", Enabled: true},
		"disabled": {Source: source, Enabled: false},
	}}
	e := New(filepath.Join(dir, "config.toml"), filepath.Join(dir, "state"), cache, func(string) string { return dir })
	writes, err := e.Plan(Result{File: f}, theme.Dark)
	if err != nil || len(writes) != 3 {
		t.Fatalf("Plan = %+v, %v", writes, err)
	}
	for i, want := range []struct{ name, body string }{{"local", "local"}, {"plugin:a", "new"}, {"plugin:z", "old"}} {
		if writes[i].Template != want.name || string(writes[i].Data) != want.body {
			t.Fatalf("write[%d] = %+v; want %+v", i, writes[i], want)
		}
	}
	f.Plugins["z"] = config.Plugin{Source: source, Target: "$HOME/a", Enabled: true}
	if _, err := e.Plan(Result{File: f}, theme.Dark); err == nil || !strings.Contains(err.Error(), "duplicate target") {
		t.Fatalf("duplicate plugin target = %v", err)
	}
}
