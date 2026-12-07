---
title: CLI & MCP Server
description: Drive ConTeXt Studio from scripts, CI pipelines, and AI coding agents using the JSON CLI and Model Context Protocol (MCP) server.
---

All business operations in ConTeXt Studio live in one shared Go core (`internal/app`). The Web UI, CLI, and MCP server are thin adapters over those exact same revision-checked operations.

---

## Command-Line Interface (`context-studio`)

Every CLI subcommand supports **`--json`** for stable machine-readable output and deterministic exit codes:

| Exit Code | Meaning |
| --- | --- |
| `0` | Success |
| `1` | Invalid arguments or user/data error |
| `2` | Unmet prerequisite (ConTeXt LMTX or sandbox missing) |
| `3` | Workspace revision conflict or busy build |

### Common Commands

```bash
# Check platform, sandbox tools, and LMTX readiness
context-studio doctor --json

# Interactive or unattended turnkey setup (optionally downloads standalone LMTX)
context-studio setup --install-lmtx --yes

# List and create independent projects
context-studio projects list --json
context-studio projects create --name "Annual Report 2026" --json

# Inspect and safely update pages (dry-run by default; pipe via --stdin)
context-studio pages list --project main --json
context-studio pages get --project main --page body --json
echo "Revised chapter text." | context-studio pages edit --page body --stdin --json
echo "Revised chapter text." | context-studio pages edit --page body --stdin --apply --json

# Switch compile tags and inspect generated AdvancedKit tree
context-studio tags list --json
context-studio tags set --category theme --tag warm --apply --json
context-studio template structure --json

# Compile a PDF in the isolated sandbox and write it to disk
context-studio build --project main --output print --target book -o annual-report.pdf --json

# Export a portable AdvancedKit ZIP archive
context-studio export --project main -o annual-report.zip --json
```

---

## Model Context Protocol (`context-studio mcp`)

Connect Claude Desktop, Cursor, Antigravity, or any standard MCP client over **stdio JSON-RPC 2.0**:

```json
{
  "mcpServers": {
    "context-studio": {
      "command": "context-studio",
      "args": ["mcp", "--allow-write"]
    }
  }
}
```

### Safety Boundaries

- **Read-only by default:** Without `--allow-write` (or `CONTEXT_STUDIO_MCP_SCOPE=read-write`), the server only permits inspection and edit proposals.
- **Propose → Diff → Apply:** Content edits go through `propose_page_edit` (which returns a human-readable diff and proposal ID without mutating disk) followed by `apply_changes` (which verifies the workspace revision atomically before saving).
- **Zero raw shell access:** AI agents only invoke structured domain tools (`list_projects`, `doctor`, `list_pages`, `get_page`, `project_structure`, `propose_page_edit`, `apply_changes`, `set_compile_tags`, `start_build`).
- **Audit logging:** Every MCP tool invocation is logged in `.context-studio-audit.log` at the projects root.
