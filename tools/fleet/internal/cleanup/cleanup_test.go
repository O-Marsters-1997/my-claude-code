package cleanup_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/cleanup"
	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/deps"
	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/gh"
)

type fakeGH struct {
	deps.GH
	merged []gh.PR
}

func (f fakeGH) MergedPRs(context.Context) ([]gh.PR, error) { return f.merged, nil }

type tpRemoveShell struct {
	repo    string
	removed []string
}

type failingShell struct {
	deps.Shell
	command string
}

func (s failingShell) Run(ctx context.Context, dir, command string) ([]byte, error) {
	if command == s.command {
		return nil, errors.New("tp remove failed")
	}
	return s.Shell.Run(ctx, dir, command)
}

func (s *tpRemoveShell) Run(_ context.Context, dir, command string) ([]byte, error) {
	if strings.Contains(command, "--force") {
		return nil, errors.New("option force cannot be set along with option merged")
	}
	branch := strings.Trim(strings.TrimPrefix(command, "tp remove --merged "), "'")
	s.removed = append(s.removed, branch)
	return nil, exec.Command("git", "-C", dir, "worktree", "remove", "--force", s.repo+"-"+branch).Run()
}

type gitExec struct{}

func (gitExec) Run(_ context.Context, dir string, _ []string, args ...string) ([]byte, error) {
	return exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

type repo struct {
	main string
	oids map[string]string
}

func newRepo(t *testing.T, branches ...string) repo {
	t.Helper()
	main := filepath.Join(t.TempDir(), "repo")
	if err := os.Mkdir(main, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, main, "init", "-b", "main")
	write(t, filepath.Join(main, "a.txt"), "a")
	git(t, main, "add", ".")
	git(t, main, "commit", "-m", "init")
	r := repo{main: main, oids: map[string]string{}}
	for _, b := range branches {
		git(t, main, "worktree", "add", "-b", b, main+"-"+b)
		r.oids[b] = git(t, main, "rev-parse", b)
	}
	return r
}

func (r repo) wt(b string) string { return r.main + "-" + b }

func (r repo) pr(b string) gh.PR {
	return gh.PR{Number: 1, HeadRefName: b, HeadRefOid: r.oids[b], State: "MERGED"}
}

func run(t *testing.T, r repo, prs ...gh.PR) (string, *tpRemoveShell) {
	t.Helper()
	var out bytes.Buffer
	sh := &tpRemoveShell{repo: r.main}
	d := deps.Deps{Git: gitExec{}, GH: fakeGH{merged: prs}, Sh: sh, Out: &out}
	if err := cleanup.Run(context.Background(), d, cleanup.Input{Dir: r.main}); err != nil {
		t.Fatalf("Run() = %v, want nil", err)
	}
	return out.String(), sh
}

func TestRun_removes(t *testing.T) {
	t.Run("clean worktree whose PR merged, and deletes the branch", func(t *testing.T) {
		r := newRepo(t, "issue-1/a")
		out, sh := run(t, r, r.pr("issue-1/a"))
		if want := "removed issue-1/a\n"; out != want {
			t.Errorf("out = %q, want %q", out, want)
		}
		if diff := cmp.Diff([]string{"issue-1/a"}, sh.removed); diff != "" {
			t.Errorf("tp remove calls (-want +got):\n%s", diff)
		}
		if got := git(t, r.main, "branch", "--list", "issue-1/a"); got != "" {
			t.Errorf("branch still present: %q", got)
		}
	})

	t.Run("ignores node_modules and byte-identical copied-in files", func(t *testing.T) {
		r := newRepo(t, "issue-2/b")
		for _, f := range []string{"docs/plans/p.md", ".env.local", ".claude/settings.local.json", ".vscode/s.json"} {
			write(t, filepath.Join(r.main, f), "same")
			write(t, filepath.Join(r.wt("issue-2/b"), f), "same")
		}
		write(t, filepath.Join(r.wt("issue-2/b"), "node_modules/x/index.js"), "x")
		out, _ := run(t, r, r.pr("issue-2/b"))
		if want := "removed issue-2/b\n"; out != want {
			t.Errorf("out = %q, want %q", out, want)
		}
	})

	t.Run("a failing tp remove is refused and the pass continues", func(t *testing.T) {
		r := newRepo(t, "issue-4/x", "issue-5/y")
		var out bytes.Buffer
		sh := failingShell{Shell: &tpRemoveShell{repo: r.main}, command: "tp remove --merged 'issue-4/x'"}
		prs := []gh.PR{r.pr("issue-4/x"), r.pr("issue-5/y")}
		d := deps.Deps{Git: gitExec{}, GH: fakeGH{merged: prs}, Sh: sh, Out: &out}
		if err := cleanup.Run(context.Background(), d, cleanup.Input{Dir: r.main}); err != nil {
			t.Fatalf("Run() = %v, want nil", err)
		}
		want := "refused issue-4/x: remove worktree issue-4/x: tp remove failed\nremoved issue-5/y\n"
		if out.String() != want {
			t.Errorf("out = %q, want %q", out.String(), want)
		}
	})
}

func TestRun_refuses(t *testing.T) {
	const branch = "issue-3/c"
	tests := []struct {
		name  string
		setup func(t *testing.T, r repo)
		want  string
		noPR  bool
	}{
		{name: "no merged PR", noPR: true, want: "refused issue-3/c: no merged PR\n"},
		{
			name: "extra local commit",
			setup: func(t *testing.T, r repo) {
				write(t, filepath.Join(r.wt(branch), "new.txt"), "n")
				git(t, r.wt(branch), "add", ".")
				git(t, r.wt(branch), "commit", "-m", "more")
			},
			want: "refused issue-3/c: branch tip differs from PR #1 head: 1 extra local commit(s)\n",
		},
		{
			name: "copied-in file differs from main",
			setup: func(t *testing.T, r repo) {
				write(t, filepath.Join(r.main, "docs/prds/x.md"), "main")
				write(t, filepath.Join(r.wt(branch), "docs/prds/x.md"), "edited")
			},
			want: "refused issue-3/c: files differ: docs/prds/x.md\n",
		},
		{
			name: "gitignored copied-in file differs from main",
			setup: func(t *testing.T, r repo) {
				write(t, filepath.Join(r.main, ".git/info/exclude"), ".vscode/\n")
				write(t, filepath.Join(r.main, ".vscode/s.json"), "main")
				write(t, filepath.Join(r.wt(branch), ".vscode/s.json"), "edited")
			},
			want: "refused issue-3/c: files differ: .vscode/s.json\n",
		},
		{
			name: "copied-in file missing from main",
			setup: func(t *testing.T, r repo) {
				write(t, filepath.Join(r.wt(branch), ".env"), "secret")
			},
			want: "refused issue-3/c: files differ: .env\n",
		},
		{
			name: "untracked file",
			setup: func(t *testing.T, r repo) {
				write(t, filepath.Join(r.wt(branch), "scratch.txt"), "s")
			},
			want: "refused issue-3/c: files differ: scratch.txt\n",
		},
		{
			name: "modified tracked file",
			setup: func(t *testing.T, r repo) {
				write(t, filepath.Join(r.wt(branch), "a.txt"), "changed")
			},
			want: "refused issue-3/c: files differ: a.txt\n",
		},
		{
			name: "deleted tracked file",
			setup: func(t *testing.T, r repo) {
				if err := os.Remove(filepath.Join(r.wt(branch), "a.txt")); err != nil {
					t.Fatal(err)
				}
			},
			want: "refused issue-3/c: files differ: a.txt\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRepo(t, branch)
			prs := []gh.PR{r.pr(branch)}
			if tt.noPR {
				prs = nil
			}
			if tt.setup != nil {
				tt.setup(t, r)
			}
			out, sh := run(t, r, prs...)
			if out != tt.want {
				t.Errorf("out = %q, want %q", out, tt.want)
			}
			if len(sh.removed) != 0 {
				t.Errorf("removed %v, want none", sh.removed)
			}
		})
	}
}
