// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Command signaling-server runs a WebSocket signaling server for gowebrtc and
// optionally serves the web SDK demo static files.
//
// Usage:
//
//	go run ./cmd/signaling-server -addr :8000 -web ./web
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/zhenruyan/go-webrtc/signaling"
)

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	webDir := flag.String("web", "", "optional directory of static web files to serve at /app/")
	flag.Parse()

	sig := signaling.NewServer()

	mux := http.NewServeMux()
	// Signaling endpoint: ws://host/<peerId>
	mux.Handle("/", sig)

	if *webDir != "" {
		fs := http.FileServer(http.Dir(*webDir))
		mux.Handle("/app/", http.StripPrefix("/app/", fs))
		log.Printf("serving web demo at http://localhost%s/app/", *addr)
	}

	log.Printf("signaling server listening on %s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
