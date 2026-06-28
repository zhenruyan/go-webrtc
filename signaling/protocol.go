// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package signaling defines the JSON message protocol shared by the Go SDK,
// the Go signaling server, and the browser web SDK.
//
// It follows the same routing model as the libdatachannel client example: each
// peer registers a unique ID with the server, and messages carry the
// destination peer ID. The server simply relays messages to the target peer.
package signaling

import "github.com/zhenruyan/go-webrtc/rtc"

// Type enumerates signaling message kinds.
type Type string

const (
	// TypeOffer carries an SDP offer in Description.
	TypeOffer Type = "offer"
	// TypeAnswer carries an SDP answer in Description.
	TypeAnswer Type = "answer"
	// TypeCandidate carries an ICE candidate in Candidate.
	TypeCandidate Type = "candidate"
)

// Message is a single signaling message exchanged with the server.
//
// When sent by a client, ID is the destination peer; when relayed by the
// server, ID is the sender peer (so the receiver knows who to answer).
type Message struct {
	ID          string `json:"id"`
	Type        Type   `json:"type"`
	Description string `json:"description,omitempty"`
	Candidate   string `json:"candidate,omitempty"`
	Mid         string `json:"mid,omitempty"`
}

// OfferMessage builds an offer message destined for peer dst.
func OfferMessage(dst string, d rtc.Description) Message {
	return Message{ID: dst, Type: TypeOffer, Description: d.SDP}
}

// AnswerMessage builds an answer message destined for peer dst.
func AnswerMessage(dst string, d rtc.Description) Message {
	return Message{ID: dst, Type: TypeAnswer, Description: d.SDP}
}

// CandidateMessage builds an ICE candidate message destined for peer dst.
func CandidateMessage(dst string, c rtc.Candidate) Message {
	return Message{ID: dst, Type: TypeCandidate, Candidate: c.Candidate, Mid: c.Mid}
}

// AsDescription converts an offer/answer message into an rtc.Description.
func (m Message) AsDescription() rtc.Description {
	t := rtc.DescriptionOffer
	if m.Type == TypeAnswer {
		t = rtc.DescriptionAnswer
	}
	return rtc.Description{Type: t, SDP: m.Description}
}

// AsCandidate converts a candidate message into an rtc.Candidate.
func (m Message) AsCandidate() rtc.Candidate {
	return rtc.Candidate{Candidate: m.Candidate, Mid: m.Mid}
}
