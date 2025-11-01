#!/bin/bash

# Create builds directory
mkdir -p builds

echo "🔨 Building CLI Todo App for multiple platforms..."
echo ""

# Windows builds
echo "📦 Building for Windows (64-bit)..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o builds/todo-windows-amd64.exe .

echo "📦 Building for Windows (32-bit)..."
GOOS=windows GOARCH=386 go build -ldflags="-s -w" -o builds/todo-windows-386.exe .

# Linux builds
echo "📦 Building for Linux (64-bit)..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o builds/todo-linux-amd64 .

echo "📦 Building for Linux (ARM64)..."
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o builds/todo-linux-arm64 .

# macOS builds
echo "📦 Building for macOS (Intel)..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o builds/todo-darwin-amd64 .

echo "📦 Building for macOS (Apple Silicon)..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o builds/todo-darwin-arm64 .

echo ""
echo "✅ Build complete! Executables are in the builds/ directory:"
echo ""
ls -lh builds/
echo ""
echo "📝 Usage instructions:"
echo "   Windows: builds/todo-windows-amd64.exe -list"
echo "   Linux:   builds/todo-linux-amd64 -list"
echo "   macOS:   builds/todo-darwin-amd64 -list"
