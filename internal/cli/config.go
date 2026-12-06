package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/0mega24/gowall/v3/config"
)

func configPath() string {
	dir, _, _ := config.Dirs(os.Getenv)
	return filepath.Join(dir, "config.toml")
}

func newConfig() *cobra.Command {
	command := &cobra.Command{Use: "config", Short: "Inspect the gowall config"}
	command.AddCommand(&cobra.Command{
		Use: "path", Short: "Print the config file path", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), configPath())
			return err
		},
	}, &cobra.Command{
		Use: "check", Short: "Validate and print the effective config", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := configPath()
			f, err := config.Load(path)
			if err != nil {
				// A missing base in an existing config is an inheritance error, not an init request.
				if errors.Is(err, os.ErrNotExist) {
					if _, statErr := os.Stat(path); errors.Is(statErr, os.ErrNotExist) {
						return fmt.Errorf("no config at %s; run gowall init", path)
					}
				}
				return err
			}
			if _, err := f.Recipe(); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			f.Extends = ""
			return config.Encode(cmd.OutOrStdout(), f)
		},
	})
	return command
}
