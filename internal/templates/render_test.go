package templates

import (
	"strings"
	"testing"

	"github.com/0mega24/gowall/v3/theme"
)

func fixedTheme() theme.Theme {
	var s theme.Sets
	s.Background = theme.Color{R: 16, G: 32, B: 48}
	s.Foreground = theme.Color{R: 224, G: 232, B: 240}
	for i := range s.ANSI {
		s.ANSI[i] = theme.Color{R: uint8(i * 16), G: uint8(i*16 + 1), B: uint8(i*16 + 2)}
	}
	for i := range s.Tones {
		s.Tones[i] = theme.Color{R: uint8(i * 32), G: uint8(i * 32), B: uint8(i * 32)}
	}
	s.Colors = map[string]theme.Color{"selection": {R: 1, G: 2, B: 3}}
	return theme.Theme{Dark: s, Light: theme.Sets{Background: theme.Color{R: 255, G: 255, B: 255}}, Kept: []theme.Candidate{{Color: theme.Color{R: 1}, Share: .2}, {Color: theme.Color{G: 2}, Share: .8}}}
}

func TestDataRender(t *testing.T) {
	th := fixedTheme()
	data := Data(th, theme.Dark, "/wallpapers/forest.png")
	tpl, err := Parse("test.tmpl", []byte("{{/* gowall\nname='test'\nrequires=['ansi','special','tones','candidates','colors.selection']\n*/}}\n"+`{{.mode}} {{.image}} {{.bg.hex}} {{.fg.hex_raw}} {{.bg.rgb}} {{.bg.r}} {{.bg.g}} {{.bg.b}} {{.ansi.bright_white.hex}} {{len .ansi.list}} {{len .tones}} {{.colors.selection.hex}} {{range .candidates}}{{.hex}}:{{.share}} {{end}}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpl.Render(data)
	want := "dark forest.png #102030 e0e8f0 16, 32, 48 16 32 48 #f0f1f2 16 8 #010203 #000200:0.8 #010000:0.2 "
	if err != nil || string(got) != want {
		t.Fatalf("Render = %q, %v; want %q", got, err, want)
	}
	light := Data(fixedTheme(), theme.Light, "x")
	if light["bg"].(map[string]any)["hex"] != "#ffffff" {
		t.Fatalf("light data = %v", light)
	}
	if th.Kept[0].Share != .2 {
		t.Fatal("Data changed source candidates")
	}
}

func TestRenderErrors(t *testing.T) {
	for _, tc := range []struct{ name, header, body, want string }{
		{"missing ansi", "requires=['ansi']", "ok", "ansi"},
		{"missing special", "requires=['special']", "ok", "special"},
		{"missing foreground", "requires=['special']", "ok", "special"},
		{"missing tones", "requires=['tones']", "ok", "tones"},
		{"missing candidates", "requires=['candidates']", "ok", "candidates"},
		{"missing extra", "requires=['colors.absent']", "ok", "colors.absent"},
		{"missing key", "", "{{.absent.hex}}", "absent"},
		{"syntax", "", "{{", "unclosed"},
		{"no env", "", "{{env `HOME`}}", "env"},
		{"no file", "", "{{readFile `x`}}", "readFile"},
		{"no exec", "", "{{exec `sh`}}", "exec"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tpl, err := Parse("test.tmpl", []byte("{{/* gowall\nname='test'\n"+tc.header+"\n*/}}\n"+tc.body))
			if err != nil {
				t.Fatal(err)
			}
			data := map[string]any{}
			if tc.name == "missing foreground" {
				data["bg"] = map[string]any{"hex": "#000000"}
			}
			_, err = tpl.Render(data)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Render error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestAlpha(t *testing.T) {
	for _, tc := range []struct{ alpha, want string }{{"0", "#10203000"}, {"0.5", "#10203080"}, {"1", "#102030ff"}, {"-0.1", "error"}, {"1.1", "error"}} {
		t.Run(tc.alpha, func(t *testing.T) {
			tpl, err := Parse("test.tmpl", []byte("{{/* gowall\nname='test'\n*/}}\n{{alpha .bg "+tc.alpha+"}}"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := tpl.Render(Data(fixedTheme(), theme.Dark, "x"))
			if tc.want == "error" {
				if err == nil {
					t.Fatal("accepted out of range alpha")
				}
				return
			}
			if err != nil || string(got) != tc.want {
				t.Fatalf("alpha = %q, %v; want %s", got, err, tc.want)
			}
		})
	}
}
