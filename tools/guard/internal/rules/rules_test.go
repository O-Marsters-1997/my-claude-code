package rules

import (
	"os"
	"path/filepath"
	"testing"
)

type fakeRepo struct {
	primary, protected bool
	branch             string
	commits            map[string]bool
	gitDir             string
}

func (f fakeRepo) IsPrimary(string) bool         { return f.primary }
func (f fakeRepo) GitDir(string) (string, error) { return f.gitDir, nil }
func (f fakeRepo) Branch(string) string          { return f.branch }
func (f fakeRepo) HasCommit(_, ref string) bool  { return f.commits[ref] }
func (f fakeRepo) ProtectMain(string) bool       { return f.protected }

func bash(cmd string) Input {
	in := Input{ToolName: "Bash", Cwd: "/repo"}
	in.ToolInput.Command = cmd
	return in
}

func TestMainPushes(t *testing.T) {
	tests := []struct {
		name      string
		cmd       string
		protected bool
		deny      bool
	}{
		{"main protected", "git push origin main", true, true},
		{"master protected", "git push origin master", true, true},
		{"HEAD:main", "git push origin HEAD:main", true, true},
		{"+main", "git push origin +main", true, true},
		{"refs/heads/main", "git push origin feat:refs/heads/main", true, true},
		{"quoted main", "git push origin 'main'", true, true},
		{"delete main", "git push origin --delete main", true, true},
		{"colon delete main", "git push origin :main", true, true},
		{"all protected", "git push --all origin", true, true},
		{"mirror protected", "git push --mirror origin", true, true},
		{"bare push", "git push", false, true},
		{"origin only", "git push origin", false, true},
		{"origin HEAD", "git push origin HEAD", false, true},
		{"-u origin only", "git push -u origin", false, true},
		{"tags", "git push --tags origin", false, true},
		{"chained", "git commit -m x && git push", false, true},
		{"-C protected", "git -C /other push origin main", true, true},
		{"feature", "git push origin issue-1/foo", true, false},
		{"-u feature", "git push -u origin feat", true, false},
		{"-C feature", "git -C /x push origin feat", true, false},
		{"HEAD:feature", "git push origin HEAD:feat", true, false},
		{"main unprotected", "git push origin main", false, false},
		{"maintenance", "git push origin maintenance", true, false},
		{"not a push", "git status", true, false},
		{"message mentions push", "git commit -m 'git push origin main'", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MainPushes(fakeRepo{protected: tt.protected}, bash(tt.cmd))
			if (got != "") != tt.deny {
				t.Errorf("deny = %q, want deny=%v", got, tt.deny)
			}
		})
	}
}

func TestBranchSwitch(t *testing.T) {
	primary := fakeRepo{primary: true, commits: map[string]bool{"feat": true}}
	linked := fakeRepo{commits: map[string]bool{"feat": true}}
	tests := []struct {
		name string
		repo fakeRepo
		cmd  string
		deny bool
	}{
		{"checkout -b", primary, "git checkout -b new", true},
		{"switch -c", primary, "git switch -c new", true},
		{"switch existing", primary, "git switch feat", true},
		{"checkout branch", primary, "git checkout feat", true},
		{"checkout -", primary, "git checkout -", true},
		{"detach", primary, "git checkout --detach", true},
		{"gh pr checkout", primary, "gh pr checkout 12", true},
		{"after fetch", primary, "git fetch && git checkout -b new", true},
		{"env prefix", primary, "GIT_TRACE=1 git switch feat", true},
		{"checkout -- path", primary, "git checkout -- src/a.go", false},
		{"checkout path", primary, "git checkout src/a.go", false},
		{"linked checkout", linked, "git checkout -b new", false},
		{"linked switch", linked, "git switch feat", false},
		{"worktree add", primary, "git worktree add ../x -b new", false},
		{"tp new", primary, "tp new feat-x --base origin/main", false},
		{"grep text", primary, "grep -n 'git checkout -b' README.md", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BranchSwitch(tt.repo, bash(tt.cmd)); (got != "") != tt.deny {
				t.Errorf("deny = %q, want deny=%v", got, tt.deny)
			}
		})
	}
	t.Run("gate off", func(t *testing.T) {
		t.Setenv(branchSwitchGateOff, "1")
		if got := BranchSwitch(primary, bash("git switch feat")); got != "" {
			t.Errorf("denied with gate off: %q", got)
		}
	})
	t.Run("non-bash tool", func(t *testing.T) {
		in := bash("git switch feat")
		in.ToolName = "Edit"
		if got := BranchSwitch(primary, in); got != "" {
			t.Errorf("denied non-Bash tool: %q", got)
		}
	})
}

func TestMainEdits(t *testing.T) {
	dir := t.TempDir()
	in := Input{ToolName: "Edit"}
	in.ToolInput.FilePath = filepath.Join(dir, "new", "deep", "a.go")
	base := fakeRepo{primary: true, protected: true, branch: "main", gitDir: dir}

	if MainEdits(base, in) == "" {
		t.Error("allowed edit on protected main")
	}
	for name, r := range map[string]fakeRepo{
		"linked":      {protected: true, branch: "main", gitDir: dir},
		"feature":     {primary: true, protected: true, branch: "feat", gitDir: dir},
		"unprotected": {primary: true, branch: "main", gitDir: dir},
	} {
		if got := MainEdits(r, in); got != "" {
			t.Errorf("%s: denied: %q", name, got)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "claude-main-ok"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := MainEdits(base, in); got != "" {
		t.Errorf("denied despite fresh claude-main-ok: %q", got)
	}
}
