---
name: context-persian
description: Work on Persian text, variable fonts, emoji fallback, media, sources and portable ConTeXt exports in ConTeXt Studio. Use when adding template resources, investigating bidi or missing glyphs, or validating generated PDF output with the ConTeXt LMTX connector.
---

# Persian and portable resources in ConTeXt Studio

Read the current code before editing. Use [AdvancedKit's canonical workflow](https://github.com/seyalco/ConTeXt-AdvancedKit/blob/main/skills/fa/SKILL.md) and its references for Persian shaping, mixed-direction text, fonts, emoji, resource layout and portable compilation. If that checkout is available locally, read its skill directly. Do not assume instructions from an older snapshot still match changed setup files.

## Apply the right layer

- Keep author content in the selected language entry’s structured pages or preserved raw ConTeXt sections. Preserve Unicode, Persian ZWNJ and emoji sequences.
- Keep shaping, font features and bidi in template language typography, paper in output profiles, and reusable commands in template setup. `web/src/persianPreset.ts` adapts AdvancedKit's feature/fallback/typeface patterns.
- Configure Persian shaping independently of `\mainlanguage[fa]` and `\setupdirections[bidi=global,method=one]` / `\setupalign[r2l]`. Never reverse author strings to repair direction.
- Upload TTF/OTF fonts through Template Studio and attach them to the template. The persisted `template.assets` lists exact stored filenames. A font mentioned in raw setup but not attached is not automatically available to a structured book's compiler.
- Keep image insertion in the writing workspace. Structured figures reference generated PNG/JPEG asset IDs and store caption/width separately from design.
- Keep per-book source records in `book.references`; citations reference IDs and currently export as footnotes. Do not claim full BibTeX/BibLaTeX or AdvancedKit bibliography integration.

## Current implementation map

| Path | Responsibility |
| --- | --- |
| `internal/workspace/model.go` | Validate document nodes, references, attached fonts; escape text and export ConTeXt |
| `internal/media/store.go` | Bounded image/font storage; validate raster data and font container structure |
| `internal/app/service.go` | Shared save, source, asset, build and ZIP operations |
| `internal/build/runner.go` | Offline Podman job, exact copied resources, bounded logs and outputs |
| `web/src/persianPreset.ts` | Portable Persian/emoji setup derived from AdvancedKit |
| `web/src/FontsPanel.tsx` | Upload/attach fonts and create a separate Persian template |
| `web/src/MediaPanel.tsx` | Upload/select images and insert figures |
| `web/src/ReferencesPanel.tsx` | Edit source metadata and insert citations |

A book build/export includes images referenced across its language entries, explicitly attached raw-content images, template design images and attached fonts. Dynamic raw TeX references need explicit attachments; do not assume all library assets are copied. The [standard project format](../../docs/project-format.md) uses shared `setups/`, explicit `section/en/` and `section/fa/`, local tag folders, and portable `sources/`. Template stages never belong in the writing page tree. Each language entry has independent pages; the Persian starter adds or updates a language definition without replacing English content.

For migrations, use [the project migration skill](../SKILL.md). AdvancedKit's original directory names need an explicit mapping; the app does not execute arbitrary kit loaders unchanged.

## Verify changes

1. Run `npm --prefix web run build`, `go test -race ./...`, `go vet ./...` and relevant browser tests.
2. Compile the exact Go-generated source, not just a hand-written substitute.
3. For MCP, send complete source plus base64 assets under plain filenames. To test nested project paths, reconstruct their exact directories inside the isolated job with a trusted Lua bootstrap; do not flatten paths and claim the original export was tested. Omit empty asset values (the connector rejects them); create empty setup files in the bootstrap. For larger file sets, a single Lua bundle loaded with `dofile` can reconstruct the exact text files, leaving font assets as separate plain files. This also keeps backslash-heavy TeX strings out of an inline TeX/Lua block. Do not assume this chat's connector credentials are available to the standalone app.
4. Inspect the engine's actual warnings and render the PDF. Check connected Persian letters, `ConTeXt Studio`, `۱۲۳۴`, footnotes, captions and `😀 👋 🌍 🚀 ✨ 💡 ❤️`.
5. State which engine/resources were tested and which runtime path remains untested. Remote MCP compilation does not validate local Podman provisioning.

The standard nested-file Persian entry (with fonts under format-1 `Sources/Fonts`) and the Persian starter were compiled and visually inspected with ConTeXt `2026.07.29 11:46`, AdvancedKit Vazirmatn and a representative Twemoji subset on 2026-10-27. It is not proof of every font, every emoji sequence or the full AdvancedKit output variants. Do not commit ephemeral download URLs or user credentials as test fixtures.

Add reusable, verified findings to this skill or AdvancedKit's references. Keep guesses and unverified work clearly labeled.

On 2026-10-28 the format-2 Go-service ZIP export was checked with the live Persian preset and attached real fonts. The Persian print sample compiled successfully with original relative paths restored in the offline MCP job. This was not a local Podman check or a visual PDF verification. See `docs/validation.md` for the validation boundary.
