// SPDX-License-Identifier: MPL-2.0

package desktop

// SCRATCH, not for upstream: prints every control's rectangle at several
// window sizes, with and without the update banner, so two builds can be
// compared line by line.

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/maskarauder/MicDrop/internal/updater"
)

func TestScratchLayoutDump(t *testing.T) {
	prevDelay := updateAutoCheckDelay
	updateAutoCheckDelay = 0
	defer func() { updateAutoCheckDelay = prevDelay }()
	class := fmt.Sprintf("MicDrop.Desktop.ScratchDump.%d.%d", os.Getpid(), time.Now().UnixNano())
	started := make(chan struct{}, 1)
	finished := make(chan error, 1)
	release := &updater.Release{
		Version: "0.9.9", PageURL: updater.ReleasePageBaseURL + "0.9.9",
		AssetName: "MicDrop-0.9.9-windows-x64-setup.exe", AssetURL: updater.ReleaseDownloadBaseURL + "0.9.9/MicDrop-0.9.9-windows-x64-setup.exe",
		AssetBytes: 1024, AssetSHA256: strings.Repeat("a", 64),
	}
	backend := Backend{
		Run: func(ctx context.Context, _ Settings, _ <-chan Command, emit func(Event)) error {
			emit(Event{Kind: "ready", Message: "LAN control ready (test host)"})
			started <- struct{}{}
			<-ctx.Done()
			return nil
		},
		Devices:      func() ([]AudioDevice, error) { return []AudioDevice{{ID: "speaker", Name: "Speakers (test fixture)", Default: true}}, nil },
		RemoteStatus: func() (string, error) { return "No remote configuration imported", nil },
		CheckUpdate:  func(context.Context, bool) (*updater.Release, error) { return release, nil },
	}
	directory := t.TempDir()
	settings := Defaults()
	settings.Notifications = false
	if err := SaveSettings(directory, settings); err != nil {
		t.Fatal(err)
	}
	go func() { finished <- runWindow(backend, directory, true, class) }()
	select {
	case <-started:
	case err := <-finished:
		t.Fatalf("window did not start: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("startup timed out")
	}
	classPtr := wide(class)
	hwnd, _, _ := findWindow.Call(uintptr(unsafe.Pointer(classPtr)), 0)
	runtime.KeepAlive(classPtr)
	if hwnd == 0 {
		t.Fatal("window missing")
	}
	send(hwnd, wmShow, 0, 0)
	defer func() {
		postMessage.Call(hwnd, 0x111, uintptr(idExit), 0)
		<-finished
	}()
	visible := func(id int) bool {
		h, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, uintptr(id))
		v, _, _ := user32.NewProc("IsWindowVisible").Call(h)
		return v != 0
	}
	waitFor := func(condition func() bool) {
		end := time.Now().Add(5 * time.Second)
		for !condition() && time.Now().Before(end) {
			time.Sleep(20 * time.Millisecond)
		}
	}
	waitFor(func() bool { return visible(idUpdateBannerText) })
	dpi, _, _ := getDPI.Call(hwnd)
	dump := func(state string) {
		send(hwnd, 0, 0, 0)
		var client rect
		getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
		var lines []string
		for id := range activeWindow.controls {
			h, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, uintptr(id))
			var b rect
			user32.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&b)))
			user32.NewProc("MapWindowPoints").Call(0, hwnd, uintptr(unsafe.Pointer(&b)), 2)
			lines = append(lines, fmt.Sprintf("SCRATCH_LAYOUT %s id=%d %d,%d-%d,%d", state, id, b.Left, b.Top, b.Right, b.Bottom))
		}
		sort.Strings(lines)
		fmt.Printf("SCRATCH_LAYOUT %s client=%dx%d dpi=%d\n", state, client.Right, client.Bottom, dpi)
		for _, line := range lines {
			fmt.Println(line)
		}
	}
	for _, size := range [][2]uintptr{{720, 672}, {720, 698}, {720, 700}, {880, 704}, {880, 750}} {
		setWindowPos.Call(hwnd, 0, 0, 0, size[0]*dpi/96, size[1]*dpi/96, 0x16)
		for _, page := range []int{idAudio, idPhones} {
			send(hwnd, 0x111, uintptr(page), 0)
			dump(fmt.Sprintf("%dx%d banner page=%d", size[0], size[1], page))
		}
		send(hwnd, 0x111, uintptr(idUpdateBannerDismiss), 0)
		waitFor(func() bool { return !visible(idUpdateBannerText) })
		dump(fmt.Sprintf("%dx%d nobanner", size[0], size[1]))
		send(hwnd, 0x111, uintptr(idCheckUpdatesNow), 0)
		waitFor(func() bool { return visible(idUpdateBannerText) })
	}
}
