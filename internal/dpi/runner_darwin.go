//go:build darwin

package dpi

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync/atomic"
	"syscall"
)

type darwinProc struct {
	cmd    *exec.Cmd
	exited atomic.Bool
}

func (p *darwinProc) PID() int     { return p.cmd.Process.Pid }
func (p *darwinProc) Exited() bool { return p.exited.Load() }

// Kill sends SIGKILL to the child process PID (not a process group, since
// SpoofDPI intentionally shares ghostlined's process group so launchd cleans
// up the whole group if the daemon dies).
func (p *darwinProc) Kill() error {
	if p.cmd.Process == nil {
		return nil
	}
	err := syscall.Kill(p.cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

type darwinRunner struct {
	onUTUN func(string)
}

// NewDarwinRunner starts SpoofDPI in the daemon's own process group (no
// Setpgid), captures its combined stdout/stderr to parse the reported utun
// interface once (stripping ANSI escapes), and continuously drains the pipe
// until EOF so the child never blocks on a full pipe buffer.
func NewDarwinRunner(onUTUN func(string)) Runner {
	return &darwinRunner{onUTUN: onUTUN}
}

func (r *darwinRunner) Start(exe string, args []string, dir string) (Process, error) {
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return nil, err
	}
	_ = pw.Close()

	go drainDarwinOutput(pr, r.onUTUN)

	p := &darwinProc{cmd: cmd}
	go func() {
		_ = cmd.Wait()
		p.exited.Store(true)
	}()
	return p, nil
}

func drainDarwinOutput(r io.ReadCloser, onUTUN func(string)) {
	defer r.Close()
	if onUTUN != nil {
		br := bufio.NewReader(r)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				if utun, ok := parseUTUNLine(line); ok {
					onUTUN(utun)
					break
				}
			}
			if err != nil {
				return
			}
		}
		_, _ = io.Copy(io.Discard, br)
		return
	}
	_, _ = io.Copy(io.Discard, r)
}
