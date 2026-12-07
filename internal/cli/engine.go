package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/theme"
)

func currentEngine() *engine.Engine {
	_, cache, state := config.Dirs(os.Getenv)
	return engine.New(configPath(), state, cache, os.Getenv)
}

func modeFlag(cmd *cobra.Command, mode *string) {
	cmd.Flags().StringVar(mode, "mode", "", "Appearance: dark or light")
}

func checkMode(mode string) error {
	if mode != "" && mode != "dark" && mode != "light" {
		return &usageError{fmt.Errorf("--mode must be dark or light")}
	}
	return nil
}

func diagnostics(w io.Writer, ds []theme.Diagnostic, verbose bool) error {
	for _, d := range ds {
		if d.Severity == "info" && !verbose {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s %s %s: %s\n", d.Severity, d.Code, d.Slot, d.Message); err != nil {
			return err
		}
	}
	return nil
}

// applyDiagnostics keeps apply quiet for wallpaper scripts: without verbose, warnings are one line.
func applyDiagnostics(w io.Writer, ds []theme.Diagnostic, verbose bool, image string) error {
	if verbose {
		return diagnostics(w, ds, true)
	}
	n := 0
	for _, d := range ds {
		if d.Severity != "info" {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	noun := "warnings"
	if n == 1 {
		noun = "warning"
	}
	_, err := fmt.Fprintf(w, "%d %s; gowall generate %s -v lists them\n", n, noun, image)
	return err
}

func newGenerate() *cobra.Command {
	var mode string
	var asJSON, verbose bool
	cmd := &cobra.Command{Use: "generate <image>", Short: "Generate desktop colours", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkMode(mode); err != nil {
			return err
		}
		e := currentEngine()
		res, err := e.Generate(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		if _, err := e.ResolveMode(cmd.Context(), res.File, mode); err != nil {
			return err
		}
		if err := diagnostics(cmd.ErrOrStderr(), res.Theme.Diagnostics, verbose); err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(res.Theme)
		}
		return printTheme(cmd.OutOrStdout(), res.Theme)
	}}
	modeFlag(cmd, &mode)
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Print informational diagnostics")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the full theme as JSON")
	return cmd
}

func printTheme(w io.Writer, th theme.Theme) error {
	table := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(table, "slot\tdark\tlight"); err != nil {
		return err
	}
	for i, name := range theme.SlotNames {
		dark, light := th.Dark.Background, th.Light.Background
		if i < 16 {
			dark, light = th.Dark.ANSI[i], th.Light.ANSI[i]
		}
		if i == 16 {
			name = "bg"
		}
		if i == 17 {
			name = "fg"
			dark, light = th.Dark.Foreground, th.Light.Foreground
		}
		if _, err := fmt.Fprintf(table, "%s\t%s\t%s\n", name, dark.Hex(), light.Hex()); err != nil {
			return err
		}
	}
	names := make([]string, 0, len(th.Dark.Colors))
	for name := range th.Dark.Colors {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if _, err := fmt.Fprintf(table, "%s\t%s\t%s\n", name, th.Dark.Colors[name].Hex(), th.Light.Colors[name].Hex()); err != nil {
			return err
		}
	}
	return table.Flush()
}

func newTemplate() *cobra.Command {
	cmd := &cobra.Command{Use: "template", Short: "Inspect local templates", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
	cmd.AddCommand(&cobra.Command{Use: "list", Short: "List templates", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		list, err := currentEngine().Templates()
		if err != nil {
			return err
		}
		table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
		for _, t := range list {
			enabled := "no"
			if t.Enabled {
				enabled = "yes"
			}
			if _, err := fmt.Fprintf(table, "%s\t%s\t%s\n", t.Name, t.Target, enabled); err != nil {
				return err
			}
		}
		return table.Flush()
	}})
	var mode string
	render := &cobra.Command{Use: "render <name> <image>", Short: "Render a template", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkMode(mode); err != nil {
			return err
		}
		data, ds, err := currentEngine().Render(cmd.Context(), args[0], args[1], mode)
		if err != nil {
			return err
		}
		if err := diagnostics(cmd.ErrOrStderr(), ds, true); err != nil {
			return err
		}
		_, err = cmd.OutOrStdout().Write(data)
		return err
	}}
	modeFlag(render, &mode)
	cmd.AddCommand(render)
	return cmd
}

func newApply() *cobra.Command {
	var mode string
	var dryRun, verbose bool
	cmd := &cobra.Command{Use: "apply <image>", Short: "Apply generated templates", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkMode(mode); err != nil {
			return err
		}
		report, err := currentEngine().Apply(cmd.Context(), args[0], mode, dryRun)
		if err != nil {
			return err
		}
		if err := printReport(cmd.OutOrStdout(), report); err != nil {
			return err
		}
		if err := applyDiagnostics(cmd.ErrOrStderr(), report.Diagnostics, verbose, args[0]); err != nil {
			return err
		}
		for _, target := range report.Targets {
			if target.Include != "" {
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), target.Include); err != nil {
					return err
				}
			}
		}
		return nil
	}}
	modeFlag(cmd, &mode)
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Print every diagnostic, informational ones too")
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "Show planned writes")
	return cmd
}

func newRestore() *cobra.Command {
	return &cobra.Command{Use: "restore", Short: "Undo the last apply", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		report, err := currentEngine().Restore(cmd.Context())
		if err != nil {
			return err
		}
		return printReport(cmd.OutOrStdout(), report)
	}}
}

func printReport(w io.Writer, report engine.Report) error {
	for _, target := range report.Targets {
		if _, err := fmt.Fprintf(w, "%s %s\n", target.Status, filepath.Clean(target.Target)); err != nil {
			return err
		}
	}
	return nil
}
