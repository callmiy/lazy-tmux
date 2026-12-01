package tmux

import (
	"strings"

	"github.com/alchemmist/lazy-tmux/internal/snapshot"
)

// ccmux sidebar panes are transient: ccmux opens them itself, so they must not
// come back from a snapshot.
const sidebarCommand = "ccmux"

// The hooks ccmux uses to open a sidebar in every new window and session.
var sidebarHooks = []string{"after-new-window[99]", "after-new-session[99]"}

// isDiscarded also matches by command, for snapshots saved without the marker.
func isDiscarded(pane snapshot.Pane) bool {
	return pane.DiscardAfterRestore || pane.CurrentCmd == sidebarCommand
}

// suspendSidebarHooks unsets the sidebar auto-open hooks, which would otherwise
// add panes while the layout is being rebuilt. The returned func puts them back.
func (client *Client) suspendSidebarHooks() func() {
	saved := map[string]string{}

	for _, name := range sidebarHooks {
		out, err := client.Output("show-hooks", "-g", name)
		if err != nil {
			continue
		}

		command, found := strings.CutPrefix(strings.TrimSpace(out), name+" ")
		if !found || !strings.Contains(command, "ccmux sidebar") {
			continue
		}

		_, err = client.Output("set-hook", "-g", "-u", name)
		if err == nil {
			saved[name] = command
		}
	}

	return func() {
		for name, command := range saved {
			_, _ = client.Output("set-hook", "-g", name, command)
		}
	}
}
