@echo off
echo 🔨 Building CLI Todo App for multiple platforms...
echo.

REM Create builds directory
if not exist builds mkdir builds

REM Windows builds
echo 📦 Building for Windows (64-bit)...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -o builds\todo-windows-amd64.exe .

echo 📦 Building for Windows (32-bit)...
set GOARCH=386
go build -ldflags="-s -w" -o builds\todo-windows-386.exe .

REM Linux builds
echo 📦 Building for Linux (64-bit)...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o builds\todo-linux-amd64

echo 📦 Building for Linux (ARM64)...
set GOARCH=arm64
go build -ldflags="-s -w" -o builds\todo-linux-arm64

REM macOS builds
echo 📦 Building for macOS (Intel)...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -o builds\todo-darwin-amd64

echo 📦 Building for macOS (Apple Silicon)...
set GOARCH=arm64
go build -ldflags="-s -w" -o builds\todo-darwin-arm64

echo.
echo ✅ Build complete! Executables are in the builds\ directory
echo.
dir builds
echo.
echo 📝 Usage instructions:
echo    Windows: builds\todo-windows-amd64.exe -list
echo    Linux:   builds/todo-linux-amd64 -list
echo    macOS:   builds/todo-darwin-amd64 -list
