// Package appearance reads the desktop colour preference from the XDG portal.
package appearance

import (
	"context"
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"
)

type Scheme int

const (
	NoPreference Scheme = iota
	Dark
	Light
)

func Read(ctx context.Context) (scheme Scheme, err error) {
	conn, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return NoPreference, fmt.Errorf("connect to session bus: %w", err)
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close session bus: %w", closeErr)
		}
	}()
	portal := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	call := portal.CallWithContext(ctx, "org.freedesktop.portal.Settings.ReadOne", 0,
		"org.freedesktop.appearance", "color-scheme")
	var busErr dbus.Error
	if errors.As(call.Err, &busErr) && busErr.Name == "org.freedesktop.DBus.Error.UnknownMethod" {
		call = portal.CallWithContext(ctx, "org.freedesktop.portal.Settings.Read", 0,
			"org.freedesktop.appearance", "color-scheme")
	}
	var value dbus.Variant
	if err := call.Store(&value); err != nil {
		return NoPreference, fmt.Errorf("read portal color-scheme: %w", err)
	}
	return parse(value)
}

func parse(v dbus.Variant) (Scheme, error) {
	for {
		nested, ok := v.Value().(dbus.Variant)
		if !ok {
			break
		}
		v = nested
	}
	value, ok := v.Value().(uint32)
	if !ok {
		return NoPreference, fmt.Errorf("portal color-scheme: expected uint32, got %T", v.Value())
	}
	if value > uint32(Light) {
		return NoPreference, fmt.Errorf("portal color-scheme: unknown value %d", value)
	}
	return Scheme(value), nil
}
