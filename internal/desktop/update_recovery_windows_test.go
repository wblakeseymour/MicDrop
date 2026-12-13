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
