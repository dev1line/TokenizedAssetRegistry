# Installation Guide

## Prerequisites

### Required Software

1. **Go** (version 1.21 or later)

   - Download from: https://golang.org/dl/
   - Verify installation: `go version`

2. **Node.js & npm** (version 18 or later)

   - Download from: https://nodejs.org/
   - Verify installation: `node --version` and `npm --version`

3. **Docker & Docker Compose** (Optional, for containerized deployment)

   - Download from: https://www.docker.com/
   - Verify installation: `docker --version`

4. **Hyperledger Fabric** (For private blockchain)

   - Follow official guide: https://hyperledger-fabric.readthedocs.io/en/latest/install.html
   - Or use Docker: `curl -sSL https://bit.ly/2ysbOFE | bash -s`

5. **Cosmos SDK** (For public blockchain)
   - Clone: `git clone https://github.com/cosmos/cosmos-sdk.git`
   - Follow build instructions in their README

## Quick Setup

### Option 1: Automated Setup (Recommended)

```bash
# Make setup script executable
chmod +x setup.sh

# Run setup script
./setup.sh
```

### Option 2: Manual Setup

#### 1. Backend (Bridge Service)

```bash
cd bridge

# Install dependencies
go mod download

# Run the service
go run main.go
```

The bridge service will be available at `localhost:50051`

#### 2. Frontend

```bash
cd frontend

# Install dependencies
npm install

# Run the development server
npm start
```

The frontend will be available at `http://localhost:3000`

## Blockchain Networks Setup

### Hyperledger Fabric (Private Chain)

```bash
cd fabric-network

# Start the network
./network.sh up createChannel -c mychannel

# Deploy the chaincode
./network.sh deployCC -ccn asset_cc -ccp ../chaincode/asset -ccl go
```

### Cosmos SDK (Public Chain)

```bash
cd cosmos

# Build the application
make build

# Initialize the chain
./cosmosd init localnet

# Start the chain
./cosmosd start
```

## Docker Setup

If you prefer to use Docker:

```bash
# Build and start all services
docker-compose up --build

# Or run in detached mode
docker-compose up -d
```

## Verification

1. **Backend**: Check if the bridge service is running

   ```bash
   curl http://localhost:50051
   ```

2. **Frontend**: Open browser at `http://localhost:3000`

   - You should see the Tokenized Asset Registry dashboard

3. **Fabric Network**: Verify network is running

   ```bash
   docker ps | grep fabric
   ```

4. **Cosmos Network**: Verify node is running
   ```bash
   curl http://localhost:26657/status
   ```

## Troubleshooting

### Backend Issues

- **Port 50051 already in use**: Change the port in `bridge/main.go` or kill the process using the port
- **Go module errors**: Run `go mod tidy` in the bridge directory

### Frontend Issues

- **Port 3000 already in use**: The terminal will prompt to use another port
- **npm install errors**: Try `rm -rf node_modules package-lock.json && npm install`

### Blockchain Issues

- **Fabric network not starting**: Ensure Docker is running and has enough resources
- **Cosmos node not connecting**: Check if the node is running on the correct port (default: 26657)

## Development Workflow

1. **Start Backend**: `cd bridge && go run main.go`
2. **Start Frontend**: `cd frontend && npm start`
3. **Test Chaincode**: Use the Fabric CLI or SDK to interact with the chaincode
4. **Monitor Logs**: Check logs for both services to debug issues

## Next Steps

- Read the [README.md](README.md) for system architecture
- Review [API documentation](docs/API.md) for API endpoints
- See [examples](examples/) for usage examples
