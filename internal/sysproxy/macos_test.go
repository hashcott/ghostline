package sysproxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/model"
	"github.com/stretchr/testify/require"
)

type fakeMacOSAPI struct {
	mu       sync.Mutex
	services []string
	state    map[string]model.MacOSServiceProxy
	getErr   map[string]error
	setErr   error
	restErr  map[string]error
	swallow  bool
	setCalls []string
	restores map[string]model.MacOSServiceProxy
}

func newFakeMacOSAPI(services []string, initial map[string]model.MacOSServiceProxy) *fakeMacOSAPI {
	cp := make(map[string]model.MacOSServiceProxy, len(initial))
	for k, v := range initial {
		cp[k] = v
	}
	return &fakeMacOSAPI{
		services: services,
		state:    cp,
		getErr:   map[string]error{},
		restErr:  map[string]error{},
		restores: map[string]model.MacOSServiceProxy{},
	}
}

func (f *fakeMacOSAPI) ActiveServices() ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.services), nil
}

func (f *fakeMacOSAPI) Get(service string) (model.MacOSServiceProxy, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.getErr[service]; err != nil {
		return model.MacOSServiceProxy{}, err
	}
	return f.state[service], nil
}

func (f *fakeMacOSAPI) Set(service, host string, port int, bypass []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setCalls = append(f.setCalls, fmt.Sprintf("%s=%s:%d", service, host, port))
	if f.setErr != nil {
		return f.setErr
	}
	if !f.swallow {
		entry := model.MacOSProxyEntry{Enabled: true, Server: host, Port: port}
		s := f.state[service]
		s.Web = entry
		s.SecureWeb = entry
		s.SOCKS = entry
		s.AutoProxy.Enabled = false
		s.Bypass = slices.Clone(bypass)
		f.state[service] = s
	}
	return nil
}

func (f *fakeMacOSAPI) Restore(service string, saved model.MacOSServiceProxy) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.restErr[service]; err != nil {
		return err
	}
	f.restores[service] = saved
	f.state[service] = saved
	return nil
}

type fakeCmdRun struct {
	mu    sync.Mutex
	out   map[string]string
	err   map[string]error
	calls []string
}

func (f *fakeCmdRun) run(stdin, name string, args ...string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := name
	if len(args) > 0 {
		key += " " + strings.Join(args, " ")
	}
	if stdin != "" {
		key += " < " + strings.TrimSpace(stdin)
	}
	f.calls = append(f.calls, key)
	if err, ok := f.err[key]; ok {
		return "", err
	}
	out, ok := f.out[key]
	if !ok {
		return "", fmt.Errorf("unexpected command: %s", key)
	}
	return out, nil
}

func addFakeSCService(out map[string]string, id, name, typ, subtype, device string) {
	listKey := "/usr/sbin/scutil < list Setup:/Network/Service/[^/]+/Interface"
	out[listKey] += fmt.Sprintf("  subKey [0] = Setup:/Network/Service/%s/Interface\n", id)
	showBase := "/usr/sbin/scutil < show Setup:/Network/Service/" + id
	out[showBase] = fmt.Sprintf("<dictionary> {\n  UserDefinedName : %s\n}\n", name)
	iface := "<dictionary> {\n"
	if device != "" {
		iface += "  DeviceName : " + device + "\n"
	}
	if subtype != "" {
		iface += "  SubType : " + subtype + "\n"
	}
	iface += "  Type : " + typ + "\n}\n"
	out[showBase+"/Interface"] = iface
}

func setFakeServiceProxyOutputs(out map[string]string, svc string, p model.MacOSServiceProxy) {
	yn := func(b bool) string {
		if b {
			return "Yes"
		}
		return "No"
	}
	entry := func(e model.MacOSProxyEntry) string {
		return fmt.Sprintf("Enabled: %s\nServer: %s\nPort: %d\nAuthenticated Proxy Enabled: 0\n", yn(e.Enabled), e.Server, e.Port)
	}
	out["/usr/sbin/networksetup -getwebproxy "+svc] = entry(p.Web)
	out["/usr/sbin/networksetup -getsecurewebproxy "+svc] = entry(p.SecureWeb)
	out["/usr/sbin/networksetup -getsocksfirewallproxy "+svc] = entry(p.SOCKS)
	u := p.AutoProxy.URL
	if u == "" {
		u = "(null)"
	}
	out["/usr/sbin/networksetup -getautoproxyurl "+svc] = fmt.Sprintf("URL: %s\nEnabled: %s\n", u, yn(p.AutoProxy.Enabled))
	if len(p.Bypass) == 0 {
		out["/usr/sbin/networksetup -getproxybypassdomains "+svc] = "\n"
	} else {
		out["/usr/sbin/networksetup -getproxybypassdomains "+svc] = strings.Join(p.Bypass, "\n") + "\n"
	}
}

func TestMacOSProxy_SnapshotAndExisting(t *testing.T) {
	out := map[string]string{
		"/usr/sbin/networksetup -listnetworkserviceorder": `An asterisk (*) denotes that a network service is disabled.
(1) Wi-Fi
(Hardware Port: Wi-Fi, Device: en0)

(*) Old LAN
(Hardware Port: Ethernet, Device: en3)

(2) Corp VPN
(Hardware Port: com.example.vpn, Device: )

(3) IPSec VPN
(Hardware Port: IPSec, Device: )

(4) L2TP VPN
(Hardware Port: L2TP, Device: )

(5) Ethernet
(Hardware Port: USB LAN, Device: en4)

(6) Crash Leftover
(Hardware Port: Thunderbolt Bridge, Device: bridge0)
`,
	}
	addFakeSCService(out, "ID-WIFI", "Wi-Fi", "Ethernet", "", "en0")
	addFakeSCService(out, "ID-VPN1", "Corp VPN", "VPN", "com.example.vpn", "")
	addFakeSCService(out, "ID-VPN2", "IPSec VPN", "IPSec", "", "")
	addFakeSCService(out, "ID-VPN3", "L2TP VPN", "PPP", "L2TP", "")
	addFakeSCService(out, "ID-ETH", "Ethernet", "Ethernet", "", "en4")
	addFakeSCService(out, "ID-LEFT", "Crash Leftover", "Ethernet", "", "bridge0")

	wifiOrig := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.1", Port: 3128},
		SecureWeb: model.MacOSProxyEntry{Enabled: false, Server: "10.0.0.2", Port: 8443},
		SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.3", Port: 1080},
		AutoProxy: model.MacOSAutoProxy{Enabled: true, URL: "http://wpad.local/proxy.pac"},
		Bypass:    []string{"localhost", "*.corp"},
	}
	ethOrig := model.MacOSServiceProxy{
		Web: model.MacOSProxyEntry{Enabled: false, Server: "192.168.1.99", Port: 8888},
	}
	leftover := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SecureWeb: model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		Bypass:    BypassMacOS(),
	}
	setFakeServiceProxyOutputs(out, "Wi-Fi", wifiOrig)
	setFakeServiceProxyOutputs(out, "Ethernet", ethOrig)
	setFakeServiceProxyOutputs(out, "Crash Leftover", leftover)

	runner := &fakeCmdRun{out: out}
	b := newMacOS(&networkSetupProxy{run: runner.run}, time.Second)

	snap, err := b.Snapshot("127.0.0.1:8080")
	require.NoError(t, err)
	require.Equal(t, "macos", snap.Backend)
	require.NotNil(t, snap.MacOS)
	require.Len(t, snap.MacOS.Services, 3)
	require.NotContains(t, snap.MacOS.Services, "Old LAN")
	require.NotContains(t, snap.MacOS.Services, "Corp VPN")
	require.NotContains(t, snap.MacOS.Services, "IPSec VPN")
	require.NotContains(t, snap.MacOS.Services, "L2TP VPN")
	require.Equal(t, wifiOrig, snap.MacOS.Services["Wi-Fi"])
	require.Equal(t, ethOrig, snap.MacOS.Services["Ethernet"])
	// Crash leftover must be stored as disabled state instead of ours.
	require.Equal(t, model.MacOSServiceProxy{}, snap.MacOS.Services["Crash Leftover"])

	// Existing detects enabled proxy server and PAC URL.
	srv, pac, has := b.Existing(snap)
	require.True(t, has)
	require.Equal(t, "10.0.0.1:3128", srv)
	require.Equal(t, "http://wpad.local/proxy.pac", pac)

	// Existing ignores disabled entries even if server/URL is populated.
	disabledOnly := Snapshot{
		Backend: "macos",
		MacOS: &model.MacOSProxy{
			Services: map[string]model.MacOSServiceProxy{
				"Ethernet": {
					Web:       model.MacOSProxyEntry{Enabled: false, Server: "10.0.0.1", Port: 3128},
					AutoProxy: model.MacOSAutoProxy{Enabled: false, URL: "http://wpad/x.pac"},
				},
			},
		},
	}
	srv, pac, has = b.Existing(disabledOnly)
	require.False(t, has)
	require.Empty(t, srv)
	require.Empty(t, pac)
}

func TestMacOSProxy_ApplyReadsBackAndFailsOnError(t *testing.T) {
	// 1. Apply sets web, secureweb, socks, and BypassMacOS() on every managed service and verifies read-back.
	api := newFakeMacOSAPI([]string{"Wi-Fi", "Ethernet"}, map[string]model.MacOSServiceProxy{
		"Wi-Fi":    {},
		"Ethernet": {},
	})
	b := newMacOS(api, time.Second)
	require.NoError(t, b.Apply("127.0.0.1:8080"))

	wantEntry := model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080}
	for _, svc := range []string{"Wi-Fi", "Ethernet"} {
		got := api.state[svc]
		require.Equal(t, wantEntry, got.Web)
		require.Equal(t, wantEntry, got.SecureWeb)
		require.Equal(t, wantEntry, got.SOCKS)
		require.Equal(t, BypassMacOS(), got.Bypass)
	}
	ours, err := b.IsOurs("127.0.0.1:8080")
	require.NoError(t, err)
	require.True(t, ours)

	// 2. Read-back does not match addr -> ErrNotApplied.
	swallowAPI := newFakeMacOSAPI([]string{"Wi-Fi"}, map[string]model.MacOSServiceProxy{"Wi-Fi": {}})
	swallowAPI.swallow = true
	err = newMacOS(swallowAPI, time.Second).Apply("127.0.0.1:8080")
	require.ErrorIs(t, err, ErrNotApplied)

	// 3. networksetup prints "** Error" with exit 0 -> fails.
	out := map[string]string{
		"/usr/sbin/networksetup -listnetworkserviceorder": "(1) Wi-Fi\n(Hardware Port: Wi-Fi, Device: en0)\n",
		"/usr/sbin/scutil < list Setup:/Network/Service/[^/]+/Interface": "  subKey [0] = Setup:/Network/Service/ID1/Interface\n",
		"/usr/sbin/scutil < show Setup:/Network/Service/ID1/Interface": "<dictionary> {\n  DeviceName : en0\n  Type : Ethernet\n}\n",
		"/usr/sbin/scutil < show Setup:/Network/Service/ID1":           "<dictionary> {\n  UserDefinedName : Wi-Fi\n}\n",
		"/usr/sbin/networksetup -setwebproxy Wi-Fi 127.0.0.1 8080":    "** Error: Unable to commit settings.\n",
	}
	runner := &fakeCmdRun{out: out}
	err = newMacOS(&networkSetupProxy{run: runner.run}, time.Second).Apply("127.0.0.1:8080")
	require.Error(t, err)
	require.Contains(t, err.Error(), "Error")
}

func TestMacOSProxy_RestoreIfOursKeepsUserChange(t *testing.T) {
	// Test via networkSetupProxy for "Empty" bypass clearing and full restore commands.
	out := map[string]string{
		"/usr/sbin/networksetup -listnetworkserviceorder": "(1) Wi-Fi\n(Hardware Port: Wi-Fi, Device: en0)\n\n(2) Ethernet\n(Hardware Port: Ethernet, Device: en1)\n",
		"/usr/sbin/scutil < list Setup:/Network/Service/[^/]+/Interface": "  subKey [0] = Setup:/Network/Service/ID1/Interface\n  subKey [1] = Setup:/Network/Service/ID2/Interface\n",
		"/usr/sbin/scutil < show Setup:/Network/Service/ID1/Interface": "<dictionary> {\n  DeviceName : en0\n  Type : Ethernet\n}\n",
		"/usr/sbin/scutil < show Setup:/Network/Service/ID1":           "<dictionary> {\n  UserDefinedName : Wi-Fi\n}\n",
		"/usr/sbin/scutil < show Setup:/Network/Service/ID2/Interface": "<dictionary> {\n  DeviceName : en1\n  Type : Ethernet\n}\n",
		"/usr/sbin/scutil < show Setup:/Network/Service/ID2":           "<dictionary> {\n  UserDefinedName : Ethernet\n}\n",
	}
	oursProxy := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SecureWeb: model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		Bypass:    BypassMacOS(),
	}
	userChanged := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "10.9.9.9", Port: 9999},
		SecureWeb: model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
	}
	setFakeServiceProxyOutputs(out, "Wi-Fi", oursProxy)
	setFakeServiceProxyOutputs(out, "Ethernet", userChanged)
	// Expected restore commands ONLY for Wi-Fi (Ethernet was changed by user).
	out["/usr/sbin/networksetup -setwebproxystate Wi-Fi off"] = ""
	out["/usr/sbin/networksetup -setsecurewebproxystate Wi-Fi off"] = ""
	out["/usr/sbin/networksetup -setsocksfirewallproxystate Wi-Fi off"] = ""
	out["/usr/sbin/networksetup -setautoproxystate Wi-Fi off"] = ""
	out["/usr/sbin/networksetup -setproxybypassdomains Wi-Fi Empty"] = ""

	runner := &fakeCmdRun{out: out}
	b := newMacOS(&networkSetupProxy{run: runner.run}, time.Second)
	snap := Snapshot{
		Backend: "macos",
		MacOS: &model.MacOSProxy{
			Services: map[string]model.MacOSServiceProxy{
				"Wi-Fi":    {},
				"Ethernet": {},
			},
		},
	}
	restored, err := b.RestoreIfOurs("127.0.0.1:8080", snap)
	require.NoError(t, err)
	require.True(t, restored)
	require.Contains(t, runner.calls, "/usr/sbin/networksetup -setproxybypassdomains Wi-Fi Empty")
	for _, c := range runner.calls {
		require.NotContains(t, c, "-setwebproxy Ethernet")
		require.NotContains(t, c, "-setwebproxystate Ethernet")
	}

	// Restores when current state is unreadable.
	orig := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.1", Port: 3128},
		AutoProxy: model.MacOSAutoProxy{Enabled: true, URL: "http://pac.local/p.pac"},
		Bypass:    []string{"*.local"},
	}
	api := newFakeMacOSAPI([]string{"Wi-Fi"}, map[string]model.MacOSServiceProxy{"Wi-Fi": oursProxy})
	api.getErr["Wi-Fi"] = errors.New("unreadable")
	b2 := newMacOS(api, time.Second)
	restored, err = b2.RestoreIfOurs("127.0.0.1:8080", Snapshot{
		Backend: "macos",
		MacOS:   &model.MacOSProxy{Services: map[string]model.MacOSServiceProxy{"Wi-Fi": orig}},
	})
	require.NoError(t, err)
	require.True(t, restored)
	require.Equal(t, orig, api.state["Wi-Fi"])
}

func TestMacOSProxy_Info(t *testing.T) {
	b := newMacOS(nil, time.Second)
	require.Equal(t, Info{Desktop: "", Supported: true}, b.Info())
}

func TestMacOSProxy_SnapshotJSONRoundTrip(t *testing.T) {
	orig := model.ProxySnapshot{
		Backend: "macos",
		MacOS: &model.MacOSProxy{
			Services: map[string]model.MacOSServiceProxy{
				"Wi-Fi": {
					Web:       model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.1", Port: 3128},
					SecureWeb: model.MacOSProxyEntry{Enabled: false},
					SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.2", Port: 1080},
					AutoProxy: model.MacOSAutoProxy{Enabled: true, URL: "http://wpad/x.pac"},
					Bypass:    BypassMacOS(),
				},
			},
		},
	}
	raw, err := json.Marshal(orig)
	require.NoError(t, err)
	var decoded model.ProxySnapshot
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, orig, decoded)
}

func TestMacOSProxy_Bypass(t *testing.T) {
	require.Equal(t, []string{
		"localhost", "127.0.0.0/8", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "*.local", "169.254/16",
	}, BypassMacOS())
}

func TestMacOSProxy_Watch(t *testing.T) {
	api := newFakeMacOSAPI([]string{"Wi-Fi"}, map[string]model.MacOSServiceProxy{"Wi-Fi": {}})
	b := newMacOS(api, 10*time.Millisecond)

	changed := make(chan struct{}, 4)
	stop, err := b.Watch(func() { changed <- struct{}{} })
	require.NoError(t, err)
	defer stop()

	// No change yet: should not fire.
	select {
	case <-changed:
		t.Fatal("unexpected change notification before state changed")
	case <-time.After(35 * time.Millisecond):
	}

	// Mutate proxy state: should fire.
	require.NoError(t, b.Apply("127.0.0.1:8080"))
	select {
	case <-changed:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("expected change notification after Apply")
	}
}

func TestMacOSProxy_RestoreIfOursContinuesAfterError(t *testing.T) {
	oursProxy := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SecureWeb: model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		Bypass:    BypassMacOS(),
	}
	origEth := model.MacOSServiceProxy{Web: model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.1", Port: 3128}}
	origWiFi := model.MacOSServiceProxy{Bypass: []string{"*.local"}}

	api := newFakeMacOSAPI([]string{"Ethernet", "Wi-Fi"}, map[string]model.MacOSServiceProxy{
		"Ethernet": oursProxy,
		"Wi-Fi":    oursProxy,
	})
	api.restErr["Ethernet"] = errors.New("service locked")

	restored, err := newMacOS(api, time.Second).RestoreIfOurs("127.0.0.1:8080", Snapshot{
		Backend: "macos",
		MacOS: &model.MacOSProxy{
			Services: map[string]model.MacOSServiceProxy{
				"Ethernet": origEth,
				"Wi-Fi":    origWiFi,
			},
		},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "Ethernet")
	require.ErrorContains(t, err, "service locked")
	require.True(t, restored)
	require.Equal(t, origWiFi, api.state["Wi-Fi"])
	require.Equal(t, oursProxy, api.state["Ethernet"])
}

func TestMacOSProxy_ActiveServicesFailClosed(t *testing.T) {
	// 1. Empty scutil output fails closed instead of returning unmanaged/VPN services.
	emptySCOut := map[string]string{
		"/usr/sbin/networksetup -listnetworkserviceorder":             "(1) Wi-Fi\n(Hardware Port: Wi-Fi, Device: en0)\n\n(2) Corp VPN\n(Hardware Port: com.example.vpn, Device: )\n",
		"/usr/sbin/scutil < list Setup:/Network/Service/[^/]+/Interface": "",
	}
	_, err := (&networkSetupProxy{run: (&fakeCmdRun{out: emptySCOut}).run}).ActiveServices()
	require.Error(t, err)
	require.ErrorContains(t, err, "scutil")

	// 2. Duplicate-named services stay unmatched and are skipped instead of failing open on VPNs.
	dupOut := map[string]string{
		"/usr/sbin/networksetup -listnetworkserviceorder": `(1) Wi-Fi
(Hardware Port: Wi-Fi, Device: en0)

(2) Dup
(Hardware Port: com.example.vpn, Device: )

(3) Dup
(Hardware Port: Ethernet, Device: en4)
`,
	}
	addFakeSCService(dupOut, "ID-WIFI", "Wi-Fi", "Ethernet", "", "en0")
	addFakeSCService(dupOut, "ID-DUP-VPN", "Dup", "VPN", "com.example.vpn", "")
	addFakeSCService(dupOut, "ID-DUP-ETH", "Dup", "Ethernet", "", "en4")

	svcs, err := (&networkSetupProxy{run: (&fakeCmdRun{out: dupOut}).run}).ActiveServices()
	require.NoError(t, err)
	require.Equal(t, []string{"Wi-Fi"}, svcs)
}

func TestMacOSProxy_AutoProxyBreaksIsOursAndLeftover(t *testing.T) {
	oursWithPAC := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SecureWeb: model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		SOCKS:     model.MacOSProxyEntry{Enabled: true, Server: "127.0.0.1", Port: 8080},
		AutoProxy: model.MacOSAutoProxy{Enabled: true, URL: "http://user.local/proxy.pac"},
	}

	// 1. IsOurs is false if AutoProxy remains enabled, so RestoreIfOurs keeps the user's PAC.
	api := newFakeMacOSAPI([]string{"Wi-Fi"}, map[string]model.MacOSServiceProxy{"Wi-Fi": oursWithPAC})
	b := newMacOS(api, time.Second)
	ours, err := b.IsOurs("127.0.0.1:8080")
	require.NoError(t, err)
	require.False(t, ours)

	restored, err := b.RestoreIfOurs("127.0.0.1:8080", Snapshot{
		Backend: "macos",
		MacOS:   &model.MacOSProxy{Services: map[string]model.MacOSServiceProxy{"Wi-Fi": {}}},
	})
	require.NoError(t, err)
	require.False(t, restored)
	require.Equal(t, oursWithPAC, api.state["Wi-Fi"])
	require.Empty(t, api.restores)

	// 2. Snapshot keeps a service with an active PAC URL rather than discarding it as a crash leftover.
	snap, err := b.Snapshot("127.0.0.1:8080")
	require.NoError(t, err)
	require.Equal(t, oursWithPAC, snap.MacOS.Services["Wi-Fi"])
}

func TestMacOSProxy_ApplyRollsBackPartialWrite(t *testing.T) {
	origEth := model.MacOSServiceProxy{
		Web:    model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.1", Port: 3128},
		Bypass: []string{"*.corp"},
	}
	origWiFi := model.MacOSServiceProxy{
		Web:       model.MacOSProxyEntry{Enabled: true, Server: "10.0.0.2", Port: 8081},
		AutoProxy: model.MacOSAutoProxy{Enabled: true, URL: "http://pac.local/p.pac"},
		Bypass:    []string{"localhost", "*.local"},
	}

	t.Run("partial failure on second service rolls back both services", func(t *testing.T) {
		base := newFakeMacOSAPI([]string{"Ethernet", "Wi-Fi"}, map[string]model.MacOSServiceProxy{
			"Ethernet": origEth,
			"Wi-Fi":    origWiFi,
		})
		api := &partialSetMacOSAPI{
			fakeMacOSAPI: base,
			failService:  "Wi-Fi",
			failErr:      errors.New("setsecurewebproxy failed"),
		}
		err := newMacOS(api, time.Second).Apply("127.0.0.1:8080")
		require.ErrorContains(t, err, "setsecurewebproxy failed")
		require.Equal(t, origEth, api.state["Ethernet"])
		require.Equal(t, origWiFi, api.state["Wi-Fi"])
		require.Equal(t, origEth, api.restores["Ethernet"])
		require.Equal(t, origWiFi, api.restores["Wi-Fi"])
	})

	t.Run("networksetup partial Set triggers restore commands", func(t *testing.T) {
		out := map[string]string{
			"/usr/sbin/networksetup -listnetworkserviceorder":                       "(1) Wi-Fi\n(Hardware Port: Wi-Fi, Device: en0)\n",
			"/usr/sbin/scutil < list Setup:/Network/Service/[^/]+/Interface":        "  subKey [0] = Setup:/Network/Service/ID1/Interface\n",
			"/usr/sbin/scutil < show Setup:/Network/Service/ID1/Interface":          "<dictionary> {\n  DeviceName : en0\n  Type : Ethernet\n}\n",
			"/usr/sbin/scutil < show Setup:/Network/Service/ID1":                    "<dictionary> {\n  UserDefinedName : Wi-Fi\n}\n",
			"/usr/sbin/networksetup -setwebproxy Wi-Fi 127.0.0.1 8080":              "",
			"/usr/sbin/networksetup -setwebproxy Wi-Fi 10.0.0.2 8081":               "",
			"/usr/sbin/networksetup -setsecurewebproxystate Wi-Fi off":              "",
			"/usr/sbin/networksetup -setsocksfirewallproxystate Wi-Fi off":          "",
			"/usr/sbin/networksetup -setautoproxyurl Wi-Fi http://pac.local/p.pac":  "",
			"/usr/sbin/networksetup -setproxybypassdomains Wi-Fi localhost *.local": "",
		}
		setFakeServiceProxyOutputs(out, "Wi-Fi", origWiFi)
		runner := &fakeCmdRun{
			out: out,
			err: map[string]error{
				"/usr/sbin/networksetup -setsecurewebproxy Wi-Fi 127.0.0.1 8080": errors.New("exit status 4"),
			},
		}
		err := newMacOS(&networkSetupProxy{run: runner.run}, time.Second).Apply("127.0.0.1:8080")
		require.ErrorContains(t, err, "-setsecurewebproxy")
		require.Contains(t, runner.calls, "/usr/sbin/networksetup -setwebproxy Wi-Fi 10.0.0.2 8081")
		require.Contains(t, runner.calls, "/usr/sbin/networksetup -setsecurewebproxystate Wi-Fi off")
		require.Contains(t, runner.calls, "/usr/sbin/networksetup -setsocksfirewallproxystate Wi-Fi off")
		require.Contains(t, runner.calls, "/usr/sbin/networksetup -setautoproxyurl Wi-Fi http://pac.local/p.pac")
		require.Contains(t, runner.calls, "/usr/sbin/networksetup -setproxybypassdomains Wi-Fi localhost *.local")
	})

	t.Run("read-back failure rolls back all applied services", func(t *testing.T) {
		api := newFakeMacOSAPI([]string{"Ethernet", "Wi-Fi"}, map[string]model.MacOSServiceProxy{
			"Ethernet": origEth,
			"Wi-Fi":    origWiFi,
		})
		api.swallow = true
		err := newMacOS(api, time.Second).Apply("127.0.0.1:8080")
		require.ErrorIs(t, err, ErrNotApplied)
		require.Equal(t, origEth, api.restores["Ethernet"])
		require.Equal(t, origWiFi, api.restores["Wi-Fi"])
	})
}

type partialSetMacOSAPI struct {
	*fakeMacOSAPI
	failService string
	failErr     error
}

func (p *partialSetMacOSAPI) Set(service, host string, port int, bypass []string) error {
	if service == p.failService {
		p.mu.Lock()
		p.setCalls = append(p.setCalls, fmt.Sprintf("%s=%s:%d(partial)", service, host, port))
		s := p.state[service]
		// Simulate -setwebproxy succeeding before -setsecurewebproxy fails.
		s.Web = model.MacOSProxyEntry{Enabled: true, Server: host, Port: port}
		p.state[service] = s
		p.mu.Unlock()
		return p.failErr
	}
	return p.fakeMacOSAPI.Set(service, host, port, bypass)
}
