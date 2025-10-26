#!/bin/bash

set -e

echo "🚀 Starting HybridRWA Network"
echo "================================"

FABRIC_NETWORK="./fabric-network"

# Check if Fabric network exists
if [ ! -d "$FABRIC_NETWORK" ]; then
    echo "❌ Fabric network not found!"
    echo "Please ensure fabric-network directory exists"
    exit 1
fi

# Start Fabric network
echo ""
echo "📦 Starting Fabric network..."
cd "$FABRIC_NETWORK"

# Export bin path for peer commands  
export PATH="${PWD}/bin:${PATH}"

# Start network
./network.sh up createChannel -c mychannel

# Deploy chaincode
echo ""
echo "📦 Deploying asset chaincode..."
./network.sh deployCC -ccn asset -ccp ../chaincode/asset -ccl go -c mychannel

echo ""
echo "✅ Fabric network is running!"
echo ""

# Go back to project root
cd - > /dev/null

# Start Cosmos and other services with Docker Compose
echo "📦 Starting Cosmos and Bridge services..."
docker-compose up -d bridge frontend cosmos

echo ""
echo "✅ All services started!"
echo ""
echo "Services:"
echo "  - Frontend: http://localhost:3000"
echo "  - Bridge: http://localhost:50051 (gRPC)"
echo "  - Bridge REST: http://localhost:8080"
echo "  - Cosmos: http://localhost:26657"
echo ""
echo "Fabric network:"
echo "  - Orderer: localhost:7050"
echo "  - Peer0.Org1: localhost:7051"
echo ""
echo "To stop: ./stop-network.sh"

