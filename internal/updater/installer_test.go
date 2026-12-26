package updater_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/hashcott/ghostline/internal/servers"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

const asset = "ghostline-amd64-installer.exe"

// release serves an installer, SHA256SUMS listing it (and the portable
// zip of v0.3.0) and the signature of SHA256SUMS.
func release(t *testing.T, priv ed25519.PrivateKey, installer []byte, edit func(sums []byte) []byte) updater.Release {
	sum := sha256.Sum256(installer)
	sums := []byte(hex.EncodeToString(sum[:]) + "  " + asset + "\n" +
		"0000000000000000000000000000000000000000000000000000000000000000  Ghostline-0.3.0-portable.zip\n")
	sig := servers.Sign(sums, priv)
	if edit != nil {
		sums = edit(sums)
	}
	srv := serveFiles(t, map[string][]byte{"/i.exe": installer, "/SHA256SUMS": sums, "/SHA256SUMS.sig": sig}, nil)
	return updater.Release{Tag: "v0.3.0", Assets: map[string]string{
		asset:            srv.URL + "/i.exe",
		"SHA256SUMS":     srv.URL + "/SHA256SUMS",
		"SHA256SUMS.sig": srv.URL + "/SHA256SUMS.sig",
	}}
}

func TestDownloadInstaller(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	body := []byte("MZ installer bytes")
	r := release(t, priv, body, nil)
	dir := t.TempDir()
	path, err := updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, dir)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, asset), path)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, body, got)
}

func TestDownloadInstaller_BadSignature(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	r := release(t, priv, []byte("MZ"), func(s []byte) []byte { return append(s, '\n') })
	_, err := updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, t.TempDir())
	require.ErrorIs(t, err, servers.ErrBadSignature)
}

func TestDownloadInstaller_WrongHash(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	r := release(t, priv, []byte("MZ"), nil)
	// Serve different bytes under the signed name.
	srv := serveFiles(t, map[string][]byte{"/i.exe": []byte("evil")}, nil)
	r.Assets[asset] = srv.URL + "/i.exe"
	dir := t.TempDir()
	_, err := updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, dir)
	require.ErrorIs(t, err, updater.ErrChecksum)
	_, statErr := os.Stat(filepath.Join(dir, asset))
	require.True(t, os.IsNotExist(statErr), "a file that failed the check is removed")
}

// A signed SHA256SUMS of an older release must not install under a newer
// tag (downgrade with a replayed, validly signed file).
func TestDownloadInstaller_SumsOfOtherVersion(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	r := release(t, priv, []byte("MZ"), nil)
	r.Tag = "v0.4.0"
	_, err := updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, t.TempDir())
	require.ErrorIs(t, err, updater.ErrNoInstaller)
}

func TestDownloadInstaller_NoSignedSums(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	r := release(t, priv, []byte("MZ"), nil)
	delete(r.Assets, "SHA256SUMS.sig") // releases before one-click updates
	_, err := updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, t.TempDir())
	require.ErrorIs(t, err, updater.ErrNoInstaller)
}

// The checksums of v0.3.0-beta.1 name "Ghostline-0.3.0-beta.1-portable.zip",
// which contains "-0.3.0-": they must not pass for v0.3.0.
func TestDownloadInstaller_BetaSumsNotForStable(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	r := release(t, priv, []byte("MZ"), nil)
	r.Tag = "v0.3.0-beta.1"
	_, err := updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, t.TempDir())
	require.ErrorIs(t, err, updater.ErrNoInstaller, "sums of v0.3.0 do not install as v0.3.0-beta.1")

	beta := []byte("MZ beta")
	sum := sha256.Sum256(beta)
	sums := []byte(hex.EncodeToString(sum[:]) + "  " + asset + "\n" +
		"0000000000000000000000000000000000000000000000000000000000000000  Ghostline-0.3.0-beta.1-portable.zip\n")
	srv := serveFiles(t, map[string][]byte{"/i.exe": beta, "/SHA256SUMS": sums, "/SHA256SUMS.sig": servers.Sign(sums, priv)}, nil)
	r = updater.Release{Tag: "v0.3.0", Assets: map[string]string{
		asset: srv.URL + "/i.exe", "SHA256SUMS": srv.URL + "/SHA256SUMS", "SHA256SUMS.sig": srv.URL + "/SHA256SUMS.sig",
	}}
	_, err = updater.DownloadInstaller(context.Background(), http.DefaultClient, r, asset, pub, t.TempDir())
	require.ErrorIs(t, err, updater.ErrNoInstaller, "sums of v0.3.0-beta.1 do not install as v0.3.0")
}

func TestDownloadInstallerProgress_ReportsStagesAndBytes(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	macAsset := "Ghostline-0.3.0-macos-arm64.dmg"
	body := []byte("DMG macOS installer payload bytes")
	sum := sha256.Sum256(body)
	sums := []byte(hex.EncodeToString(sum[:]) + "  " + macAsset + "\n")
	srv := serveFiles(t, map[string][]byte{
		"/" + macAsset:   body,
		"/SHA256SUMS":     sums,
		"/SHA256SUMS.sig": servers.Sign(sums, priv),
	}, nil)
	r := updater.Release{Tag: "v0.3.0", Assets: map[string]string{
		macAsset:         srv.URL + "/" + macAsset,
		"SHA256SUMS":     srv.URL + "/SHA256SUMS",
		"SHA256SUMS.sig": srv.URL + "/SHA256SUMS.sig",
	}}

	type call struct {
		stage      string
		downloaded int64
		total      int64
	}
	var mu sync.Mutex
	var calls []call
	path, err := updater.DownloadInstallerProgress(context.Background(), http.DefaultClient, r, macAsset, pub, t.TempDir(), func(stage string, downloaded, total int64) {
		mu.Lock()
		calls = append(calls, call{stage, downloaded, total})
		mu.Unlock()
	})
	require.NoError(t, err)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, body, got)

	require.GreaterOrEqual(t, len(calls), 2)
	require.Equal(t, call{updater.StageVerifying, 0, 0}, calls[0])
	last := calls[len(calls)-1]
	require.Equal(t, updater.StageDownloading, last.stage)
	require.Equal(t, int64(len(body)), last.downloaded)
	require.Equal(t, int64(len(body)), last.total)
}

func TestDownloadInstallerProgress_UnknownContentLength(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	part1 := []byte("chunk-one-")
	part2 := []byte("chunk-two")
	body := append(append([]byte{}, part1...), part2...)
	sum := sha256.Sum256(body)
	sums := []byte(hex.EncodeToString(sum[:]) + "  " + asset + "\n" +
		"0000000000000000000000000000000000000000000000000000000000000000  Ghostline-0.3.0-portable.zip\n")
	sig := servers.Sign(sums, priv)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/SHA256SUMS":
			_, _ = w.Write(sums)
		case "/SHA256SUMS.sig":
			_, _ = w.Write(sig)
		case "/i.exe":
			// Flush forces chunked transfer encoding without Content-Length.
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(part1)
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			_, _ = w.Write(part2)
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	r := updater.Release{Tag: "v0.3.0", Assets: map[string]string{
		asset:            srv.URL + "/i.exe",
		"SHA256SUMS":     srv.URL + "/SHA256SUMS",
		"SHA256SUMS.sig": srv.URL + "/SHA256SUMS.sig",
	}}

	type call struct {
		stage      string
		downloaded int64
		total      int64
	}
	var calls []call
	path, err := updater.DownloadInstallerProgress(context.Background(), srv.Client(), r, asset, pub, t.TempDir(), func(stage string, downloaded, total int64) {
		calls = append(calls, call{stage, downloaded, total})
	})
	require.NoError(t, err)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, body, got)

	require.GreaterOrEqual(t, len(calls), 2)
	require.Equal(t, call{updater.StageVerifying, 0, 0}, calls[0])
	for _, c := range calls[1:] {
		require.Equal(t, updater.StageDownloading, c.stage)
		require.Equal(t, int64(-1), c.total)
	}
	require.Equal(t, int64(len(body)), calls[len(calls)-1].downloaded)
}
