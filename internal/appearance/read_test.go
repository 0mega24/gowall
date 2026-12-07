package appearance

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func TestReadOne(t *testing.T) {
	startPortal(t, map[string]any{
		"ReadOne": func(namespace, key string) (dbus.Variant, *dbus.Error) {
			if namespace != "org.freedesktop.appearance" || key != "color-scheme" {
				return dbus.Variant{}, dbus.NewError("org.freedesktop.portal.Error.NotFound", nil)
			}
			return dbus.MakeVariant(uint32(1)), nil
		},
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	got, err := Read(ctx)
	if err != nil || got != Dark {
		t.Fatalf("Read() = %v, %v, want Dark, nil", got, err)
	}
}

func TestReadLegacy(t *testing.T) {
	startPortal(t, map[string]any{
		"Read": func(namespace, key string) (dbus.Variant, *dbus.Error) {
			if namespace != "org.freedesktop.appearance" || key != "color-scheme" {
				return dbus.Variant{}, dbus.NewError("org.freedesktop.portal.Error.NotFound", nil)
			}
			return dbus.MakeVariant(dbus.MakeVariant(uint32(2))), nil
		},
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	got, err := Read(ctx)
	if err != nil || got != Light {
		t.Fatalf("Read() with legacy portal = %v, %v, want Light, nil", got, err)
	}
}

func TestReadNoBus(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent")
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	start := time.Now()
	_, err := Read(ctx)
	if err == nil {
		t.Fatal("Read() without a bus succeeded, want error")
	}
	if elapsed := time.Since(start); elapsed >= time.Second {
		t.Errorf("Read() without a bus took %v, want less than 1s", elapsed)
	}
}

func startPortal(t *testing.T, methods map[string]any) {
	t.Helper()
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("private portal integration requires dbus-daemon on PATH")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, daemon, "--session", "--nofork", "--print-address",
		"--address=unix:path="+filepath.Join(t.TempDir(), "bus"))
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Errorf("kill private bus: %v", err)
		}
		var exitErr *exec.ExitError
		if err := cmd.Wait(); err != nil && !errors.As(err, &exitErr) {
			t.Errorf("wait for private bus: %v", err)
		}
	})
	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() {
		t.Fatalf("read private bus address: %v", scanner.Err())
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", scanner.Text())
	conn, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close fake portal: %v", err)
		}
	})
	if err := conn.ExportMethodTable(methods, "/org/freedesktop/portal/desktop", "org.freedesktop.portal.Settings"); err != nil {
		t.Fatal(err)
	}
	reply, err := conn.RequestName("org.freedesktop.portal.Desktop", dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("claim portal name = %v, %v, want primary owner", reply, err)
	}
}
