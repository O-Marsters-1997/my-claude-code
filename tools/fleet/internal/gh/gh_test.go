package gh_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/my-claude-code/tools/fleet/internal/gh"
)

func TestStackedOn(t *testing.T) {
	pr := func(n int, head, base string) gh.PR {
		return gh.PR{Number: n, HeadRefName: head, BaseRefName: base}
	}
	prs := []gh.PR{
		pr(3, "c", "b"), pr(2, "b", "a"), pr(1, "a", "feat/x"),
		pr(4, "d", "main"), pr(5, "e", "d"), pr(6, "feat/x", "main"),
	}
	var got []int
	for _, p := range gh.StackedOn(prs, "feat/x") {
		got = append(got, p.Number)
	}
	if diff := cmp.Diff([]int{3, 2, 1}, got); diff != "" {
		t.Errorf("StackedOn() (-want +got):\n%s", diff)
	}
}
