# 006 — Access security: accounts and roles, local without login, network with auth

- **Status:** Accepted (scope updated 2026-12-05: **multi-user**)
- **Decision date:** 2026-12-05
- **Source:** README "Compile a PDF" (the port-forwarding prohibition), owner decision of 2026-12 (multi-user), workstream G in the improvement prompt

## Decision

1. **Default: loopback only** (`127.0.0.1`), no login — today's behaviour, kept for a single local user.
2. **Any non-loopback bind requires auth:** if `CONTEXT_STUDIO_BIND` is a network address and auth is not enabled, the service **does not start** and reports a clear error.
3. **The product is multi-user.** Accounts live in a dedicated store at the data root (never in `workspace.json`), with **argon2id/bcrypt** hashes and these roles:
   - **`admin`** — created during `setup`/first run; manages users and roles, system settings, compiler config, backups, and has access to every project.
   - **`member`** — works in the projects they are granted (initially: all projects, the trusted-team default); reads, writes and builds within their permissions.
   - **`viewer`** — read-only: sees content and outputs, cannot modify or build. *(Optional but defined now so the schema does not have to change later.)*
4. Sessions: cookie `httpOnly` + `SameSite` + `Secure` (under TLS), per-device sessions listed and revocable, "log out of all devices", **CSRF** protection on every mutating request, **rate limiting** on login, and an **audit log** per user for sensitive events (login, user management, AI tool calls).
5. **TLS** preferably via a reverse proxy (Caddy/Nginx); credentials/tokens are never stored in a query string, logs or `workspace.json`.
6. **Concurrency:** two people editing one project is normal. The existing revision-checked save stays the single write path; a conflict is an **explicit message naming the other state**, never a silent merge — and the UI must offer a clear recovery (copy work, reload, re-apply).

## Why

1. **No GUI means opening up to the network.** Installing on a server is exactly about remote access; an unauthenticated bind on `0.0.0.0` exposes the projects *and* the ability to execute builds of untrusted documents on the owner's machine — i.e. a full compromise.
2. **The current README prohibition is a limitation, not a solution.** The owner wants server + login + mobile; we must replace the prohibition with a secure model rather than encourage bypassing security.
3. **Multi-user is a product requirement.** A publishing lab is used by a team (editor, designer, writer); roles decide who may change templates versus only write content, and every action must be attributable to a person.
4. **Mandatory login in network mode is the only way to prevent an insecure install.** Instead of hoping the user read the README, the program itself refuses to start.
5. **Multiple devices per account is the everyday case:** desktop, laptop and phone — one identity, several simultaneous sessions.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| Keeping "no login" with "local only" advice | Does not deliver the product goal (mobile/server access) |
| A single shared password for everyone | No attribution, no audit, no way to remove one person's access |
| Token in URL / query string | Leaks into logs, browser history and the Referer header |
| Host/Origin validation alone (current state) | Not enough against DNS rebinding or external access |
| Storing users inside `workspace.json` | Mixes identity with document state; breaks per-project independence and backups |
| Complex built-in TLS instead of a reverse proxy | Certificate and renewal complexity with no benefit in most deployments |

## Consequences

- Auth and the container workstream **must ship together**: opening a network bind without auth is forbidden.
- **Project-level ACLs** start as "all members share all projects"; a per-project membership field is reserved in the schema so it can be added without migration pain.
- Every new surface (remote CLI, HTTP MCP) is **subject to the same auth and scopes**; AI tokens are **per user** and inherit that user's role — a member's token can never exceed a member's rights.
- Concurrent-editing conflicts become a first-class UI flow (message + recovery), not just a 409.
- Tests must cover: rejecting requests without a session, session expiry, rate-limit failure, role enforcement (viewer cannot write), audit entries, and rejecting a write tool without scope.
