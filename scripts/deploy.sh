#!/bin/bash

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}🚀 Deploying Hybrid Tokenized Asset Registry${NC}"
echo "============================================="
echo ""

# Check AWS credentials
if [ -z "$AWS_ACCESS_KEY_ID" ] || [ -z "$AWS_SECRET_ACCESS_KEY" ]; then
    echo -e "${RED}Error: AWS credentials not set${NC}"
    echo "Please set: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY"
    exit 1
fi

# Deploy CDK stack
echo -e "${YELLOW}Deploying AWS Infrastructure...${NC}"
cd infra

# Install CDK dependencies
if [ ! -d "node_modules" ]; then
    npm install
fi

# Bootstrap CDK (first time only)
# cdk bootstrap

# Deploy stack
cdk deploy --all

cd ..

echo -e "${GREEN}✅ Deployment complete!${NC}"
echo ""
echo "Deployed resources:"
echo "  - AWS Managed Blockchain (Fabric)"
echo "  - EC2 instances for bridge service"
echo "  - ECS for frontend"
echo "  - Cosmos IBC integration"

