package cli

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/aymanbagabas/go-udiff"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/internal/plugins"
)

// Tests replace the factory; offline commands never call it.
var newPluginClient = plugins.NewClient

func pluginPaths() (lockPath, cache string) {
	dir, cache, _ := config.Dirs(os.Getenv)
	return filepath.Join(dir, "gowall.lock"), cache
}

// loadConfig resolves linked bases through the lock and the verified cache.
func loadConfig() (config.File, error) {
	lockPath, cache := pluginPaths()
	lock, err := plugins.ReadLock(lockPath)
	if err != nil {
		return config.File{}, err
	}
	return config.LoadWith(configPath(), plugins.ResolveLink(lock, cache))
}

// rootPlugins reads the [plugins] table of the root config without its bases. Only the root
// may hold plugins, and its bases may not be cached yet.
func rootPlugins() (map[string]config.Plugin, error) {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil, err
	}
	var f config.File
	if err := toml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", configPath(), err)
	}
	return f.Plugins, nil
}

func newPlugin() *cobra.Command {
	cmd := &cobra.Command{Use: "plugin", Short: "Manage pinned GitHub templates and configs", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
	cmd.AddCommand(newPluginAdd(), newPluginList(), newPluginUpdate(), newPluginFetch(), newPluginRemove())
	return cmd
}

func newPluginAdd() *cobra.Command {
	var name, target string
	cmd := &cobra.Command{Use: "add <link>", Short: "Pin and cache a GitHub file", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		link := args[0]
		source, err := plugins.ParseLink(link)
		if err != nil {
			return err
		}
		if name == "" {
			name = strings.Split(filepath.Base(source.Path), ".")[0]
		}
		if !plugins.ValidName(name) {
			return fmt.Errorf("invalid plugin name %q; use lowercase letters, digits and hyphens", name)
		}
		lockPath, cache := pluginPaths()
		lock, err := plugins.ReadLock(lockPath)
		if err != nil {
			return err
		}
		rooted, err := rootPlugins()
		if err != nil {
			return err
		}
		if _, ok := lock.Plugins[name]; ok {
			return fmt.Errorf("plugin %s already exists", name)
		}
		if _, ok := rooted[name]; ok {
			return fmt.Errorf("plugin %s already exists", name)
		}
		client := newPluginClient()
		commit, err := client.Resolve(cmd.Context(), source)
		if err != nil {
			return err
		}
		body, err := client.Fetch(cmd.Context(), source, commit)
		if err != nil {
			return err
		}
		entry := plugins.Entry{Source: link, Commit: commit, SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
		if err := plugins.Store(cache, entry, body); err != nil {
			return err
		}
		lock.Plugins[name] = entry
		if err := plugins.WriteLock(lockPath, lock); err != nil {
			return err
		}
		if filepath.Ext(source.Path) == ".toml" {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "cached %s; set extends = %q in the config\n", name, link)
			return err
		}
		if err := config.EditPlugins(configPath(), func(p map[string]config.Plugin) {
			p[name] = config.Plugin{Source: link, Target: target, Enabled: true}
		}); err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "added %s %s\n", name, commit[:7])
		return err
	}}
	cmd.Flags().StringVar(&name, "name", "", "Plugin name")
	cmd.Flags().StringVar(&target, "target", "", "Output path in your config")
	return cmd
}

func newPluginList() *cobra.Command {
	return &cobra.Command{Use: "list", Short: "List locked plugins and cache status", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		lockPath, cache := pluginPaths()
		lock, err := plugins.ReadLock(lockPath)
		if err != nil {
			return err
		}
		if len(lock.Plugins) == 0 {
			return nil
		}
		rooted, err := rootPlugins()
		if err != nil {
			return err
		}

		table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
		for _, name := range slices.Sorted(maps.Keys(lock.Plugins)) {
			entry := lock.Plugins[name]
			status := "ok"
			if _, err := plugins.Cached(cache, entry); err != nil {
				status = "mismatch"
				if errors.Is(err, os.ErrNotExist) {
					status = "missing"
				} else if !errors.Is(err, plugins.ErrMismatch) {
					return err
				}
			}
			enabled := "no"
			if rooted[name].Enabled {
				enabled = "yes"
			}
			if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", name, entry.Commit[:7], rooted[name].Target, enabled, status); err != nil {
				return err
			}
		}
		return table.Flush()
	}}
}

func newPluginUpdate() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{Use: "update [name]", Short: "Preview or accept upstream changes", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		lockPath, cache := pluginPaths()
		lock, err := plugins.ReadLock(lockPath)
		if err != nil {
			return err
		}
		names := slices.Sorted(maps.Keys(lock.Plugins))
		if len(args) > 0 {
			if _, ok := lock.Plugins[args[0]]; !ok {
				return fmt.Errorf("unknown plugin %s", args[0])
			}
			names = args
		}
		client := newPluginClient()
		type update struct {
			name  string
			entry plugins.Entry
			body  []byte
		}
		updates := make([]update, 0, len(names))
		for _, name := range names {
			entry := lock.Plugins[name]
			source, err := plugins.ParseLink(entry.Source)
			if err != nil {
				return err
			}
			commit, err := client.Resolve(cmd.Context(), source)
			if err != nil {
				return err
			}
			if commit == entry.Commit {
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: up to date\n", name); err != nil {
					return err
				}
				continue
			}
			old, err := plugins.Cached(cache, entry)
			if err != nil {
				return err
			}
			body, err := client.Fetch(cmd.Context(), source, commit)
			if err != nil {
				return err
			}
			diff := udiff.Unified(name+"@"+entry.Commit[:7], name+"@"+commit[:7], string(old), string(body))
			if _, err := fmt.Fprint(cmd.OutOrStdout(), diff); err != nil {
				return err
			}
			entry.Commit, entry.SHA256 = commit, fmt.Sprintf("%x", sha256.Sum256(body))
			updates = append(updates, update{name, entry, body})
		}
		if len(updates) == 0 {
			return nil
		}
		if !yes {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "run with --yes to update")
			return err
		}
		for _, u := range updates {
			if err := plugins.Store(cache, u.entry, u.body); err != nil {
				return err
			}
			lock.Plugins[u.name] = u.entry
		}
		return plugins.WriteLock(lockPath, lock)
	}}
	cmd.Flags().BoolVar(&yes, "yes", false, "Accept the changes and move the lock")
	return cmd
}

func newPluginFetch() *cobra.Command {
	return &cobra.Command{Use: "fetch", Short: "Rebuild the cache at locked commits", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		lockPath, cache := pluginPaths()
		lock, err := plugins.ReadLock(lockPath)
		if err != nil {
			return err
		}
		client := newPluginClient()
		for _, name := range slices.Sorted(maps.Keys(lock.Plugins)) {
			entry := lock.Plugins[name]
			source, err := plugins.ParseLink(entry.Source)
			if err != nil {
				return err
			}
			body, err := client.Fetch(cmd.Context(), source, entry.Commit)
			if err != nil {
				return err
			}
			if err := plugins.Store(cache, entry, body); err != nil {
				return err
			}
		}
		return nil
	}}
}

func newPluginRemove() *cobra.Command {
	return &cobra.Command{Use: "remove <name>", Short: "Remove a plugin and keep its cached data", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		lockPath, _ := pluginPaths()
		lock, err := plugins.ReadLock(lockPath)
		if err != nil {
			return err
		}
		name := args[0]
		if _, ok := lock.Plugins[name]; !ok {
			return fmt.Errorf("unknown plugin %s", name)
		}
		if err := config.EditPlugins(configPath(), func(p map[string]config.Plugin) { delete(p, name) }); err != nil {
			return err
		}
		delete(lock.Plugins, name)
		return plugins.WriteLock(lockPath, lock)
	}}
}
