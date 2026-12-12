package shell

import (
	"slices"
	"testing"
)

func TestCommandsFollowsCd(t *testing.T) {
	got := Commands("cd sub && FOO=1 sudo git status | cat; (git log)", "/work")
	want := []Command{
		{"git", []string{"status"}, "/work/sub"},
		{"cat", []string{}, "/work/sub"},
		{"git", []string{"log"}, "/work/sub"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d commands, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Prog != want[i].Prog || got[i].Dir != want[i].Dir || !slices.Equal(got[i].Args, want[i].Args) {
			t.Errorf("command %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestGitSubcommand(t *testing.T) {
	sub, args, dir := GitSubcommand(Command{Prog: "git", Args: []string{"-c", "a=b", "-C", "../x", "push", "origin", "f"}, Dir: "/work/y"})
	if sub != "push" || dir != "/work/x" || !slices.Equal(args, []string{"origin", "f"}) {
		t.Errorf("got %q %v %q", sub, args, dir)
	}
}
