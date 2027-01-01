package main

import (
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestHostShutdownSignalsIncludeTermination(t *testing.T) {
	got := hostShutdownSignals()
	want := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if runtime.GOOS != "windows" {
		want = append(want, syscall.SIGHUP)
	}
	if len(got) != len(want) {
		t.Fatalf("hostShutdownSignals() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("hostShutdownSignals() = %v, want %v", got, want)
		}
	}
}

func TestUnixTerminationCancelsHostShutdownContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix termination signals")
	}
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			ctx, stop := notifyHostShutdown()
			defer stop()
			if err := syscall.Kill(os.Getpid(), sig); err != nil {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
				t.Fatalf("%s did not cancel the host shutdown context", sig)
			}
		})
	}
}
