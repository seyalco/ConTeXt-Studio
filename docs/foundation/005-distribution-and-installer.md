# 005 — Distribution: single binary + OCI image + built-in Setup wizard

- **Status:** Accepted
- **Decision date:** 2026-12-05
- **Source:** README "Build and run", workstreams M and O in the improvement prompt

## Decision

1. **The primary distribution form is a single binary** with the embedded UI (no Node at runtime) — for local Linux and servers.
2. **For Windows and macOS, distribution happens through docker/podman:** a multi-arch OCI image on GHCR + a sample `compose.yaml` + data in named volumes. Neither a separate GUI installer nor a signed native binary per OS.
3. **The user never types long docker commands or flags.** A `context-studio setup` (interactive wizard inside the same binary) + a short bootstrap with a stable URL (`install.sh` / `install.ps1`) + a First-run page in the web UI. The user's command surface is **one short line**, not parameters.
4. **`setup` is a TUI, not a GUI.** After installation, rich configuration (user/password, compiler, projects folder, backups) happens in the **web first-run wizard**.

## Why

1. **The target is a server without a GUI.** Any graphical installer we build cannot run on that same server — TUI and web are the two interfaces that actually exist everywhere (the web is also present on a desktop).
2. **Human error is exactly what must be removed.** A `docker run` with nine flags means: wrong image version, wrong UID on Linux, port already taken, misplaced volume, and dozens of broken reports. The wizard must **detect** these, not have the user type them.
3. **The container is the distribution mechanism all three OSes accept** (Docker Desktop / Podman Desktop) and it also preserves the build security model (see 003).
4. **The wizard must be idempotent:** running it again = correcting configuration, not destroying data. A repairable install is a safe install.
5. **`--gui` is not needed because the web is the GUI.** An extra flag would mean a second interface.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| A separate GUI installer (Win/macOS) | Useless on a headless server; code signing and three-platform maintenance |
| Forcing the user to type docker/podman manually | Human error, heavy support, bad first experience |
| An installer that also installs Docker itself | Touching the user's system, licensing and permission risks |
| Signed native binaries per OS | Hides the Linux compiler model (003) on Windows/macOS, and mobile still needs the server |

## Consequences

- Requires **data in named volumes** (not default bind mounts on macOS/Windows), correct UID mapping, a healthcheck, and a `docs/deployment.md` with per-OS commands.
- The **upgrade flow** must be defined so projects are never lost (backup before upgrade).
- Per 003, the **default image ships without LMTX**; the compiler image is an optional tag with licensing notes.
- If a desktop shell ever arrives, it must **wrap this same binary** — no second interface is built.
