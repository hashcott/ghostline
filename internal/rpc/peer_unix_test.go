//go:build linux || darwin

package rpc

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hashcott/ghostline/internal/testutil"
)

// pair returns the server end of a real Unix-socket connection.
func pair(t *testing.T) net.Conn {
	t.Helper()
	sock := testutil.SockPath(t)
	l, err := net.Listen("unix", sock)
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	got := make(chan net.Conn, 1)
	go func() { c, _ := l.Accept(); got <- c }()
	cl, err := net.Dial("unix", sock)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cl.Close() })
	srv := <-got
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

func TestAllowGroups_SelfViaExtraUID(t *testing.T) {
	require.NoError(t, AllowGroups(nil, os.Getuid())(pair(t)))
}

func TestAllowGroups_RejectsWhenNotListed(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root is always allowed")
	}
	err := AllowGroups([]string{"no-such-group-xyz"})(pair(t))
	require.Error(t, err)
	require.True(t, strings.HasPrefix(err.Error(), CodeNotAuthorized), err.Error())
}

func TestPeerUID_IsTheConnectingUser(t *testing.T) {
	raw, err := pair(t).(*net.UnixConn).SyscallConn()
	require.NoError(t, err)
	var uid uint32
	var uidErr error
	require.NoError(t, raw.Control(func(fd uintptr) { uid, uidErr = peerUID(int(fd)) }))
	require.NoError(t, uidErr)
	require.EqualValues(t, os.Getuid(), uid)
}

func TestCallerPeer_FromUnixSocket(t *testing.T) {
	_, sock := serve(t, func(ctx context.Context, _ string, _ []json.RawMessage) (json.RawMessage, error) {
		uid, uidOK := CallerUID(ctx)
		pid, pidOK := CallerPID(ctx)
		return json.Marshal(struct {
			UID   uint32 `json:"uid"`
			UIDOK bool   `json:"uid_ok"`
			PID   int    `json:"pid"`
			PIDOK bool   `json:"pid_ok"`
		}{uid, uidOK, pid, pidOK})
	}, acceptAll)
	c := dial(t, sock)

	var got struct {
		UID   uint32 `json:"uid"`
		UIDOK bool   `json:"uid_ok"`
		PID   int    `json:"pid"`
		PIDOK bool   `json:"pid_ok"`
	}
	require.NoError(t, c.Call(context.Background(), "Who", &got))
	require.True(t, got.UIDOK)
	require.Equal(t, uint32(os.Geteuid()), got.UID)
	require.True(t, got.PIDOK)
	require.Equal(t, os.Getpid(), got.PID)
}
