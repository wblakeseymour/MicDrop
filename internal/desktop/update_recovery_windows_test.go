// SPDX-License-Identifier: MPL-2.0
//go:build windows

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/maskarauder/MicDrop/internal/updater"
)

// failedInstall is a window without native controls whose host is running and
// whose installer blocks until the test lets it fail. The test goroutine plays
// the UI thread: it calls the window's own handlers and failedUpdate, the part
// of a tick that deals with a failed install.
type failedInstall struct {
	t        *testing.T
	u        *desktopWindow
	runs     chan Settings // Settings of every host run, in order.
	crash    chan error    // Makes the running host fail on its own.
	cleanup  chan struct{} // Closed to let a stopping host finish.
	outcomes chan error    // How the running install ends.
	failure  error
}

func newFailedInstall(t *testing.T) *failedInstall {
	t.Helper()
	f := &failedInstall{t: t, runs: make(chan Settings, 8), crash: make(chan error), cleanup: make(chan struct{}),
		outcomes: make(chan error), failure: errors.New("installer signature did not match")}
	controller := NewController(Backend{Run: func(ctx context.Context, s Settings, _ <-chan Command, emit func(Event)) error {
		f.runs <- s
		emit(Event{Kind: "ready"})
		select {
		case err := <-f.crash:
			return err
		case <-ctx.Done():
		}
		<-f.cleanup
		return nil
	}})
	updates := newUpdateManager(Backend{CanInstall: true, InstallUpdate: func(ctx context.Context, _ updater.Release, _ func(string)) error {
		select {
		case err := <-f.outcomes:
			return err
		case <-ctx.Done(): // Exit cancels a running install.
			return ctx.Err()
		}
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

// failInstall ends the running install with err, if one is still running.
func (f *failedInstall) failInstall(err error) {
	f.t.Helper()
	if f.u.updates.Snapshot().Installing {
		select {
		case f.outcomes <- err:
		case <-f.u.updates.ctx.Done(): // Exit cancelled it.
		}
	}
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
// choice. TestFailedInstallLeavesAStopThatWasUnderWay has the Stop before it.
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
		{name: "Save without a change", then: func(f *failedInstall) {
			f.stopped()
			if err := f.u.saveSettings(f.u.settings); err != nil {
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
		{name: "Start, and that host fails on its own", then: func(f *failedInstall) {
			f.stopped()
			if err := f.u.saveSettings(f.u.settings); err != nil {
				f.t.Fatal(err)
			}
			if err := f.u.controller.Start(f.u.settings); err != nil {
				f.t.Fatal(err)
			}
			f.nextRun(original)
			f.crash <- errors.New("audio device lost")
			f.await("the host to fail", func() bool { return f.phase() == "stopped" })
		}, phase: "stopped"},
		{name: "Exit while the failure waits for the old host", then: func(f *failedInstall) {
			f.failInstall(f.failure)
			if err := f.u.failedUpdate(); err != nil {
				f.t.Fatalf("the failure was reported while the old host was cleaning up: %v", err)
			}
			f.u.action(idExit)
		}, phase: "stopped", quiet: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFailedInstall(t)
			f.confirmInstall()
			tc.then(f)
			f.settled()
			f.failInstall(f.failure)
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
	f.failInstall(f.failure)
	if err := f.u.failedUpdate(); !errors.Is(err, f.failure) {
		t.Fatalf("the failure was not reported: %v", err)
	}
	f.noRun()
	if f.phase() != "stopped" {
		t.Fatal("the user's Stop was undone")
	}
}

// A failure that has not been shown yet is out of date once the user starts
// another install: it must neither be shown nor put the host back while that
// install is running. The host is still owed its restart if that one fails.
func TestFailedInstallYieldsToTheNextInstall(t *testing.T) {
	f := newFailedInstall(t)
	f.confirmInstall()
	f.failInstall(errors.New("download interrupted"))
	if err := f.u.failedUpdate(); err != nil {
		t.Fatalf("the failure was reported while the old host was cleaning up: %v", err)
	}
	f.confirmInstall()
	f.stopped()
	for range 3 {
		if err := f.u.failedUpdate(); err != nil {
			t.Fatalf("the earlier failure was reported during the next install: %v", err)
		}
	}
	select {
	case s := <-f.runs:
		t.Fatalf("host started on port %d during the next install", s.Port)
	case <-time.After(50 * time.Millisecond):
	}
	f.failInstall(f.failure)
	if err := f.u.failedUpdate(); !errors.Is(err, f.failure) {
		t.Fatalf("the next install's failure was not reported: %v", err)
	}
	f.nextRun(Defaults().Port)
	f.noRun()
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
			f.failInstall(f.failure)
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

// The same recovery in a real window, with its message boxes answered the way
// a user would: the host is back while the error is still on screen, and an
// edit that was never saved keeps the host stopped, so that the window never
// shows a port that the host is not using.
func TestWindowsFailedInstallRecovery(t *testing.T) {
	prevDelay := updateAutoCheckDelay
	updateAutoCheckDelay = 0
	defer func() { updateAutoCheckDelay = prevDelay }()

	class := fmt.Sprintf("MicDrop.Desktop.RecoveryTest.%d.%d", os.Getpid(), time.Now().UnixNano())
	runs := make(chan Settings, 8)
	fail := make(chan struct{})
	finished := make(chan error, 1)
	failure := errors.New("installer signature did not match (test fixture)")
	backend := Backend{
		Run: func(ctx context.Context, s Settings, _ <-chan Command, emit func(Event)) error {
			emit(Event{Kind: "ready", Message: "LAN control ready (test host)"})
			runs <- s
			<-ctx.Done()
			return nil
		},
		Devices: func() ([]AudioDevice, error) {
			return []AudioDevice{{ID: "speaker", Name: "Speakers (test fixture)", Default: true}}, nil
		},
		RemoteStatus: func() (string, error) { return "No remote configuration imported", nil },
		CanInstall:   true,
		CheckUpdate: func(context.Context, bool) (*updater.Release, error) {
			release := testUpdateRelease()
			return &release, nil
		},
		InstallUpdate: func(ctx context.Context, _ updater.Release, _ func(string)) error {
			select {
			case <-fail:
				return failure
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	directory := t.TempDir()
	settings := Defaults()
	settings.Notifications = false
	if err := SaveSettings(directory, settings); err != nil {
		t.Fatal(err)
	}
	go func() { finished <- runWindow(backend, directory, true, class) }()

	nextRun := func() Settings {
		t.Helper()
		select {
		case s := <-runs:
			return s
		case err := <-finished:
			t.Fatalf("recovery test window closed: %v", err)
		case <-time.After(10 * time.Second):
			t.Fatal("the host did not start")
		}
		return Settings{}
	}
	first := nextRun()
	classPtr := wide(class)
	hwnd, _, _ := findWindow.Call(uintptr(unsafe.Pointer(classPtr)), 0)
	runtime.KeepAlive(classPtr)
	if hwnd == 0 {
		t.Fatal("owned recovery test window missing")
	}
	send(hwnd, wmShow, 0, 0)

	findWindowEx, getWindow := user32.NewProc("FindWindowExW"), user32.NewProc("GetWindow")
	// dialog returns the message box that the window has open and its text.
	dialog := func() (uintptr, string) {
		box, label := wide("#32770"), wide("Static")
		defer runtime.KeepAlive(box)
		defer runtime.KeepAlive(label)
		for d := uintptr(0); ; {
			d, _, _ = findWindowEx.Call(0, d, uintptr(unsafe.Pointer(box)), 0)
			if d == 0 {
				return 0, ""
			}
			if owner, _, _ := getWindow.Call(d, 4); owner != hwnd { // GW_OWNER
				continue
			}
			var text strings.Builder
			for c := uintptr(0); ; {
				c, _, _ = findWindowEx.Call(d, c, uintptr(unsafe.Pointer(label)), 0)
				if c == 0 {
					return d, text.String()
				}
				text.WriteString(textAt(c))
			}
		}
	}
	defer func() {
		for range 20 {
			d, _ := dialog()
			if d == 0 {
				break
			}
			for _, button := range []uintptr{7, 2, 1} { // No, Cancel, OK
				postMessage.Call(d, 0x111, button, 0)
			}
			time.Sleep(50 * time.Millisecond)
		}
		postMessage.Call(hwnd, 0x111, uintptr(idExit), 0)
		select {
		case err := <-finished:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Error("recovery test desktop Exit did not finish cleanup")
		}
	}()

	child := func(id int) uintptr {
		h, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, uintptr(id))
		if h == 0 {
			t.Fatalf("missing native control %d", id)
		}
		return h
	}
	wait := func(what string, condition func() bool) {
		t.Helper()
		end := time.Now().Add(5 * time.Second)
		for !condition() {
			if time.Now().After(end) {
				_, open := dialog()
				t.Fatalf("timed out waiting for %s (status %q, open message box %q)", what, textAt(child(idStatus)), open)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	// answer presses a button of the message box whose text contains want.
	answer := func(want string, button uintptr) {
		t.Helper()
		var d uintptr
		wait("a message box saying "+want, func() bool {
			var text string
			d, text = dialog()
			return d != 0 && strings.Contains(text, want)
		})
		postMessage.Call(d, 0x111, button, 0)
		wait("that message box to close", func() bool {
			open, _ := dialog()
			return open != d
		})
	}
	const yes, dismiss = 6, 2 // IDYES; Windows files the only button of an OK box under IDCANCEL.
	install := func() {
		t.Helper()
		wait("the Install update button", func() bool {
			enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(child(idUpdateBannerAction))
			return enabled != 0 && textAt(child(idUpdateBannerAction)) == "Install update"
		})
		postMessage.Call(hwnd, 0x111, uintptr(idUpdateBannerAction), 0)
		answer("Download and install MicDrop", yes)
	}
	failInstall := func() {
		t.Helper()
		select {
		case fail <- struct{}{}:
		case <-time.After(5 * time.Second):
			t.Fatal("no install was running")
		}
	}
	status := func(want string) {
		t.Helper()
		wait("the status "+want, func() bool { return textAt(child(idStatus)) == want })
	}

	status("Ready for a paired phone")
	install()
	failInstall()
	// The error box is still open when the host is back.
	if again := nextRun(); again != first {
		t.Fatalf("host came back with %+v, want %+v", again, first)
	}
	answer(failure.Error(), dismiss)
	status("Ready for a paired phone")

	// The port was edited but never saved: once to another port, once to
	// something that could not be saved at all.
	for _, typed := range []string{strconv.Itoa(first.Port + 1), ""} {
		install()
		status("Stopped")
		wait("an editable port", func() bool {
			style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(child(idPort), ^uintptr(15)) // GWL_STYLE
			return style&0x800 == 0                                                              // ES_READONLY
		})
		setText(child(idPort), typed)
		failInstall()
		answer(failure.Error(), dismiss)
		select {
		case s := <-runs:
			t.Fatalf("host came back on port %d although the window shows %q", s.Port, typed)
		case <-time.After(300 * time.Millisecond):
		}
		if got := textAt(child(idStatus)); got != "Stopped" {
			t.Fatalf("status = %q with the port showing %q, want Stopped", got, typed)
		}
		if got := textAt(child(idPort)); got != typed {
			t.Fatalf("the unsaved port %q became %q", typed, got)
		}
		setText(child(idPort), strconv.Itoa(first.Port))
		send(hwnd, 0x111, uintptr(idStart), 0)
		if again := nextRun(); again.Port != first.Port {
			t.Fatalf("Start ran the host on port %d, want %d", again.Port, first.Port)
		}
		status("Ready for a paired phone")
	}
}
