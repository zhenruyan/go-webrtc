// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package rtc provides a libdatachannel-style WebRTC API for Go.
//
// The API intentionally mirrors paullouisageneau/libdatachannel: a
// PeerConnection exposes callback setters (OnLocalDescription, OnStateChange,
// OnDataChannel, ...) and DataChannels expose OnOpen/OnMessage/OnClosed, so
// cross-environment (browser <-> native) applications are easy to design.
//
// Internally the heavy lifting (ICE, DTLS, SCTP) is delegated to pion/webrtc.
package rtc

import "github.com/pion/webrtc/v4"

// State mirrors rtc::PeerConnection::State.
type State int

const (
	StateNew State = iota
	StateConnecting
	StateConnected
	StateDisconnected
	StateFailed
	StateClosed
)

func (s State) String() string {
	switch s {
	case StateNew:
		return "new"
	case StateConnecting:
		return "connecting"
	case StateConnected:
		return "connected"
	case StateDisconnected:
		return "disconnected"
	case StateFailed:
		return "failed"
	case StateClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// GatheringState mirrors rtc::PeerConnection::GatheringState.
type GatheringState int

const (
	GatheringNew GatheringState = iota
	GatheringInProgress
	GatheringComplete
)

func (g GatheringState) String() string {
	switch g {
	case GatheringNew:
		return "new"
	case GatheringInProgress:
		return "in-progress"
	case GatheringComplete:
		return "complete"
	default:
		return "unknown"
	}
}

// SignalingState mirrors rtc::PeerConnection::SignalingState.
type SignalingState int

const (
	SignalingStable SignalingState = iota
	SignalingHaveLocalOffer
	SignalingHaveRemoteOffer
	SignalingHaveLocalPranswer
	SignalingHaveRemotePranswer
)

func (s SignalingState) String() string {
	switch s {
	case SignalingStable:
		return "stable"
	case SignalingHaveLocalOffer:
		return "have-local-offer"
	case SignalingHaveRemoteOffer:
		return "have-remote-offer"
	case SignalingHaveLocalPranswer:
		return "have-local-pranswer"
	case SignalingHaveRemotePranswer:
		return "have-remote-pranswer"
	default:
		return "unknown"
	}
}

// IceState mirrors rtc::PeerConnection::IceState.
type IceState int

const (
	IceNew IceState = iota
	IceChecking
	IceConnected
	IceCompleted
	IceFailed
	IceDisconnected
	IceClosed
)

func (s IceState) String() string {
	switch s {
	case IceNew:
		return "new"
	case IceChecking:
		return "checking"
	case IceConnected:
		return "connected"
	case IceCompleted:
		return "completed"
	case IceFailed:
		return "failed"
	case IceDisconnected:
		return "disconnected"
	case IceClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// TransportPolicy mirrors rtc::TransportPolicy.
type TransportPolicy int

const (
	TransportPolicyAll TransportPolicy = iota
	TransportPolicyRelay
)

// DescriptionType is the SDP type ("offer"/"answer").
type DescriptionType string

const (
	DescriptionOffer  DescriptionType = "offer"
	DescriptionAnswer DescriptionType = "answer"
)

// Description is an SDP session description, mirroring rtc::Description.
type Description struct {
	Type DescriptionType `json:"type"`
	SDP  string          `json:"sdp"`
}

// Candidate is an ICE candidate, mirroring rtc::Candidate.
type Candidate struct {
	Candidate string `json:"candidate"`
	Mid       string `json:"mid"`
}

func (c Candidate) String() string { return c.Candidate }

// IceServer mirrors rtc::IceServer. Provide either a full URL (in URLs) or the
// individual fields. Username/Credential are used for TURN.
type IceServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// Configuration mirrors rtc::Configuration (relevant subset).
type Configuration struct {
	IceServers             []IceServer
	IceTransportPolicy     TransportPolicy
	DisableAutoNegotiation bool
	PortRangeBegin         uint16
	PortRangeEnd           uint16
	MaxMessageSize         int
}

func (c Configuration) toPion() webrtc.Configuration {
	cfg := webrtc.Configuration{}
	for _, s := range c.IceServers {
		cfg.ICEServers = append(cfg.ICEServers, webrtc.ICEServer{
			URLs:       s.URLs,
			Username:   s.Username,
			Credential: s.Credential,
		})
	}
	if c.IceTransportPolicy == TransportPolicyRelay {
		cfg.ICETransportPolicy = webrtc.ICETransportPolicyRelay
	}
	return cfg
}

// Reliability mirrors rtc::Reliability for DataChannels.
type Reliability struct {
	Unordered      bool
	MaxPacketLife  *uint16 // milliseconds; nil = unset
	MaxRetransmits *uint16 // nil = unset
}

// DataChannelInit mirrors rtc::DataChannelInit.
type DataChannelInit struct {
	Reliability Reliability
	Negotiated  bool
	ID          *uint16
	Protocol    string
}
