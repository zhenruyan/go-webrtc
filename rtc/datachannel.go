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

// DataChannel mirrors rtc::DataChannel. Messages may be either string (text)
// or []byte (binary). Use OnMessage / OnString / OnBinary to receive.
type DataChannel struct {
	dc *webrtc.DataChannel

	mu            sync.Mutex
	onOpen        func()
	onClosed      func()
	onError       func(string)
	onMessage     func(data []byte, isString bool)
	onString      func(string)
	onBinary      func([]byte)
	onBufferedLow func()
	closed        bool
}

func newDataChannel(dc *webrtc.DataChannel) *DataChannel {
	d := &DataChannel{dc: dc}

	dc.OnOpen(func() {
		d.mu.Lock()
		cb := d.onOpen
		d.mu.Unlock()
		if cb != nil {
			cb()
		}
	})
	dc.OnClose(func() {
		d.mu.Lock()
		d.closed = true
		cb := d.onClosed
		d.mu.Unlock()
		if cb != nil {
			cb()
		}
	})
	dc.OnError(func(err error) {
		d.mu.Lock()
		cb := d.onError
		d.mu.Unlock()
		if cb != nil && err != nil {
			cb(err.Error())
		}
	})
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		d.mu.Lock()
		onMsg := d.onMessage
		onStr := d.onString
		onBin := d.onBinary
		d.mu.Unlock()
		if msg.IsString {
			if onStr != nil {
				onStr(string(msg.Data))
			}
		} else {
			if onBin != nil {
				onBin(msg.Data)
			}
		}
		if onMsg != nil {
			onMsg(msg.Data, msg.IsString)
		}
	})
	dc.OnBufferedAmountLow(func() {
		d.mu.Lock()
		cb := d.onBufferedLow
		d.mu.Unlock()
		if cb != nil {
			cb()
		}
	})
	return d
}

// OnOpen sets the callback invoked when the channel opens.
func (d *DataChannel) OnOpen(cb func()) {
	d.mu.Lock()
	d.onOpen = cb
	open := d.dc.ReadyState() == webrtc.DataChannelStateOpen
	d.mu.Unlock()
	// If already open, fire immediately (matches libdatachannel behaviour).
	if open && cb != nil {
		cb()
	}
}

// OnClosed sets the callback invoked when the channel closes.
func (d *DataChannel) OnClosed(cb func()) {
	d.mu.Lock()
	d.onClosed = cb
	d.mu.Unlock()
}

// OnError sets the callback invoked on channel error.
func (d *DataChannel) OnError(cb func(string)) {
	d.mu.Lock()
	d.onError = cb
	d.mu.Unlock()
}

// OnMessage sets a unified callback receiving raw data plus a flag indicating
// whether the message was sent as a string.
func (d *DataChannel) OnMessage(cb func(data []byte, isString bool)) {
	d.mu.Lock()
	d.onMessage = cb
	d.mu.Unlock()
}

// OnString sets the callback for text messages.
func (d *DataChannel) OnString(cb func(string)) {
	d.mu.Lock()
	d.onString = cb
	d.mu.Unlock()
}

// OnBinary sets the callback for binary messages.
func (d *DataChannel) OnBinary(cb func([]byte)) {
	d.mu.Lock()
	d.onBinary = cb
	d.mu.Unlock()
}

// OnBufferedAmountLow sets the callback invoked when the buffered amount drops
// below the configured threshold.
func (d *DataChannel) OnBufferedAmountLow(cb func()) {
	d.mu.Lock()
	d.onBufferedLow = cb
	d.mu.Unlock()
}

// SetBufferedAmountLowThreshold sets the threshold for OnBufferedAmountLow.
func (d *DataChannel) SetBufferedAmountLowThreshold(threshold uint64) {
	d.dc.SetBufferedAmountLowThreshold(threshold)
}

// Send sends a text message.
func (d *DataChannel) Send(text string) error {
	return d.dc.SendText(text)
}

// SendBinary sends a binary message.
func (d *DataChannel) SendBinary(data []byte) error {
	return d.dc.Send(data)
}

// Close closes the data channel.
func (d *DataChannel) Close() error {
	return d.dc.Close()
}

// Label returns the channel label.
func (d *DataChannel) Label() string { return d.dc.Label() }

// Protocol returns the channel sub-protocol.
func (d *DataChannel) Protocol() string { return d.dc.Protocol() }

// ID returns the stream ID, or nil if not yet assigned.
func (d *DataChannel) ID() *uint16 { return d.dc.ID() }

// IsOpen reports whether the channel is currently open.
func (d *DataChannel) IsOpen() bool {
	return d.dc.ReadyState() == webrtc.DataChannelStateOpen
}

// IsClosed reports whether the channel has been closed.
func (d *DataChannel) IsClosed() bool {
	s := d.dc.ReadyState()
	return s == webrtc.DataChannelStateClosed || s == webrtc.DataChannelStateClosing
}

// BufferedAmount returns the number of bytes currently buffered to send.
func (d *DataChannel) BufferedAmount() uint64 { return d.dc.BufferedAmount() }
