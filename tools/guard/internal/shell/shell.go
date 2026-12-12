package shell

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Command is one simple command found in a shell line, with the directory it runs in.
type Command struct {
	Prog string
	Args []string
	Dir  string
}

var (
	separators = strings.NewReplacer("&&", "\n", "||", "\n", ";", "\n", "|", "\n")
	parens     = strings.NewReplacer("(", " ", ")", " ")
	wrappers   = regexp.MustCompile(`^([A-Za-z_][A-Za-z_0-9]*=.*|sudo|env|command|rtk|exec)$`)
)

// Commands splits line on control operators and returns each command in order,
// following `cd` so later commands carry the directory they will run in.
func Commands(line, dir string) []Command {
	var out []Command
	for seg := range strings.SplitSeq(separators.Replace(line), "\n") {
		words := strings.Fields(parens.Replace(seg))
		for len(words) > 0 && wrappers.MatchString(words[0]) {
			words = words[1:]
		}
		if len(words) == 0 {
			continue
		}
		prog := filepath.Base(words[0])
		if prog == "cd" {
			if len(words) > 1 {
				dir = Resolve(words[1], dir)
			}
			continue
		}
		out = append(out, Command{Prog: prog, Args: words[1:], Dir: dir})
	}
	return out
}

// Resolve expands a leading ~ and anchors a relative path at base.
func Resolve(p, base string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		p = home + p[1:]
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(base, p)
}

// GitSubcommand skips git's global options, applying -C to the directory, and
// returns the subcommand, its arguments and the directory it acts on.
func GitSubcommand(c Command) (sub string, args []string, dir string) {
	dir = c.Dir
	a := c.Args
	for len(a) > 0 {
		switch {
		case a[0] == "-C" && len(a) > 1:
			dir = Resolve(a[1], c.Dir)
			a = a[2:]
		case a[0] == "-c" && len(a) > 1:
			a = a[2:]
		case strings.HasPrefix(a[0], "-"):
			a = a[1:]
		default:
			return a[0], a[1:], dir
		}
	}
	return "", nil, dir
}
