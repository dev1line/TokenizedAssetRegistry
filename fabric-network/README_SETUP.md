# Fabric Network Setup

This directory is a self-contained Hyperledger Fabric test network configuration for the HybridRWA project.

## Overview

The `fabric-network` directory has been configured to be independent of the `fabric-samples` directory. All necessary files, binaries, and configurations have been copied here so you can safely remove the `fabric-samples` and `blockchain-fabric/fabric-samples` directories.

## Directory Structure

```
fabric-network/
├── bin/                     # Fabric binaries (peer, orderer, configtxgen, etc.)
├── config/                  # Configuration files (core.yaml, orderer.yaml, etc.)
├── configtx/                # Configtx configuration
├── organizations/            # Crypto materials for organizations
├── scripts/                 # Network management scripts
├── compose/                 # Docker compose files
├── chaincode/               # Compiled chaincode packages
└── network.sh               # Main network management script
```

## Usage

### Start the Fabric Network

```bash
./start-network.sh
```

This will:

1. Start the Fabric network with orderer and peers
2. Create the channel
3. Deploy the asset chaincode
4. Start Docker services (bridge, frontend, cosmos)

### Stop the Fabric Network

```bash
./stop-network.sh
```

### Manual Network Operations

```bash
cd fabric-network

# Start network
./network.sh up

# Create channel
./network.sh createChannel -c mychannel

# Deploy chaincode
./network.sh deployCC -ccn asset -ccp ../chaincode/asset -ccl go -c mychannel

# Stop network
./network.sh down
```

## Key Changes Made

1. **Copied all necessary files** from `fabric-samples/test-network` to `fabric-network`
2. **Updated bin path references** in `network.sh` to use `fabric-network/bin` instead of `../bin`
3. **Updated config path references** to use `fabric-network/config` instead of `../config`
4. **Updated start-network.sh** to use `fabric-network` instead of `fabric-samples`
5. **Fixed chaincode deployment path** in `start-network.sh` to use relative path `../chaincode/asset`

## Dependencies

- Docker and Docker Compose
- Fabric binaries in `fabric-network/bin/`
- Configuration files in `fabric-network/config/`

## Important Notes

- The network.sh script is self-contained and doesn't reference fabric-samples
- All paths are relative to the fabric-network directory
- Binaries are included in the bin/ directory
- The project can now run independently without fabric-samples
