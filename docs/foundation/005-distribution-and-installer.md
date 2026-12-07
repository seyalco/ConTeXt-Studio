# 005 — Distribution: native .deb/.rpm packages + built-in transparent graphical Installer & Uninstaller + OCI Compose

- **Status:** Accepted (updated 2026-12-07 — replaced `curl | bash` bootstrap with native packages and built-in step-by-step graphical installer/uninstaller)
- **Decision date:** 2026-12-07
- **Source:** Owner decision rejecting opaque `curl | bash` scripts in favor of verifiable native `.deb`/`.rpm` packages and a transparent, step-by-step graphical installer & uninstaller built directly into `context-studio`.

## Decision

1. **Primary Linux distribution is native OS packages (`.deb` and `.rpm`) plus checksum-verified standalone binaries** on GitHub Releases:
   - `.deb` (Ubuntu/Debian/Mint) and `.rpm` (Fedora/RHEL/openSUSE) install via double-click in the OS Software Center (or `apt` / `dnf`), automatically pull `bubblewrap` and `util-linux` as native OS dependencies, register the Applications menu icon (with right-click *Setup & Manage Installation* and *Uninstall ConTeXt Studio* actions), and uninstall in one click.
   - Portable `.tar.gz` binaries work without root privileges and include the exact same built-in graphical installer (`./context-studio installer`).
2. **Never ask users to run `curl | bash`:** Remote shell-script pipes are opaque and erode user trust. Every artifact is distributed as an auditable release package with SHA-256 `checksums.txt`.
3. **Zero-friction launch + in-app step-by-step Setup & Complete Uninstall wizard:**
   - Installing and opening `ConTeXt Studio` lands straight into the pre-loaded **Editorial Field Guide** showcase with its pre-compiled PDF preview immediately visible — no setup wall blocks exploration.
   - Whenever the user wants to configure prerequisites, install/repair the user desktop launcher, or cleanly uninstall selected/all components, they open **Setup & Uninstall** right from the app menu (or run `context-studio installer`).
   - **Never force a single installation method:** If the user prefers to install prerequisites manually (distro packages, TeX Live, Nix, custom `PATH`, or standalone LMTX), ConTeXt Studio simply inspects whether `context`, `mtxrun`, `bwrap`, and `prlimit` are reachable from the terminal `PATH` (showing exact resolved paths and a **Re-check commands** button) and runs them inside the Bubblewrap sandbox — without requiring its built-in downloader or a rigid folder layout.
   - Like a Linux distribution installer, the wizard walks step by step (`Welcome & System Check` → `Choose Components & Paths` → `Review Exact Plan` showing every local path and any optional download URL before writing a single byte → `Applying Setup` → `Complete` receipt), and offers an equally transparent **Uninstall** tab with selective checkboxes (keeping user projects safe by default).
4. **For macOS, Windows, and servers:** Distribution happens via Docker / Podman Compose (`Containerfile` + `compose.yaml`) with named volumes and the same in-app Setup wizard; headless servers also retain `context-studio setup` (TUI/CLI).

## Why

1. **Trust & transparency:** Users trust a `.deb`/`.rpm` package or a step-by-step graphical wizard that shows every file path and download URL before touching disk; they rightly distrust piping an opaque URL straight into `bash`.
2. **Lowest friction:** Installing the app itself feels as familiar as installing an `.exe` or `.deb`. Exploring the pre-compiled Showcase works instantly, and adding the ConTeXt LMTX compiler happens inside the app at the user's pace.
3. **Clean, confident uninstallation:** Users hesitate to try software they cannot cleanly remove. Showing exact paths and an itemized removal receipt in the same window removes that fear completely.
4. **Still one interface:** The graphical installer/uninstaller is rendered by the same embedded web UI inside the single Go binary (opened in an app-mode window via `context-studio installer` or from the Studio sidebar), so there is zero second GUI codebase to maintain.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| `curl ... \| bash` remote installer script | Low user trust, opaque side effects, hard to audit or cleanly uninstall |
| Forcing mandatory heavy TeX installation before opening the app | High first-run friction; blocks exploring the Showcase |
| A separate desktop GUI toolkit just for the installer | Second UI stack to maintain; useless on remote/container deployments |

## Consequences

- `.github/workflows/release.yml` produces `.deb` (`amd64`/`arm64`), `.rpm` (`x86_64`/`aarch64`), portable `.tar.gz`, and `checksums.txt` via `packaging/nfpm.yaml`.
- `packaging/embed.go` embeds the `.desktop` entry and all hicolor icons into the Go binary so `internal/install` can install and uninstall cleanly without external scripts.
- Per 009, `.deb`/`.rpm` and default binaries ship zero GPL code; ConTeXt LMTX (GPLv3) is downloaded transparently on explicit user approval inside the Setup wizard.
