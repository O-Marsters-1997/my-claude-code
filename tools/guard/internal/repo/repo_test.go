package repo

import (
	"os/exec"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-C", dir}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestPrimaryAndLinked(t *testing.T) {
	root := t.TempDir()
	main, linked := root+"/main", root+"/linked"
	git(t, root, "init", "-q", "-b", "main", main)
	git(t, main, "commit", "-q", "--allow-empty", "-m", "init")
	git(t, main, "worktree", "add", "-q", linked, "-b", "other")

	var g Git
	if !g.IsPrimary(main) || g.IsPrimary(linked) || g.IsPrimary(root) {
		t.Error("IsPrimary wrong")
	}
	if g.Branch(main) != "main" || g.Branch(linked) != "other" {
		t.Error("Branch wrong")
	}
	if !g.HasCommit(main, "other") || g.HasCommit(main, "nope") {
		t.Error("HasCommit wrong")
	}
}
