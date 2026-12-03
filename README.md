# DockUI

DockUI is a terminal dashboard for day-to-day Docker management.

It is built for fast operational work inside a TUI: inspect what is running, check logs, manage images and volumes, work with compose projects, and clean up Docker resources without bouncing between shell commands.

![DockUI screenshot](assets/dockui.png)

## Why DockUI

Docker already has a strong CLI. DockUI exists for the moments where the CLI becomes too fragmented:

- you want a fast live view of containers, images, volumes, networks, and compose projects
- you need logs, inspect output, stats, and cleanup actions in one place
- you want common operational actions without memorizing a pile of commands

## Features

- Container management: start, stop, restart, remove, bulk stop/remove
- Live container stats: CPU, memory, disk I/O, network I/O
- Container logs: follow mode, timestamps toggle, search, tail selection
- Container inspect view: env vars, mounts, networks, IPs, labels, health, restart policy
- In-dashboard container exec for quick commands
- Image management: inspect, history, tag, remove, prune dangling, prune unused
- Volume management: inspect, delete, bulk delete, attached container details
- Network management: inspect, create, remove, connect container, disconnect container
- Compose management: up, down, restart, pull, logs, project details
- System page: Docker version, context, runtime info, feature availability, disk usage, warnings
- Cleanup tools: stopped containers, unused volumes, unused networks, dangling build cache
- Search, filter, and sort support across major resource pages

## Requirements

- Go `1.26.4` or newer if you want to build from source
- Docker installed and available on your machine
- Access to a running Docker daemon
- Docker Compose v2 available through Docker if you want Compose features

## Supported environment

DockUI is a local, interactive terminal application for one person managing a Docker daemon. It uses the Docker CLI and the Docker context selected in your environment; it does not connect to the Docker API directly.

The minimum Docker Engine version has not yet been defined. DockUI expects a Docker CLI and daemon that support the commands and JSON output used by the features you select. Compose features require the Compose v2 CLI plugin. Buildx is optional and is reported as an unavailable feature when it is not installed.

The parser tests cover the CLI output formats currently accepted by DockUI: JSON arrays and JSON-lines for Compose lists and project details, and JSON-lines for Docker resource lists. Optional fields are allowed to be absent. These format fixtures do not establish support for specific Docker Engine releases.

If Docker is not installed, the daemon is unavailable, or the selected context cannot connect, DockUI reports the connection error in the dashboard. Docker-dependent pages and actions need a working daemon. Compose and Buildx features can be unavailable independently of the other Docker pages.

## Installation

### Install with Go

```bash
go install github.com/rudraditya21/dockui@latest
```

### Build locally

```bash
git clone https://github.com/rudraditya21/dockui.git
cd dockui
go build -o dockui .
```

## Usage

Run:

```bash
dockui
```

If you built locally without installing:

```bash
./dockui
```

DockUI opens in the terminal alternate screen and is meant to be keyboard-driven.

## Navigation

- `↑/↓` switch top-level pages
- `j/k` move inside lists and detail sections
- `/` search on supported pages
- `esc` clear transient UI state or close open panels
- `q` quit

Page-specific actions are shown in the footer inside the app.

## Project Status

DockUI is usable now, but the project is still early. Its interface and workflows may change as the project is completed. Docker Engine version compatibility has not yet been formally tested or published.

## License

DockUI is released under the [MIT License](LICENSE).
