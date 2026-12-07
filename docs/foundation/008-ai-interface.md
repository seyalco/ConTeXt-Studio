# 008 — The AI interface: CLI with `--json`, standard MCP, no raw shell

- **Status:** Accepted (implementation in workstream N)
- **Decision date:** 2026-12-05
- **Source:** workstream N in the improvement prompt; roadmap section "AI and MCP"

## Decision

The software must be **AI-friendly**: an agent must be able to reach its capabilities **from the terminal** and inject its commands **into the application itself** — not edit files from the outside.

1. **CLI:** binary subcommands (`serve`, `setup`, `doctor`, `projects`, `pages`, `template`, `tags`, `build`, `export`) with these rules:
   - `--json` on every command with stable, documented output;
   - fixed exit codes: `0` success, `1` data/user error, `2` unmet prerequisite (compiler/sandbox), `3` save conflict;
   - no interactive prompts in non-TTY mode; a `--yes` flag;
   - **dry-run by default** for destructive operations with `--apply`;
   - content accepted from `stdin` (pipe-friendly).
2. **MCP** as the standard for connecting AI clients: first `context-studio mcp` (stdio, for local agents), later `/mcp` on the server **only with a scoped token**. Tools are **domain-shaped**: read (`list_projects`, `get_page`, `search_content`, `project_structure`, `doctor`), write (`propose_page_edit` + `apply_changes`, `create_tag_version`, `set_compile_tags`), run (`start_build`, `build_status`, `get_build_log`, `cancel_build`), output (`get_pdf`, `export_zip`).
3. **Safety boundaries (non-negotiable):**
   - read/write scope at the token level; `read-only` by default;
   - every write operation first returns a **proposal + diff** and is applied via `apply_changes`;
   - changes apply **only through the revision-checked atomic save** (004) — a conflict is an explicit message, never a silent merge;
   - an **audit log** for every tool call (time, tool, arguments, result);
   - rate and output-size caps for AI tokens;
   - **the AI never gets a raw shell** — structured tools only.
4. **The contract with agents lives in `skills/`** (where the migration guide and skills/fa already are): the tools, the `--json` output, the tag model and the prohibitions.

## Why

1. **A standard, not an invention.** MCP is supported by AI clients; a bespoke protocol means every client has to learn it again.
2. **The CLI is the cheapest and fastest:** with no service running at all, any terminal agent can work today, and it is usable in CI too.
3. **Command injection must be "from within".** If the AI edits files directly it skips revision-check, tag validation and audit, and data breaks. A structured tool is the product's own safe path.
4. **Reading is cheap, writing is dangerous.** Scope separation + diff-before-apply lets an agent help quickly while making silent destructive change impossible.
5. **Audit is required because remote access becomes possible** (006): it must be possible to see who changed what, with AI assistance, and when.

## Rejected alternatives

| Alternative | Why rejected |
|---|---|
| A bespoke AI protocol/CLI | Not a standard; each client needs its own support |
| Giving the agent direct file access | Skips revision-check, validation and audit |
| Giving AI shell/exec | Acceptance control and testing impossible; equivalent to tearing down the product's boundaries |
| Implementing CLI logic inside the CLI (bypassing `internal/app`) | Violates 002 and duplicates the rules |

## Consequences

- Every new operation must be designed for **non-interactive** use from the start (dry-run, `--apply`, no prompts).
- Data model changes must be reflected **in both the CLI JSON output and the MCP tool schema**; both come from `internal/app`.
- Documenting tools is part of the Definition of Done; an undocumented tool is not built.
- Auth and scoped tokens (006) must exist before enabling MCP over the network.
