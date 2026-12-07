package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newInit() *cobra.Command {
	var name string
	var templates []string
	var list bool
	command := &cobra.Command{
		Use: "init", Short: "Copy example config and templates", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			examples, err := examplesDir()
			if err != nil {
				return err
			}
			if list {
				return listExamples(cmd.OutOrStdout(), examples, filepath.Dir(configPath()))
			}
			return copyExamples(examples, filepath.Dir(configPath()), name, templates)
		},
	}
	command.Flags().StringVar(&name, "config", "ansi16", "Example config name")
	command.Flags().StringSliceVar(&templates, "templates", nil, "Example template names, separated by commas")
	command.Flags().BoolVar(&list, "list", false, "List examples and compare installed copies")
	return command
}

func examplesDir() (string, error) {
	home := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(home) {
		home = filepath.Join(os.Getenv("HOME"), ".local", "share")
	}
	roots := []string{home}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	for _, dir := range filepath.SplitList(dirs) {
		if filepath.IsAbs(dir) {
			roots = append(roots, dir)
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find executable: %w", err)
	}
	roots = append(roots, filepath.Join(filepath.Dir(executable), "..", "share"))
	for _, root := range roots {
		dir := filepath.Join(root, "gowall", "examples")
		info, err := os.Stat(dir) //nolint:gosec // Local XDG paths intentionally select the installed examples.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", dir, err)
		}
		if info.IsDir() {
			return dir, nil
		}
	}
	return "", fmt.Errorf("no gowall examples found in XDG data directories or beside the executable")
}

type exampleCopy struct {
	path string
	data []byte
}

func copyExamples(examples, destination, name string, templates []string) error {
	names := append([]string{name}, templates...)
	copies := make([]exampleCopy, 0, len(names))
	seen := make(map[string]bool, len(names))
	for i, name := range names {
		if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
			return fmt.Errorf("invalid example name %q", name)
		}
		relative, target := filepath.Join("configs", name+".toml"), "config.toml"
		if i > 0 {
			relative = filepath.Join("templates", name+".tmpl")
			target = relative
		}
		path := filepath.Join(destination, target)
		if seen[path] {
			continue
		}
		seen[path] = true
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("already exists: %s", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s: %w", path, err)
		}
		source := filepath.Join(examples, relative)
		data, err := os.ReadFile(source) //nolint:gosec // The example name is checked above; its root is local.
		if err != nil {
			return fmt.Errorf("%s: %w", source, err)
		}
		if i == 0 && len(templates) > 0 {
			data = enableTemplates(data, templates)
		}
		if i == 0 {
			data = append([]byte(fromExample+name+"\n"), data...)
		}
		copies = append(copies, exampleCopy{path, data})
	}
	for _, copy := range copies {
		if err := os.MkdirAll(filepath.Dir(copy.path), 0o700); err != nil {
			return fmt.Errorf("%s: %w", copy.path, err)
		}
		file, err := os.OpenFile(copy.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("already exists: %s", copy.path)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", copy.path, err)
		}
		_, writeErr := file.Write(copy.data)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return fmt.Errorf("%s: %w", copy.path, err)
		}
	}
	return nil
}

func enableTemplates(data []byte, names []string) []byte {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = strconv.Quote(name)
	}
	enabled := "[" + strings.Join(quoted, ", ") + "]"
	empty := regexp.MustCompile(`^([\t ]*enabled[\t ]*=[\t ]*)\[[\t ]*\]([\t ]*(?:#.*)?)$`)
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if match := empty.FindStringSubmatch(line); match != nil {
			lines[i] = match[1] + enabled + match[2]
			return []byte(strings.Join(lines, "\n"))
		}
	}
	return append(data, []byte("\n[templates]\nenabled = "+enabled+"\n")...)
}

// fromExample starts the first line of a copied config.toml; init --list compares only that example.
const fromExample = "# from example "

// withoutEnabled drops the [templates] enabled line, which init --templates fills in.
func withoutEnabled(data []byte) string {
	var kept []string
	section := ""
	for line := range strings.SplitSeq(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			section = trimmed
		}
		if key, _, ok := strings.Cut(trimmed, "="); ok && strings.HasPrefix(section, "[templates]") && strings.TrimSpace(key) == "enabled" {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func listExamples(w io.Writer, examples, destination string) error {
	for _, group := range []struct{ dir, extension string }{{"configs", ".toml"}, {"templates", ".tmpl"}} {
		entries, err := os.ReadDir(filepath.Join(examples, group.dir))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), group.extension) {
				continue
			}
			relative := filepath.Join(group.dir, entry.Name())
			target := filepath.Join(destination, relative)
			if group.dir == "configs" {
				target = filepath.Join(destination, "config.toml")
			}
			status := ""
			installed, err := os.ReadFile(target) //nolint:gosec // The target is inside the user config folder.
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("%s: %w", target, err)
			}
			if err == nil {
				source, err := os.ReadFile(filepath.Join(examples, relative)) //nolint:gosec // The name comes from ReadDir of the examples folder.
				if err != nil {
					return err
				}
				status = " changed"
				if group.dir == "configs" {
					first, rest, _ := bytes.Cut(installed, []byte("\n"))
					switch {
					case string(first) != fromExample+strings.TrimSuffix(entry.Name(), group.extension):
						status = ""
					case withoutEnabled(source) == withoutEnabled(rest):
						status = " same"
					}
				} else if bytes.Equal(source, installed) {
					status = " same"
				}
			}
			if _, err := fmt.Fprintln(w, relative+status); err != nil {
				return err
			}
		}
	}
	return nil
}
