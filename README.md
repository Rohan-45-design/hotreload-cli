# Hot Reload CLI Tool

This project implements a lightweight hot reload tool in Go.

The tool watches a project directory for code changes, rebuilds the project automatically, and restarts the server.

## Features

- Recursive file watching
- Automatic rebuild and restart
- Debounce mechanism to avoid duplicate builds
- Build cancellation
- Process management
- Real-time logging
- File filtering
- Crash loop protection

## Usage

Build the CLI tool:

go build -o hotreload ./cmd/hotreload

Run:

hotreload --root ./testserver \
--build "go build -o ./bin/server ./testserver" \
--exec "./bin/server"

## Architecture

CLI
 ↓
Watcher
 ↓
Debounce
 ↓
Build Manager
 ↓
Process Manager
