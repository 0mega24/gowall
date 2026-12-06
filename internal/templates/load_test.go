package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write := func(dir, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name+".tmpl"), []byte("{{/* gowall\nname = '"+name+"'\n*/}}\nbody"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(a, "z")
	write(a, "a")
	write(b, "b")
	if err := os.WriteFile(filepath.Join(a, "ignored.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Name != "a" || got[1].Name != "z" || got[2].Name != "b" {
		t.Fatalf("Load = %+v", got)
	}
	write(b, "a")
	_, err = Load(a, b)
	if err == nil || !strings.Contains(err.Error(), filepath.Join(a, "a.tmpl")) || !strings.Contains(err.Error(), filepath.Join(b, "a.tmpl")) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := Load(filepath.Join(a, "absent")); err == nil {
		t.Fatal("Load accepted absent directory")
	}
}
