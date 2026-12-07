---
title: First 5 Minutes Tour
description: Take a hands-on tour of ConTeXt Studio using the pre-loaded Editorial Field Guide showcase.
---

When you launch **ConTeXt Studio** for the first time, it opens directly into the **Main** project pre-seeded with the **Welcome to ConTeXt Studio** (*Editorial Field Guide*) showcase — complete with a live pre-compiled PDF preview on the right.

---

## 1. Understand the Four Studio Realms

Every realm in the left navigation rail maps **1-to-1** to the standard AdvancedKit project folders on disk:

| Studio Realm | Folder on Disk | Purpose |
| --- | --- | --- |
| **Writing** | `section/<lang>/` | Structured pages, nested outlines, inline citations, and cover content |
| **Template** | `setups/` | Fonts, page sizes, reusable components, cover design, and conditional tag variants |
| **Assets** | `sources/` | Uploaded PNG/JPEG figures, TTF/OTF fonts, organized tag folders, and source records |
| **Build** | `outputs/` | Isolated ConTeXt LMTX compilation, live log streaming, diagnostics, and PDF downloads |

Use **Project structure** at the bottom of the rail anytime to inspect the exact generated `.tex` files and `targets/` wrappers.

---

## 2. Edit the Showcase & Use Reusable Blocks

1. Stay in **Writing** (`Writing desk`). Click directly inside any paragraph or inside the shaded **Idea card** and edit the text.
2. Notice the **Custom components** toolbar above the editor (`Idea card`, `Key takeaway`, `Energy equation`, `Golden proportion`, `Generative orbits`, `Typographic canon`). Every button is defined by the active template.
3. Click **`1.1 Page proportion & typographic canon`** in the sidebar (or select it from the `Chapter -> Section` dropdowns) to inspect nested document levels.
4. Click **Focus** in the top bar (or press **`Ctrl+\`**) to hide the sidebar and preview for distraction-free writing; press it again to return to Split Studio view.

---

## 3. Switch Compile Tags & Output Profiles

1. In the left sidebar under **Compile tags**, switch **Theme** from `Shared` to **Warm** (or **Editorial Slate**), or enable **Edition → Annotated Draft**.
2. Switch **Output size** between **Reading copy (A5)** and **Print copy (A4)**.
3. Press **`Ctrl+Enter`** (or click **Build PDF**) to compile your edited variant in the isolated sandbox.
   - Watch live ConTeXt compiler output stream in real time.
   - Click **Cancel build** if you want to abort a long run.
   - If a TeX syntax error ever occurs in custom setup code, click any `file:line` diagnostic pill to jump straight to that file or stage.

---

## 4. Start Your Own Publication

When you are ready to start a clean book of your own:

- Click **Presets** next to `+ New book` in the sidebar to open the **Studio Starter Gallery** (*Literary Monograph*, *Academic & Technical Report*, *Bilingual EN + Persian RTL*, or *Blank Minimal Template*).
- Or click **New project** at the top of the sidebar to create an isolated project folder on disk with its own books, templates, assets, and PDF outputs.
- Click **Export project** anytime to download a portable `context-studio-project.zip` that compiles cleanly from any terminal with `context main.tex`.

---

## Keyboard Shortcuts

| Shortcut | Action |
| --- | --- |
| `Ctrl+S` / `Cmd+S` | Save workspace changes (atomic revision-checked save) |
| `Ctrl+Enter` / `Cmd+Enter` | Save and compile the active PDF variant |
| `Ctrl+\` / `Cmd+\` | Toggle Focus Mode (distraction-free editor) vs Split Studio |
| `Ctrl+Z` / `Ctrl+Shift+Z` | Undo / Redo inside the writing or source editor |
