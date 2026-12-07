package appearance

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		want    Scheme
		wantErr bool
	}{
		{name: "no preference", value: uint32(0), want: NoPreference},
		{name: "dark", value: uint32(1), want: Dark},
		{name: "light", value: uint32(2), want: Light},
		{name: "nested", value: dbus.MakeVariant(uint32(2)), want: Light},
		{name: "wrong type", value: "dark", wantErr: true},
		{name: "unknown value", value: uint32(7), wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parse(dbus.MakeVariant(tc.value))
			if (err != nil) != tc.wantErr {
				t.Fatalf("parse(%v) error = %v, want error %v", tc.value, err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("parse(%v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}
