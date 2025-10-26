#!/bin/bash

set -e

echo "🏗️  Setting up Hybrid Tokenized Asset Registry"
echo "================================================"

# Check for dependencies
echo "Checking dependencies..."

if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed. Please install Node.js 18 or later."
    exit 1
fi

if ! command -v npm &> /dev/null; then
    echo "❌ npm is not installed. Please install npm."
    exit 1
fi

echo "✅ All dependencies found"

# Setup Backend
echo ""
echo "📦 Setting up Backend (Go Bridge Service)..."
cd bridge
if [ ! -f "go.mod" ]; then
    go mod init github.com/hybridrwa/bridge
fi
go mod download
echo "✅ Backend setup complete"

# Setup Frontend
echo ""
echo "📦 Setting up Frontend (React)..."
cd ../frontend
if [ ! -d "node_modules" ]; then
    npm install
fi
echo "✅ Frontend setup complete"

echo ""
echo "✅ Setup complete!"
echo ""
echo "To run the system:"
echo "  1. Start the bridge service: cd bridge && go run main.go"
echo "  2. Start the frontend: cd frontend && npm start"
echo ""
echo "Or use Docker:"
echo "  docker-compose up"

