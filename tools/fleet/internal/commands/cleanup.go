package commands

import (
	"context"
	"errors"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/cleanup"
)

func cleanupCommand() *cli.Command {
	return &cli.Command{
		Name:  "cleanup",
		Usage: "remove every worktree whose PR is merged and whose branch tip is the PR head; prints one removed or refused line per worktree",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 0 {
				return errors.New("usage: fleet cleanup")
			}
			return cleanup.Run(ctx, commandDeps(cmd), cleanup.Input{Dir: "."})
		},
	}
}
