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
- Docker CLI installed and available in `PATH`
- Access to a running Docker daemon through the selected Docker context
- Docker Compose v2 plugin for Compose project features (optional)

## Supported environment

DockUI is a local, interactive terminal application. It runs the Docker CLI on your machine and uses the CLI's selected context, credentials, and connection settings; it does not connect to the Docker API directly. The account running DockUI needs permission to use both the CLI configuration and the selected daemon.

The minimum Docker Engine version has not yet been defined. DockUI expects a Docker CLI and daemon that support the commands and JSON output used by the features you select. Compose features require the Compose v2 CLI plugin. If Compose is missing, other Docker pages remain available. Buildx is optional; its availability is reported on the System page.

Inventory refreshes about every 15 seconds. Container statistics and host CPU/RAM metrics refresh more often, about every 2 seconds. Container and Compose log views initially request the latest 200 lines; container logs can change the tail size and follow new output.

If the Docker CLI is missing, the daemon is stopped, or the selected context cannot connect, Docker-backed pages show an explanation and the underlying error. Compose and Buildx availability are checked independently, so a missing optional plugin does not disable unrelated Docker pages.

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

- `↑/↓` switch between pages; `Home` selects Containers
- `j/k` move through lists and detail sections
- `w/s` scroll logs, inspect output, history, or exec output
- `q` quit when a text prompt is not active; `Ctrl+C` quits at any time
- `esc` closes a panel or cancels an action. On a page, it also clears that page's search/filter state.

### Page shortcuts

| Page | Keys |
| --- | --- |
| Containers | `space` mark, `c` clear marks, `/` search, `f` state filter, `o` sort, `s` start, `x` stop, `X` stop marked, `r` restart, `e` exec, `l` logs, `i` details, `d` remove, `D` remove marked |
| Images | `space` mark, `c` clear marks, `/` search, `i` inspect, `h` history, `t` tag, `d` remove, `D` remove marked, `p` prune dangling, `u` prune unused |
| Volumes | `space` mark, `c` clear marks, `/` search, `f` scope filter, `o` sort, `i` inspect, `d` delete, `D` delete marked |
| Networks | `/` search, `f` type filter, `o` sort, `n` create, `i` inspect, `d` remove, `c` connect a container, `x` disconnect a container |
| Compose | `/` search, `f` status filter, `o` sort, `i` project details, `u` start, `d` bring down, `r` restart, `p` pull, `l` logs |
| System | `j/k` select a cleanup task, `p` or `enter` request it |

Search filters as you type; press `enter` to finish editing or `esc` to clear and exit. Image tag and network create/connect/disconnect prompts accept typed text; press `enter` to submit or `esc` to cancel. Container exec opens a command editor; `enter` runs the command, and `esc` cancels editing. In container logs, `/` searches log lines, `f` toggles follow, `t` cycles through tail sizes (200, 500, 1,000, 2,000, and 5,000), `T` toggles timestamps, and `l` reloads. Compose logs use the latest 200 lines and `l` reloads them.

System networks are inspect-only; DockUI does not offer remove, connect, or disconnect actions for them.

Inspect and detail panels use `j/k` to select a section, `enter` or `space` to expand/collapse it, `w/s` to scroll, and `i` to reload. Image history uses `w/s` to scroll and `h` to reload.

The footer shows shortcuts for the current page or prompt. During an active confirmation, press `y` to proceed or `esc` to cancel.

### Destructive actions

Remove, delete, prune, cleanup, and Compose down actions require an explicit confirmation. The confirmation view names the target and summarizes the expected impact; `y` proceeds and `esc` cancels. Bulk actions apply to marked resources, and the marked targets are listed before confirmation.

- Removing containers force-removes them but keeps attached volumes.
- Deleting volumes permanently deletes their stored data; Docker refuses removal while a volume is in use.
- Pruning dangling images deletes untagged images. Pruning unused images removes images not used by containers, which may need to be pulled or rebuilt later.
- Bringing a Compose project down removes its containers and networks; Compose does not remove volumes by default.
- System cleanup can remove stopped containers, unused volumes, unused user-defined networks, or dangling build cache. Removing unused volumes permanently deletes their stored data. Review the selected target and impact before confirming.

Bulk operations can partially succeed. DockUI reports the successes and failed targets in the action status.

### Troubleshooting

- **Docker CLI not found:** Install Docker Desktop or the Docker CLI, ensure `docker` is on `PATH`, and restart DockUI.
- **Cannot connect to the daemon:** Start Docker Desktop or the daemon. Check the active context with `docker context show`, and select a context that can reach the intended engine.
- **Permission denied:** Confirm that the account running DockUI has permission to access the selected Docker daemon and its credentials.
- **Compose unavailable:** Install or enable the Docker Compose v2 CLI plugin. Verify it with `docker compose version`. Containers, images, volumes, networks, and System remain usable without Compose when Docker itself is connected.
- **Buildx unavailable:** Install or enable the Docker Buildx plugin if you need Buildx-specific tooling. Buildx is optional for the other pages.
- **A resource list is empty:** Check the selected Docker context and clear the page's search or filter with `esc`.
- **An action fails:** Read the page footer for the command context and error details. Bulk actions may succeed for some targets and fail for others; review the reported target list.

## Project Status

DockUI is usable now, but the project is still early. Its interface and workflows may change as the project is completed. Docker Engine version compatibility has not yet been formally tested or published.

## License

DockUI is released under the [MIT License](LICENSE).
