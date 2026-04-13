#!/bin/bash
# build-docker.sh

echo "🐳 Building Docker image..."
docker build -t dashboard-viagens:latest .

echo "✅ Build complete!"
echo "🚀 To run: docker-compose up -d"