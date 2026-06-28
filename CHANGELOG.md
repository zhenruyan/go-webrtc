# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Core `rtc` package with a libdatachannel-style API: `PeerConnection`,
  `DataChannel`, callback setters (`OnLocalDescription`, `OnLocalCandidate`,
  `OnStateChange`, `OnGatheringStateChange`, `OnSignalingStateChange`,
  `OnDataChannel`), and auto-negotiation.
- `signaling` package: shared JSON message protocol and a WebSocket relay
  server.
- `client` package: high-level Go SDK combining `rtc` and `signaling`
  (`Connect`, `Dial`, `OnDataChannel`, `WaitConnected`).
- Browser web SDK (`web/gowebrtc.js`) speaking the same signaling protocol,
  plus a demo page (`web/index.html`).
- Runnable commands: `cmd/signaling-server` and interactive `cmd/p2p` chat.
- End-to-end tests: loopback DataChannel round-trip (`rtc`) and full
  signaling-server two-peer integration test (`client`).
- Pure Go implementation: builds with `CGO_ENABLED=0`, no C toolchain required.

### Fixed
- Serialise WebSocket writes in the client SDK to avoid a data race when local
  descriptions and ICE candidates are sent concurrently (found via `go test -race`).

[Unreleased]: https://github.com/zhenruyan/go-webrtc/commits/main
