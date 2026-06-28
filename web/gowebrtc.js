/**
 * Copyright (c) 2026 The gowebrtc Authors
 *
 * This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * gowebrtc web SDK
 *
 * A small browser-side library mirroring the libdatachannel-style API used by
 * the Go SDK. It speaks the same JSON signaling protocol as the gowebrtc
 * signaling server, so a browser peer can connect to a Go peer (and vice
 * versa) with no extra glue.
 *
 * Signaling message shape (matches signaling.Message in Go):
 *   { id, type: "offer"|"answer"|"candidate", description?, candidate?, mid? }
 *
 * Usage:
 *   const c = new GoWebRTCClient("alice", {
 *     server: "ws://localhost:8000",
 *     iceServers: [{ urls: "stun:stun.l.google.com:19302" }],
 *   });
 *   c.onDataChannel = (peerId, dc) => { ... };
 *   await c.connect();
 *   const dc = await c.dial("bob", "chat");
 */
(function (global) {
  "use strict";

  class GoWebRTCClient {
    /**
     * @param {string} id local peer id
     * @param {object} opts { server, iceServers }
     */
    constructor(id, opts = {}) {
      this.id = id;
      this.server = opts.server || "ws://" + location.host;
      this.iceServers = opts.iceServers || [
        { urls: "stun:stun.l.google.com:19302" },
      ];
      this.ws = null;
      this.peers = new Map(); // remoteId -> RTCPeerConnection
      this.channels = new Map(); // remoteId -> RTCDataChannel

      // Callbacks (assign to override):
      this.onDataChannel = null; // (remoteId, dc) => {}
      this.onStateChange = null; // (remoteId, state) => {}
      this.onOpen = null; // () => {}  signaling open
      this.onError = null; // (err) => {}
    }

    /** Connect to the signaling server. Returns a Promise resolved on open. */
    connect() {
      return new Promise((resolve, reject) => {
        const url = this.server.replace(/\/+$/, "") + "/" + this.id;
        const ws = new WebSocket(url);
        this.ws = ws;
        ws.onopen = () => {
          if (this.onOpen) this.onOpen();
          resolve();
        };
        ws.onerror = (e) => {
          if (this.onError) this.onError(e);
          reject(e);
        };
        ws.onmessage = (ev) => this._handle(JSON.parse(ev.data));
      });
    }

    _send(msg) {
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify(msg));
      }
    }

    _createPeer(remoteId) {
      const pc = new RTCPeerConnection({ iceServers: this.iceServers });
      this.peers.set(remoteId, pc);

      pc.onicecandidate = (ev) => {
        if (ev.candidate) {
          this._send({
            id: remoteId,
            type: "candidate",
            candidate: ev.candidate.candidate,
            mid: ev.candidate.sdpMid || "",
          });
        }
      };

      pc.onconnectionstatechange = () => {
        if (this.onStateChange) this.onStateChange(remoteId, pc.connectionState);
      };

      pc.ondatachannel = (ev) => {
        this.channels.set(remoteId, ev.channel);
        if (this.onDataChannel) this.onDataChannel(remoteId, ev.channel);
      };

      return pc;
    }

    async _handle(msg) {
      const remoteId = msg.id;
      let pc = this.peers.get(remoteId);

      if (msg.type === "offer") {
        if (!pc) pc = this._createPeer(remoteId);
        await pc.setRemoteDescription({ type: "offer", sdp: msg.description });
        const answer = await pc.createAnswer();
        await pc.setLocalDescription(answer);
        this._send({ id: remoteId, type: "answer", description: answer.sdp });
      } else if (msg.type === "answer") {
        if (pc) {
          await pc.setRemoteDescription({ type: "answer", sdp: msg.description });
        }
      } else if (msg.type === "candidate") {
        if (pc) {
          try {
            await pc.addIceCandidate({
              candidate: msg.candidate,
              sdpMid: msg.mid || "0",
            });
          } catch (e) {
            if (this.onError) this.onError(e);
          }
        }
      }
    }

    /**
     * Dial a remote peer, creating a DataChannel.
     * @param {string} remoteId
     * @param {string} label
     * @returns {Promise<RTCDataChannel>}
     */
    async dial(remoteId, label = "chat") {
      const pc = this._createPeer(remoteId);
      const dc = pc.createDataChannel(label);
      this.channels.set(remoteId, dc);

      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);
      this._send({ id: remoteId, type: "offer", description: offer.sdp });
      return dc;
    }

    /** Returns the RTCPeerConnection for a remote peer, if any. */
    peer(remoteId) {
      return this.peers.get(remoteId);
    }

    /** Close everything. */
    close() {
      for (const pc of this.peers.values()) pc.close();
      this.peers.clear();
      this.channels.clear();
      if (this.ws) this.ws.close();
    }
  }

  global.GoWebRTCClient = GoWebRTCClient;

  // CommonJS / module support (optional)
  if (typeof module !== "undefined" && module.exports) {
    module.exports = { GoWebRTCClient };
  }
})(typeof window !== "undefined" ? window : globalThis);
