# 003 — Compilation: never raw TeX on the host, and three configurable runners

- **Status:** Accepted
- **Decision date:** 2026-12-05
- **Source:** AGENTS.md ("never run author TeX directly on the host"), README section "Compile a PDF"

## Decision

1. Compilation is executed **only** from `internal/build`; the HTTP/CLI/MCP layers never run a command directly.
2. **There is never an unsandboxed fallback:** if no sandbox is available the result is an error, not a free run.
3. The runner has three configurable modes and none of them are removed:
   - **`host-bwrap`** — local Linux install: LMTX inside Bubblewrap with read-only mounts, no network, resource limits (current behaviour).
   - **`direct-lmtx`** — when the program itself runs inside a container: **the container is the sandbox** (network cut, cgroup limits, read-only mounts) and no extra bwrap layer is needed.
   - **`podman-image`** — a trusted local image via `CONTEXT_STUDIO_IMAGE`; it is never pulled automatically.
4. Modes are detected automatically (`/.dockerenv` or an explicit environment variable) plus explicit configuration in Build lab.

## Why

1. **Author code is executable dependency.** ConTeXt is a full language with file access and (through macros) the ability to step outside its frame; running untrusted documents without a sandbox is a direct security risk.
2. **bwrap does not work inside a container.** Running podman/bwrap nested requires `--privileged` and namespace nesting, which is both fragile and a security regression. The right answer is that **the outer sandbox (the container) replaces the inner one**, rather than stacking two on top of each other.
3. **One model across platforms.** With these three runners, a local Linux user, a container user (macOS/Windows) and a server all execute the same code, and their security path is arguable and testable.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| Running `context` directly on the host (no bwrap) | Violates AGENTS.md; direct security risk |
| Nested podman inside the app container | Requires privileged mode, fragile, no security justification |
| Compiling TeX in the browser (WASM) | Not feasible/suitable for LMTX |
| Running compilation inside the HTTP process | A compiler crash takes down the whole service; cancellation and resource caps become hard |

## Consequences

- **Licensing:** ConTeXt/LMTX is GPLv3 and stays an **external runtime prerequisite** — never linked, never embedded; the default image ships without the compiler, and it comes via `CONTEXT_STUDIO_CONTEXT_ROOT` or a separate image. Full policy, including the optional aggregate bundle, in [009-licensing.md](009-licensing.md).
- Tests must keep **two levels distinct:** the fake runner (fast, unit) versus the real engine (slow, e2e/local run). Neither may be reported as the other.
- Any change to the build path must show the sandbox still holds: no network, resource caps, read-only mounts.
