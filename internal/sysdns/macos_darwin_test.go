package sysdns

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// A terminal's Ctrl-C reaches its whole process group: a command that puts
// DNS back must be in its own.
func TestRunCommand_OwnProcessGroup(t *testing.T) {
	out, err := runCommand("", "/bin/sh", "-c", "echo $$; ps -o pgid= -p $$")
	require.NoError(t, err)
	ids := strings.Fields(out)
	require.Len(t, ids, 2)
	require.Equal(t, ids[0], ids[1])
}
