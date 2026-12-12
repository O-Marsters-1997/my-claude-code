package rules

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/my-claude-code/tools/guard/internal/shell"
)

// Repo is what the rules need to know about a checkout.
type Repo interface {
	IsPrimary(dir string) bool
	GitDir(dir string) (string, error)
	Branch(dir string) string
	HasCommit(dir, ref string) bool
	ProtectMain(dir string) bool
}

// Input is the part of a PreToolUse payload the rules read.
type Input struct {
	ToolName  string `json:"tool_name"`
	Cwd       string `json:"cwd"`
	ToolInput struct {
		Command      string `json:"command"`
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
	} `json:"tool_input"`
}

// Rule returns a denial message, or "" to allow.
type Rule func(r Repo, in Input) string

const (
	branchSwitchGateOff = "CC_BRANCH_SWITCH_GATE_OFF"
	mainEditsGrace      = time.Hour
)

func isMain(b string) bool { return b == "main" || b == "master" }

// MainEdits denies file edits on main in a primary checkout where tp protects main.
func MainEdits(r Repo, in Input) string {
	file := cmp.Or(in.ToolInput.FilePath, in.ToolInput.NotebookPath)
	if file == "" {
		return ""
	}
	dir := filepath.Dir(file)
	for {
		if st, err := os.Stat(dir); err == nil && st.IsDir() || dir == "/" {
			break
		}
		dir = filepath.Dir(dir)
	}
	gd, err := r.GitDir(dir)
	if err != nil || !r.IsPrimary(dir) {
		return ""
	}
	branch := r.Branch(dir)
	if !isMain(branch) || !r.ProtectMain(dir) {
		return ""
	}
	if st, err := os.Stat(filepath.Join(gd, "claude-main-ok")); err == nil && time.Since(st.ModTime()) < mainEditsGrace {
		return ""
	}
	return fmt.Sprintf("Blocked: editing %s on %s in the primary checkout, which squash merges leave out of sync with origin. Run `tp new <branch> --base origin/main --current` and work in that worktree. Only the user can lift this for an hour, by running `! touch %s/claude-main-ok` themselves; do not create that file.", file, branch, gd)
}

// BranchSwitch denies commands that move HEAD in a primary checkout.
func BranchSwitch(r Repo, in Input) string {
	if in.ToolName != "Bash" || os.Getenv(branchSwitchGateOff) == "1" {
		return ""
	}
	for _, c := range shell.Commands(in.ToolInput.Command, in.Cwd) {
		switch c.Prog {
		case "gh":
			if len(c.Args) >= 2 && c.Args[0] == "pr" && c.Args[1] == "checkout" && r.IsPrimary(c.Dir) {
				return denySwitch("gh pr checkout", c.Dir)
			}
		case "git":
			sub, args, dir := shell.GitSubcommand(c)
			moves := sub == "switch" || sub == "checkout" && checkoutMovesHead(r, dir, args)
			if moves && r.IsPrimary(dir) {
				return denySwitch("git "+sub, dir)
			}
		}
	}
	return ""
}

func denySwitch(what, dir string) string {
	return fmt.Sprintf("Blocked: %s moves HEAD in the primary checkout at %s, which parallel sessions share. Create the branch in its own worktree with `tp new <branch> --base <ref> --current` (see the treepad skill) and work there. The user can switch it themselves with `! git switch ...`, or set %s=1 to skip this check.", what, dir, branchSwitchGateOff)
}

func checkoutMovesHead(r Repo, dir string, args []string) bool {
	for _, a := range args {
		switch a {
		case "-b", "-B", "--orphan", "--detach":
			return true
		case "--":
			return false
		}
	}
	for _, a := range args {
		switch {
		case a == "-":
			return true
		case strings.HasPrefix(a, "-"):
		default:
			return r.HasCommit(dir, a)
		}
	}
	return false
}

// MainPushes denies pushes that name no branch, and pushes to main where tp protects it.
func MainPushes(r Repo, in Input) string {
	if in.ToolName != "Bash" {
		return ""
	}
	for _, c := range shell.Commands(in.ToolInput.Command, in.Cwd) {
		if c.Prog != "git" {
			continue
		}
		sub, args, dir := shell.GitSubcommand(c)
		if sub != "push" {
			continue
		}
		if msg := checkPush(r, dir, args); msg != "" {
			return "Blocked: " + msg + ". Push from the worktree naming the remote and the branch: `git -C <worktree> push origin <branch>`."
		}
	}
	return ""
}

func checkPush(r Repo, dir string, args []string) string {
	var pos []string
	all := false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--all" || a == "--mirror" || a == "--tags":
			all = true
		case slices.Contains([]string{"--repo", "-o", "--push-option", "--receive-pack", "--exec"}, a):
			i++
		case strings.HasPrefix(a, "-"):
		default:
			pos = append(pos, a)
		}
	}
	if all {
		if r.ProtectMain(dir) {
			return "git push --all/--mirror/--tags can update main in a protected repo"
		}
		return "git push --all/--mirror/--tags names no branch"
	}
	if len(pos) < 2 {
		return "git push names no branch"
	}
	for _, a := range pos[1:] {
		if a == "HEAD" {
			return "git push origin HEAD names no branch"
		}
		ref := strings.NewReplacer("'", "", `"`, "").Replace(a)
		ref = strings.TrimPrefix(ref, "+")
		if i := strings.LastIndex(ref, ":"); i >= 0 {
			ref = ref[i+1:]
		}
		ref = strings.TrimPrefix(ref, "refs/heads/")
		if isMain(ref) && r.ProtectMain(dir) {
			return fmt.Sprintf("pushing to %s is blocked in this repo (guard.protect_main)", ref)
		}
	}
	return ""
}
