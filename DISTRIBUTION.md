# How to Share Your Todo App Executable

## Quick Start

Your executables are in the `builds/` directory. These are **standalone files** that don't require Go or any dependencies to run.

## Step-by-Step: Sharing with Friends

### 1. Choose the Right Executable

Ask your friend what operating system they use, then share the corresponding file:

| Friend's OS                | File to Share                   | Size    |
| -------------------------- | ------------------------------- | ------- |
| **Windows**                | `builds/todo-windows-amd64.exe` | ~2.3 MB |
| **Windows (older 32-bit)** | `builds/todo-windows-386.exe`   | ~2.2 MB |
| **macOS (Intel chip)**     | `builds/todo-darwin-amd64`      | ~2.4 MB |
| **macOS (M1/M2/M3)**       | `builds/todo-darwin-arm64`      | ~2.3 MB |
| **Linux**                  | `builds/todo-linux-amd64`       | ~2.3 MB |
| **Raspberry Pi**           | `builds/todo-linux-arm64`       | ~2.3 MB |

> **Tip:** If unsure, use `amd64` versions - they work on most modern computers.

### 2. Ways to Share the File

#### Option A: Cloud Storage (Recommended)

Upload to cloud storage and share the link:

- **Google Drive** - Upload → Get link → Share
- **Dropbox** - Upload → Share → Copy link
- **OneDrive** - Upload → Share → Copy link
- **WeTransfer** - Free for files up to 2GB

#### Option B: Email

- Attach the executable file to an email
- Most email services support 2-3MB files
- If blocked, zip it first: `zip todo.zip builds/todo-windows-amd64.exe`

#### Option C: USB Drive

- Simply copy the executable to a USB drive
- Give it to your friend physically

#### Option D: GitHub Releases (Professional)

1. Create a release on GitHub
2. Upload all executables as release assets
3. Share the release URL

Example release URL: `https://github.com/yourusername/cli-todo-app/releases/latest`

### 3. Instructions for Your Friend

**Send these instructions along with the executable:**

---

## 📥 Installation Instructions (For Recipients)

### Windows Users:

1. Download `todo-windows-amd64.exe`
2. Move it to any folder (e.g., `C:\Tools\` or Desktop)
3. Open Command Prompt (cmd) or PowerShell
4. Navigate to the folder: `cd C:\Tools`
5. Run: `todo-windows-amd64.exe -list`

**Optional:** Rename to `todo.exe` for easier use

### macOS Users:

1. Download the file (e.g., `todo-darwin-arm64`)
2. Open Terminal
3. Navigate to download folder: `cd ~/Downloads`
4. Make it executable: `chmod +x todo-darwin-arm64`
5. Run: `./todo-darwin-arm64 -list`

**Optional:** Move to `/usr/local/bin/todo` to run from anywhere

### Linux Users:

1. Download the file (e.g., `todo-linux-amd64`)
2. Open Terminal
3. Make it executable: `chmod +x todo-linux-amd64`
4. Run: `./todo-linux-amd64 -list`

## 📝 How to Use

```bash
# List all todos
./todo -list

# Add a new todo
./todo -add "Buy groceries"

# Mark todo as complete (by index)
./todo -toggle 0

# Edit a todo
./todo -edit "0:Buy organic groceries"

# Delete a todo
./todo -del 0
```

**Note:** Replace `./todo` with your actual filename (e.g., `todo-windows-amd64.exe` on Windows)

---

## Creating a GitHub Release (Professional Method)

If you want to professionally distribute your app:

### 1. Create a Release on GitHub

```bash
# Make sure all changes are committed
git add .
git commit -m "Add build scripts and documentation"
git push origin main

# Create a tag for the release
git tag -a v1.0.0 -m "Initial release"
git push origin v1.0.0
```

### 2. Create Release on GitHub Website

1. Go to your repository on GitHub
2. Click "Releases" → "Create a new release"
3. Choose tag: `v1.0.0`
4. Title: "CLI Todo App v1.0.0"
5. Description: Copy from README features section
6. Upload all files from `builds/` directory as assets
7. Click "Publish release"

### 3. Share the Release URL

Share this link with anyone:

```
https://github.com/yourusername/cli-todo-app/releases/latest
```

People can download the version they need directly!

## Security Note

⚠️ **Important:** When sharing executables:

- Your friends might see a security warning (especially on Windows)
- This is normal for unsigned executables
- Tell them it's safe - you built it yourself
- On Windows: Click "More info" → "Run anyway"
- On macOS: Right-click → "Open" (first time only)

To avoid warnings, you'd need to code-sign the apps (advanced, costs money).

## Pro Tip: Add to PATH

For easier use, friends can add the executable to their system PATH:

**Windows:**

1. Move executable to `C:\Tools\`
2. Add `C:\Tools` to PATH environment variable
3. Restart terminal
4. Run from anywhere: `todo-windows-amd64 -list`

**macOS/Linux:**

```bash
# Rename and move to /usr/local/bin
sudo mv todo-darwin-arm64 /usr/local/bin/todo
sudo chmod +x /usr/local/bin/todo

# Now run from anywhere:
todo -list
```

## Summary

✅ **Executables are in** `builds/` directory  
✅ **No installation needed** - just run the file  
✅ **Share via** cloud storage, email, USB, or GitHub releases  
✅ **Each file is ~2.3MB** and completely standalone  
✅ **Works on any machine** with the matching OS/architecture

Your friends can use the app immediately without installing Go or any dependencies!
