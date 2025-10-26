#!/bin/bash

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}🏗️  Building Hybrid Tokenized Asset Registry${NC}"
echo "==========================================="
echo ""

# Build Bridge Service
echo -e "${YELLOW}Building Bridge Service (Go)...${NC}"
cd bridge
go mod download
go mod tidy
go build -o bridge-service main.go
cd ..
echo -e "${GREEN}✓ Bridge service built${NC}"
echo ""

# Build Frontend
echo -e "${YELLOW}Building Frontend (React)...${NC}"
cd frontend
if [ ! -d "node_modules" ]; then
    npm install
fi
npm run build
cd ..
echo -e "${GREEN}✓ Frontend built${NC}"
echo ""

# Build Chaincode
echo -e "${YELLOW}Building Chaincode...${NC}"
cd chaincode/asset
go mod download
go build
cd ../..
echo -e "${GREEN}✓ Chaincode built${NC}"
echo ""

echo -e "${GREEN}✅ Build complete!${NC}"
echo ""
echo "Built artifacts:"
echo "  - bridge/bridge-service"
echo "  - frontend/build/"
echo "  - chaincode/asset/asset"

