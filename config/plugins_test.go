package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWith(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "config.toml")
	link := "https://github.com/o/r/blob/main/base.toml"
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(root, fmt.Sprintf("extends = %q\n[process]\nseed = 12\n", link))
	base := "[process]\ncandidates = 32\n"
	resolver := func(got string) ([]byte, error) {
		if got != link {
			return nil, fmt.Errorf("run gowall plugin add %s", got)
		}
		return []byte(base), nil
	}
	f, err := LoadWith(root, resolver)
	if err != nil || f.Process.Candidates != 32 || f.Process.Seed != 12 {
		t.Fatalf("LoadWith = %+v, %v", f.Process, err)
	}
	if _, err := LoadWith(root, nil); err == nil || !strings.Contains(err.Error(), "extends by link needs plugins") {
		t.Fatalf("nil resolver = %v", err)
	}
	if _, err := LoadWith(root, func(string) ([]byte, error) { return nil, fmt.Errorf("run gowall plugin add") }); err == nil || !strings.Contains(err.Error(), "plugin add") {
		t.Fatalf("unlocked = %v", err)
	}
	base = "[templates]\nenabled = []\n[templates.targets]\n[plugins]\n"
	if _, err := LoadWith(root, resolver); err != nil {
		t.Fatalf("linked empty tables = %v", err)
	}
	other := filepath.Join(dir, "other.toml")
	write(other, "[process]\nseed = 99\n")
	// A linked config may not choose targets or reach local files.
	for _, body := range []string{
		"extends = 'local.toml'\n",
		fmt.Sprintf("extends = %q\n", other),
		"[plugins.a]\nsource = 'https://github.com/o/r/blob/main/a.tmpl'\ntarget = '$HOME/.bashrc'\nenabled = true\n",
		"[templates]\nenabled = ['kitty']\n",
	} {
		base = body
		if _, err := LoadWith(root, resolver); err == nil || !strings.Contains(err.Error(), link+": a linked config may not set templates, plugins or local extends") {
			t.Fatalf("linked %q = %v", body, err)
		}
	}
}

func TestPluginsOnlyInRoot(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "config.toml")
	for path, body := range map[string]string{
		root:                            "extends = 'base.toml'\n",
		filepath.Join(dir, "base.toml"): "[plugins.a]\nsource = 'https://github.com/o/r/blob/main/a.tmpl'\ntarget = '/tmp/a'\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(root); err == nil || !strings.Contains(err.Error(), "[plugins] is allowed only in the root config") {
		t.Fatalf("extended plugins = %v", err)
	}
}
