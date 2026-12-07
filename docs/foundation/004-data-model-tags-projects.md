# 004 — Data model: independent projects, versioned saves, the tag contract

- **Status:** Accepted
- **Decision date:** 2026-12-05
- **Source:** `docs/project-format.md`, `docs/architecture.md`, sections 2 and 3 of PROJECT_CONTEXT.txt

## Decision

1. **Projects are independent.** Each project owns a folder under a configurable projects root (`--projects-dir` / `CONTEXT_STUDIO_PROJECTS`); assets and revisions never cross a project boundary. The name **`main`** replaced `original`.
2. **Atomic, versioned saves with conflict detection.** State lives in `workspace.json`, with an exact backup taken before migration, and saves compare revisions; a conflict = an explicit message and a requirement to copy work manually, **never a silent merge**.
3. **The tag contract:** categories (e.g. Edition/Theme) combine with **AND**; among equally specific versions the **most specific wins**; a tie is an **explicit conflict error** (build stops). `Shared` is the base and only differences live in tag folders. This contract is identical to AdvancedKit's.
4. **Interface and file are the same meaning:** Writing ↔ `section/<lang>/`, Template ↔ `setups/`, Assets ↔ `sources/`, Build ↔ `outputs/`.

## Why

1. **These are the parts of a real document**, not a note-taking app: if the user does not know where their text ends up, the reproducible, externally editable PDF pipeline is lost.
2. **Compatibility with AdvancedKit** means produced projects stay usable with other tools (and with AdvancedKit itself); therefore the format and the tag contract are not something we may bend for UI convenience.
3. **An explicit conflict beats silence.** A tag version silently corrupted is a bug the user finds months later as a wrong PDF.
4. **Independent projects = simple backups and parallel work in separate tabs** (project selection is kept in the URL).

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| Saving user state into scattered plain files with no model | No guarantee of consistency or migration |
| Automatic merge on conflict | User work is silently destroyed without human review |
| Everything in one shared project file | Separation of languages/versions and multiple output variants is lost |
| A fixed, non-configurable projects root | Server deployment and backups become hard |

## Consequences

- Every schema change needs a **versioned migration with an exact backup of the previous file**, and incompatible data is **rejected**, not replaced.
- AI/CLI tools must also go through the **same revision-checked save path**; no interface is allowed to write outside it (details in 008).
- The project tree must show the **real generated structure**; displayed files must not imply manual editability outside the model.
