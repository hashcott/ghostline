package updater_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/servers"
	"github.com/hashcott/ghostline/internal/testutil"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

func TestNewer(t *testing.T) {
	require.True(t, updater.Newer("0.1.0", "v0.2.0"))
	require.True(t, updater.Newer("v0.1.0", "v0.1.1"))
	require.False(t, updater.Newer("0.2.0", "v0.2.0"))
	require.False(t, updater.Newer("0.3.0", "v0.2.0"))
	require.False(t, updater.Newer("dev", "v9.0.0"))
	require.False(t, updater.Newer("0.1.0", "garbage"))
}

func TestDue(t *testing.T) {
	now := time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)
	require.True(t, updater.Due(time.Time{}, now))
	require.True(t, updater.Due(now.Add(-24*time.Hour), now))
	require.False(t, updater.Due(now.Add(-23*time.Hour), now))
}

func TestLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			{"tag_name":"v0.3.0-beta.1","html_url":"https://x/b","prerelease":true},
			{"tag_name":"v0.4.0","html_url":"https://x/d","draft":true},
			{"tag_name":"v0.2.0","html_url":"https://x/r","assets":[{"name":"SHA256SUMS","browser_download_url":"https://x/s"}]},
			{"tag_name":"v0.10.0-rc.1","html_url":"https://x/old","prerelease":true},
			{"tag_name":"garbage","html_url":"https://x/g"},
			{"tag_name":"v0.1.9","html_url":"https://x/o"}
		]`))
	}))
	defer srv.Close()
	r, err := updater.Latest(context.Background(), srv.Client(), srv.URL, false)
	require.NoError(t, err)
	require.Equal(t, updater.Release{Tag: "v0.2.0", URL: "https://x/r", Assets: map[string]string{"SHA256SUMS": "https://x/s"}}, r)

	r, err = updater.Latest(context.Background(), srv.Client(), srv.URL, true)
	require.NoError(t, err)
	require.Equal(t, "v0.10.0-rc.1", r.Tag) // semver order, not list order
	require.True(t, r.Prerelease)
}

func TestLatest_BetaChannelGetsNewerStable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			{"tag_name":"v0.7.0","html_url":"https://x/s"},
			{"tag_name":"v0.7.0-beta.3","html_url":"https://x/b","prerelease":true}
		]`))
	}))
	defer srv.Close()
	r, err := updater.Latest(context.Background(), srv.Client(), srv.URL, true)
	require.NoError(t, err)
	require.Equal(t, "v0.7.0", r.Tag, "a stable release ranks above its own betas")
	require.True(t, updater.Newer("0.7.0-beta.3", r.Tag), "a beta build is offered the stable release")
}

func TestLatest_NoStable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"tag_name":"v0.3.0-beta.1","html_url":"https://x/b","prerelease":true}]`))
	}))
	defer srv.Close()
	_, err := updater.Latest(context.Background(), srv.Client(), srv.URL, false)
	require.ErrorIs(t, err, updater.ErrNoRelease)
}

func TestLatest_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(403) }))
	defer srv.Close()
	_, err := updater.Latest(context.Background(), srv.Client(), srv.URL, false)
	require.Error(t, err)
}

func TestByTag(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/tags/v0.3.0-beta.1", r.URL.Path)
		_, _ = w.Write([]byte(`{"tag_name":"v0.3.0-beta.1","html_url":"https://x/b","prerelease":true,"assets":[{"name":"a.exe","browser_download_url":"https://x/a"}]}`))
	}))
	defer srv.Close()
	r, err := updater.ByTag(context.Background(), srv.Client(), srv.URL, "v0.3.0-beta.1")
	require.NoError(t, err)
	require.Equal(t, updater.Release{Tag: "v0.3.0-beta.1", URL: "https://x/b", Prerelease: true, Assets: map[string]string{"a.exe": "https://x/a"}}, r)
}

func TestIsPrerelease(t *testing.T) {
	require.True(t, updater.IsPrerelease("v0.3.0-beta.1"))
	require.True(t, updater.IsPrerelease("0.3.0-rc.1"))
	require.False(t, updater.IsPrerelease("v0.3.0"))
	require.False(t, updater.IsPrerelease("garbage"))
}

func serveFiles(t *testing.T, files map[string][]byte, fail map[string]bool) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail[r.URL.Path] {
			w.WriteHeader(500)
			return
		}
		b, ok := files[r.URL.Path]
		if !ok {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFetchServerList(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	data, _ := json.Marshal(servers.List{GeneratedAt: time.Unix(1, 0).UTC()})
	srv := serveFiles(t, map[string][]byte{"/s.json": data, "/s.json.sig": servers.Sign(data, priv)}, nil)
	l, raw, sig, err := updater.FetchServerList(context.Background(), srv.Client(), srv.URL+"/s.json", srv.URL+"/s.json.sig", pub)
	require.NoError(t, err)
	require.Equal(t, data, raw)
	require.NotEmpty(t, sig)
	require.True(t, l.GeneratedAt.Equal(time.Unix(1, 0)))
}

func TestFetchServerList_BadSignature(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	data := []byte(`{"servers":[]}`)
	srv := serveFiles(t, map[string][]byte{"/s.json": data, "/s.json.sig": servers.Sign(data, other)}, nil)
	_, _, _, err := updater.FetchServerList(context.Background(), srv.Client(), srv.URL+"/s.json", srv.URL+"/s.json.sig", pub)
	require.ErrorIs(t, err, servers.ErrBadSignature)
}

func TestFetchDNSCrypt_FallsBackToSecondURL(t *testing.T) {
	md := []byte("## x\nsdns://AgcAAAAAAAAADTIxNy4xNjkuMjAuMjIADWRucy5hYS5uZXQudWsKL2Rucy1xdWVyeQ\n")
	key, sig := testutil.SignMinisign(t, md)
	srv := serveFiles(t, map[string][]byte{"/b/list.md": md, "/b/list.md.minisig": sig}, map[string]bool{"/a/list.md": true})
	gotMD, gotSig, err := updater.FetchDNSCrypt(context.Background(), srv.Client(), []string{srv.URL + "/a/list.md", srv.URL + "/b/list.md"}, key)
	require.NoError(t, err)
	require.Equal(t, md, gotMD)
	require.Equal(t, sig, gotSig)
}

func TestFetchDNSCrypt_BadSignatureEverywhere(t *testing.T) {
	md := []byte("## x\n")
	key, _ := testutil.SignMinisign(t, md)
	_, badSig := testutil.SignMinisign(t, md)
	srv := serveFiles(t, map[string][]byte{"/a/l.md": md, "/a/l.md.minisig": badSig}, nil)
	_, _, err := updater.FetchDNSCrypt(context.Background(), srv.Client(), []string{srv.URL + "/a/l.md"}, key)
	require.Error(t, err)
	require.True(t, strings.Contains(err.Error(), "signature"))
}

func TestFetchSigned(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	data := []byte(`{"version":2}`)
	srv := serveFiles(t, map[string][]byte{"/a": data, "/a.sig": servers.Sign(data, priv), "/b": data, "/b.sig": servers.Sign(data, other)}, nil)
	raw, sig, err := updater.FetchSigned(context.Background(), srv.Client(), srv.URL+"/a", srv.URL+"/a.sig", pub)
	require.NoError(t, err)
	require.Equal(t, data, raw)
	require.NoError(t, servers.VerifySigned(raw, sig, pub))
	_, _, err = updater.FetchSigned(context.Background(), srv.Client(), srv.URL+"/b", srv.URL+"/b.sig", pub)
	require.ErrorIs(t, err, servers.ErrBadSignature)
	_, _, err = updater.FetchSigned(context.Background(), srv.Client(), srv.URL+"/missing", srv.URL+"/missing.sig", pub)
	require.Error(t, err)
}

func TestSummarizeNotes(t *testing.T) {
	require.Equal(t, "", updater.SummarizeNotes(""))
	require.Equal(t, "", updater.SummarizeNotes("   \n## Heading Only\n"))

	body := "## What's Changed\n" +
		"- Fix **DNS** leak with `dnscrypt`\n" +
		"* Add [macOS](https://example.com/mac) installer\n" +
		"• Support <b>HTML</b> & <script>alert(1)</script> stripping\n" +
		"- Line 4\n" +
		"- Line 5\n" +
		"- Line 6\n" +
		"- Line 7 should be dropped\n"
	got := updater.SummarizeNotes(body)
	lines := strings.Split(got, "\n")
	require.Len(t, lines, 6)
	require.Equal(t, "- Fix DNS leak with dnscrypt", lines[0])
	require.Equal(t, "- Add macOS installer", lines[1])
	require.Equal(t, "- Support HTML & alert(1) stripping", lines[2])
	require.NotContains(t, got, "<b>")
	require.NotContains(t, got, "<script>")
	require.NotContains(t, got, "What's Changed")
	require.NotContains(t, got, "Line 7")

	long := "- " + strings.Repeat("a", 700)
	truncated := updater.SummarizeNotes(long)
	require.LessOrEqual(t, len([]rune(truncated)), 600)

	// Stops before ### Downloads and skips legacy > [!IMPORTANT] callout & Full Changelog.
	withBoilerplate := "> [!IMPORTANT]\n" +
		"> **Responsible use.** Boilerplate disclaimer.\n" +
		"> - Should not appear in modal.\n\n" +
		"### What's changed in 0.9.1\n\n" +
		"- **Update dialog:** stop jumping while showing progress.\n\n" +
		"### Downloads\n\n" +
		"| Platform | File |\n" +
		"| --- | --- |\n" +
		"| Windows | `ghostline-amd64-installer.exe` |\n\n" +
		"**Full Changelog**: https://github.com/hashcott/ghostline/compare/v0.9.0...v0.9.1\n"
	require.Equal(t, "- Update dialog: stop jumping while showing progress.", updater.SummarizeNotes(withBoilerplate))
}

func TestLatest_PopulatesNotes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			{"tag_name":"v0.9.0","html_url":"https://x/r","body":"## What's Changed\n- Fix **DNS**\n- Add [macOS](https://x)\n"}
		]`))
	}))
	defer srv.Close()
	r, err := updater.Latest(context.Background(), srv.Client(), srv.URL, false)
	require.NoError(t, err)
	require.Equal(t, "- Fix DNS\n- Add macOS", r.Notes)
}

func TestInstallerAssetFor(t *testing.T) {
	require.Equal(t, "ghostline-amd64-installer.exe", brand.InstallerAssetFor("windows", "amd64", "v0.9.0-beta.6"))
	require.Equal(t, "Ghostline-0.9.0-beta.6-macos-arm64.dmg", brand.InstallerAssetFor("darwin", "arm64", "v0.9.0-beta.6"))
	require.Equal(t, "Ghostline-0.9.0-beta.6-macos-amd64.dmg", brand.InstallerAssetFor("darwin", "amd64", "v0.9.0-beta.6"))
	require.Equal(t, "", brand.InstallerAssetFor("linux", "amd64", "v0.9.0-beta.6"))
	require.Equal(t, "", brand.InstallerAssetFor("darwin", "386", "v0.9.0-beta.6"))
	require.Equal(t, "", brand.InstallerAssetFor("windows", "arm64", "v0.9.0-beta.6"))

	require.Equal(t,
		"https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/Ghostline-0.9.0-beta.6-macos-arm64.dmg",
		brand.ReleaseDownloadURL("v0.9.0-beta.6", "Ghostline-0.9.0-beta.6-macos-arm64.dmg"),
	)
}
