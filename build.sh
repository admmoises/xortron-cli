#!/bin/bash
#
# Build script para xortron-cli
# Compila para Windows, Linux e macOS
#

set -e

VERSION="2.0.0"
NAME="xortron-chat"
OUTPUT_DIR="dist"

echo "🔨 Building xortron-cli v${VERSION}..."
echo ""

mkdir -p "$OUTPUT_DIR"

# Windows (64-bit)
echo "📦 Building Windows (amd64)..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/${NAME}-windows-amd64.exe" .

# Linux (64-bit)
echo "📦 Building Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/${NAME}-linux-amd64" .

# Linux (ARM64)
echo "📦 Building Linux (arm64)..."
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/${NAME}-linux-arm64" .

# macOS (Intel)
echo "📦 Building macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/${NAME}-macos-amd64" .

# macOS (Apple Silicon)
echo "📦 Building macOS (arm64)..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "${OUTPUT_DIR}/${NAME}-macos-arm64" .

echo ""
echo "✅ Build completo!"
echo ""
echo "Arquivos gerados em ${OUTPUT_DIR}/:"
ls -lh "$OUTPUT_DIR"
