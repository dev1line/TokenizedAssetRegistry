#!/bin/bash

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 Starting Hybrid Tokenized Asset Registry${NC}"
echo ""

# Make scripts executable
chmod +x setup.sh
chmod +x fabric-network/network.sh

# Start backend
echo -e "${YELLOW}Starting Bridge Service (Backend)...${NC}"
cd bridge
go run main.go > ../logs/bridge.log 2>&1 &
BRIDGE_PID=$!
cd ..
sleep 2

# Start frontend
echo -e "${YELLOW}Starting Frontend...${NC}"
cd frontend
npm start > ../logs/frontend.log 2>&1 &
FRONTEND_PID=$!
cd ..
sleep 3

echo ""
echo -e "${GREEN}✅ System started!${NC}"
echo ""
echo "Services running:"
echo "  - Bridge Service: http://localhost:50051"
echo "  - Frontend: http://localhost:3000"
echo ""
echo "To stop the system, press Ctrl+C"
echo ""

# Wait for user interrupt
trap "echo -e '\n${YELLOW}Stopping services...${NC}'; kill $BRIDGE_PID $FRONTEND_PID; exit" INT
wait

