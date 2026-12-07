package tui

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/aymanbagabas/go-udiff"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/theme"
)

// tplView is one template as the shown variant renders it. disk is the file at the target now.
type tplView struct {
	name, source, path, target, include string
	rendered, text, disk                string
	err                                 error
}

// loadTemplates renders each template on its own through engine.Plan, so the tab shows what
// apply would write.
func loadTemplates(m Model) []tplView {
	list, err := m.engine.TemplatesOf(m.File)
	if err != nil {
		return []tplView{{name: "templates", err: err}}
	}
	res := m.result()
	var views []tplView
	for _, t := range list {
		v := tplView{name: t.Name, source: "mine", path: t.Path, target: t.Target, include: t.Include}
		if _, err := os.Stat(filepath.Join(m.Examples, "templates", t.Name+".tmpl")); m.Examples != "" && err == nil {
			v.source = "example"
		}
		data, err := os.ReadFile(t.Path)
		v.text, v.err = string(data), err
		res.File.Templates.Enabled, res.File.Plugins = []string{t.Name}, nil
		views = append(views, render(m, res, v))
	}
	for _, name := range slices.Sorted(maps.Keys(m.File.Plugins)) {
		p := m.File.Plugins[name]
		p.Enabled = true
		v := tplView{name: name, source: "plugin", path: p.Source, target: p.Target}
		res.File.Templates.Enabled, res.File.Plugins = nil, map[string]config.Plugin{name: p}
		views = append(views, render(m, res, v))
	}
	return views
}

func render(m Model, res engine.Result, v tplView) tplView {
	if v.err != nil {
		return v
	}
	writes, err := m.engine.Plan(res, m.mode)
	if err != nil {
		v.err = err
		return v
	}
	v.rendered, v.target = string(writes[0].Data), writes[0].Target
	data, err := os.ReadFile(v.target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		v.err = err
	}
	v.disk = string(data)
	return v
}

func (m Model) enabled(v tplView) bool {
	if v.source == "plugin" {
		return m.File.Plugins[v.name].Enabled
	}
	return slices.Contains(m.File.Templates.Enabled, v.name)
}

func (m *Model) templateKey(k string) {
	switch {
	case k == "v":
		m.view = (m.view + 1) % 3
	case k == "space" && m.templateRow < len(m.templates):
		v := m.templates[m.templateRow]
		if v.source == "plugin" {
			m.File.Plugins = maps.Clone(m.File.Plugins)
			p := m.File.Plugins[v.name]
			p.Enabled = !p.Enabled
			m.File.Plugins[v.name] = p
		} else if i := slices.Index(m.File.Templates.Enabled, v.name); i >= 0 {
			m.File.Templates.Enabled = slices.Delete(slices.Clone(m.File.Templates.Enabled), i, i+1)
		} else {
			m.File.Templates.Enabled = append(slices.Clone(m.File.Templates.Enabled), v.name)
		}
		m.dirty = true
	}
}

// home shortens a path under the home folder to ~/…
func home(path string) string {
	if dir, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(path, dir+string(filepath.Separator)); ok {
			return "~/" + rest
		}
	}
	return path
}

var hexColor = regexp.MustCompile(`#[0-9a-fA-F]{6}\b`)

// line shows one file line in colour c, with a swatch for its first hex colour.
func (m Model) line(s, c string) string {
	s = strings.ReplaceAll(s, "\t", "    ")
	out := m.paint(s, c, "", false)
	if found, err := theme.ParseColor(strings.ToLower(hexColor.FindString(s))); err == nil {
		out += " " + m.swatch(found)
	}
	return out
}

func renderTemplates(m Model) []string {
	var left []string
	count := 0
	for i, v := range m.templates {
		box := "[ ] "
		if m.enabled(v) {
			box = "[x] "
			count++
		}
		name := fmt.Sprintf("%s%-10s", box, v.name)
		if i == m.templateRow {
			left = append(left, m.paint(name, foreground, selection, true)+m.muted(" "+v.source))
		} else {
			left = append(left, m.text(name)+m.muted(" "+v.source))
		}
	}
	left = append(left, "", m.muted(fmt.Sprintf(" %d enabled", count)), m.muted(" all are files in"), m.muted(" templates/ or the"), m.muted(" plugin cache;"), m.muted(" delete one to drop it"))
	if m.templateRow >= len(m.templates) {
		return two(left, 24, []string{m.muted("no templates; gowall init --templates copies examples")}, 54, m)
	}
	v := m.templates[m.templateRow]
	path := v.path
	if rel, err := filepath.Rel(filepath.Dir(m.engine.ConfigPath()), path); err == nil && v.source != "plugin" {
		path = rel
	}
	right := []string{m.bold(v.name) + m.muted("  "+path), m.muted("target  ") + m.text(home(v.target))}
	if v.source == "plugin" {
		right = append(right, m.muted("update  ")+m.text("gowall plugin update"))
	} else {
		right = append(right, m.muted("include ")+m.text(v.include))
	}
	views := []string{"rendered", "source", "diff vs file on disk"}
	right = append(right, "", m.muted("── "+views[m.view]+" ──"))
	if v.err != nil {
		return two(left, 24, append(right, m.paint(v.err.Error(), yellow, "", false)), 54, m)
	}
	var lines []string
	switch m.view {
	case 0:
		for s := range strings.SplitSeq(v.rendered, "\n") {
			lines = append(lines, m.line(s, foreground))
		}
	case 1:
		if v.source == "plugin" {
			lines = append(lines, m.muted("the source is in the plugin cache"))
		}
		for s := range strings.SplitSeq(v.text, "\n") {
			lines = append(lines, m.text(strings.ReplaceAll(s, "\t", "    ")))
		}
	case 2:
		diff := udiff.Unified("disk", "rendered", v.disk, v.rendered)
		if diff == "" {
			lines = append(lines, m.muted("same as the file on disk"))
		}
		for i, s := range strings.Split(strings.TrimSuffix(diff, "\n"), "\n") {
			c := dim
			switch {
			case i < 2: // the --- and +++ file names
				continue
			case strings.HasPrefix(s, "-"):
				c = red
			case strings.HasPrefix(s, "+"):
				c = green
			}
			lines = append(lines, m.line(s, c))
		}
	}
	return two(left, 24, append(right, lines...), 54, m)
}
