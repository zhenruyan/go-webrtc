// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package gowebrtc is the module root for gowebrtc, a pure-Go WebRTC library
// with a libdatachannel-style API.
//
// The functional code lives in subpackages:
//
//   - rtc       core API: PeerConnection and DataChannel (libdatachannel style)
//   - signaling JSON signaling protocol and a WebSocket relay server
//   - client    high-level Go SDK combining rtc and signaling
//
// A browser web SDK with the same signaling protocol lives under web/, and
// runnable commands under cmd/ (signaling-server, p2p).
//
// gowebrtc is pure Go: it builds with CGO_ENABLED=0 and needs no C toolchain.
// The underlying ICE/DTLS/SCTP transport is provided by pion/webrtc.
package gowebrtc
