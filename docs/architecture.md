# Architecture

## Decisions

**Go owns the application service and host process. TypeScript owns the browser. ConTeXt owns PDF rendering.** A single Go executable serves an embedded production interface. This keeps runtime deployment independent of Node.js while using browser-native editor libraries. No microservices or mandatory external database are introduced for this local preview.

| Module | Responsibility |
| --- | --- |
| `cmd/context-studio` | Configuration, listener and bind policy, shutdown |
| `internal/workspace` | Versioned document model, validation, ConTeXt export, filesystem persistence |
| `internal/app` | Shared operations: read/save workspace, export source, build a saved snapshot, retrieve PDF |
| `internal/auth` | Accounts, argon2id digests, sessions, role checks, rate limiting, audit log |
| `internal/media` | Bounded image/font uploads and immutable build-resource snapshots |
| `internal/build` | Compiler runner interface and isolated Podman process |
| `internal/server` | HTTP adapter, security headers, Host/Origin gate, auth middleware, static assets |
| `web/src` | React interface, ProseMirror writing, CodeMirror source editing, typed API |
| `web/assets.go` | Embedded production web assets |

Future MCP and AI adapters must call `internal/app` operations instead of maintaining their own filesystem mutation or build paths. Current MCP and AI functionality is not implemented.

## Content, templates and generated projects

`Book.entries` holds independent language-specific ordered pages. Each page stores a structured document tree, or preserved raw ConTeXt for migrated content. A page title and heading kind produce its own section file. There is no promise to round-trip arbitrary TeX through ProseMirror. Citations remain per-book records exported as footnotes.

A template owns its configurable stage order, language profiles, output profiles, named setup files, font/image attachments, cover/author defaults and reusable components. Stages are exclusively template-building navigation. Writing has language/page navigation and content-oriented tabs. Adding or hiding a stage never deletes design data.

Components have stable IDs, names, a kind (symbol/formula/MetaPost) and trusted source definitions. Writing inserts an ID node; generated setup defines the corresponding macro. Changes to definitions therefore apply to existing pages. Component properties, versioned schemas and arbitrary user-designed visual editors remain future work.

`internal/workspace/project.go` is the sole standard-project generator for builds, file inspection and ZIP exports. `setups/` contains shared design and local tag overrides, `sources/` contains resources, `section/<language>/` contains independent content, and `targets/<entry>--<output>.tex` contains selection wrappers only. Profile layout is stored once in `setups/<output>/output.tex`. Compile from the project root. All variants share definitions and resources; each root selects exactly one language and output. See [project format](project-format.md).

Cover previews have separate targets. Author cover preview uses the entry's content; template cover preview uses template defaults. Both omit page bodies, body references and body-only images. A preview draft in HTML is explicitly not the final PDF design.

## Persistence and concurrency

The local workspace uses a single versioned JSON file. Validation rejects duplicate/unsafe IDs, broken template references, invalid document shapes, unknown fields and unsupported schema versions. An optimistic revision prevents a stale tab overwriting a newer save. Writes use a temporary file, sync, and rename. This is a one-instance local persistence layer, not a distributed database or multi-user transaction system.

Schema v1 workspaces are normalized in memory into schema v2. The first save preserves the exact original bytes in a timestamped backup. Original setup stays together in `setups/components.tex` until a reviewed split; migration never guesses how arbitrary TeX should be divided.

PDFs are retained per book, language entry, output and target, and published only after success. A busy build is rejected instead of queuing unbounded HTTP requests. A future durable queue can replace this behind the service interface. Multiple instances must not share the same data directory.

## Resource snapshots

Images use generated `.png`/`.jpg` IDs; fonts use `.ttf`/`.otf` IDs. File paths supplied by the client are never used as host paths. Uploads are bounded and raster images fully decoded after dimension checks. Font uploads check standalone SFNT headers/table bounds without parsing glyphs on the host. The compiler processes the actual font data in its isolated environment.

A book includes images referenced across its entries, explicitly attached raw-content images, template images and attached fonts. Dynamic raw TeX resource references require explicit attachment. Fonts and design images belong to templates; author media and source records are reached from the writing tabs. ZIP output separates author content and setup and carries the selected resource snapshot. The PDF restoration endpoint shows the last successful output, which can be older than current edits.

`web/src/persianPreset.ts` follows AdvancedKit's features, bidi (`global`/`one`), variable weights and color fallback. Uploaded filenames are substituted explicitly. It clones the design and adds or updates its Persian language typography, preserving existing entries.

## Compiler boundary

`internal/app` sends an immutable generated source snapshot to a single shared compiler manager. Linux defaults to a dedicated local standalone LMTX installation mounted read-only in Bubblewrap. The job has separate user/network namespaces, system files mounted read-only, bounded tmpfs for cache and working data, resource limits and a deadline. It generates the filename database and formats before copying the document into the sandbox. A worker copies only a regular PDF into a job-specific output directory, and Go validates the size and header. No host execution fallback exists. Existing `CONTEXT_STUDIO_IMAGE` installations retain the isolated Podman path.

The compiler root can be configured in Build lab and is stored under the projects root. Build and smoke-test jobs share a single execution gate. Compiler status checks prerequisites; the smoke test performs a real compile. This is a local preview and is not a complete hostile-document isolation boundary.

## Browser and localization

The writing view uses ProseMirror and preserves author content independently of design. CodeMirror handles raw and generated source; neither editor is recreated for each keystroke. Document direction is separate from interface direction, with automatic bidirectional text in author fields and logical CSS properties.

An English message catalog and an independent interface direction are initial localization hooks. Not all labels and server errors have been extracted, no other locale is shipped, and full RTL interface/font/accessibility testing is still required. UTF-8 text support does not automatically configure the correct fonts/language/direction in the generated PDF; that belongs to the template.

## Remote hosting

The server still defaults to loopback with Host/Origin checks and cross-site fetch rejection, and that default is unchanged. Authentication and authorisation are now implemented rather than deferred: `internal/auth` holds accounts with `admin`/`member`/`viewer` roles, argon2id digests, hashed sessions, per-account and per-address login rate limits, and an audit log; `internal/server` enforces them through `server.WithAuth`, and the interface gates on a `data-auth` attribute stamped into the served shell.

Binding to a non-loopback address with `CONTEXT_STUDIO_BIND` always enables sign-in and the process refuses to start without it, so exposure cannot be configured by accident. `Host` and `Origin` are checked against an allow-list built at startup (bind address, loopback forms, local interface addresses, and `CONTEXT_STUDIO_HOST`), which is what rejects DNS rebinding; a state-changing request must also carry a recognised `Origin`.

Still outstanding from that milestone: per-user workspace isolation, disk and resource quotas, background workers with crash recovery, and TLS termination (a reverse proxy is expected, with `CONTEXT_STUDIO_TLS=1` marking cookies `Secure`). Binding to `0.0.0.0` alone was never an acceptable implementation, and remains one only when auth comes with it.



## Independent project storage

`app.Projects` owns a configurable projects root and one cached service/store per project. Project folders contain `project.json` (display name), `workspace.json`, `assets/`, and `outputs/` containing successful PDF files; older root-level PDFs remain readable. The startup option `--projects-dir` overrides `CONTEXT_STUDIO_PROJECTS`; otherwise the root is `~/Documents/ConTeXt-Studio`, or `<CONTEXT_STUDIO_DATA>/projects` when legacy data is explicitly configured. Project IDs are validated path segments and project-directory symlinks are rejected.

`server.NewProjects` routes each request by its `project` query parameter. No process-global active project exists. Browser selection is in the page URL, and all API, resource and PDF URLs carry that selection. Unknown projects return an error rather than falling back to Main. Operations remain in `internal/app`; adapters do not swap mutable stores during requests.

At startup a legacy workspace is copied, validated and atomically published to `main/` only if that project does not yet exist. Original bytes and assets remain in the old directory. Partial migration folders are removed on failure. New projects are similarly published only after initialization. Project structure is a generated build/export view with the same AdvancedKit paths as `StandardProject`, not a second editable source model.
