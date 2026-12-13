//go:build windows

package desktop

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/maskarauder/MicDrop/internal/updater"
)

// failedInstall is a window without native controls whose host is running and
// whose installer blocks until the test lets it fail. The test goroutine plays
// the UI thread: it calls the window's own handlers and failedUpdate, the part
// of a tick that deals with a failed install.
type failedInstall struct {
	t       *testing.T
	u       *desktopWindow
	runs    chan Settings // Settings of every host run, in order.
	cleanup chan struct{} // Closed to let a stopping host finish.
	fail    chan struct{} // Closed to make the installer fail.
	failure error
}

func newFailedInstall(t *testing.T) *failedInstall {
	t.Helper()
	f := &failedInstall{t: t, runs: make(chan Settings, 8), cleanup: make(chan struct{}), fail: make(chan struct{}),
		failure: errors.New("installer signature did not match")}
	controller := NewController(Backend{Run: func(ctx context.Context, s Settings, _ <-chan Command, emit func(Event)) error {
		f.runs <- s
		emit(Event{Kind: "ready"})
		<-ctx.Done()
		<-f.cleanup
		return nil
	}})
	updates := newUpdateManager(Backend{CanInstall: true, InstallUpdate: func(context.Context, updater.Release, func(string)) error {
		<-f.fail
		return f.failure
	}})
	f.u = &desktopWindow{controller: controller, updates: updates, settings: Defaults(), directory: t.TempDir()}
	t.Cleanup(func() {
		updates.Close()
		f.finishCleanup()
		select {
		case <-controller.Stop():
		case <-time.After(2 * time.Second):
			t.Error("host did not stop")
		}
	})
	if err := controller.Start(f.u.settings); err != nil {
		t.Fatal(err)
	}
	f.nextRun(f.u.settings.Port)
	return f
}

func (f *failedInstall) finishCleanup() {
	select {
	case <-f.cleanup:
	default:
		close(f.cleanup)
	}
}

func (f *failedInstall) phase() string { return f.u.controller.Snapshot().Phase }

func (f *failedInstall) await(what string, ok func() bool) {
	f.t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			f.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

// nextRun waits for the host to start again and checks the port it was given.
func (f *failedInstall) nextRun(port int) {
	f.t.Helper()
	select {
	case s := <-f.runs:
		if s.Port != port {
			f.t.Fatalf("host started on port %d, want %d", s.Port, port)
		}
	case <-time.After(2 * time.Second):
		f.t.Fatalf("host did not start on port %d", port)
	}
	f.await("the host to be ready", func() bool { return f.phase() == "ready" })
}

// confirmInstall is what the Install update handler does once the user has
// answered Yes.
func (f *failedInstall) confirmInstall() {
	f.t.Helper()
	if !f.u.updates.StartInstall(testUpdateRelease()) {
		f.t.Fatal("the install did not start")
	}
	f.u.stopForUpdate(f.phase())
}

func (f *failedInstall) stopped() {
	f.t.Helper()
	f.finishCleanup()
	f.await("the host to stop", func() bool { return f.phase() == "stopped" })
}

// settled lets a stopping host finish; a host the user started again stays up.
func (f *failedInstall) settled() {
	f.t.Helper()
	f.finishCleanup()
	f.await("the host to settle", func() bool { return f.phase() != "stopping" })
}

func (f *failedInstall) failInstall() {
	f.t.Helper()
	close(f.fail)
	f.await("the install to end", func() bool { return !f.u.updates.Snapshot().Installing })
}

// noRun fails if the host starts although nothing asked it to.
func (f *failedInstall) noRun() {
	f.t.Helper()
	for range 3 {
		if err := f.u.failedUpdate(); err != nil {
			f.t.Fatalf("the failure was reported twice: %v", err)
		}
	}
	select {
	case s := <-f.runs:
		f.t.Fatalf("host started again on port %d", s.Port)
	case <-time.After(50 * time.Millisecond):
	}
	if f.u.resumeHost != nil && !f.u.closing {
		f.t.Fatal("a restart is still pending")
	}
}

// A host stopped for Install update comes back when the installer never
// starts, but a Stop, Start, Save or Exit after the install began is the newer
// choice, and so is a Stop that was already under way.
func TestFailedInstallPutsTheHostBackUnlessTheUserMovedOn(t *testing.T) {
	const saved = 9876
	original := Defaults().Port
	for _, tc := range []struct {
		name  string
		then  func(f *failedInstall)
		phase string // After the failure has been dealt with.
		quiet bool   // The window is closing: nothing is shown.
	}{
		{name: "nothing else happened", then: func(*failedInstall) {}, phase: "ready"},
		{name: "Stop", then: func(f *failedInstall) { f.u.action(idStop) }, phase: "stopped"},
		{name: "Save with another port", then: func(f *failedInstall) {
			f.stopped()
			s := f.u.settings
			s.Port = saved
			if err := f.u.saveSettings(s); err != nil {
				f.t.Fatal(err)
			}
		}, phase: "stopped"},
		{name: "Save, Start and Stop", then: func(f *failedInstall) {
			f.stopped()
			s := f.u.settings
			s.Port = saved
			if err := f.u.saveSettings(s); err != nil {
				f.t.Fatal(err)
			}
			if err := f.u.controller.Start(f.u.settings); err != nil {
				f.t.Fatal(err)
			}
			f.nextRun(saved)
			f.u.action(idStop)
			f.stopped()
		}, phase: "stopped"},
		{name: "Start", then: func(f *failedInstall) {
			f.stopped()
			if err := f.u.saveSettings(f.u.settings); err != nil {
				f.t.Fatal(err)
			}
			if err := f.u.controller.Start(f.u.settings); err != nil {
				f.t.Fatal(err)
			}
			f.nextRun(original)
		}, phase: "ready"},
		{name: "Exit", then: func(f *failedInstall) { f.u.action(idExit) }, phase: "stopped", quiet: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFailedInstall(t)
			f.confirmInstall()
			tc.then(f)
			f.settled()
			f.failInstall()
			err := f.u.failedUpdate()
			if tc.quiet {
				if err != nil {
					t.Fatalf("a closing window reported %v", err)
				}
			} else if !errors.Is(err, f.failure) {
				t.Fatalf("the failure was not reported: %v", err)
			}
			if tc.name == "nothing else happened" {
				// The host is on its way back before the error is shown.
				if f.phase() == "stopped" {
					t.Fatal("the error came before the restart")
				}
				f.nextRun(original)
			}
			f.noRun()
			if got := f.phase(); got != tc.phase {
				t.Fatalf("host is %s, want %s", got, tc.phase)
			}
		})
	}
}

func TestFailedInstallLeavesAStopThatWasUnderWay(t *testing.T) {
	f := newFailedInstall(t)
	f.u.action(idStop)
	if f.phase() != "stopping" {
		t.Fatal("the host finished stopping too early for this test")
	}
	f.confirmInstall()
	f.stopped()
	f.failInstall()
	if err := f.u.failedUpdate(); !errors.Is(err, f.failure) {
		t.Fatalf("the failure was not reported: %v", err)
	}
	f.noRun()
	if f.phase() != "stopped" {
		t.Fatal("the user's Stop was undone")
	}
}

// The restart waits for the old host's cleanup, for an open dialog and for a
// background job; the error waits with it, so it cannot hold the restart up.
func TestFailedInstallWaitsBeforeItPutsTheHostBack(t *testing.T) {
	for _, hold := range []string{"cleanup", "dialog", "job"} {
		t.Run(hold, func(t *testing.T) {
			f := newFailedInstall(t)
			f.confirmInstall()
			switch hold {
			case "dialog":
				f.stopped()
				f.u.modal = true
			case "job":
				f.stopped()
				f.u.busy = true
			}
			f.failInstall()
			for range 3 {
				if err := f.u.failedUpdate(); err != nil {
					t.Fatalf("the failure was reported during the %s: %v", hold, err)
				}
			}
			select {
			case s := <-f.runs:
				t.Fatalf("host started on port %d during the %s", s.Port, hold)
			case <-time.After(50 * time.Millisecond):
			}
			f.u.modal, f.u.busy = false, false
			f.stopped()
			if err := f.u.failedUpdate(); !errors.Is(err, f.failure) {
				t.Fatalf("the failure was not reported after the %s: %v", hold, err)
			}
			f.nextRun(Defaults().Port)
			f.noRun()
		})
	}
}
