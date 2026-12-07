---
title: Writing Desk & Template Studio
description: Learn how ConTeXt Studio separates structured writing from template design, reusable components, covers, and assets.
---

## Structured Writing (`section/<lang>/`)

The **Writing desk** is built on ProseMirror and deliberately hides TeX preamble noise from authors:

- **Ordered outline with 1–8 levels:** Rename levels (e.g., *Volume → Chapter → Section → Detail*) via **Customize levels**. Moving a chapter in the sidebar moves its entire descendant branch with it.
- **Independent PDF heading styles:** A page's outline depth is independent of its ConTeXt heading macro (`chapter`, `section`, `subsection`, or `text`).
- **Live telemetry:** The editor footer shows the exact generated path (e.g., `section/en/body.tex`), word count, and estimated reading time.
- **Book & cover details:** Manage author metadata and per-language cover title, subtitle, date, cover image, and custom cover fields without touching layout code.

---

## Template Studio (`setups/`)

Switch to **Template** in the left rail to configure the shared visual design using the horizontal stage builder. You can reorder or hide stages freely — hiding a stage never deletes its setup code.

### General & Custom Components

Open **Manage components** to control every tool that appears in the author's Writing toolbar:

- **General components:** Rename, reorder, hide, or customize the ConTeXt macro emitted for Paragraph, Chapter, Section, Subsection, Bold, Italic, Quote, and Code (`#1` receives the author's escaped content).
- **Custom text blocks (`text`):** Editable framed cards or callout boxes inside ProseMirror (like *Idea card* or *Key takeaway*). Pages store stable component IDs (`\getvalue{lab:component:idea}{...}`), so redesigning a box updates every instance across every chapter.
- **Formulas (`formula`), Symbols (`symbol`), MetaPost (`metapost`), and Commands (`command`):** Define once in Template Studio, insert anywhere in Writing with one click.

### Custom Cover Design & Variables

In **Template → Cover design**, define any custom cover field keys your layout requires (for example `edition`, `series`, `isbn`, or `institution`). Authors fill these per language under **Book & cover details**, inheriting template defaults until overridden.

Read custom cover variables inside `\LabCover` with:

```tex
\getvariable{labcover}{edition}
\getvariable{labcover}{series}
```

Use proportional units (`\paperwidth`, `\paperheight`, `\textwidth`, `em`) so one cover adapts cleanly across A5, A4, Letter, and custom millimetre sizes.

---

## Assets Library & Organized Folders (`sources/`)

In **Assets**:

- Upload PNG/JPEG images (up to 5 MiB / 20 MP) and standalone TTF/OTF fonts (up to 5 MiB).
- Organize assets into nested **Resource folders** (e.g., `figures/`, `fa/figures/`) and assign optional tag conditions to folders so language- or print-specific artwork resolves automatically during compilation.
- View usage badges (*In use*) and safely delete unused assets without breaking references — ConTeXt Studio blocks deletion if any book, cover, or template still references an asset.
- Library quota is displayed clearly in the header (`100 files / 50 MiB` per project).
