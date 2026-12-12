package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/O-Marsters-1997/my-claude-code/tools/guard/internal/repo"
	"github.com/O-Marsters-1997/my-claude-code/tools/guard/internal/rules"
)

const denyExit = 2

var registry = map[string]rules.Rule{
	"main-edits":    rules.MainEdits,
	"branch-switch": rules.BranchSwitch,
	"main-pushes":   rules.MainPushes,
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stderr))
}

func run(args []string, stdin io.Reader, stderr io.Writer) int {
	if len(args) != 1 || registry[args[0]] == nil {
		_, _ = fmt.Fprintln(stderr, "usage: guard main-edits|branch-switch|main-pushes")
		return 1
	}
	var in rules.Input
	if json.NewDecoder(stdin).Decode(&in) != nil {
		return 0
	}
	if in.Cwd == "" {
		in.Cwd, _ = os.Getwd()
	}
	if msg := registry[args[0]](repo.Git{}, in); msg != "" {
		_, _ = fmt.Fprintln(stderr, msg)
		return denyExit
	}
	return 0
}
