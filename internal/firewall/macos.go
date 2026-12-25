package firewall

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const macosMarkerFile = "firewall-macos.json"

var (
	globalStateRe = regexp.MustCompile(`\(State\s*=\s*(\d+)\)`)
	listAppLineRe = regexp.MustCompile(`^\s*\d+\s*:\s*(.+)$`)
)

type macosAppState uint8

const (
	appNotListed macosAppState = iota
	appBlocked
	appAllowed
)

type macosState struct {
	AddedExe bool     `json:"addedExe"`
	Rules    []string `json:"rules,omitempty"`
}

type macosManager struct {
	exe        string
	markerPath string
	run        func(args ...string) ([]byte, error)
	mu         sync.Mutex
}

func newMacOS(exe, dataDir string, run func(args ...string) ([]byte, error)) Manager {
	return &macosManager{
		exe:        exe,
		markerPath: filepath.Join(dataDir, macosMarkerFile),
		run:        run,
	}
}

func (m *macosManager) Add(port int) error {
	return m.AddNamed(Rule{Name: ProxyRule, Protocol: "TCP", Ports: []int{port}})
}

func (m *macosManager) Delete() error {
	return m.DeleteNamed(ProxyRule)
}

func (m *macosManager) AddNamed(r Rule) error {
	if m.exe == "" || r.Block {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	enabled, err := m.isEnabled()
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}

	st, err := m.load()
	if err != nil {
		return err
	}

	apps, err := m.listApps()
	if err != nil {
		return err
	}

	switch apps[m.exe] {
	case appAllowed:
		if !st.AddedExe {
			return nil
		}
	case appBlocked:
		if _, err := m.run("--unblockapp", m.exe); err != nil {
			return fmt.Errorf("firewall: unblock %q: %w", m.exe, err)
		}
		if !st.AddedExe {
			return nil
		}
	case appNotListed:
		if _, err := m.run("--add", m.exe); err != nil {
			return fmt.Errorf("firewall: add %q: %w", m.exe, err)
		}
		if _, err := m.run("--unblockapp", m.exe); err != nil {
			_, _ = m.run("--remove", m.exe)
			return fmt.Errorf("firewall: unblock %q: %w", m.exe, err)
		}
		st.AddedExe = true
	}

	if !slices.Contains(st.Rules, r.Name) {
		st.Rules = append(st.Rules, r.Name)
	}
	return m.save(st)
}

func (m *macosManager) DeleteNamed(name string) error {
	if m.exe == "" {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	st, err := m.load()
	if err != nil {
		return err
	}

	idx := slices.Index(st.Rules, name)
	if idx < 0 {
		return nil
	}
	st.Rules = slices.Delete(st.Rules, idx, idx+1)
	if len(st.Rules) > 0 {
		return m.save(st)
	}

	if st.AddedExe {
		enabled, err := m.isEnabled()
		if err != nil {
			return err
		}
		if enabled {
			if _, err := m.run("--remove", m.exe); err != nil {
				apps, listErr := m.listApps()
				if listErr != nil || apps[m.exe] != appNotListed {
					return fmt.Errorf("firewall: remove %q: %w", m.exe, err)
				}
			}
		}
	}

	return m.save(macosState{})
}

func (m *macosManager) IsPublicNetwork() (bool, error) {
	return false, nil
}

func (m *macosManager) isEnabled() (bool, error) {
	out, err := m.run("--getglobalstate")
	if err != nil {
		return false, fmt.Errorf("firewall: get global state: %w", err)
	}
	state, err := parseGlobalState(out)
	if err != nil {
		return false, err
	}
	return state >= 1, nil
}

func (m *macosManager) listApps() (map[string]macosAppState, error) {
	out, err := m.run("--listapps")
	if err != nil {
		return nil, fmt.Errorf("firewall: list apps: %w", err)
	}
	return parseListApps(out), nil
}

func (m *macosManager) load() (macosState, error) {
	var st macosState
	b, err := os.ReadFile(m.markerPath)
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return macosState{}, err
	}
	return st, nil
}

func (m *macosManager) save(st macosState) error {
	if !st.AddedExe && len(st.Rules) == 0 {
		if err := os.Remove(m.markerPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.markerPath), 0o700); err != nil {
		return err
	}
	tmp := m.markerPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.markerPath)
}

func parseGlobalState(out []byte) (int, error) {
	m := globalStateRe.FindSubmatch(out)
	if m == nil {
		return 0, fmt.Errorf("firewall: unexpected socketfilterfw --getglobalstate output: %q", strings.TrimSpace(string(out)))
	}
	state, err := strconv.Atoi(string(m[1]))
	if err != nil {
		return 0, fmt.Errorf("firewall: parse socketfilterfw state: %w", err)
	}
	return state, nil
}

func parseListApps(out []byte) map[string]macosAppState {
	apps := map[string]macosAppState{}
	var current string
	for _, line := range strings.Split(string(out), "\n") {
		if m := listAppLineRe.FindStringSubmatch(line); m != nil {
			current = strings.TrimSpace(m[1])
			if current != "" {
				apps[current] = appBlocked
			}
			continue
		}
		if current == "" {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.Contains(strings.ToLower(trimmed), "allow") {
			apps[current] = appAllowed
		}
		current = ""
	}
	return apps
}
