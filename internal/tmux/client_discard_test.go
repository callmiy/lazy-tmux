package tmux

import (
	"fmt"
	"slices"
	"testing"

	"github.com/alchemmist/lazy-tmux/internal/snapshot"
)

func TestKillDiscardedPanes(t *testing.T) {
	kill := func(target string) string {
		return fmt.Sprint([]string{"tmux", "kill-pane", "-t", target})
	}
	cases := map[string]struct {
		discard []bool
		want    []string
	}{
		"highest index first": {[]bool{true, false, true}, []string{kill("=demo:1.2"), kill("=demo:1.0")}},
		"all discarded":       {[]bool{true, true}, nil},
		"none discarded":      {[]bool{false}, nil},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			window := snapshot.Window{Index: 1}
			for i, discard := range tc.discard {
				window.Panes = append(window.Panes, snapshot.Pane{Index: i, DiscardAfterRestore: discard})
			}

			runner := &fakeRunner{}
			NewClientWithRunner("tmux", runner).killDiscardedPanes("demo", window)

			if !slices.Equal(runner.commands, tc.want) {
				t.Fatalf("got %#v, want %#v", runner.commands, tc.want)
			}
		})
	}
}
