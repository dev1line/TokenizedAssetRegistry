# Integration Guide: Real Fabric + Cosmos Testnet

## Overview

This guide shows how to integrate a real Hyperledger Fabric network with a real Cosmos SDK testnet using the bridge service.

## Complete Setup Process

### Step 1: Start Hyperledger Fabric Network

```bash
cd fabric-network

# Download Fabric if not exists
if [ ! -d "../fabric-samples" ]; then
    curl -sSL https://bit.ly/2ysbOFE | bash -s -- 2.5.3 1.5.3
fi

# Start the network
./network.sh up createChannel -c mychannel

# Deploy chaincode
./network.sh deployCC -ccn asset_cc -ccp ../chaincode/asset -ccl go -c mychannel

# Verify
docker ps | grep fabric
```

### Step 2: Build and Start Cosmos Chain

```bash
cd cosmos

# Initialize the chain
./cosmosd init hybrid-testnet --chain-id hybrid-chain

# Add keys
./cosmosd keys add validator --keyring-backend test

# Create genesis account
./cosmosd add-genesis-account validator 1000000stake

# Create validator
./cosmosd gentx validator 1000000stake --chain-id hybrid-chain --keyring-backend test

# Collect genesis
./cosmosd collect-gentxs

# Start the chain
./cosmosd start
```

The Cosmos chain will run on:

- RPC: `http://localhost:26657`
- gRPC: `localhost:9090`
- API: `http://localhost:1317`

### Step 3: Configure Bridge Service

Create `bridge/.env`:

```bash
FABRIC_CONFIG_PATH=../fabric-network/config/connection-profile.json
FABRIC_CHANNEL_ID=mychannel
COSMOS_NODE_URI=http://localhost:26657
COSMOS_CHAIN_ID=hybrid-chain
BRIDGE_PORT=50051
```

### Step 4: Install Bridge Dependencies

```bash
cd bridge
go mod download
go mod tidy
```

### Step 5: Start Bridge Service

```bash
source .env
go run main.go
```

### Step 6: Start Frontend

```bash
cd frontend
npm install
npm start
```

## Complete Flow Test

### 1. Create Asset via Frontend

Open `http://localhost:3000` and create a new asset.

### 2. Verify in Fabric

```bash
# Query asset from Fabric
docker exec cli peer chaincode query \
  -C mychannel \
  -n asset_cc \
  -c '{"function":"GetAsset","Args":["asset001"]}'
```

### 3. Verify Hash Proof in Cosmos

```bash
# Query proof from Cosmos
curl "http://localhost:26657/abci_query?path=/proofofexistence/proof&data=$(echo -n 'your-hash' | base64)" | jq
```

### 4. Verify Cross-Chain Integrity

Click "Verify Integrity" button in the frontend.

## Expected Results

### Asset Storage (Fabric)

- Asset stored with full details (name, description, owner, value)
- Transaction ID generated
- Status: "pending" or "active"

### Hash Proof Storage (Cosmos)

- SHA256 hash of asset data
- Stored as proof-of-existence
- Links back to Fabric asset

### Verification

- Retrieves asset from Fabric
- Generates current hash
- Queries Cosmos for matching proof
- Confirms data integrity

## API Endpoints

### Bridge Service (gRPC on port 50051)

#### Create Asset

```bash
grpcurl -plaintext \
  -d '{"id":"asset002","name":"Property B","description":"Residential","owner":"alice","value":"500000"}' \
  localhost:50051 proto.AssetService/CreateAsset
```

#### Get Asset

```bash
grpcurl -plaintext \
  -d '{"id":"asset002"}' \
  localhost:50051 proto.AssetService/GetAsset
```

#### Verify Asset

```bash
grpcurl -plaintext \
  -d '{"id":"asset002"}' \
  localhost:50051 proto.AssetService/VerifyAsset
```

### Frontend (REST on port 3000)

#### Create Asset

```bash
curl -X POST http://localhost:3000/api/assets \
  -H "Content-Type: application/json" \
  -d '{
    "id": "asset003",
    "name": "Commercial Property",
    "description": "Office building",
    "owner": "bob",
    "value": "2000000"
  }'
```

#### List Assets

```bash
curl http://localhost:3000/api/assets
```

## Troubleshooting

### Issue: Fabric Chaincode Not Found

**Solution**: Redeploy chaincode

```bash
cd fabric-network
./network.sh deployCC -ccn asset_cc -ccp ../chaincode/asset -ccl go -c mychannel
```

### Issue: Cosmos Node Not Starting

**Solution**: Check if port 26657 is available

```bash
# Check port
lsof -i :26657

# Kill existing process if needed
kill -9 <PID>

# Reinit chain
cd cosmos
rm -rf ~/.cosmos
./cosmosd init hybrid-testnet --chain-id hybrid-chain
```

### Issue: Bridge Can't Connect to Fabric

**Solution**: Verify connection profile

```bash
# Check if profile exists
ls -la fabric-network/config/connection-profile.json

# Verify network is running
docker ps | grep fabric
```

### Issue: Bridge Can't Connect to Cosmos

**Solution**: Verify Cosmos is running

```bash
# Check Cosmos status
curl http://localhost:26657/status

# Check if gRPC is listening
netstat -an | grep 9090
```

## Performance Notes

- **Fabric**: ~1-2 seconds per transaction
- **Cosmos**: ~1 second for proof storage
- **Total**: ~2-3 seconds for full cross-chain operation

## Security Considerations

1. **Fabric**: Configure MSP and certificates properly
2. **Cosmos**: Use proper key management
3. **Bridge**: Implement authentication
4. **Frontend**: Add user authentication

## Next Steps

1. Add authentication to bridge service
2. Implement event streaming for real-time updates
3. Add more complex asset types
4. Implement asset trading functionality
5. Add multi-chain support
