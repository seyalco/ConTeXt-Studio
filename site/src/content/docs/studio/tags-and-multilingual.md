---
title: Compile Tags & Multilingual RTL
description: Combine conditional setup variants using the AdvancedKit tag contract and publish multilingual LTR + Persian RTL books.
---

## The Conditional Tag Contract

ConTeXt Studio implements the exact component-local tag contract from **ConTeXt-AdvancedKit**:

1. **Shared is the baseline:** Every template setup file (`layout.tex`, `typography.tex`, `cover.tex`, `references.tex`, plus any custom setup files you add) keeps an unconditional `Shared` version in `setups/`.
2. **Only differences live in tag folders:** In any Template stage, expand **Files & tag folders → Create a tag for this file** to define an override for a tag or combination of tags (for example `setups/warm/typography.tex` or `setups/fa-print/cover.tex`).
3. **AND matching:** Conditions across categories combine with **AND** (e.g., `Language: فارسی` AND `Output: Print copy` AND `Edition: Annotated Draft`).
4. **Most-specific wins; ties stop with an explicit error:** Among matching versions for a file, the version with the most active tag conditions replaces `Shared`. If two distinct versions tie for specificity, ConTeXt Studio displays a live conflict warning and stops compilation rather than silently picking the wrong layout.

---

## Multiple Output Profiles

Under **Template → Page sizes**, define as many output profiles as your publication needs:

- Standard sizes: `A5`, `A4`, `letter`
- Custom millimetre dimensions (`width_mm` × `height_mm`)
- Or *"From custom setup"* when your ConTeXt source controls `\setuppapersize` directly

Each output profile retains its own last successful PDF independently in `outputs/`.

---

## Multilingual & Persian RTL Publishing

ConTeXt Studio treats multilingual and right-to-left (RTL) publishing as first-class citizens:

- **Independent language entries:** Each language in a book has its own ordered page tree (`section/en/`, `section/fa/`) and its own cover fields while sharing one template.
- **Shared direction setups:** Under **Template → Languages**, bind each language to the shared `setups/LTR.tex` or `setups/RTL.tex` setup (with `\setupdirections[bidi=global,method=one]` and `\setupalign[r2l]` pre-configured for RTL).
- **Persian + Color Emoji Starter (AdvancedKit):**
  1. Open **Template → Fonts** (or **Assets → Fonts**) and upload your preferred Persian variable font (such as `Vazirmatn`) and optional color emoji font (such as `TwemojiMozilla`).
  2. Expand **Persian + emoji starter (AdvancedKit)**, pick your uploaded fonts, and click **Create Persian template**.
  3. Attached fonts are copied into both isolated builds and exported ZIPs — they never rely on host-installed system fonts.
- **One-click Bilingual Starter:** Open **Presets** in the sidebar and choose **Bilingual EN + Persian RTL** to spin up a ready-made dual-entry book immediately.
