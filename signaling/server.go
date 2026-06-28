// Copyright (c) 2026 The gowebrtc Authors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package signaling

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Server is a minimal WebSocket signaling server that relays messages between
// peers identified by an ID. It mirrors the behaviour of the Node/Python
// signaling servers shipped with libdatachannel examples.
//
// Connect a client via:  ws://host:port/<peerId>
type Server struct {
	upgrader websocket.Upgrader

	mu    sync.RWMutex
	peers map[string]*client

	// Logf, if set, is used for logging. Defaults to log.Printf.
	Logf func(format string, args ...interface{})
}

type client struct {
	id   string
	conn *websocket.Conn
	mu   sync.Mutex // serialises writes
}

func (c *client) send(m Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteJSON(m)
}

// NewServer creates a signaling server.
func NewServer() *Server {
	return &Server{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		peers: make(map[string]*client),
		Logf:  log.Printf,
	}
}

func (s *Server) logf(format string, args ...interface{}) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

// ServeHTTP implements http.Handler. The peer ID is taken from the URL path,
// e.g. ws://host/myid  ->  id "myid".
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path
	for len(id) > 0 && id[0] == '/' {
		id = id[1:]
	}
	if id == "" {
		http.Error(w, "missing peer id in path", http.StatusBadRequest)
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logf("signaling: upgrade error: %v", err)
		return
	}

	c := &client{id: id, conn: conn}
	s.register(c)
	s.logf("signaling: peer %q connected", id)

	defer func() {
		s.unregister(c)
		conn.Close()
		s.logf("signaling: peer %q disconnected", id)
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			s.logf("signaling: bad message from %q: %v", id, err)
			continue
		}
		s.relay(c, msg)
	}
}

func (s *Server) register(c *client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.peers[c.id]; ok {
		old.conn.Close()
	}
	s.peers[c.id] = c
}

func (s *Server) unregister(c *client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.peers[c.id]; ok && cur == c {
		delete(s.peers, c.id)
	}
}

// relay forwards a message to its destination peer, rewriting the ID field to
// the sender so the recipient knows who to reply to.
func (s *Server) relay(from *client, msg Message) {
	dst := msg.ID
	s.mu.RLock()
	target, ok := s.peers[dst]
	s.mu.RUnlock()
	if !ok {
		s.logf("signaling: peer %q -> %q: destination not found", from.id, dst)
		return
	}
	out := msg
	out.ID = from.id // rewrite to sender id
	if err := target.send(out); err != nil {
		s.logf("signaling: send to %q failed: %v", dst, err)
	}
}

// ListenAndServe starts the signaling server on addr (e.g. ":8000").
func (s *Server) ListenAndServe(addr string) error {
	mux := http.NewServeMux()
	mux.Handle("/", s)
	srv := &http.Server{Addr: addr, Handler: mux}
	s.logf("signaling: listening on %s", addr)
	return srv.ListenAndServe()
}
