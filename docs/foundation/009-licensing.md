# 009 — Licensing: permissive for our code, GPLv3 for ConTeXt kept at arm's length

- **Status:** Accepted and applied (the `LICENSE` file was added on 2026-12-05)
- **Decision date:** 2026-12-05
- **Source:** Owner decision of 2026-12 (permissive licensing, commercial hosting allowed)

## Decision

1. **ConTeXt Studio's own code is Apache-2.0**, recorded in the `LICENSE` file at the repository root. Anyone may host it on their own server, earn money from it, add services, and sell them. MIT was the simpler alternative and was not chosen: Apache-2.0 also carries an express patent grant, which matters for a project others build businesses on.
2. **LMTX/ConTeXt is GPLv3 and is an external runtime prerequisite**, exactly like Podman or Bubblewrap: never linked, never embedded, never modified, never redistributed as ours. It is invoked as a **separate process** and only files (PDF, log, source) cross the boundary.
3. **Default artifacts contain zero GPL code:** the single binary and the default OCI image ship without the compiler; the compiler comes from `CONTEXT_STUDIO_CONTEXT_ROOT`, the user's own LMTX install, or a separate image.
4. **An optional convenience bundle** (e.g. `:compiler`) may contain both — as an *aggregate of independent programs* — and must carry: the GPLv3 text, an LMTX source pointer, and an explicit notice that **the LMTX portion is GPLv3 while the rest is under this project's license** (recorded in `THIRD_PARTY_NOTICES.md`).
5. **Never:** link (cgo/static) or embed the engine in the Go binary; fork LMTX and ship the fork under our license; or relicense the whole product as GPLv3.

## Why

1. **A process boundary is a legal boundary.** Two programs that run separately and communicate through files/sockets are independent works ("aggregate"). Linking them — statically, dynamically, or via cgo — would make our program a derivative work and force the whole product to GPLv3, which directly contradicts the goal of permissive commercial hosting.
2. **GPLv3 has no network-use clause** (that is AGPL's addition). Serving ConTeXt over a network therefore creates no source-disclosure obligation for our code at all.
3. **GPL obligations only arise when distributing GPL code**, and then only for that code. Our default artifacts distribute none. When a bundle does distribute LMTX, only LMTX's own terms must be passed along — its license text and source pointer — which upstream already satisfies.
4. **This matches the existing architecture.** `internal/build` already executes `context` inside a sandbox and reads back files; nothing links. The license decision requires *preserving* the current design, not changing it.
5. **The engine is a prerequisite, not a component** — exactly how Podman/bwrap are treated today. This is the cleanest method: zero license interaction in every artifact we distribute by default.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| Shipping LMTX inside the default image as part of our product | Distributes GPL code by default; adds compliance burden to every artifact for no benefit |
| Linking the engine (cgo / static / embedding) into the Go binary | Creates a derivative work → whole product becomes GPLv3 |
| Forking LMTX and shipping the fork under our license | GPLv3 forbids relicensing the fork |
| Relabelling the whole product GPLv3 "to be safe" | Kills the commercial-hosting goal and serves no one — GPL is not triggered by mere aggregation |
| "Mix them and just declare it GPL" without a process boundary | The declaration would have to be true — i.e. we would have given our code away under GPL |
| Making this project AGPL | Unnecessary; we deliberately want permissive terms for ourselves |

## Consequences

- `THIRD_PARTY_NOTICES.md` must list LMTX/ConTeXt with GPLv3 and its source pointer whenever any bundle ships it; the `:compiler` image README states the dual notice.
- Documentation states the split plainly: **ConTeXt Studio = Apache-2.0; ConTeXt/LMTX = GPLv3, external prerequisite.**
- A CI guard should fail if GPL-licensed sources are copied into this repository (a simple header/path check).
- **A one-time legal review before commercial release is recommended.** This document is engineering guidance, not legal advice.
