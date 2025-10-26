# Cosmos IBC Integration

## Overview

This document describes how the Hybrid Tokenized Asset Registry integrates with Cosmos networks via Inter-Blockchain Communication (IBC).

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│              Bridge Service (Go)                         │
│  ┌────────────────────────────────────────────────────┐ │
│  │  Hash Proof Generation (SHA256)                    │ │
│  │  ↓                                                  │ │
│  │  IBC Client                                        │ │
│  │  ├─ Packets                                        │ │
│  │  ├─ Timeouts                                       │ │
│  │  └─ Channel Handshake                             │ │
│  └────────────────────────────────────────────────────┘ │
│                       │                                  │
│                       ▼                                  │
│  ┌────────────────────────────────────────────────────┐ │
│  │  Cosmos Chain (Public)                             │ │
│  │  ┌──────────────────────────────────────────────┐ │ │
│  │  │  IBC Module                                   │ │ │
│  │  │  ├─ Connection                               │ │ │
│  │  │  ├─ Channel                                  │ │ │
│  │  │  └─ Proof of Existence Module                │ │ │
│  │  └──────────────────────────────────────────────┘ │ │
│  └────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
```

## IBC Components

### 1. IBC Client

The bridge service includes an IBC client that:

- Creates IBC packets for hash proofs
- Manages channel handshakes
- Handles timeouts and acknowledgments
- Maintains channel state

### 2. Channel Configuration

```go
ChannelConfig:
  - Ordering: ORDERED
  - PortID: "proofofexistence"
  - Version: "1.0"
  - Connection: "connection-0"
```

### 3. Packet Structure

```protobuf
message ProofPacket {
  string hash = 1;
  string creator = 2;
  int64 timestamp = 3;
  string source_chain = 4;
  string dest_chain = 5;
}

message Acknowledgement {
  bool success = 1;
  string error = 2;
  string tx_hash = 3;
}
```

## Implementation

### Bridge Service IBC Client

```go
type IBCCosmosClient struct {
    channelID    string
    connection   *Connection
    timeoutHeight uint64
}

func (client *IBCCosmosClient) SendProof(hash string, creator string) error {
    // Create packet
    packet := createProofPacket(hash, creator)

    // Send via IBC
    response, err := client.sendIBCPacket(packet)
    if err != nil {
        return err
    }

    // Check acknowledgement
    if !response.Success {
        return errors.New(response.Error)
    }

    return nil
}
```

### Cosmos IBC Handler

```go
func (k Keeper) OnRecvProofPacket(ctx sdk.Context, packet channeltypes.Packet, data ProofPacketData) channeltypes.Acknowledgement {
    // Extract proof data
    proof := data.GetProof()

    // Store proof
    if err := k.StoreProof(ctx, proof); err != nil {
        return channeltypes.NewErrorAcknowledgement(err)
    }

    // Return success
    return channeltypes.NewResultAcknowledgement([]byte("success"))
}
```

## Channel Establishment

### 1. Create Client

```bash
cosmosd tx ibc client create \
    test-client \
    /path/to/chain-state.json \
    --home ~/.hybridchain
```

### 2. Open Connection

```bash
cosmosd tx ibc connection open-init \
    connection-0 \
    test-client \
    cosmosclient \
    --chain-id hybrid-chain
```

### 3. Create Channel

```bash
cosmosd tx ibc channel open-init \
    hybrid-channel \
    proofofexistence \
    connection-0 \
    --port-id proofofexistence \
    --version 1.0 \
    --ordering ordered \
    --chain-id hybrid-chain
```

## Testing IBC Integration

### 1. Start Local Cosmos Chain

```bash
cd cosmos
./cosmosd start
```

### 2. Run IBC Relayer

```bash
# Install Hermes relayer
cargo install ibc-relayer-cli

# Configure relayer
hermes config config.toml

# Start relayer
hermes start
```

### 3. Test Proof Submission

```bash
# Create proof via bridge
curl -X POST http://localhost:8080/api/proofs \
  -H "Content-Type: application/json" \
  -d '{
    "hash": "abc123...",
    "creator": "cosmos1...",
    "chain_id": "hybrid-chain"
  }'
```

### 4. Verify on Cosmos Chain

```bash
# Query proof on destination chain
cosmosd query proofofexistence proof abc123... \
    --home ~/.cosmos
```

## Configuration

### IBC Relayer Config

```toml
[global]
log_level = 'info'

[chains.ibc-0]
id = 'hybrid-chain'
rpc_addr = 'http://localhost:26657'
grpc_addr = 'http://localhost:9090'
event_source = { mode = 'push', url = 'ws://localhost:26657/websocket' }

[chains.destination]
id = 'gaia-1'
rpc_addr = 'https://rpc.gaia.cosmos.network'
grpc_addr = 'https://grpc.gaia.cosmos.network'
```

### Bridge Service Config

```bash
export IBC_CHANNEL_ID="channel-0"
export IBC_PORT_ID="proofofexistence"
export IBC_CONNECTION_ID="connection-0"
export IBC_RELAYER_ENABLED="true"
```

## Monitoring IBC

### Query Channel State

```bash
cosmosd query ibc channel end hybrid-channel \
    --home ~/.hybridchain
```

### Query Packets

```bash
cosmosd query ibc channel packet-commitment hybrid-channel \
    --sequence 1
```

### Monitor Events

```bash
# Watch for IBC events
cosmosd query event ibc \
    --type send_packet
```

## Error Handling

### Common Issues

1. **Channel Not Established**

   - Ensure relayer is running
   - Check channel handshake completed

2. **Packet Timeout**

   - Increase timeout height
   - Check connection status

3. **Invalid Proof**
   - Verify hash format
   - Check destination chain module

### Recovery

```bash
# Reset channel if needed
cosmosd tx ibc channel close-init \
    hybrid-channel \
    --chain-id hybrid-chain

# Then recreate
cosmosd tx ibc channel open-init \
    hybrid-channel \
    proofofexistence \
    connection-0
```

## Security Considerations

1. **Channel Authentication**: Verify channel authenticity
2. **Packet Ordering**: Ensure ORDERED channel behavior
3. **Timeout Handling**: Set appropriate timeout heights
4. **Proof Validation**: Validate proof format on destination

## Advanced Features

### Cross-Chain Queries

Query proofs from other chains via IBC:

```bash
cosmosd query ibc query-proof \
    --remote-chain gaia-1 \
    --key proof/abc123...
```

### Multi-Chain Support

Configure multiple destination chains:

```toml
[chains]
chains = ['hybrid-chain', 'gaia-1', 'osmo-1']
```

## Resources

- [IBC Specification](https://github.com/cosmos/ibc)
- [Hermes Relayer](https://hermes.informal.systems/)
- [Cosmos IBC Docs](https://ibc.cosmos.network/)
- [IBC Go Module](https://github.com/cosmos/ibc-go)
