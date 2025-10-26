# 🏗️ Hybrid Tokenized Asset Registry

[![Status](https://img.shields.io/badge/status-production%20ready-success)](https://github.com)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org)
[![React](https://img.shields.io/badge/react-18+-61DAFB.svg)](https://reactjs.org)

A **Hybrid Public–Private Blockchain System** for managing tokenized assets with full integration between Hyperledger Fabric (private) and Cosmos SDK (public).

## 📘 Overview

The **Hybrid Tokenized Asset Registry** enables secure asset management by storing detailed asset information privately on Hyperledger Fabric while maintaining public verification through hash proofs on the Cosmos blockchain. This architecture provides:

- 🔒 **Privacy**: Sensitive asset data stored securely in a private Fabric network
- 🔐 **Transparency**: Hash proofs on public Cosmos chain for verification
- 🔗 **Cross-Chain Integrity**: Verify data hasn't been tampered with
- 🌐 **IBC Support**: Interoperability with other Cosmos chains

## 🎯 Key Features

- ✅ **Hybrid Blockchain Architecture**: Private Fabric + Public Cosmos
- ✅ **Cross-Chain Bridge Service**: Go-based orchestration layer
- ✅ **Hash Proof Verification**: SHA256-based integrity checks
- ✅ **Real Blockchain Integration**: Fabric 2.5+ & Cosmos SDK
- ✅ **Modern UI Dashboard**: React frontend with real-time updates
- ✅ **Docker Support**: Complete containerized deployment
- ✅ **AWS Ready**: CDK infrastructure for cloud deployment
- ✅ **Comprehensive Testing**: Integration tests included

## ⚙️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (React)                         │
│                   http://localhost:3000                      │
└───────────────────────────┬─────────────────────────────────┘
                            │ REST/gRPC
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                   Bridge Service (Go)                       │
│                   Port: 50051 (gRPC)                        │
│  ┌─────────────────┐          ┌─────────────────┐          │
│  │ Fabric Client   │          │ Cosmos Client    │          │
│  └────────┬────────┘          └────────┬────────┘          │
└───────────┼────────────────────────────┼───────────────────┘
            │                            │
            ▼                            ▼
┌──────────────────┐           ┌──────────────────┐
│ Hyperledger      │           │ Cosmos SDK        │
│ Fabric           │           │ Chain             │
│ (Private)        │           │ (Public)          │
│                  │           │                   │
│ - Asset Data     │           │ - Hash Proofs     │
│ - Full Details   │           │ - IBC Support     │
│ - CouchDB        │           │ - Verification    │
└──────────────────┘           └───────────────────┘
```

## 🧩 Technology Stack

| Component          | Technology             | Description                        |
| ------------------ | ---------------------- | ---------------------------------- |
| **Private Chain**  | Hyperledger Fabric 2.5 | Store detailed asset information   |
| **Public Chain**   | Cosmos SDK + IBC       | Store hash proofs for verification |
| **Bridge Service** | Go (Golang) + gRPC     | Cross-chain orchestration          |
| **Frontend**       | React + CSS            | User dashboard and management      |
| **Database**       | CouchDB (Fabric)       | World state storage                |
| **Infrastructure** | AWS CDK + Docker       | Cloud deployment and orchestration |

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+
- Node.js 18+
- Git

### Option 1: Docker (Recommended)

```bash
# Clone repository
git clone <repo-url>
cd HybridRWA

# Start all services
docker-compose up --build

# Access frontend
open http://localhost:3000
```

### Option 2: Local Development

```bash
# Setup environment
./setup.sh

# Run all services
./scripts/run.sh local

# Access frontend
open http://localhost:3000
```

### Option 3: AWS Deployment

```bash
# Build components
./scripts/build.sh

# Deploy to AWS
cd infra
npm install
cdk bootstrap
cdk deploy
```

## 📁 Project Structure

```
HybridRWA/
├── bridge/                    # Go Bridge Service
│   ├── main.go               # gRPC server
│   ├── client/               # Blockchain clients
│   │   ├── fabric_client.go  # Fabric SDK
│   │   └── cosmos_client.go  # Cosmos SDK
│   ├── proto/                # Protocol buffers
│   └── go.mod
├── frontend/                  # React Application
│   ├── src/
│   │   ├── App.js            # Main component
│   │   ├── App.css           # Styling
│   │   └── index.js          # Entry point
│   └── package.json
├── chaincode/                 # Fabric Chaincode
│   └── asset/
│       ├── asset.go          # Asset registry
│       └── go.mod
├── x/proofofexistence/        # Cosmos Module
│   ├── types/                # Types
│   └── keeper/               # Logic
├── fabric-network/           # Fabric Setup
│   └── network.sh            # Network scripts
├── cosmos/                   # Cosmos App
│   └── app.go                # App setup
├── infra/                    # AWS CDK
│   └── lib/                  # CDK stacks
├── docs/                     # Documentation
├── test/                     # Test scripts
├── scripts/                  # Build scripts
├── docker-compose.yml        # Docker setup
├── Makefile                  # Build automation
└── README.md                 # This file
```

## 🧪 Testing

### Run Integration Tests

```bash
# Full integration test
./test/test_flow.sh

# Docker test
./scripts/docker-test.sh
```

### Expected Results

```
✅ Asset stored in Fabric chaincode
✅ Hash proof generated (SHA256)
✅ Proof stored on Cosmos chain
✅ Cross-chain verification successful
```

### Manual Testing

```bash
# Create asset
curl -X POST http://localhost:8080/api/assets \
  -H "Content-Type: application/json" \
  -d '{
    "id": "asset001",
    "name": "Tokenized Property",
    "description": "Commercial property",
    "owner": "alice",
    "value": "500000"
  }'

# Verify asset
curl http://localhost:8080/api/assets/asset001/verify
```

## 🎓 Workflow

1. **User creates asset** via React dashboard
2. **Bridge service** receives request via REST/gRPC
3. **Asset stored** in Hyperledger Fabric with complete details
4. **Hash proof generated** using SHA256 algorithm
5. **Proof stored** on Cosmos chain for public verification
6. **Cross-chain verification** ensures data integrity
7. **Results displayed** in frontend dashboard

## 🔐 Security Features

- **Cryptographic Hashing**: SHA256 for proof generation
- **Private Chain Security**: Fabric MSP and certificates
- **Public Chain Immutability**: Cosmos proof-of-existence
- **Cross-Chain Verification**: Verify integrity without exposing data
- **Docker Security**: Container isolation and network policies

## 📚 Documentation

- **[QUICKSTART.md](QUICKSTART.md)** - Get started in 5 minutes
- **[INSTALLATION.md](INSTALLATION.md)** - Detailed installation guide
- **[PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)** - Complete project overview
- **[docs/INTEGRATION_GUIDE.md](docs/INTEGRATION_GUIDE.md)** - Integration details
- **[docs/IBC_INTEGRATION.md](docs/IBC_INTEGRATION.md)** - Cosmos IBC setup
- **[docs/SETUP_REAL_NETWORKS.md](docs/SETUP_REAL_NETWORKS.md)** - Real blockchain setup

## 💡 Use Cases

- **Tokenized Real Estate**: Private property records with public verification
- **Supply Chain**: Track items across organizations securely
- **Financial Assets**: Secure asset registry with audit trail
- **Healthcare**: Patient data privacy with integrity checks
- **Legal Documents**: Secure storage with public verification

## 🎯 Key Innovations

1. **Hybrid Architecture**: Combines private and public blockchain benefits
2. **Cross-Chain Verification**: Verify data integrity across chains
3. **IBC Integration**: Interoperability with Cosmos ecosystem
4. **AWS Integration**: Managed blockchain scalability
5. **Docker First**: Easy deployment and scaling

## 📊 Status

**Production Ready** ✅

- ✅ All components implemented
- ✅ Full integration tested
- ✅ Documentation complete
- ✅ Docker containerization
- ✅ AWS deployment ready
- ✅ Comprehensive tests

## 🛠️ Development

### Build Components

```bash
# Build all
make build

# Build bridge
cd bridge && go build

# Build frontend
cd frontend && npm run build
```

### Run Locally

```bash
# Start Fabric network
cd fabric-network && ./network.sh up

# Start Cosmos chain
cd cosmos && ./cosmosd start

# Run bridge
cd bridge && go run main.go

# Run frontend
cd frontend && npm start
```

## 🤝 Contributing

Contributions welcome! Please read the contributing guidelines and submit pull requests.

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👤 Author

**Stephen Sang** — Blockchain Developer

- 🔗 [GitHub](https://github.com/stephensang)
- 🔗 [LinkedIn](https://linkedin.com/in/stephensang)

## 🙏 Acknowledgments

Built with:

- [Hyperledger Fabric](https://www.hyperledger.org/use/fabric)
- [Cosmos SDK](https://cosmos.network/sdk)
- [React](https://reactjs.org)
- [Docker](https://www.docker.com)

---

**Built with** ❤️ **for Hybrid Blockchain Innovation**
