# v0.5 validation

On 2026-10-27 the production TypeScript/Vite build, all Go tests with the race detector, `go vet`, and seven browser workflows passed. The browser suite covers page creation/order/persistence, template-only stages and component insertion, custom size profiles, independent language pages and export, figure/citation insertion, Persian font attachments, cover target selection, and narrow/RTL interface overflow.

Project tests additionally cover language/output wrapper isolation, custom dimensions, separation of component definitions, cover-body isolation, exact schema-v1 backup bytes, raw image attachment preservation, unsafe generated paths and separate PDF retention. Runner tests use a fake Podman executable and check nested directory creation. They do not establish real Podman provisioning.

Exact Go-generated project files were reconstructed inside the offline MCP job without flattening or rewriting their internal paths, then compiled using ConTeXt 2026.07.29 11:46 / LuaMetaTeX 2.11.09. Representative outputs were rendered and visually inspected:

| Input | Verified result |
| --- | --- |
| English entry, A5, enabled cover, formula and MetaPost component | Two pages; independent cover plus chapter, E=mc² and blue circle |
| Cover-only target, A4 | One A4 page; cover fields and author, no body |
| Persian entry, A5, AdvancedKit Vazirmatn plus representative Twemoji subset | Joined Persian, ZWNJ, Latin text, Persian digits and color emoji; no missing-character diagnostics |

The Persian test used the actual `persianPreset` output, canonical font resource paths and structured text exported by Go. Test fonts were supplied only to the isolated job, not bundled in the repository. This is representative coverage, not a guarantee for every font/emoji or every AdvancedKit source tree. Temporary download URLs are not persisted here.

Local rootless Podman compilation and in-app AI/MCP execution remain unverified or unimplemented as described in README.

Authenticated network hosting is implemented and covered at three levels: `internal/auth` unit tests (digest round-trip, session expiry and revocation, role and last-admin guards, rate limiting, audit records), `internal/server` tests (401 without a session, identical responses for unknown user and wrong password, 429 after repeated failures, viewer denied administration, mutating request without `Origin` refused, Host allow-list), and `web/tests/auth.spec.ts` against a second server started with `CONTEXT_STUDIO_AUTH=1` (anonymous access refused, one-shot setup, password mismatch creates nothing, sign-out revokes server-side, wrong password reported without disclosing the account). A live check on a real network bind confirmed the same behaviour with `curl`. The equal *response* for an unknown user and a wrong password is asserted; equal *timing* is implemented through a constant-cost verification but is not measured. TLS termination and per-user workspace isolation are not covered.


## Workspace navigation redesign

The production frontend build, Go race tests and vet, and nine browser workflows passed for the workspace redesign on 2026-10-27. Tests cover the three left-navigation workspaces, horizontal template stages, independent language and output-size tabs, resource insertion returning to Writing, custom cover defaults and per-language persistence, and narrow/RTL layouts. Go tests verify escaped custom values, inherited defaults, independent entry exports, template-only preview defaults and rejection of unsafe field keys.

The exact generated nested cover project, including custom institution/link fields and a proportional layout, compiled with the remote LMTX engine and its one-page PDF was rendered and visually inspected. This does not verify local Podman provisioning or a visual drag-and-drop cover designer; cover layout is still edited as ConTeXt source. Assets supports the existing raster/font/reference types, not arbitrary external files.

## General conditional tags and resource folders

Production frontend build, Go race tests/vet and eleven browser workflows passed on 2026-10-27. The added browser flows create a Persian writing entry directly, preserve independent text, bind a nested `fa/figures` folder to the language tag, upload into that folder, inspect exported paths and active-only search paths, define cover versions, create an Edition category, combine edition/output conditions on a custom file, rename a tag without breaking bindings, and check a narrow viewport.

Go tests cover fallback, exclusive file selection, explicit empty versions, AND specificity, ambiguous matches, unknown/conflicting tags, inherited folder conditions, cycles/traversal, resource relocation in builds and ZIPs, edition-specific PDF retention, and blocking the runner on an active conflict while permitting builds with conflicts in inactive outputs.

Exact generated English and Persian-tagged projects were compiled through remote LMTX. The English reading wrapper rendered READING COVER; the Persian/reading/teacher wrapper rendered FA TEACHER READING and the foldered image. Both used the conditional Teacher edition custom file and preserved escaped cover fields. PDFs were rendered and inspected; the 2:1 test image retained approximately 1.994:1 after changing the cover figure option to `factor=fit`. This check validates condition selection and organized resource resolution, not new Persian font/shaping coverage or local Podman provisioning. The remote engine still reports its graphics bad-name statistic despite successfully rendering the single supplied image; no warning-free claim is made.

## Light and dark appearance

The theme bootstrap is a blocking same-origin public script compatible with the existing script-src CSP; no inline-script exception was added. Theme changes reconfigure the CodeMirror theme compartment instead of remounting its editor. The frontend build, Go race tests/vet and all fourteen browser scenarios were validated on 2026-10-27; desktop, mobile and code-editor dark palettes were visually inspected. Browser coverage checks pre-app initialization with the main module held, system updates, persistent explicit selection, blocked localStorage, unchanged workspace save state, editor content/undo preservation and mobile width. Generated ConTeXt sources and document compilation are outside this interface-only change.

## Neutral palettes and template-driven writing components

On 2026-10-27 the production build, Go race tests/vet and sixteen browser scenarios passed. The added component workflow renames/reorders a general control, hides another, changes its ConTeXt definition, creates a custom editable block, wraps selected formatted text, edits the block body, checks exported escaping/separation, and reopens it. Theme checks verify neutral canvas RGB spread and body/editor contrast above 7:1 in both palettes.

Go coverage verifies stable symbolic bindings, separate general/custom setup definitions, hidden runtime definitions, explicit empty-vs-legacy toolbar configuration, allowed actions and atomic/text component type matching. The exact generated project compiled through remote ConTeXt LMTX; its one-page PDF was rendered and inspected for a template-defined chapter command, customized emphasis, a two-paragraph quote, escaped editable text/inline formatting inside a framed component, and a static custom command. Local Podman provisioning remains unverified.

## Horizontal writing navigation

The production build, Go race tests/vet and full browser suite passed for the cascading writing navigator. Browser coverage exercises parent-filtered choices, whole-branch movement, independent language outlines, level renaming/extension/removal, persistence, preserved text, page reparenting independently of PDF headings, level-count bounds and mobile width. Desktop light/dark and mobile layouts were inspected; selects retain compact heights inside page-heading labels.

Go tests cover persisted metadata, legacy pages, invalid/skipped depths, duplicate or empty level definitions, bounds, unchanged generated file order and navigation-only renaming, and subsection headings. Exact generated source with chapter/section/subsection and a second chapter compiled successfully through remote ConTeXt LMTX into two pages. Downloading that PDF for local rendering was blocked with HTTP 403 (Cloudflare 1010), so this check does not claim visual PDF verification. Local Podman remains unverified.

## Component-local tags (2026-10-28)

The current checks cover local shared/tag paths, one stored source per condition, combined-tag selection, native language isolation, duplicate-version reuse in the UI, readable stable IDs, usage-protected removal, and project-folder filtering. A selected build retains the full catalog and uses the same entry paths as a full export; inactive conditions cannot overwrite Shared. Existing author prose and known legacy asset references have separate regression checks.

The exact ZIPs from the Go service were generated after uploading and attaching real Vazirmatn/Twemoji fonts and compiling the live TypeScript Persian preset. English reading and Persian print exports each compiled successfully to one page using the isolated ConTeXt MCP engine, with original relative paths restored inside the job. This validates the generated export with that engine; it does not validate host Podman setup or the running copy on the user's computer. PDF rendering remains unverified because the download route was blocked in the preceding validation session. UI screenshots and narrow-screen tests were inspected separately.

## v0.6 Start project (2026-10-29)

- Fresh projects receive independent editable Start books/templates; existing projects and migrated workspaces are retained.
- `npm --prefix web run build`, `go test -race ./...`, and `go vet ./...` passed.
- All 25 browser scenarios passed across the full run plus the focused rerun after updating the expected new-project title. The new scenario creates a project, creates and activates an in-stage tag, saves, reloads, and checks the persisted source.
- Exact `SelectedProject` sources for the English Start sample compiled with the LMTX MCP engine (ConTeXt 2026.07.29): shared A5 and Warm A4, three pages each. The original nested paths were reconstructed in the isolated compiler; sources were not flattened. Cover and body pages were rendered and visually checked; warm headings, readable text and page sizes were confirmed.
- This verifies the sample with the remote engine, not local Podman provisioning. The new compiler check only checks the executable and local image availability. A successful Build PDF remains the test of the actual configured engine.

## v0.7 Welcome showcase (2026-10-29)

Welcome includes a generative MetaPost cover, editable text cards, a formula, an orbital drawing, page headers/footers, A5/A4 output profiles and a Warm tag variant. The exact generated nested sources compiled through ConTeXt LMTX 2026.07.29 in shared A5 and Warm A4; both produced three pages. Rendered pages were checked for text flow, cover graphics, cards, mathematics, and the MetaPost drawing. The original shared PDF is bundled at `web/public/welcome.pdf` as a clearly labelled sample, independent of user builds.

Frontend build, Go race tests and go vet passed. The browser suite passed its unaffected cases; affected template-stage assertions were updated for pre-existing showcase components and rerun successfully with the new independent blank-template flow. The separate Welcome project is seeded once; a Go test verifies that user edits survive reopening. This does not verify local Podman provisioning or Persian font coverage.

## v0.8 Build lab (2026-10-29)

Build lab combines language/size/target selection, current tags, compiler setup and smoke test, build log, PDF preview and download. Go tests cover sandbox command construction, no unsafe fallback, setup persistence, output size/path validation, legacy PDF reads, `outputs/` storage and compiler API errors. All 29 browser tests passed, including configuration, testing, success, failed build retention, and narrow screens. The original Welcome source was also compiled through the user's remote ConTeXt LMTX MCP with the full generated folder structure; it produced a PDF successfully.

The test environment cannot create Bubblewrap network namespaces (`Operation not permitted`). Fake sandbox tests do not prove local Bubblewrap/LMTX execution. Use Build lab → Test compiler on the actual host, or run the opt-in `TestRealBubblewrapWhenConfigured` against an installed LMTX root. The remote MCP compilation verifies the generated source and a separate sandbox, not this runner or Podman. The user's checkout was reported dirty and was not modified.
