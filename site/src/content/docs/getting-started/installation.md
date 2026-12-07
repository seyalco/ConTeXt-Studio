---
title: Installation & Setup
description: Install ConTeXt Studio on Linux, macOS, Windows, or a headless server with automatic ConTeXt LMTX provisioning.
---

**ConTeXt Studio** ships as a single self-contained Go executable with the production React/ProseMirror/CodeMirror interface embedded inside it — **no Node.js runtime is required**.

---

## Option 1: One-Line Turnkey Install (Linux)

On Linux (`x86_64` or `arm64`), run the installer script to install `context-studio`, register the desktop launcher icon, and automatically provision standalone ConTeXt LMTX into `~/.local/share/context-studio/lmtx`:

```bash
curl -fsSL https://raw.githubusercontent.com/seyalco/ConTeXt-Studio/main/scripts/install.sh | bash
```

Ensure the lightweight Linux sandbox prerequisites are installed by your OS package manager:

- **Fedora / RHEL:** `sudo dnf install bubblewrap util-linux`
- **Ubuntu / Debian:** `sudo apt install bubblewrap util-linux`
- **Arch Linux:** `sudo pacman -S bubblewrap util-linux`

Then launch the studio (from your desktop application menu or terminal):

```bash
~/.local/bin/context-studio --open
```

The studio opens at **`http://127.0.0.1:3321`** with the pre-compiled **Editorial Field Guide** showcase already loaded.

---

## Option 2: Interactive `setup` Wizard & In-App One-Click Installer

If you downloaded a release binary directly, run the built-in terminal wizard anytime:

```bash
context-studio setup
```

`setup` is idempotent:
1. Verifies your projects root (`~/Documents/ConTeXt-Studio` by default).
2. Checks `bwrap`, `prlimit`, `podman`, and any existing `CONTEXT_ROOT`.
3. Offers to download and configure the official standalone **ConTeXt LMTX** distribution from Pragma ADE automatically.
4. Runs an isolated PDF smoke test to confirm end-to-end compilation.

Prefer setting up from the browser? Start `context-studio --open`, switch to **Build** (`Outputs`), and click **Download & set up ConTeXt LMTX** to watch live installation progress right inside the UI.

---

## Option 3: Docker / Podman Compose (macOS, Windows & Servers)

On macOS, Windows (Docker Desktop / Podman Desktop), or any Linux server, start the official container stack:

```bash
curl -fsSLO https://raw.githubusercontent.com/seyalco/ConTeXt-Studio/main/compose.yaml
docker compose up -d
```

Open **`http://127.0.0.1:3321`**:
1. Because containers bind `0.0.0.0` inside the container network, the first visit prompts you to **create your administrator account**.
2. Open **Build** and click **Download & set up ConTeXt LMTX** (or run `docker compose exec studio context-studio setup --install-lmtx --yes`). Both your projects and the LMTX compiler persist across container upgrades in named volumes (`context-studio-projects` and `context-studio-lmtx`).

---

## Option 4: Build from Source

Requirements: **Go 1.24+** and **Node.js 26+** (build-time only).

```bash
git clone https://github.com/seyalco/ConTeXt-Studio.git
cd ConTeXt-Studio
make build
./bin/context-studio --open
```

To install the desktop application launcher and icons per-user (`~/.local/bin/context-studio` + `~/.local/share/applications/context-studio.desktop`):

```bash
make install-desktop
```

---

## Environment Variables

| Variable | Default | Purpose |
| --- | --- | --- |
| `CONTEXT_STUDIO_PORT` | `3321` | TCP port to listen on |
| `CONTEXT_STUDIO_PROJECTS` | `~/Documents/ConTeXt-Studio` | Root directory containing independent projects (also `--projects-dir`) |
| `CONTEXT_STUDIO_CONTEXT_ROOT` | auto-detected | Dedicated standalone ConTeXt LMTX directory |
| `CONTEXT_STUDIO_RUNNER` | auto (`bwrap` / `direct`) | Force `bwrap` (Linux Bubblewrap) or `direct` (inside an OCI container) |
| `CONTEXT_STUDIO_IMAGE` | unset | Optional trusted local Podman image with `context` on `PATH` |
| `CONTEXT_STUDIO_BIND` | `127.0.0.1` | Listen address; any non-loopback address enforces mandatory sign-in |
| `CONTEXT_STUDIO_AUTH` | unset | Set to `1` to require sign-in even on `127.0.0.1` |
| `CONTEXT_STUDIO_HOST` | unset | Public `host:port` added to the `Host`/`Origin` DNS-rebinding allow-list |
| `CONTEXT_STUDIO_TLS` | unset | Set to `1` behind an HTTPS reverse proxy to mark session cookies `Secure` |

*(Legacy `CONTEXT_LAB_*` environment variables and `~/Documents/ConTeXt-Lab` folders remain transparently supported when upgrading older installations.)*
