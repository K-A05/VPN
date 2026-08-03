# Minimal Go VPN Client (TUN/UDP Test Harness)

A small Go program that demonstrates the core plumbing behind a VPN client:
reading and writing raw IP packets from a Linux TUN interface, forwarding
them over a UDP socket, and tracking per-device sessions with idle cleanup.

> **Status: test harness, not a secure VPN.** This project wires together
> the packet-forwarding path (TUN ⇄ UDP) but does **not** perform any
> encryption, authentication, or key exchange — packets are forwarded
> in plaintext. It's a scaffold for exploring how VPN clients move packets,
> not something to route real traffic through.

## Overview

On startup, the program:

1. Creates a Linux TUN interface (`vpn0`) for reading/writing raw IP packets.
2. Starts a session manager that tracks connected devices by source IP and
   expires idle sessions after a configurable timeout.
3. Opens a UDP socket as the transport layer between this client and a peer.
4. Wires everything together: packets read from the TUN device are forwarded
   over UDP, and packets received over UDP are written back to the TUN device.
5. Shuts down cleanly on `SIGINT`/`SIGTERM`.

## Architecture

```mermaid
flowchart LR
    TUN["tun.Interface\n(/dev/net/tun)"] -- ReadLoop --> FromTun[FromTun chan]
    FromTun --> MGR["session.Manager"]
    MGR --> ToNet[ToNet chan]
    ToNet -- WriteLoop --> UDP["transport.Transport\n(UDP socket)"]

    UDP -- ReadLoop --> FromNet[FromNet chan]
    FromNet --> MGR
    MGR --> ToTun[ToTun chan]
    ToTun -- WriteLoop --> TUN
```

Packets flow through buffered Go channels between four concurrent loops
(TUN read/write, UDP read/write), coordinated by the `session.Manager`,
with a background goroutine periodically expiring sessions that have gone
idle past the configured timeout.

## Project structure
```
vpn-client/
├── main.go — entry point; wires TUN, session manager, and transport together
├── session/
│ ├── manager.go — Manager: routes packets, tracks sessions, expires idle ones
│ └── session.go — Session struct: per-device state (IP, channels, last-seen time)
├── transport/
│ └── transport.go — UDP transport: dial, read loop, write loop
└── tun/
└── tunnel.go — Linux TUN interface creation (raw ioctl/syscall) and read/write loops
```

## Requirements

- **Linux only** — `tun.NewInterface` opens `/dev/net/tun` and uses raw
  `syscall.SYS_IOCTL` with `TUNSETIFF`, which is Linux-specific. This will
  not build/run on macOS or Windows without platform-specific alternatives.
- **Root privileges** — creating a TUN interface requires elevated
  permissions (`sudo`).
- Go 1.20+ (or whatever version you want to build/test it against)

## Usage

```bash
sudo go run main.go
```

By default this:
- Creates a TUN interface named `vpn0` with IP `10.0.0.1` and MTU `1500`.
- Opens a UDP socket listening on `:5555` and sending to `127.0.0.1:5555`
  (i.e. currently hardcoded to loop back to itself — update the remote
  address in `main.go` to point at an actual peer).

After the TUN interface is created, it still needs to be brought up and
assigned routes manually (this isn't currently automated by the program),
e.g.:
```bash
sudo ip addr add 10.0.0.1/24 dev vpn0
sudo ip link set vpn0 up
```

## Known limitations / not yet implemented

- **No encryption** — packets are forwarded as plaintext over UDP.
- **No authentication or handshake** — any peer sending to the UDP port is
  accepted; there's no verification of who's on the other end.
- **No dynamic peer/remote address support** — the remote UDP address is
  fixed at startup (`transport.NewUDPTransport`), rather than negotiated
  per-session.
- **Interface configuration (IP/routes) isn't automated** — `ip addr`/`ip link`
  commands must be run manually after the program creates the TUN device.
- **UDP read errors are silently ignored** (`continue` on error in
  `ReadLoop`), which could mask real connectivity problems during debugging.

## Motivation

Built to understand the low-level mechanics of how VPN clients actually
move packets — TUN device I/O, raw IP packet parsing, and concurrent
transport handling in Go — as a stepping stone before adding a real
cryptographic handshake and encrypted transport on top.
