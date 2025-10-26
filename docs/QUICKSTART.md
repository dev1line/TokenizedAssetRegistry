# Quick Start Guide

## 🚀 Get Started in 5 Minutes

### Prerequisites

- Docker & Docker Compose
- Go 1.21+
- Node.js 18+

### Option 1: Local Development (Fastest)

```bash
# Clone and setup
git clone <repo-url>
cd HybridRWA
./setup.sh

# Run all services
./scripts/run.sh local
```

Visit: http://localhost:3000

### Option 2: Docker (Recommended)

```bash
# Build and run
docker-compose up --build

# Or run in background
docker-compose up -d
```

Services available:

- Frontend: http://localhost:3000
- Bridge: localhost:50051

### Option 3: Real Blockchain Networks

#### Start Fabric

```bash
cd fabric-network
./network.sh up createChannel -c mychannel
./network.sh deployCC -ccn asset_cc -ccp ../chaincode/asset -ccl go
```

#### Start Cosmos

```bash
cd cosmos
./cosmosd init hybrid-testnet --chain-id hybrid-chain
./cosmosd start
```

#### Start Bridge & Frontend

```bash
# Bridge
cd bridge && go run main.go

# Frontend (new terminal)
cd frontend && npm start
```

### Option 4: AWS Deployment

```bash
# Build
./scripts/build.sh

# Deploy to AWS
./scripts/deploy.sh

# Configure environment
export AWS_DEFAULT_REGION=us-east-1
export COSMOS_RPC_ENDPOINT=https://your-cosmos-chain:26657

# Deploy
cd infra && cdk deploy
```

## 🧪 Test the Integration

### Create Asset

```bash
curl -X POST http://localhost:8080/api/assets \
  -H "Content-Type: application/json" \
  -d '{
    "id": "test001",
    "name": "Test Property",
    "description": "Test asset",
    "owner": "alice",
    "value": "100000"
  }'
```

### Verify Asset

```bash
curl http://localhost:8080/api/assets/test001/verify
```

### Run Full Test

```bash
./test/test_flow.sh
```

## 📊 Expected Results

✅ Asset stored in Hyperledger Fabric
✅ Hash proof generated (SHA256)
✅ Proof stored on Cosmos via IBC
✅ Cross-chain verification successful

## 🐛 Troubleshooting

**Port already in use?**

```bash
# Change port in scripts or docker-compose.yml
```

**Services not connecting?**

```bash
# Check logs
docker-compose logs
# or
tail -f logs/*.log
```

**Fabric network issues?**

```bash
# Restart Fabric network
cd fabric-network
./network.sh down
./network.sh up
```

## 📚 Next Steps

- Read [README.md](README.md) for architecture
- See [INSTALLATION.md](INSTALLATION.md) for details
- Check [docs/INTEGRATION_GUIDE.md](docs/INTEGRATION_GUIDE.md)
- Explore [docs/IBC_INTEGRATION.md](docs/IBC_INTEGRATION.md)

## 💡 Tips

- Use `./scripts/run.sh local` for development
- Use Docker for production-like environment
- Use AWS CDK for cloud deployment
- Check logs regularly: `tail -f logs/*.log`

Enjoy building with Hybrid Blockchains! 🎉
