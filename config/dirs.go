package config

import "path/filepath"

// Dirs resolves XDG directories without reading the process environment itself.
func Dirs(getenv func(string) string) (config, cache, state string) {
	home := getenv("HOME")
	resolve := func(key, fallback string) string {
		base := getenv(key)
		if !filepath.IsAbs(base) {
			base = filepath.Join(home, fallback)
		}
		return filepath.Join(base, "gowall")
	}
	return resolve("XDG_CONFIG_HOME", ".config"), resolve("XDG_CACHE_HOME", ".cache"), resolve("XDG_STATE_HOME", ".local/state")
}
