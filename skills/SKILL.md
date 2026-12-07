---
name: context-project-migration
description: Convert a reviewed StarterKit, AdvancedKit or nonstandard ConTeXt project to ConTeXt Studio's standard layout while preserving content, language setup, resources and output variants. Use for migration planning or implementation; do not promise universal automatic import.
---

# Migrate into the standard project

Read [the format](../docs/project-format.md), `internal/workspace/model.go` and `project.go` first. Read [the Persian/resource skill](fa/SKILL.md) for Persian, fonts, emoji and resource portability. Inspect the actual source project; do not assume case, names or setup order match an example.

1. Inventory entry points, input/include order, language roots, sections, setup, fonts, images, bibliography, Lua/MetaPost helpers and output variants. Record dynamic filesystem dependencies and commands needing manual review. Preserve source/license files in a separate original checkout or backup.
2. Map shared presentation to named `Template.setups` fields. Map language-specific fonts/direction to language profiles. Map paper/layout variants to output profiles. Preserve dependency order; if splitting coupled code is unsafe, retain it together in `setups.components` and explain the coupling. Never infer how arbitrary TeX should be split using a regex.
3. Map each language manuscript to a separate book entry and ordered sections with stable safe IDs. Preserve exact raw ConTeXt in `format: context` sections until a reviewed conversion is justified. Do not wrap an existing complete `starttext`/`stoptext` document inside another wrapper: extract its body after inspecting setup boundaries. Preserve ZWNJ, emoji sequences, citations and page order.
4. Keep author metadata and each entry's cover fields outside design. Put the cover presentation in the template; make its macro consume cover fields. A template preview must not leak an author's manuscript.
5. Upload supported PNG/JPEG and standalone TTF/OTF resources through the service. Attach template fonts/design images and raw-content image dependencies explicitly. Replace host paths with exported resource paths. Unsupported files, bibliography processors, dynamic includes and external programs need a supported extension or a clearly documented blocker; never silently drop them.
6. Reusable symbols, formulas and MetaPost drawings may become stable-ID template components. Insert component references into structured pages only after confirming equivalent output. Do not inline definitions into author content. Do not remove component IDs already referenced by books.
7. Validate the complete workspace and preserve revision conflict checks. This app has no automatic external import endpoint: use existing service operations or implement a reviewed adapter through `internal/app`; do not invent an API or bypass asset validation.
8. Export and compile the exact generated nested project from its root. Compare every language/output entry point, a cover-only preview, images, references, font coverage and MetaPost against the original. Render PDFs; a successful exit code alone does not establish equivalent typography. Report unresolved differences and distinguish MCP checks from actual local Podman verification.

The built-in schema v1 upgrade is intentionally narrower: it preserves the original setup together and creates an `original` entry/profile. It backs up the exact workspace before the first save. It is not a parser for external kits. Template version upgrades and migration execution by an in-app AI are not implemented yet.

Use the format-2 component-local paths defined in `docs/project-format.md`. Follow AdvancedKit shared guidance at https://github.com/seyalco/ConTeXt-AdvancedKit/blob/main/skills/SKILL.md and language guides under its `skills/en/` and `skills/fa/`. Keep shared repository guidance here and language-specific guidance in tag folders.
