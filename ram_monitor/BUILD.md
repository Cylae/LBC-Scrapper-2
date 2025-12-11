# Building for Windows

This project is written in Go, which allows cross-compilation. You can build the Windows executable from Linux, Mac, or Windows.

## 1. Prerequisites

Ensure Go is installed:
```bash
go version
```

## 2. Compile for Windows

Run the following command in the terminal within the `ram_monitor` directory:

### On Windows (PowerShell/CMD):
```cmd
go build -o ram_monitor.exe main.go
```

### On Linux / macOS (Cross-compile):
```bash
GOOS=windows GOARCH=amd64 go build -o ram_monitor.exe main.go
```

## 3. Result

You will have a `ram_monitor.exe` file. This is a standalone binary. You can copy it to any Windows machine and run it directly. No dependencies needed.
