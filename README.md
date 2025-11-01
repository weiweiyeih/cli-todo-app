# CLI Todo App

A simple yet powerful command-line todo list application built with Go. This project demonstrates clean code architecture, file I/O operations, and Go's standard library capabilities.

## Features

- ✅ **Add Tasks** - Create new todo items with timestamps
- 📝 **Edit Tasks** - Update existing todo titles
- 🗑️ **Delete Tasks** - Remove completed or unwanted tasks
- ✓ **Toggle Completion** - Mark tasks as complete/incomplete
- 📋 **List View** - Display all tasks in a formatted table
- 💾 **Persistent Storage** - Automatically save todos to JSON file
- ⏰ **Timestamps** - Track creation and completion times

## Technologies Used

- **Go 1.x** - Modern, efficient programming language
- **Flag Package** - Built-in command-line argument parsing
- **JSON Encoding** - Structured data persistence
- **Aquasecurity Table** - Beautiful terminal table formatting

## Installation

### Prerequisites

- Go 1.16 or higher installed on your system
- Git (optional, for cloning)

### Setup

1. Clone or download this repository:

```bash
git clone https://github.com/yourusername/cli-todo-app.git
cd cli-todo-app
```

2. Install dependencies:

```bash
go mod download
```

3. Build the application:

```bash
go build -o todo .
```

## Usage

### Available Commands

#### List all todos

```bash
./todo -list
```

#### Add a new todo

```bash
./todo -add "Buy groceries"
```

#### Edit a todo (by index)

```bash
./todo -edit "0:Buy organic groceries"
```

Format: `index:new_title`

#### Toggle todo completion status

```bash
./todo -toggle 0
```

#### Delete a todo

```bash
./todo -del 0
```

### Example Workflow

```bash
# Add some tasks
./todo -add "Learn Go programming"
./todo -add "Build a CLI app"
./todo -add "Update portfolio"

# View all tasks
./todo -list

# Mark first task as complete
./todo -toggle 0

# Edit a task
./todo -edit "2:Update GitHub portfolio"

# Delete a task
./todo -del 1

# View updated list
./todo -list
```

## Project Structure

```
cli-todo-app/
├── main.go          # Application entry point
├── todo.go          # Todo struct and core business logic
├── command.go       # Command-line flag handling
├── storage.go       # Generic file storage implementation
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
└── todos.json       # Persistent storage (auto-generated)
```

## Code Highlights

### Generic Storage Layer

The application uses Go generics to create a reusable storage system:

```go
type Storage[T any] struct {
    Filename string
}
```

### Clean Architecture

- Separation of concerns with distinct files for different responsibilities
- Pointer receivers for efficient memory usage
- Error handling throughout the application

### Data Persistence

Todos are automatically saved to `todos.json` after each operation, ensuring data is never lost between sessions.

## Development

### Running in Development Mode

```bash
go run . -list
```

### Running Tests (if applicable)

```bash
go test ./...
```

### Building Standalone Executables

Go compiles to a single binary with no external dependencies, making it perfect for portable executables.

#### Build for Your Current Platform

```bash
# Creates an executable for your current OS
go build -o todo .

# On Windows, this creates todo.exe
# On macOS/Linux, this creates todo
```

#### Cross-Compile for Different Platforms

**Windows (64-bit):**

```bash
GOOS=windows GOARCH=amd64 go build -o todo-windows.exe .
```

**Windows (32-bit):**

```bash
GOOS=windows GOARCH=386 go build -o todo-windows-32.exe .
```

**Linux (64-bit):**

```bash
GOOS=linux GOARCH=amd64 go build -o todo-linux .
```

**Linux (ARM - Raspberry Pi):**

```bash
GOOS=linux GOARCH=arm64 go build -o todo-linux-arm .
```

**macOS (Intel):**

```bash
GOOS=darwin GOARCH=amd64 go build -o todo-mac-intel .
```

**macOS (Apple Silicon M1/M2):**

```bash
GOOS=darwin GOARCH=arm64 go build -o todo-mac-arm .
```

#### Build All Platforms at Once

Create a build script to generate executables for all major platforms:

**build-all.sh** (Linux/macOS):

```bash
#!/bin/bash
mkdir -p builds

# Windows
GOOS=windows GOARCH=amd64 go build -o builds/todo-windows-amd64.exe .
GOOS=windows GOARCH=386 go build -o builds/todo-windows-386.exe .

# Linux
GOOS=linux GOARCH=amd64 go build -o builds/todo-linux-amd64 .
GOOS=linux GOARCH=arm64 go build -o builds/todo-linux-arm64 .

# macOS
GOOS=darwin GOARCH=amd64 go build -o builds/todo-darwin-amd64 .
GOOS=darwin GOARCH=arm64 go build -o builds/todo-darwin-arm64 .

echo "Build complete! Check the builds/ directory"
```

Make it executable: `chmod +x build-all.sh && ./build-all.sh`

**build-all.bat** (Windows):

```batch
@echo off
mkdir builds

echo Building for Windows...
set GOOS=windows
set GOARCH=amd64
go build -o builds\todo-windows-amd64.exe .

echo Building for Linux...
set GOOS=linux
set GOARCH=amd64
go build -o builds\todo-linux-amd64

echo Building for macOS...
set GOOS=darwin
set GOARCH=amd64
go build -o builds\todo-darwin-amd64

echo Build complete! Check the builds directory
```

#### Reduce Binary Size (Optional)

To create smaller executables, use build flags:

```bash
go build -ldflags="-s -w" -o todo .
```

- `-s` removes symbol table
- `-w` removes DWARF debugging information

This can reduce file size by ~30-40%.

#### Using the Executables

The compiled binaries are completely standalone:

1. Copy the executable to any machine with the same OS/architecture
2. No Go installation needed on the target machine
3. No dependencies to install
4. Just run the executable directly

**Note:** The `todos.json` file will be created in the same directory where you run the executable.

## Learning Outcomes

This project demonstrates:

- Go fundamentals (structs, methods, pointers)
- Command-line application development
- File I/O and JSON serialization
- Error handling patterns
- Go modules and dependency management
- Generic programming in Go
- Clean code principles

## Future Enhancements

- [ ] Add priority levels to todos
- [ ] Implement due dates and reminders
- [ ] Add search and filter functionality
- [ ] Support for categories/tags
- [ ] Export todos to different formats (CSV, Markdown)
- [ ] Add unit tests
- [ ] Implement undo functionality

## Contributing

Contributions, issues, and feature requests are welcome! Feel free to check the issues page.

## License

This project is open source and available under the [MIT License](LICENSE).

## Author

**Your Name**

- GitHub: [@weiweiyeih](https://github.com/weiweiyeih)
- LinkedIn: [William Yeh](https://www.linkedin.com/in/william-rw-yeh/)

---

⭐ If you found this project helpful, please consider giving it a star!
