package tmux

import (
	"fmt"
	"slices"
	"testing"

	"github.com/alchemmist/lazy-tmux/internal/snapshot"
)

func TestIsDiscarded(t *testing.T) {
	if !isDiscarded(snapshot.Pane{CurrentCmd: "ccmux"}) ||
		!isDiscarded(snapshot.Pane{CurrentCmd: "bash", DiscardAfterRestore: true}) ||
		isDiscarded(snapshot.Pane{CurrentCmd: "bash"}) {
		t.Fatal("unexpected discard decision")
	}
}

func TestSuspendSidebarHooks(t *testing.T) {
	command := `split-window "ccmux sidebar"`
	show := func(name string) string {
		return fmt.Sprint([]string{"tmux", "show-hooks", "-g", name})
	}
	runner := &fakeRunner{outputs: map[string]commandResult{
		show("after-new-window[99]"):  {stdout: "after-new-window[99] " + command + "\n"},
		show("after-new-session[99]"): {stdout: "after-new-session[99] display-message other\n"},
		fmt.Sprint([]string{"tmux", "set-hook", "-g", "-u", "after-new-window[99]"}): {},
	}}

	restore := NewClientWithRunner("tmux", runner).suspendSidebarHooks()
	runner.commands = nil
	restore()

	want := []string{fmt.Sprint([]string{"tmux", "set-hook", "-g", "after-new-window[99]", command})}
	if !slices.Equal(runner.commands, want) {
		t.Fatalf("got %#v, want %#v", runner.commands, want)
	}
}
