package repo

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const timeout = 10 * time.Second

// Git inspects repositories by running git and tp.
type Git struct{}

func run(dir, prog string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, prog, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", cmd, err, bytes.TrimSpace(stderr.Bytes()))
	}
	return strings.TrimSpace(string(out)), nil
}

// IsPrimary reports whether dir is the primary checkout rather than a linked worktree.
func (Git) IsPrimary(dir string) bool {
	gd, err := run(dir, "git", "rev-parse", "--absolute-git-dir")
	if err != nil {
		return false
	}
	gc, err := run(dir, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	return err == nil && gd == gc
}

// GitDir returns the absolute git directory of dir.
func (Git) GitDir(dir string) (string, error) {
	return run(dir, "git", "rev-parse", "--absolute-git-dir")
}

// Branch returns the checked-out branch, empty when HEAD is detached.
func (Git) Branch(dir string) string {
	b, _ := run(dir, "git", "branch", "--show-current")
	return b
}

// HasCommit reports whether ref resolves to a commit.
func (Git) HasCommit(dir, ref string) bool {
	_, err := run(dir, "git", "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return err == nil
}

// ProtectMain reports whether tp config guard.protect_main is true in dir.
// A missing tp or an unreadable config counts as false.
func (Git) ProtectMain(dir string) bool {
	if _, err := exec.LookPath("tp"); err != nil {
		return false
	}
	v, err := run(dir, "tp", "config", "get", "guard.protect_main")
	return err == nil && v == "true"
}
