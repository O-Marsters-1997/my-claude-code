package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/fixture"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/manifest"
	"github.com/O-Marsters-1997/my-claude-code/tools/parity/internal/tokens"
)

const exitBadInput = 2

func Router() []*cli.Command {
	return []*cli.Command{{
		Name:  "check",
		Usage: "validate design/manifest.toml and run every pair's fixture command",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "root", Value: ".", Usage: "repo root holding design/manifest.toml"},
		},
		Action: check,
	}, {
		Name:  "tokens",
		Usage: "run tokens_command, write <prototype>/tokens.css and print the token changes",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "root", Value: ".", Usage: "repo root holding design/manifest.toml"},
		},
		Action: writeTokens,
	}}
}

func writeTokens(ctx context.Context, cmd *cli.Command) error {
	root := cmd.String("root")
	m, err := manifest.Load(root)
	if err != nil {
		return cli.Exit(err.Error(), exitBadInput)
	}
	changes, err := tokens.Write(ctx, root, m.Parity)
	if err != nil {
		return cli.Exit(err.Error(), exitBadInput)
	}
	for _, c := range changes {
		fmt.Fprintf(cmd.Root().Writer, "%s: %q -> %q\n", c.Token, c.Old, c.New)
	}
	return nil
}

func check(ctx context.Context, cmd *cli.Command) error {
	root := cmd.String("root")
	m, err := manifest.Load(root)
	if err != nil {
		return cli.Exit(err.Error(), exitBadInput)
	}
	for _, p := range m.Pairs {
		if p.Fixture == "" {
			continue
		}
		if _, err := fixture.Run(ctx, root, p.Fixture); err != nil {
			return cli.Exit(fmt.Sprintf("pair %q: %v", p.ID, err), exitBadInput)
		}
	}
	fmt.Fprintf(cmd.Root().Writer, "ok: %d pairs\n", len(m.Pairs))
	return nil
}
