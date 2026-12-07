import { useState } from "react";
import type { Workspace } from "../types";

export function ConflictModal({
  conflict,
  currentBookID,
  onSaveAsCopy,
  onReload,
  onClose,
}: {
  conflict: Workspace;
  currentBookID: string;
  onSaveAsCopy: (bookID: string) => Promise<void>;
  onReload: () => Promise<void>;
  onClose: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);

  async function copyJSON() {
    try {
      await navigator.clipboard.writeText(JSON.stringify(conflict, null, 2));
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }

  return (
    <div className="studio-modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="conflict-heading">
      <div className="panel stage-form studio-modal">
        <span className="eyebrow">REVISION CONFLICT · HTTP 409</span>
        <h2 id="conflict-heading">Another tab or teammate saved newer changes</h2>
        <p className="helper">
          ConTeXt Studio never overwrites newer revisions silently. Choose how to
          preserve your unsaved edits (local base revision {conflict.revision}):
        </p>
        <div className="studio-modal-actions">
          <button
            type="button"
            className="button primary"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              try {
                await onSaveAsCopy(currentBookID);
              } finally {
                setBusy(false);
              }
            }}
          >
            {busy ? "Recovering…" : "Save my edits as a recovered book copy"}
          </button>
          <button
            type="button"
            className="button secondary"
            disabled={busy}
            onClick={() => void copyJSON()}
          >
            {copied ? "Copied snapshot to clipboard ✓" : "Copy local JSON snapshot"}
          </button>
          <button
            type="button"
            className="button secondary danger-outline"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              try {
                await onReload();
              } finally {
                setBusy(false);
              }
            }}
          >
            Reload latest server workspace
          </button>
          <button
            type="button"
            className="button secondary"
            disabled={busy}
            onClick={onClose}
          >
            Keep editing locally
          </button>
        </div>
      </div>
    </div>
  );
}
