package desktop

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestListenerFailureRetiresDisplayedInvitation(t *testing.T) {
	started := make(chan func(Event), 1)
	crash := make(chan struct{})
	c := NewController(Backend{Run: func(ctx context.Context, _ Settings, _ <-chan Command, emit func(Event)) error {
		emit(Event{Kind: "ready", Message: "LAN control: 192.168.1.2:9844", ReplaceOnStop: true})
		started <- emit
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-crash:
			return errors.New("LAN address is no longer available; stop and start the host with the new address")
		}
	}})
	if err := c.Start(Defaults()); err != nil {
		t.Fatal(err)
	}
	emit := <-started
	emit(Event{Kind: "invitation", Link: "micdrop://pair/v1/stale-after-address-change", Expires: time.Now().Add(time.Minute), WindowID: 1})
	if got := c.Snapshot(); got.Link == "" {
		t.Fatal("invitation was not displayed")
	}
	close(crash)
	deadline := time.Now().Add(time.Second)
	for c.Snapshot().Phase != "stopped" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	got := c.Snapshot()
	if got.Phase != "stopped" || got.Link != "" || got.Pending.ID != "" {
		t.Fatalf("listener failure left a stale invitation: %+v", got)
	}
}

func TestRestartDoesNotRevivePreviousInvitation(t *testing.T) {
	c, emit, _ := testController(t, nil)
	emit(Event{Kind: "invitation", Link: "micdrop://pair/v1/first-run", Expires: time.Now().Add(time.Minute), WindowID: 3})
	if c.Snapshot().Link == "" {
		t.Fatal("first invitation missing")
	}
	<-c.Stop()
	if got := c.Snapshot(); got.Link != "" {
		t.Fatalf("stop left invitation %q", got.Link)
	}
	if err := c.Start(Defaults()); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for c.Snapshot().Phase != "ready" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := c.Snapshot(); got.Link != "" {
		t.Fatalf("restart revived invitation %q", got.Link)
	}
}
