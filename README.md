# ZAP Blockchain — Go Client (zap-go)

A second independent implementation of the ZAP Blockchain consensus client in Go,
designed for **client diversity** and **fault tolerance**.

## Purpose

This client is part of the ZAP Blockchain's multi-client consensus strategy.
Having multiple independent implementations of the consensus rules prevents
a single bug from halting the chain. This Go client is wire-compatible with
the Rust reference implementation ([ZAP_BLOCKCHAIN](../ZAP_BLOCKCHAIN)) and
can be used for cross-client differential testing.

## Architecture

```
zap-blockchain-go/
├── cmd/
│   └── zap-go/              # Main entry point
├── internal/
│   ├── types/               # Core types (Block, Transaction, etc.)
│   ├── block/               # Block construction and validation
│   ├── tx/                  # Transaction construction and validation
│   ├── state/               # State transition function
│   ├── consensus/           # Tendermint BFT consensus
│   ├── crypto/              # Cryptographic primitives (Ed25519)
│   ├── p2p/                 # Peer-to-peer networking
│   └── node/                # Full node implementation
└── pkg/
    └── api/
        └── difftest.go      # Cross-client differential testing
```

## Compatibility

| Component         | Rust Client                          | Go Client                              |
|-------------------|--------------------------------------|----------------------------------------|
| Block format      | `src/state/block.rs`                 | `internal/types/types.go`              |
| Transaction       | `src/zk/verifier.rs`                 | `internal/types/types.go`              |
| State transition  | `src/state/`                         | `internal/state/state.go`              |
| Consensus         | `src/consensus/tendermint.rs`        | `internal/consensus/tendermint.go`     |
| P2P               | `src/network/`                       | `internal/p2p/p2p.go`                  |
| Crypto            | ML-DSA-87 (post-quantum)             | Ed25519 (placeholder)                  |

**Note:** The Go client uses Ed25519 for signatures as a placeholder.
In production, this would use ML-DSA-87 to match the Rust client's
post-quantum signature scheme.

## Running

```bash
# Build
go build ./cmd/zap-go

# Run
./zap-go --id zap-go-1 --port 9000
```

## Testing

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...
```

## Cross-Client Differential Testing

The `pkg/api/difftest.go` package provides a differential testing framework
that runs the same inputs through both the Rust and Go clients and verifies
they produce the same outputs. This catches consensus compatibility bugs
early.

See the Rust client's `src/consensus/multi_client_v2.rs` for the
coordinating infrastructure.

## License

Same as the main ZAP_BLOCKCHAIN project.

## The Zap ecosystem

This project is part of the Zap ecosystem by ZapAGI Inc. Every product,
what it is and its status: [ECOSYSTEM.md](ECOSYSTEM.md) (a copy of the
source in `ZAP_AGI_OPS`; edit it there), and https://zapagi.com/ecosystem.
