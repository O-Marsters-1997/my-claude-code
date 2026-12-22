package trial

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/config"
	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/deps"
)

type Input struct {
	Dir        string
	Tip        string
	Branch     string
	RegenGlobs []string
}

// Run writes exactly one line to d.Out: clean, regen <path>... or conflict <path>...
// It returns an error only when git itself fails, never for a conflict.
func Run(ctx context.Context, d deps.Deps, in Input) error {
	v, err := Classify(ctx, d, in)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(d.Out, v)
	return err
}

func Classify(ctx context.Context, d deps.Deps, in Input) (string, error) {
	_, paths, err := mergeTree(ctx, d, in.Dir, in.Tip, in.Branch)
	if err != nil {
		return "", err
	}
	return verdict(paths, in.RegenGlobs), nil
}

func Merge(ctx context.Context, d deps.Deps, dir, base, branch string) (sha string, paths []string, err error) {
	tree, paths, err := mergeTree(ctx, d, dir, base, branch)
	if err != nil || len(paths) > 0 {
		return "", paths, err
	}
	sha, err = commitTree(ctx, d, dir, tree, branch, base, branch)
	return sha, nil, err
}

func Squash(ctx context.Context, d deps.Deps, dir, base, branch, from string) (sha string, paths []string, err error) {
	if from == "" {
		tree, paths, err := mergeTree(ctx, d, dir, base, branch)
		if err != nil || len(paths) > 0 {
			return "", paths, err
		}
		sha, err = commitTree(ctx, d, dir, tree, branch, base)
		return sha, nil, err
	}
	out, err := d.Git.Run(ctx, dir, nil, "rev-list", "--reverse", "--no-merges", branch, "^"+from, "^"+base)
	if err != nil {
		return "", nil, fmt.Errorf("list commits of %s: %w", branch, err)
	}
	sha = base
	for _, c := range strings.Fields(string(out)) {
		tree, paths, err := mergeTree(ctx, d, dir, sha, c, "--merge-base="+c+"^")
		if err != nil || len(paths) > 0 {
			return "", paths, err
		}
		if sha, err = commitTree(ctx, d, dir, tree, branch, sha); err != nil {
			return "", nil, err
		}
	}
	return sha, nil, nil
}

func commitTree(ctx context.Context, d deps.Deps, dir, tree, branch string, parents ...string) (string, error) {
	env := []string{
		"GIT_AUTHOR_NAME=fleet", "GIT_AUTHOR_EMAIL=fleet@localhost",
		"GIT_COMMITTER_NAME=fleet", "GIT_COMMITTER_EMAIL=fleet@localhost",
	}
	args := []string{"commit-tree", tree, "-m", "fleet simulation: " + branch}
	for _, p := range parents {
		args = append(args, "-p", p)
	}
	out, err := d.Git.Run(ctx, dir, env, args...)
	if err != nil {
		return "", fmt.Errorf("commit simulated merge of %s: %w", branch, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func mergeTree(ctx context.Context, d deps.Deps, dir, tip, branch string, opts ...string) (string, []string, error) {
	env := []string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	// GitHub runs no custom merge driver, so the repo-local Mergiraf one must not either.
	args := []string{"-c", "merge.mergiraf.driver=git merge-file --marker-size=%L %A %O %B",
		"merge-tree", "--write-tree", "--name-only", "-z"}
	args = append(append(args, opts...), tip, branch)
	out, err := d.Git.Run(ctx, dir, env, args...)
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(out) == 0 {
			return "", nil, err
		}
	}
	fields := bytes.Split(out, []byte{0})
	var paths []string
	for _, f := range fields[1:] {
		if len(f) == 0 {
			break
		}
		paths = append(paths, string(f))
	}
	return string(fields[0]), paths, nil
}

func verdict(paths, globs []string) string {
	if len(paths) == 0 {
		return "clean"
	}
	kind := "regen"
	for _, p := range paths {
		if !config.MatchAny(globs, p) {
			kind = "conflict"
			break
		}
	}
	return kind + " " + strings.Join(paths, " ")
}
