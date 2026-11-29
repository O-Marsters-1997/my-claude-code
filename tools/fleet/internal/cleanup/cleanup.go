package cleanup

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/deps"
	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/gh"
)

type Input struct {
	Dir string
}

type worktree struct {
	path, branch string
}

var copiedInRoots = []string{"docs/plans", "docs/prds", ".vscode", ".claude/settings.local.json"}

func Run(ctx context.Context, d deps.Deps, in Input) error {
	trees, err := worktrees(ctx, d, in.Dir)
	if err != nil {
		return err
	}
	prs, err := d.GH.MergedPRs(ctx)
	if err != nil {
		return err
	}
	main := trees[0].path
	for _, wt := range trees[1:] {
		if wt.branch == "" {
			fmt.Fprintf(d.Out, "refused %s: detached HEAD\n", wt.path)
			continue
		}
		reason, err := refusal(ctx, d, main, wt, prs)
		if err != nil {
			return err
		}
		if reason != "" {
			fmt.Fprintf(d.Out, "refused %s: %s\n", wt.branch, reason)
			continue
		}
		if err := remove(ctx, d, in.Dir, wt.branch); err != nil {
			fmt.Fprintf(d.Out, "refused %s: %v\n", wt.branch, err)
			continue
		}
		fmt.Fprintf(d.Out, "removed %s\n", wt.branch)
	}
	return nil
}

func worktrees(ctx context.Context, d deps.Deps, dir string) ([]worktree, error) {
	out, err := d.Git.Run(ctx, dir, nil, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("list worktrees: %w", err)
	}
	var trees []worktree
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			trees = append(trees, worktree{path: strings.TrimPrefix(line, "worktree ")})
		case strings.HasPrefix(line, "branch refs/heads/"):
			trees[len(trees)-1].branch = strings.TrimPrefix(line, "branch refs/heads/")
		}
	}
	if len(trees) == 0 {
		return nil, fmt.Errorf("list worktrees in %s: none found", dir)
	}
	return trees, nil
}

func refusal(ctx context.Context, d deps.Deps, main string, wt worktree, prs []gh.PR) (string, error) {
	tipOut, err := d.Git.Run(ctx, wt.path, nil, "rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("read tip of %s: %w", wt.branch, err)
	}
	tip := strings.TrimSpace(string(tipOut))
	var merged *gh.PR
	for i := range prs {
		if prs[i].HeadRefName != wt.branch {
			continue
		}
		merged = &prs[i]
		if prs[i].HeadRefOid == tip {
			break
		}
	}
	if merged == nil {
		return "no merged PR", nil
	}
	if tip != merged.HeadRefOid {
		return fmt.Sprintf("branch tip differs from PR #%d head: %s", merged.Number, extraCommits(ctx, d, wt, merged.HeadRefOid)), nil
	}
	blocking, err := blockingFiles(ctx, d, main, wt)
	if err != nil {
		return "", err
	}
	if len(blocking) > 0 {
		return "files differ: " + strings.Join(blocking, ", "), nil
	}
	return "", nil
}

func extraCommits(ctx context.Context, d deps.Deps, wt worktree, head string) string {
	out, err := d.Git.Run(ctx, wt.path, nil, "rev-list", "--count", head+"..HEAD")
	if err != nil {
		return "PR head commit is not in the local repo"
	}
	return strings.TrimSpace(string(out)) + " extra local commit(s)"
}

func blockingFiles(ctx context.Context, d deps.Deps, main string, wt worktree) ([]string, error) {
	out, err := d.Git.Run(ctx, wt.path, nil, "status", "--porcelain", "-z", "--no-renames", "--untracked-files=all")
	if err != nil {
		return nil, fmt.Errorf("read status of %s: %w", wt.branch, err)
	}
	var blocking []string
	for _, entry := range strings.Split(string(out), "\x00") {
		if len(entry) < 4 {
			continue
		}
		if file := entry[3:]; !inNodeModules(file) && !isCopiedIn(file) {
			blocking = append(blocking, file)
		}
	}
	return append(blocking, copiedInDiffs(main, wt.path)...), nil
}

func inNodeModules(file string) bool {
	return strings.HasPrefix(file, "node_modules/") || strings.Contains(file, "/node_modules/")
}

func isCopiedIn(file string) bool {
	if !strings.Contains(file, "/") && strings.HasPrefix(file, ".env") {
		return true
	}
	for _, root := range copiedInRoots {
		if file == root || strings.HasPrefix(file, root+"/") {
			return true
		}
	}
	return false
}

func copiedInDiffs(main, wt string) []string {
	names := map[string]bool{}
	var unreadable []string
	for _, base := range []string{main, wt} {
		for _, root := range copiedInRoots {
			_ = filepath.WalkDir(filepath.Join(base, root), func(p string, e fs.DirEntry, err error) error {
				rel, _ := filepath.Rel(base, p)
				switch {
				case err != nil && !os.IsNotExist(err):
					unreadable = append(unreadable, rel+" (unreadable)")
				case err == nil && !e.IsDir():
					names[rel] = true
				}
				return nil
			})
		}
		envs, _ := filepath.Glob(filepath.Join(base, ".env*"))
		for _, p := range envs {
			rel, _ := filepath.Rel(base, p)
			names[rel] = true
		}
	}
	diffs := unreadable
	for rel := range names {
		if !sameBytes(filepath.Join(main, rel), filepath.Join(wt, rel)) {
			diffs = append(diffs, rel)
		}
	}
	sort.Strings(diffs)
	return diffs
}

func sameBytes(a, b string) bool {
	x, errA := os.ReadFile(a)
	y, errB := os.ReadFile(b)
	if errA != nil || errB != nil {
		return os.IsNotExist(errA) && os.IsNotExist(errB)
	}
	return bytes.Equal(x, y)
}

func remove(ctx context.Context, d deps.Deps, dir, branch string) error {
	quoted := "'" + strings.ReplaceAll(branch, "'", `'\''`) + "'"
	if _, err := d.Sh.Run(ctx, dir, "tp remove --merged "+quoted); err != nil {
		return fmt.Errorf("remove worktree %s: %w", branch, err)
	}
	if _, err := d.Git.Run(ctx, dir, nil, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
		return nil
	}
	if _, err := d.Git.Run(ctx, dir, nil, "branch", "-D", branch); err != nil {
		return fmt.Errorf("delete branch %s: %w", branch, err)
	}
	return nil
}
