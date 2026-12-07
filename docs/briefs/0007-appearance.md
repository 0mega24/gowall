# 0007: desktop colour scheme from the XDG portal (bd gowall-t5j.7)

## Goal
`internal/appearance` reads the desktop's light/dark preference from the XDG desktop portal, so
`[appearance] mode = "auto"` can follow the desktop. It never fails an apply: without a session
bus or portal, the caller falls back to dark.

## Files to read
- `docs/DESIGN.md` ("Structure": appearance must not fail an apply without a session bus).
- `.golangci.yml` (depguard layer rules), `internal/layout_test.go`.
- godbus v5 in the module cache (`github.com/godbus/dbus/v5`, already in go.mod).

## Constraints
- `type Scheme int` with `NoPreference`, `Dark`, `Light` (the portal values 0, 1, 2).
- `Read(ctx context.Context) (Scheme, error)`: connect to the session bus
  (`dbus.ConnectSessionBus(dbus.WithContext(ctx))`), call
  `org.freedesktop.portal.Settings.ReadOne("org.freedesktop.appearance", "color-scheme")` on
  `org.freedesktop.portal.Desktop` at `/org/freedesktop/portal/desktop`. If ReadOne is unknown
  (old portals), call `Read` with the same arguments; its value is a variant inside a variant.
  Close the connection before returning. The caller sets the deadline; do not add a timeout here.
- One unexported `parse(v dbus.Variant) (Scheme, error)` for both reply shapes. Values other than
  0, 1, 2 are an error.
- No engine or cli changes: the orchestrator wires it into `engine.ResolveMode` after M4b.
- No new dependencies beyond godbus.

## Tests (red first)
- `parse`: uint32 0/1/2, a nested variant, a wrong type, value 7.
- Integration: start a private `dbus-daemon --session --nofork --print-address` on a temp socket,
  export a fake portal object that answers ReadOne (and one variant that answers only Read), point
  `DBUS_SESSION_BUS_ADDRESS` at it with `t.Setenv`, and check `Read`. Skip with a clear message
  when `dbus-daemon` is not on PATH. Kill the daemon in `t.Cleanup`.
- No bus (`DBUS_SESSION_BUS_ADDRESS=unix:path=/nonexistent`): `Read` returns an error quickly.

## Done when
`go test ./internal/appearance/...` and `go vet ./...` pass. Do not commit. Final message: files,
red and green output, whether the integration test ran or skipped.
