import { useEffect, useState } from "react";
import { json } from "./api";

export function StartGuide({
  isShowcase,
  onWrite,
  onDesign,
  onTags,
  onOutput,
  onOpenGallery,
}: {
  isShowcase?: boolean;
  onWrite: () => void;
  onDesign: () => void;
  onTags: () => void;
  onOutput: () => void;
  onOpenGallery?: () => void;
}) {
  const [status, setStatus] = useState<{ ready: boolean; message: string }>();
  const [busy, setBusy] = useState(false);

  async function check() {
    setBusy(true);
    try {
      setStatus(await json("/api/compiler"));
    } catch (e) {
      setStatus({
        ready: false,
        message: e instanceof Error ? e.message : String(e),
      });
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    void check();
    const update = () => {
      void check();
    };
    window.addEventListener("compiler-configured", update);
    return () => window.removeEventListener("compiler-configured", update);
  }, []);

  return (
    <details className="panel start-guide" open={Boolean(isShowcase)}>
      <summary className="start-guide-summary">
        <span>Start here · from a sample to your first PDF</span>
        <span
          className={`studio-pill ${status?.ready ? "ready" : "subtle"}`}
          aria-hidden="true"
        >
          {busy
            ? "Checking engine…"
            : status?.ready
              ? "Engine ready"
              : "Setup available"}
        </span>
      </summary>
      <div className="start-guide-body">
        <p>
          Welcome to <strong>ConTeXt Studio</strong>. This Showcase project
          opens ready to explore: structured chapters, nested sections, reusable
          Idea &amp; Takeaway cards, math equations, MetaPost vector art, an
          organized figure asset, footnote citations, A5/A4 profiles, and
          Warm/Slate/Annotated compile tags — with a pre-compiled PDF already
          loaded in the preview pane.
        </p>
        <div className="start-guide-actions">
          <a
            className="button secondary"
            href="/welcome.pdf"
            target="_blank"
            rel="noreferrer"
          >
            View compiled Welcome sample
          </a>
          {onOpenGallery && (
            <button
              type="button"
              className="button secondary"
              onClick={onOpenGallery}
            >
              Browse starter templates
            </button>
          )}
        </div>
        <ol>
          <li>
            <button className="button secondary" onClick={onWrite}>
              1. Edit the sample text
            </button>
            <p>
              Edit any paragraph or callout card directly. Use{" "}
              <strong>Book &amp; cover details</strong> for cover metadata and
              custom fields.
            </p>
          </li>
          <li>
            <button className="button secondary" onClick={onDesign}>
              2. Shape the design
            </button>
            <p>
              Customize Fonts, Page sizes, Components or Cover design. Shared is
              your base design; <strong>Duplicate as new template</strong> keeps
              a second design in the same project.
            </p>
          </li>
          <li>
            <button className="button secondary" onClick={onTags}>
              3. Explore tags
            </button>
            <p>
              Toggle <strong>Theme → Warm</strong> or{" "}
              <strong>Edition → Annotated Draft</strong> in the sidebar. In any
              design stage, open{" "}
              <strong>Files &amp; tag folders → Create a tag for this file</strong>{" "}
              for conditional overrides.
            </p>
          </li>
          <li>
            <button className="button secondary" onClick={onOutput}>
              4. Open Build studio
            </button>
            <p>
              Choose Reading copy (A5) or Print copy (A4) and press{" "}
              <strong>Build PDF</strong> (<kbd>Ctrl+Enter</kbd>), or install
              ConTeXt LMTX in one click if your engine is not set up yet.
            </p>
          </li>
        </ol>
        <div className="compiler-status" role="status">
          <strong>
            {busy
              ? "Checking compiler…"
              : status?.ready
                ? "Compiler prerequisites found"
                : "Compiler setup needed"}
          </strong>
          <p>{status?.message}</p>
          <div className="actions">
            <button
              className="button secondary"
              disabled={busy}
              onClick={() => void check()}
            >
              Check compiler again
            </button>
            {!status?.ready && (
              <button
                type="button"
                className="button primary"
                onClick={onOutput}
              >
                Set up compiler in Build studio
              </button>
            )}
          </div>
        </div>
      </div>
    </details>
  );
}
