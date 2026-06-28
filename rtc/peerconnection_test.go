// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package rtc

import (
	"sync"
	"testing"
	"time"
)

// TestDataChannelEndToEnd establishes two PeerConnections, exchanges SDP and
// candidates manually (simulating signaling), and verifies a DataChannel
// message round-trips. This exercises the full ICE/DTLS/SCTP stack.
func TestDataChannelEndToEnd(t *testing.T) {
	cfg := Configuration{} // no STUN; host candidates over loopback suffice

	offerer, err := NewPeerConnection(cfg)
	if err != nil {
		t.Fatalf("offerer: %v", err)
	}
	defer offerer.Close()

	answerer, err := NewPeerConnection(cfg)
	if err != nil {
		t.Fatalf("answerer: %v", err)
	}
	defer answerer.Close()

	// Wire signaling: forward descriptions and candidates between peers.
	offerer.OnLocalDescription(func(d Description) {
		if err := answerer.SetRemoteDescription(d); err != nil {
			t.Errorf("answerer SetRemoteDescription: %v", err)
		}
	})
	answerer.OnLocalDescription(func(d Description) {
		if err := offerer.SetRemoteDescription(d); err != nil {
			t.Errorf("offerer SetRemoteDescription: %v", err)
		}
	})
	offerer.OnLocalCandidate(func(c Candidate) {
		_ = answerer.AddRemoteCandidate(c)
	})
	answerer.OnLocalCandidate(func(c Candidate) {
		_ = offerer.AddRemoteCandidate(c)
	})

	var (
		mu       sync.Mutex
		received string
	)
	gotMsg := make(chan struct{}, 1)

	answerer.OnDataChannel(func(dc *DataChannel) {
		dc.OnString(func(s string) {
			mu.Lock()
			received = s
			mu.Unlock()
			select {
			case gotMsg <- struct{}{}:
			default:
			}
		})
	})

	opened := make(chan struct{}, 1)
	dc, err := offerer.CreateDataChannel("test", nil)
	if err != nil {
		t.Fatalf("CreateDataChannel: %v", err)
	}
	dc.OnOpen(func() {
		select {
		case opened <- struct{}{}:
		default:
		}
	})

	select {
	case <-opened:
	case <-time.After(15 * time.Second):
		t.Fatal("data channel did not open in time")
	}

	if err := dc.Send("hello gowebrtc"); err != nil {
		t.Fatalf("send: %v", err)
	}

	select {
	case <-gotMsg:
	case <-time.After(5 * time.Second):
		t.Fatal("did not receive message in time")
	}

	mu.Lock()
	defer mu.Unlock()
	if received != "hello gowebrtc" {
		t.Fatalf("got %q, want %q", received, "hello gowebrtc")
	}
}
