package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/internal/plugins"
)

type pluginTransport func(*http.Request) (*http.Response, error)

func (f pluginTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPluginLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, filepath.Join(dir, key))
	}
	configDir, cache, _ := config.Dirs(os.Getenv)
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "config.toml")
	initial, err := config.Load("../../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	initial.Appearance.Mode = "dark"
	if err := config.Save(path, initial); err != nil {
		t.Fatal(err)
	}
	commit := strings.Repeat("a", 40)
	body := "{{/* gowall\nname = 'a'\ntarget = '/ignored'\n*/}}\nold {{.mode}}\n"
	requests := 0
	client := &plugins.Client{API: "https://api.test", Raw: "https://raw.test", HTTP: &http.Client{Transport: pluginTransport(func(r *http.Request) (*http.Response, error) {
		requests++
		w := httptest.NewRecorder()
		switch {
		case r.URL.Host == "api.test":
			if _, err := fmt.Fprint(w, commit); err != nil {
				t.Error(err)
			}
		case strings.HasSuffix(r.URL.Path, ".toml"):
			if _, err := fmt.Fprint(w, "[process]\nseed = 5\n"); err != nil {
				t.Error(err)
			}
		default:
			if _, err := fmt.Fprint(w, body); err != nil {
				t.Error(err)
			}
		}
		return w.Result(), nil
	})}}
	previous := newPluginClient
	newPluginClient = func() *plugins.Client { return client }
	t.Cleanup(func() { newPluginClient = previous })
	check := func(want int, args ...string) string {
		t.Helper()
		code, out, errOut := run(args...)
		if code != want {
			t.Fatalf("%v = %d, %q, %q; want %d", args, code, out, errOut, want)
		}
		return out + errOut
	}
	link := "https://github.com/o/r/blob/main/a.tmpl"
	target := filepath.Join(dir, "output")
	check(0, "plugin", "add", link, "--target", target)
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal(err)
	}
	check(1, "plugin", "add", link)
	list := check(0, "plugin", "list")
	t.Logf("plugin list:\n%s", list)
	if !strings.Contains(list, "aaaaaaa") || !strings.Contains(list, "ok") || !strings.Contains(list, target) {
		t.Fatalf("list = %q", list)
	}
	lock, err := plugins.ReadLock(filepath.Join(configDir, "gowall.lock"))
	if err != nil {
		t.Fatal(err)
	}
	old := lock.Plugins["a"]
	if len(lock.Plugins) != 1 {
		t.Fatalf("lock = %+v", lock)
	}
	commit = strings.Repeat("b", 40)
	body = strings.Replace(body, "old", "new", 1)
	preview := check(0, "plugin", "update", "a")
	t.Logf("plugin update:\n%s", preview)
	if !strings.Contains(preview, "-old") || !strings.Contains(preview, "+new") || !strings.Contains(preview, "run with --yes to update") {
		t.Fatalf("update = %q", preview)
	}
	lock, err = plugins.ReadLock(filepath.Join(configDir, "gowall.lock"))
	if err != nil || lock.Plugins["a"] != old {
		t.Fatalf("preview changed lock: %+v, %v", lock, err)
	}
	check(0, "plugin", "update", "a", "--yes")
	lock, err = plugins.ReadLock(filepath.Join(configDir, "gowall.lock"))
	if err != nil || lock.Plugins["a"].Commit != commit {
		t.Fatalf("updated lock = %+v, %v", lock, err)
	}
	if out := check(0, "plugin", "update"); !strings.Contains(out, "up to date") {
		t.Fatalf("update = %q", out)
	}
	cachedPath := filepath.Join(cache, "plugins", commit, "a.tmpl")
	if err := os.Remove(cachedPath); err != nil {
		t.Fatal(err)
	}
	if out := check(0, "plugin", "list"); !strings.Contains(out, "missing") {
		t.Fatalf("list = %q", out)
	}
	check(0, "plugin", "fetch")
	if err := os.WriteFile(cachedPath, []byte("corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := check(0, "plugin", "list"); !strings.Contains(out, "mismatch") {
		t.Fatalf("list = %q", out)
	}
	check(0, "plugin", "fetch")
	newPluginClient = func() *plugins.Client { t.Fatal("offline apply created a client"); return nil }
	wallpaper := filepath.Join(dir, "forest.png")
	if err := writeWallpaper(wallpaper); err != nil {
		t.Fatal(err)
	}
	check(0, "apply", wallpaper)
	rendered, err := os.ReadFile(target)
	if err != nil || string(rendered) != "new dark\n" {
		t.Fatalf("apply = %q, %v", rendered, err)
	}
	check(0, "plugin", "remove", "a")
	f, err := config.Load(path)
	if err != nil || len(f.Plugins) != 0 {
		t.Fatalf("remove config = %+v, %v", f.Plugins, err)
	}
	lock, err = plugins.ReadLock(filepath.Join(configDir, "gowall.lock"))
	if err != nil || len(lock.Plugins) != 0 {
		t.Fatalf("remove lock = %+v, %v", lock, err)
	}
	if _, err := os.Stat(cachedPath); err != nil {
		t.Fatal(err)
	}
	if requests == 0 {
		t.Fatal("no HTTP requests")
	}
}

func TestPluginListMissingBase(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	configDir, _, _ := config.Dirs(os.Getenv)
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	source := "https://github.com/o/r/blob/main/base.toml"
	if err := config.Save(filepath.Join(configDir, "config.toml"), config.File{Extends: source}); err != nil {
		t.Fatal(err)
	}
	entry := plugins.Entry{Source: source, Commit: strings.Repeat("a", 40), SHA256: strings.Repeat("0", 64)}
	if err := plugins.WriteLock(filepath.Join(configDir, "gowall.lock"), plugins.Lock{Plugins: map[string]plugins.Entry{"base": entry}}); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run("plugin", "list")
	if code != 0 || !strings.Contains(out, "base") || !strings.Contains(out, "missing") {
		t.Fatalf("list without base cache = %d, %q, %q", code, out, errOut)
	}
}

func TestPluginLinkedConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, filepath.Join(dir, key))
	}
	configDir, _, _ := config.Dirs(os.Getenv)
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "config.toml")
	base := "https://github.com/o/r/blob/main/base.toml"
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, fmt.Sprintf("extends = %q\n[process]\nseed = 5\n", base))
	commit := strings.Repeat("a", 40)
	example, err := os.ReadFile("../../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	client := &plugins.Client{API: "https://api.test", Raw: "https://raw.test", HTTP: &http.Client{Transport: pluginTransport(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		body := "{{/* gowall\nname = 'a'\ntarget = '/ignored'\n*/}}\n{{.mode}}\n"
		switch {
		case r.URL.Host == "api.test":
			body = commit
		case strings.HasSuffix(r.URL.Path, ".toml"):
			body = string(example)
		}
		if _, err := fmt.Fprint(w, body); err != nil {
			t.Error(err)
		}
		return w.Result(), nil
	})}}
	previous := newPluginClient
	newPluginClient = func() *plugins.Client { return client }
	t.Cleanup(func() { newPluginClient = previous })
	check := func(args ...string) string {
		t.Helper()
		code, out, errOut := run(args...)
		if code != 0 {
			t.Fatalf("%v = %d, %q, %q", args, code, out, errOut)
		}
		return out
	}
	// The config already extends the link that add pins.
	check("plugin", "add", base)
	if out := check("config", "check"); !strings.Contains(out, "seed = 5") {
		t.Fatalf("config check = %q", out)
	}
	check("template", "list")

	// Add and remove edit only the root, so they do not copy base settings into it.
	write(filepath.Join(configDir, "local.toml"), "[process]\nseed = 77\n")
	write(path, "extends = 'local.toml'\n")
	check("plugin", "add", "https://github.com/o/r/blob/main/a.tmpl", "--target", filepath.Join(dir, "out"))
	check("plugin", "remove", "a")
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "seed") || strings.Contains(string(data), "plugins.a") || !strings.Contains(string(data), "local.toml") {
		t.Fatalf("root after add and remove = %q, %v", data, err)
	}
}
