# Hammertime

Lightweight adaptive transport demo that switches between UDP and TCP based on runtime telemetry (RTT, loss, jitter) and application-level chunk sequencing. Designed as an example project for experimenting with network-aware transport switching and predictive components.

## Features
- Adaptive transport manager that switches between protocols based on telemetry thresholds.
- Simple client/server CLI and a GUI client.
- Application-layer chunking and sequencing for reliable delivery over UDP.
- Predictive component for making switching decisions or aiding retransmission strategies.

## Repository layout
- [.gitignore](.gitignore)
- [go.mod](go.mod)
- [bin/](bin/)
- [cmd/client/main.go](cmd/client/main.go)
- [cmd/client_gui/main.go](cmd/client_gui/main.go)
- [cmd/server/main.go](cmd/server/main.go)
- [config/client.json](config/client.json)
- [config/server.json](config/server.json)
- [internal/application/chunk.go](internal/application/chunk.go)
- [internal/application/chunker.go](internal/application/chunker.go)
- [internal/application/sequencer.go](internal/application/sequencer.go)
- [internal/config/config.go](internal/config/config.go)
- [internal/predictive/predictor.go](internal/predictive/predictor.go)
- [internal/transport/manager.go](internal/transport/manager.go)
- [internal/transport/monitor.go](internal/transport/monitor.go)
- [internal/transport/tcp.go](internal/transport/tcp.go)
- [internal/transport/telemetry.go](internal/transport/telemetry.go)
- [internal/transport/udp.go](internal/transport/udp.go)
- [received_files/](received_files/)

Key symbols
- [`transport.Protocol`](internal/transport/manager.go)
- [`transport.Manager`](internal/transport/manager.go)
- [`transport.NewManager`](internal/transport/manager.go)
- [`transport.EvaluateSwitch`](internal/transport/manager.go) (method)
- [`transport.NewTelemetry`](internal/transport/telemetry.go)
- [`transport.NewUDPProtocol`](internal/transport/udp.go)
- [`transport.NewTCPProtocol`](internal/transport/tcp.go)

## Quick start

1. Build the server and client:
```sh
go build ./cmd/server
go build ./cmd/client
# optional: gui client
go build ./cmd/client_gui
