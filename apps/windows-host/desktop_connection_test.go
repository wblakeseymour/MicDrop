package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maskarauder/MicDrop/internal/desktop"
	"github.com/maskarauder/MicDrop/internal/diagnostics"
	"github.com/maskarauder/MicDrop/internal/phonecontrol"
	"github.com/maskarauder/MicDrop/internal/rtc"
	"github.com/maskarauder/MicDrop/internal/session"
)

func TestDesktopMetricsUsePhoneObservationsNotConfiguredBufferLatency(t *testing.T) {
	rtt, buffer, queue := 15.0, 60.0, 300.0
	now := time.Now()
	phone := &session.PhoneStatus{Client: "phone", UpdatedAt: now, ReportAt: now.Add(-time.Second), Report: &diagnostics.AndroidReport{
		Metrics: map[string]*float64{"rtt_ms": &rtt, "buffer_ms": &buffer}, Output: &diagnostics.Output{EstimatedQueueMS: &queue},
		Microphone: &diagnostics.Microphone{State: "muted"},
	}}
	view := desktopPhoneState(phone, &rtc.Status{Direction: "duplex", BridgeBufferFrames: 1056, BridgeMixRate: 48000})
	if view.Mode != "Duplex · microphone muted" || *view.Metrics.RTTMS != 15 || *view.Metrics.PlaybackBufferMS != 60 || *view.Metrics.OutputQueueMS != 300 || view.Metrics.JitterMS != nil || !view.MetricsAt.Equal(phone.ReportAt) {
		t.Fatal(view)
	}
	phone.Report = nil
	view = desktopPhoneState(phone, &rtc.Status{Direction: "phone_microphone", BridgeBufferFrames: 1056, BridgeMixRate: 48000})
	if view.Mode != "Phone microphone" || view.Metrics.RTTMS != nil || view.Metrics.PlaybackBufferMS != nil || view.Metrics.OutputQueueMS != nil {
		t.Fatal("missing telemetry must stay unavailable", view)
	}
}

func TestDesktopRowCarriesTheOffersSettingsCapability(t *testing.T) {
	key := strings.Repeat("b", 64)
	manager := resetTestManager(t, &resetTestStore{data: resetTestState(strings.Repeat("a", 64), key)})
	for _, negotiated := range []bool{false, true} {
		host, err := session.NewPairedHost(resetTestAuthority{manager}, func(time.Time, session.OfferOptions) (session.Resources, error) {
			return session.Resources{ID: 7, Peer: &resetTestPeer{}}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "https://192.168.1.2/offer", strings.NewReader(`{"version":3}`))
		r.Header.Set("X-Test-Key", key)
		if negotiated {
			r.Header.Set(phonecontrol.Header, "1")
		}
		w := httptest.NewRecorder()
		host.ServeHTTP(w, r)
		phone := host.PhoneStatus()
		host.Close("test_complete")
		if w.Code != 200 || phone == nil {
			t.Fatal(negotiated, w.Code, w.Body.String())
		}
		// Before any snapshot, only the flag tells an older phone apart.
		if row := desktopPhoneState(phone, nil); row.Key != key || row.Settings != nil || row.SettingsSupported != negotiated {
			t.Fatal(negotiated, row)
		}
	}
	snapshot := &phonecontrol.Snapshot{Version: phonecontrol.Version, Revision: strings.Repeat("a", 64)}
	row := desktopPhoneState(&session.PhoneStatus{Client: "phone", Control: snapshot, ControlNegotiated: true, Pending: true, Message: "Setting applied on the phone."}, nil)
	if row.Settings != snapshot || !row.SettingsSupported || !row.SettingsPending || row.SettingsMessage != "Setting applied on the phone." {
		t.Fatal(row)
	}
}

func TestSessionBeginForwardsOnlyTheHostsResumeLabel(t *testing.T) {
	key := strings.Repeat("b", 64)
	manager := resetTestManager(t, &resetTestStore{data: resetTestState(strings.Repeat("a", 64), key)})
	for _, tc := range []struct{ resume, reason, want string }{
		{"", "", ""}, {"1", "", ""}, {"1", "manual", "manual"}, {"1", "automatic", "automatic"},
		{"1", "focus_regain", "focus_regain"}, {"1", "accessory", ""},
	} {
		var begun desktop.Event
		host, err := session.NewPairedHost(resetTestAuthority{manager}, func(_ time.Time, offer session.OfferOptions) (session.Resources, error) {
			begun = desktopSessionBegin(7, offer)
			return session.Resources{Peer: &resetTestPeer{}}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "https://192.168.1.2/offer", strings.NewReader(`{"version":3}`))
		r.Header.Set("X-Test-Key", key)
		if tc.resume != "" {
			r.Header.Set("X-MicDrop-Session-Resume", tc.resume)
		}
		if tc.reason != "" {
			r.Header.Set("X-MicDrop-Session-Resume-Reason", tc.reason)
		}
		w := httptest.NewRecorder()
		host.ServeHTTP(w, r)
		host.Close("test_complete")
		if w.Code != 200 || begun.Kind != "session_begin" || begun.Session != 7 || begun.PhoneKey != key ||
			begun.Resuming != (tc.resume == "1") || begun.ResumeReason != tc.want {
			t.Fatal(tc, w.Code, w.Body.String(), begun)
		}
	}
}

// The phone only learns "HTTP 500" and sends its owner to the desktop app, so
// the desktop has to show the cause the host already knows.
func TestDesktopSaysWhyASessionCouldNotStart(t *testing.T) {
	key := strings.Repeat("b", 64)
	manager := resetTestManager(t, &resetTestStore{data: resetTestState(strings.Repeat("a", 64), key)})
	cause := desktop.ValidateDevices(desktop.Settings{CaptureDevice: "unplugged"}, []desktop.AudioDevice{{ID: "speakers", Default: true}})
	if cause == nil {
		t.Fatal("a missing endpoint passed validation")
	}
	ended, answered := make(chan struct{}), make(chan int, 1)
	controller := desktop.NewController(desktop.Backend{Run: func(ctx context.Context, _ desktop.Settings, _ <-chan desktop.Command, emit func(desktop.Event)) error {
		host, err := session.NewPairedHost(resetTestAuthority{manager}, func(_ time.Time, offer session.OfferOptions) (session.Resources, error) {
			emit(desktopSessionBegin(7, offer))
			return session.Resources{ID: 7, End: func(reason string, _ error, _ *rtc.Status) {
				for _, event := range desktopSessionEnd(7, reason, cause) {
					emit(event)
				}
				close(ended)
			}}, cause
		})
		if err != nil {
			return err
		}
		emit(desktop.Event{Kind: "ready"})
		answered <- resetTestOffer(host, key).Code
		<-ctx.Done()
		host.Close("host_stopped")
		return nil
	}})
	if err := controller.Start(desktop.Defaults()); err != nil {
		t.Fatal(err)
	}
	defer func() { <-controller.Stop() }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the failed session never ended")
	}
	state := controller.Snapshot()
	if code := <-answered; code != 500 || state.Phase != "ready" || state.Status != "Ready for a paired phone" || state.Message != cause.Error() {
		t.Fatal(code, state.Phase, state.Status, state.Message)
	}
}

func TestOnlyAFailedSetupAddsItsCauseToTheSessionEnd(t *testing.T) {
	cause := errors.New("setup failed")
	for _, tc := range []struct {
		ended string
		cause error
		extra bool
	}{
		{"session_initialization_failed", cause, true},
		{"session_initialization_failed", nil, false},
		// The host stopped, or the phone cancelled, before a failed setup was reported.
		{"host_stopped", cause, false},
		{"offer_cancelled", cause, false},
		{"receiver_stop", nil, false},
	} {
		events := desktopSessionEnd(7, tc.ended, tc.cause)
		if end := events[0]; end.Kind != "session_end" || end.Session != 7 || end.Message != tc.ended {
			t.Fatal(tc, events)
		}
		if tc.extra {
			if len(events) != 2 || events[1].Kind != "message" || events[1].Message != cause.Error() {
				t.Fatal(tc, events)
			}
		} else if len(events) != 1 {
			t.Fatal(tc, events)
		}
	}
}
