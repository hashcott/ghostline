package firewall

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeSocketFilterFW struct {
	state      int
	stateRaw   string
	apps       map[string]string // exe -> "Allow" | "Block"
	calls      [][]string
	failOnFlag map[string]error
}

func newFakeSocketFilterFW(state int) *fakeSocketFilterFW {
	return &fakeSocketFilterFW{
		state:      state,
		apps:       map[string]string{},
		failOnFlag: map[string]error{},
	}
}

func (f *fakeSocketFilterFW) run(args ...string) ([]byte, error) {
	f.calls = append(f.calls, slices.Clone(args))
	if len(args) == 0 {
		return nil, errors.New("missing args")
	}
	flag := args[0]
	if err := f.failOnFlag[flag]; err != nil {
		return []byte("command failed"), err
	}
	switch flag {
	case "--getglobalstate":
		if f.stateRaw != "" {
			return []byte(f.stateRaw), nil
		}
		if f.state == 0 {
			return []byte("Firewall is disabled. (State = 0)\n"), nil
		}
		return []byte("Firewall is enabled. (State = 1)\n"), nil
	case "--listapps":
		var b strings.Builder
		b.WriteString("Total number of apps = ")
		b.WriteString(strconv.Itoa(len(f.apps)))
		b.WriteString(" \n")
		i := 1
		for app, status := range f.apps {
			b.WriteString(strconv.Itoa(i))
			b.WriteString(" : ")
			b.WriteString(app)
			b.WriteString(" \n")
			if status == "Allow" {
				b.WriteString("             (Allow incoming connections)\n")
			} else {
				b.WriteString("             (Block incoming connections)\n")
			}
			i++
		}
		return []byte(b.String()), nil
	case "--add":
		if len(args) < 2 {
			return nil, errors.New("missing exe")
		}
		if _, ok := f.apps[args[1]]; !ok {
			f.apps[args[1]] = "Block"
		}
		return []byte("Application added to firewall\n"), nil
	case "--unblockapp":
		if len(args) < 2 {
			return nil, errors.New("missing exe")
		}
		f.apps[args[1]] = "Allow"
		return []byte("Incoming connection to the application is allowed\n"), nil
	case "--remove":
		if len(args) < 2 {
			return nil, errors.New("missing exe")
		}
		delete(f.apps, args[1])
		return []byte("Application removed from firewall\n"), nil
	default:
		return nil, errors.New("unexpected flag: " + flag)
	}
}

func (f *fakeSocketFilterFW) hasFlag(flag string) bool {
	for _, c := range f.calls {
		if len(c) > 0 && c[0] == flag {
			return true
		}
	}
	return false
}

func (f *fakeSocketFilterFW) countFlag(flag string) int {
	n := 0
	for _, c := range f.calls {
		if len(c) > 0 && c[0] == flag {
			n++
		}
	}
	return n
}

func TestMacOSFirewall_OffIsNoopAndKeepsPreexisting(t *testing.T) {
	const exe = "/Library/Application Support/Ghostline/bin/ghostlined"

	t.Run("firewall disabled is a noop", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(0)
		m := newMacOS(exe, dataDir, fw.run)

		require.NoError(t, m.Add(8080))
		require.NoError(t, m.Delete())
		require.NoError(t, m.AddNamed(Rule{Name: RuleDNSTCP, Protocol: "TCP", Ports: []int{53, 853}}))
		require.NoError(t, m.DeleteNamed(RuleDNSTCP))

		require.False(t, fw.hasFlag("--add"))
		require.False(t, fw.hasFlag("--unblockapp"))
		require.False(t, fw.hasFlag("--remove"))
		_, err := os.Stat(filepath.Join(dataDir, "firewall-macos.json"))
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("preexisting allow entry is kept on delete", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(1)
		fw.apps[exe] = "Allow"
		m := newMacOS(exe, dataDir, fw.run)

		require.NoError(t, m.Add(8080))
		require.False(t, fw.hasFlag("--add"))
		require.False(t, fw.hasFlag("--unblockapp"))
		_, err := os.Stat(filepath.Join(dataDir, "firewall-macos.json"))
		require.ErrorIs(t, err, os.ErrNotExist)

		require.NoError(t, m.Delete())
		require.False(t, fw.hasFlag("--remove"))
		require.Equal(t, "Allow", fw.apps[exe])
	})
}

func TestMacOSFirewall_AddAndDeleteLifecycle(t *testing.T) {
	const exe = "/Library/Application Support/Ghostline/bin/ghostlined"

	t.Run("add persists marker and delete survives restart", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(1)
		m := newMacOS(exe, dataDir, fw.run)

		require.NoError(t, m.Add(8080))
		require.Equal(t, 1, fw.countFlag("--add"))
		require.Equal(t, 1, fw.countFlag("--unblockapp"))
		require.Equal(t, "Allow", fw.apps[exe])

		markerPath := filepath.Join(dataDir, "firewall-macos.json")
		_, err := os.Stat(markerPath)
		require.NoError(t, err)

		// Simulate daemon restart: a fresh manager reads the marker file.
		restarted := newMacOS(exe, dataDir, fw.run)
		require.NoError(t, restarted.Delete())
		require.Equal(t, 1, fw.countFlag("--remove"))
		_, ok := fw.apps[exe]
		require.False(t, ok)

		_, err = os.Stat(markerPath)
		require.ErrorIs(t, err, os.ErrNotExist)

		// Removing again is a no-op.
		require.NoError(t, restarted.Delete())
		require.Equal(t, 1, fw.countFlag("--remove"))
	})

	t.Run("named rules reference count exe and ignore block rules", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(1)
		m := newMacOS(exe, dataDir, fw.run)

		require.NoError(t, m.Add(8080))
		require.NoError(t, m.AddNamed(Rule{Name: RuleDNSTCP, Protocol: "TCP", Ports: []int{53, 853}}))
		require.NoError(t, m.AddNamed(BlockPublicRule))
		require.Equal(t, 1, fw.countFlag("--add"))
		require.Equal(t, 1, fw.countFlag("--unblockapp"))

		// Deleting one rule keeps exe allowed while the other rule remains.
		require.NoError(t, m.Delete())
		require.Equal(t, 0, fw.countFlag("--remove"))
		require.Equal(t, "Allow", fw.apps[exe])

		// Deleting the ignored block rule does not remove exe.
		require.NoError(t, m.DeleteNamed(RuleBlockPublic))
		require.Equal(t, 0, fw.countFlag("--remove"))

		// Deleting the last active rule removes exe and cleans up the marker.
		require.NoError(t, m.DeleteNamed(RuleDNSTCP))
		require.Equal(t, 1, fw.countFlag("--remove"))
		_, err := os.Stat(filepath.Join(dataDir, "firewall-macos.json"))
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("is public network always false", func(t *testing.T) {
		m := newMacOS(exe, t.TempDir(), newFakeSocketFilterFW(1).run)
		pub, err := m.IsPublicNetwork()
		require.NoError(t, err)
		require.False(t, pub)
	})
}

func TestMacOSFirewall_EmptyExeIsNoop(t *testing.T) {
	dataDir := t.TempDir()
	fw := newFakeSocketFilterFW(1)
	m := newMacOS("", dataDir, fw.run)

	require.NoError(t, m.Add(8080))
	require.NoError(t, m.AddNamed(Rule{Name: RuleDNSTCP, Protocol: "TCP", Ports: []int{53}}))
	require.NoError(t, m.DeleteNamed(RuleDNSTCP))
	require.NoError(t, m.Delete())
	require.Empty(t, fw.calls)

	pub, err := m.IsPublicNetwork()
	require.NoError(t, err)
	require.False(t, pub)

	_, err = os.Stat(filepath.Join(dataDir, "firewall-macos.json"))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestMacOSFirewall_ErrorsAndEdgeCases(t *testing.T) {
	const exe = "/Library/Application Support/Ghostline/bin/ghostlined"

	t.Run("unexpected globalstate output returns error", func(t *testing.T) {
		fw := newFakeSocketFilterFW(1)
		fw.stateRaw = "garbled output"
		m := newMacOS(exe, t.TempDir(), fw.run)
		require.Error(t, m.Add(8080))
	})

	t.Run("remove succeeds if app already missing", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(1)
		m := newMacOS(exe, dataDir, fw.run)
		require.NoError(t, m.Add(8080))

		// User manually removed exe from firewall before Ghostline cleans up.
		delete(fw.apps, exe)
		fw.failOnFlag["--remove"] = errors.New("not found")
		require.NoError(t, m.Delete())
		_, err := os.Stat(filepath.Join(dataDir, "firewall-macos.json"))
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("remove error while app still listed preserves marker", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(1)
		m := newMacOS(exe, dataDir, fw.run)
		require.NoError(t, m.Add(8080))

		fw.failOnFlag["--remove"] = errors.New("permission denied")
		require.Error(t, m.Delete())
		_, err := os.Stat(filepath.Join(dataDir, "firewall-macos.json"))
		require.NoError(t, err)
	})

	t.Run("preexisting blocked entry is unblocked without marking for removal", func(t *testing.T) {
		dataDir := t.TempDir()
		fw := newFakeSocketFilterFW(1)
		fw.apps[exe] = "Block"
		m := newMacOS(exe, dataDir, fw.run)

		require.NoError(t, m.Add(8080))
		require.Equal(t, "Allow", fw.apps[exe])
		require.NoError(t, m.Delete())
		require.False(t, fw.hasFlag("--remove"))
	})
}
