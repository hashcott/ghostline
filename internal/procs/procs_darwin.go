package procs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"golang.org/x/sys/unix"
)

// zombie is SZOMB of <sys/proc.h>: exited, not yet reaped.
const zombie = 5

type darwinInspector struct{}

// NewDarwin inspects processes through sysctl and port owners through lsof.
func NewDarwin() Inspector { return darwinInspector{} }

func (darwinInspector) IsAdmin() bool { return os.Geteuid() == 0 }

// PortOwners lists the processes with a socket on local port: listening
// TCP, or any UDP, over IPv4 and IPv6. Without root, lsof sees only this
// user's processes.
func (darwinInspector) PortOwners(port uint16) ([]PortOwner, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p := fmt.Sprint(port)
	out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", "-w", "-nP", "-iTCP:"+p, "-sTCP:LISTEN", "-iUDP:"+p, "-F", "pcPn").Output()
	// lsof exits 1 when TCP or UDP matched nothing, with what the other
	// matched on stdout; a failure also says why on stderr. -w keeps warnings
	// off it, so they are not taken for one.
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1 || len(exit.Stderr) != 0) {
		if exit != nil {
			return nil, fmt.Errorf("procs: lsof: %w: %s", err, exit.Stderr)
		}
		return nil, fmt.Errorf("procs: lsof: %w", err)
	}
	return parseLsof(string(out)), nil
}

func kinfo(pid uint32) (*unix.KinfoProc, error) {
	return unix.SysctlKinfoProc("kern.proc.pid", int(pid))
}

func comm(k *unix.KinfoProc) string { return unix.ByteSliceToString(k.Proc.P_comm[:]) }

// ProcessNames lists the command names of all processes.
func (darwinInspector) ProcessNames() ([]string, error) {
	ks, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	var names []string
	for i := range ks {
		if n := comm(&ks[i]); n != "" {
			names = append(names, n)
		}
	}
	return names, nil
}

// StopService is not offered: the UI names the process instead.
func (darwinInspector) StopService(string, time.Duration) error { return errUnsupported }

func (darwinInspector) StartTime(pid uint32) (time.Time, error) {
	k, err := kinfo(pid)
	if err != nil {
		return time.Time{}, err
	}
	t := k.Proc.P_starttime
	return time.Unix(t.Sec, int64(t.Usec)*1000), nil
}

// Alive reports whether pid runs and started at start (within a second, as
// on Linux), so a reused PID does not count.
func (d darwinInspector) Alive(pid uint32, start time.Time) bool {
	st, err := d.StartTime(pid)
	if err != nil {
		return false
	}
	diff := st.Sub(start)
	return diff > -time.Second && diff < time.Second
}

// WaitForExit polls until pid exits. kill still finds a zombie, so that is
// checked too.
func (darwinInspector) WaitForExit(pid uint32) error {
	for {
		if errors.Is(unix.Kill(int(pid), 0), unix.ESRCH) {
			return nil
		}
		if k, err := kinfo(pid); err == nil && k.Proc.P_stat == zombie {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}
