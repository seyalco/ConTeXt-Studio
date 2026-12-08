---
title: Binary Assets, S3 Sync & git alp
description: Manage images and fonts graphically under sources/, configure S3 sync addresses, copy relative ConTeXt paths, and keep Git history bloat-free with git alp.
---

ConTeXt books frequently combine lightweight `.tex` chapters with heavy third-party binaries (variable fonts, diagrams, photographs). **ConTeXt Studio** integrates the **[Asset Ledger Protocol (`git alp`)](https://seyalco.github.io/Asset-Ledger-Protocol/)** directly into **Assets → S3 Sync & git alp** so your Git repositories stay fast and clean.

## 1. Configure Your Template's S3 Sync Address

Open **Assets → S3 Sync & git alp** inside ConTeXt Studio:

1. Enter your **S3 Sync Address (`EXPORT_REMOTE`)** — for example `s3:my-book-assets/exported` (for `rclone` push/pull) or an HTTPS CDN base URL like `https://assets.example.com/book`.
2. Optionally set a **Raw Artwork Remote (`RAW_REMOTE`)** (such as `dropbox:my-book/raw`) for layered `.kra`/`.xcf` files and your **Author Handle** (`@your-handle`).
3. Click **Save S3 sync address**. ConTeXt Studio writes `.alpconfig` (zero secrets!) and refreshes every asset's `SHA-256` ledger under `design-log/`.

## 2. Upload, Organize & Delete Files Graphically Under `sources/`

- Choose any destination folder under **`sources/`** (`Default: sources/images/ or sources/fonts/`, or any tag-conditioned resource folder `sources/folders/<name>/`).
- Upload PNG, JPEG, TTF, or OTF files graphically. ConTeXt Studio places each file at its exact relative `sources/...` path, computes its `SHA-256` digest, and writes `design-log/<relative-path>.log`.
- Move files between `sources/` folders or delete unused binaries graphically (both the file and its `design-log/` ledger are cleaned up automatically).

## 3. Copy Relative Paths & Import Straight Into ConTeXt Code

Every tracked binary displays:
- **Copy path** — copies the exact relative path (e.g. `sources/images/<id>` or `sources/folders/figures/<id>`)
- **Copy TeX** — copies a ready-to-paste ConTeXt import command:
  - Images: `\externalfigure[sources/...][width=0.8\textwidth]`
  - Fonts: `\definefontsynonym[CustomFont][file:sources/...]`

Any uploaded asset referenced by its relative path inside your ConTeXt code is automatically bundled into isolated sandbox builds and project exports.

## 4. Export Lightweight Git Archives & Sync with S3

- Click **Verify SHA-256 ledgers** to check integrity locally.
- Click **Push to S3** / **Sync from S3** (when `rclone` is available on your terminal `PATH`) to upload or hydrate verified binaries against your S3 remote.
- Click **Export lightweight Git ZIP (ALP)** to download a clean, zero-bloat archive containing all `.tex` files, `.alpconfig`, `.gitignore`, and `design-log/**/*.log` ledgers — ready to commit to Git and hydrate anywhere with `git alp sync`.
