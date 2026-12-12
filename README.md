<p align="center">
  <img src="packaging/icons/context-studio-256.png" alt="ConTeXt Studio logo" width="112" height="112" />
</p>

# ConTeXt Studio

[![CI](https://github.com/seyalco/ConTeXt-Studio/actions/workflows/ci.yml/badge.svg)](https://github.com/seyalco/ConTeXt-Studio/actions/workflows/ci.yml)
[![Docs](https://github.com/seyalco/ConTeXt-Studio/actions/workflows/pages.yml/badge.svg)](https://seyalco.github.io/ConTeXt-Studio/)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

**ConTeXt Studio** is a turnkey publishing studio, template designer, CLI, and MCP server for deterministic **ConTeXt LMTX** typesetting — built as a single **Go** executable with an embedded **React + ProseMirror + CodeMirror 6** web interface (no Node.js runtime required).

📚 **Documentation Website:** **[seyalco.github.io/ConTeXt-Studio](https://seyalco.github.io/ConTeXt-Studio/)**

---

## Why ConTeXt Studio?

- **Ready from the first second:** Opens directly into a pre-loaded **Editorial Field Guide** showcase — structured chapters, nested sections, editable callout cards, equations, MetaPost vector diagrams, an organized figure asset, footnote citations, Warm/Slate/Annotated compile tags, and an **immediate pre-compiled PDF preview** right beside the editor.
- **Content & design stay cleanly separated:** Authors write in ProseMirror (`section/<lang>/`) using only the components exposed by the template. Designers shape layouts, fonts, output profiles, covers, and conditional tag overrides in **Template Studio** (`setups/`).
- **Zero-bloat binary assets with `git alp` & S3 Sync:** Built-in **[Asset Ledger Protocol (`git alp`)](https://seyalco.github.io/Asset-Ledger-Protocol/)** integration under **Assets → S3 Sync & git alp** — set your template's S3 sync address, upload or remove images/fonts graphically into `sources/`, copy exact relative paths or ready-to-paste ConTeXt import snippets in one click, verify `SHA-256` ledgers in `design-log/`, and export lightweight Git-ready ZIPs without inflating Git history.
- **AdvancedKit component-local project format:** Exports portable ZIP archives (`setups/`, `section/`, `sources/`, `targets/`) that compile from any terminal with `context main.tex`.
- **Multilingual & Persian RTL first-class:** Independent per-language page trees, shared `LTR.tex` / `RTL.tex` direction setups, and a built-in **Bilingual EN + Persian RTL** starter plus AdvancedKit variable-font + color-emoji preset.
- **Sandboxed compilation with live streaming:** Runs ConTeXt LMTX inside network-free **Bubblewrap** (`host-bwrap`), container-isolated **`direct-lmtx`**, or **rootless Podman** (`podman-image`), with live log streaming, one-click cancellation, and clickable `file:line` error navigation.
- **Multi-user & team ready:** Loopback-only with zero login locally; mandatory multi-user sign-in (`admin` / `member` / `viewer`), Team & Access admin drawer, 409 Conflict Recovery modal, and audit logs whenever bound to a network interface.
- **CLI (`--json`) & Stdio MCP Server:** Automate builds in CI or connect AI coding agents via `context-studio mcp` with `propose -> diff -> apply` revision-checked safety and zero raw shell exposure.

---

## Quick Start (Zero-Script, Transparent Install)

> No opaque `curl | bash` scripts and no forced downloader. Install ConTeXt Studio just like a native `.deb` / `.rpm` app (or portable binary), open it immediately to explore the pre-compiled Showcase, and provide `context` however you trust — via your OS package manager, TeX Live, Nix, standalone LMTX on `PATH`, a custom folder, or the optional built-in downloader inside **Setup & Uninstall**.

### Option 1: Native Linux Packages (Recommended — `.deb` / `.rpm`)

Download the latest package from **[GitHub Releases](https://github.com/seyalco/ConTeXt-Studio/releases/latest)** (with SHA-256 `checksums.txt`):

- **Ubuntu / Debian / Mint (`.deb`):** Double-click in Software Center, or run:
  ```bash
  sudo apt install ./context-studio_*_linux_amd64.deb
  ```
- **Fedora / RHEL / openSUSE (`.rpm`):** Double-click in GNOME Software / Discover, or run:
  ```bash
  sudo dnf install ./context-studio-*.x86_64.rpm
  ```

Both packages automatically declare `bubblewrap` and `util-linux` as OS dependencies, add **ConTeXt Studio** to your Applications menu (including right-click *Setup & Manage Installation* and *Uninstall ConTeXt Studio* actions), and uninstall cleanly with one click.

### Option 2: Portable Binary + Built-In Graphical Installer & Uninstaller

Download `context-studio-v*-linux-amd64.tar.gz` from **[GitHub Releases](https://github.com/seyalco/ConTeXt-Studio/releases/latest)**, extract it, and either:

- **Launch directly:** `./context-studio --open` (opens `http://127.0.0.1:3321` straight into the Showcase; open **Setup & Uninstall** from the sidebar anytime to install the desktop shortcut, download ConTeXt LMTX step-by-step, or uninstall everything cleanly).
- **Or open the Step-by-Step Graphical Installer Window:**
  ```bash
  ./context-studio installer
  ```
  Shows every exact local path and upstream URL before writing any file, streams live installation progress, and provides a full selective **Uninstall** tab in the exact same window.

### Option 3: macOS, Windows & Servers (Docker / Podman Compose)

Download [`compose.yaml`](compose.yaml) and start the container stack:

```bash
docker compose up -d
```

Open **`http://127.0.0.1:3321`**, create your administrator account, and open **Setup & Uninstall** (or **Build**) to install ConTeXt LMTX step-by-step into your persistent volume.

### Build from Source

Requirements: **Go 1.24+**, **Node.js 26+** (build-time only).

```bash
make build
./bin/context-studio installer   # Opens the transparent graphical installer & uninstaller
# or launch directly:
./bin/context-studio --open      # Opens http://127.0.0.1:3321
```

---

## CLI & MCP Automation

```bash
context-studio doctor --json
context-studio projects list --json
context-studio pages list --project main --json
echo "Updated paragraph." | context-studio pages edit --page body --stdin --apply --json
context-studio tags set --category theme --tag warm --apply --json
context-studio build --project main --output print -o book.pdf --json
context-studio export --project main -o project.zip --json
```

Connect an MCP client (Claude Desktop, Cursor, Antigravity) over stdio:

```json
{
  "mcpServers": {
    "context-studio": {
      "command": "context-studio",
      "args": ["mcp", "--allow-write"]
    }
  }
}
```

---

## Configuration

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `CONTEXT_STUDIO_PORT` | `3321` | Local HTTP port |
| `CONTEXT_STUDIO_PROJECTS` | `~/Documents/ConTeXt-Studio` | Independent projects root (also `--projects-dir`) |
| `CONTEXT_STUDIO_CONTEXT_ROOT` | auto-detected | Standalone ConTeXt LMTX folder |
| `CONTEXT_STUDIO_RUNNER` | auto | `bwrap` (Linux sandbox) or `direct` (inside container) |
| `CONTEXT_STUDIO_IMAGE` | unset | Optional trusted local Podman image |
| `CONTEXT_STUDIO_BIND` | `127.0.0.1` | Bind address; non-loopback enforces mandatory sign-in |
| `CONTEXT_STUDIO_AUTH` | unset | Set `1` to enforce sign-in even on loopback |
| `CONTEXT_STUDIO_HOST` | unset | Allowed public `host:port` for DNS-rebinding guard |
| `CONTEXT_STUDIO_TLS` | unset | Set `1` behind HTTPS reverse proxy (`Secure` cookies) |

*(Legacy `CONTEXT_LAB_*` environment variables and `~/Documents/ConTeXt-Lab` folders remain supported automatically.)*

---

## Verification & Checks

```bash
npm --prefix web ci
npm --prefix web run build
npm --prefix site ci && npm --prefix site run build
gofmt -l cmd internal web/assets.go
go vet ./...
go test -race ./...
CHROMIUM_PATH=/usr/bin/chromium-browser npm --prefix web run test:e2e
```

Opt-in real ConTeXt LMTX + Bubblewrap end-to-end compile check:

```bash
CONTEXT_STUDIO_TEST_ROOT=/path/to/context go test ./internal/build -run TestRealBubblewrapWhenConfigured -v
```

---

## Architecture & Foundation Decisions

- **[Documentation Site](https://seyalco.github.io/ConTeXt-Studio/)** (`site/`) — Astro Starlight user & deployment guide
- **[docs/foundation/](docs/foundation/README.md)** — Architecture Decision Records (`001`–`009`)
- **[docs/architecture.md](docs/architecture.md)** & **[docs/project-format.md](docs/project-format.md)** — Module map and AdvancedKit export contract
- **[skills/](skills/SKILL.md)** — Repository-local guides for external migrations and Persian/RTL typesetting

---

## License

**ConTeXt Studio** is licensed under the **[Apache License 2.0](LICENSE)**.

**ConTeXt / LMTX** is separate software under **GPLv3** and is treated strictly as an external runtime prerequisite — never linked or embedded into ConTeXt Studio's binaries. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [docs/foundation/009-licensing.md](docs/foundation/009-licensing.md).
