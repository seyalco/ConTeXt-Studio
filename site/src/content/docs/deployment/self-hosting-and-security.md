---
title: Self-Hosting, Security & Licensing
description: Run ConTeXt Studio for a team over LAN or VPS with multi-user roles, HTTPS reverse proxies, sandboxed compilation, and clear licensing.
---

## Local vs. Network Hosting

By default, `context-studio` listens exclusively on **`127.0.0.1:3321`** as a frictionless single-user local studio with no sign-in required.

To serve a team over LAN or a VPS, bind a network interface and declare your public hostname:

```bash
CONTEXT_STUDIO_BIND=0.0.0.0 \
CONTEXT_STUDIO_HOST=studio.example.com \
CONTEXT_STUDIO_TLS=1 \
context-studio serve
```

### Security Guarantees

- **Mandatory authentication on network binds:** Any non-loopback bind refuses to start without authentication enabled. The first browser visit opens a one-time **Administrator Account Setup** screen.
- **Multi-user roles & Team Drawer:** Open **Team & Access** in the top bar as an administrator to create accounts, assign roles, enable/disable users, rotate passwords, and inspect the security audit log:
  - **`admin`**: Full project, compiler, and team user administration.
  - **`member`**: Read, write, manage assets, and compile PDFs.
  - **`viewer`**: Read-only access to manuscripts and compiled outputs (cannot mutate workspaces or trigger builds).
- **Credentials never leak into project backups:** Accounts live in `.context-studio-auth.json` (`0600`, argon2id password digests) and `.context-studio-audit.log` at the projects root — never inside `workspace.json`.
- **DNS rebinding & CSRF protection:** `Host` and `Origin` are strictly validated against an allow-list built at startup. Sessions use `httpOnly`, `SameSite=Lax`, and `Secure` (with `CONTEXT_STUDIO_TLS=1`) cookies plus per-account and per-IP login rate limiting.
- **Concurrent editing recovery:** Two tabs or teammates editing the same project never overwrite each other silently. A revision mismatch (`HTTP 409`) opens a **Conflict Recovery Modal** to save local edits as a recovered copy, copy a JSON snapshot, or reload the latest revision.

### Reverse Proxy Example (Caddy)

Place Caddy or Nginx in front of ConTeXt Studio for automatic TLS:

```txt
studio.example.com {
    reverse_proxy 127.0.0.1:3321
}
```

---

## Compilation Sandbox Model

ConTeXt documents are executable TeX/Lua/MetaPost code. ConTeXt Studio **never executes author TeX unsandboxed on a host**:

1. **`host-bwrap` (Local Linux default):** Runs ConTeXt LMTX inside `bwrap --unshare-all --cap-drop ALL` with read-only system and LMTX mounts, zero network access, bounded `tmpfs`, and `prlimit` CPU/memory/file caps.
2. **`direct-lmtx` (Inside OCI Containers):** Detected automatically when running inside Docker/Podman (`/.dockerenv` or `CONTEXT_STUDIO_RUNNER=direct`), relying on the container's own cgroups, dropped capabilities, and read-only/resource boundaries.
3. **`podman-image` (Optional):** Set `CONTEXT_STUDIO_IMAGE` to run each job inside a trusted local rootless Podman image (`--pull=never --network=none --read-only`).

---

## Licensing Policy

- **ConTeXt Studio** is licensed under the **[Apache License 2.0](https://github.com/seyalco/ConTeXt-Studio/blob/main/LICENSE)**. You may self-host it, customize it, and offer commercial publishing services around it.
- **ConTeXt LMTX / LuaMetaTeX** is separate **GPLv3** software by Pragma ADE. It is treated strictly as an external runtime prerequisite invoked across a process/filesystem boundary — never linked into or embedded inside ConTeXt Studio's Go binary. Default release binaries and the default container image contain zero GPL code.
