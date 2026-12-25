package main

import (
	"github.com/hashcott/ghostline/internal/certstore/nss"
	"io"
	"maps"

	"github.com/hashcott/ghostline/internal/session"
	"github.com/hashcott/ghostline/internal/sysproxy/desktop"
)

// agentTasks and agentStreams are everything --session-agent may run in a
// user's session; the daemon cannot ask for anything else.
func agentTasks() map[string]session.Task {
	t := map[string]session.Task{}
	maps.Copy(t, desktop.AgentTasks())
	maps.Copy(t, nss.AgentTasks())
	return t
}

func agentStreams() map[string]session.StreamTask {
	s := map[string]session.StreamTask{}
	maps.Copy(s, desktop.AgentStreams())
	return s
}

// details: the GUI shows warnings and reasons; the commands do not.
const details = false

// restoreHint is what a failed install or uninstall adds; Linux says nothing
// more (systemd's ExecStopPost restores).
func restoreHint(string) string { return "" }

// runSessionAgent serves one request from the daemon (--session-agent).
func runSessionAgent(in io.Reader, out io.Writer) int {
	return session.Serve(in, out, agentTasks(), agentStreams())
}
