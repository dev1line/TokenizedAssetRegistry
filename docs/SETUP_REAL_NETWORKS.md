# Setup Real Blockchain Networks

## Prerequisites

### 1. Hyperledger Fabric

```bash
# Install prerequisites
curl -sSL https://bit.ly/2ysbOFE | bash -s -- 2.5.3 1.5.3

# Or manually download
mkdir -p fabric-samples
cd fabric-samples
git clone https://github.com/hyperledger/fabric-samples.git
```

### 2. Cosmos SDK

```bash
# Install Go if not already installed
# Download Go 1.20+ from https://golang.org/dl/

# Install Cosmos SDK
go install github.com/cosmos/cosmos-sdk/cosmovisor/cmd/cosmovisor@latest
```

## Setup Hyperledger Fabric Network

### 1. Navigate to Fabric Network

```bash
cd fabric-network
```

### 2. Start the Network

```bash
# Bring up the network
./network.sh up createChannel -c mychannel

# Deploy chaincode
./network.sh deployCC \
  -ccn asset_cc \
  -ccp ../chaincode/asset \
  -ccl go \
  -c mychannel
```

### 3. Verify Fabric is Running

```bash
docker ps | grep fabric
```

You should see containers for peers, orderers, and chaincode.

## Setup Cosmos SDK Testnet

### 1. Create Cosmos Application

```bash
cd cosmos

# Initialize the chain
starport chain build
```

### 2. Build the Chain

```bash
make build
```

### 3. Initialize Chain

```bash
./cosmosd init testnet --chain-id hybrid-chain
```

### 4. Add Keys

```bash
./cosmosd keys add alice
./cosmosd keys add bob
```

### 5. Generate Genesis Account

```bash
./cosmosd add-genesis-account alice 1000000stake
./cosmosd gentx alice 1000000stake --chain-id hybrid-chain
./cosmosd collect-gentxs
```

### 6. Start the Chain

```bash
./cosmosd start
```

The chain will start on port 26657 (RPC) and 9090 (gRPC).

## Configure Bridge Service

### 1. Set Environment Variables

```bash
cd bridge

export FABRIC_CONFIG_PATH="../fabric-network/config/connection-profile.json"
export FABRIC_CHANNEL_ID="mychannel"
export COSMOS_NODE_URI="http://localhost:26657"
export COSMOS_CHAIN_ID="hybrid-chain"
```

### 2. Run Bridge Service

```bash
go run main.go
```

## Testing the Integration

### 1. Create an Asset

```bash
curl -X POST http://localhost:8080/api/assets \
  -H "Content-Type: application/json" \
  -d '{
    "id": "asset001",
    "name": "Real Estate Property A",
    "description": "Commercial building",
    "owner": "owner1",
    "value": "1000000"
  }'
```

### 2. Verify the Asset was Stored in Fabric

```bash
# Query from Fabric using peer
docker exec cli peer chaincode query \
  -C mychannel \
  -n asset_cc \
  -c '{"Args":["GetAsset","asset001"]}'
```

### 3. Verify the Hash Proof was Stored in Cosmos

```bash
# Query from Cosmos
curl http://localhost:26657/abci_query?path="custom/proofofexistence/proof"&data="<hash>"
```

### 4. Run Full Integration Test

```bash
./test/test_flow.sh
```

## Troubleshooting

### Fabric Issues

- **Chaincode not found**: Ensure chaincode is deployed with correct name
- **Channel not created**: Run `./network.sh up createChannel -c mychannel` again
- **Peer connection error**: Check if Fabric containers are running

### Cosmos Issues

- **Genesis error**: Delete `~/.cosmos` and reinitialize
- **Port already in use**: Change port in `~/.cosmos/config/config.toml`
- **Module not found**: Ensure proofofexistence module is registered

### Bridge Service Issues

- **Fabric SDK error**: Ensure Fabric network is running
- **Cosmos connection error**: Check if Cosmos node is running on correct port
- **gRPC errors**: Check network connectivity

## Architecture

```
┌──────────────────────────────────────────────────────────┐
│                     Bridge Service                       │
│                     (Go + gRPC)                          │
│                                                           │
│  ┌──────────────────┐      ┌──────────────────┐        │
│  │ Fabric Client    │      │ Cosmos Client    │        │
│  │ (Hyperledger)  │      │ (Cosmos SDK)      │        │
│  └────────┬────────┘      └────────┬─────────┘          │
│           │                       │                    │
└───────────┼───────────────────────┼───────────────────┘
            │                       │
            ▼                       ▼
  ┌─────────────────┐    ┌─────────────────┐
  │ Fabric Network │    │ Cosmos Chain    │
  │ (Private)       │    │ (Public)        │
  │                 │    │                 │
  │ - Asset data    │    │ - Hash proofs   │
  │ - Details       │    │ - Verification  │
  └─────────────────┘    └─────────────────┘
```

## Next Steps

1. Deploy chaincode updates to Fabric
2. Add Cosmos SDK transactions for proof storage
3. Implement event listeners for real-time updates
4. Add authentication and authorization
5. Implement REST API wrapper over gRPC
