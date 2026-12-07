import { useEffect, useState } from "react";
import { json, payload } from "../api";
import { CoverDraft } from "../StagePanels";
import type { Author, Book, BuildResult, Cover, Step } from "../types";

export type LiveBuildStatus = {
  running: boolean;
  kind?: string;
  started_at?: string;
  elapsed_ms?: number;
  log?: string;
};

export function PreviewPane({
  book,
  entryID,
  hasCustomTags,
  target,
  cover,
  author,
  building,
  result,
  onBuild,
  onJumpSection,
  onJumpStage,
}: {
  book?: Book;
  entryID?: string;
  hasCustomTags: boolean;
  target: "book" | "cover" | "template-cover";
  cover?: Cover;
  author?: Author;
  building: boolean;
  result?: BuildResult & { message: string };
  onBuild: () => void;
  onJumpSection?: (sectionID: string) => void;
  onJumpStage?: (stage: Step) => void;
}) {
  const [live, setLive] = useState<LiveBuildStatus>();
  const [cancelling, setCancelling] = useState(false);

  useEffect(() => {
    if (!building) {
      setLive(undefined);
      setCancelling(false);
      return;
    }
    let active = true;
    const poll = async () => {
      try {
        const status = await json<LiveBuildStatus>("/api/build/status");
        if (active) setLive(status);
      } catch {
        // Ignore transient polling error while job starts.
      }
    };
    void poll();
    const timer = setInterval(() => void poll(), 500);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [building]);

  async function cancelBuild() {
    setCancelling(true);
    try {
      await json("/api/build/cancel", payload("POST", {}));
    } catch {
      // Build may have completed concurrently.
    }
  }

  function handleDiagnosticClick(file: string) {
    const clean = file.replace(/^\.\//, "");
    const sectionMatch = clean.match(/^section\/[^/]+\/([^/]+)\.tex$/);
    if (sectionMatch && sectionMatch[1] !== "cover" && onJumpSection) {
      onJumpSection(sectionMatch[1]);
      return;
    }
    if (onJumpStage) {
      if (clean.includes("cover.tex")) onJumpStage("cover");
      else if (clean.includes("typography.tex")) onJumpStage("fonts");
      else if (clean.includes("layout.tex") || clean.includes("output.tex")) onJumpStage("layout");
      else if (clean.includes("references.tex")) onJumpStage("references");
      else if (clean.includes("formulas.tex")) onJumpStage("formulas");
      else if (clean.includes("metapost.tex")) onJumpStage("metapost");
      else if (clean.includes("direction.tex") || clean.includes("LTR.tex") || clean.includes("RTL.tex")) onJumpStage("languages");
      else onJumpStage("components");
    }
  }

  // On the default Showcase book ("welcome"), show the pre-compiled Showcase PDF
  // immediately so first-time visitors experience a live studio right away.
  const canUseBundledShowcase =
    !result?.pdf_url &&
    book?.id === "welcome" &&
    entryID === "en" &&
    book?.output_id === "reading" &&
    !hasCustomTags;
  const bundledURL = canUseBundledShowcase
    ? target === "book"
      ? "/welcome.pdf"
      : "/welcome-cover.pdf"
    : null;
  const activePDF = result?.pdf_url || bundledURL;
  const isBundledPreview = !result?.pdf_url && !!bundledURL;

  return (
    <aside className="panel preview-panel">
      <div className="panel-head preview-head">
        <div className="preview-title-row">
          <h2>{target === "book" ? "PDF preview" : "Cover preview"}</h2>
          {isBundledPreview && (
            <span className="studio-pill subtle" title="Bundled starter render">
              Showcase snapshot
            </span>
          )}
          {result?.pdf_url && (
            <span className="studio-pill ready">Compiled</span>
          )}
        </div>
        <div className="preview-toolbar">
          {building ? (
            <button
              type="button"
              className="button secondary compact"
              disabled={cancelling}
              onClick={() => void cancelBuild()}
            >
              {cancelling ? "Cancelling…" : "Cancel build"}
            </button>
          ) : (
            activePDF && (
              <>
                <a
                  className="button secondary compact"
                  href={activePDF}
                  target="_blank"
                  rel="noreferrer"
                  title="Open PDF in a separate browser tab"
                >
                  Open PDF
                </a>
                {result?.pdf_url && (
                  <a
                    className="button secondary compact"
                    href={result.pdf_url}
                    download
                  >
                    Download
                  </a>
                )}
              </>
            )
          )}
        </div>
      </div>

      {activePDF ? (
        <iframe title="PDF preview" src={activePDF} />
      ) : target !== "book" && cover && author && book ? (
        <CoverDraft cover={cover} author={author} title={book.title} />
      ) : (
        <div className="preview-empty">
          <div className="paper-icon">▤</div>
          <h3>Your finished pages</h3>
          <p>
            Build the selected language and output (or press{" "}
            <kbd>Ctrl+Enter</kbd>) to typeset its PDF.
          </p>
          <button
            type="button"
            className="button secondary compact"
            disabled={building || !book}
            onClick={onBuild}
          >
            Compile now
          </button>
        </div>
      )}

      <div className="preview-footer">
        <p
          className={`build-message${result && !result.success ? " error" : ""}`}
          role="status"
        >
          {building
            ? `Building saved output…${live?.elapsed_ms ? ` (${(live.elapsed_ms / 1000).toFixed(1)}s)` : ""}`
            : result?.message ||
              (isBundledPreview
                ? "Pre-compiled Showcase PDF · Click Build PDF to compile your own edits."
                : "The preview uses a saved project snapshot.")}
        </p>

        {building && live?.log && (
          <details open className="live-log-drawer">
            <summary>Live compiler stream</summary>
            <pre>{live.log}</pre>
          </details>
        )}

        {!!result?.diagnostics?.length && (
          <ul className="diagnostics" aria-label="Compiler diagnostics">
            {result.diagnostics.map((d, i) => (
              <li key={i}>
                <button
                  type="button"
                  className="diagnostic-jump"
                  onClick={() => handleDiagnosticClick(d.file)}
                  title="Jump to source location"
                >
                  <code>
                    {d.file}:{d.line}
                  </code>{" "}
                  <span>{d.message}</span>
                </button>
              </li>
            ))}
          </ul>
        )}

        {!building && result?.log && (
          <details open={!result.success}>
            <summary>Build log</summary>
            <pre>{result.log}</pre>
          </details>
        )}
      </div>
    </aside>
  );
}
