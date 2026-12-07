package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/internal/tui"
)

func newTUI() *cobra.Command {
	return &cobra.Command{
		Use: "tui [image]", Short: "Open the colour workshop", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := ""
			if len(args) == 1 {
				path = args[0]
			} else {
				_, _, state := config.Dirs(os.Getenv)
				data, err := os.ReadFile(filepath.Join(state, "last-image")) //nolint:gosec // Our own state file under XDG_STATE_HOME.
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					return err
				}
				path = strings.TrimSuffix(string(data), "\n")
			}
			if path == "" {
				if _, err := fmt.Fprint(cmd.ErrOrStderr(), cmd.UsageString()); err != nil {
					return err
				}
				return &usageError{fmt.Errorf("an image is required; use gowall tui <image> or apply an image first")}
			}
			img, err := engine.DecodeImage(path)
			if err != nil {
				return err
			}
			e := currentEngine()
			f, err := e.LoadConfig()
			if err != nil {
				return err
			}
			if _, err := f.Recipe(); err != nil {
				return err
			}
			model := tui.New(e, f, img, path, os.Getenv("NO_COLOR") != "")
			model.Examples, _ = examplesDir() // only labels templates; none found means none are examples
			_, err = tea.NewProgram(model, tea.WithContext(cmd.Context()), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout())).Run()
			return err
		},
	}
}
