// Command gowall themes the desktop from a wallpaper. All logic is in internal/cli.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/0mega24/gowall/v3/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
