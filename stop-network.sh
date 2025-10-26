#!/bin/bash

set -e

echo "🛑 Stopping HybridRWA Network"
echo "=================================="

FABRIC_NETWORK="./fabric-network"

# Stop Docker Compose services
echo ""
echo "📦 Stopping Docker services..."
docker-compose down

# Stop Fabric network
if [ -d "$FABRIC_NETWORK" ]; then
    echo ""
    echo "📦 Stopping Fabric network..."
    cd "$FABRIC_NETWORK"
    ./network.sh down
fi

echo ""
echo "✅ All services stopped!"

