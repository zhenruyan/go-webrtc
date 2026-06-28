# gowebrtc

[![CI](https://github.com/zhenruyan/go-webrtc/actions/workflows/ci.yml/badge.svg)](https://github.com/zhenruyan/go-webrtc/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zhenruyan/go-webrtc.svg)](https://pkg.go.dev/github.com/zhenruyan/go-webrtc)
[![Go Report Card](https://goreportcard.com/badge/github.com/zhenruyan/go-webrtc)](https://goreportcard.com/report/github.com/zhenruyan/go-webrtc)
[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-blue.svg)](https://www.mozilla.org/en-US/MPL/2.0/)
[![Pure Go](https://img.shields.io/badge/pure-Go-00ADD8.svg)](https://go.dev)

A Go WebRTC library with a **libdatachannel-style API**, plus a WebSocket
signaling server, a Go client SDK, and a browser (web) SDK. A native Go peer and
a browser peer can connect to each other with no extra glue, because both speak
the same JSON signaling protocol.

Inspired by [paullouisageneau/libdatachannel](https://github.com/paullouisageneau/libdatachannel):
the `rtc` package mirrors its `PeerConnection` / `DataChannel` callback API.
The underlying ICE / DTLS / SCTP stack is provided by [pion/webrtc](https://github.com/pion/webrtc).

## Layout

```
rtc/                Core library — libdatachannel-style PeerConnection + DataChannel
signaling/          Signaling message protocol + WebSocket relay server
client/             High-level Go client SDK (rtc + signaling combined)
web/                Browser web SDK (gowebrtc.js) + demo page (index.html)
cmd/signaling-server/  Runnable signaling server (also serves the web demo)
cmd/p2p/            Interactive Go P2P chat client
```

## Architecture

```
  Go peer (client SDK)  ─┐                          ┌─ Browser peer (web SDK)
                         │   WebSocket signaling     │
                         ├──────────────────────────┤
                         │   (offer/answer/ICE)      │
  cmd/signaling-server  ─┘                          └─ web/gowebrtc.js

   ↕ once signaled, peers talk directly P2P over DTLS/SCTP DataChannels ↕
```

The signaling server only relays messages between peers identified by an ID;
it never touches the media/data path.

## Core API (`rtc`)

Faithful to libdatachannel:

```go
pc, _ := rtc.NewPeerConnection(rtc.Configuration{
    IceServers: []rtc.IceServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
})

pc.OnLocalDescription(func(d rtc.Description) { /* send to remote */ })
pc.OnLocalCandidate(func(c rtc.Candidate)   { /* send to remote */ })
pc.OnStateChange(func(s rtc.State)          { log.Println("state:", s) })

pc.OnDataChannel(func(dc *rtc.DataChannel) {
    dc.OnString(func(s string) { fmt.Println("recv:", s) })
})

dc, _ := pc.CreateDataChannel("test", nil) // triggers offer (auto-negotiation)
dc.OnOpen(func() { dc.Send("hello world") })

// On the remote side:
pc.SetRemoteDescription(rtc.Description{Type: rtc.DescriptionOffer, SDP: sdp})
pc.AddRemoteCandidate(rtc.Candidate{Candidate: cand, Mid: mid})
```

## Quick start: Go ↔ Go

```bash
# 1. signaling server
go run ./cmd/signaling-server          # listens on :8000

# 2. peer "alice" waits for connections
go run ./cmd/p2p -id alice

# 3. peer "bob" dials alice
go run ./cmd/p2p -id bob -peer alice
```

Type messages in either terminal; they travel peer-to-peer over a DataChannel.

## Quick start: Go ↔ Browser

```bash
# serve signaling + the web demo from one binary
go run ./cmd/signaling-server -web ./web      # http://localhost:8000/app/
```

Open `http://localhost:8000/app/` in a browser, set **My ID** = `browser1`,
click *Connect signaling*, then dial a Go peer started with
`go run ./cmd/p2p -id browser1 -peer ...` — or open the page in a second tab and
dial between two browsers.

## Web SDK (`web/gowebrtc.js`)

```js
const c = new GoWebRTCClient("browser1", {
  server: "ws://localhost:8000",
  iceServers: [{ urls: "stun:stun.l.google.com:19302" }],
});
c.onDataChannel = (peerId, dc) => {
  dc.onmessage = (e) => console.log(peerId, e.data);
};
await c.connect();
const dc = await c.dial("alice", "chat");
dc.onopen = () => dc.send("hello from browser");
```

## Go client SDK (`client`)

```go
c := client.New("bob", rtc.Configuration{
    IceServers: []rtc.IceServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
})
c.OnDataChannel = func(peer string, dc *rtc.DataChannel) {
    dc.OnString(func(s string) { fmt.Println(peer, ":", s) })
}
c.Connect("ws://localhost:8000")

dc, _ := c.Dial("alice", "chat")
dc.OnOpen(func() { dc.Send("hi alice") })
```

## Signaling protocol

JSON messages over WebSocket. A client connects to `ws://host/<peerId>`; the
`id` field on outgoing messages is the destination peer, and the server
rewrites it to the sender before relaying.

```json
{ "id": "alice", "type": "offer",     "description": "<sdp>" }
{ "id": "alice", "type": "answer",    "description": "<sdp>" }
{ "id": "alice", "type": "candidate", "candidate": "candidate:...", "mid": "0" }
```

## Testing

```bash
go test ./...
```

`rtc` has a loopback DataChannel round-trip test; `client` has a full
signaling-server + two-peer integration test.

## Dependencies

- [github.com/pion/webrtc/v4](https://github.com/pion/webrtc) — ICE/DTLS/SCTP stack
- [github.com/gorilla/websocket](https://github.com/gorilla/websocket) — signaling transport

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) and the
[Code of Conduct](CODE_OF_CONDUCT.md). Run `make check` before opening a PR.

## Security

To report a vulnerability, see [SECURITY.md](SECURITY.md). Please do not file
public issues for security problems.

## License

Licensed under the [Mozilla Public License 2.0](LICENSE), the same license as
libdatachannel. API design is inspired by
[libdatachannel](https://github.com/paullouisageneau/libdatachannel); the
underlying stack is provided by the [pion](https://github.com/pion) project.
