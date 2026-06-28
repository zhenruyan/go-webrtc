// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhenruyan/go-webrtc/rtc"
	"github.com/zhenruyan/go-webrtc/signaling"
)

// TestClientSDKEndToEnd spins up an in-process signaling server and verifies
// that two client SDK peers can connect through it and exchange DataChannel
// messages in both directions.
func TestClientSDKEndToEnd(t *testing.T) {
	sig := signaling.NewServer()
	sig.Logf = func(string, ...interface{}) {} // quiet
	ts := httptest.NewServer(http.HandlerFunc(sig.ServeHTTP))
	defer ts.Close()
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http")

	cfg := rtc.Configuration{}
	alice := New("alice", cfg)
	bob := New("bob", cfg)
	defer alice.Close()
	defer bob.Close()

	gotOnBob := make(chan string, 1)
	gotOnAlice := make(chan string, 1)

	bob.OnDataChannel = func(peer string, dc *rtc.DataChannel) {
		dc.OnString(func(s string) { gotOnBob <- s })
		dc.OnOpen(func() { _ = dc.Send("hi from bob") })
	}

	if err := bob.Connect(wsURL); err != nil {
		t.Fatalf("bob connect: %v", err)
	}
	if err := alice.Connect(wsURL); err != nil {
		t.Fatalf("alice connect: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	dc, err := alice.Dial("bob", "chat")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	dc.OnString(func(s string) { gotOnAlice <- s })
	dc.OnOpen(func() { _ = dc.Send("hi from alice") })

	if !alice.WaitConnected("bob", 15*time.Second) {
		t.Fatal("connection not established")
	}

	select {
	case m := <-gotOnBob:
		if m != "hi from alice" {
			t.Fatalf("bob got %q", m)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("bob received no message")
	}

	select {
	case m := <-gotOnAlice:
		if m != "hi from bob" {
			t.Fatalf("alice got %q", m)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("alice received no message")
	}
}
