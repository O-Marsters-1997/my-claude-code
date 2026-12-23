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
	tests := []struct {
		name string
		prs  []gh.PR
		want []int
	}{
		{
			name: "follows ticket branches in any order",
			prs: []gh.PR{
				pr(3, "issue-3/c", "issue-2/b"), pr(2, "issue-2/b", "issue-1/a"), pr(1, "issue-1/a", "feat/x"),
				pr(4, "issue-4/d", "main"), pr(5, "issue-5/e", "issue-4/d"), pr(6, "feat/x", "main"),
			},
			want: []int{3, 2, 1},
		},
		{
			name: "a sync PR from main does not pull in the PRs aimed at main",
			prs:  []gh.PR{pr(1, "main", "feat/x"), pr(2, "issue-2/b", "main")},
			want: []int{1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			for _, p := range gh.StackedOn(tt.prs, "feat/x") {
				got = append(got, p.Number)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("StackedOn() (-want +got):\n%s", diff)
			}
		})
	}
}
