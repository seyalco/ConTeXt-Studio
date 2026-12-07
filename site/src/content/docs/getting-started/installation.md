---
title: Installation & Setup
description: Install ConTeXt Studio cleanly using native .deb/.rpm packages, the built-in step-by-step graphical installer & uninstaller, or Docker/Podman Compose — with zero curl|bash scripts.
---

**ConTeXt Studio** ships as native Linux packages (`.deb` and `.rpm`) and a single self-contained Go executable with the full React/ProseMirror/CodeMirror studio embedded inside — **no Node.js runtime and no opaque `curl | bash` scripts**.

---

## Option 1: Native Linux Packages (Recommended — `.deb` / `.rpm`)

Download the latest release package and verify its SHA-256 checksum from **[GitHub Releases](https://github.com/seyalco/ConTeXt-Studio/releases/latest)**:

- **Ubuntu / Debian / Mint / Pop!_OS (`.deb`):** Double-click the downloaded `.deb` file in your Software Center, or install from a terminal:
  ```bash
  sudo apt install ./context-studio_*_linux_amd64.deb
  ```
- **Fedora / RHEL / openSUSE (`.rpm`):** Double-click the downloaded `.rpm` file in GNOME Software / Discover, or install from a terminal:
  ```bash
  sudo dnf install ./context-studio-*.x86_64.rpm
  ```

Why native packages are the cleanest experience:
- Automatically install the Linux sandbox prerequisites (`bubblewrap` and `util-linux`) via your OS package manager.
- Add **ConTeXt Studio** to your Applications menu (complete with right-click **Setup & Manage Installation** and **Uninstall ConTeXt Studio** actions).
- Open straight into the pre-compiled **Editorial Field Guide** showcase with zero setup barrier.
- Uninstall cleanly in one click from your Software Center (or `sudo apt remove context-studio` / `sudo dnf remove context-studio`).

---

## Option 2: Portable Binary + Step-by-Step Graphical Installer & Uninstaller

Prefer a portable user-space install with zero `sudo`? Download `context-studio-v*-linux-amd64.tar.gz` (or `arm64`) from **[GitHub Releases](https://github.com/seyalco/ConTeXt-Studio/releases/latest)**, extract it, and run:

```bash
./context-studio installer
```

This opens a dedicated, transparent **Step-by-Step Setup & Maintenance Window** (inspired by Linux distribution installers):

1. **Welcome & System Check:** Inspects your OS, architecture, sandbox tools (`bwrap`, `prlimit`), existing desktop entry, and ConTeXt LMTX status.
2. **Choose Components & Paths:** Shows the exact target folders (`~/.local/bin/context-studio`, `~/.local/share/applications/context-studio.desktop`, `~/.local/share/context-studio/lmtx`, and `~/Documents/ConTeXt-Studio`).
3. **Review Exact Plan:** Displays every local file that will be created and the exact official Pragma ADE download URL (`https://lmtx.pragma-ade.com/install-lmtx/...`) **before a single byte is written**.
4. **Live Step-by-Step Progress:** Streams live installation output with a Cancel button.
5. **Complete & Launch:** Displays an itemized receipt of every installed path and opens ConTeXt Studio directly into the Showcase.

### Providing Prerequisites Manually (Any Method You Trust)

ConTeXt Studio **never forces** you to use its built-in downloader or a specific folder layout. If you prefer to install prerequisites manually in your terminal — via your Linux distribution packages (`sudo dnf install bubblewrap util-linux texlive-context` / `sudo apt install bubblewrap util-linux context`), TeX Live, Nix, or official standalone ConTeXt LMTX — ConTeXt Studio simply checks whether `context`, `bwrap`, and `prlimit` are reachable in your terminal `PATH` and runs them cleanly inside the isolated Bubblewrap sandbox.

Verify your terminal commands anytime from:
- **Setup & Uninstall → Welcome & System Check** (shows live resolved paths for `context`, `mtxrun`, `bwrap`, and `prlimit` with a **Re-check commands** button),
- **Build → Use from terminal (PATH)** / **Check again**, or
- `context-studio doctor` in your terminal.

You can also launch `./context-studio --open` immediately without running the installer first. Whenever you are ready to register the desktop launcher, point to a custom folder, or optionally download standalone ConTeXt LMTX, open **Setup & Uninstall** in the bottom-left sidebar of the Studio.

### Complete Graphical Uninstaller

From **Setup & Uninstall → Uninstall** inside the app — or by right-clicking the **ConTeXt Studio** icon in your Applications menu and selecting **Uninstall ConTeXt Studio** (or running `context-studio installer --uninstall`):

- Select exactly what to remove: local executable, Applications shortcut & 7 icons, managed ConTeXt LMTX directory (shows exact disk size), and optionally your projects folder (**unchecked by default with an explicit safety confirmation**).
- Review the exact paths before removal and receive an itemized receipt once removed.

---

## Option 3: Docker / Podman Compose (macOS, Windows & Servers)

Download [`compose.yaml`](https://github.com/seyalco/ConTeXt-Studio/blob/main/compose.yaml) from the repository and run:

```bash
docker compose up -d
```

Open **`http://127.0.0.1:3321`**:
1. On first visit, create your administrator account.
2. Open **Setup & Uninstall** (or **Build**) to install ConTeXt LMTX step-by-step into the persistent `context-studio-lmtx` named volume.

---

## Option 4: Build from Source

Requirements: **Go 1.24+** and **Node.js 26+** (build-time only).

```bash
git clone https://github.com/seyalco/ConTeXt-Studio.git
cd ConTeXt-Studio
make build
./bin/context-studio installer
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
