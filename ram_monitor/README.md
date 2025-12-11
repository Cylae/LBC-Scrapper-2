# RAM Monitor

A robust, standalone Windows application to monitor the price and availability of **Crucial Ballistix 32GB RAM** kits on eBay. It targets listings under 160€.

## Features

- **Automated Monitoring:** Runs in a loop with randomized delays to avoid detection.
- **Robustness:** Handles network errors, timeouts, and basic bot detection warnings.
- **Dual Output:**
  - Real-time console table display.
  - Appends results to `results.csv` for historical tracking.
- **Windows Native:** Compiles to a single `.exe` file. No Python or Node.js installation required for the end user.

## Requirements

- **To Run:** A Windows PC (Windows 10/11 recommended).
- **To Compile (Optional):** Go 1.20 or later.

## How to Run

1.  Double-click `ram_monitor.exe`.
2.  A console window will open showing the monitoring status.
3.  Found items will be displayed in the console and saved to `results.csv` in the same folder.
4.  Press `Ctrl+C` to stop the program.

### Troubleshooting "Bot Protection"

eBay employs strict anti-bot measures. If you see messages like:
> `[!] You might be blocked by eBay's bot protection.`

- **Cause:** Your IP address (especially if using a VPN or datacenter IP) has been flagged.
- **Solution:** Run the tool from a standard residential internet connection (Home Wi-Fi/Ethernet). The tool mimics a standard browser (Chrome/Firefox) to minimize this risk.

## Compilation Instructions (For Developers)

To build the `.exe` from source:

1.  Install [Go](https://go.dev/dl/).
2.  Open a terminal in the project directory.
3.  Run the build command:
    ```bash
    go build -o ram_monitor.exe main.go
    ```
4.  The `ram_monitor.exe` file will be created.

## Configuration

Currently, the search parameters are optimized for "Crucial Ballistix 32GB". To change them, modify the constants in `main.go` and recompile.

```go
const (
	TargetPrice  = 160.0
	SearchQuery  = "Crucial Ballistix 32GB"
    // ...
)
```
