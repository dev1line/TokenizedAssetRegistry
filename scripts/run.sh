#!/bin/bash

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

ENV=${1:-local}

echo -e "${BLUE}🚀 Starting Hybrid Tokenized Asset Registry${NC}"
echo "Environment: $ENV"
echo "============================================="
echo ""

# Create logs directory
mkdir -p logs

case $ENV in
  local)
    echo -e "${YELLOW}Starting in LOCAL mode...${NC}"
    
    # Start Bridge Service
    echo -e "${YELLOW}Starting Bridge Service...${NC}"
    cd bridge
    go run main.go > ../logs/bridge.log 2>&1 &
    BRIDGE_PID=$!
    echo "Bridge PID: $BRIDGE_PID"
    cd ..
    sleep 2
    
    # Start Frontend
    echo -e "${YELLOW}Starting Frontend...${NC}"
    cd frontend
    npm start > ../logs/frontend.log 2>&1 &
    FRONTEND_PID=$!
    echo "Frontend PID: $FRONTEND_PID"
    cd ..
    
    echo ""
    echo -e "${GREEN}✅ Services started!${NC}"
    echo ""
    echo "Services:"
    echo "  - Bridge: http://localhost:50051"
    echo "  - Frontend: http://localhost:3000"
    echo ""
    echo "To stop: kill $BRIDGE_PID $FRONTEND_PID"
    
    # Wait for interrupt
    trap "echo -e '\n${YELLOW}Stopping services...${NC}'; kill $BRIDGE_PID $FRONTEND_PID 2>/dev/null; exit" INT
    wait
    ;;
    
  docker)
    echo -e "${YELLOW}Starting with Docker...${NC}"
    docker-compose up -d
    echo -e "${GREEN}✅ Services started!${NC}"
    docker-compose ps
    ;;
    
  aws)
    echo -e "${YELLOW}Deploying to AWS...${NC}"
    ./scripts/deploy.sh
    ;;
    
  *)
    echo -e "${RED}Unknown environment: $ENV${NC}"
    echo "Usage: ./scripts/run.sh [local|docker|aws]"
    exit 1
    ;;
esac

