//go:build darwin

package updater

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
)

const (
	darwinDiskutilPath = "/usr/sbin/diskutil"
	darwinHdiutilPath  = "/usr/bin/hdiutil"
	darwinDittoPath    = "/usr/bin/ditto"
	darwinCodesignPath = "/usr/bin/codesign"
)

var (
	// ErrUpdateBusy is returned when another Prepare or Commit is already running.
	ErrUpdateBusy = errors.New("updater: an update is already in progress")
	// ErrNotNewer is returned when the requested release is not newer than CurrentVersion.
	ErrNotNewer = errors.New("updater: release is not newer than current version")
	// ErrNotPrepared is returned when Commit is called without a prepared staged update.
	ErrNotPrepared = errors.New("updater: no staged update prepared")
	// ErrNoAnnouncedUpdate is returned when Prepare is called with an empty tag.
	ErrNoAnnouncedUpdate = errors.New("updater: no newer release is announced")
)

// StagedUpdate describes a verified macOS app bundle staged in a root-owned
// read-only directory, ready for the GUI to swap into /Applications.
type StagedUpdate struct {
	Tag     string `json:"tag"`
	AppPath string `json:"appPath"`
}

// DarwinStager implements the root daemon's side of macOS in-app self-update:
// download + verify DMG, stage Ghostline.app in a root-owned 0755 directory,
// and atomically replace ghostlined from that staged directory on Commit.
// All OS commands and paths are struct fields so unit tests run without root.
type DarwinStager struct {
	DownloadDir    string
	StageDir       string
	DaemonDst      string
	CurrentVersion string

	ByTag          func(ctx context.Context, tag string) (Release, error)
	Download       func(ctx context.Context, r Release, dir string, onProgress ProgressFunc) (string, error)
	AttachDMG      func(ctx context.Context, dmgPath, mountPoint string) error
	DetachDMG      func(ctx context.Context, mountPoint string) error
	Ditto          func(ctx context.Context, src, dst string) error
	CodesignVerify func(ctx context.Context, appPath string) error
	Emit           func(app.UpdateProgress)
	SavePostUpdate func(reconnect bool, reopenUID uint32)

	mu     sync.Mutex
	busy   bool
	staged *StagedUpdate
}

func (s *DarwinStager) emit(p app.UpdateProgress) {
	if s.Emit != nil {
		s.Emit(p)
	}
}

func (s *DarwinStager) byTagFn() func(context.Context, string) (Release, error) {
	if s.ByTag != nil {
		return s.ByTag
	}
	client := &http.Client{}
	return func(ctx context.Context, tag string) (Release, error) {
		return ByTag(ctx, client, brand.ReleasesAPI, tag)
	}
}

func (s *DarwinStager) downloadFn() func(context.Context, Release, string, ProgressFunc) (string, error) {
	if s.Download != nil {
		return s.Download
	}
	client := &http.Client{}
	return func(ctx context.Context, r Release, dir string, onProgress ProgressFunc) (string, error) {
		asset := brand.InstallerAssetFor("darwin", runtime.GOARCH, r.Tag)
		if asset == "" {
			return "", ErrNoInstaller
		}
		pubBytes, err := hex.DecodeString(brand.ServerListPublicKeyHex)
		if err != nil || len(pubBytes) != ed25519.PublicKeySize {
			return "", errors.New("updater: invalid release signing public key")
		}
		return DownloadInstallerProgress(ctx, client, r, asset, ed25519.PublicKey(pubBytes), dir, onProgress)
	}
}

func (s *DarwinStager) attachDMGFn() func(context.Context, string, string) error {
	if s.AttachDMG != nil {
		return s.AttachDMG
	}
	return defaultAttachDMG
}

func (s *DarwinStager) detachDMGFn() func(context.Context, string) error {
	if s.DetachDMG != nil {
		return s.DetachDMG
	}
	return defaultDetachDMG
}

func (s *DarwinStager) dittoFn() func(context.Context, string, string) error {
	if s.Ditto != nil {
		return s.Ditto
	}
	return defaultDitto
}

func (s *DarwinStager) codesignVerifyFn() func(context.Context, string) error {
	if s.CodesignVerify != nil {
		return s.CodesignVerify
	}
	return defaultCodesignVerify
}

// Prepare downloads and cryptographically verifies the macOS DMG for tag,
// mounts it read-only, validates the Ghostline.app bundle layout and code
// signature, stages it in StageDir (0755), detaches the DMG, and deletes the
// downloaded DMG.
func (s *DarwinStager) Prepare(ctx context.Context, tag string) (StagedUpdate, error) {
	s.mu.Lock()
	if s.busy {
		s.mu.Unlock()
		return StagedUpdate{}, ErrUpdateBusy
	}
	s.busy = true
	s.staged = nil
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.busy = false
		s.mu.Unlock()
	}()

	fail := func(err error) (StagedUpdate, error) {
		s.emit(app.UpdateProgress{Stage: "error", Tag: tag, Error: err.Error()})
		return StagedUpdate{}, err
	}

	if s.DownloadDir == "" || s.StageDir == "" || s.DaemonDst == "" {
		return fail(errors.New("updater: staging paths are not configured"))
	}
	if tag == "" {
		return fail(ErrNoAnnouncedUpdate)
	}
	if !Newer(s.CurrentVersion, tag) {
		return fail(ErrNotNewer)
	}

	r, err := s.byTagFn()(ctx, tag)
	if err != nil {
		return fail(err)
	}
	if !Newer(s.CurrentVersion, r.Tag) {
		return fail(ErrNotNewer)
	}
	tag = r.Tag

	if err := resetDir(s.DownloadDir, 0o700); err != nil {
		return fail(fmt.Errorf("updater: prepare download dir: %w", err))
	}
	mounted := false
	mnt := filepath.Join(s.DownloadDir, "mnt")
	cleanupDownload := func() {
		if mounted {
			mounted = false
			dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			_ = s.detachDMGFn()(dctx, mnt)
			cancel()
		}
		_ = os.RemoveAll(s.DownloadDir)
	}
	defer cleanupDownload()

	onProgress := func(stage string, downloaded, total int64) {
		p := app.UpdateProgress{
			Stage:      stage,
			Tag:        r.Tag,
			Downloaded: downloaded,
			Total:      total,
		}
		if stage == StageDownloading {
			p.Percent = downloadPercent(downloaded, total)
		}
		s.emit(p)
	}

	dmgPath, err := s.downloadFn()(ctx, r, s.DownloadDir, onProgress)
	if err != nil {
		return fail(err)
	}

	s.emit(app.UpdateProgress{Stage: "installing", Tag: r.Tag, Percent: 100})

	if err := os.MkdirAll(mnt, 0o700); err != nil {
		return fail(fmt.Errorf("updater: create mount point: %w", err))
	}
	if err := s.attachDMGFn()(ctx, dmgPath, mnt); err != nil {
		return fail(fmt.Errorf("updater: attach dmg: %w", err))
	}
	mounted = true

	appBundleName := brand.AppName + ".app"
	srcApp := filepath.Join(mnt, appBundleName)
	if err := validateAppBundle(srcApp); err != nil {
		return fail(err)
	}

	if err := resetDir(s.StageDir, 0o755); err != nil {
		return fail(fmt.Errorf("updater: prepare staging dir: %w", err))
	}
	stageFailed := true
	defer func() {
		if stageFailed {
			_ = os.RemoveAll(s.StageDir)
		}
	}()

	stagedApp := filepath.Join(s.StageDir, appBundleName)
	if err := s.dittoFn()(ctx, srcApp, stagedApp); err != nil {
		return fail(fmt.Errorf("updater: copy app to staging: %w", err))
	}
	if err := validateAppBundle(stagedApp); err != nil {
		return fail(err)
	}
	if err := s.codesignVerifyFn()(ctx, stagedApp); err != nil {
		return fail(fmt.Errorf("updater: codesign verify: %w", err))
	}

	// Detach DMG and remove temporary download directory before returning.
	cleanupDownload()
	stageFailed = false

	res := StagedUpdate{Tag: r.Tag, AppPath: stagedApp}
	s.mu.Lock()
	s.staged = &res
	s.mu.Unlock()
	return res, nil
}

// Commit atomically replaces DaemonDst with the verified ghostlined binary
// strictly from StageDir, persists post-update state, cleans StageDir, and
// emits the restarting progress stage.
func (s *DarwinStager) Commit(wasConnected bool, callerUID uint32) error {
	s.mu.Lock()
	if s.busy {
		s.mu.Unlock()
		return ErrUpdateBusy
	}
	if s.staged == nil {
		s.mu.Unlock()
		return ErrNotPrepared
	}
	s.busy = true
	staged := *s.staged
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.busy = false
		s.mu.Unlock()
	}()

	fail := func(err error) error {
		s.emit(app.UpdateProgress{Stage: "error", Tag: staged.Tag, Error: err.Error()})
		return err
	}

	// Always read strictly from our own root-owned StageDir, never /Applications.
	stagedApp := filepath.Join(s.StageDir, brand.AppName+".app")
	if err := validateAppBundle(stagedApp); err != nil {
		return fail(err)
	}
	srcBin := filepath.Join(stagedApp, "Contents", "MacOS", "ghostlined")
	if err := atomicInstallBinary(srcBin, s.DaemonDst); err != nil {
		return fail(err)
	}

	if s.SavePostUpdate != nil {
		s.SavePostUpdate(wasConnected, callerUID)
	}
	_ = os.RemoveAll(s.StageDir)

	s.mu.Lock()
	s.staged = nil
	s.mu.Unlock()

	s.emit(app.UpdateProgress{Stage: "restarting", Tag: staged.Tag, Percent: 100})
	return nil
}

// Cancel discards any prepared update and removes staging/download directories.
func (s *DarwinStager) Cancel() {
	s.mu.Lock()
	if s.busy {
		s.mu.Unlock()
		return
	}
	s.busy = true
	s.staged = nil
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.busy = false
		s.mu.Unlock()
	}()
	s.CleanStale()
}

// CleanStale removes leftover download and staging directories from an
// interrupted previous update, detaching any stale DMG mount point first.
func (s *DarwinStager) CleanStale() {
	if s.DownloadDir != "" {
		mnt := filepath.Join(s.DownloadDir, "mnt")
		if fi, err := os.Lstat(mnt); err == nil && fi.IsDir() {
			dctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_ = s.detachDMGFn()(dctx, mnt)
			cancel()
		}
		_ = os.RemoveAll(s.DownloadDir)
	}
	if s.StageDir != "" {
		_ = os.RemoveAll(s.StageDir)
	}
}

func resetDir(dir string, perm os.FileMode) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, perm); err != nil {
		return err
	}
	return os.Chmod(dir, perm)
}

// validateAppBundle checks that Ghostline.app and its essential executables
// and Info.plist exist and none of them is a symlink.
func validateAppBundle(appPath string) error {
	dirs := []string{
		appPath,
		filepath.Join(appPath, "Contents"),
		filepath.Join(appPath, "Contents", "MacOS"),
	}
	for _, d := range dirs {
		fi, err := os.Lstat(d)
		if err != nil {
			return fmt.Errorf("updater: inspect bundle dir %s: %w", d, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("updater: symlink not allowed in bundle: %s", d)
		}
		if !fi.IsDir() {
			return fmt.Errorf("updater: expected directory in bundle: %s", d)
		}
	}
	files := []string{
		filepath.Join(appPath, "Contents", "MacOS", brand.AppName),
		filepath.Join(appPath, "Contents", "MacOS", "ghostlined"),
		filepath.Join(appPath, "Contents", "Info.plist"),
	}
	for _, f := range files {
		fi, err := os.Lstat(f)
		if err != nil {
			return fmt.Errorf("updater: inspect bundle file %s: %w", f, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("updater: symlink not allowed in bundle: %s", f)
		}
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("updater: expected regular file in bundle: %s", f)
		}
	}
	return nil
}

// atomicInstallBinary copies src to a temporary file in dst's directory,
// fsyncs it, sets 0755, and renames it over dst.
func atomicInstallBinary(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("updater: open staged binary: %w", err)
	}
	defer in.Close()

	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return fmt.Errorf("updater: create daemon bin dir: %w", err)
	}
	tmp, err := os.CreateTemp(dstDir, ".ghostlined.tmp.*")
	if err != nil {
		return fmt.Errorf("updater: create temp binary: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		return fmt.Errorf("updater: copy staged binary: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("updater: sync temp binary: %w", err)
	}
	if err := tmp.Chmod(0o755); err != nil {
		return fmt.Errorf("updater: chmod temp binary: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("updater: close temp binary: %w", err)
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return fmt.Errorf("updater: replace daemon binary: %w", err)
	}
	cleanup = false
	return nil
}

func downloadPercent(downloaded, total int64) int {
	if total <= 0 {
		return -1
	}
	if downloaded <= 0 {
		return 0
	}
	if downloaded >= total {
		return 100
	}
	pct := int(float64(downloaded) * 100 / float64(total))
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

func defaultAttachDMG(ctx context.Context, dmgPath, mountPoint string) error {
	hctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	useDiskutil := exec.CommandContext(hctx, darwinDiskutilPath, "image", "attach", "--help").Run() == nil
	cancel()

	if useDiskutil {
		return runCmd(ctx, darwinDiskutilPath,
			"image", "attach",
			"--mountOptions", "nobrowse",
			"--readOnly",
			"--mountPoint", mountPoint,
			dmgPath,
		)
	}
	return runCmd(ctx, darwinHdiutilPath,
		"attach", "-nobrowse", "-readonly", "-mountpoint", mountPoint, dmgPath,
	)
}

func defaultDetachDMG(ctx context.Context, mountPoint string) error {
	if err := runCmd(ctx, darwinHdiutilPath, "detach", "-quiet", mountPoint); err == nil {
		return nil
	}
	if err := runCmd(ctx, darwinDiskutilPath, "eject", mountPoint); err == nil {
		return nil
	}
	return runCmd(ctx, darwinHdiutilPath, "detach", "-force", "-quiet", mountPoint)
}

func defaultDitto(ctx context.Context, src, dst string) error {
	return runCmd(ctx, darwinDittoPath, src, dst)
}

func defaultCodesignVerify(ctx context.Context, appPath string) error {
	return runCmd(ctx, darwinCodesignPath, "--verify", "--deep", "--strict", appPath)
}

func runCmd(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s %s: %w: %s", filepath.Base(name), strings.Join(args, " "), err, msg)
		}
		return fmt.Errorf("%s %s: %w", filepath.Base(name), strings.Join(args, " "), err)
	}
	return nil
}
