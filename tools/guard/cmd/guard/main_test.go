package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stdin string
		want  int
	}{
		{"unnamed push denied", []string{"main-pushes"}, `{"tool_name":"Bash","cwd":"/tmp","tool_input":{"command":"git push"}}`, denyExit},
		{"named push allowed", []string{"main-pushes"}, `{"tool_name":"Bash","cwd":"/tmp","tool_input":{"command":"git push origin feat"}}`, 0},
		{"malformed input fails open", []string{"main-pushes"}, `not json`, 0},
		{"unknown rule", []string{"nope"}, `{}`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := run(tt.args, strings.NewReader(tt.stdin), &stderr); got != tt.want {
				t.Errorf("exit = %d, want %d (%s)", got, tt.want, stderr.String())
			}
		})
	}
}
