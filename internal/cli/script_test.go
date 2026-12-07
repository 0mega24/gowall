package cli

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"gowall": func() { os.Exit(Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr)) },
	})
}

func TestScripts(t *testing.T) {
	examples, err := filepath.Abs("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	testscript.Run(t, testscript.Params{
		Dir: "testdata/script",
		Cmds: map[string]func(*testscript.TestScript, bool, []string){
			"status": func(ts *testscript.TestScript, neg bool, args []string) {
				if neg || len(args) < 2 {
					ts.Fatalf("usage: status <exit code> <command> [args...]")
				}
				want, err := strconv.Atoi(args[0])
				if err != nil {
					ts.Fatalf("exit code: %v", err)
				}
				err = ts.Exec(args[1], args[2:]...)
				code := 0
				if err != nil {
					var exit *exec.ExitError
					if !errors.As(err, &exit) {
						ts.Fatalf("exec: %v", err)
					}
					code = exit.ExitCode()
				}
				if code != want {
					ts.Fatalf("exit code = %d, want %d", code, want)
				}
			},
		},
		Setup: func(e *testscript.Env) error {
			e.Setenv("HOME", filepath.Join(e.WorkDir, "home"))
			e.Setenv("XDG_CONFIG_HOME", filepath.Join(e.WorkDir, "config"))
			e.Setenv("XDG_CACHE_HOME", filepath.Join(e.WorkDir, "cache"))
			e.Setenv("XDG_STATE_HOME", filepath.Join(e.WorkDir, "state"))
			e.Setenv("XDG_DATA_HOME", filepath.Join(e.WorkDir, "data"))
			e.Setenv("XDG_DATA_DIRS", filepath.Join(e.WorkDir, "system"))
			e.Setenv("EXAMPLES", examples)
			wallpaper := filepath.Join(e.WorkDir, "forest.png")
			if err := writeWallpaper(wallpaper); err != nil {
				return err
			}
			e.Setenv("WALLPAPER", wallpaper)
			return nil
		},
	})
}

// writeWallpaper writes a small striped PNG, so the test needs no files outside the package
// (the Nix build copies only the Go sources).
func writeWallpaper(path string) error {
	stripes := []color.NRGBA{
		{0x2d, 0x5a, 0x2e, 255},
		{0x6e, 0x4e, 0x2e, 255},
		{0x1f, 0x6f, 0x8b, 255},
		{0xdf, 0x6d, 0x35, 255},
		{0x9c, 0x39, 0x34, 255},
		{0xc9, 0xee, 0xf0, 255},
		{0x26, 0x10, 0x24, 255},
		{0xb8, 0x86, 0x2e, 255},
	}
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			img.SetNRGBA(x, y, stripes[x*len(stripes)/64])
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, img), f.Close())
}
