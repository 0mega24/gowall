package tui

import "github.com/0mega24/gowall/v3/theme"

func renderPreview(m Model) []string {
	pane := func(mode theme.Mode) []string {
		v := m.Theme.Dark
		if mode == theme.Light {
			v = m.Theme.Light
		}
		a, bg, fg := v.ANSI, v.Background.Hex(), v.Foreground.Hex()
		text := func(s string, c theme.Color) string { return m.paint(s, c.Hex(), bg, false) }
		normal := func(s string) string { return m.paint(s, fg, bg, false) }
		// Light black is dark, so its sample text takes the light background.
		sample := fg
		if mode == theme.Light {
			sample = bg
		}
		heading := m.bold(" " + string(mode))
		if mode == m.mode {
			heading += m.muted(" · shown; apply uses auto")
		}
		rows := []string{
			heading,
			text(" ~/src/gowall", a[2]) + normal(" on ") + text("main", a[5]) + text(" *", a[3]),
			text(" ❯ ", a[4]) + normal("ls -la"),
			normal(" drwxr-xr-x  ") + text("theme/", a[4]),
			normal(" -rwxr-xr-x  ") + text("gowall", a[2]),
			normal(" lrwxrwxrwx  ") + text("latest -> v2", a[6]),
			text(" # comments are bright black", a[8]),
			text(" error: ", a[1]) + normal("build failed"),
			text(" warning: ", a[3]) + normal("check this"),
			normal(" bright ") + text("red ", a[9]) + text("green ", a[10]) + text("blue", a[12]),
			normal(" ") + m.paint(" selection ", bg, a[4].Hex(), false) + normal(" ") + m.paint(" black bg ", sample, a[0].Hex(), false),
			normal(" $ git diff") + text(" +2", a[2]) + text(" -1", a[1]),
			"", m.muted(" normal ") + m.swatches(a[:8]), m.muted(" bright ") + m.swatches(a[8:]), m.muted(" tones  ") + m.swatches(v.Tones[:]),
		}
		for i := 1; i <= 11; i++ {
			rows[i] = m.paint(fit(rows[i], 39), fg, bg, false)
		}
		return rows
	}
	return two(pane(theme.Dark), 39, pane(theme.Light), 39, m)
}
