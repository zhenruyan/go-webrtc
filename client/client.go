// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package client is a high-level Go SDK that combines the rtc core library with
// the WebSocket signaling protocol, giving a libdatachannel-style "client"
// experience: connect to a signaling server, then dial or accept peers.
package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/zhenruyan/go-webrtc/rtc"
	"github.com/zhenruyan/go-webrtc/signaling"
)

// Client connects to a signaling server and manages PeerConnections to remote
// peers. It mirrors the design of the libdatachannel client example.
type Client struct {
	id     string
	config rtc.Configuration

	mu      sync.Mutex
	conn    *websocket.Conn
	writeMu sync.Mutex // serialises websocket writes (gorilla forbids concurrent writers)
	peers   map[string]*rtc.PeerConnection
	dcs     map[string]*rtc.DataChannel

	// OnDataChannel is invoked when a remote peer establishes a channel.
	// peerID identifies the remote peer.
	OnDataChannel func(peerID string, dc *rtc.DataChannel)

	closeOnce sync.Once
	done      chan struct{}
}

// New creates a client with the given local peer ID and ICE configuration.
func New(id string, config rtc.Configuration) *Client {
	return &Client{
		id:     id,
		config: config,
		peers:  make(map[string]*rtc.PeerConnection),
		dcs:    make(map[string]*rtc.DataChannel),
		done:   make(chan struct{}),
	}
}

// ID returns the local peer ID.
func (c *Client) ID() string { return c.id }

// Connect dials the signaling server. wsURL is the base URL, e.g.
// "ws://localhost:8000"; the local peer ID is appended as the path.
func (c *Client) Connect(wsURL string) error {
	u, err := url.Parse(wsURL)
	if err != nil {
		return err
	}
	u.Path = "/" + c.id

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("signaling dial: %w", err)
	}
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	go c.readLoop()
	return nil
}

func (c *Client) readLoop() {
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			c.closeAll()
			return
		}
		var msg signaling.Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		c.handle(msg)
	}
}

func (c *Client) send(m signaling.Message) error {
	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return fmt.Errorf("not connected")
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return conn.WriteJSON(m)
}

// handle processes an incoming relayed signaling message. msg.ID is the sender.
func (c *Client) handle(msg signaling.Message) {
	remote := msg.ID

	c.mu.Lock()
	pc := c.peers[remote]
	c.mu.Unlock()

	switch msg.Type {
	case signaling.TypeOffer:
		if pc == nil {
			var err error
			pc, err = c.createPeer(remote)
			if err != nil {
				return
			}
		}
		_ = pc.SetRemoteDescription(msg.AsDescription())
	case signaling.TypeAnswer:
		if pc != nil {
			_ = pc.SetRemoteDescription(msg.AsDescription())
		}
	case signaling.TypeCandidate:
		if pc != nil {
			_ = pc.AddRemoteCandidate(msg.AsCandidate())
		}
	}
}

// createPeer builds a PeerConnection wired to relay its local description and
// candidates to the remote peer over signaling.
func (c *Client) createPeer(remote string) (*rtc.PeerConnection, error) {
	pc, err := rtc.NewPeerConnection(c.config)
	if err != nil {
		return nil, err
	}

	pc.OnLocalDescription(func(d rtc.Description) {
		var m signaling.Message
		if d.Type == rtc.DescriptionAnswer {
			m = signaling.AnswerMessage(remote, d)
		} else {
			m = signaling.OfferMessage(remote, d)
		}
		_ = c.send(m)
	})
	pc.OnLocalCandidate(func(cand rtc.Candidate) {
		_ = c.send(signaling.CandidateMessage(remote, cand))
	})
	pc.OnDataChannel(func(dc *rtc.DataChannel) {
		c.mu.Lock()
		c.dcs[remote] = dc
		c.mu.Unlock()
		if c.OnDataChannel != nil {
			c.OnDataChannel(remote, dc)
		}
	})

	c.mu.Lock()
	c.peers[remote] = pc
	c.mu.Unlock()
	return pc, nil
}

// Dial initiates a connection to a remote peer and creates a data channel with
// the given label. It returns the local DataChannel; the connection completes
// asynchronously (use dc.OnOpen).
func (c *Client) Dial(remote, label string) (*rtc.DataChannel, error) {
	pc, err := c.createPeer(remote)
	if err != nil {
		return nil, err
	}
	dc, err := pc.CreateDataChannel(label, nil)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.dcs[remote] = dc
	c.mu.Unlock()
	return dc, nil
}

// Peer returns the PeerConnection for a remote peer, if any.
func (c *Client) Peer(remote string) *rtc.PeerConnection {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.peers[remote]
}

// WaitConnected blocks until the connection to remote reaches Connected, or the
// timeout elapses.
func (c *Client) WaitConnected(remote string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		pc := c.peers[remote]
		c.mu.Unlock()
		if pc != nil && pc.State() == rtc.StateConnected {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func (c *Client) closeAll() {
	c.mu.Lock()
	for _, pc := range c.peers {
		_ = pc.Close()
	}
	c.peers = make(map[string]*rtc.PeerConnection)
	c.mu.Unlock()
}

// Close shuts down all peer connections and the signaling connection.
func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.closeAll()
		c.mu.Lock()
		if c.conn != nil {
			c.conn.Close()
		}
		c.mu.Unlock()
	})
}
