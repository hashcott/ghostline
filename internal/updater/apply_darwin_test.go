//go:build darwin

package updater_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

// makeFakeApp creates a minimal valid Ghostline.app bundle inside parent.
func makeFakeApp(t *testing.T, parent string, guiBytes, daemonBytes []byte) string {
	t.Helper()
	appDir := filepath.Join(parent, "Ghostline.app")
	macosDir := filepath.Join(appDir, "Contents", "MacOS")
	require.NoError(t, os.MkdirAll(macosDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(appDir, "Contents", "Info.plist"), []byte("<plist/>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(macosDir, "Ghostline"), guiBytes, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(macosDir, "ghostlined"), daemonBytes, 0o755))
	return appDir
}

// copyTree recursively copies files and symlinks from src to dst for mock ditto.
func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, cpErr := io.Copy(out, in)
		closeErr := out.Close()
		if cpErr != nil {
			return cpErr
		}
		return closeErr
	})
}

func TestDarwinStager_PrepareAndCommit(t *testing.T) {
	root := t.TempDir()
	downloadDir := filepath.Join(root, "update-dl")
	stageDir := filepath.Join(root, "update")
	daemonDst := filepath.Join(root, "bin", "ghostlined")
	require.NoError(t, os.MkdirAll(filepath.Dir(daemonDst), 0o755))
	require.NoError(t, os.WriteFile(daemonDst, []byte("old-daemon-v0.8.0"), 0o755))

	newDaemonBytes := []byte("new-daemon-v0.9.0-verified")
	var (
		dlDirPerm       os.FileMode
		dmgPathRecorded string
		detachedMnt     string
		codesignTarget  string
		progress        []app.UpdateProgress
		savedReconnect  bool
		savedUID        uint32
		saveCalled      bool
	)

	s := &updater.DarwinStager{
		DownloadDir:    downloadDir,
		StageDir:       stageDir,
		DaemonDst:      daemonDst,
		CurrentVersion: "v0.8.0",
		ByTag: func(_ context.Context, tag string) (updater.Release, error) {
			require.Equal(t, "v0.9.0", tag)
			return updater.Release{Tag: "v0.9.0"}, nil
		},
		Download: func(_ context.Context, r updater.Release, dir string, onProgress updater.ProgressFunc) (string, error) {
			fi, err := os.Stat(dir)
			require.NoError(t, err)
			dlDirPerm = fi.Mode().Perm()
			if onProgress != nil {
				onProgress(updater.StageVerifying, 0, 0)
				onProgress(updater.StageDownloading, 50, 100)
				onProgress(updater.StageDownloading, 100, 100)
			}
			dmg := filepath.Join(dir, "Ghostline-0.9.0-macos-arm64.dmg")
			require.NoError(t, os.WriteFile(dmg, []byte("fake-dmg-bytes"), 0o600))
			dmgPathRecorded = dmg
			return dmg, nil
		},
		AttachDMG: func(_ context.Context, dmgPath, mountPoint string) error {
			require.Equal(t, dmgPathRecorded, dmgPath)
			makeFakeApp(t, mountPoint, []byte("new-gui-v0.9.0"), newDaemonBytes)
			return nil
		},
		DetachDMG: func(_ context.Context, mountPoint string) error {
			detachedMnt = mountPoint
			return nil
		},
		Ditto: func(_ context.Context, src, dst string) error {
			return copyTree(src, dst)
		},
		CodesignVerify: func(_ context.Context, appPath string) error {
			codesignTarget = appPath
			return nil
		},
		Emit: func(p app.UpdateProgress) {
			progress = append(progress, p)
		},
		SavePostUpdate: func(reconnect bool, reopenUID uint32) {
			saveCalled = true
			savedReconnect = reconnect
			savedUID = reopenUID
		},
	}

	staged, err := s.Prepare(context.Background(), "v0.9.0")
	require.NoError(t, err)
	require.Equal(t, "v0.9.0", staged.Tag)
	require.Equal(t, filepath.Join(stageDir, "Ghostline.app"), staged.AppPath)

	// Download dir was created 0700 and cleaned (DMG removed) after Prepare.
	require.Equal(t, os.FileMode(0o700), dlDirPerm)
	require.NotEmpty(t, detachedMnt)
	_, err = os.Stat(dmgPathRecorded)
	require.True(t, os.IsNotExist(err), ".dmg must be removed after Prepare")

	// Staging dir created 0755 and verified with codesign.
	stageInfo, err := os.Stat(stageDir)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), stageInfo.Mode().Perm())
	require.Equal(t, staged.AppPath, codesignTarget)

	// Daemon binary is not touched until Commit.
	gotBefore, err := os.ReadFile(daemonDst)
	require.NoError(t, err)
	require.Equal(t, []byte("old-daemon-v0.8.0"), gotBefore)

	// Commit installs ghostlined strictly from staging, cleans staging, saves post-update state.
	require.NoError(t, s.Commit(true, 501))

	gotAfter, err := os.ReadFile(daemonDst)
	require.NoError(t, err)
	require.Equal(t, newDaemonBytes, gotAfter)
	dstInfo, err := os.Stat(daemonDst)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), dstInfo.Mode().Perm())

	_, err = os.Stat(stageDir)
	require.True(t, os.IsNotExist(err), "staging dir must be cleaned after Commit")
	require.True(t, saveCalled)
	require.True(t, savedReconnect)
	require.Equal(t, uint32(501), savedUID)

	// Verify progress stages: verifying -> downloading -> installing -> restarting.
	var stages []string
	for _, p := range progress {
		if len(stages) == 0 || stages[len(stages)-1] != p.Stage {
			stages = append(stages, p.Stage)
		}
	}
	require.Equal(t, []string{"verifying", "downloading", "installing", "restarting"}, stages)
}

func TestDarwinStager_RejectsDowngradeAndSymlinks(t *testing.T) {
	t.Run("rejects tag <= current before downloading", func(t *testing.T) {
		for _, tag := range []string{"v0.8.0", "v0.7.0", ""} {
			root := t.TempDir()
			downloadCalled := false
			byTagCalled := false
			s := &updater.DarwinStager{
				DownloadDir:    filepath.Join(root, "dl"),
				StageDir:       filepath.Join(root, "stage"),
				DaemonDst:      filepath.Join(root, "bin", "ghostlined"),
				CurrentVersion: "v0.8.0",
				ByTag: func(context.Context, string) (updater.Release, error) {
					byTagCalled = true
					return updater.Release{Tag: tag}, nil
				},
				Download: func(context.Context, updater.Release, string, updater.ProgressFunc) (string, error) {
					downloadCalled = true
					return "", nil
				},
			}
			_, err := s.Prepare(context.Background(), tag)
			require.Error(t, err)
			require.False(t, byTagCalled, "byTag must not be called for tag %q", tag)
			require.False(t, downloadCalled, "download must not be called for tag %q", tag)
		}
	})

	t.Run("rejects spoofed older release from ByTag before downloading", func(t *testing.T) {
		root := t.TempDir()
		downloadCalled := false
		s := &updater.DarwinStager{
			DownloadDir:    filepath.Join(root, "dl"),
			StageDir:       filepath.Join(root, "stage"),
			DaemonDst:      filepath.Join(root, "bin", "ghostlined"),
			CurrentVersion: "v0.8.0",
			ByTag: func(context.Context, string) (updater.Release, error) {
				return updater.Release{Tag: "v0.7.9"}, nil
			},
			Download: func(context.Context, updater.Release, string, updater.ProgressFunc) (string, error) {
				downloadCalled = true
				return "", nil
			},
		}
		_, err := s.Prepare(context.Background(), "v0.9.0")
		require.Error(t, err)
		require.False(t, downloadCalled)
	})

	t.Run("rejects symlinked ghostlined inside DMG", func(t *testing.T) {
		root := t.TempDir()
		daemonDst := filepath.Join(root, "bin", "ghostlined")
		require.NoError(t, os.MkdirAll(filepath.Dir(daemonDst), 0o755))
		require.NoError(t, os.WriteFile(daemonDst, []byte("original"), 0o755))

		detached := false
		dittoCalled := false
		s := &updater.DarwinStager{
			DownloadDir:    filepath.Join(root, "dl"),
			StageDir:       filepath.Join(root, "stage"),
			DaemonDst:      daemonDst,
			CurrentVersion: "v0.8.0",
			ByTag: func(context.Context, string) (updater.Release, error) {
				return updater.Release{Tag: "v0.9.0"}, nil
			},
			Download: func(_ context.Context, _ updater.Release, dir string, _ updater.ProgressFunc) (string, error) {
				p := filepath.Join(dir, "Ghostline-0.9.0-macos-arm64.dmg")
				require.NoError(t, os.WriteFile(p, []byte("dmg"), 0o600))
				return p, nil
			},
			AttachDMG: func(_ context.Context, _, mnt string) error {
				appDir := makeFakeApp(t, mnt, []byte("gui"), []byte("daemon"))
				daemonBin := filepath.Join(appDir, "Contents", "MacOS", "ghostlined")
				require.NoError(t, os.Remove(daemonBin))
				require.NoError(t, os.Symlink("/etc/passwd", daemonBin))
				return nil
			},
			DetachDMG: func(context.Context, string) error {
				detached = true
				return nil
			},
			Ditto: func(context.Context, string, string) error {
				dittoCalled = true
				return nil
			},
			CodesignVerify: func(context.Context, string) error { return nil },
		}

		_, err := s.Prepare(context.Background(), "v0.9.0")
		require.Error(t, err)
		require.True(t, detached, "DMG must be detached on validation failure")
		require.False(t, dittoCalled, "ditto must not run on invalid bundle")
		got, rerr := os.ReadFile(daemonDst)
		require.NoError(t, rerr)
		require.Equal(t, []byte("original"), got)
	})

	t.Run("codesign failure cleans staging and leaves daemonDst untouched", func(t *testing.T) {
		root := t.TempDir()
		stageDir := filepath.Join(root, "stage")
		daemonDst := filepath.Join(root, "bin", "ghostlined")
		require.NoError(t, os.MkdirAll(filepath.Dir(daemonDst), 0o755))
		require.NoError(t, os.WriteFile(daemonDst, []byte("original"), 0o755))

		s := &updater.DarwinStager{
			DownloadDir:    filepath.Join(root, "dl"),
			StageDir:       stageDir,
			DaemonDst:      daemonDst,
			CurrentVersion: "v0.8.0",
			ByTag: func(context.Context, string) (updater.Release, error) {
				return updater.Release{Tag: "v0.9.0"}, nil
			},
			Download: func(_ context.Context, _ updater.Release, dir string, _ updater.ProgressFunc) (string, error) {
				p := filepath.Join(dir, "Ghostline-0.9.0-macos-arm64.dmg")
				require.NoError(t, os.WriteFile(p, []byte("dmg"), 0o600))
				return p, nil
			},
			AttachDMG: func(_ context.Context, _, mnt string) error {
				makeFakeApp(t, mnt, []byte("gui"), []byte("new-daemon"))
				return nil
			},
			DetachDMG: func(context.Context, string) error { return nil },
			Ditto: func(_ context.Context, src, dst string) error {
				return copyTree(src, dst)
			},
			CodesignVerify: func(context.Context, string) error {
				return errors.New("invalid signature")
			},
		}

		_, err := s.Prepare(context.Background(), "v0.9.0")
		require.ErrorContains(t, err, "invalid signature")

		_, statErr := os.Stat(stageDir)
		require.True(t, os.IsNotExist(statErr), "staging must be cleaned on codesign failure")

		got, rerr := os.ReadFile(daemonDst)
		require.NoError(t, rerr)
		require.Equal(t, []byte("original"), got)
	})
}

func TestDarwinStager_CommitRequiresPrepared(t *testing.T) {
	root := t.TempDir()
	daemonDst := filepath.Join(root, "bin", "ghostlined")
	require.NoError(t, os.MkdirAll(filepath.Dir(daemonDst), 0o755))
	require.NoError(t, os.WriteFile(daemonDst, []byte("original"), 0o755))

	saveCalled := false
	s := &updater.DarwinStager{
		DownloadDir:    filepath.Join(root, "dl"),
		StageDir:       filepath.Join(root, "stage"),
		DaemonDst:      daemonDst,
		CurrentVersion: "v0.8.0",
		ByTag: func(context.Context, string) (updater.Release, error) {
			return updater.Release{Tag: "v0.9.0"}, nil
		},
		Download: func(_ context.Context, _ updater.Release, dir string, _ updater.ProgressFunc) (string, error) {
			p := filepath.Join(dir, "Ghostline-0.9.0-macos-arm64.dmg")
			require.NoError(t, os.WriteFile(p, []byte("dmg"), 0o600))
			return p, nil
		},
		AttachDMG: func(_ context.Context, _, mnt string) error {
			makeFakeApp(t, mnt, []byte("gui"), []byte("new-daemon"))
			return nil
		},
		DetachDMG: func(context.Context, string) error { return nil },
		Ditto: func(_ context.Context, src, dst string) error {
			return copyTree(src, dst)
		},
		CodesignVerify: func(context.Context, string) error { return nil },
		SavePostUpdate: func(bool, uint32) { saveCalled = true },
	}

	// Commit before Prepare must fail.
	require.Error(t, s.Commit(true, 501))
	require.False(t, saveCalled)
	got, err := os.ReadFile(daemonDst)
	require.NoError(t, err)
	require.Equal(t, []byte("original"), got)

	// Prepare then Cancel, then Commit must also fail and leave daemonDst untouched.
	_, err = s.Prepare(context.Background(), "v0.9.0")
	require.NoError(t, err)
	s.Cancel()
	_, statErr := os.Stat(s.StageDir)
	require.True(t, os.IsNotExist(statErr), "Cancel must clean staging dir")

	require.Error(t, s.Commit(true, 501))
	require.False(t, saveCalled)
	got, err = os.ReadFile(daemonDst)
	require.NoError(t, err)
	require.Equal(t, []byte("original"), got)
}

func TestDarwinStager_CleanStale(t *testing.T) {
	root := t.TempDir()
	dl := filepath.Join(root, "dl")
	stage := filepath.Join(root, "stage")
	require.NoError(t, os.MkdirAll(dl, 0o700))
	require.NoError(t, os.MkdirAll(stage, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dl, "leftover.dmg"), []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(stage, "leftover"), []byte("y"), 0o644))

	s := &updater.DarwinStager{DownloadDir: dl, StageDir: stage}
	s.CleanStale()

	_, err := os.Stat(dl)
	require.True(t, os.IsNotExist(err))
	_, err = os.Stat(stage)
	require.True(t, os.IsNotExist(err))
}

func TestDarwinStager_OneAtATime(t *testing.T) {
	root := t.TempDir()
	started := make(chan struct{})
	release := make(chan struct{})
	s := &updater.DarwinStager{
		DownloadDir:    filepath.Join(root, "dl"),
		StageDir:       filepath.Join(root, "stage"),
		DaemonDst:      filepath.Join(root, "bin", "ghostlined"),
		CurrentVersion: "v0.8.0",
		ByTag: func(context.Context, string) (updater.Release, error) {
			return updater.Release{Tag: "v0.9.0"}, nil
		},
		Download: func(_ context.Context, _ updater.Release, dir string, _ updater.ProgressFunc) (string, error) {
			close(started)
			<-release
			p := filepath.Join(dir, "Ghostline-0.9.0-macos-arm64.dmg")
			require.NoError(t, os.WriteFile(p, []byte("dmg"), 0o600))
			return p, nil
		},
		AttachDMG: func(_ context.Context, _, mnt string) error {
			makeFakeApp(t, mnt, []byte("gui"), []byte("daemon"))
			return nil
		},
		DetachDMG:      func(context.Context, string) error { return nil },
		Ditto:          func(_ context.Context, src, dst string) error { return copyTree(src, dst) },
		CodesignVerify: func(context.Context, string) error { return nil },
	}

	done := make(chan error, 1)
	go func() {
		_, err := s.Prepare(context.Background(), "v0.9.0")
		done <- err
	}()
	<-started
	_, err := s.Prepare(context.Background(), "v0.9.0")
	require.ErrorIs(t, err, updater.ErrUpdateBusy)
	require.ErrorIs(t, s.Commit(false, 501), updater.ErrUpdateBusy)
	close(release)
	require.NoError(t, <-done)
}

func TestDarwinStager_CleanStaleDetachesStaleMount(t *testing.T) {
	t.Run("detaches stale mnt directory before removing DownloadDir", func(t *testing.T) {
		root := t.TempDir()
		dl := filepath.Join(root, "dl")
		mnt := filepath.Join(dl, "mnt")
		stage := filepath.Join(root, "stage")
		require.NoError(t, os.MkdirAll(mnt, 0o700))
		require.NoError(t, os.MkdirAll(stage, 0o755))

		var detachedPath string
		var mntExistedAtDetach bool
		s := &updater.DarwinStager{
			DownloadDir: dl,
			StageDir:    stage,
			DetachDMG: func(_ context.Context, mountPoint string) error {
				detachedPath = mountPoint
				fi, err := os.Lstat(mountPoint)
				mntExistedAtDetach = err == nil && fi.IsDir()
				return nil
			},
		}
		s.CleanStale()

		require.Equal(t, mnt, detachedPath, "CleanStale must detach stale mnt before removing DownloadDir")
		require.True(t, mntExistedAtDetach, "mnt must still exist when DetachDMG runs")
		_, err := os.Stat(dl)
		require.True(t, os.IsNotExist(err))
		_, err = os.Stat(stage)
		require.True(t, os.IsNotExist(err))
	})

	t.Run("skips DetachDMG when mnt does not exist", func(t *testing.T) {
		root := t.TempDir()
		dl := filepath.Join(root, "dl")
		stage := filepath.Join(root, "stage")
		require.NoError(t, os.MkdirAll(dl, 0o700))
		require.NoError(t, os.MkdirAll(stage, 0o755))

		detachCalled := false
		s := &updater.DarwinStager{
			DownloadDir: dl,
			StageDir:    stage,
			DetachDMG: func(context.Context, string) error {
				detachCalled = true
				return nil
			},
		}
		s.CleanStale()

		require.False(t, detachCalled, "DetachDMG must not be invoked when mnt does not exist")
		_, err := os.Stat(dl)
		require.True(t, os.IsNotExist(err))
		_, err = os.Stat(stage)
		require.True(t, os.IsNotExist(err))
	})
}

func TestDarwinStager_CancelBlocksConcurrentPrepare(t *testing.T) {
	root := t.TempDir()
	dl := filepath.Join(root, "dl")
	mnt := filepath.Join(dl, "mnt")
	stage := filepath.Join(root, "stage")
	daemonDst := filepath.Join(root, "bin", "ghostlined")
	require.NoError(t, os.MkdirAll(mnt, 0o700))
	require.NoError(t, os.MkdirAll(stage, 0o755))

	inCancel := make(chan struct{})
	releaseCancel := make(chan struct{})
	s := &updater.DarwinStager{
		DownloadDir:    dl,
		StageDir:       stage,
		DaemonDst:      daemonDst,
		CurrentVersion: "v0.8.0",
		ByTag: func(context.Context, string) (updater.Release, error) {
			return updater.Release{Tag: "v0.9.0"}, nil
		},
		Download: func(_ context.Context, _ updater.Release, dir string, _ updater.ProgressFunc) (string, error) {
			p := filepath.Join(dir, "Ghostline-0.9.0-macos-arm64.dmg")
			require.NoError(t, os.WriteFile(p, []byte("dmg"), 0o600))
			return p, nil
		},
		AttachDMG: func(_ context.Context, _, mp string) error {
			makeFakeApp(t, mp, []byte("gui"), []byte("daemon"))
			return nil
		},
		DetachDMG: func(context.Context, string) error {
			select {
			case <-inCancel:
			default:
				close(inCancel)
				<-releaseCancel
			}
			return nil
		},
		Ditto:          func(_ context.Context, src, dst string) error { return copyTree(src, dst) },
		CodesignVerify: func(context.Context, string) error { return nil },
	}

	cancelDone := make(chan struct{})
	go func() {
		defer close(cancelDone)
		s.Cancel()
	}()
	<-inCancel

	// While Cancel is cleaning up, Prepare and Commit must fail with ErrUpdateBusy.
	_, err := s.Prepare(context.Background(), "v0.9.0")
	require.ErrorIs(t, err, updater.ErrUpdateBusy)
	require.ErrorIs(t, s.Commit(false, 501), updater.ErrUpdateBusy)

	close(releaseCancel)
	<-cancelDone

	_, statErr := os.Stat(dl)
	require.True(t, os.IsNotExist(statErr))
	_, statErr = os.Stat(stage)
	require.True(t, os.IsNotExist(statErr))

	// After Cancel finishes, busy is cleared so a new Prepare succeeds.
	staged, err := s.Prepare(context.Background(), "v0.9.0")
	require.NoError(t, err)
	require.Equal(t, "v0.9.0", staged.Tag)
}
