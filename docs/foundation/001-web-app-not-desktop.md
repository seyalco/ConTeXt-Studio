# 001 — The product is a web app, not a standalone desktop app

- **Status:** Accepted
- **Decision date:** 2026-12-05
- **Source:** Product vision (PROJECT_CONTEXT.txt) and the development decision of 2026-12

## Decision

ConTeXt Studio is a **web app** that runs on `localhost` by default and, **when the user wants it**, is reachable over a server (LAN/VPS) with remote login. A **separate desktop UI with its own interface code is never built.**

## Why

1. **It is what we set out to do:** install on a server without a GUI, open a URL, log in with a password, and see your projects from a phone or any other device. None of that is possible with a desktop app, and pursuing it that way would mean building a web server + web interface all over again — i.e. the same work with an extra layer.
2. **The compiler is Linux-only.** The build chain (Bubblewrap/podman, resource limits, no network) is a Linux sandbox. A real desktop app for Windows and macOS would mean writing a different, heavy sandbox model per OS — a project bigger than the entire UI. On the current model the compiler stays in one known Linux environment (host or container).
3. **The current problem is UI/UX, not the delivery medium.** The design system, navigation and mobile experience are written once and work everywhere. Moving to a desktop shell means spending weeks on IPC, packaging, code signing and updates while solving none of the UX problems.
4. **Web distribution is simpler.** One binary with the embedded UI and no Node at runtime; installing a server = one file + one unit file. A desktop app means three platforms × installers × code signing, and you still need a server for mobile.
5. **The UI is built once.** Every distribution form (local, server, a future desktop shell) shows the same web interface.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| Standalone desktop app (Tauri/Wails/Electron) with a separate UI | Double the work, no added value, the Windows/macOS compiler story is unsolved |
| Two interfaces: web + desktop | Every UX change maintained twice |
| Electron | Weight and size for no reason when the output is a browser |
| Dropping server/mobile in favour of desktop only | Directly against the owner's stated goal |

## Consequences

- **Auth and TLS become part of the product**, not a later add-on: anyone who binds to a network must log in (see 006).
- The interface must be **mobile-first and responsive** and must handle RTL from the base (see 007).
- Runtime dependencies are on **Linux or a Linux container** (see 003 and 005).
- **In the future**, if a desktop shell is needed, it must **wrap this same binary** (e.g. Tauri around the same executable), not write a new UI.
