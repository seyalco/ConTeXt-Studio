# ConTeXt Studio contributor guidance

The product separates author content from template design. Keep business operations in `internal/app`, with HTTP (`internal/server`), CLI (`internal/cli`), and MCP (`internal/mcp`) adapters calling the same operations. Keep host compilation out of the adapter layers and never run author TeX unsandboxed on the host.

Identity lives in `internal/auth` and is wired through `server.WithAuth`. Business handlers must not read cookies or know about sessions: resolve the caller with `currentUser(r)` and enforce roles with `requireAdmin`. Viewers are strictly read-only. Never store credentials in `workspace.json`, never put a token in a URL or a log line, and never weaken the rule that a non-loopback bind requires sign-in.

For Persian, mixed-direction text, fonts, emoji, media, reference resources or portable exports, read `skills/fa/SKILL.md` and the linked AdvancedKit workflow before changing setup. Add tested, reusable discoveries to those guides; do not silently depend on a developer's system fonts or local paths.

Run relevant checks for a change:

```sh
npm --prefix web run build
npm --prefix site run build
go test -race ./...
go vet ./...
CHROMIUM_PATH=/usr/bin/chromium-browser npm --prefix web run test:e2e
```

`web/tests/auth.spec.ts` runs against a second server instance started with `CONTEXT_STUDIO_AUTH=1`, so sign-in is covered end to end; the first instance stays on the default no-login path.

Use the exact generated source for real-engine checks and render the resulting PDF. Distinguish passing tests with a fake runner from actual local Bubblewrap + LMTX verification (`CONTEXT_STUDIO_TEST_ROOT=/path/to/context go test ./internal/build -run TestRealBubblewrapWhenConfigured -v`).

The default local address is `http://127.0.0.1:3321`.

For external project migrations, read `skills/SKILL.md` and `docs/project-format.md`. Template stages belong exclusively to Template Studio. Writing uses independent language entries and ordered pages.

Before changing architecture, product shape, the data model, the compilation path, distribution, auth, or any interface (web/CLI/MCP), read `docs/foundation/`. It records why the product is built this way and which alternatives were rejected. If a change conflicts with a decision there, say so explicitly and get it updated in the same change rather than bypassing it silently.
