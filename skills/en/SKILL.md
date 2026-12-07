---
name: context-english
description: Edit and verify English ConTeXt Studio manuscripts, left-to-right typography and portable template resources using the AdvancedKit component-local structure.
---

# English Lab workflow

Read `../SKILL.md` and the repository's `docs/project-format.md`. Follow AdvancedKit's English guide at https://github.com/seyalco/ConTeXt-AdvancedKit/blob/main/skills/en/SKILL.md while treating Lab's current model and generated source as authoritative.

Keep author text in its independent entry and shared design in Template Studio. Generated English content belongs under `section/en/`; language-specific template files belong under `setups/en/`. Only genuine shared defaults belong in the parent. Resolve tag conditions through the shared Go operations, preserving AND, specificity and conflict behavior.

Attach exact font and image IDs rather than depending on host files. Compile the exact generated source and portable files, inspect diagnostics and render the PDF before claiming typography was visually verified. Use the Persian guide too when editing mixed-direction text. Distinguish local unit/browser tests, remote engine checks and actual host Podman execution.
