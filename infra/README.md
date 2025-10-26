# Infrastructure - Hybrid Tokenized Asset Registry

This directory contains AWS CDK infrastructure for deploying the Hybrid Tokenized Asset Registry to AWS.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   AWS Cloud Architecture               │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  ┌──────────────────────────────────────────┐          │
│  │        Application Load Balancer        │          │
│  └───────────────────┬──────────────────────┘         │
│                      │                                   │
│          ┌───────────┴───────────┐                     │
│          │                       │                      │
│          ▼                       ▼                      │
│  ┌──────────────┐        ┌──────────────┐            │
│  │   Frontend   │        │    Bridge     │            │
│  │  (ECS Fargate)│        │  (ECS Fargate)│            │
│  └──────┬───────┘        └──────┬────────┘            │
│         │                      │                       │
│         │                      ▼                       │
│         │              ┌──────────────┐               │
│         │              │ AWS Managed   │               │
│         │              │ Blockchain    │               │
│         │              │ (Fabric)       │               │
│         │              └───────────────┘               │
│         │                                              │
│         └─────────────────┐                           │
│                           ▼                            │
│                  ┌──────────────┐                     │
│                  │ Cosmos IBC    │                     │
│                  │ Integration   │                     │
│                  └───────────────┘                     │
└─────────────────────────────────────────────────────────┘
```

## Components

### 1. AWS Managed Blockchain

- **Service**: Hyperledger Fabric
- **Edition**: STARTER
- **Network**: Hybrid Fabric Network
- **Member**: Hybrid Member

### 2. ECS Cluster

- **Fargate Services**: Bridge and Frontend
- **Load Balancer**: Application Load Balancer
- **Auto Scaling**: Enabled

### 3. Cosmos Integration

- **IBC Relayer**: Connects to external Cosmos chain
- **RPC Endpoint**: Configurable via SSM Parameter Store

## Deployment

### Prerequisites

1. AWS CLI configured
2. CDK installed: `npm install -g aws-cdk`
3. Node.js 16+ installed

### Steps

1. **Install dependencies**:

```bash
npm install
```

2. **Bootstrap CDK** (first time only):

```bash
cdk bootstrap
```

3. **Deploy stack**:

```bash
cdk deploy
```

### Custom Deployment

With specific Cosmos endpoint:

```bash
cdk deploy --parameters CosmosEndpoint=https://cosmos.example.com:26657
```

### Environment Variables

Set these before deployment:

```bash
export AWS_DEFAULT_REGION=us-east-1
export COSMOS_RPC_ENDPOINT=https://your-cosmos-chain:26657
export IBC_RELAYER_ENDPOINT=https://your-ibc-relayer:26657
```

## Configuration

### Fabric Network

The AWS Managed Blockchain network uses:

- Hyperledger Fabric 2.4
- STARTER edition
- Voting threshold: 50%
- 1 member (can add more)

### Bridge Service

Environment variables configured:

- `FABRIC_NETWORK_ID`: Auto-configured
- `COSMOS_NODE_URI`: From parameter store
- `BRIDGE_PORT`: 50051

### Frontend Service

- Public facing load balancer
- Auto-scales with traffic
- Connects to bridge service

## Monitoring

### CloudWatch Logs

Services log to:

- `/hybridrwa/ecs/bridge`
- `/hybridrwa/ecs/frontend`

### Metrics

Key metrics to monitor:

- ECS task CPU/Memory
- ALB request count
- Fabric transaction count
- Bridge service health

## Troubleshooting

### Issue: Deployment fails on Managed Blockchain

**Solution**: Ensure you have the required IAM permissions for Managed Blockchain

### Issue: Bridge can't connect to Fabric

**Solution**: Check security groups and VPC configuration

### Issue: Frontend can't reach Bridge

**Solution**: Verify ALB target group health checks

## Cleanup

To destroy all resources:

```bash
cdk destroy
```

⚠️ **Warning**: This will delete all resources including the Managed Blockchain network!

## Cost Estimation

Approximate monthly costs:

- AWS Managed Blockchain: $50 (Starter edition)
- ECS Fargate: ~$50-100
- Application Load Balancer: ~$20
- Data transfer: Variable
- **Total**: ~$120-170/month

## Security Considerations

1. **Network Security**: Private subnets for ECS tasks
2. **IAM Roles**: Least privilege access
3. **Managed Blockchain**: Encrypted data
4. **SSM Parameters**: Secure configuration storage

## Documentation

- [AWS Managed Blockchain](https://docs.aws.amazon.com/managed-blockchain/)
- [CDK Documentation](https://docs.aws.amazon.com/cdk/)
- [Cosmos IBC](https://ibc.cosmos.network/)
