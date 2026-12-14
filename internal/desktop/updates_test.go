// SPDX-License-Identifier: MPL-2.0

package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maskarauder/MicDrop/internal/updater"
)

func TestUpdateManagerLifecycleBannerAndDeduplicatedNotice(t *testing.T) {
	rel := &updater.Release{
		Version:     "0.2.0",
		PageURL:     updater.ReleasePageBaseURL + "0.2.0",
		AssetName:   "MicDrop-0.2.0-windows-x64-setup.exe",
		AssetURL:    updater.ReleaseDownloadBaseURL + "0.2.0/MicDrop-0.2.0-windows-x64-setup.exe",
		AssetBytes:  1024,
		AssetSHA256: strings.Repeat("a", 64),
	}
	var calls atomic.Int32
	installDone := make(chan struct{})
	m := newUpdateManager(Backend{
		CanInstall: true,
		CheckUpdate: func(_ context.Context, manual bool) (*updater.Release, error) {
			calls.Add(1)
			return rel, nil
		},
		InstallUpdate: func(_ context.Context, got updater.Release, progress func(string)) error {
			if got.Version != "0.2.0" {
				return errors.New("wrong version")
			}
			progress("Verifying installer signature…")
			close(installDone)
			return nil
		},
	})
	defer m.Close()

	// Disabled auto-check must never invoke CheckUpdate.
	m.StartAutoCheck(false, 0)
	time.Sleep(30 * time.Millisecond)
	if calls.Load() != 0 {
		t.Fatalf("disabled auto-check invoked CheckUpdate %d times", calls.Load())
	}

	// Enabled auto-check discovers the update, shows banner, and emits one notice.
	m.StartAutoCheck(true, 0)
	deadline := time.Now().Add(2 * time.Second)
	for !m.Snapshot().BannerVisible {
		if time.Now().After(deadline) {
			t.Fatal("banner did not become visible after auto-check")
		}
		time.Sleep(10 * time.Millisecond)
	}
	snap := m.Snapshot()
	if snap.ActionLabel != "Install update" || !snap.CanInstall || !strings.Contains(snap.BannerText, "0.2.0") {
		t.Fatalf("unexpected update snapshot: %+v", snap)
	}
	note := m.TakeNotice()
	if note == nil || !strings.Contains(note.Title, "0.2.0") {
		t.Fatalf("expected one-time update notice, got %+v", note)
	}

	// Dismiss hides the banner; manual check brings it back without repeating the toast.
	m.Dismiss()
	if m.Snapshot().BannerVisible {
		t.Fatal("Dismiss did not hide banner")
	}
	m.CheckNow()
	deadline = time.Now().Add(2 * time.Second)
	for !m.Snapshot().BannerVisible {
		if time.Now().After(deadline) {
			t.Fatal("manual check did not re-show banner")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if dup := m.TakeNotice(); dup != nil {
		t.Fatalf("duplicate notice emitted for same version: %+v", dup)
	}

	// Install runs in background and clears installing state cleanly.
	if !m.StartInstall(*rel) {
		t.Fatal("StartInstall did not start the install")
	}
	select {
	case <-installDone:
	case <-time.After(2 * time.Second):
		t.Fatal("InstallUpdate was not called")
	}
	deadline = time.Now().Add(2 * time.Second)
	for m.Snapshot().Installing {
		if time.Now().After(deadline) {
			t.Fatal("Installing flag did not clear")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := m.TakeError(); err != nil {
		t.Fatalf("unexpected install error: %v", err)
	}
}

func testUpdateRelease() updater.Release {
	return updater.Release{
		Version:     "0.2.0",
		PageURL:     updater.ReleasePageBaseURL + "0.2.0",
		AssetName:   "MicDrop-0.2.0-windows-x64-setup.exe",
		AssetURL:    updater.ReleaseDownloadBaseURL + "0.2.0/MicDrop-0.2.0-windows-x64-setup.exe",
		AssetBytes:  1024,
		AssetSHA256: strings.Repeat("a", 64),
	}
}

// offering returns a manager that has found testUpdateRelease, as the window's
// has before anyone can press Install update.
func offering(backend Backend) *updateManager {
	rel := testUpdateRelease()
	backend.CheckUpdate = func(context.Context, bool) (*updater.Release, error) { return &rel, nil }
	m := newUpdateManager(backend)
	m.runCheck(true)
	return m
}

// The window puts the host back when an install fails, so it must learn of the
// failure exactly once, and not before Installing has cleared.
func TestUpdateManagerReportsFailedInstallOnce(t *testing.T) {
	failure := errors.New("installer signature did not match")
	release := make(chan struct{})
	m := offering(Backend{
		CanInstall: true,
		InstallUpdate: func(context.Context, updater.Release, func(string)) error {
			<-release
			return failure
		},
	})
	defer m.Close()

	if !m.StartInstall(testUpdateRelease()) {
		t.Fatal("StartInstall did not start the install")
	}
	if m.StartInstall(testUpdateRelease()) {
		t.Fatal("a second install started while the first was running")
	}
	if err := m.TakeError(); err != nil || !m.Snapshot().Installing {
		t.Fatalf("failure reported while installing: %v", err)
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for m.Snapshot().Installing {
		if time.Now().After(deadline) {
			t.Fatal("Installing flag did not clear")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := m.TakeError(); !errors.Is(err, failure) {
		t.Fatalf("failed install not reported once Installing cleared: %v", err)
	}
	if err := m.TakeError(); err != nil {
		t.Fatalf("failed install reported twice: %v", err)
	}
}

// A failure that nobody has collected must not pass for the next install's.
func TestUpdateManagerNewInstallDropsEarlierFailure(t *testing.T) {
	outcomes := make(chan error)
	m := offering(Backend{
		CanInstall: true,
		InstallUpdate: func(ctx context.Context, _ updater.Release, _ func(string)) error {
			select {
			case err := <-outcomes:
				return err
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
	defer m.Close()

	if !m.StartInstall(testUpdateRelease()) {
		t.Fatal("StartInstall did not start the install")
	}
	outcomes <- errors.New("download interrupted")
	deadline := time.Now().Add(2 * time.Second)
	for m.Snapshot().Installing {
		if time.Now().After(deadline) {
			t.Fatal("Installing flag did not clear")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !m.StartInstall(testUpdateRelease()) {
		t.Fatal("a second install did not start after the first failed")
	}
	if err := m.TakeError(); err != nil {
		t.Fatalf("the earlier failure was reported for a running install: %v", err)
	}
}

func TestUpdateManagerReportsNothingAfterClose(t *testing.T) {
	release := make(chan struct{})
	m := offering(Backend{
		CanInstall: true,
		InstallUpdate: func(context.Context, updater.Release, func(string)) error {
			<-release
			return errors.New("download interrupted")
		},
	})
	if !m.StartInstall(testUpdateRelease()) {
		t.Fatal("StartInstall did not start the install")
	}
	m.Close()
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for m.Snapshot().Installing {
		if time.Now().After(deadline) {
			t.Fatal("Installing flag did not clear")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := m.TakeError(); err != nil {
		t.Fatalf("a failure was reported after the window closed: %v", err)
	}
	if m.StartInstall(testUpdateRelease()) {
		t.Fatal("an install started after the window closed")
	}
}

// The user confirms one release. A check can end while they are being asked,
// and what they confirmed must not go to the installer if it is no longer the
// release on offer.
func TestUpdateManagerInstallsOnlyTheReleaseOnOffer(t *testing.T) {
	confirmed := testUpdateRelease()
	newer := confirmed
	newer.Version = "0.2.1"
	newer.PageURL = updater.ReleasePageBaseURL + newer.Version
	rebuilt := confirmed
	rebuilt.AssetSHA256 = strings.Repeat("b", 64)
	for _, tc := range []struct {
		name   string
		latest *updater.Release // What the check that ends during the confirmation finds.
		starts bool
	}{
		{"withdrawn", nil, false},
		{"replaced by a newer release", &newer, false},
		{"published again with another installer", &rebuilt, false},
		{"unchanged", &confirmed, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			latest := &confirmed
			installed := make(chan updater.Release, 1)
			m := newUpdateManager(Backend{
				CanInstall:  true,
				CheckUpdate: func(context.Context, bool) (*updater.Release, error) { return latest, nil },
				InstallUpdate: func(_ context.Context, rel updater.Release, _ func(string)) error {
					installed <- rel
					return nil
				},
			})
			defer m.Close()
			m.runCheck(true)
			latest = tc.latest
			m.runCheck(true)

			if started := m.StartInstall(confirmed); started != tc.starts {
				t.Fatalf("StartInstall = %v, want %v", started, tc.starts)
			}
			wait := 50 * time.Millisecond
			if tc.starts {
				wait = 2 * time.Second
			}
			select {
			case rel := <-installed:
				if !tc.starts || rel != confirmed {
					t.Fatalf("the installer got %+v", rel)
				}
			case <-time.After(wait):
				if tc.starts {
					t.Fatal("the installer did not run")
				}
			}
		})
	}
}

// A check can still be under way when an install begins. Its answer must not
// take the place of the install's progress in the banner and the status.
func TestUpdateManagerIgnoresCheckThatEndsDuringInstall(t *testing.T) {
	rel := testUpdateRelease()
	asked, answer := make(chan struct{}, 2), make(chan *updater.Release, 1)
	answer <- &rel
	finish := make(chan struct{})
	m := newUpdateManager(Backend{
		CanInstall: true,
		CheckUpdate: func(ctx context.Context, _ bool) (*updater.Release, error) {
			asked <- struct{}{}
			select {
			case latest := <-answer:
				return latest, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
		InstallUpdate: func(ctx context.Context, _ updater.Release, _ func(string)) error {
			select {
			case <-finish:
			case <-ctx.Done():
			}
			return nil
		},
	})
	defer m.Close()
	defer close(finish)
	m.runCheck(true)
	<-asked

	done := make(chan struct{})
	go func() {
		m.runCheck(true)
		close(done)
	}()
	select {
	case <-asked:
	case <-time.After(2 * time.Second):
		t.Fatal("the second check did not start")
	}
	if !m.StartInstall(rel) {
		t.Fatal("StartInstall did not start the install")
	}
	installing := m.Snapshot()
	answer <- nil // Nothing newer any more.
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the second check did not end")
	}
	got := m.Snapshot()
	if !got.Installing || !got.BannerVisible || got.BannerText != installing.BannerText || got.StatusText != installing.StatusText {
		t.Fatalf("a check that ended during the install changed its progress from %+v to %+v", installing, got)
	}
}

func TestUpdateManagerFallsBackToDownloadWhenCannotInstall(t *testing.T) {
	m := newUpdateManager(Backend{
		CanInstall: false,
		CheckUpdate: func(_ context.Context, _ bool) (*updater.Release, error) {
			return &updater.Release{
				Version: "0.3.0",
				PageURL: updater.ReleasePageBaseURL + "0.3.0",
			}, nil
		},
	})
	defer m.Close()

	m.CheckNow()
	deadline := time.Now().Add(2 * time.Second)
	for !m.Snapshot().BannerVisible {
		if time.Now().After(deadline) {
			t.Fatal("banner did not appear")
		}
		time.Sleep(10 * time.Millisecond)
	}
	snap := m.Snapshot()
	if snap.CanInstall || snap.ActionLabel != "Download update" {
		t.Fatalf("expected Download update fallback, got %+v", snap)
	}
}

func TestUpdateManagerKeepsCheckingWhileRunning(t *testing.T) {
	var auto, manual atomic.Int32
	m := newUpdateManager(Backend{
		CheckUpdate: func(_ context.Context, isManual bool) (*updater.Release, error) {
			if isManual {
				manual.Add(1)
			} else {
				auto.Add(1)
			}
			return nil, nil
		},
	})
	defer m.Close()
	m.recheck = 5 * time.Millisecond

	waitForChecks := func(want int32, when string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for auto.Load() < want {
			if time.Now().After(deadline) {
				t.Fatalf("%s: %d automatic checks, want at least %d", when, auto.Load(), want)
			}
			time.Sleep(time.Millisecond)
		}
	}
	// settled returns the number of automatic checks once none is in flight.
	settled := func() int32 {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for m.Snapshot().Checking {
			if time.Now().After(deadline) {
				t.Fatal("automatic check did not finish")
			}
			time.Sleep(time.Millisecond)
		}
		return auto.Load()
	}

	m.StartAutoCheck(true, 0)
	waitForChecks(3, "running host")

	m.SetAutoCheck(false)
	stopped := settled()
	time.Sleep(50 * time.Millisecond)
	if got := auto.Load(); got != stopped {
		t.Fatalf("automatic checks went on after opting out: %d, then %d", stopped, got)
	}

	m.SetAutoCheck(true)
	waitForChecks(stopped+1, "after opting back in")

	m.Close()
	closed := settled()
	time.Sleep(50 * time.Millisecond)
	if got := auto.Load(); got != closed {
		t.Fatalf("automatic checks went on after Close: %d, then %d", closed, got)
	}
	if manual.Load() != 0 {
		t.Fatalf("%d automatic checks ran as manual checks", manual.Load())
	}
}

func TestUpdateManagerChecksWhenAutomaticChecksAreTurnedOn(t *testing.T) {
	var calls atomic.Int32
	m := newUpdateManager(Backend{
		CheckUpdate: func(context.Context, bool) (*updater.Release, error) {
			calls.Add(1)
			return nil, nil
		},
	})
	defer m.Close()

	m.StartAutoCheck(false, 0)
	time.Sleep(30 * time.Millisecond)
	if calls.Load() != 0 {
		t.Fatalf("disabled automatic checks invoked CheckUpdate %d times", calls.Load())
	}

	// Saved from Options: the next hourly look is too far away to wait for.
	m.SetAutoCheck(true)
	deadline := time.Now().Add(2 * time.Second)
	for calls.Load() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("turning automatic checks on did not check")
		}
		time.Sleep(time.Millisecond)
	}

	// Saving again without a change is not a reason to check.
	m.SetAutoCheck(true)
	time.Sleep(30 * time.Millisecond)
	if calls.Load() != 1 {
		t.Fatalf("saving an unchanged preference checked again: %d checks", calls.Load())
	}
}

// latestRelease answers every update check with a manifest for the version it
// returns, so that a test decides what the release page says and when.
type latestRelease func() string

func (latest latestRelease) RoundTrip(r *http.Request) (*http.Response, error) {
	v := latest()
	body, err := json.Marshal(updater.Manifest{Schema: 1, Version: v, Assets: []updater.Asset{
		{Name: updater.PlatformAssetName(v, "windows", "amd64"), Bytes: 1024, SHA256: strings.Repeat("a", 64)},
	}})
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header), Request: r}, nil
}

// A release can be withdrawn after MicDrop has offered it. The next automatic
// check that gets an answer must take the offer back, as Check for updates
// does; one that is not due yet has no answer and leaves the offer alone.
func TestUpdateManagerAutomaticCheckTakesBackWithdrawnOffer(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	latest, requests := "0.1.3", 0
	client := updater.NewClient(t.TempDir())
	client.CurrentVersion, client.GOOS, client.GOARCH = "0.1.2", "windows", "amd64"
	client.Now = func() time.Time { return now }
	client.HTTPClient = &http.Client{Transport: latestRelease(func() string {
		requests++
		return latest
	})}
	m := newUpdateManager(Backend{
		CanInstall:    true,
		CheckUpdate:   client.Check,
		InstallUpdate: func(context.Context, updater.Release, func(string)) error { return nil },
	})
	defer m.Close()
	m.SetAutoCheck(true)

	m.runCheck(false)
	offered := m.Snapshot()
	if requests != 1 || !offered.BannerVisible || !offered.CanInstall || offered.Available.Version != "0.1.3" {
		t.Fatalf("0.1.3 was not offered after %d requests: %+v", requests, offered)
	}

	// The release is withdrawn, but an hour later no check is due.
	latest = "0.1.2"
	now = now.Add(time.Hour)
	m.runCheck(false)
	if got := m.Snapshot(); requests != 1 || !got.BannerVisible || got.StatusText != offered.StatusText {
		t.Fatalf("a check that was not due changed the offer after %d requests: %+v", requests, got)
	}

	now = now.Add(updater.AutoCheckInterval)
	m.runCheck(false)
	got := m.Snapshot()
	if requests != 2 || got.Available != nil || got.BannerVisible || got.CanInstall {
		t.Fatalf("the withdrawn release is still on offer after %d requests: %+v", requests, got)
	}
	if !strings.Contains(got.StatusText, "is up to date") {
		t.Fatalf("status after the offer was taken back: %q", got.StatusText)
	}
	if note := m.TakeNotice(); note != nil {
		t.Fatalf("the withdrawn release is still announced: %+v", note)
	}
}

// What an automatic check may change besides taking an offer back: nothing.
func TestUpdateManagerAutomaticCheckOtherwiseStaysQuiet(t *testing.T) {
	rel := testUpdateRelease()
	var answer func() (*updater.Release, error)
	m := newUpdateManager(Backend{
		CheckUpdate: func(context.Context, bool) (*updater.Release, error) { return answer() },
	})
	defer m.Close()
	m.SetAutoCheck(true)
	launched := m.Snapshot().StatusText

	// Nothing newer, nothing on offer: the status stays as it was at launch.
	answer = func() (*updater.Release, error) { return nil, nil }
	m.runCheck(false)
	if got := m.Snapshot().StatusText; got != launched {
		t.Fatalf("an automatic check with nothing to report changed the status to %q", got)
	}

	// A check that fails knows nothing about the release that is on offer.
	answer = func() (*updater.Release, error) { return &rel, nil }
	m.runCheck(false)
	offered := m.Snapshot()
	answer = func() (*updater.Release, error) {
		return nil, errors.New("could not reach GitHub to check for updates")
	}
	m.runCheck(false)
	if got := m.Snapshot(); !got.BannerVisible || got.StatusText != offered.StatusText {
		t.Fatalf("a failed automatic check changed the offer: %+v", got)
	}
}
