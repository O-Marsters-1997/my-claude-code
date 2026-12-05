package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/browser"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/commands"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/compare"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newRoot().Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "parity:", err)
		stop()
		os.Exit(1)
	}
}

func newRoot() *cli.Command {
	return &cli.Command{
		Name:                  "parity",
		Usage:                 "design parity between the app and its prototype",
		Version:               fmt.Sprintf("%s (%s, %s)", Version, Commit, Date),
		EnableShellCompletion: true,
		Writer:                os.Stdout,
		ErrWriter:             os.Stderr,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "verbose", Usage: "log progress to stderr"},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			level := slog.LevelWarn
			if cmd.Bool("verbose") {
				level = slog.LevelDebug
			}
			slog.SetDefault(slog.New(slog.NewTextHandler(cmd.Root().ErrWriter, &slog.HandlerOptions{Level: level})))
			return ctx, nil
		},
		Commands: commands.Router(noBrowser{}),
	}
}

type noBrowser struct{}

func (noBrowser) Measure(context.Context, browser.Target) (compare.Snapshot, error) {
	return compare.Snapshot{}, errors.New("no Chromium measurer is wired in yet")
}
