package procs

import (
	"net"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDarwin_AliveIsThisProcess(t *testing.T) {
	in := NewDarwin()
	pid := uint32(os.Getpid())
	st, err := in.StartTime(pid)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), st, 24*time.Hour)
	require.True(t, in.Alive(pid, st))
	require.False(t, in.Alive(pid, st.Add(-time.Hour)), "a reused PID must not count")
	require.False(t, in.Alive(999999999, st))
}

func TestDarwin_PortOwnersFindsListener(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	port := uint16(l.Addr().(*net.TCPAddr).Port)
	owners, err := NewDarwin().PortOwners(port)
	require.NoError(t, err)
	require.Len(t, owners, 1)
	require.Equal(t, uint32(os.Getpid()), owners[0].PID)
	require.Equal(t, "tcp", owners[0].Proto)

	require.NoError(t, l.Close())
	owners, err = NewDarwin().PortOwners(port)
	require.NoError(t, err)
	require.Empty(t, owners)
}

// The child is reaped only after WaitForExit returns: a zombie has exited.
func TestDarwin_WaitForExit(t *testing.T) {
	cmd := exec.Command("/bin/sleep", "0.2")
	require.NoError(t, cmd.Start())
	defer func() { _ = cmd.Wait() }()
	done := make(chan error, 1)
	go func() { done <- NewDarwin().WaitForExit(uint32(cmd.Process.Pid)) }()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("WaitForExit did not return")
	}
}

func TestDarwin_ProcessNamesIncludesThisTest(t *testing.T) {
	in := NewDarwin()
	names, err := in.ProcessNames()
	require.NoError(t, err)
	self, err := kinfo(uint32(os.Getpid()))
	require.NoError(t, err)
	require.Contains(t, names, comm(self))
}
