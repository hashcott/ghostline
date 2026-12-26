//go:build darwin

package dpi

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
)

type darwinProc struct {
	cmd    *exec.Cmd
	exited atomic.Bool
	killed atomic.Bool
}

func (p *darwinProc) PID() int     { return p.cmd.Process.Pid }
func (p *darwinProc) Exited() bool { return p.exited.Load() }

// Kill terminates the child process via os.Process.Kill (which synchronizes
// with cmd.Wait so a reaped/reused PID is never signaled). SpoofDPI
// intentionally shares ghostlined's process group so launchd cleans up the
// whole group if the daemon dies.
func (p *darwinProc) Kill() error {
	p.killed.Store(true)
	if p.cmd.Process == nil {
		return nil
	}
	err := p.cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

type darwinRunner struct {
	onUTUN func(string)
	mu     sync.Mutex
	gen    uint64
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

	r.mu.Lock()
	r.gen++
	myGen := r.gen
	r.mu.Unlock()

	p := &darwinProc{cmd: cmd}
	var onUTUN func(string)
	if r.onUTUN != nil {
		onUTUN = func(name string) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.gen == myGen && !p.killed.Load() {
				r.onUTUN(name)
			}
		}
	}
	go drainDarwinOutput(pr, onUTUN)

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
