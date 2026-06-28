// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package rtc

import (
	"sync"

	"github.com/pion/webrtc/v4"
)

// PeerConnection mirrors rtc::PeerConnection. Create it with NewPeerConnection,
// register callbacks, then drive signaling via SetRemoteDescription /
// AddRemoteCandidate and the OnLocalDescription / OnLocalCandidate callbacks.
type PeerConnection struct {
	pc     *webrtc.PeerConnection
	config Configuration

	mu                 sync.Mutex
	onLocalDescription func(Description)
	onLocalCandidate   func(Candidate)
	onStateChange      func(State)
	onGatheringChange  func(GatheringState)
	onSignalingChange  func(SignalingState)
	onDataChannel      func(*DataChannel)
	state              State
	gatheringState     GatheringState
}

// NewPeerConnection creates a PeerConnection with the given configuration.
func NewPeerConnection(config Configuration) (*PeerConnection, error) {
	settingEngine := webrtc.SettingEngine{}
	if config.PortRangeBegin != 0 || config.PortRangeEnd != 0 {
		begin := config.PortRangeBegin
		end := config.PortRangeEnd
		if end == 0 {
			end = begin
		}
		if err := settingEngine.SetEphemeralUDPPortRange(begin, end); err != nil {
			return nil, err
		}
	}
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settingEngine))

	inner, err := api.NewPeerConnection(config.toPion())
	if err != nil {
		return nil, err
	}

	p := &PeerConnection{
		pc:     inner,
		config: config,
		state:  StateNew,
	}

	inner.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			// nil candidate marks end-of-candidates / gathering complete
			return
		}
		p.mu.Lock()
		cb := p.onLocalCandidate
		p.mu.Unlock()
		if cb != nil {
			ci := c.ToJSON()
			mid := ""
			if ci.SDPMid != nil {
				mid = *ci.SDPMid
			}
			cb(Candidate{Candidate: ci.Candidate, Mid: mid})
		}
	})

	inner.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		var st State
		switch s {
		case webrtc.PeerConnectionStateNew:
			st = StateNew
		case webrtc.PeerConnectionStateConnecting:
			st = StateConnecting
		case webrtc.PeerConnectionStateConnected:
			st = StateConnected
		case webrtc.PeerConnectionStateDisconnected:
			st = StateDisconnected
		case webrtc.PeerConnectionStateFailed:
			st = StateFailed
		case webrtc.PeerConnectionStateClosed:
			st = StateClosed
		default:
			st = StateNew
		}
		p.mu.Lock()
		p.state = st
		cb := p.onStateChange
		p.mu.Unlock()
		if cb != nil {
			cb(st)
		}
	})

	inner.OnICEGatheringStateChange(func(s webrtc.ICEGatheringState) {
		var gs GatheringState
		switch s {
		case webrtc.ICEGatheringStateNew:
			gs = GatheringNew
		case webrtc.ICEGatheringStateGathering:
			gs = GatheringInProgress
		case webrtc.ICEGatheringStateComplete:
			gs = GatheringComplete
		default:
			gs = GatheringNew
		}
		p.mu.Lock()
		p.gatheringState = gs
		cb := p.onGatheringChange
		p.mu.Unlock()
		if cb != nil {
			cb(gs)
		}
	})

	inner.OnSignalingStateChange(func(s webrtc.SignalingState) {
		var ss SignalingState
		switch s {
		case webrtc.SignalingStateStable:
			ss = SignalingStable
		case webrtc.SignalingStateHaveLocalOffer:
			ss = SignalingHaveLocalOffer
		case webrtc.SignalingStateHaveRemoteOffer:
			ss = SignalingHaveRemoteOffer
		case webrtc.SignalingStateHaveLocalPranswer:
			ss = SignalingHaveLocalPranswer
		case webrtc.SignalingStateHaveRemotePranswer:
			ss = SignalingHaveRemotePranswer
		default:
			ss = SignalingStable
		}
		p.mu.Lock()
		cb := p.onSignalingChange
		p.mu.Unlock()
		if cb != nil {
			cb(ss)
		}
	})

	inner.OnDataChannel(func(dc *webrtc.DataChannel) {
		p.mu.Lock()
		cb := p.onDataChannel
		p.mu.Unlock()
		if cb != nil {
			cb(newDataChannel(dc))
		}
	})

	return p, nil
}

// OnLocalDescription sets the callback delivering the local SDP. With
// auto-negotiation enabled (default), this fires automatically once the local
// description (offer or answer) is set.
func (p *PeerConnection) OnLocalDescription(cb func(Description)) {
	p.mu.Lock()
	p.onLocalDescription = cb
	p.mu.Unlock()
}

// OnLocalCandidate sets the callback delivering locally gathered ICE candidates.
func (p *PeerConnection) OnLocalCandidate(cb func(Candidate)) {
	p.mu.Lock()
	p.onLocalCandidate = cb
	p.mu.Unlock()
}

// OnStateChange sets the connection state change callback.
func (p *PeerConnection) OnStateChange(cb func(State)) {
	p.mu.Lock()
	p.onStateChange = cb
	p.mu.Unlock()
}

// OnGatheringStateChange sets the ICE gathering state change callback.
func (p *PeerConnection) OnGatheringStateChange(cb func(GatheringState)) {
	p.mu.Lock()
	p.onGatheringChange = cb
	p.mu.Unlock()
}

// OnSignalingStateChange sets the signaling state change callback.
func (p *PeerConnection) OnSignalingStateChange(cb func(SignalingState)) {
	p.mu.Lock()
	p.onSignalingChange = cb
	p.mu.Unlock()
}

// OnDataChannel sets the callback invoked when the remote peer opens a channel.
func (p *PeerConnection) OnDataChannel(cb func(*DataChannel)) {
	p.mu.Lock()
	p.onDataChannel = cb
	p.mu.Unlock()
}

// CreateDataChannel creates a new outgoing DataChannel. With auto-negotiation
// enabled, this also triggers offer creation and OnLocalDescription.
func (p *PeerConnection) CreateDataChannel(label string, init *DataChannelInit) (*DataChannel, error) {
	var opts *webrtc.DataChannelInit
	if init != nil {
		opts = &webrtc.DataChannelInit{}
		if init.Negotiated {
			neg := true
			opts.Negotiated = &neg
		}
		if init.ID != nil {
			opts.ID = init.ID
		}
		if init.Protocol != "" {
			opts.Protocol = &init.Protocol
		}
		if init.Reliability.Unordered {
			ordered := false
			opts.Ordered = &ordered
		}
		if init.Reliability.MaxRetransmits != nil {
			opts.MaxRetransmits = init.Reliability.MaxRetransmits
		}
		if init.Reliability.MaxPacketLife != nil {
			opts.MaxPacketLifeTime = init.Reliability.MaxPacketLife
		}
	}

	dc, err := p.pc.CreateDataChannel(label, opts)
	if err != nil {
		return nil, err
	}
	d := newDataChannel(dc)

	if !p.config.DisableAutoNegotiation {
		if err := p.negotiateOffer(); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// negotiateOffer creates an offer, sets it locally, and fires OnLocalDescription.
func (p *PeerConnection) negotiateOffer() error {
	offer, err := p.pc.CreateOffer(nil)
	if err != nil {
		return err
	}
	if err := p.pc.SetLocalDescription(offer); err != nil {
		return err
	}
	p.fireLocalDescription()
	return nil
}

func (p *PeerConnection) fireLocalDescription() {
	ld := p.pc.LocalDescription()
	if ld == nil {
		return
	}
	p.mu.Lock()
	cb := p.onLocalDescription
	p.mu.Unlock()
	if cb != nil {
		cb(Description{Type: DescriptionType(ld.Type.String()), SDP: ld.SDP})
	}
}

// SetLocalDescription explicitly creates and sets the local description. Useful
// when auto-negotiation is disabled. typ should be "offer" or "answer".
func (p *PeerConnection) SetLocalDescription(typ DescriptionType) error {
	var (
		desc webrtc.SessionDescription
		err  error
	)
	if typ == DescriptionAnswer {
		desc, err = p.pc.CreateAnswer(nil)
	} else {
		desc, err = p.pc.CreateOffer(nil)
	}
	if err != nil {
		return err
	}
	if err := p.pc.SetLocalDescription(desc); err != nil {
		return err
	}
	p.fireLocalDescription()
	return nil
}

// SetRemoteDescription applies a remote SDP. If it is an offer and
// auto-negotiation is enabled, an answer is automatically created, set, and
// delivered via OnLocalDescription.
func (p *PeerConnection) SetRemoteDescription(desc Description) error {
	var sdpType webrtc.SDPType
	switch desc.Type {
	case DescriptionOffer:
		sdpType = webrtc.SDPTypeOffer
	case DescriptionAnswer:
		sdpType = webrtc.SDPTypeAnswer
	default:
		sdpType = webrtc.SDPTypeOffer
	}

	if err := p.pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: sdpType,
		SDP:  desc.SDP,
	}); err != nil {
		return err
	}

	if desc.Type == DescriptionOffer && !p.config.DisableAutoNegotiation {
		answer, err := p.pc.CreateAnswer(nil)
		if err != nil {
			return err
		}
		if err := p.pc.SetLocalDescription(answer); err != nil {
			return err
		}
		p.fireLocalDescription()
	}
	return nil
}

// AddRemoteCandidate adds a remote ICE candidate received via signaling.
func (p *PeerConnection) AddRemoteCandidate(c Candidate) error {
	init := webrtc.ICECandidateInit{Candidate: c.Candidate}
	if c.Mid != "" {
		mid := c.Mid
		init.SDPMid = &mid
	}
	return p.pc.AddICECandidate(init)
}

// LocalDescription returns the current local description, or nil.
func (p *PeerConnection) LocalDescription() *Description {
	ld := p.pc.LocalDescription()
	if ld == nil {
		return nil
	}
	return &Description{Type: DescriptionType(ld.Type.String()), SDP: ld.SDP}
}

// RemoteDescription returns the current remote description, or nil.
func (p *PeerConnection) RemoteDescription() *Description {
	rd := p.pc.RemoteDescription()
	if rd == nil {
		return nil
	}
	return &Description{Type: DescriptionType(rd.Type.String()), SDP: rd.SDP}
}

// State returns the current connection state.
func (p *PeerConnection) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// GatheringState returns the current ICE gathering state.
func (p *PeerConnection) GatheringState() GatheringState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.gatheringState
}

// Close closes the PeerConnection and all its channels.
func (p *PeerConnection) Close() error {
	return p.pc.Close()
}
