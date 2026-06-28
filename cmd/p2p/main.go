// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Command p2p is an interactive Go P2P chat client built on the gowebrtc client
// SDK. It connects to a signaling server, then either dials a remote peer or
// waits for incoming connections, exchanging text over a DataChannel.
//
// Usage:
//
//	# terminal 1 (start signaling server)
//	go run ./cmd/signaling-server
//
//	# terminal 2
//	go run ./cmd/p2p -id alice
//
//	# terminal 3 (dial alice)
//	go run ./cmd/p2p -id bob -peer alice
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/zhenruyan/go-webrtc/client"
	"github.com/zhenruyan/go-webrtc/rtc"
)

func main() {
	id := flag.String("id", "", "local peer id (required)")
	peer := flag.String("peer", "", "remote peer id to dial (empty = wait for incoming)")
	server := flag.String("server", "ws://localhost:8000", "signaling server base URL")
	stun := flag.String("stun", "stun:stun.l.google.com:19302", "STUN server URL (empty to disable)")
	flag.Parse()

	if *id == "" {
		log.Fatal("-id is required")
	}

	cfg := rtc.Configuration{}
	if *stun != "" {
		cfg.IceServers = append(cfg.IceServers, rtc.IceServer{URLs: []string{*stun}})
	}

	c := client.New(*id, cfg)

	// Channel to receive whichever DataChannel becomes active.
	dcCh := make(chan *rtc.DataChannel, 1)

	wireChannel := func(remote string, dc *rtc.DataChannel) {
		dc.OnOpen(func() {
			fmt.Printf("\n[data channel %q open with %s]\n> ", dc.Label(), remote)
			select {
			case dcCh <- dc:
			default:
			}
		})
		dc.OnString(func(s string) {
			fmt.Printf("\n[%s] %s\n> ", remote, s)
		})
		dc.OnClosed(func() {
			fmt.Printf("\n[data channel with %s closed]\n> ", remote)
		})
	}

	c.OnDataChannel = func(remote string, dc *rtc.DataChannel) {
		fmt.Printf("\n[incoming connection from %s]\n", remote)
		wireChannel(remote, dc)
	}

	if err := c.Connect(*server); err != nil {
		log.Fatalf("connect: %v", err)
	}
	fmt.Printf("connected to signaling server as %q\n", *id)

	if *peer != "" {
		fmt.Printf("dialing %s...\n", *peer)
		dc, err := c.Dial(*peer, "chat")
		if err != nil {
			log.Fatalf("dial: %v", err)
		}
		wireChannel(*peer, dc)
		if !c.WaitConnected(*peer, 30*time.Second) {
			log.Printf("warning: connection to %s not established within timeout", *peer)
		}
	} else {
		fmt.Println("waiting for incoming connections...")
	}

	// Wait for an open channel, then read stdin and send.
	var active *rtc.DataChannel
	go func() {
		active = <-dcCh
	}()

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if line == "/quit" {
			break
		}
		if active == nil || !active.IsOpen() {
			fmt.Println("[no open channel yet]")
			fmt.Print("> ")
			continue
		}
		if err := active.Send(line); err != nil {
			fmt.Printf("[send error: %v]\n", err)
		}
		fmt.Print("> ")
	}

	c.Close()
}
