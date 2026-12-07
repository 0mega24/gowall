// Package cli holds the gowall commands. main only calls Run.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/0mega24/gowall/v3/internal/transaction"
	"github.com/0mega24/gowall/v3/internal/version"
)

// Run executes the command line args and returns the process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	root := newRoot()
	executed := false
	root.PersistentPreRun = func(*cobra.Command, []string) { executed = true }
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.ExecuteContext(ctx); err != nil {
		_, _ = fmt.Fprintln(stderr, "gowall:", err) // a failed write to stderr has nowhere left to go
		if errors.Is(err, transaction.ErrConflict) {
			return 3
		}
		if errors.Is(err, transaction.ErrPartial) {
			return 4
		}
		var usage *usageError
		if !executed || errors.As(err, &usage) {
			return 2
		}
		return 1
	}
	return 0
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "gowall",
		Short: "One wallpaper in, a whole desktop of colours out",
		// Run prints errors once, without the usage text after a failed command.
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the gowall version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), version.Get())
			return err
		},
	})
	root.AddCommand(newPlugin(), newConfig(), newInit(), newGenerate(), newTemplate(), newApply(), newRestore(), newTUI())
	return root
}

type usageError struct{ error }
